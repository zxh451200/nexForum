package semantic

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"nexforum--git/core/database"
	"nexforum--git/core/response"
	"nexforum--git/core/tenant"
	"nexforum--git/internal/modules/category"
	"nexforum--git/internal/platform/embedding"
	"nexforum--git/pkg/idgen"
)

const (
	queueSize     = 256
	backfillLimit = 200
	reindexLimit  = 500
	maxCandidates = 5000
	minScore      = 0.2
	defaultLimit  = 10
	maxLimit      = 50
	maxSnippet    = 120
)

type job struct {
	tenantID idgen.ID
	topicID  idgen.ID
}

// topicRecord 是索引所需的主题字段（原生表查询，避免 import topic 造成环）。
type topicRecord struct {
	ID             idgen.ID `gorm:"column:id"`
	TenantID       idgen.ID `gorm:"column:tenant_id"`
	AuthorID       idgen.ID `gorm:"column:author_id"`
	CategoryID     idgen.ID `gorm:"column:category_id"`
	OrganizationID idgen.ID `gorm:"column:organization_id"`
	Title          string   `gorm:"column:title"`
	Content        string   `gorm:"column:content"`
	Status         string   `gorm:"column:status"`
}

// Service 负责 embedding 索引与语义检索。全局单例由 module 持有；后台队列只有 1 个 worker，
// 队列满时丢弃并记日志（语义索引是补充能力，不能阻塞请求）。
type Service struct {
	mu  sync.RWMutex
	db  *gorm.DB
	log *zap.Logger

	queue chan job
	stopc chan struct{}

	baseCtx context.Context
	cancel  context.CancelFunc

	startOnce sync.Once
	stopOnce  sync.Once
	wg        sync.WaitGroup
}

func newService() *Service {
	ctx, cancel := context.WithCancel(context.Background())
	return &Service{
		queue:   make(chan job, queueSize),
		stopc:   make(chan struct{}),
		baseCtx: ctx,
		cancel:  cancel,
		log:     zap.NewNop(),
	}
}

// shared 是进程内单例：SeedOnStartup 与 Register 访问同一个队列。
var shared = newService()

func (s *Service) configure(db *gorm.DB, log *zap.Logger) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if db != nil {
		s.db = db
	}
	if log != nil {
		s.log = log
	}
}

func (s *Service) deps() (*gorm.DB, *zap.Logger) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.db, s.log
}

// Start 启动后台 worker（幂等）。没有数据库时（如纯路由单测）不启动。
func (s *Service) Start() {
	db, _ := s.deps()
	if db == nil {
		return
	}
	s.startOnce.Do(func() {
		s.wg.Add(1)
		go s.loop()
	})
}

// Stop 停止 worker 并取消正在进行的上游请求；可登记到 Deps.OnClose。
func (s *Service) Stop() {
	s.stopOnce.Do(func() {
		s.cancel()
		close(s.stopc)
	})
	s.wg.Wait()
}

func (s *Service) loop() {
	defer s.wg.Done()
	for {
		select {
		case <-s.stopc:
			return
		case j := <-s.queue:
			s.process(j)
		}
	}
}

func (s *Service) process(j job) {
	db, log := s.deps()
	if db == nil {
		return
	}
	ctx := s.baseCtx
	if j.tenantID != 0 {
		ctx = tenant.With(ctx, j.tenantID)
	}
	ctx, cancel := context.WithTimeout(ctx, 2*embedding.MaxTimeout)
	defer cancel()
	if _, err := s.indexTopic(ctx, db, j.topicID); err != nil {
		if errors.Is(err, embedding.ErrDisabled) {
			log.Debug("semantic: embedding 未配置，跳过索引", zap.Int64("topic_id", int64(j.topicID)))
			return
		}
		log.Warn("semantic: 索引主题失败", zap.Int64("topic_id", int64(j.topicID)), zap.Error(err))
	}
}

// EnqueueTopic 只入队，不做任何数据库读写或模型调用。返回是否入队成功（队列满时丢弃）。
// tenant 从 ctx 读取，worker 后续在独立的 context 里恢复，避免依赖请求生命周期。
func (s *Service) EnqueueTopic(ctx context.Context, db *gorm.DB, topicID idgen.ID) bool {
	if db != nil {
		s.configure(db, nil)
	}
	if topicID == 0 {
		return false
	}
	var tid idgen.ID
	if ctx != nil {
		tid, _ = tenant.From(ctx)
	}
	select {
	case <-s.stopc:
		return false // 已停止，不再接收任务
	default:
	}
	select {
	case s.queue <- job{tenantID: tid, topicID: topicID}:
		return true
	default:
		return false
	}
}

// EnqueueTopic 是包级入口，供 topic/reply 等模块在写完数据后触发索引（本次未改动它们）。
// 只入队，立即返回。
func EnqueueTopic(ctx context.Context, db *gorm.DB, topicID idgen.ID) bool {
	return shared.EnqueueTopic(ctx, db, topicID)
}

// SeedOnStartup 把最近 200 条已发布公开主题入队（跨租户，启动时一次性回填）。
// 查询失败只记日志，不影响启动。
func (s *Service) SeedOnStartup(db *gorm.DB) error {
	s.configure(db, nil)
	_, log := s.deps()
	var rows []struct {
		ID       int64 `gorm:"column:id"`
		TenantID int64 `gorm:"column:tenant_id"`
	}
	err := db.WithContext(tenant.Skip(context.Background())).Raw(`
		SELECT t.id, t.tenant_id
		FROM topic t
		WHERE t.status = 'published'
		  AND t.organization_id = 0
		  AND EXISTS (
		    SELECT 1 FROM category c
		    WHERE c.id = t.category_id AND c.tenant_id = t.tenant_id AND c.is_public = true
		  )
		ORDER BY t.id DESC
		LIMIT ?`, backfillLimit).Scan(&rows).Error
	if err != nil {
		log.Warn("semantic: 启动回填查询失败", zap.Error(err))
		return nil
	}
	queued := 0
	for _, r := range rows {
		ctx := tenant.With(context.Background(), idgen.ID(r.TenantID))
		if s.EnqueueTopic(ctx, db, idgen.ID(r.ID)) {
			queued++
		}
	}
	if len(rows) > 0 {
		log.Info("semantic: 启动回填已入队", zap.Int("topics", queued))
	}
	return nil
}

// IndexResult 是立即索引的结果。
type IndexResult struct {
	Indexed bool   `json:"indexed"`
	Model   string `json:"model"`
	Skipped bool   `json:"skipped,omitempty"`
}

// IndexTopic 是 PUT /semantic/topics/:id 的业务入口：仅作者或超管可触发。
func (s *Service) IndexTopic(ctx context.Context, topicID, actorID idgen.ID, super bool) (*IndexResult, error) {
	db, _ := s.deps()
	if db == nil {
		return nil, response.Internal()
	}
	tid, _ := tenant.From(ctx)
	var t topicRecord
	if err := db.WithContext(ctx).Table("topic").Where("id = ? AND tenant_id = ?", int64(topicID), int64(tid)).First(&t).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.NotFound("error.not_found")
		}
		return nil, err
	}
	if !super && t.AuthorID != actorID {
		return nil, response.Forbidden("error.forbidden")
	}
	return s.indexTopic(ctx, db, topicID)
}

// Reindex 把最近 limit 条公开主题入队，返回实际入队数（队列满时小于 limit）。
func (s *Service) Reindex(ctx context.Context, limit int) (int, error) {
	db, _ := s.deps()
	if db == nil {
		return 0, response.Internal()
	}
	if limit <= 0 || limit > reindexLimit {
		limit = reindexLimit
	}
	pubCats := db.WithContext(ctx).Model(&category.Category{}).Select("id").Where("is_public = ?", true)
	var ids []int64
	tid, _ := tenant.From(ctx)
	if err := db.WithContext(ctx).Table("topic").
		Where("tenant_id = ?", int64(tid)).
		Where("status = ? AND organization_id = ?", "published", 0).
		Where("category_id IN (?)", pubCats).
		Order("id DESC").Limit(limit).Pluck("id", &ids).Error; err != nil {
		return 0, err
	}
	queued := 0
	for _, id := range ids {
		if s.EnqueueTopic(ctx, db, idgen.ID(id)) {
			queued++
		}
	}
	if queued < len(ids) {
		_, log := s.deps()
		log.Warn("semantic: 队列已满，部分重建任务被丢弃",
			zap.Int("requested", len(ids)), zap.Int("queued", queued))
	}
	return queued, nil
}

// Result 是语义检索结果项，字段与关键词搜索保持一致并额外带 score。
type Result struct {
	Type      string    `json:"type"`
	ID        idgen.ID  `json:"id"`
	TopicID   idgen.ID  `json:"topicId"`
	Title     string    `json:"title"`
	Snippet   string    `json:"snippet"`
	AuthorID  idgen.ID  `json:"authorId"`
	CreatedAt time.Time `json:"createdAt"`
	Score     float64   `json:"score"`
}

// Search 生成 query 向量，在应用侧对候选做 cosine 过滤与排序。
// 可见性在查询时再次校验（published + organization_id=0 + 公开分类），防止索引后主题被隐藏。
func (s *Service) Search(ctx context.Context, query string, limit int) ([]Result, int64, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, 0, response.BadRequest("error.bad_request").WithMsg("请输入搜索关键字")
	}
	limit = normalizeLimit(limit, defaultLimit, maxLimit)
	db, _ := s.deps()
	// 先判断配置：未配置时统一 503，避免把“未启用”误报成内部错误。
	cfg := embedding.Resolve(ctx, db)
	if !cfg.Ready() {
		return nil, 0, response.New(503, "ai.disabled").WithMsg("语义检索未启用或未配置")
	}
	if db == nil {
		return nil, 0, response.Internal()
	}
	tid, ok := tenant.From(ctx)
	if !ok {
		return nil, 0, database.ErrNoTenant
	}
	vectors, err := embedding.New(cfg).Embed(ctx, []string{q})
	if err != nil || len(vectors) != 1 {
		return nil, 0, response.New(502, "ai.upstream").WithMsg("语义服务暂不可用，请稍后重试").Wrap(err)
	}
	queryVec := vectors[0]

	var rows []struct {
		ID        int64     `gorm:"column:id"`
		Vector    string    `gorm:"column:vector"`
		Title     string    `gorm:"column:title"`
		Content   string    `gorm:"column:content"`
		AuthorID  int64     `gorm:"column:author_id"`
		CreatedAt time.Time `gorm:"column:created_at"`
	}
	// 显式带 tenant_id：Raw SQL 不经过 tenant 插件，不能依赖自动隔离。
	err = db.WithContext(ctx).Raw(`
		SELECT e.target_id AS id, e.vector AS vector, t.title AS title,
		       COALESCE(SUBSTRING(t.content, 1, 500), '') AS content,
		       t.author_id AS author_id, t.created_at AS created_at
		FROM biz_embedding e
		JOIN topic t ON t.id = e.target_id AND t.tenant_id = e.tenant_id
		JOIN category c ON c.id = t.category_id AND c.tenant_id = t.tenant_id
		WHERE e.tenant_id = ? AND e.target_type = ? AND e.model = ?
		  AND t.status = 'published' AND t.organization_id = 0 AND c.is_public = true
		ORDER BY e.updated_at DESC
		LIMIT ?`, int64(tid), TargetTopic, cfg.Model, maxCandidates).Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	list := make([]Result, 0, len(rows))
	for _, r := range rows {
		vec, err := embedding.DecodeVector(r.Vector)
		if err != nil {
			continue // 单条坏数据不拖垮整个检索
		}
		score := embedding.Cosine(queryVec, vec)
		if score < minScore {
			continue
		}
		list = append(list, Result{
			Type:      TargetTopic,
			ID:        idgen.ID(r.ID),
			TopicID:   idgen.ID(r.ID),
			Title:     r.Title,
			Snippet:   snippet(r.Content, maxSnippet),
			AuthorID:  idgen.ID(r.AuthorID),
			CreatedAt: r.CreatedAt,
			Score:     score,
		})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Score == list[j].Score {
			return list[i].ID > list[j].ID
		}
		return list[i].Score > list[j].Score
	})
	total := int64(len(list))
	if len(list) > limit {
		list = list[:limit]
	}
	return list, total, nil
}

// indexTopic 读取主题并写入/删除 embedding。embedding 失败返回错误、不入库；
// 主题不再公开时删除旧记录并返回 nil 错误。
func (s *Service) indexTopic(ctx context.Context, db *gorm.DB, topicID idgen.ID) (*IndexResult, error) {
	t, public, err := loadVisibleTopic(ctx, db, topicID)
	if err != nil {
		return nil, err
	}
	cfg := embedding.Resolve(ctx, db)
	if t == nil || !public {
		if err := deleteEmbeddings(ctx, db, topicID); err != nil {
			return nil, err
		}
		return &IndexResult{Indexed: false, Model: cfg.Model}, nil
	}
	if !cfg.Ready() {
		return nil, embedding.ErrDisabled
	}

	hash := contentHash(t.Title, t.Content)
	var prev Embedding
	err = db.WithContext(ctx).
		Where("target_type = ? AND target_id = ? AND model = ?", TargetTopic, int64(topicID), cfg.Model).
		First(&prev).Error
	if err == nil && prev.ContentHash == hash {
		return &IndexResult{Indexed: true, Model: cfg.Model, Skipped: true}, nil
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	vectors, err := embedding.New(cfg).Embed(ctx, []string{indexText(t.Title, t.Content)})
	if err != nil || len(vectors) != 1 {
		if err == nil {
			err = embedding.ErrUpstream
		}
		return nil, err
	}
	tid, _ := tenant.From(ctx)
	row := &Embedding{
		TargetType:  TargetTopic,
		TargetID:    int64(topicID),
		Model:       cfg.Model,
		ContentHash: hash,
		Vector:      embedding.EncodeVector(vectors[0]),
	}
	row.TenantID = tid // 提升字段不能出现在复合字面量里（go1.25 语言版本）
	// 唯一索引 (tenant_id,target_type,target_id,model)：并发索引同一主题时后写覆盖。
	err = db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "tenant_id"}, {Name: "target_type"}, {Name: "target_id"}, {Name: "model"},
		},
		DoUpdates: clause.AssignmentColumns([]string{"content_hash", "vector", "updated_at"}),
	}).Create(row).Error
	if err != nil {
		return nil, err
	}
	return &IndexResult{Indexed: true, Model: cfg.Model}, nil
}

// loadVisibleTopic 读取主题并判断是否公开可见。不存在时返回 (nil,false,nil)。
func loadVisibleTopic(ctx context.Context, db *gorm.DB, topicID idgen.ID) (*topicRecord, bool, error) {
	tid, _ := tenant.From(ctx)
	var t topicRecord
	err := db.WithContext(ctx).Table("topic").Where("id = ? AND tenant_id = ?", int64(topicID), int64(tid)).First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if t.Status != "published" || t.OrganizationID != 0 {
		return &t, false, nil
	}
	var cat category.Category
	err = db.WithContext(ctx).Where("id = ?", int64(t.CategoryID)).First(&cat).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &t, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &t, cat.IsPublic, nil
}

// deleteEmbeddings 删除某主题的所有模型记录（主题转为非公开/被删除时）。
func deleteEmbeddings(ctx context.Context, db *gorm.DB, topicID idgen.ID) error {
	return db.WithContext(ctx).
		Where("target_type = ? AND target_id = ?", TargetTopic, int64(topicID)).
		Delete(&Embedding{}).Error
}
