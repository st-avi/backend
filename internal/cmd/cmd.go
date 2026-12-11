package cmd

import (
	"backend/api"
	"backend/internal/controller/article"
	"backend/internal/controller/auth"
	"backend/internal/controller/passkey"
	"backend/internal/controller/sitemap"
	"backend/internal/controller/user"
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "start http server",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			s := g.Server()
			s.BindHandler("GET:/sitemap.xml", sitemap.Sitemap)
			s.Group("/", func(group *ghttp.RouterGroup) {
				group.Middleware(ghttp.MiddlewareHandlerResponse)
				group.Middleware(MiddlewareCORS)
				group.Bind(
					article.NewV1().GetArticle,
					article.NewV1().GetArticles,
					article.NewV1().GetArticles10,
					article.NewV1().GetCategories,
					article.NewV1().GetCategory,
					article.NewV1().GetTag,
					article.NewV1().GetTags,
					article.NewV1().SearchArticles,
					auth.NewV1().Login,
					auth.NewV1().Refresh,
					auth.NewV1().ResetPassword,
					auth.NewV1().SendPasswordResetCode,
					passkey.NewV1().BeginPasskeyLogin,
					passkey.NewV1().FinishPasskeyLogin,
					user.NewV1().BeginRegister,
					user.NewV1().FinishRegister,
					user.NewV1().SendRegisterVerifyCode,
				)
				group.Group("/", func(authGroup *ghttp.RouterGroup) {
					authGroup.Middleware(MiddlewareAuth)
					authGroup.Bind(
						auth.NewV1().AuthMe,
						auth.NewV1().Logout,
						passkey.NewV1().BeginPasskeyRegistration,
						passkey.NewV1().DeletePasskey,
						passkey.NewV1().FinishPasskeyRegistration,
						passkey.NewV1().GetPasskeys,
						passkey.NewV1().UpdatePasskey,
						user.NewV1().BeginChangeEmail,
						user.NewV1().BeginResetTotp,
						user.NewV1().DeleteUser,
						user.NewV1().FinishChangeEmail,
						user.NewV1().FinishResetTotp,
						user.NewV1().GetProfile,
						user.NewV1().ResendChangeEmailCode,
						user.NewV1().UpdatePassword,
						user.NewV1().UpdateProfile,
					)
				})
				group.Group("/admin", func(adminGroup *ghttp.RouterGroup) {
					adminGroup.Middleware(MiddlewareAuth)
					adminGroup.Middleware(MiddlewareAdmin)
					adminGroup.Bind(
						article.NewV1().CreateArticle,
						article.NewV1().CreateCategory,
						article.NewV1().CreateTag,
						article.NewV1().DeleteArticle,
						article.NewV1().GetAdminArticle,
						article.NewV1().GetAdminArticles,
						article.NewV1().GetAdminCategories,
						article.NewV1().GetAdminTags,
						article.NewV1().UpdateArticle,
						article.NewV1().UpdateCategory,
						article.NewV1().UpdateTag,
						user.NewV1().GetUsers,
					)
				})
			})
			oai := s.GetOpenApi()
			oai.Config.CommonResponse = api.CommonRes{}
			oai.Config.CommonResponseDataField = `Data`
			s.Run()
			return nil
		},
	}
)
