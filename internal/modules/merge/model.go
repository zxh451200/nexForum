// Package merge 提供主题合并：把源主题的回复移动到目标主题，并把源主题标记为 merged。
// 不新增业务表，直接以显式租户条件读写 topic / reply 及互动相关表。
package merge

import "nexforum--git/pkg/idgen"

const (
	statusDeleted = "deleted"
	statusMerged  = "merged"

	targetTypeTopic = "topic"
)

// topicState 是合并校验需要的最小主题字段。
// 直接映射 topic 表；merged_into 由 038_topic_merge.sql 新增。
type topicState struct {
	ID         idgen.ID
	Status     string
	MergedInto idgen.ID
}
