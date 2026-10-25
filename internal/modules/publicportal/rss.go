package publicportal

import (
	"bytes"
	"time"

	"nexforum--git/internal/modules/topic"
)

const (
	// rssMaxItems 是订阅源条目上限（最近 50 条公开主题）。
	rssMaxItems = 50
	// rssDescriptionMax 是 item 纯文本摘要的最大 rune 数。
	rssDescriptionMax = 300
)

// rssItem 是一条 <item>。Link 与 GUID 都是绝对 URL。
type rssItem struct {
	Title       string
	Link        string
	GUID        string
	PubDate     string
	Description string
}

// rssItems 把公开主题转成订阅条目：跳过 ID 非法的脏数据，最多 limit 条。
// 公开性过滤由 service.rssTopics 的 SQL 完成；这里只负责摘要、绝对链接与时间格式。
func rssItems(base string, rows []topic.Topic, limit int) []rssItem {
	if limit <= 0 || limit > rssMaxItems {
		limit = rssMaxItems
	}
	out := make([]rssItem, 0, min(len(rows), limit))
	for i := range rows {
		t := &rows[i]
		if t.ID <= 0 {
			continue
		}
		if len(out) >= limit {
			break
		}
		link := publicURL(base, topicPath(t.ID, t.Slug), nil)
		desc := plainExcerpt(t.Content, rssDescriptionMax)
		if desc == "" {
			desc = t.Title
		}
		out = append(out, rssItem{
			Title:       t.Title,
			Link:        link,
			GUID:        link,
			PubDate:     rssTime(t.CreatedAt),
			Description: desc,
		})
	}
	return out
}

// rssTime 输出 RFC 822 / RFC 1123Z 时间；零值返回空串（模板省略 <pubDate>）。
func rssTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC1123Z)
}

// renderRSS 生成 RSS 2.0：channel 的 title/link/description + 每条 item 的
// title/link/guid/pubDate/description。所有文本都经 xml.EscapeText 转义。
func renderRSS(base, siteName string, items []rssItem) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<rss version="2.0">` + "\n<channel>\n")
	writeRSSElement(&b, "title", siteName)
	writeRSSElement(&b, "link", publicURL(base, "/", nil))
	writeRSSElement(&b, "description", "最新公开主题")
	for i := range items {
		item := &items[i]
		b.WriteString("<item>\n")
		writeRSSElement(&b, "title", item.Title)
		writeRSSElement(&b, "link", item.Link)
		b.WriteString(`<guid isPermaLink="true">`)
		writeXMLEscaped(&b, item.GUID)
		b.WriteString("</guid>\n")
		if item.PubDate != "" {
			writeRSSElement(&b, "pubDate", item.PubDate)
		}
		writeRSSElement(&b, "description", item.Description)
		b.WriteString("</item>\n")
	}
	b.WriteString("</channel>\n</rss>\n")
	return b.Bytes(), nil
}

// writeRSSElement 写一个文本元素；name 只接受内部常量。
func writeRSSElement(b *bytes.Buffer, name, value string) {
	b.WriteByte('<')
	b.WriteString(name)
	b.WriteByte('>')
	writeXMLEscaped(b, value)
	b.WriteString("</")
	b.WriteString(name)
	b.WriteString(">\n")
}
