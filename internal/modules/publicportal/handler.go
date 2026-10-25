package publicportal

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"nexforum--git/core"
	"nexforum--git/core/config"
	"nexforum--git/core/response"
	"nexforum--git/internal/modules/topic"
	"nexforum--git/pkg/idgen"
)

// portalLang 是公开 HTML 的界面语言与 dir（当前服务端门户只有默认语言 zh-CN）。
const portalLang = "zh-CN"

type handler struct {
	svc *service
	cfg *config.Config
	log *zap.Logger
}

func newHandler(d *core.Deps) *handler {
	log := zap.NewNop()
	if d != nil && d.Log != nil {
		log = d.Log
	}
	h := &handler{log: log}
	if d != nil {
		h.cfg = d.Config
		h.svc = &service{db: d.DB}
	}
	return h
}

// TopicsPage GET /public/portal/topics —— 公开主题列表页（HTML）。
func (h *handler) TopicsPage(c *gin.Context) {
	ctx := c.Request.Context()
	page, size := parsePageParams(c)
	keyword := truncateRunes(strings.TrimSpace(c.Query("keyword")), 100)
	var categoryID idgen.ID
	if raw := strings.TrimSpace(c.Query("categoryId")); raw != "" {
		if id, err := idgen.Parse(raw); err == nil && id > 0 {
			categoryID = id
		}
	}

	cats, err := h.svc.publicCategories(ctx)
	if err != nil {
		h.serverErrorHTML(c, err)
		return
	}
	rows, total, err := h.svc.listTopics(ctx, page, size, keyword, categoryID)
	if err != nil {
		h.serverErrorHTML(c, err)
		return
	}

	options := make([]categoryOption, len(cats))
	for i := range cats {
		options[i] = categoryOption{
			ID:       cats[i].ID,
			Name:     cats[i].Name,
			Selected: cats[i].ID == categoryID,
		}
	}
	cards := make([]topicCard, len(rows))
	for i := range rows {
		cards[i] = topicCard{
			ID:         rows[i].ID,
			Title:      rows[i].Title,
			Summary:    listSummary(rows[i].Content, 120),
			Path:       topicPath(rows[i].ID, rows[i].Slug),
			AuthorID:   rows[i].AuthorID,
			ReplyCount: rows[i].ReplyCount,
			CreatedAt:  rows[i].CreatedAt,
		}
	}

	totalPages := int((total + int64(size) - 1) / int64(size))
	if totalPages < 1 {
		totalPages = 1
	}
	site := h.siteName()
	view := listView{
		pageMeta: pageMeta{
			Lang:        portalLang,
			SiteName:    site,
			PageTitle:   "主题 - " + site,
			Description: "浏览社区最新公开主题。",
			OGTitle:     "主题 - " + site,
			OGType:      "website",
		},
		Categories:  options,
		Topics:      cards,
		Heading:     "主题",
		ShowFilters: true,
		Keyword:     keyword,
		Page:        page,
		PageSize:    size,
		TotalPages:  totalPages,
		Total:       total,
	}
	if page > 1 {
		view.PrevURL = pageQuery(page-1, size, keyword, categoryID)
	}
	if page < totalPages {
		view.NextURL = pageQuery(page+1, size, keyword, categoryID)
	}
	h.renderHTML(c, http.StatusOK, 60, "list", view)
}

// CategoryPage GET /public/portal/category/:key —— 公开分类落地页（HTML）。
// key 支持纯 ID 或 "ID-slug"；slug 由分类名实时生成，不落库。
func (h *handler) CategoryPage(c *gin.Context) {
	id, _, err := parseContentKey(c.Param("key"))
	if err != nil {
		h.notFoundHTML(c)
		return
	}
	ctx := c.Request.Context()
	cat, err := h.svc.getPublicCategory(ctx, id)
	if errors.Is(err, errNotFound) {
		h.notFoundHTML(c)
		return
	}
	if err != nil {
		h.serverErrorHTML(c, err)
		return
	}

	page, size := parsePageParams(c)
	rows, total, err := h.svc.listTopics(ctx, page, size, "", cat.ID)
	if err != nil {
		h.serverErrorHTML(c, err)
		return
	}
	cards := make([]topicCard, len(rows))
	for i := range rows {
		cards[i] = topicCard{
			ID:         rows[i].ID,
			Title:      rows[i].Title,
			Summary:    listSummary(rows[i].Content, 120),
			Path:       topicPath(rows[i].ID, rows[i].Slug),
			AuthorID:   rows[i].AuthorID,
			ReplyCount: rows[i].ReplyCount,
			CreatedAt:  rows[i].CreatedAt,
		}
	}
	totalPages := int((total + int64(size) - 1) / int64(size))
	if totalPages < 1 {
		totalPages = 1
	}
	site := h.siteName()
	view := listView{
		pageMeta: pageMeta{
			Lang:        portalLang,
			SiteName:    site,
			PageTitle:   cat.Name + " - " + site,
			Description: "浏览分类「" + cat.Name + "」下的公开主题。",
			OGTitle:     cat.Name,
			OGType:      "website",
			Canonical:   publicURL(requestBaseURL(c.Request), categoryPath(cat.ID, topic.Slugify(cat.Name)), nil),
		},
		Heading:     cat.Name,
		ShowFilters: false,
		Topics:      cards,
		Page:        page,
		PageSize:    size,
		TotalPages:  totalPages,
		Total:       total,
	}
	if page > 1 {
		view.PrevURL = pageQuery(page-1, size, "", 0)
	}
	if page < totalPages {
		view.NextURL = pageQuery(page+1, size, "", 0)
	}
	h.renderHTML(c, http.StatusOK, 300, "list", view)
}

// TopicPage GET /public/portal/topic/:key —— 公开主题详情页（HTML）。
// key 可以是纯 ID，也可以是 "ID-slug"（slug 不匹配时仍按 ID 返回，避免旧链接失效）。
func (h *handler) TopicPage(c *gin.Context) {
	id, _, err := parseContentKey(c.Param("key"))
	if err != nil {
		h.notFoundHTML(c)
		return
	}
	ctx := c.Request.Context()
	t, err := h.svc.getTopic(ctx, id)
	if errors.Is(err, errNotFound) {
		// 合并后的源主题不再满足 published 条件；在 404 之前检查 merged_into，
		// 命中则 301 到目标主题，避免旧链接成为死链。
		target, merged, mErr := h.svc.mergedInto(ctx, id)
		if mErr != nil {
			h.serverErrorHTML(c, mErr)
			return
		}
		if merged {
			c.Redirect(http.StatusMovedPermanently, "/t/"+target.String())
			return
		}
		h.notFoundHTML(c)
		return
	}
	if err != nil {
		h.serverErrorHTML(c, err)
		return
	}
	translations, err := h.svc.listTranslations(ctx, id)
	if err != nil {
		h.serverErrorHTML(c, err)
		return
	}

	// 译文语言必须合法且真实存在，否则按不存在处理，避免把任意的 lang 参数
	// 变成可索引的重复页面。
	selected := -1
	if raw := strings.TrimSpace(c.Query("lang")); raw != "" {
		lang := normalizeLang(raw)
		if lang == "" {
			h.notFoundHTML(c)
			return
		}
		for i := range translations {
			if normalizeLang(translations[i].TargetLang) == lang {
				selected = i
				break
			}
		}
		if selected < 0 {
			h.notFoundHTML(c)
			return
		}
	}

	title, content := t.Title, t.Content
	transLang, transStatusText := "", ""
	transOutdated := false
	if selected >= 0 {
		tr := &translations[selected]
		title, content = tr.Title, tr.Content
		transLang = normalizeLang(tr.TargetLang)
		transOutdated = translationOutdated(tr, t.UpdatedAt)
		if transOutdated {
			transStatusText = "已过期"
		} else {
			transStatusText = "已翻译"
		}
	}

	categoryName, err := h.svc.categoryName(ctx, t.CategoryID)
	if err != nil {
		h.serverErrorHTML(c, err)
		return
	}
	replies, err := h.svc.listReplies(ctx, id, maxPublicReplies)
	if err != nil {
		h.serverErrorHTML(c, err)
		return
	}
	attachments, err := h.svc.listAttachments(ctx, id)
	if err != nil {
		h.serverErrorHTML(c, err)
		return
	}

	langs := make([]string, 0, len(translations))
	links := make([]translationLink, 0, len(translations))
	for i := range translations {
		lang := normalizeLang(translations[i].TargetLang)
		if lang == "" {
			continue
		}
		langs = append(langs, lang)
		links = append(links, translationLink{
			Lang:     lang,
			Outdated: translationOutdated(&translations[i], t.UpdatedAt),
			Current:  selected == i,
		})
	}

	// 最佳答案：只认仍存在且已发布的回复；回复被物理删除或隐藏后自动忽略，
	// 因此 reply 模块不需要在删除时回写 accepted_reply_id。
	var accepted *replyView
	var acceptedID idgen.ID
	if t.AcceptedReplyID != 0 {
		ar, err := h.svc.getPublishedReply(ctx, id, t.AcceptedReplyID)
		if err != nil {
			h.serverErrorHTML(c, err)
			return
		}
		if ar != nil {
			acceptedID = ar.ID
			av := replyView{
				ID:        ar.ID,
				AuthorID:  ar.AuthorID,
				ParentID:  ar.ParentID,
				CreatedAt: ar.CreatedAt,
				Accepted:  true,
				Lines:     contentLines(ar.Content),
			}
			accepted = &av
		}
	}

	viewReplies := make([]replyView, len(replies))
	for i := range replies {
		viewReplies[i] = replyView{
			ID:        replies[i].ID,
			AuthorID:  replies[i].AuthorID,
			ParentID:  replies[i].ParentID,
			CreatedAt: replies[i].CreatedAt,
			Accepted:  replies[i].ID == acceptedID,
			Lines:     contentLines(replies[i].Content),
		}
	}

	base := requestBaseURL(c.Request)
	canonicalQuery := url.Values{}
	if transLang != "" {
		canonicalQuery.Set("lang", transLang)
	}
	path := topicPath(t.ID, t.Slug)
	canonical := publicURL(base, path, canonicalQuery)

	desc := plainExcerpt(content, 160)
	if desc == "" {
		desc = title
	}
	inLang := transLang
	if inLang == "" {
		inLang = normalizeLang(t.ContentLang)
	}
	ld := discussionLD{
		Context:       "https://schema.org",
		Type:          "DiscussionForumPosting",
		Headline:      title,
		DatePublished: rfc3339(t.CreatedAt),
		Author:        jsonLDAuthor{Type: "Person", Identifier: t.AuthorID.String()},
		CommentCount:  t.ReplyCount,
		InLanguage:    inLang,
	}

	site := h.siteName()
	catPath := ""
	if t.CategoryID != 0 && categoryName != "" {
		catPath = categoryPath(t.CategoryID, topic.Slugify(categoryName))
	}
	view := topicView{
		pageMeta: pageMeta{
			Lang:        portalLang,
			SiteName:    site,
			PageTitle:   title + " - " + site,
			Description: desc,
			OGTitle:     title,
			OGType:      "article",
			Canonical:   canonical,
			Alternates:  alternateSet(base, path, t.ContentLang, langs),
			JSONLD:      toJSONLD(ld),
		},
		ID:                    t.ID,
		Title:                 title,
		Path:                  path,
		CategoryName:          categoryName,
		CategoryPath:          catPath,
		AuthorID:              t.AuthorID,
		CreatedAt:             t.CreatedAt,
		ReplyCount:            t.ReplyCount,
		ContentLines:          contentLines(content),
		Attachments:           attachmentCards(attachments),
		Accepted:              accepted,
		Replies:               viewReplies,
		RepliesTruncated:      len(replies) >= maxPublicReplies,
		Translations:          links,
		TranslationLang:       transLang,
		TranslationStatusText: transStatusText,
		TranslationOutdated:   transOutdated,
	}
	h.renderHTML(c, http.StatusOK, 300, "topic", view)
}

// WikiPage GET /public/portal/wiki/:slug —— 公开 wiki 详情页（HTML）。
func (h *handler) WikiPage(c *gin.Context) {
	ctx := c.Request.Context()
	w, err := h.svc.getWiki(ctx, c.Param("slug"))
	if errors.Is(err, errNotFound) {
		h.notFoundHTML(c)
		return
	}
	if err != nil {
		h.serverErrorHTML(c, err)
		return
	}
	categoryName, err := h.svc.categoryName(ctx, w.CategoryID)
	if err != nil {
		h.serverErrorHTML(c, err)
		return
	}

	base := requestBaseURL(c.Request)
	canonical := publicURL(base, "/wiki/"+w.Slug, nil)
	desc := plainExcerpt(w.Content, 160)
	if desc == "" {
		desc = w.Title
	}
	ld := articleLD{
		Context:          "https://schema.org",
		Type:             "Article",
		Headline:         w.Title,
		DatePublished:    rfc3339(w.CreatedAt),
		DateModified:     rfc3339(w.UpdatedAt),
		MainEntityOfPage: canonical,
		InLanguage:       portalLang,
	}
	site := h.siteName()
	view := wikiView{
		pageMeta: pageMeta{
			Lang:        portalLang,
			SiteName:    site,
			PageTitle:   w.Title + " - " + site,
			Description: desc,
			OGTitle:     w.Title,
			OGType:      "article",
			Canonical:   canonical,
			JSONLD:      toJSONLD(ld),
		},
		Title:        w.Title,
		Slug:         w.Slug,
		CategoryName: categoryName,
		CreatedAt:    w.CreatedAt,
		UpdatedAt:    w.UpdatedAt,
		ContentLines: contentLines(w.Content),
	}
	h.renderHTML(c, http.StatusOK, 300, "wiki", view)
}

// Sitemap GET /public/portal/sitemap.xml —— 公开主题与公开 wiki 的 sitemap。
func (h *handler) Sitemap(c *gin.Context) {
	items, err := h.svc.sitemapItems(c.Request.Context())
	if err != nil {
		h.serverErrorText(c, err)
		return
	}
	base := requestBaseURL(c.Request)
	entries := make([]sitemapEntry, 0, len(items))
	for _, it := range items {
		switch it.Kind {
		case sitemapKindTopic:
			path := sitemapPath(it.Kind, it.ID, it.Slug)
			e := sitemapEntry{Loc: publicURL(base, path, nil), LastMod: it.LastMod}
			if len(it.Langs) > 0 {
				e.Alternates = alternateSet(base, path, it.OriginalLang, it.Langs)
			}
			entries = append(entries, e)
		case sitemapKindCategory:
			entries = append(entries, sitemapEntry{
				Loc:     publicURL(base, sitemapPath(it.Kind, it.ID, it.Slug), nil),
				LastMod: it.LastMod,
			})
		case sitemapKindWiki:
			if !validSlug(it.Slug) {
				continue
			}
			entries = append(entries, sitemapEntry{
				Loc:     publicURL(base, sitemapPath(it.Kind, it.ID, it.Slug), nil),
				LastMod: it.LastMod,
			})
		}
	}
	body, err := renderSitemap(entries)
	if err != nil {
		h.serverErrorText(c, err)
		return
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "public, max-age=60")
	c.Data(http.StatusOK, "application/xml; charset=utf-8", body)
}

// Robots GET /public/portal/robots.txt。
func (h *handler) Robots(c *gin.Context) {
	body := renderRobots(requestBaseURL(c.Request))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "public, max-age=60")
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(body))
}

// RSS GET /public/portal/rss.xml —— 最近 50 条公开主题的 RSS 2.0 订阅源。
func (h *handler) RSS(c *gin.Context) {
	rows, err := h.svc.rssTopics(c.Request.Context())
	if err != nil {
		h.serverErrorText(c, err)
		return
	}
	base := requestBaseURL(c.Request)
	body, err := renderRSS(base, h.siteName(), rssItems(base, rows, rssMaxItems))
	if err != nil {
		h.serverErrorText(c, err)
		return
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "public, max-age=60")
	c.Data(http.StatusOK, "application/rss+xml; charset=utf-8", body)
}

type replyJSON struct {
	ID        idgen.ID  `json:"id"`
	AuthorID  idgen.ID  `json:"authorId"`
	Content   string    `json:"content"`
	ParentID  idgen.ID  `json:"parentId"`
	CreatedAt time.Time `json:"createdAt"`
}

type replyListJSON struct {
	List  []replyJSON `json:"list"`
	Total int64       `json:"total"`
}

// TopicReplies GET /public/topic/:id/replies —— 登录后论坛页面用的 JSON 回复列表。
func (h *handler) TopicReplies(c *gin.Context) {
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "no-store")
	id, err := parsePathID(c.Param("id"))
	if err != nil {
		response.Fail(c, response.NotFound("error.not_found"))
		return
	}
	ctx := c.Request.Context()
	visible, err := h.svc.topicVisible(ctx, id)
	if err != nil {
		h.log.Error("publicportal: topic visibility query failed", zap.Error(err))
		response.Fail(c, response.Internal())
		return
	}
	if !visible {
		response.Fail(c, response.NotFound("error.not_found"))
		return
	}
	rows, err := h.svc.listReplies(ctx, id, maxPublicReplies)
	if err != nil {
		h.log.Error("publicportal: reply query failed", zap.Error(err))
		response.Fail(c, response.Internal())
		return
	}
	total, err := h.svc.countReplies(ctx, id)
	if err != nil {
		h.log.Error("publicportal: reply count failed", zap.Error(err))
		response.Fail(c, response.Internal())
		return
	}
	list := make([]replyJSON, len(rows))
	for i := range rows {
		list[i] = replyJSON{
			ID:        rows[i].ID,
			AuthorID:  rows[i].AuthorID,
			Content:   rows[i].Content,
			ParentID:  rows[i].ParentID,
			CreatedAt: rows[i].CreatedAt,
		}
	}
	c.Header("X-Content-Type-Options", "nosniff")
	response.OK(c, replyListJSON{List: list, Total: total})
}

func (h *handler) renderHTML(c *gin.Context, status, cacheSeconds int, name string, data any) {
	body, err := renderPortal(name, data)
	if err != nil {
		h.log.Error("publicportal: template render failed", zap.String("template", name), zap.Error(err))
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Cache-Control", "no-store")
		c.Data(http.StatusInternalServerError, "text/html; charset=utf-8",
			[]byte(`<!doctype html><html lang="zh-CN" dir="ltr"><head><meta charset="utf-8"><title>500</title></head><body><p>服务器内部错误。</p></body></html>`))
		return
	}
	c.Header("X-Content-Type-Options", "nosniff")
	if cacheSeconds > 0 {
		c.Header("Cache-Control", fmt.Sprintf("public, max-age=%d", cacheSeconds))
	} else {
		c.Header("Cache-Control", "no-store")
	}
	c.Data(status, "text/html; charset=utf-8", body)
}

func (h *handler) notFoundHTML(c *gin.Context) {
	site := h.siteName()
	h.renderHTML(c, http.StatusNotFound, 0, "error", errorView{
		pageMeta: pageMeta{
			Lang:      portalLang,
			SiteName:  site,
			PageTitle: "页面不存在 - " + site,
			OGTitle:   "页面不存在",
			OGType:    "website",
			NoIndex:   true,
		},
		Code:    http.StatusNotFound,
		Message: "页面不存在或未公开。",
	})
}

func (h *handler) serverErrorHTML(c *gin.Context, err error) {
	h.log.Error("publicportal: request failed", zap.Error(err))
	site := h.siteName()
	h.renderHTML(c, http.StatusInternalServerError, 0, "error", errorView{
		pageMeta: pageMeta{
			Lang:      portalLang,
			SiteName:  site,
			PageTitle: "服务器内部错误 - " + site,
			OGTitle:   "服务器内部错误",
			OGType:    "website",
			NoIndex:   true,
		},
		Code:    http.StatusInternalServerError,
		Message: "服务器内部错误，请稍后重试。",
	})
}

func (h *handler) serverErrorText(c *gin.Context, err error) {
	h.log.Error("publicportal: request failed", zap.Error(err))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusInternalServerError, "text/plain; charset=utf-8", []byte("internal error\n"))
}

func (h *handler) siteName() string {
	if h.cfg != nil {
		if name := strings.TrimSpace(h.cfg.App.Name); name != "" {
			return truncateRunes(name, 60)
		}
	}
	return "NexForum"
}

func parsePageParams(c *gin.Context) (page, size int) {
	page, _ = strconv.Atoi(c.Query("page"))
	size, _ = strconv.Atoi(c.Query("pageSize"))
	if page < 1 {
		page = 1
	}
	if page > 100000 {
		page = 100000
	}
	if size < 1 {
		size = defaultPageSize
	}
	if size > maxPageSize {
		size = maxPageSize
	}
	return page, size
}

func parsePathID(raw string) (idgen.ID, error) {
	id, err := idgen.Parse(raw)
	if err != nil || id <= 0 {
		return 0, errNotFound
	}
	return id, nil
}

func pageQuery(page, size int, keyword string, categoryID idgen.ID) string {
	q := url.Values{}
	q.Set("page", strconv.Itoa(page))
	q.Set("pageSize", strconv.Itoa(size))
	if keyword != "" {
		q.Set("keyword", keyword)
	}
	if categoryID != 0 {
		q.Set("categoryId", categoryID.String())
	}
	return "?" + q.Encode()
}

// translationOutdated 与 topic 模块的判定一致：显式 outdated，或原文更新时间晚于译文来源时间。
func translationOutdated(tr *topic.Translation, topicUpdated time.Time) bool {
	if tr == nil {
		return false
	}
	return tr.Status == "outdated" || topicUpdated.After(tr.SourceUpdatedAt)
}
