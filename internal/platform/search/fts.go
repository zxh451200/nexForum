// Package search 提供全文检索增强功能（PostgreSQL tsvector）
package search

import (
	"context"

	"gorm.io/gorm"

	"nexforum--git/pkg/idgen"
)

// UpdateTopicVector 更新主题的全文检索向量
func UpdateTopicVector(ctx context.Context, db *gorm.DB, topicID idgen.ID) error {
	// 仅 PostgreSQL 支持 tsvector；其他引擎跳过，不影响主题保存。
	if db.Dialector.Name() != "postgres" {
		return nil
	}
	var row struct {
		Title   string `gorm:"column:title"`
		Content string `gorm:"column:content"`
	}
	if err := db.WithContext(ctx).Table("topic").Select("title", "content").Where("id = ?", int64(topicID)).Scan(&row).Error; err != nil {
		return err
	}
	text := row.Title + " " + row.Content
	return db.WithContext(ctx).Table("topic").Where("id = ?", int64(topicID)).
		UpdateColumn("search_vector", gorm.Expr("to_tsvector('simple', ?)", text)).Error
}
