package consts

// SitemapStaticPaths 前台固定頁面
var SitemapStaticPaths = []string{
	"/",
	"/articles",
	"/tools",
	"/terms",
}

// SitemapToolSlugs 小工具 slug，需與 frontend/app/utils/tools/registry.ts 保持一致
var SitemapToolSlugs = []string{
	"qrcode",
	"base64-image",
	"unicode",
	"url-codec",
	"json",
	"diff",
}
