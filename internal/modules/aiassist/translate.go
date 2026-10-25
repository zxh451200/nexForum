package aiassist

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nexforum--git/core/auth"
	"nexforum--git/core/response"
	"nexforum--git/internal/modules/internal/langtag"
	"nexforum--git/internal/modules/topic"
	"nexforum--git/pkg/idgen"
)

// TranslateResult 是 AI 翻译结果的返回结构。
type TranslateResult struct {
	UsageID  idgen.ID `json:"usageId"`
	Lang     string   `json:"lang"`
	Title    string   `json:"title"`
	Content  string   `json:"content"`
	Provider string   `json:"provider"`
	Status   string   `json:"status"`
}

type translationPayload struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

// parseTranslationJSON 容忍 ```json 围栏，并拒绝空字段。
func parseTranslationJSON(s string) (*translationPayload, error) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		if i := strings.Index(s, "\n"); i >= 0 {
			s = s[i+1:]
		}
		s = strings.TrimSuffix(strings.TrimSpace(s), "```")
	}
	var p translationPayload
	if err := json.Unmarshal([]byte(strings.TrimSpace(s)), &p); err != nil {
		return nil, err
	}
	p.Title = strings.TrimSpace(p.Title)
	p.Content = strings.TrimSpace(p.Content)
	if p.Title == "" || p.Content == "" {
		return nil, errors.New("empty translation fields")
	}
	return &p, nil
}

func buildTranslatePrompt(target string, t *topic.Topic) (system, user string) {
	system = "You are a professional translator. Translate the forum topic into the target language. " +
		"Preserve markdown structure, code blocks, URLs and inline code exactly. " +
		`Output strict JSON {"title":"...","content":"..."} and nothing else.`
	var b strings.Builder
	b.WriteString("Target language: " + target + "\n")
	b.WriteString("Title: " + t.Title + "\n")
	b.WriteString("Content:\n" + clipText(t.Content, 6000))
	return system, b.String()
}

// TranslateTopic 调用模型生成译文并写入译文表（provider=ai）。
func (s *Service) TranslateTopic(ctx context.Context, uid idgen.ID, super bool,
	topicID idgen.ID, lang string) (*TranslateResult, error) {
	var t topic.Topic
	err := s.db.WithContext(ctx).Model(&topic.Topic{}).Where("id = ?", int64(topicID)).Take(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, response.NotFound("error.not_found")
	}
	if err != nil {
		return nil, err
	}
	if !super && t.AuthorID != uid {
		return nil, response.Forbidden("error.forbidden").WithMsg("只能翻译自己的主题")
	}
	target, err := langtag.Normalize(lang)
	if err != nil || target == "" {
		return nil, response.BadRequest("error.bad_request").WithMsg("目标语言必须使用 BCP 47 格式")
	}
	if t.ContentLang != "" && target == t.ContentLang {
		return nil, response.BadRequest("error.bad_request").WithMsg("译文语言不能与原文语言相同")
	}
	system, prompt := buildTranslatePrompt(target, &t)
	ans, err := s.Ask(ctx, uid, "translate", system, prompt, 1024)
	if err != nil {
		return nil, err
	}
	p, err := parseTranslationJSON(ans.Content)
	if err != nil {
		return nil, response.New(502, "ai.upstream").WithMsg("AI 返回的译文格式无效，请重试")
	}
	rec, err := topic.SaveTranslationRecord(ctx, s.db, t.ID, target, p.Title, p.Content, "ai", uid, t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &TranslateResult{
		UsageID: ans.UsageID,
		Lang:    rec.TargetLang, Title: rec.Title, Content: rec.Content,
		Provider: rec.Provider, Status: rec.Status,
	}, nil
}

// TranslateTopic POST /assistant/translate-topic，请求体 {"topicId":"...","targetLang":"en"}
func (h *Handler) TranslateTopic(c *gin.Context) {
	var body struct {
		TopicID    string `json:"topicId" binding:"required"`
		TargetLang string `json:"targetLang" binding:"required"`
	}
	if !response.BindJSON(c, &body) {
		return
	}
	topicID, err := idgen.Parse(body.TopicID)
	if err != nil || topicID == 0 {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	v, err := h.svc.TranslateTopic(c.Request.Context(), cl.UserID, cl.Super, topicID, body.TargetLang)
	respond(c, v, err)
}
