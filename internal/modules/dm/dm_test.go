package dm

import (
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

func TestValidateContent(t *testing.T) {
	if got, err := validateContent("  hello  "); err != nil || got != "hello" {
		t.Errorf("trim = %q, %v", got, err)
	}
	if _, err := validateContent("   "); err == nil {
		t.Error("empty should fail")
	}
	long := strings.Repeat("字", maxContent+1)
	if _, err := validateContent(long); err == nil {
		t.Error("too long should fail")
	}
}

func TestDedupeIDs(t *testing.T) {
	got := dedupeIDs([]int64{3, 1, 3, 0, 2, 1})
	want := []int64{3, 1, 2}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	api := e.Group("/api/v1")
	d := &core.Deps{Public: e.Group("/api/v1")}
	module{}.Register(api, d)
}
