package gamification

import (
	"context"
	"sort"
	"strconv"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"nexforum--git/core/response"
	"nexforum--git/core/tenant"
	"nexforum--git/pkg/idgen"
)

type BadgeDef struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Metric      string `json:"metric"`
	Threshold   int    `json:"threshold"`
}

type BadgeView struct {
	Code        string     `json:"code"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Icon        string     `json:"icon"`
	AwardedAt   *time.Time `json:"awardedAt,omitempty"`
}

type Entry struct {
	UserID   idgen.ID `json:"userId"`
	Username string   `json:"username"`
	Nickname string   `json:"nickname"`
	Avatar   string   `json:"avatar"`
	Value    int64    `json:"value"`
	Rank     int64    `json:"rank"`
}

type Stats struct {
	Topics  int64
	Replies int64
	Likes   int64
}

var badgeDefs = []BadgeDef{
	{Code: "first_topic", Name: "首次发帖", Description: "发布第一个主题", Icon: "MessageSquare", Metric: "topic", Threshold: 1},
	{Code: "prolific", Name: "多产作者", Description: "发布 10 个主题", Icon: "PenLine", Metric: "topic", Threshold: 10},
	{Code: "helpful", Name: "热心回复", Description: "发布 10 条回复", Icon: "HeartHandshake", Metric: "reply", Threshold: 10},
	{Code: "popular", Name: "广受认可", Description: "内容获得 10 个赞", Icon: "ThumbsUp", Metric: "like_received", Threshold: 10},
	{Code: "veteran", Name: "资深成员", Description: "累计 100 次发帖与回复", Icon: "Award", Metric: "post", Threshold: 100},
}

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

func (s *Service) Badges() []BadgeDef { return append([]BadgeDef(nil), badgeDefs...) }

func (s *Service) UserBadges(ctx context.Context, userID idgen.ID) ([]BadgeView, error) {
	if s.db == nil {
		return nil, response.Internal()
	}
	stats, err := s.stats(ctx, userID)
	if err != nil {
		return nil, err
	}
	var existing []UserBadge
	if err := s.db.WithContext(ctx).Where("user_id = ?", int64(userID)).Find(&existing).Error; err != nil {
		return nil, err
	}
	awarded := map[string]time.Time{}
	for _, b := range existing {
		awarded[b.Code] = b.AwardedAt
	}
	out := make([]BadgeView, 0, len(badgeDefs))
	for _, def := range badgeDefs {
		if metricValue(stats, def.Metric) < int64(def.Threshold) {
			continue
		}
		at, ok := awarded[def.Code]
		if !ok {
			row := UserBadge{UserID: userID, Code: def.Code, AwardedAt: time.Now().UTC()}
			_ = s.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error
			at = row.AwardedAt
		}
		out = append(out, BadgeView{Code: def.Code, Name: def.Name, Description: def.Description, Icon: def.Icon, AwardedAt: &at})
	}
	return out, nil
}

func (s *Service) Leaderboard(ctx context.Context, metric, period string, limit int) ([]Entry, error) {
	if s.db == nil {
		return nil, response.Internal()
	}
	m, err := parseMetric(metric)
	if err != nil {
		return nil, response.BadRequest("error.bad_request").WithMsg("不支持的排行指标")
	}
	cutoff, err := periodCutoff(period)
	if err != nil {
		return nil, response.BadRequest("error.bad_request").WithMsg("不支持的周期")
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	tid, _ := tenant.From(ctx)
	type row struct {
		UserID idgen.ID `gorm:"column:user_id"`
		Value  int64    `gorm:"column:value"`
	}
	var rows []row
	switch m {
	case "topics":
		q := s.db.WithContext(ctx).Table("topic").
			Select("author_id AS user_id, COUNT(*) AS value").
			Where("tenant_id = ? AND status = ?", int64(tid), "published")
		if !cutoff.IsZero() {
			q = q.Where("created_at >= ?", cutoff)
		}
		if err := q.Group("author_id").Order("value DESC").Limit(limit).Scan(&rows).Error; err != nil {
			return nil, err
		}
	case "replies":
		q := s.db.WithContext(ctx).Table("reply").
			Select("reply.author_id AS user_id, COUNT(*) AS value").
			Joins("JOIN topic ON topic.id = reply.topic_id AND topic.tenant_id = reply.tenant_id").
			Where("reply.tenant_id = ? AND reply.status = ? AND topic.status = ?", int64(tid), "published", "published")
		if !cutoff.IsZero() {
			q = q.Where("reply.created_at >= ?", cutoff)
		}
		if err := q.Group("reply.author_id").Order("value DESC").Limit(limit).Scan(&rows).Error; err != nil {
			return nil, err
		}
	case "likes":
		raw := "SELECT uid AS user_id, SUM(v) AS value FROM (" +
			"SELECT t.author_id AS uid, COUNT(*) AS v FROM biz_reaction r JOIN topic t ON t.id = r.target_id AND t.tenant_id = r.tenant_id " +
			"WHERE r.tenant_id = ? AND r.target_type = 'topic' AND r.kind = 'like' AND t.status = 'published'"
		args := []any{int64(tid)}
		if !cutoff.IsZero() {
			raw += " AND r.created_at >= ?"
			args = append(args, cutoff)
		}
		raw += " GROUP BY t.author_id UNION ALL " +
			"SELECT rp.author_id AS uid, COUNT(*) AS v FROM biz_reaction r JOIN reply rp ON rp.id = r.target_id AND rp.tenant_id = r.tenant_id " +
			"WHERE r.tenant_id = ? AND r.target_type = 'reply' AND r.kind = 'like' AND rp.status = 'published'"
		args = append(args, int64(tid))
		if !cutoff.IsZero() {
			raw += " AND r.created_at >= ?"
			args = append(args, cutoff)
		}
		raw += " GROUP BY rp.author_id) x GROUP BY uid ORDER BY value DESC LIMIT ?"
		args = append(args, limit)
		if err := s.db.WithContext(ctx).Raw(raw, args...).Scan(&rows).Error; err != nil {
			return nil, err
		}
	}
	if len(rows) == 0 {
		return []Entry{}, nil
	}
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, int64(r.UserID))
	}
	type userRow struct {
		ID       idgen.ID `gorm:"column:id"`
		Username string   `gorm:"column:username"`
		Nickname string   `gorm:"column:nickname"`
		Avatar   string   `gorm:"column:avatar"`
	}
	var users []userRow
	_ = s.db.WithContext(ctx).Table("sys_user").Select("id, username, nickname, avatar").Where("id IN ?", ids).Find(&users).Error
	byID := map[idgen.ID]userRow{}
	for _, u := range users {
		byID[u.ID] = u
	}
	out := make([]Entry, 0, len(rows))
	for i, r := range rows {
		u := byID[r.UserID]
		out = append(out, Entry{UserID: r.UserID, Username: u.Username, Nickname: u.Nickname, Avatar: u.Avatar, Value: r.Value, Rank: int64(i + 1)})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Value > out[j].Value })
	for i := range out {
		out[i].Rank = int64(i + 1)
	}
	return out, nil
}

func (s *Service) stats(ctx context.Context, userID idgen.ID) (Stats, error) {
	tid, _ := tenant.From(ctx)
	var st Stats
	if err := s.db.WithContext(ctx).Table("topic").
		Where("tenant_id = ? AND author_id = ? AND status = ?", int64(tid), int64(userID), "published").
		Count(&st.Topics).Error; err != nil {
		return st, err
	}
	if err := s.db.WithContext(ctx).Table("reply").
		Joins("JOIN topic ON topic.id = reply.topic_id AND topic.tenant_id = reply.tenant_id").
		Where("reply.tenant_id = ? AND reply.author_id = ? AND reply.status = ? AND topic.status = ?", int64(tid), int64(userID), "published", "published").
		Count(&st.Replies).Error; err != nil {
		return st, err
	}
	if err := s.db.WithContext(ctx).Table("biz_reaction AS r").
		Joins("JOIN topic AS t ON t.id = r.target_id AND t.tenant_id = r.tenant_id").
		Where("r.tenant_id = ? AND r.target_type = 'topic' AND r.kind = 'like' AND t.author_id = ? AND t.status = 'published'", int64(tid), int64(userID)).
		Count(&st.Likes).Error; err != nil {
		return st, err
	}
	var replyLikes int64
	if err := s.db.WithContext(ctx).Table("biz_reaction AS r").
		Joins("JOIN reply AS rp ON rp.id = r.target_id AND rp.tenant_id = r.tenant_id").
		Where("r.tenant_id = ? AND r.target_type = 'reply' AND r.kind = 'like' AND rp.author_id = ? AND rp.status = 'published'", int64(tid), int64(userID)).
		Count(&replyLikes).Error; err != nil {
		return st, err
	}
	st.Likes += replyLikes
	return st, nil
}

func metricValue(st Stats, metric string) int64 {
	switch metric {
	case "topic":
		return st.Topics
	case "reply":
		return st.Replies
	case "like_received":
		return st.Likes
	case "post":
		return st.Topics + st.Replies
	default:
		return 0
	}
}

func parseMetric(m string) (string, error) {
	switch m {
	case "", "replies", "reply":
		return "replies", nil
	case "topics", "topic":
		return "topics", nil
	case "likes", "like":
		return "likes", nil
	default:
		return "", gorm.ErrInvalidValue
	}
}

func periodCutoff(p string) (time.Time, error) {
	now := time.Now().UTC()
	switch p {
	case "", "all":
		return time.Time{}, nil
	case "7d":
		return now.AddDate(0, 0, -7), nil
	case "30d":
		return now.AddDate(0, 0, -30), nil
	case "90d":
		return now.AddDate(0, 0, -90), nil
	default:
		return time.Time{}, gorm.ErrInvalidValue
	}
}

func parseLimit(raw string, def int) int {
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return def
	}
	if n > 50 {
		return 50
	}
	return n
}
