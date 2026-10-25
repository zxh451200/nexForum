package aiassist

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/gin-gonic/gin"

	"nexforum--git/core/auth"
	"nexforum--git/core/response"
	"nexforum--git/internal/modules/internal/langtag"
	"nexforum--git/pkg/idgen"
)

type WriteSuggestion struct {
	UsageID  idgen.ID `json:"usageId"`
	Titles   []string `json:"titles"`
	Body     string   `json:"body"`
	Provider string   `json:"provider"`
}

type writePayload struct {
	Titles []string `json:"titles"`
	Body   string   `json:"body"`
}

func parseWriteJSON(raw string) (*writePayload, error) {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "```") {
		if i := strings.Index(raw, "\n"); i >= 0 {
			raw = raw[i+1:]
		}
		raw = strings.TrimSuffix(strings.TrimSpace(raw), "```")
	}
	var p writePayload
	if err := json.Unmarshal([]byte(strings.TrimSpace(raw)), &p); err != nil {
		return nil, err
	}
	out := make([]string, 0, 3)
	for _, t := range p.Titles {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		out = append(out, clipText(t, 255))
		if len(out) == 3 {
			break
		}
	}
	body := strings.TrimSpace(p.Body)
	if len(out) == 0 || len([]rune(body)) < 20 || strings.EqualFold(body, "markdown") {
		return nil, errors.New("empty write suggestion")
	}
	return &writePayload{Titles: out, Body: clipText(body, 6000)}, nil
}

func buildWritePrompt(lang, title, content, direction string) (system, prompt string) {
	system = "You are an experienced forum editor. Based on the draft and direction, write 3 candidate titles and one body draft. " +
		"Keep the author's facts; do not invent citations or links. Output strict JSON " +
		`{"titles":["...","...","..."],"body":"<the full draft text here>"} and nothing else.` +
		" Titles must be at most 60 characters. The body field must contain the actual draft text (2 short markdown paragraphs, at most 120 words), never the literal word \"markdown\". Write in the requested language."
	var b strings.Builder
	b.WriteString("Language: " + lang + "\n")
	if title != "" {
		b.WriteString("Current title: " + title + "\n")
	}
	if content != "" {
		b.WriteString("Current draft:\n" + clipText(content, 4000) + "\n")
	}
	if direction != "" {
		b.WriteString("Direction: " + direction + "\n")
	}
	return system, b.String()
}

// SuggestWriting 为发帖页提供标题候选与正文草稿；不落库，只返回文本。
func (s *Service) SuggestWriting(ctx context.Context, uid idgen.ID, title, content, direction, lang string) (*WriteSuggestion, error) {
	title = strings.TrimSpace(title)
	content = strings.TrimSpace(content)
	direction = strings.TrimSpace(direction)
	if title == "" && content == "" && direction == "" {
		return nil, response.BadRequest("error.bad_request").WithMsg("请至少填写标题、正文或写作方向")
	}
	target, err := langtag.Normalize(lang)
	if err != nil {
		return nil, response.BadRequest("error.bad_request").WithMsg("语言必须使用 BCP 47 格式")
	}
	if target == "" {
		target = "zh-CN"
	}
	system, prompt := buildWritePrompt(target, clipText(title, 255), content, clipText(direction, 500))
	ans, err := s.Ask(ctx, uid, "write", system, prompt, 2000)
	if err != nil {
		return nil, err
	}
	p, err := parseWriteJSON(ans.Content)
	if err != nil {
		// 模型偶尔返回带说明文字/截断的 JSON：用更严格的提示重试一次。
		if ans2, err2 := s.Ask(ctx, uid, "write", system, prompt+"\nReturn ONLY minified JSON. No prose.", 2000); err2 == nil {
			p, err = parseWriteJSON(ans2.Content)
		}
	}
	if err != nil {
		return nil, response.New(502, "ai.upstream").WithMsg("AI 返回的写作建议格式无效，请重试")
	}
	return &WriteSuggestion{UsageID: ans.UsageID, Titles: p.Titles, Body: p.Body, Provider: "ai"}, nil
}

// WriteSuggestion POST /assistant/write-suggestion
func (h *Handler) WriteSuggestion(c *gin.Context) {
	var body struct {
		Title     string `json:"title" binding:"max=255"`
		Content   string `json:"content" binding:"max=20000"`
		Direction string `json:"direction" binding:"max=500"`
		Lang      string `json:"lang" binding:"max=35"`
	}
	if !response.BindJSON(c, &body) {
		return
	}
	cl := auth.ClaimsFrom(c)
	if cl == nil {
		response.Fail(c, response.Unauthorized("error.unauthorized"))
		return
	}
	v, err := h.svc.SuggestWriting(c.Request.Context(), cl.UserID, body.Title, body.Content, body.Direction, body.Lang)
	respond(c, v, err)
}
