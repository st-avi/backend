package consts

const (
	CacheKeyVerifyCreateUser = "verify:create_user:" // 新增使用者時 Email 驗證碼
	CacheAuthRTokenJTI       = "auth:rToken:"        // rToken 白名單 JTI
	CacheWebauthnRegister    = "webauthn:register:"  // Passkey 註冊 challenge（+ userId）
	CacheWebauthnLogin       = "webauthn:login:"     // Passkey 登入 challenge（+ sessionId）

	CacheArticleList10     = "article:list:10"    // 首頁最新 10 篇文章
	CacheArticleListALL    = "article:list:all"   // 文章頁面
	CacheArticleTags       = "article:tags"       // 文章標籤
	CacheArticleCategories = "article:categories" // 文章系列
	CacheArticleCategory   = "article:category:"  // 系列文章列表
	CacheArticleTag        = "article:tag:"       // 標籤文章列表
	CacheArticleInfo       = "article:info:"      // 文章資訊
)
