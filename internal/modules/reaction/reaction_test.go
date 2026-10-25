package reaction

import (
	"testing"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
	"nexforum--git/pkg/idgen"
)

func TestParseTarget(t *testing.T) {
	tt, id, err := parseTarget("  TOPIC ", " 123 ")
	if err != nil {
		t.Fatalf("parseTarget valid: %v", err)
	}
	if tt != TargetTopic || id != idgen.ID(123) {
		t.Fatalf("got %q %d", tt, id)
	}
	if tt, _, err := parseTarget(" Reply ", "456"); err != nil || tt != TargetReply {
		t.Fatalf("reply normalize = %q, %v", tt, err)
	}

	bad := []struct{ typ, id string }{
		{"", "1"},
		{"article", "1"},
		{"topic", ""},
		{"topic", "0"},
		{"topic", "not-a-number"},
		{"reply", "-1"},
	}
	for _, c := range bad {
		if _, _, err := parseTarget(c.typ, c.id); err == nil {
			t.Errorf("parseTarget(%q,%q) should fail", c.typ, c.id)
		}
	}
}

func TestParseKind(t *testing.T) {
	if k, err := parseKind(" LIKE "); err != nil || k != KindLike {
		t.Fatalf("normalize kind = %q, %v", k, err)
	}
	if k, err := parseKind(""); err != nil || k != KindLike {
		t.Fatalf("empty kind should default to like, got %q, %v", k, err)
	}
	for _, raw := range []string{"wow", "celebrate", "idea", "love"} {
		if k, err := parseKind(raw); err != nil || k != raw {
			t.Errorf("parseKind(%q) = %q, %v", raw, k, err)
		}
	}
	for _, raw := range []string{"clap", "like2", "赞"} {
		if _, err := parseKind(raw); err == nil {
			t.Errorf("parseKind(%q) should fail", raw)
		}
	}
}

func TestAggregate(t *testing.T) {
	total, kinds := aggregate([]kindCount{{Kind: "like", N: 3}, {Kind: "LIKE", N: 2}})
	if total != 5 || kinds[KindLike] != 5 {
		t.Fatalf("total=%d kinds=%v", total, kinds)
	}
	// 没有记录时也返回已知 kind 的 0 值。
	total, kinds = aggregate(nil)
	if total != 0 || kinds[KindLike] != 0 {
		t.Fatalf("empty aggregate = %d %v", total, kinds)
	}
	// 未知 kind 不计入总数。
	total, kinds = aggregate([]kindCount{{Kind: "unknown", N: 9}})
	if total != 0 || kinds[KindLike] != 0 {
		t.Fatalf("unknown kind aggregate = %d %v", total, kinds)
	}
	// 5 类互动都能聚合。
	total, kinds = aggregate([]kindCount{{Kind: "like", N: 1}, {Kind: "wow", N: 2}, {Kind: "celebrate", N: 3}, {Kind: "idea", N: 4}, {Kind: "love", N: 5}})
	if total != 15 || len(kinds) != 5 || kinds[KindLove] != 5 || kinds[KindCelebrate] != 3 {
		t.Fatalf("multi kind aggregate = %d %v", total, kinds)
	}
}

func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	api := e.Group("/api/v1")
	d := &core.Deps{Public: e.Group("/api/v1")}
	module{}.Register(api, d)
}
