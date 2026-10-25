// cleanup 清理页面验收产生的测试数据（可重复执行）。
// 用法：NEXFORUM_DSN=postgres://... go run ./data/e2e/cleanup
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

func main() {
	dsn := os.Getenv("NEXFORUM_DSN")
	if dsn == "" {
		fmt.Println("缺少 NEXFORUM_DSN")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		fmt.Println("CONNECT_ERR", err)
		os.Exit(1)
	}
	defer conn.Close(ctx)

	steps := []struct {
		name string
		sql  string
	}{
		{"org members", `DELETE FROM organization_member WHERE organization_id IN (SELECT id FROM organization WHERE name LIKE 'E2E 验收组织%')`},
		{"orgs", `DELETE FROM organization WHERE name LIKE 'E2E 验收组织%'`},
		{"webhook deliveries", `DELETE FROM webhook_delivery WHERE endpoint_id IN (SELECT id FROM webhook_endpoint WHERE name LIKE 'E2E 钩子%')`},
		{"webhook endpoints", `DELETE FROM webhook_endpoint WHERE name LIKE 'E2E 钩子%'`},
		{"E2E reactions", `DELETE FROM biz_reaction WHERE target_id IN (SELECT id FROM topic WHERE title LIKE 'E2E 互动主题%')`},
		{"E2E bookmarks", `DELETE FROM biz_bookmark WHERE target_id IN (SELECT id FROM topic WHERE title LIKE 'E2E 互动主题%')`},
		{"E2E follows", `DELETE FROM biz_follow WHERE target_id IN (SELECT id FROM topic WHERE title LIKE 'E2E 互动主题%')`},
		{"E2E embeddings", `DELETE FROM biz_embedding WHERE target_id IN (SELECT id FROM topic WHERE title LIKE 'E2E 互动主题%')`},
		{"E2E attachments", `DELETE FROM biz_attachment WHERE topic_id IN (SELECT id FROM topic WHERE title LIKE 'E2E 互动主题%') OR reply_id IN (SELECT id FROM reply WHERE topic_id IN (SELECT id FROM topic WHERE title LIKE 'E2E 互动主题%'))`},
		{"E2E topic revisions", `DELETE FROM biz_revision WHERE target_type = 'topic' AND target_id IN (SELECT id FROM topic WHERE title LIKE 'E2E 互动主题%')`},
		{"E2E reply revisions", `DELETE FROM biz_revision WHERE target_type = 'reply' AND target_id IN (SELECT id FROM reply WHERE topic_id IN (SELECT id FROM topic WHERE title LIKE 'E2E 互动主题%'))`},
		{"E2E replies", `DELETE FROM reply WHERE topic_id IN (SELECT id FROM topic WHERE title LIKE 'E2E 互动主题%')`},
		{"E2E poll votes", `DELETE FROM biz_poll_vote WHERE poll_id IN (SELECT id FROM biz_poll WHERE question LIKE 'E2E 投票%')`},
		{"E2E poll options", `DELETE FROM biz_poll_option WHERE poll_id IN (SELECT id FROM biz_poll WHERE question LIKE 'E2E 投票%')`},
		{"E2E polls", `DELETE FROM biz_poll WHERE question LIKE 'E2E 投票%'`},
		{"E2E topics", `DELETE FROM topic WHERE title LIKE 'E2E 互动主题%'`},
		{"E2E categories", `DELETE FROM category WHERE name LIKE 'E2E 公开分类%'`},
		{"orphan revisions", `DELETE FROM biz_revision WHERE (target_type = 'topic' AND target_id NOT IN (SELECT id FROM topic)) OR (target_type = 'reply' AND target_id NOT IN (SELECT id FROM reply))`},
		{"orphan replies", `DELETE FROM reply WHERE topic_id NOT IN (SELECT id FROM topic)`},
		{"orphan attachments", `DELETE FROM biz_attachment WHERE topic_id NOT IN (SELECT id FROM topic) OR (reply_id <> 0 AND reply_id NOT IN (SELECT id FROM reply))`},
		{"orphan reactions", `DELETE FROM biz_reaction WHERE (target_type = 'topic' AND target_id NOT IN (SELECT id FROM topic)) OR (target_type = 'reply' AND target_id NOT IN (SELECT id FROM reply))`},
		{"orphan bookmarks", `DELETE FROM biz_bookmark WHERE (target_type = 'topic' AND target_id NOT IN (SELECT id FROM topic)) OR (target_type = 'reply' AND target_id NOT IN (SELECT id FROM reply))`},
		{"orphan follows", `DELETE FROM biz_follow WHERE target_type = 'topic' AND target_id NOT IN (SELECT id FROM topic)`},
		{"orphan poll votes", `DELETE FROM biz_poll_vote WHERE poll_id NOT IN (SELECT id FROM biz_poll)`},
		{"orphan poll options", `DELETE FROM biz_poll_option WHERE poll_id NOT IN (SELECT id FROM biz_poll)`},
		{"orphan polls", `DELETE FROM biz_poll WHERE topic_id NOT IN (SELECT id FROM topic)`},
		{"DBG categories", `DELETE FROM category WHERE name LIKE 'DBG %'`},
		{"DBG topics", `DELETE FROM topic WHERE title LIKE 'DBG %'`},
		{"orphan embeddings", `DELETE FROM biz_embedding WHERE target_type = 'topic' AND target_id NOT IN (SELECT id FROM topic)`},
		{"orphan profiles", `DELETE FROM biz_user_profile WHERE user_id NOT IN (SELECT id FROM sys_user)`},
		{"orphan warnings", `DELETE FROM biz_user_warning WHERE user_id NOT IN (SELECT id FROM sys_user) OR actor_id NOT IN (SELECT id FROM sys_user)`},
		{"orphan sanctions", `DELETE FROM biz_user_sanction WHERE user_id NOT IN (SELECT id FROM sys_user) OR actor_id NOT IN (SELECT id FROM sys_user)`},
		{"orphan 2fa", `DELETE FROM biz_user_2fa WHERE user_id NOT IN (SELECT id FROM sys_user)`},
		{"orphan email verifications", `DELETE FROM biz_email_verification WHERE user_id NOT IN (SELECT id FROM sys_user)`},
		{"orphan user badges", `DELETE FROM biz_user_badge WHERE user_id NOT IN (SELECT id FROM sys_user)`},
		{"orphan digest logs", `DELETE FROM biz_digest_log WHERE user_id NOT IN (SELECT id FROM sys_user)`},
		{"orphan category permissions", `DELETE FROM biz_category_permission WHERE category_id NOT IN (SELECT id FROM category)`},
		{"orphan subscriptions", `DELETE FROM biz_subscription WHERE user_id NOT IN (SELECT id FROM sys_user) OR (target_type = 'topic' AND target_id NOT IN (SELECT id FROM topic)) OR (target_type = 'category' AND target_id NOT IN (SELECT id FROM category))`},
		{"orphan appeals", `DELETE FROM biz_report_appeal WHERE report_id NOT IN (SELECT id FROM report) OR user_id NOT IN (SELECT id FROM sys_user)`},
		{"test subscriptions", `DELETE FROM biz_subscription WHERE user_id IN (SELECT id FROM sys_user WHERE username LIKE 'dbg\_%' ESCAPE '\' OR username LIKE 'dbg2\_%' ESCAPE '\' OR username LIKE 'e2e\_user\_%' ESCAPE '\')`},
		{"test preference", `DELETE FROM user_preference WHERE user_id IN (SELECT id FROM sys_user WHERE username LIKE 'dbg\_%' ESCAPE '\' OR username LIKE 'dbg2\_%' ESCAPE '\' OR username LIKE 'e2e\_user\_%' ESCAPE '\')`},
		{"test notifications", `DELETE FROM notification WHERE recipient_id IN (SELECT id FROM sys_user WHERE username LIKE 'dbg\_%' ESCAPE '\' OR username LIKE 'dbg2\_%' ESCAPE '\' OR username LIKE 'e2e\_user\_%' ESCAPE '\') OR actor_id IN (SELECT id FROM sys_user WHERE username LIKE 'dbg\_%' ESCAPE '\' OR username LIKE 'dbg2\_%' ESCAPE '\' OR username LIKE 'e2e\_user\_%' ESCAPE '\')`},
		{"test blocks", `DELETE FROM biz_block WHERE blocker_id IN (SELECT id FROM sys_user WHERE username LIKE 'dbg\_%' ESCAPE '\' OR username LIKE 'dbg2\_%' ESCAPE '\' OR username LIKE 'e2e\_user\_%' ESCAPE '\') OR blocked_id IN (SELECT id FROM sys_user WHERE username LIKE 'dbg\_%' ESCAPE '\' OR username LIKE 'dbg2\_%' ESCAPE '\' OR username LIKE 'e2e\_user\_%' ESCAPE '\')`},
		{"test follows", `DELETE FROM biz_follow WHERE follower_id IN (SELECT id FROM sys_user WHERE username LIKE 'dbg\_%' ESCAPE '\' OR username LIKE 'dbg2\_%' ESCAPE '\' OR username LIKE 'e2e\_user\_%' ESCAPE '\')`},
		{"test user roles", `DELETE FROM sys_user_role WHERE user_id IN (SELECT id FROM sys_user WHERE username LIKE 'dbg\_%' ESCAPE '\' OR username LIKE 'dbg2\_%' ESCAPE '\' OR username LIKE 'e2e\_user\_%' ESCAPE '\')`},
		{"test user posts", `DELETE FROM sys_user_post WHERE user_id IN (SELECT id FROM sys_user WHERE username LIKE 'dbg\_%' ESCAPE '\' OR username LIKE 'dbg2\_%' ESCAPE '\' OR username LIKE 'e2e\_user\_%' ESCAPE '\')`},
		{"test user identities", `DELETE FROM sys_user_identity WHERE user_id IN (SELECT id FROM sys_user WHERE username LIKE 'dbg\_%' ESCAPE '\' OR username LIKE 'dbg2\_%' ESCAPE '\' OR username LIKE 'e2e\_user\_%' ESCAPE '\')`},
		{"test users", `DELETE FROM sys_user WHERE username LIKE 'dbg\_%' ESCAPE '\' OR username LIKE 'dbg2\_%' ESCAPE '\' OR username LIKE 'e2e\_user\_%' ESCAPE '\'`},
	}
	for _, s := range steps {
		tag, err := conn.Exec(ctx, s.sql)
		if err != nil {
			fmt.Printf("%s: ERR %v\n", s.name, err)
			os.Exit(1)
		}
		fmt.Printf("%s: deleted %d\n", s.name, tag.RowsAffected())
	}
}
