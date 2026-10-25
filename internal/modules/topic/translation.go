package topic

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core/auth"
	"nexforum--git/core/database"
	"nexforum--git/core/response"
	"nexforum--git/internal/modules/internal/langtag"
	"nexforum--git/pkg/idgen"
)

const (
	translationTranslated = "translated"
	translationOutdated   = "outdated"
)

// Translation 对应表 content_translation：原文不动，译文按语言独立存放。
type Translation struct {
	database.TenantModel
	TopicID         idgen.ID  `gorm:"column:topic_id"`
	TargetLang      string    `gorm:"column:target_lang"`
	Title           string    `gorm:"column:title"`
	Content         string    `gorm:"column:content"`
	Status          string    `gorm:"column:status"`
	Provider        string    `gorm:"column:provider"`
	SourceUpdatedAt time.Time `gorm:"column:source_updated_at"`
	TranslatorID    idgen.ID  `gorm:"column:translator_id"`
}

func (Translation) TableName() string { return "content_translation" }

// TranslationView 是译文的返回结构。
type TranslationView struct {
	Lang            string    `json:"lang"`
	Title           string    `json:"title"`
	Content         string    `json:"content"`
	Status          string    `json:"status"`
	Provider        string    `json:"provider"`
	OriginalLang    string    `json:"originalLang"`
	SourceUpdatedAt time.Time `json:"sourceUpdatedAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

// TranslationForm 是写入译文的请求体。
type TranslationForm struct {
	Title   string `json:"title" binding:"required,max=500"`
	Content string `json:"content" binding:"required"`
}

// validateTranslation 校验目标语言与原文语言不同、标题非空。
func validateTranslation(originalLang, targetLang, title, content string) error {
	if targetLang == "" {
		return badReq("目标语言不能为空")
	}
	if originalLang != "" && targetLang == originalLang {
		return badReq("译文语言不能与原文语言相同")
	}
	if strings.TrimSpace(title) == "" {
		return badReq("译文标题不能为空")
	}
	if strings.TrimSpace(content) == "" {
		return badReq("译文正文不能为空")
	}
	return nil
}

// translationStatus 结合存储状态与原文更新时间计算是否过期。
func translationStatus(stored string, sourceUpdatedAt, topicUpdatedAt time.Time) string {
	if stored == translationOutdated || topicUpdatedAt.After(sourceUpdatedAt) {
		return translationOutdated
	}
	return translationTranslated
}

func toTranslationView(t *Translation, topicLang string, topicUpdated time.Time) TranslationView {
	return TranslationView{
		Lang:            t.TargetLang,
		Title:           t.Title,
		Content:         t.Content,
		Status:          translationStatus(t.Status, t.SourceUpdatedAt, topicUpdated),
		Provider:        t.Provider,
		OriginalLang:    topicLang,
		SourceUpdatedAt: t.SourceUpdatedAt,
		UpdatedAt:       t.UpdatedAt,
	}
}

// ListTranslations 返回主题的全部译文。
func (s *Service) ListTranslations(ctx context.Context, topicID idgen.ID) ([]TranslationView, error) {
	t, err := s.get(ctx, topicID)
	if err != nil {
		return nil, err
	}
	var rows []Translation
	if err := s.db.WithContext(ctx).Where("topic_id = ?", int64(topicID)).
		Order("target_lang ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]TranslationView, len(rows))
	for i := range rows {
		out[i] = toTranslationView(&rows[i], t.ContentLang, t.UpdatedAt)
	}
	return out, nil
}

// UpsertTranslation 新增或更新译文；仅主题作者或超管。
func (s *Service) UpsertTranslation(ctx context.Context, topicID idgen.ID, lang string,
	f TranslationForm, actor idgen.ID, super bool) (*TranslationView, error) {
	t, err := s.get(ctx, topicID)
	if err != nil {
		return nil, err
	}
	if !super && t.AuthorID != actor {
		return nil, response.Forbidden("error.forbidden").WithMsg("只能维护自己主题的译文")
	}
	target, err := langtag.Normalize(lang)
	if err != nil {
		return nil, badReq("目标语言必须使用 BCP 47 格式（如 en、zh-Hans）")
	}
	if err := validateTranslation(t.ContentLang, target, f.Title, f.Content); err != nil {
		return nil, err
	}
	row, err := SaveTranslationRecord(ctx, s.db, t.ID, target, f.Title, f.Content, "manual", actor, t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	v := toTranslationView(row, t.ContentLang, t.UpdatedAt)
	return &v, nil
}

// SaveTranslationRecord 写入或更新一条译文（供人工接口与 AI 翻译复用）。
// 原文不改；provider 记录来源（manual / ai），人工保存会覆盖 AI 译文。
func SaveTranslationRecord(ctx context.Context, db *gorm.DB, topicID idgen.ID, targetLang, title, content,
	provider string, translator idgen.ID, sourceUpdatedAt time.Time) (*Translation, error) {
	var row Translation
	err := db.WithContext(ctx).Where("topic_id = ? AND target_lang = ?", int64(topicID), targetLang).
		Take(&row).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		row = Translation{
			TopicID:         topicID,
			TargetLang:      targetLang,
			Title:           strings.TrimSpace(title),
			Content:         content,
			Status:          translationTranslated,
			Provider:        provider,
			SourceUpdatedAt: sourceUpdatedAt,
			TranslatorID:    translator,
		}
		if err := db.WithContext(ctx).Create(&row).Error; err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	default:
		row.Title = strings.TrimSpace(title)
		row.Content = content
		row.Status = translationTranslated
		row.Provider = provider
		row.SourceUpdatedAt = sourceUpdatedAt
		row.TranslatorID = translator
		if err := db.WithContext(ctx).Save(&row).Error; err != nil {
			return nil, err
		}
	}
	return &row, nil
}

// DeleteTranslation 删除译文；仅主题作者或超管。
func (s *Service) DeleteTranslation(ctx context.Context, topicID idgen.ID, lang string, actor idgen.ID, super bool) error {
	t, err := s.get(ctx, topicID)
	if err != nil {
		return err
	}
	if !super && t.AuthorID != actor {
		return response.Forbidden("error.forbidden").WithMsg("只能维护自己主题的译文")
	}
	target, err := langtag.Normalize(lang)
	if err != nil {
		return badReq("目标语言必须使用 BCP 47 格式")
	}
	res := s.db.WithContext(ctx).Where("topic_id = ? AND target_lang = ?", int64(topicID), target).
		Delete(&Translation{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return response.NotFound("error.not_found")
	}
	return nil
}

// PublicTranslation 游客读取某语言的译文；主题不可见或译文不存在均 404。
func (s *Service) PublicTranslation(ctx context.Context, topicID idgen.ID, lang string) (*TranslationView, error) {
	target, err := langtag.Normalize(lang)
	if err != nil || target == "" {
		return nil, badReq("lang 必须是 BCP 47 语言标签")
	}
	var t Topic
	if err := s.publicBase(ctx).Where("id = ?", int64(topicID)).First(&t).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.NotFound("error.not_found")
		}
		return nil, err
	}
	var row Translation
	if err := s.db.WithContext(ctx).Where("topic_id = ? AND target_lang = ?", int64(topicID), target).
		Take(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.NotFound("error.not_found")
		}
		return nil, err
	}
	v := toTranslationView(&row, t.ContentLang, t.UpdatedAt)
	return &v, nil
}

// ListTranslations GET /topics/:id/translations
func (h *Handler) ListTranslations(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	list, err := h.svc.ListTranslations(c.Request.Context(), id)
	respond(c, list, err)
}

// UpsertTranslation PUT /topics/:id/translations/:lang
func (h *Handler) UpsertTranslation(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	var f TranslationForm
	if !response.BindJSON(c, &f) {
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	v, err := h.svc.UpsertTranslation(c.Request.Context(), id, c.Param("lang"), f, cl.UserID, cl.Super)
	respond(c, v, err)
}

// DeleteTranslation DELETE /topics/:id/translations/:lang
func (h *Handler) DeleteTranslation(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	respond(c, nil, h.svc.DeleteTranslation(c.Request.Context(), id, c.Param("lang"), cl.UserID, cl.Super))
}

// PublicTranslation GET /public/topics/:id/translations?lang=en
func (h *Handler) PublicTranslation(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}
	v, err := h.svc.PublicTranslation(c.Request.Context(), id, c.Query("lang"))
	respond(c, v, err)
}
