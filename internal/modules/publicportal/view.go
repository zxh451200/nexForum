package publicportal

import (
	"html/template"
	"strconv"
	"strings"
	"time"

	"nexforum--git/internal/modules/attachment"
	"nexforum--git/pkg/idgen"
)

// pageMeta 是每个公开页面共用的 head 数据。
type pageMeta struct {
	Lang        string
	SiteName    string
	PageTitle   string
	Description string
	OGTitle     string
	OGType      string
	Canonical   string
	Alternates  []alternate
	JSONLD      template.JS
	NoIndex     bool
}

type categoryOption struct {
	ID       idgen.ID
	Name     string
	Selected bool
}

type topicCard struct {
	ID         idgen.ID
	Title      string
	Summary    string
	Path       string
	AuthorID   idgen.ID
	ReplyCount int
	CreatedAt  time.Time
}

type listView struct {
	pageMeta
	Heading     string
	ShowFilters bool
	Categories  []categoryOption
	Topics      []topicCard
	Keyword     string
	Page        int
	PageSize    int
	TotalPages  int
	Total       int64
	PrevURL     string
	NextURL     string
}

type translationLink struct {
	Lang     string
	Outdated bool
	Current  bool
}

type replyView struct {
	ID        idgen.ID
	AuthorID  idgen.ID
	ParentID  idgen.ID
	CreatedAt time.Time
	Accepted  bool
	Lines     []string
}

// attachmentView 是主题详情页“附件”区块的一行。
type attachmentView struct {
	ID       idgen.ID
	FileName string
	SizeText string
	URL      string
}

type topicView struct {
	pageMeta
	ID                    idgen.ID
	Title                 string
	Path                  string
	CategoryName          string
	CategoryPath          string
	AuthorID              idgen.ID
	CreatedAt             time.Time
	ReplyCount            int
	ContentLines          []string
	Attachments           []attachmentView
	Accepted              *replyView
	Replies               []replyView
	RepliesTruncated      bool
	Translations          []translationLink
	TranslationLang       string
	TranslationStatusText string
	TranslationOutdated   bool
}

type wikiView struct {
	pageMeta
	Title        string
	Slug         string
	CategoryName string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	ContentLines []string
}

type errorView struct {
	pageMeta
	Code    int
	Message string
}

// attachmentDownloadPath 是公开门户里的附件下载地址。反向代理把 /attachments/* 转发到
// /api/v1/public/attachments/*，与 /t/{id}、/sitemap.xml 的约定一致。
func attachmentDownloadPath(id idgen.ID) string {
	return "/attachments/" + id.String()
}

// attachmentCards 把附件行转换成模板数据；文件名与大小都按纯文本渲染。
func attachmentCards(rows []attachment.Attachment) []attachmentView {
	out := make([]attachmentView, 0, len(rows))
	for i := range rows {
		out = append(out, attachmentView{
			ID:       rows[i].ID,
			FileName: rows[i].FileName,
			SizeText: formatSizeText(rows[i].Size),
			URL:      attachmentDownloadPath(rows[i].ID),
		})
	}
	return out
}

// formatSizeText 输出人类可读的文件大小（B / KB / MB）；单位是通用的，不做语言翻译。
func formatSizeText(size int64) string {
	if size < 0 {
		size = 0
	}
	if size < 1024 {
		return strconv.FormatInt(size, 10) + " B"
	}
	units := []string{"B", "KB", "MB", "GB"}
	value := float64(size)
	unit := 0
	for value >= 1024 && unit < len(units)-1 {
		value /= 1024
		unit++
	}
	text := strconv.FormatFloat(value, 'f', 1, 64)
	text = strings.TrimSuffix(text, ".0")
	return text + " " + units[unit]
}
