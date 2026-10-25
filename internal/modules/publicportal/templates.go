package publicportal

import (
	"bytes"
	"html/template"
	"time"
)

// portalTmpl 是公开门户的服务端 HTML 模板。所有用户内容都通过 html/template
// 自动转义；禁止用 template.HTML 包装正文，换行只以 <br> 分隔行片段。
var portalTmpl = template.Must(template.New("portal").Funcs(template.FuncMap{
	"displayTime": func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.UTC().Format("2006-01-02 15:04") + " UTC"
	},
	"isoTime": rfc3339,
}).Parse(portalTemplates))

func renderPortal(name string, data any) ([]byte, error) {
	var buf bytes.Buffer
	if err := portalTmpl.ExecuteTemplate(&buf, name, data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

const portalTemplates = `
{{define "head"}}<!doctype html>
<html lang="{{.Lang}}" dir="ltr">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.PageTitle}}</title>
{{if .Description}}<meta name="description" content="{{.Description}}">
{{end}}<meta property="og:title" content="{{.OGTitle}}">
{{if .Description}}<meta property="og:description" content="{{.Description}}">
{{end}}<meta property="og:type" content="{{.OGType}}">
{{if .Canonical}}<meta property="og:url" content="{{.Canonical}}">
<link rel="canonical" href="{{.Canonical}}">
{{end}}{{range .Alternates}}<link rel="alternate" hreflang="{{.Lang}}" href="{{.URL}}">
{{end}}{{if .NoIndex}}<meta name="robots" content="noindex, nofollow">
{{end}}{{if .JSONLD}}<script type="application/ld+json">{{.JSONLD}}</script>
{{end}}<style>
:root{color-scheme:light dark;--bg:#ffffff;--fg:#1b1f24;--muted:#667085;--line:#e4e7ec;--surface:#f8fafc;--accent:#1a5fd0}
@media (prefers-color-scheme:dark){:root{--bg:#0d1117;--fg:#e6edf3;--muted:#9aa4b2;--line:#30363d;--surface:#161b22;--accent:#6ea8fe}}
*{box-sizing:border-box}
html{-webkit-text-size-adjust:100%}
body{margin:0;background:var(--bg);color:var(--fg);font:16px/1.65 system-ui,-apple-system,"Segoe UI","Noto Sans",sans-serif}
a{color:var(--accent);text-decoration:none}
a:hover{text-decoration:underline}
.wrap{max-inline-size:760px;margin-inline:auto;padding-inline:16px}
.site{border-block-end:1px solid var(--line);padding-block:10px}
.brand{font-weight:700;font-size:18px;color:var(--fg);min-height:44px;display:inline-flex;align-items:center}
main{padding-block:24px 40px}
h1{font-size:24px;line-height:1.3;margin:0 0 16px}
h2{font-size:18px;line-height:1.4;margin:0 0 12px}
.muted{color:var(--muted)}
.crumbs{margin-block-end:12px;font-size:14px;color:var(--muted)}
.filters{display:flex;flex-wrap:wrap;gap:12px;align-items:end;background:var(--surface);border:1px solid var(--line);border-radius:12px;padding:12px;margin-block-end:20px}
.field{display:flex;flex-direction:column;gap:4px;font-size:14px;color:var(--muted);min-inline-size:0}
.field.grow{flex:1 1 200px}
select,input,button{font:inherit;color:inherit;background:var(--bg);border:1px solid var(--line);border-radius:8px;padding:10px 12px;min-height:44px;max-inline-size:100%}
button{background:var(--accent);border-color:var(--accent);color:#fff;cursor:pointer;padding-inline:20px}
.list{display:grid;gap:12px}
.item{border:1px solid var(--line);border-radius:12px;padding:14px 16px;background:var(--surface)}
.item-title{margin:0;font-size:18px;line-height:1.4}
.item-title a{color:var(--fg)}
.summary{margin:8px 0 0;color:var(--muted);overflow-wrap:anywhere}
.meta{display:flex;flex-wrap:wrap;gap:8px 16px;margin:8px 0 0;font-size:14px;color:var(--muted)}
.content{margin-block:16px;overflow-wrap:anywhere;word-break:break-word}
.post{border-block-end:1px solid var(--line);padding-block-end:20px}
.notice{background:var(--surface);border:1px solid var(--line);border-inline-start:4px solid var(--accent);border-radius:8px;padding:10px 12px;font-size:14px}
.translations{display:flex;flex-wrap:wrap;gap:8px;align-items:center;padding-block:12px;border-block-end:1px solid var(--line)}
.translations a{min-height:44px;display:inline-flex;align-items:center;padding-inline:10px;border:1px solid var(--line);border-radius:8px}
.replies{margin-block-start:28px}
.attachments{margin-block-start:28px}
.attachment-list{list-style:none;margin:0;padding:0;display:grid;gap:8px}
.attachment-list li{display:flex;flex-wrap:wrap;gap:4px 12px;align-items:center;border:1px solid var(--line);border-radius:8px;padding:8px 12px;background:var(--surface);min-inline-size:0}
.attachment-list a{min-height:44px;display:inline-flex;align-items:center;overflow-wrap:anywhere}
.reply{border:1px solid var(--line);border-radius:12px;padding:14px 16px;margin-block-end:12px;background:var(--surface)}
.reply.accepted{border-color:var(--accent);border-inline-start-width:4px}
.accepted{margin-block:24px}
.badge{display:inline-flex;align-items:center;min-height:24px;padding-inline:8px;border-radius:999px;background:var(--accent);color:#fff;font-size:12px;font-weight:600}
.pager{display:flex;flex-wrap:wrap;gap:12px;align-items:center;justify-content:space-between;margin-block-start:24px}
.btn{min-height:44px;display:inline-flex;align-items:center;justify-content:center;padding-inline:16px;border:1px solid var(--line);border-radius:8px}
.btn.disabled{opacity:.5}
.empty{color:var(--muted);padding-block:24px;text-align:center}
.site-foot{border-block-start:1px solid var(--line);padding-block:20px;font-size:14px;color:var(--muted)}
</style>
</head>
<body>
<header class="site"><div class="wrap"><a class="brand" href="/">{{.SiteName}}</a></div></header>
{{end}}

{{define "foot"}}
<footer class="site-foot"><div class="wrap"><a href="/sitemap.xml">站点地图</a></div></footer>
</body>
</html>
{{end}}

{{define "list"}}{{template "head" .}}
<main class="wrap">
<h1>{{if .Heading}}{{.Heading}}{{else}}主题{{end}}</h1>
{{if .ShowFilters}}<form class="filters" method="get">
<label class="field"><span>分类</span>
<select name="categoryId">
<option value="">全部分类</option>
{{range .Categories}}<option value="{{.ID}}"{{if .Selected}} selected{{end}}>{{.Name}}</option>
{{end}}</select>
</label>
<label class="field grow"><span>关键词</span>
<input type="search" name="keyword" value="{{.Keyword}}" maxlength="100" placeholder="搜索标题或正文">
</label>
<input type="hidden" name="pageSize" value="{{.PageSize}}">
<button type="submit">筛选</button>
</form>
{{end}}{{if .Topics}}<div class="list">
{{range .Topics}}<article class="item">
<h2 class="item-title"><a href="{{.Path}}">{{.Title}}</a></h2>
{{if .Summary}}<p class="summary">{{.Summary}}</p>{{end}}
<p class="meta"><span>作者 {{.AuthorID}}</span><span>{{.ReplyCount}} 条回复</span><time datetime="{{isoTime .CreatedAt}}">{{displayTime .CreatedAt}}</time></p>
</article>
{{end}}</div>
<nav class="pager" aria-label="分页">
{{if .PrevURL}}<a class="btn" href="{{.PrevURL}}" rel="prev">上一页</a>{{else}}<span class="btn disabled">上一页</span>{{end}}
<span class="muted">第 {{.Page}} / {{.TotalPages}} 页 · 共 {{.Total}} 条</span>
{{if .NextURL}}<a class="btn" href="{{.NextURL}}" rel="next">下一页</a>{{else}}<span class="btn disabled">下一页</span>{{end}}
</nav>
{{else}}<p class="empty">暂无主题</p>{{end}}
</main>
{{template "foot" .}}{{end}}

{{define "topic"}}{{template "head" .}}
<main class="wrap">
<nav class="crumbs"><a href="/">主题</a>{{if .CategoryName}} / {{if .CategoryPath}}<a href="{{.CategoryPath}}">{{.CategoryName}}</a>{{else}}<span>{{.CategoryName}}</span>{{end}}{{end}}</nav>
<article class="post"{{if .TranslationLang}} lang="{{.TranslationLang}}"{{end}}>
<h1>{{.Title}}</h1>
<p class="meta">
{{if .CategoryName}}<span>分类：{{.CategoryName}}</span>{{end}}
<span>作者 {{.AuthorID}}</span>
<time datetime="{{isoTime .CreatedAt}}">{{displayTime .CreatedAt}}</time>
<span>{{.ReplyCount}} 条回复</span>
</p>
{{if .TranslationLang}}<p class="notice" lang="{{.TranslationLang}}">当前显示 {{.TranslationLang}} 译文 · 状态：{{.TranslationStatusText}}{{if .TranslationOutdated}}（原文已更新，译文可能过期）{{end}}</p>
{{end}}<div class="content"{{if .TranslationLang}} lang="{{.TranslationLang}}"{{end}}>{{range $i, $line := .ContentLines}}{{if $i}}<br>{{end}}{{$line}}{{end}}</div>
</article>
{{if .Accepted}}<section class="accepted" aria-labelledby="accepted-heading">
<h2 id="accepted-heading">最佳答案 <span class="badge">已采纳</span></h2>
<article class="reply accepted">
<p class="meta"><span>#{{.Accepted.ID}}</span><span>作者 {{.Accepted.AuthorID}}</span><time datetime="{{isoTime .Accepted.CreatedAt}}">{{displayTime .Accepted.CreatedAt}}</time></p>
<div class="content">{{range $i, $line := .Accepted.Lines}}{{if $i}}<br>{{end}}{{$line}}{{end}}</div>
</article>
</section>
{{end}}{{if .Translations}}<nav class="translations" aria-label="译文">
<span class="muted">其他语言：</span>
{{if .TranslationLang}}<a href="{{.Path}}">原文</a>
{{end}}{{range .Translations}}<a href="{{$.Path}}?lang={{.Lang}}" hreflang="{{.Lang}}"{{if .Current}} aria-current="page"{{end}}>{{.Lang}}{{if .Outdated}}（已过期）{{end}}</a>
{{end}}</nav>
{{end}}{{if .Attachments}}<section class="attachments">
<h2>附件</h2>
<ul class="attachment-list">
{{range .Attachments}}<li><a href="{{.URL}}" rel="nofollow">{{.FileName}}</a><span class="muted">{{.SizeText}}</span></li>
{{end}}</ul>
</section>
{{end}}<section class="replies">
<h2>回复{{if .ReplyCount}}（{{.ReplyCount}}）{{end}}</h2>
{{if .Replies}}{{range .Replies}}<article class="reply{{if .Accepted}} accepted{{end}}" id="reply-{{.ID}}">
<p class="meta"><span>#{{.ID}}</span>{{if .Accepted}}<span class="badge">最佳答案</span>{{end}}<span>作者 {{.AuthorID}}</span><time datetime="{{isoTime .CreatedAt}}">{{displayTime .CreatedAt}}</time></p>
{{if .ParentID}}<p class="meta muted">回复 #{{.ParentID}}</p>{{end}}
<div class="content">{{range $i, $line := .Lines}}{{if $i}}<br>{{end}}{{$line}}{{end}}</div>
</article>
{{end}}{{if .RepliesTruncated}}<p class="empty">仅显示前 200 条回复。</p>
{{end}}{{else}}<p class="empty">暂无回复</p>
{{end}}</section>
</main>
{{template "foot" .}}{{end}}

{{define "wiki"}}{{template "head" .}}
<main class="wrap">
<nav class="crumbs"><a href="/">主题</a> / <span>Wiki</span></nav>
<article class="post">
<h1>{{.Title}}</h1>
<p class="meta">
{{if .CategoryName}}<span>分类：{{.CategoryName}}</span>{{end}}
<time datetime="{{isoTime .CreatedAt}}">创建于 {{displayTime .CreatedAt}}</time>
<time datetime="{{isoTime .UpdatedAt}}">更新于 {{displayTime .UpdatedAt}}</time>
</p>
<div class="content">{{range $i, $line := .ContentLines}}{{if $i}}<br>{{end}}{{$line}}{{end}}</div>
</article>
</main>
{{template "foot" .}}{{end}}

{{define "error"}}{{template "head" .}}
<main class="wrap">
<h1>{{.Code}}</h1>
<p>{{.Message}}</p>
<p><a class="btn" href="/">返回主题列表</a></p>
</main>
{{template "foot" .}}{{end}}
`
