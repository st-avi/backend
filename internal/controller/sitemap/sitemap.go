package sitemap

import (
	"backend/internal/consts"
	"backend/internal/dao"
	"backend/utility"
	"context"
	"encoding/xml"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// Sitemap GET /sitemap.xml，直接輸出 XML（不經過 JSON 回應包裝）
func Sitemap(r *ghttp.Request) {
	body, err := getSitemap(r.Context())
	if err != nil {
		g.Log().Error(r.Context(), "產生 sitemap 失敗: ", err)
		r.Response.WriteStatusExit(http.StatusInternalServerError)
	}
	r.Response.Header().Set("Content-Type", "application/xml; charset=utf-8")
	r.Response.Header().Set("Cache-Control", "public, max-age=3600")
	r.Response.Write(body)
}

const cacheTTL = 6 * 60 * 60 // 秒；文章異動時會主動清除，TTL 僅作保險

type urlSet struct {
	XMLName xml.Name `xml:"urlset"`
	Xmlns   string   `xml:"xmlns,attr"`
	URLs    []urlRow `xml:"url"`
}

type urlRow struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

// getSitemap 取得 sitemap XML，優先讀快取
func getSitemap(ctx context.Context) ([]byte, error) {
	if v, err := g.Redis().Get(ctx, consts.CacheSitemap); err == nil && !v.IsEmpty() {
		return v.Bytes(), nil
	}

	body, err := build(ctx)
	if err != nil {
		return nil, err
	}
	if err := g.Redis().SetEX(ctx, consts.CacheSitemap, string(body), cacheTTL); err != nil {
		g.Log().Error(ctx, "寫入 sitemap 快取失敗: ", err)
	}
	return body, nil
}

func build(ctx context.Context) ([]byte, error) {
	base := strings.TrimRight(utility.SiteUrl, "/")
	loc := func(path string) string { return base + path }
	lastMod := func(r gdb.Record, field string) string {
		if t := r[field].GTime(); t != nil && !t.IsZero() {
			return t.Time.UTC().Format(time.RFC3339)
		}
		return ""
	}

	articles, err := dao.Articles.Ctx(ctx).
		Fields("slug, updated_at").
		Where("status", consts.ArticlePublished).
		Order("published_at DESC").
		All()
	if err != nil {
		return nil, err
	}

	// 只列出有已發佈文章的系列與標籤，lastmod 取其文章最新的更新時間
	categories, err := dao.Categories.Ctx(ctx).As("c").
		Fields("c.slug, MAX(a.updated_at) AS updated_at").
		InnerJoin("articles a", "a.category_id = c.id").
		Where("a.status", consts.ArticlePublished).
		Group("c.slug").
		Order("c.slug").
		All()
	if err != nil {
		return nil, err
	}

	tags, err := dao.Tags.Ctx(ctx).As("t").
		Fields("t.slug, MAX(a.updated_at) AS updated_at").
		InnerJoin("article_tags at", "at.tag_id = t.id").
		InnerJoin("articles a", "a.id = at.article_id").
		Where("a.status", consts.ArticlePublished).
		Group("t.slug").
		Order("t.slug").
		All()
	if err != nil {
		return nil, err
	}

	// 首頁與文章列表的 lastmod 取全站文章最新更新時間
	latest := ""
	for _, a := range articles {
		if m := lastMod(a, "updated_at"); m > latest {
			latest = m
		}
	}

	set := urlSet{Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	for _, p := range consts.SitemapStaticPaths {
		row := urlRow{Loc: loc(p)}
		if p == "/" || p == "/articles" {
			row.LastMod = latest
		}
		set.URLs = append(set.URLs, row)
	}
	for _, slug := range consts.SitemapToolSlugs {
		set.URLs = append(set.URLs, urlRow{Loc: loc("/tools/" + url.PathEscape(slug))})
	}
	for _, a := range articles {
		set.URLs = append(set.URLs, urlRow{
			Loc:     loc("/articles/" + url.PathEscape(a["slug"].String())),
			LastMod: lastMod(a, "updated_at"),
		})
	}
	for _, c := range categories {
		set.URLs = append(set.URLs, urlRow{
			Loc:     loc("/categories/" + url.PathEscape(c["slug"].String())),
			LastMod: lastMod(c, "updated_at"),
		})
	}
	for _, t := range tags {
		set.URLs = append(set.URLs, urlRow{
			Loc:     loc("/tags/" + url.PathEscape(t["slug"].String())),
			LastMod: lastMod(t, "updated_at"),
		})
	}

	out, err := xml.Marshal(set)
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), out...), nil
}
