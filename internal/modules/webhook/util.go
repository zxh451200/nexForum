package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
)

var allowedEvents = map[string]bool{
	"reply.created":  true,
	"report.created": true,
}

func validateEvents(events []string) error {
	if len(events) == 0 || len(events) > 10 {
		return badReq("事件数量必须在 1 到 10 之间")
	}
	for _, e := range events {
		if !allowedEvents[e] {
			return badReq("不支持的事件：" + e)
		}
	}
	return nil
}

// allowPrivate 用于本地开发/测试；生产默认拒绝内网地址（基础 SSRF 防护）。
func allowPrivate() bool {
	return strings.EqualFold(os.Getenv("NEXFORUM_WEBHOOK_ALLOW_PRIVATE"), "true")
}

func isPrivateHost(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(host, "."))
	if h == "localhost" || strings.HasSuffix(h, ".localhost") {
		return true
	}
	ip := net.ParseIP(h)
	if ip == nil {
		return false // 主机名交给网络层；DNS 解析到内网的风险已知并记录
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified()
}

// validateURL 仅允许 http/https；默认拒绝本机/内网字面地址。
func validateURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return badReq("Webhook 地址无效")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return badReq("Webhook 地址必须是 http(s)")
	}
	if !allowPrivate() && isPrivateHost(u.Hostname()) {
		return badReq("不允许使用本机或内网地址（如需本地调试请设置 NEXFORUM_WEBHOOK_ALLOW_PRIVATE=true）")
	}
	return nil
}

// sign 计算 HMAC-SHA256 十六进制签名。
func sign(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func signatureHeader(secret string, body []byte) string {
	return fmt.Sprintf("sha256=%s", sign(secret, body))
}
