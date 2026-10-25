package semantic

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"nexforum--git/core"
	"nexforum--git/core/response"
	"nexforum--git/pkg/idgen"
)

func TestContentHashStableAndNormalized(t *testing.T) {
	a := contentHash("Hello  World", "line one\nline two")
	b := contentHash(" Hello World ", "line one line two")
	if a != b {
		t.Fatalf("whitespace normalization failed: %s != %s", a, b)
	}
	if len(a) != 64 {
		t.Fatalf("hash length = %d, want 64", len(a))
	}
	if a == contentHash("Hello World", "line one line three") {
		t.Fatal("different content must have different hash")
	}
}

func TestIndexText(t *testing.T) {
	if got := indexText(" title ", " body "); got != "title\nbody" {
		t.Fatalf("indexText = %q", got)
	}
}

func TestNormalizeLimit(t *testing.T) {
	cases := []struct{ in, want int }{{0, 10}, {-1, 10}, {5, 5}, {51, 50}, {50, 50}}
	for _, tc := range cases {
		if got := normalizeLimit(tc.in, defaultLimit, maxLimit); got != tc.want {
			t.Fatalf("normalizeLimit(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestSnippetByRune(t *testing.T) {
	if got := snippet("a   b\n c", 120); got != "a b c" {
		t.Fatalf("snippet = %q", got)
	}
	got := snippet("你好世界", 2)
	if got != "你好…" {
		t.Fatalf("snippet = %q", got)
	}
	if got := snippet("anything", 0); got != "" {
		t.Fatalf("snippet(0) = %q", got)
	}
}

func TestResultJSONShape(t *testing.T) {
	b, err := json.Marshal(Result{
		Type: TargetTopic, ID: 42, TopicID: 42, Title: "t", Snippet: "s",
		AuthorID: 7, Score: 0.75,
	})
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{`"type":"topic"`, `"id":"42"`, `"topicId":"42"`, `"authorId":"7"`, `"score":0.75`} {
		if !strings.Contains(s, want) {
			t.Fatalf("result JSON missing %s: %s", want, s)
		}
	}
}

func TestModuleRegistersRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	api := e.Group("/api/v1")
	pub := e.Group("/api/v1")
	module{}.Register(api, &core.Deps{Public: pub, Log: zap.NewNop()})

	got := map[string]bool{}
	for _, r := range e.Routes() {
		got[r.Method+" "+r.Path] = true
	}
	for _, want := range []string{
		http.MethodPut + " /api/v1/semantic/topics/:id",
		http.MethodPost + " /api/v1/semantic/reindex",
		http.MethodGet + " /api/v1/search/semantic",
		http.MethodGet + " /api/v1/public/search/semantic",
	} {
		if !got[want] {
			t.Fatalf("route %s not registered; got %v", want, got)
		}
	}
}

func TestEnqueueRejectsZeroTopic(t *testing.T) {
	s := newService()
	if s.EnqueueTopic(nil, nil, idgen.ID(0)) {
		t.Fatal("zero topic id must not be enqueued")
	}
}

func TestSearchDisabledReturns503(t *testing.T) {
	for _, k := range []string{
		"NEXFORUM_EMBEDDING_BASE_URL", "NEXFORUM_EMBEDDING_API_KEY",
		"NEXFORUM_EMBEDDING_MODEL", "NEXFORUM_EMBEDDING_TIMEOUT_SECONDS",
	} {
		t.Setenv(k, "")
	}
	_, _, err := newService().Search(context.Background(), "hello", 10)
	var e *response.Error
	if !errors.As(err, &e) || e.Status != http.StatusServiceUnavailable || e.Key != "ai.disabled" {
		t.Fatalf("err = %v, want 503 ai.disabled", err)
	}
}

func TestSearchEmptyQueryIsBadRequest(t *testing.T) {
	_, _, err := newService().Search(context.Background(), "   ", 10)
	var e *response.Error
	if !errors.As(err, &e) || e.Status != http.StatusBadRequest {
		t.Fatalf("err = %v, want 400", err)
	}
}
