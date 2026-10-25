package appeal

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
	"nexforum--git/core/response"
	"nexforum--git/internal/modules/report"
	"nexforum--git/pkg/idgen"
)

// wantBadRequest 断言错误是 400。
func wantBadRequest(t *testing.T, err error) {
	t.Helper()
	var e *response.Error
	if !errors.As(err, &e) {
		t.Fatalf("error = %v, want *response.Error", err)
	}
	if e.Status != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (%v)", e.Status, err)
	}
}

func TestCanAppealEligibility(t *testing.T) {
	author := idgen.ID(42)
	target := &targetInfo{AuthorID: author}
	cases := []struct {
		name string
		rep  *report.Report
		tgt  *targetInfo
		me   idgen.ID
		want bool
	}{
		{"resolved hide by author", &report.Report{Status: report.StatusResolved, ActionTaken: report.ActionHide}, target, author, true},
		{"resolved delete by author", &report.Report{Status: report.StatusResolved, ActionTaken: report.ActionDelete}, target, author, true},
		{"pending report", &report.Report{Status: report.StatusPending, ActionTaken: report.ActionHide}, target, author, false},
		{"rejected report", &report.Report{Status: report.StatusRejected, ActionTaken: report.ActionDelete}, target, author, false},
		{"none action", &report.Report{Status: report.StatusResolved, ActionTaken: report.ActionNone}, target, author, false},
		{"not target author", &report.Report{Status: report.StatusResolved, ActionTaken: report.ActionHide}, target, idgen.ID(7), false},
		{"missing target", &report.Report{Status: report.StatusResolved, ActionTaken: report.ActionHide}, nil, author, false},
		{"nil report", nil, target, author, false},
		{"anonymous actor", &report.Report{Status: report.StatusResolved, ActionTaken: report.ActionHide}, target, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := canAppeal(tc.rep, tc.tgt, tc.me); got != tc.want {
				t.Fatalf("canAppeal = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestValidateReason(t *testing.T) {
	if _, err := validateReason(strings.Repeat("字", minReasonRunes)); err != nil {
		t.Fatalf("10 runes should pass: %v", err)
	}
	if got, err := validateReason("  " + strings.Repeat("字", minReasonRunes) + "  "); err != nil || got != strings.Repeat("字", minReasonRunes) {
		t.Fatalf("trimmed reason = %q, err = %v", got, err)
	}
	wantBadRequest(t, mustErr(validateReason(strings.Repeat("字", minReasonRunes-1))))
	wantBadRequest(t, mustErr(validateReason("     ")))
	wantBadRequest(t, mustErr(validateReason(strings.Repeat("字", maxReasonRunes+1))))
	if _, err := validateReason(strings.Repeat("字", maxReasonRunes)); err != nil {
		t.Fatalf("2000 runes should pass: %v", err)
	}
}

func mustErr(_ string, err error) error { return err }

func TestDecisionStatusMapping(t *testing.T) {
	if decisionStatus[DecisionAccept] != StatusAccepted {
		t.Error("accept should map to accepted")
	}
	if decisionStatus[DecisionReject] != StatusRejected {
		t.Error("reject should map to rejected")
	}
	for _, bad := range []string{"", "resolve", "ACCEPT", "delete"} {
		if _, ok := decisionStatus[bad]; ok {
			t.Errorf("%q must not be accepted as decision", bad)
		}
	}
}

func TestRestoreHelpers(t *testing.T) {
	for _, action := range []string{report.ActionHide, report.ActionDelete} {
		if !actionRestoresContent(action) {
			t.Errorf("%q should be appealable/restorable", action)
		}
	}
	for _, action := range []string{report.ActionNone, "", "purge"} {
		if actionRestoresContent(action) {
			t.Errorf("%q must not be restored", action)
		}
	}
	for _, status := range []string{statusHidden, statusDeleted} {
		if !restorableStatus(status) {
			t.Errorf("%q should be restorable", status)
		}
	}
	for _, status := range []string{statusPublished, "draft", ""} {
		if restorableStatus(status) {
			t.Errorf("%q must not be rewritten", status)
		}
	}
}

func TestValidListStatus(t *testing.T) {
	for _, s := range []string{"", StatusPending, StatusAccepted, StatusRejected} {
		if !validListStatus(s) {
			t.Errorf("%q should be a valid filter", s)
		}
	}
	for _, s := range []string{"resolved", "Pending", "all", "pending OR 1=1"} {
		if validListStatus(s) {
			t.Errorf("%q must be rejected", s)
		}
	}
}

func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	api := e.Group("/api/v1")
	noop := func(c *gin.Context) {}
	// 模拟 report 模块已注册的相邻路由，确认 /reports/:id/appeal 可共存。
	api.GET("/reports/:id", noop)
	api.POST("/reports/:id/decide", noop)
	module{}.Register(api, &core.Deps{})

	want := map[string]bool{
		"POST /api/v1/reports/:id/appeal":        false,
		"GET /api/v1/report-appeals/candidates":  false,
		"GET /api/v1/report-appeals/mine":        false,
		"GET /api/v1/report-appeals":             false,
		"POST /api/v1/report-appeals/:id/decide": false,
	}
	for _, r := range e.Routes() {
		key := r.Method + " " + r.Path
		if _, ok := want[key]; ok {
			want[key] = true
		}
	}
	for route, found := range want {
		if !found {
			t.Errorf("route %s not registered", route)
		}
	}
}

func TestModuleName(t *testing.T) {
	if got := (module{}).Name(); got != "appeal" {
		t.Fatalf("module name = %q", got)
	}
}

func TestMenuItems(t *testing.T) {
	items := menuItems()
	if len(items) != 1 {
		t.Fatalf("menu items = %d, want 1", len(items))
	}
	it := items[0]
	if it.Code != "appeal:view" || it.Type != "menu" {
		t.Errorf("code/type = %q/%q", it.Code, it.Type)
	}
	if it.Title != "appeal.menu" || it.Icon != "Scale" {
		t.Errorf("title/icon = %q/%q", it.Title, it.Icon)
	}
	if it.Path != "/appeals" || it.Component != "appeals/AppealsPage" {
		t.Errorf("path/component = %q/%q", it.Path, it.Component)
	}
	if it.Sort != 145 || it.Perm != "" || it.Parent != "" {
		t.Errorf("sort/perm/parent = %d/%q/%q", it.Sort, it.Perm, it.Parent)
	}
}
