package publicportal

import (
	"encoding/json"
	"html/template"
	"net/url"
	"time"

	"nexforum--git/internal/modules/internal/langtag"
)

// alternate 是一条 hreflang 备选链接。
type alternate struct {
	Lang string
	URL  string
}

// normalizeLang 规范化 BCP 47 标签；空串或非法值返回空串（调用方跳过）。
func normalizeLang(raw string) string {
	v, err := langtag.Normalize(raw)
	if err != nil {
		return ""
	}
	return v
}

// alternateSet 构造主题的 hreflang 集合：原文语言、全部译文语言、x-default。
// path 是主题的规范路径（/t/{id}-{slug}，历史数据为 /t/{id}）；译文 URL 追加 ?lang=...；
// x-default 始终指向原文。非法标签与重复语言（BCP 47 大小写不敏感）会被去掉。
func alternateSet(base, path, originalLang string, translationLangs []string) []alternate {
	out := make([]alternate, 0, len(translationLangs)+2)
	seen := make(map[string]bool, len(translationLangs)+1)

	if lang := normalizeLang(originalLang); lang != "" {
		out = append(out, alternate{Lang: lang, URL: publicURL(base, path, nil)})
		seen[lang] = true
	}
	for _, raw := range translationLangs {
		lang := normalizeLang(raw)
		if lang == "" || seen[lang] {
			continue
		}
		seen[lang] = true
		q := url.Values{}
		q.Set("lang", lang)
		out = append(out, alternate{Lang: lang, URL: publicURL(base, path, q)})
	}
	out = append(out, alternate{Lang: "x-default", URL: publicURL(base, path, nil)})
	return out
}

// rfc3339 输出 UTC 时间；零值返回空串。
func rfc3339(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// jsonLDAuthor 是 JSON-LD 里的作者节点（论坛只暴露稳定 ID）。
type jsonLDAuthor struct {
	Type       string `json:"@type"`
	Identifier string `json:"identifier"`
}

// discussionLD 是主题详情页的 DiscussionForumPosting 结构。
type discussionLD struct {
	Context       string       `json:"@context"`
	Type          string       `json:"@type"`
	Headline      string       `json:"headline"`
	DatePublished string       `json:"datePublished"`
	Author        jsonLDAuthor `json:"author"`
	CommentCount  int          `json:"commentCount"`
	InLanguage    string       `json:"inLanguage,omitempty"`
}

// articleLD 是 wiki 详情页的 Article 结构。
type articleLD struct {
	Context          string `json:"@context"`
	Type             string `json:"@type"`
	Headline         string `json:"headline"`
	DatePublished    string `json:"datePublished"`
	DateModified     string `json:"dateModified"`
	MainEntityOfPage string `json:"mainEntityOfPage,omitempty"`
	InLanguage       string `json:"inLanguage,omitempty"`
}

// toJSONLD 把结构体编码成可安全嵌入 <script> 的 JSON。
// encoding/json 默认把 <、>、&、U+2028、U+2029 转义，因此 template.JS 不会造成闭合标签注入。
func toJSONLD(v any) template.JS {
	b, err := json.Marshal(v)
	if err != nil {
		return template.JS(`{}`)
	}
	return template.JS(b)
}
