package publicportal

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"nexforum--git/internal/modules/topic"
	"nexforum--git/pkg/idgen"
)

func TestRenderRSSEscapesUserContent(t *testing.T) {
	when := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	items := []rssItem{{
		Title:       `<script>alert("x")</script>`,
		Link:        `https://forum.example.com/t/1?a=1&b=<x>`,
		GUID:        `https://forum.example.com/t/1?a=1&b=<x>`,
		PubDate:     rssTime(when),
		Description: `a & b < c "quoted"`,
	}}
	body, err := renderRSS("https://forum.example.com", `<Forum & "Co">`, items)
	if err != nil {
		t.Fatalf("renderRSS: %v", err)
	}
	s := string(body)

	for _, want := range []string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		`<rss version="2.0">`,
		`&lt;Forum &amp; &#34;Co&#34;&gt;`,
		`<link>https://forum.example.com/</link>`,
		`&lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt;`,
		`<guid isPermaLink="true">https://forum.example.com/t/1?a=1&amp;b=&lt;x&gt;</guid>`,
		`<pubDate>Tue, 02 Jan 2024 03:04:05 +0000</pubDate>`,
		`a &amp; b &lt; c &#34;quoted&#34;`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("rss missing %q\n%s", want, s)
		}
	}
	if strings.Contains(s, "<script>") || strings.Contains(s, `"Co"`) {
		t.Fatalf("rss contains unescaped user content: %s", s)
	}
	if n := strings.Count(s, "<item>"); n != 1 {
		t.Fatalf("item count = %d, want 1", n)
	}
}

func rssTestTopic(id idgen.ID, title, content string, created time.Time) topic.Topic {
	t := topic.Topic{Title: title, Content: content}
	t.ID = id
	t.CreatedAt = created
	return t
}

func TestRSSItemsFilterAndLimit(t *testing.T) {
	when := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	rows := make([]topic.Topic, 0, 62)
	rows = append(rows, rssTestTopic(0, "invalid id", "x", when))
	for i := 1; i <= 60; i++ {
		rows = append(rows, rssTestTopic(idgen.ID(i), fmt.Sprintf("T%d", i), "hello", when))
	}

	items := rssItems("https://forum.example.com", rows, 50)
	if len(items) != 50 {
		t.Fatalf("items = %d, want 50", len(items))
	}
	if items[0].Title != "T1" || items[0].Link != "https://forum.example.com/t/1" {
		t.Fatalf("first item = %+v", items[0])
	}
	if items[49].Title != "T50" {
		t.Fatalf("last item = %+v", items[49])
	}
	for _, it := range items {
		if it.Title == "invalid id" {
			t.Fatalf("zero-ID topic should be filtered out")
		}
	}

	if got := rssItems("https://forum.example.com", rows, 5); len(got) != 5 || got[4].Title != "T5" {
		t.Fatalf("limit 5 items = %+v", got)
	}
	if got := rssItems("https://forum.example.com", rows, 500); len(got) != 50 {
		t.Fatalf("limit above cap = %d, want 50", len(got))
	}
}

func TestRSSItemsFallbackAndZeroTime(t *testing.T) {
	when := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	rows := []topic.Topic{
		rssTestTopic(7, "标题", "   ", time.Time{}),
		rssTestTopic(8, "标题2", "  <b>bold</b> &amp; text  ", when),
	}
	items := rssItems("https://forum.example.com", rows, 50)
	if len(items) != 2 {
		t.Fatalf("items = %d", len(items))
	}
	if items[0].Description != "标题" {
		t.Fatalf("description fallback = %q", items[0].Description)
	}
	if items[0].PubDate != "" {
		t.Fatalf("zero time pubDate = %q, want empty", items[0].PubDate)
	}
	if items[1].Description != "bold & text" {
		t.Fatalf("markup should be stripped from description: %q", items[1].Description)
	}
}

func TestRSSTopicsScopeSQL(t *testing.T) {
	db := newScopeTestDB(t)
	s := &service{db: db}
	var rows []topic.Topic
	stmt := s.rssTopicsQuery(context.Background()).
		Session(&gorm.Session{DryRun: true}).
		Find(&rows).Statement
	sql := stmt.SQL.String()
	if sql == "" {
		t.Fatal("dry-run SQL is empty")
	}
	for _, want := range []string{
		"status = ?",
		"organization_id = ?",
		"category_id IN",
		"is_public = ?",
		"ORDER BY created_at DESC",
		"LIMIT",
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("RSS scope SQL missing %q: %s", want, sql)
		}
	}
}
