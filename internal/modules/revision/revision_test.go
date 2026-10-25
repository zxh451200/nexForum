package revision

import (
	"context"
	"testing"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
	"nexforum--git/pkg/idgen"
)

func TestChangedDetectsEachField(t *testing.T) {
	cases := []struct {
		name                   string
		oldTitle, newTitle     string
		oldContent, newContent string
		oldStatus, newStatus   string
		want                   bool
	}{
		{"unchanged", "标题", "标题", "正文", "正文", "published", "published", false},
		{"title", "旧标题", "新标题", "正文", "正文", "published", "published", true},
		{"content", "标题", "标题", "旧正文", "新正文", "published", "published", true},
		{"status", "标题", "标题", "正文", "正文", "draft", "published", true},
		{"all empty", "", "", "", "", "", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Changed(tc.oldTitle, tc.newTitle, tc.oldContent, tc.newContent, tc.oldStatus, tc.newStatus); got != tc.want {
				t.Fatalf("Changed() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestChangedReplyUsesContentAndStatus(t *testing.T) {
	if Changed("", "", "相同正文", "相同正文", "published", "published") {
		t.Fatal("reply 标题固定为空，正文/状态未变时不应记录")
	}
	if !Changed("", "", "旧正文", "新正文", "published", "published") {
		t.Fatal("reply 正文变化应记录")
	}
	if !Changed("", "", "正文", "正文", "published", "hidden") {
		t.Fatal("reply 状态变化应记录")
	}
}

func TestValidTargetWhitelist(t *testing.T) {
	cases := map[string]bool{
		TargetTopic: true,
		TargetReply: true,
		"":          false,
		"category":  false,
		"Topic":     false,
		"topic ":    false,
	}
	for target, want := range cases {
		if got := ValidTarget(target); got != want {
			t.Errorf("ValidTarget(%q) = %v, want %v", target, got, want)
		}
	}
}

// nil db 用来验证非法参数在访问数据库之前就返回 nil。
func TestRecordSkipsInvalidInput(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name       string
		targetType string
		targetID   idgen.ID
		editorID   idgen.ID
	}{
		{"empty target type", "", 1, 1},
		{"unknown target type", "category", 1, 1},
		{"zero target id", TargetTopic, 0, 1},
		{"negative target id", TargetReply, -1, 1},
		{"zero editor id", TargetTopic, 1, 0},
		{"zero editor id reply", TargetReply, 1, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := Record(ctx, nil, tc.targetType, tc.targetID, tc.editorID, "标题", "正文", "published"); err != nil {
				t.Fatalf("非法参数应静默跳过, got %v", err)
			}
		})
	}
}

func TestRecordNilDBReturnsError(t *testing.T) {
	err := Record(context.Background(), nil, TargetTopic, 1, 2, "标题", "正文", "published")
	if err == nil {
		t.Fatal("参数合法但 db 为 nil 时应返回错误")
	}
}

func TestListInvalidInputReturnsEmpty(t *testing.T) {
	cases := []struct {
		name       string
		targetType string
		targetID   idgen.ID
	}{
		{"unknown type", "category", 1},
		{"zero id", TargetTopic, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			items, err := List(context.Background(), nil, tc.targetType, tc.targetID)
			if err != nil {
				t.Fatalf("非法参数不应报错, got %v", err)
			}
			if items == nil {
				t.Fatal("应返回空数组而不是 nil（保证 JSON 输出 []）")
			}
			if len(items) != 0 {
				t.Fatalf("应返回空数组, got %d 条", len(items))
			}
		})
	}
}

func TestModuleNameAndRegister(t *testing.T) {
	gin.SetMode(gin.TestMode)
	if got := (module{}).Name(); got != "revision" {
		t.Fatalf("Name() = %q, want revision", got)
	}
	e := gin.New()
	api := e.Group("/api/v1")
	(module{}).Register(api, &core.Deps{Public: e.Group("/api/v1")}) // 不应 panic
}
