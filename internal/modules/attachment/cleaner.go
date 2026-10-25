package attachment

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"nexforum--git/core/storage"
	"nexforum--git/core/tenant"
)

const (
	// cleanIntervalEnv 是孤儿附件清理周期（time.ParseDuration 语法）。未设置或非法时用 6h，
	// 0 或负值表示关闭清理。
	cleanIntervalEnv     = "NEXFORUM_ATTACHMENT_CLEAN_INTERVAL"
	defaultCleanInterval = 6 * time.Hour
	// cleanBatchSize 是单次清理最多处理的行数；调用方按周期反复执行，逐步消化积压。
	cleanBatchSize = 500
)

// orphanCandidate 只取清理必需的三列，刻意不读文件名/内容。
type orphanCandidate struct {
	ID         int64  `gorm:"column:id"`
	TenantID   int64  `gorm:"column:tenant_id"`
	StorageKey string `gorm:"column:storage_key"`
}

// CleanOrphans 清理“数据库行还在、但挂载目标已不存在”的附件：
// topic_id<>0 且同租户 topic 行不存在，或 reply_id<>0 且同租户 reply 行不存在。
//
// 处理顺序是“先对象存储、后数据库行”：对象已不存在视为成功；对象删除失败则保留数据库行，
// 下一轮重试。单行失败只记 WARN，不阻断本批其余行。返回值 rows 是删除的数据库行数，
// objects 是成功完成的存储删除次数（含对象本就不存在）。err 只在查询候选行失败时返回。
//
// 这是平台级后台任务，需要跨租户扫描，因此查询显式使用 tenant.Skip；但候选行的存在性
// 判断（NOT EXISTS 子查询）与删除语句都显式带 tenant_id，不会跨租户误判或误删。
// 只处理“有行无目标”，无法枚举“有对象无行”的文件（Storage 接口不提供列表能力）。
func CleanOrphans(ctx context.Context, db *gorm.DB, blobs storage.Storage, log *zap.Logger) (rows, objects int, err error) {
	if db == nil || blobs == nil {
		return 0, 0, errors.New("attachment: clean orphans requires database and storage")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if log == nil {
		log = zap.NewNop()
	}

	qctx := tenant.Skip(ctx)
	var candidates []orphanCandidate
	qerr := db.WithContext(qctx).
		Model(&Attachment{}).
		Select("biz_attachment.id, biz_attachment.tenant_id, biz_attachment.storage_key").
		Where(`(biz_attachment.topic_id <> 0 AND NOT EXISTS (
			SELECT 1 FROM topic
			WHERE topic.id = biz_attachment.topic_id AND topic.tenant_id = biz_attachment.tenant_id))
			OR (biz_attachment.reply_id <> 0 AND NOT EXISTS (
			SELECT 1 FROM reply
			WHERE reply.id = biz_attachment.reply_id AND reply.tenant_id = biz_attachment.tenant_id))`).
		Order("biz_attachment.id ASC").
		Limit(cleanBatchSize).
		Scan(&candidates).Error
	if qerr != nil {
		return 0, 0, fmt.Errorf("attachment: find orphan rows: %w", qerr)
	}

	for i := range candidates {
		c := candidates[i]
		// 键异常时无法安全定位对象，保留行并告警，等待人工核查。
		if kerr := validateStorageKey(c.StorageKey); kerr != nil {
			log.Warn("attachment: orphan row has invalid storage key, row kept",
				zap.Int64("attachmentId", c.ID), zap.String("storageKey", c.StorageKey), zap.Error(kerr))
			continue
		}
		derr := blobs.Delete(ctx, c.StorageKey)
		if derr != nil && !errors.Is(derr, storage.ErrNotFound) {
			log.Warn("attachment: delete orphan object failed, row kept",
				zap.Int64("attachmentId", c.ID), zap.String("storageKey", c.StorageKey), zap.Error(derr))
			continue
		}
		objects++

		res := db.WithContext(qctx).
			Where("id = ? AND tenant_id = ?", c.ID, c.TenantID).
			Delete(&Attachment{})
		if res.Error != nil {
			// 对象已删除、行还在：下一轮对象删除会命中 ErrNotFound，届时再补删行。
			log.Warn("attachment: delete orphan row failed, object already removed",
				zap.Int64("attachmentId", c.ID), zap.String("storageKey", c.StorageKey), zap.Error(res.Error))
			continue
		}
		if res.RowsAffected > 0 {
			rows++
		}
	}
	return rows, objects, nil
}

// StartCleaner 启动后台清理协程，每 interval 执行一次 CleanOrphans（启动瞬间不执行，
// 避免与迁移、初始化种子或测试抢占）。interval<=0 或 db/blobs 缺失时返回 no-op。
// 返回的 stop 幂等，可登记到 Deps.OnClose。
func StartCleaner(db *gorm.DB, blobs storage.Storage, log *zap.Logger, interval time.Duration) func() {
	if log == nil {
		log = zap.NewNop()
	}
	if interval <= 0 {
		return func() {}
	}
	if db == nil || blobs == nil {
		log.Warn("attachment: orphan cleaner disabled: database or storage is not configured")
		return func() {}
	}

	stopc := make(chan struct{})
	var stopOnce sync.Once
	log.Info("attachment: orphan cleaner started", zap.Duration("interval", interval))
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-stopc:
				log.Info("attachment: orphan cleaner stopped")
				return
			case <-ticker.C:
				rows, objects, err := CleanOrphans(context.Background(), db, blobs, log)
				switch {
				case err != nil:
					log.Warn("attachment: orphan cleanup failed", zap.Error(err))
				case rows > 0 || objects > 0:
					log.Info("attachment: orphan cleanup finished",
						zap.Int("rows", rows), zap.Int("objects", objects))
				}
			}
		}
	}()

	return func() { stopOnce.Do(func() { close(stopc) }) }
}

// resolveCleanInterval 解析 NEXFORUM_ATTACHMENT_CLEAN_INTERVAL：
// 空值用默认 6h，非法值告警后回退默认，0/负值原样返回（由 StartCleaner 关闭清理）。
func resolveCleanInterval(raw string, log *zap.Logger) time.Duration {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return defaultCleanInterval
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		if log != nil {
			log.Warn("attachment: invalid clean interval, using default",
				zap.String("env", cleanIntervalEnv),
				zap.String("value", raw),
				zap.Duration("default", defaultCleanInterval))
		}
		return defaultCleanInterval
	}
	return d
}
