package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"nexforum--git/core/tenant"
	"nexforum--git/pkg/idgen"
)

const (
	queueSize  = 256
	maxAttempt = 2
)

type job struct {
	TenantID int64
	Event    string
	Payload  map[string]any
}

var (
	startOnce sync.Once
	stopOnce  sync.Once
	queue     chan job
	stopc     chan struct{}
)

// StartWorker 启动异步投递器（进程内幂等）。返回的 stop 可登记到 Deps.OnClose。
func StartWorker(db *gorm.DB, log *zap.Logger) func() {
	startOnce.Do(func() {
		queue = make(chan job, queueSize)
		stopc = make(chan struct{})
		client := &http.Client{Timeout: 10 * time.Second}
		go func() {
			for {
				select {
				case j := <-queue:
					dispatch(db, log, client, j)
				case <-stopc:
					return
				}
			}
		}()
	})
	return func() { stopOnce.Do(func() { close(stopc) }) }
}

// Enqueue 非阻塞入队；未启动或队列满时丢弃（Webhook 非关键路径）。
func Enqueue(ctx context.Context, event string, payload map[string]any) {
	if queue == nil {
		return
	}
	tid, _ := tenant.From(ctx)
	select {
	case queue <- job{TenantID: int64(tid), Event: event, Payload: payload}:
	default:
	}
}

func dispatch(db *gorm.DB, log *zap.Logger, client *http.Client, j job) {
	ctx := context.Background()
	if j.TenantID != 0 {
		ctx = tenant.With(ctx, idgen.ID(j.TenantID))
	}
	var endpoints []Endpoint
	if err := db.WithContext(ctx).Where("enabled = ?", true).Find(&endpoints).Error; err != nil {
		return
	}
	body, err := json.Marshal(map[string]any{
		"event":     j.Event,
		"createdAt": time.Now().UTC().Format(time.RFC3339),
		"data":      j.Payload,
	})
	if err != nil {
		return
	}
	for i := range endpoints {
		ep := endpoints[i]
		if !eventSubscribed(ep.Events, j.Event) {
			continue
		}
		d := Delivery{EndpointID: ep.ID, Event: j.Event, Payload: string(body), Status: "pending"}
		if err := db.WithContext(ctx).Create(&d).Error; err != nil {
			continue
		}
		status, attempts, lastErr := deliver(client, &ep, j.Event, body, d.ID)
		_ = db.WithContext(ctx).Model(&Delivery{}).Where("id = ?", int64(d.ID)).
			Updates(map[string]any{"status": status, "attempts": attempts, "last_error": clipErr(lastErr)}).Error
		if status != "success" && log != nil {
			log.Warn("webhook delivery failed", zap.String("event", j.Event), zap.String("error", lastErr))
		}
	}
}

func eventSubscribed(events, want string) bool {
	for _, e := range splitEvents(events) {
		if e == want {
			return true
		}
	}
	return false
}

func deliver(client *http.Client, ep *Endpoint, event string, body []byte, deliveryID idgen.ID) (string, int, string) {
	var lastErr string
	for attempt := 1; attempt <= maxAttempt; attempt++ {
		req, err := http.NewRequest(http.MethodPost, ep.URL, bytes.NewReader(body))
		if err != nil {
			return "failed", attempt, err.Error()
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-NexForum-Event", event)
		req.Header.Set("X-NexForum-Delivery", deliveryID.String())
		req.Header.Set("X-NexForum-Signature", signatureHeader(ep.Secret, body))
		resp, err := client.Do(req)
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return "success", attempt, ""
			}
			lastErr = "http status " + resp.Status
		} else {
			lastErr = err.Error()
		}
		if attempt < maxAttempt {
			time.Sleep(time.Second)
		}
	}
	return "failed", maxAttempt, lastErr
}

func clipErr(s string) string {
	if len(s) <= 500 {
		return s
	}
	return s[:500]
}
