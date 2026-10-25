package publicportal

import (
	"context"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"nexforum--git/internal/modules/topic"
	"nexforum--git/internal/modules/wiki"
)

// newScopeTestDB 用 sqlmock + GORM 的 DryRun 生成 SQL，不需要真实数据库。
func newScopeTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	sqlDB, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	db, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatalf("gorm.Open: %v", err)
	}
	return db
}

func TestPublicTopicScopeSQL(t *testing.T) {
	db := newScopeTestDB(t)
	s := &service{db: db}
	var rows []topic.Topic
	stmt := s.publicTopics(context.Background()).
		Session(&gorm.Session{DryRun: true}).
		Find(&rows).Statement
	sql := stmt.SQL.String()
	if sql == "" {
		t.Fatal("dry-run SQL is empty")
	}
	for _, want := range []string{
		"status = ?",
		"organization_id = ?",
		"category_id IN",
		"is_public = ?",
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("public topic scope SQL missing %q: %s", want, sql)
		}
	}
	if strings.Contains(sql, "'published'") || strings.Contains(sql, "organization_id = 0") {
		t.Errorf("scope conditions should be parameterized: %s", sql)
	}
}

func TestPublicTopicScopeAppliesIDFilter(t *testing.T) {
	db := newScopeTestDB(t)
	s := &service{db: db}
	var rows []topic.Topic
	sql := s.publicTopics(context.Background()).
		Where("id = ?", int64(42)).
		Session(&gorm.Session{DryRun: true}).
		Find(&rows).Statement.SQL.String()
	if !strings.Contains(sql, "id = ?") {
		t.Fatalf("scope SQL missing id filter: %s", sql)
	}
}

func TestPublicWikiScopeSQL(t *testing.T) {
	db := newScopeTestDB(t)
	s := &service{db: db}
	var rows []wiki.Wiki
	sql := s.publicWikis(context.Background()).
		Session(&gorm.Session{DryRun: true}).
		Find(&rows).Statement.SQL.String()
	if sql == "" {
		t.Fatal("dry-run SQL is empty")
	}
	for _, want := range []string{
		"status = ?",
		"category_id = 0 OR category_id IN",
		"is_public = ?",
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("public wiki scope SQL missing %q: %s", want, sql)
		}
	}
}
