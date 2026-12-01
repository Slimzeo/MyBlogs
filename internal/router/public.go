package router

import (
	"github.com/gin-gonic/gin"
	"myblog/internal/handler"
)

func registerPublicRoutes(engine *gin.Engine, routes handler.PublicRouteHandlers, csrf gin.HandlerFunc) {
	engine.GET("/", routes.Index)
	engine.GET("/index", routes.Index)
	engine.GET("/page/:page", routes.IndexPage)
	engine.GET("/article/:id", routes.Article)
	engine.GET("/article/:id/preview", routes.ArticlePreview)
	engine.GET("/article/:id/document", routes.ArticleDocument)
	engine.GET("/article/:id/like", routes.ArticleLike)
	engine.POST("/article/:id/like", csrf, routes.ArticleLike)
	engine.POST("/comment", routes.Comment)
	engine.GET("/category/:keyword", routes.Category)
	engine.GET("/category/:keyword/:page", routes.Category)
	engine.GET("/tag/:name", routes.Tag)
	engine.GET("/tag/:name/:page", routes.Tag)
	engine.GET("/search/:keyword", routes.Search)
	engine.GET("/search/:keyword/:page", routes.Search)
	engine.GET("/blogs", routes.Blogs)
	engine.GET("/projects", routes.Projects)
	engine.GET("/projects/:slug", routes.ProjectRedirect)
	engine.GET("/topics", routes.Topics)
	engine.GET("/notes", routes.Topics)
	engine.GET("/categories", routes.Library)
	engine.GET("/tags", routes.Library)
	engine.GET("/archives", routes.Archives)
	engine.GET("/links", routes.Links)
	engine.GET("/logout", routes.Logout)
	engine.POST("/access-key", csrf, routes.ImportAccessKey)
	engine.POST("/access-key/revoke", csrf, routes.RevokeAccessKey)
}
