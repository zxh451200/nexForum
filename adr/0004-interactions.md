# ADR-0004：互动数据模型（点赞/收藏/关注/投票）

- 状态：已采纳（2026-10-23）
- 背景：点赞、收藏、关注与投票都涉及“用户 × 目标”的幂等关系，需防并发重复与跨租户泄漏。
- 决策：
  - `biz_reaction`、`biz_bookmark`、`biz_follow` 均使用 `(tenant_id, user_id, target_type, target_id[, kind])` 唯一索引，写入使用 `ON CONFLICT DO NOTHING` 实现幂等。
  - 目标类型白名单：reaction/bookmark 为 topic/reply；follow 为 user/topic。
  - 投票采用 `biz_poll` + `biz_poll_option` + `biz_poll_vote`；每主题一个投票，投票在事务内“删旧票 + 插新票”，单选强制一项，截止时间由服务端判定。
  - 所有目标在写入前校验存在性/发布状态；计数按目标聚合，公开接口不返回 `mine`。
- 后果：重复请求安全；删除主题/回复时级联清理对应互动，避免孤儿行。
