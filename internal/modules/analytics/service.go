package analytics

import (
	"context"
	"time"

	"gorm.io/gorm"

	tn "nexforum--git/core/tenant"
	"nexforum--git/internal/modules/category"
	"nexforum--git/internal/modules/reply"
	"nexforum--git/internal/modules/report"
	"nexforum--git/internal/modules/topic"
	"nexforum--git/internal/modules/wiki"
)

type Overview struct {
	Users          int64 `json:"users"`
	Topics         int64 `json:"topics"`
	Replies        int64 `json:"replies"`
	Wikis          int64 `json:"wikis"`
	PendingReports int64 `json:"pendingReports"`
}

type DayCount struct {
	Day     string `json:"day"`
	Topics  int64  `json:"topics"`
	Replies int64  `json:"replies"`
	Reports int64  `json:"reports"`
}

type TopItem struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type ModerationStats struct {
	Pending      int64 `json:"pending"`
	Resolved     int64 `json:"resolved"`
	Rejected     int64 `json:"rejected"`
	ActionsTaken int64 `json:"actionsTaken"`
}

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

// Overview 汇总关键总量（租户内；用户数排除软删除）。
func (s *Service) Overview(ctx context.Context) (*Overview, error) {
	out := &Overview{}
	tid, _ := tn.From(ctx)
	if err := s.db.WithContext(ctx).Table("sys_user").
		Where("tenant_id = ? AND deleted_at IS NULL", int64(tid)).Count(&out.Users).Error; err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Model(&topic.Topic{}).Count(&out.Topics).Error; err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Model(&reply.Reply{}).Count(&out.Replies).Error; err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Model(&wiki.Wiki{}).Count(&out.Wikis).Error; err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Model(&report.Report{}).
		Where("status = ?", report.StatusPending).Count(&out.PendingReports).Error; err != nil {
		return nil, err
	}
	return out, nil
}

// Trends 返回最近 days 天的按天计数（缺省补 0；UTC 日期）。
func (s *Service) Trends(ctx context.Context, days int) ([]DayCount, error) {
	days = clampDays(days)
	now := time.Now().UTC()
	keys := dayKeys(days, now)
	start := now.AddDate(0, 0, -(days - 1)).Truncate(24 * time.Hour)

	topicMap, err := s.countByDay(ctx, &topic.Topic{}, start)
	if err != nil {
		return nil, err
	}
	replyMap, err := s.countByDay(ctx, &reply.Reply{}, start)
	if err != nil {
		return nil, err
	}
	reportMap, err := s.countByDay(ctx, &report.Report{}, start)
	if err != nil {
		return nil, err
	}
	out := make([]DayCount, 0, len(keys))
	for _, k := range keys {
		out = append(out, DayCount{
			Day: k, Topics: topicMap[k], Replies: replyMap[k], Reports: reportMap[k],
		})
	}
	return out, nil
}

// countByDay 在 Go 侧聚合，避免三种数据库的日期函数差异。
func (s *Service) countByDay(ctx context.Context, model any, start time.Time) (map[string]int64, error) {
	var times []time.Time
	if err := s.db.WithContext(ctx).Model(model).
		Where("created_at >= ?", start).Pluck("created_at", &times).Error; err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(times))
	for _, t := range times {
		out[t.UTC().Format("2006-01-02")]++
	}
	return out, nil
}

// TopCategories 按已发布主题数取前 5 个分类。
func (s *Service) TopCategories(ctx context.Context) ([]TopItem, error) {
	var rows []struct {
		CategoryID int64
		N          int64
	}
	if err := s.db.WithContext(ctx).Model(&topic.Topic{}).
		Select("category_id, COUNT(*) AS n").
		Where("status = ?", "published").
		Group("category_id").Order("n DESC").Limit(5).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return []TopItem{}, nil
	}
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.CategoryID)
	}
	var cats []category.Category
	if err := s.db.WithContext(ctx).Model(&category.Category{}).
		Where("id IN ?", ids).Find(&cats).Error; err != nil {
		return nil, err
	}
	nameByID := make(map[int64]string, len(cats))
	for _, c := range cats {
		nameByID[int64(c.ID)] = c.Name
	}
	out := make([]TopItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, TopItem{ID: itoa64(r.CategoryID), Name: nameByID[r.CategoryID], Count: r.N})
	}
	return out, nil
}

// TopTags 按引用次数取前 5 个标签。
func (s *Service) TopTags(ctx context.Context) ([]TopItem, error) {
	tid, _ := tn.From(ctx)
	var rows []struct {
		TagID int64
		Name  string
		N     int64
	}
	if err := s.db.WithContext(ctx).Table("topic_tag AS tt").
		Select("t.id AS tag_id, t.name AS name, COUNT(*) AS n").
		Joins("JOIN tag AS t ON t.id = tt.tag_id AND t.tenant_id = tt.tenant_id").
		Where("tt.tenant_id = ?", int64(tid)).
		Group("t.id, t.name").Order("n DESC").Limit(5).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]TopItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, TopItem{ID: itoa64(r.TagID), Name: r.Name, Count: r.N})
	}
	return out, nil
}

// Moderation 返回举报处理概况。
func (s *Service) Moderation(ctx context.Context) (*ModerationStats, error) {
	out := &ModerationStats{}
	if err := s.db.WithContext(ctx).Model(&report.Report{}).
		Where("status = ?", report.StatusPending).Count(&out.Pending).Error; err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Model(&report.Report{}).
		Where("status = ?", report.StatusResolved).Count(&out.Resolved).Error; err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Model(&report.Report{}).
		Where("status = ?", report.StatusRejected).Count(&out.Rejected).Error; err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Model(&report.Report{}).
		Where("action_taken <> ?", report.ActionNone).Count(&out.ActionsTaken).Error; err != nil {
		return nil, err
	}
	return out, nil
}

func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
