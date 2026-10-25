package publicportal

import (
	"strings"
	"testing"

	"gorm.io/gorm"

	"nexforum--git/internal/modules/topic"
	"nexforum--git/pkg/idgen"
)

func TestMergedRedirect(t *testing.T) {
	cases := []struct {
		name       string
		status     string
		mergedInto int64
		wantTarget idgen.ID
		want       bool
	}{
		{"merged", statusMerged, 42, 42, true},
		{"published", "published", 0, 0, false},
		{"merged without target", statusMerged, 0, 0, false},
		{"deleted with target", "deleted", 42, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target, ok := mergedRedirect(tc.status, tc.mergedInto)
			if target != tc.wantTarget || ok != tc.want {
				t.Fatalf("mergedRedirect(%q,%d) = %d,%v want %d,%v",
					tc.status, tc.mergedInto, target, ok, tc.wantTarget, tc.want)
			}
		})
	}
}

// TestMergedIntoQuery 确认在不存在的模型字段上也只生成最小列查询（DryRun，不连库）。
func TestMergedIntoQuery(t *testing.T) {
	db := newScopeTestDB(t)
	var row struct {
		Status     string
		MergedInto int64
	}
	stmt := db.Model(&topic.Topic{}).
		Select("status, merged_into").
		Where("id = ?", int64(7)).
		Session(&gorm.Session{DryRun: true}).
		Take(&row).Statement
	sql := stmt.SQL.String()
	for _, want := range []string{"SELECT status, merged_into", "FROM `topic`", "id = ?"} {
		if !strings.Contains(sql, want) {
			t.Errorf("mergedInto SQL missing %q: %s", want, sql)
		}
	}
}
