package consts

const (
	CacheVerifyCodePrefix   = "verify:"               // Email 驗證碼（+ purpose + ":" + 種類 + ":" + email）
	CacheAuthRTokenJTI      = "auth:rToken:"          // rToken 白名單 JTI
	CacheWebauthnRegister   = "webauthn:register:"    // Passkey 註冊 challenge（+ userId）
	CacheWebauthnLogin      = "webauthn:login:"       // Passkey 登入 challenge（+ sessionId）
	CacheRegisterSession    = "register:session:"     // 註冊暫存資料（+ sessionId）
	CacheRegisterAttempts   = "register:attempts:"    // 註冊 TOTP 嘗試次數（+ sessionId）
	CacheTotpUsed           = "totp:used:"            // 已使用的 TOTP 碼（+ userId + ":" + code）
	CacheAuthUserRTokens    = "auth:user_rTokens:"    // 使用者的 rToken JTI 集合（Set，+ userId），供撤銷所有 session
	CacheAuthRevokedBefore  = "auth:revoked_before:"  // 此時間戳（秒）之前簽發的 aToken 一律無效（+ userId）
	CacheReauthAttempts     = "reauth:attempts:"      // 重新驗證失敗次數（+ userId）
	CacheEmailChange        = "email_change:"         // 變更信箱流程中待驗證的新信箱（+ userId）
	CacheTotpReset          = "totp_reset:"           // 重設驗證器流程中待驗證的新 TOTP secret（已加密，+ userId）
	CacheTotpResetAttempts  = "totp_reset:attempts:"  // 重設驗證器 TOTP 嘗試次數（+ userId）
	CacheLoginAttemptsEmail = "login:attempts:email:" // 登入失敗次數（+ 正規化後的 email）
	CacheLoginAttemptsIp    = "login:attempts:ip:"    // 登入失敗次數（+ client IP）
	CachePasswordResetIp    = "password_reset:ip:"    // 同一 IP 寄送重設密碼驗證碼次數（+ client IP）

	CacheArticleList10     = "article:list:10"    // 首頁最新 10 篇文章
	CacheArticleListALL    = "article:list:all"   // 文章頁面
	CacheArticleTags       = "article:tags"       // 文章標籤
	CacheArticleCategories = "article:categories" // 文章系列
	CacheArticleCategory   = "article:category:"  // 系列文章列表
	CacheArticleTag        = "article:tag:"       // 標籤文章列表
	CacheArticleInfo       = "article:info:"      // 文章資訊

	CacheSitemap = "sitemap" // sitemap.xml
)
