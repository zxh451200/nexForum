package publicportal

import (
	"strings"
)

// renderRobots 生成 robots.txt。base 为站点根地址（无尾斜杠）。
// 即使 base 被污染，也先剔除 CRLF，避免响应头/正文被拆行注入。
func renderRobots(base string) string {
	base = strings.TrimSpace(base)
	// 注入尝试只保留第一行，避免把后续内容拼进 Sitemap 指令。
	if i := strings.IndexAny(base, "\r\n"); i >= 0 {
		base = strings.TrimSpace(base[:i])
	}
	base = strings.TrimRight(base, "/")
	if base == "" {
		base = "http://localhost"
	}
	var b strings.Builder
	b.WriteString("User-agent: *\n")
	b.WriteString("Allow: /\n")
	b.WriteString("Disallow: /api/\n")
	b.WriteString("Disallow: /login\n")
	b.WriteString("Disallow: /system/\n")
	b.WriteString("Disallow: /setup\n")
	b.WriteString("\n")
	b.WriteString("Sitemap: " + base + "/sitemap.xml\n")
	return b.String()
}
