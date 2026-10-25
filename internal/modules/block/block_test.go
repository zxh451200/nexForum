package block

import (
	"context"
	"errors"
	"testing"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
	"nexforum--git/core/response"
)

func TestParseUserID(t *testing.T) {
	got, err := parseUserID(" 123 ")
	if err != nil || got != 123 {
		t.Fatalf("valid parse = %d, %v", got, err)
	}
	for _, raw := range []string{"", "0", "-1", "abc"} {
		if _, err := parseUserID(raw); err == nil {
			t.Errorf("parseUserID(%q) should fail", raw)
		}
	}
}

func TestAddRejectsSelf(t *testing.T) {
	svc := &Service{} // 自屏蔽在访问数据库前返回，可用空 Service 验证
	_, err := svc.Add(context.Background(), 100, 100)
	var e *response.Error
	if !errors.As(err, &e) || e.Status != 400 || e.Msg != "不能屏蔽自己" {
		t.Fatalf("self block error = %#v", err)
	}
}

func TestBlockedIDsEmpty(t *testing.T) {
	got, err := BlockedIDs(context.Background(), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("empty blocked set = %#v", got)
	}
}

func TestBlockedSet(t *testing.T) {
	got := blockedSet([]int64{3, -1, 0, 3, 5})
	if len(got) != 2 || !got[3] || !got[5] {
		t.Fatalf("blockedSet = %#v", got)
	}
}

func TestMenuItems(t *testing.T) {
	items := menuItems()
	if len(items) != 1 {
		t.Fatalf("menu items = %d", len(items))
	}
	item := items[0]
	if item.Code != "blocks:view" || item.Title != "block.menu" || item.Icon != "Ban" ||
		item.Path != "/blocks" || item.Component != "blocks/BlocksPage" ||
		item.Sort != 130 || item.Perm != "" {
		t.Fatalf("unexpected menu item: %#v", item)
	}
}

func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	api := e.Group("/api/v1")
	d := &core.Deps{Public: e.Group("/api/v1")}
	module{}.Register(api, d)
}
