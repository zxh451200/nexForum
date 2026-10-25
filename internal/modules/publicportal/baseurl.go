package publicportal

import (
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// PublicBaseURLEnv 覆盖公开站点的根地址（scheme://host[:port]），用于反向代理后面生成
// canonical / hreflang / sitemap 里的绝对 URL。未设置或非法时按请求头推断。
const PublicBaseURLEnv = "NEXFORUM_PUBLIC_BASE_URL"

// hostCharsRe 是主机白名单：只允许字母、数字、点、横线、冒号（端口）。
// IPv6 字面量（带方括号）不在白名单内，按设计回退到请求 Host 或 localhost。
var hostCharsRe = regexp.MustCompile(`^[A-Za-z0-9.:-]+$`)

// requestBaseURL 返回公开站点的根地址（无尾斜杠、无路径）。
//
// 优先级：NEXFORUM_PUBLIC_BASE_URL > X-Forwarded-Host（清洗后）> request.Host（清洗后）> localhost。
// scheme 取 X-Forwarded-Proto 的 http/https 白名单值，否则按 TLS 推断。
func requestBaseURL(r *http.Request) string {
	if v, ok := parseBaseURL(os.Getenv(PublicBaseURLEnv)); ok {
		return v
	}
	host := ""
	if r != nil {
		if v, ok := cleanHost(firstForwardedValue(r.Header.Get("X-Forwarded-Host"))); ok {
			host = v
		}
		if host == "" {
			if v, ok := cleanHost(r.Host); ok {
				host = v
			}
		}
	}
	if host == "" {
		host = "localhost"
	}
	return requestScheme(r) + "://" + host
}

// requestScheme 只返回 http 或 https，忽略其他协议值。
func requestScheme(r *http.Request) string {
	if r != nil {
		switch proto := strings.ToLower(firstForwardedValue(r.Header.Get("X-Forwarded-Proto"))); proto {
		case "http", "https":
			return proto
		}
		if r.TLS != nil {
			return "https"
		}
	}
	return "http"
}

// parseBaseURL 校验显式配置的根地址；只接受 http/https，丢弃路径、查询与用户信息。
func parseBaseURL(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsAny(raw, "\r\n") {
		return "", false
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil {
		return "", false
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", false
	}
	host, ok := cleanHost(u.Host)
	if !ok {
		return "", false
	}
	return scheme + "://" + host, true
}

// cleanHost 校验 Host 的字符白名单与端口范围，拒绝 CRLF、空白、斜杠、@ 等注入字符。
func cleanHost(raw string) (string, bool) {
	h := strings.TrimSpace(raw)
	if h == "" || len(h) > 255 || !hostCharsRe.MatchString(h) {
		return "", false
	}
	host := h
	if i := strings.IndexByte(h, ':'); i >= 0 {
		if strings.Contains(h[i+1:], ":") {
			return "", false // 裸 IPv6 或多端口写法，一律拒绝
		}
		host = h[:i]
		port := h[i+1:]
		if port == "" || len(port) > 5 {
			return "", false
		}
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return "", false
		}
	}
	if host == "" || strings.HasPrefix(host, ".") || strings.HasSuffix(host, ".") || strings.Contains(host, "..") {
		return "", false
	}
	for _, label := range strings.Split(host, ".") {
		if label == "" || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return "", false
		}
	}
	return h, true
}

// firstForwardedValue 取逗号分隔转发头的第一段。
func firstForwardedValue(v string) string {
	if i := strings.IndexByte(v, ','); i >= 0 {
		v = v[:i]
	}
	return strings.TrimSpace(v)
}

// publicURL 用 url.URL 拼接绝对地址；base 已由 requestBaseURL 清洗过。
// path 以 / 开头；query 为 nil 时不带查询串。所有输出都会被 url.URL 正确转义。
func publicURL(base, path string, query url.Values) string {
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		u = &url.URL{Scheme: "http", Host: "localhost"}
	}
	u.User = nil
	u.Path = path
	u.RawPath = ""
	u.RawQuery = ""
	u.ForceQuery = false
	u.Fragment = ""
	if len(query) > 0 {
		u.RawQuery = query.Encode()
	}
	return u.String()
}
