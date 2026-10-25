package spam

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"nexforum--git/core/response"
	"nexforum--git/core/tenant"
	"nexforum--git/pkg/idgen"
)

// resetConfigForTest 清空进程级缓存，避免测试间串配置。
func resetConfigForTest() {
	configOnce = sync.Once{}
	cachedConfig = Config{}
}

// setEnv 设置反垃圾环境变量并清空进程级缓存；清理时再次清空，避免测试间串配置。
func setEnv(t *testing.T, enabled, maxLinks, words string) {
	t.Helper()
	t.Setenv(envEnabled, enabled)
	t.Setenv(envMaxLinks, maxLinks)
	t.Setenv(envBannedWords, words)
	resetConfigForTest()
	t.Cleanup(resetConfigForTest)
}

func requireSpamError(t *testing.T, err error, key string) {
	t.Helper()
	if err == nil {
		t.Fatalf("want spam error %q, got nil", key)
	}
	var e *response.Error
	if !errors.As(err, &e) {
		t.Fatalf("want *response.Error, got %T", err)
	}
	if e.Status != 400 || e.Key != key {
		t.Fatalf("want 400/%s, got %d/%s", key, e.Status, e.Key)
	}
}

func TestNormalize(t *testing.T) {
	got := Normalize("  Hello\t WORLD\n\n你好  ")
	if want := "hello world 你好"; got != want {
		t.Fatalf("Normalize = %q, want %q", got, want)
	}
	if got := Normalize("\u3000全角　空白\u3000"); got != "全角 空白" {
		t.Fatalf("Normalize ideographic space = %q", got)
	}
	if got := Normalize("   "); got != "" {
		t.Fatalf("Normalize blank = %q", got)
	}
}

func TestFromEnvDefaults(t *testing.T) {
	setEnv(t, "", "", "")
	cfg := FromEnv()
	if !cfg.Enabled {
		t.Error("spam should be enabled by default")
	}
	if cfg.MaxLinks != defaultMaxLinks {
		t.Errorf("MaxLinks = %d, want %d", cfg.MaxLinks, defaultMaxLinks)
	}
	if len(cfg.BannedWords) != 0 {
		t.Errorf("BannedWords = %v, want empty", cfg.BannedWords)
	}
}

func TestFromEnvOverrides(t *testing.T) {
	setEnv(t, "no", "3", " Foo , 广告 ,,  ")
	cfg := FromEnv()
	if cfg.Enabled {
		t.Error("NEXFORUM_SPAM_ENABLED=no should disable spam checks")
	}
	if cfg.MaxLinks != 3 {
		t.Errorf("MaxLinks = %d, want 3", cfg.MaxLinks)
	}
	if len(cfg.BannedWords) != 2 || cfg.BannedWords[0] != "foo" || cfg.BannedWords[1] != "广告" {
		t.Errorf("BannedWords = %v, want [foo 广告]", cfg.BannedWords)
	}

	setEnv(t, "", "-1", "")
	if cfg := FromEnv(); cfg.MaxLinks != defaultMaxLinks {
		t.Errorf("negative MaxLinks should fall back to %d, got %d", defaultMaxLinks, cfg.MaxLinks)
	}
}

func TestCheckTextBannedWordsCaseInsensitive(t *testing.T) {
	setEnv(t, "true", "5", "BadWord, 广告")
	requireSpamError(t, CheckText("标题", "This is a BADWORD here"), "spam.blocked")
	requireSpamError(t, CheckText("关于广告的标题", "正常正文"), "spam.blocked")
	if err := CheckText("正常标题", "正常内容"); err != nil {
		t.Fatalf("clean text should pass: %v", err)
	}
}

func TestCheckTextLinkLimitBoundary(t *testing.T) {
	setEnv(t, "true", "2", "")
	if err := CheckText("两个链接", "http://a.example 和 https://b.example"); err != nil {
		t.Fatalf("2 links should pass when max=2: %v", err)
	}
	if err := CheckText("大小写", "HTTPS://A.EXAMPLE"); err != nil {
		t.Fatalf("1 uppercase link should pass: %v", err)
	}
	requireSpamError(t, CheckText("三个链接", "http://a https://b http://c"), "spam.too_many_links")
}

func TestCheckTextDisabled(t *testing.T) {
	setEnv(t, "false", "1", "bad")
	if err := CheckText("bad", "http://a http://b"); err != nil {
		t.Fatalf("disabled spam checks should pass everything: %v", err)
	}
}

func TestDuplicateChecksNilDB(t *testing.T) {
	setEnv(t, "true", "5", "")
	ctx := tenant.With(context.Background(), 1)
	if err := CheckDuplicateTopic(ctx, nil, idgen.ID(7), "标题", "正文"); err != nil {
		t.Fatalf("nil db should fail-open for topic: %v", err)
	}
	if err := CheckDuplicateReply(ctx, nil, idgen.ID(7), idgen.ID(9), "正文"); err != nil {
		t.Fatalf("nil db should fail-open for reply: %v", err)
	}
}

func TestRecentQueryAppliesTenant(t *testing.T) {
	sqlDB, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	db, err := gorm.Open(mysql.New(mysql.Config{Conn: sqlDB, SkipInitializeWithVersion: true}), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}

	ctx := tenant.With(context.Background(), 42)
	q, ok := recentQuery(ctx, db, "topic")
	if !ok {
		t.Fatal("recentQuery should work with tenant in context")
	}
	sql := q.Session(&gorm.Session{DryRun: true}).Select("title, content").Find(&[]topicCandidate{}).Statement.SQL.String()
	if !strings.Contains(sql, "tenant_id = ?") {
		t.Fatalf("query must be tenant scoped: %s", sql)
	}

	if _, ok := recentQuery(context.Background(), db, "topic"); ok {
		t.Fatal("recentQuery should fail-open when tenant is missing")
	}
	if _, ok := recentQuery(tenant.Skip(context.Background()), db, "topic"); !ok {
		t.Fatal("recentQuery should allow explicit tenant.Skip")
	}
}

func TestCheckTextNoRules(t *testing.T) {
	setEnv(t, "true", "5", "")
	if err := CheckText("普通标题", "普通正文，没有链接。"); err != nil {
		t.Fatalf("plain text should pass: %v", err)
	}
}
