// Package attachment 是主题/回复附件模块：上传、下载、删除与公开只读列表。
// 文件本体放对象存储（core/storage，本地目录或 S3），库内只保留元数据；
// 磁盘路径永远由服务端生成（租户 + 日期 + 雪花 ID + 白名单扩展名），不含用户原始文件名。
package attachment

import (
	"nexforum--git/core/database"
	"nexforum--git/pkg/idgen"
)

// Attachment 对应表 biz_attachment。topic_id 始终有值（回复附件也记录所属主题），
// reply_id 为 0 表示直接挂在主题上。软删除主题/回复不影响本表，下载时按主题可见性拒绝。
type Attachment struct {
	database.TenantModel
	TopicID    idgen.ID `gorm:"column:topic_id" json:"topicId"`
	ReplyID    idgen.ID `gorm:"column:reply_id" json:"replyId"`
	UploaderID idgen.ID `gorm:"column:uploader_id" json:"uploaderId"`
	FileName   string   `gorm:"column:file_name" json:"fileName"`
	Mime       string   `gorm:"column:mime" json:"mime"`
	Size       int64    `gorm:"column:size" json:"size"`
	StorageKey string   `gorm:"column:storage_key" json:"-"`
}

func (Attachment) TableName() string { return "biz_attachment" }
