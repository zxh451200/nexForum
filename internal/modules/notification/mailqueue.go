package notification

import (
	"context"
	"sync"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"nexforum--git/core/tenant"
	"nexforum--git/internal/modules/preference"
	mailpkg "nexforum--git/internal/platform/mail"
	"nexforum--git/pkg/idgen"
)

const mailQueueSize = 256

type mailJob struct {
	TenantID  int64
	Recipient idgen.ID
	Kind      string
	Title     string
	Content   string
}

var (
	mailOnce sync.Once
	stopOnce sync.Once
	mailCh   chan mailJob
	mailStop chan struct{}
)

// StartMailWorker 启动异步邮件发送器（进程内幂等）。返回的 stop 可登记到 Deps.OnClose。
func StartMailWorker(db *gorm.DB, cfg mailpkg.Config, log *zap.Logger) func() {
	mailOnce.Do(func() {
		mailCh = make(chan mailJob, mailQueueSize)
		mailStop = make(chan struct{})
		sender := mailpkg.NewSender(cfg)
		go func() {
			for {
				select {
				case job := <-mailCh:
					sendMailJob(db, sender, job, log)
				case <-mailStop:
					return
				}
			}
		}()
	})
	return func() {
		stopOnce.Do(func() { close(mailStop) })
	}
}

// EnqueueMail 非阻塞入队；未启动 worker 或队列满时静默丢弃（邮件不是关键路径）。
func EnqueueMail(ctx context.Context, kind, title, content string, recipient idgen.ID) {
	if mailCh == nil || recipient == 0 {
		return
	}
	tid, _ := tenant.From(ctx)
	select {
	case mailCh <- mailJob{TenantID: int64(tid), Recipient: recipient, Kind: kind, Title: title, Content: content}:
	default:
	}
}

func sendMailJob(db *gorm.DB, sender mailpkg.Sender, job mailJob, log *zap.Logger) {
	ctx := context.Background()
	if job.TenantID != 0 {
		ctx = tenant.With(ctx, idgen.ID(job.TenantID))
	}
	var user struct {
		Email string `gorm:"column:email"`
	}
	if err := db.WithContext(ctx).Table("sys_user").Select("email").
		Where("id = ? AND deleted_at IS NULL", int64(job.Recipient)).Take(&user).Error; err != nil || user.Email == "" {
		return
	}
	prefs, err := preference.NewService(db).Get(ctx, job.Recipient)
	if err != nil {
		return
	}
	switch job.Kind {
	case TypeReplyCreated:
		if !prefs.NotifyReplyEmail {
			return
		}
	case TypeMention:
		if !prefs.NotifyMentionEmail {
			return
		}
	case TypeSubscriptionReply, TypeSubscriptionTopic:
		if !prefs.NotifySubscriptionEmail {
			return
		}
	case "digest":
		if !prefs.NotifyDigestEmail {
			return
		}
	}
	content := job.Content
	if link := UnsubscribeURL(ctx, job.Recipient, job.Kind); link != "" {
		content += "\n\n" + unsubscribeLabel(prefs.Locale) + ": " + link
	}
	subject, text, htmlBody := mailpkg.Render(prefs.Locale, job.Kind, job.Title, content)
	if err := sender.Send(ctx, mailpkg.Message{To: user.Email, Subject: subject, Text: text, HTML: htmlBody}); err != nil {
		if log != nil {
			log.Warn("notification mail failed", zap.String("kind", job.Kind), zap.Error(err))
		}
	}
}
