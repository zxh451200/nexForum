package merge

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"nexforum--git/core/database"
	"nexforum--git/core/response"
	"nexforum--git/core/tenant"
	"nexforum--git/internal/modules/reply"
	"nexforum--git/pkg/idgen"
)

// Service 是主题合并的业务层。所有原生表查询都带显式 tenant_id，
// 因为 GORM Table 没有模型 schema，不会触发框架的租户插件。
type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

func badReq(msg string) error { return response.BadRequest("error.bad_request").WithMsg(msg) }

// resultOf 统一构造合并结果，便于测试 movedReplies 的字段契约。
func resultOf(sourceID, targetID idgen.ID, moved int64) *MergeResult {
	return &MergeResult{SourceID: sourceID, TargetID: targetID, MovedReplies: moved}
}

// validateMerge 是纯校验：self、已删除、目标已合并、源含投票。
// 不查库，服务与单元测试共用。
func validateMerge(source, target topicState, sourceHasPoll bool) error {
	if source.ID != 0 && source.ID == target.ID {
		return badReq("不能合并到自身")
	}
	if source.Status == statusDeleted {
		return badReq("源主题已删除，不能合并")
	}
	if target.Status == statusDeleted {
		return badReq("目标主题已删除，不能作为合并目标")
	}
	if target.Status == statusMerged || target.MergedInto != 0 {
		return badReq("目标主题已被合并，不能作为合并目标")
	}
	if sourceHasPoll {
		return badReq("源主题包含投票，暂不支持合并")
	}
	return nil
}

// loadTopicState 读取主题的最小状态；不存在返回 404。
func loadTopicState(tx *gorm.DB, tid, id idgen.ID) (topicState, error) {
	var st topicState
	err := tx.Table("topic").
		Select("id, status, merged_into").
		Where("id = ? AND tenant_id = ?", int64(id), int64(tid)).
		Take(&st).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return topicState{}, response.NotFound("error.not_found").WithMsg("主题不存在")
	}
	return st, err
}

// topicHasPoll 报告源主题是否已有投票（任意状态都算，避免静默丢投票数据）。
func topicHasPoll(tx *gorm.DB, tid, topicID idgen.ID) (bool, error) {
	var n int64
	err := tx.Table("biz_poll").
		Where("tenant_id = ? AND topic_id = ?", int64(tid), int64(topicID)).
		Count(&n).Error
	return n > 0, err
}

// Merge 在一个事务内完成：移动回复 -> 清理源主题互动元数据 -> 标记源主题 merged -> 重算目标统计。
func (s *Service) Merge(ctx context.Context, sourceID, targetID idgen.ID) (*MergeResult, error) {
	if sourceID == 0 || targetID == 0 {
		return nil, badReq("请选择源主题和目标主题")
	}
	if sourceID == targetID {
		return nil, badReq("不能合并到自身")
	}
	tid, ok := tenant.From(ctx)
	if !ok || tid == 0 {
		return nil, database.ErrNoTenant
	}

	var out *MergeResult
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		source, err := loadTopicState(tx, tid, sourceID)
		if err != nil {
			return err
		}
		target, err := loadTopicState(tx, tid, targetID)
		if err != nil {
			return err
		}
		hasPoll, err := topicHasPoll(tx, tid, sourceID)
		if err != nil {
			return err
		}
		if err := validateMerge(source, target, hasPoll); err != nil {
			return err
		}

		// 1) 回复整体迁移到目标主题（保留原回复 ID 与作者，隐藏/待审回复也一起迁移）。
		res := tx.Table("reply").
			Where("tenant_id = ? AND topic_id = ?", int64(tid), int64(sourceID)).
			Update("topic_id", int64(targetID))
		if res.Error != nil {
			return res.Error
		}
		out = resultOf(sourceID, targetID, res.RowsAffected)

		// 2) 清理源主题上的互动 / 收藏 / 关注 / 历史快照 / 附件元数据。
		//    附件文件对象不在这里处理（保留在对象存储，后续由清理任务回收）。
		stmts := []struct {
			sql  string
			args []any
		}{
			{"DELETE FROM biz_reaction WHERE tenant_id = ? AND target_type = ? AND target_id = ?",
				[]any{int64(tid), targetTypeTopic, int64(sourceID)}},
			{"DELETE FROM biz_bookmark WHERE tenant_id = ? AND target_type = ? AND target_id = ?",
				[]any{int64(tid), targetTypeTopic, int64(sourceID)}},
			{"DELETE FROM biz_follow WHERE tenant_id = ? AND target_type = ? AND target_id = ?",
				[]any{int64(tid), targetTypeTopic, int64(sourceID)}},
			{"DELETE FROM biz_revision WHERE tenant_id = ? AND target_type = ? AND target_id = ?",
				[]any{int64(tid), targetTypeTopic, int64(sourceID)}},
			{"UPDATE biz_attachment SET topic_id = ? WHERE tenant_id = ? AND topic_id = ? AND reply_id <> 0",
				[]any{int64(targetID), int64(tid), int64(sourceID)}},
			{"DELETE FROM biz_attachment WHERE tenant_id = ? AND topic_id = ? AND reply_id = 0",
				[]any{int64(tid), int64(sourceID)}},
		}
		for _, st := range stmts {
			if err := tx.Exec(st.sql, st.args...).Error; err != nil {
				return err
			}
		}

		// 3) 源主题保留行并标记为 merged，http 详情页据此 301 到目标。
		res = tx.Table("topic").
			Where("id = ? AND tenant_id = ?", int64(sourceID), int64(tid)).
			Updates(map[string]any{"status": statusMerged, "merged_into": int64(targetID)})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return response.NotFound("error.not_found").WithMsg("源主题不存在")
		}

		// 4) 以 reply 表为准重算目标主题的回复数与最后回复时间。
		//    源主题的译文保留，但因为 status=merged 不会再出现在公开页面。
		return reply.SyncTopicStats(ctx, tx, targetID)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
