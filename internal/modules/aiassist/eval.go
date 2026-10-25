package aiassist

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gin-gonic/gin"

	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
)

const (
	evalKindRAG      = "rag"
	evalKindModerate = "moderate"
	evalMaxCases     = 20
)

var evalKinds = map[string]bool{evalKindRAG: true, evalKindModerate: true}

func validateEvalKind(kind string) error {
	if !evalKinds[kind] {
		return response.BadRequest("error.bad_request").WithMsg("不支持的评测类型（rag|moderate）")
	}
	return nil
}

type ragExpect struct {
	NoAnswer     *bool `json:"noAnswer"`
	HasCitations *bool `json:"hasCitations"`
}

type moderateExpect struct {
	Risk string `json:"risk"`
}

// judgeRAG 按期望判定 RAG 结果是否通过。
func judgeRAG(expect ragExpect, res *RAGAnswer) (bool, string) {
	if res == nil {
		return false, "no result"
	}
	if expect.NoAnswer != nil && res.NoAnswer != *expect.NoAnswer {
		return false, "noAnswer mismatch"
	}
	if expect.HasCitations != nil {
		has := len(res.Citations) > 0
		if has != *expect.HasCitations {
			return false, "citation presence mismatch"
		}
	}
	return true, "ok"
}

// judgeModerate 判定风险等级是否符合期望。
func judgeModerate(expect moderateExpect, got *ModerationSuggestion) (bool, string) {
	if got == nil {
		return false, "no result"
	}
	if expect.Risk != "" && got.Risk != expect.Risk {
		return false, "risk mismatch: got " + got.Risk
	}
	return true, "ok"
}

// EvalResult 是单个用例的结果。
type EvalResult struct {
	CaseID    idgen.ID `json:"caseId"`
	Name      string   `json:"name"`
	Passed    bool     `json:"passed"`
	Detail    string   `json:"detail"`
	LatencyMs int      `json:"latencyMs"`
}

// RunSummary 是一次评测的汇总。
type RunSummary struct {
	Total   int          `json:"total"`
	Passed  int          `json:"passed"`
	Failed  int          `json:"failed"`
	Results []EvalResult `json:"results"`
}

// EvalCaseView 是对外的用例表示（JSON 字段保持结构化）。
type EvalCaseView struct {
	ID      idgen.ID        `json:"id"`
	Name    string          `json:"name"`
	Kind    string          `json:"kind"`
	Input   json.RawMessage `json:"input"`
	Expect  json.RawMessage `json:"expect"`
	Enabled bool            `json:"enabled"`
}

func (s *Service) CreateEvalCase(ctx context.Context, name, kind string, input, expect any, enabled bool) (*EvalCaseView, error) {
	if err := validateEvalKind(kind); err != nil {
		return nil, err
	}
	in, err := json.Marshal(input)
	if err != nil {
		return nil, response.BadRequest("error.bad_request").WithMsg("input 必须是合法 JSON")
	}
	ex, err := json.Marshal(expect)
	if err != nil {
		return nil, response.BadRequest("error.bad_request").WithMsg("expect 必须是合法 JSON")
	}
	c := &EvalCase{Name: clipText(name, 100), Kind: kind, Input: string(in), Expect: string(ex), Enabled: enabled}
	if err := s.db.WithContext(ctx).Create(c).Error; err != nil {
		return nil, err
	}
	return &EvalCaseView{ID: c.ID, Name: c.Name, Kind: c.Kind, Input: in, Expect: ex, Enabled: c.Enabled}, nil
}

func (s *Service) ListEvalCases(ctx context.Context) ([]EvalCaseView, error) {
	var rows []EvalCase
	if err := s.db.WithContext(ctx).Order("id DESC").Limit(100).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]EvalCaseView, len(rows))
	for i := range rows {
		out[i] = EvalCaseView{
			ID: rows[i].ID, Name: rows[i].Name, Kind: rows[i].Kind,
			Input: json.RawMessage(rows[i].Input), Expect: json.RawMessage(rows[i].Expect), Enabled: rows[i].Enabled,
		}
	}
	return out, nil
}

func (s *Service) DeleteEvalCase(ctx context.Context, id idgen.ID) error {
	res := s.db.WithContext(ctx).Where("id = ?", int64(id)).Delete(&EvalCase{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return response.NotFound("error.not_found")
	}
	return nil
}

func (s *Service) runEvalCase(ctx context.Context, uid idgen.ID, c *EvalCase) (bool, string) {
	switch c.Kind {
	case evalKindRAG:
		var in struct {
			Question string `json:"question"`
		}
		var ex ragExpect
		if json.Unmarshal([]byte(c.Input), &in) != nil || json.Unmarshal([]byte(c.Expect), &ex) != nil {
			return false, "bad case json"
		}
		res, err := s.AskQuestion(ctx, uid, in.Question)
		if err != nil {
			return false, "ask failed: " + classifyAIError(err)
		}
		return judgeRAG(ex, res)
	case evalKindModerate:
		var in struct {
			Title   string `json:"title"`
			Content string `json:"content"`
		}
		var ex moderateExpect
		if json.Unmarshal([]byte(c.Input), &in) != nil || json.Unmarshal([]byte(c.Expect), &ex) != nil {
			return false, "bad case json"
		}
		res, err := s.ReviewContent(ctx, uid, in.Title, in.Content)
		if err != nil {
			return false, "moderate failed: " + classifyAIError(err)
		}
		return judgeModerate(ex, res)
	default:
		return false, "unsupported kind"
	}
}

// RunEval 依次运行启用的用例并落运行记录（最多 20 条）。
func (s *Service) RunEval(ctx context.Context, uid idgen.ID) (*RunSummary, error) {
	var cases []EvalCase
	if err := s.db.WithContext(ctx).Where("enabled = ?", true).
		Order("id ASC").Limit(evalMaxCases).Find(&cases).Error; err != nil {
		return nil, err
	}
	sum := &RunSummary{Results: make([]EvalResult, 0, len(cases))}
	for i := range cases {
		start := time.Now()
		passed, detail := s.runEvalCase(ctx, uid, &cases[i])
		latency := int(time.Since(start).Milliseconds())
		sum.Total++
		if passed {
			sum.Passed++
		} else {
			sum.Failed++
		}
		sum.Results = append(sum.Results, EvalResult{
			CaseID: cases[i].ID, Name: cases[i].Name, Passed: passed, Detail: clipText(detail, 500), LatencyMs: latency,
		})
		_ = s.db.WithContext(ctx).Create(&EvalRun{
			CaseID: cases[i].ID, UserID: uid, Passed: passed,
			Detail: clipText(detail, 500), LatencyMs: latency,
		}).Error
	}
	return sum, nil
}

// CreateEvalCase POST /ai-eval/cases
func (h *Handler) CreateEvalCase(c *gin.Context) {
	var body struct {
		Name    string `json:"name" binding:"required,max=100"`
		Kind    string `json:"kind" binding:"required"`
		Input   any    `json:"input" binding:"required"`
		Expect  any    `json:"expect" binding:"required"`
		Enabled *bool  `json:"enabled"`
	}
	if !response.BindJSON(c, &body) {
		return
	}
	enabled := true
	if body.Enabled != nil {
		enabled = *body.Enabled
	}
	v, err := h.svc.CreateEvalCase(c.Request.Context(), body.Name, body.Kind, body.Input, body.Expect, enabled)
	respond(c, v, err)
}

// ListEvalCases GET /ai-eval/cases
func (h *Handler) ListEvalCases(c *gin.Context) {
	list, err := h.svc.ListEvalCases(c.Request.Context())
	respond(c, list, err)
}

// DeleteEvalCase DELETE /ai-eval/cases/:id
func (h *Handler) DeleteEvalCase(c *gin.Context) {
	id, err := idgen.Parse(c.Param("id"))
	if err != nil || id == 0 {
		response.Fail(c, response.BadRequest("error.bad_request"))
		return
	}
	respond(c, nil, h.svc.DeleteEvalCase(c.Request.Context(), id))
}

// RunEval POST /ai-eval/run
func (h *Handler) RunEval(c *gin.Context) {
	cl := authClaims(c)
	if cl == 0 {
		return
	}
	sum, err := h.svc.RunEval(c.Request.Context(), cl)
	respond(c, sum, err)
}
