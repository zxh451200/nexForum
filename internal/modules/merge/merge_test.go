package merge

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
	"nexforum--git/core/auth"
	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
)

// wantBadRequest 断言错误是 400，且文案包含 want。
func wantBadRequest(t *testing.T, err error, want string) {
	t.Helper()
	var e *response.Error
	if !errors.As(err, &e) {
		t.Fatalf("error = %v, want *response.Error", err)
	}
	if e.Status != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (%v)", e.Status, err)
	}
	if !strings.Contains(e.Error(), want) {
		t.Fatalf("message = %q, want contains %q", e.Error(), want)
	}
}

func TestValidateMergeRejectsInvalid(t *testing.T) {
	source := topicState{ID: 1, Status: "published"}
	target := topicState{ID: 2, Status: "published"}
	cases := []struct {
		name          string
		source        topicState
		target        topicState
		sourceHasPoll bool
		want          string
	}{
		{"self merge", source, topicState{ID: 1, Status: "published"}, false, "不能合并到自身"},
		{"source deleted", topicState{ID: 1, Status: statusDeleted}, target, false, "源主题已删除"},
		{"target deleted", source, topicState{ID: 2, Status: statusDeleted}, false, "目标主题已删除"},
		{"target merged", source, topicState{ID: 2, Status: statusMerged}, false, "目标主题已被合并"},
		{"target has merged_into", source, topicState{ID: 2, Status: "published", MergedInto: 9}, false, "目标主题已被合并"},
		{"source has poll", source, target, true, "源主题包含投票"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wantBadRequest(t, validateMerge(tc.source, tc.target, tc.sourceHasPoll), tc.want)
		})
	}
}

func TestValidateMergeAccepts(t *testing.T) {
	if err := validateMerge(
		topicState{ID: 10, Status: "published"},
		topicState{ID: 20, Status: "published"},
		false,
	); err != nil {
		t.Fatalf("valid merge rejected: %v", err)
	}
}

// TestMergeResult 固定返回体的字段名与 movedReplies 计数。
func TestMergeResult(t *testing.T) {
	out := resultOf(idgen.ID(11), idgen.ID(22), 7)
	if out.SourceID != 11 || out.TargetID != 22 || out.MovedReplies != 7 {
		t.Fatalf("result = %+v", out)
	}
	b, err := json.Marshal(out)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	s := string(b)
	for _, want := range []string{`"sourceId":"11"`, `"targetId":"22"`, `"movedReplies":7`} {
		if !strings.Contains(s, want) {
			t.Errorf("json %s missing %s", s, want)
		}
	}
}

// TestRegisterRoutes 在无数据库环境下注册路由，并和 topic 模块已有路径共存。
func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	api := e.Group("/api/v1")
	noop := func(c *gin.Context) {}
	api.POST("/topics", noop)
	api.GET("/topics/:id", noop)
	module{}.Register(api, &core.Deps{})

	found := false
	for _, r := range e.Routes() {
		if r.Method == "POST" && r.Path == "/api/v1/topics/:id/merge" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("POST /api/v1/topics/:id/merge not registered")
	}
}

func TestModuleName(t *testing.T) {
	if got := (module{}).Name(); got != "merge" {
		t.Fatalf("module name = %q", got)
	}
}

// TestMenuSeed 固定菜单业务键、路径、组件与无 perm 的约定。
func TestMenuSeed(t *testing.T) {
	items := menuItems()
	if len(items) != 1 {
		t.Fatalf("menu items = %d, want 1", len(items))
	}
	it := items[0]
	if it.Code != "merge:view" || it.Type != "menu" {
		t.Errorf("code/type = %q/%q", it.Code, it.Type)
	}
	if it.Title != "merge.menu" || it.Icon != "Combine" {
		t.Errorf("title/icon = %q/%q", it.Title, it.Icon)
	}
	if it.Path != "/moderation" || it.Component != "merge/ModerationPage" {
		t.Errorf("path/component = %q/%q", it.Path, it.Component)
	}
	if it.Sort != 140 || it.Perm != "" || it.Parent != "" {
		t.Errorf("sort/perm/parent = %d/%q/%q", it.Sort, it.Perm, it.Parent)
	}
}

// TestSuperOnly 验证只有超管能进入合并处理器。
func TestSuperOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	withClaims := func(super bool) gin.HandlerFunc {
		return func(c *gin.Context) {
			auth.SetClaims(c, &auth.Claims{UserID: 1, TenantID: 1, Super: super})
			c.Next()
		}
	}
	h := func(c *gin.Context) { c.Status(http.StatusNoContent) }
	e.POST("/super", withClaims(true), superOnly(), h)
	e.POST("/normal", withClaims(false), superOnly(), h)

	post := func(path string) int {
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, nil))
		return w.Code
	}
	if got := post("/super"); got != http.StatusNoContent {
		t.Errorf("super status = %d, want 204", got)
	}
	if got := post("/normal"); got != http.StatusForbidden {
		t.Errorf("non-super status = %d, want 403", got)
	}
}
