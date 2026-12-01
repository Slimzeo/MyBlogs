package handler

import (
	"myblog/internal/middleware"
	"myblog/internal/model"

	"github.com/gin-gonic/gin"
)

type PublicRouteHandlers struct {
	Index           gin.HandlerFunc
	IndexPage       gin.HandlerFunc
	Article         gin.HandlerFunc
	ArticlePreview  gin.HandlerFunc
	ArticleDocument gin.HandlerFunc
	ArticleLike     gin.HandlerFunc
	Comment         gin.HandlerFunc
	Category        gin.HandlerFunc
	Tag             gin.HandlerFunc
	Search          gin.HandlerFunc
	Topics          gin.HandlerFunc
	Blogs           gin.HandlerFunc
	Projects        gin.HandlerFunc
	ProjectRedirect gin.HandlerFunc
	Library         gin.HandlerFunc
	Archives        gin.HandlerFunc
	Links           gin.HandlerFunc
	Logout          gin.HandlerFunc
	ImportAccessKey gin.HandlerFunc
	RevokeAccessKey gin.HandlerFunc
}

type AdminRouteHandlers struct {
	Login              gin.HandlerFunc
	DoLogin            gin.HandlerFunc
	Index              gin.HandlerFunc
	IndexAlias         gin.HandlerFunc
	Logout             gin.HandlerFunc
	Profile            gin.HandlerFunc
	SaveProfile        gin.HandlerFunc
	ChangePassword     gin.HandlerFunc
	Article            gin.HandlerFunc
	NewArticle         gin.HandlerFunc
	EditArticle        gin.HandlerFunc
	PublishArticle     gin.HandlerFunc
	ModifyArticle      gin.HandlerFunc
	DeleteArticle      gin.HandlerFunc
	PreviewArticle     gin.HandlerFunc
	UploadArticleImage gin.HandlerFunc
	ImportArticle      gin.HandlerFunc
	Page               gin.HandlerFunc
	NewPage            gin.HandlerFunc
	EditPage           gin.HandlerFunc
	PublishPage        gin.HandlerFunc
	ModifyPage         gin.HandlerFunc
	DeletePage         gin.HandlerFunc
	ProjectCards       gin.HandlerFunc
	NewProject         gin.HandlerFunc
	EditProject        gin.HandlerFunc
	SaveProject        gin.HandlerFunc
	DeleteProject      gin.HandlerFunc
	Comments           gin.HandlerFunc
	ReplyComment       gin.HandlerFunc
	DeleteComment      gin.HandlerFunc
	UpdateComment      gin.HandlerFunc
	Category           gin.HandlerFunc
	SaveCategory       gin.HandlerFunc
	DeleteCategory     gin.HandlerFunc
	Links              gin.HandlerFunc
	SaveLink           gin.HandlerFunc
	DeleteLink         gin.HandlerFunc
	Attach             gin.HandlerFunc
	UploadAttach       gin.HandlerFunc
	DeleteAttach       gin.HandlerFunc
	Setting            gin.HandlerFunc
	SaveSetting        gin.HandlerFunc
	Backup             gin.HandlerFunc
	APITokens          gin.HandlerFunc
	CreateAPIToken     gin.HandlerFunc
	RevokeAPIToken     gin.HandlerFunc
}

type APIRouteHandlers struct {
	Auth          gin.HandlerFunc
	ImportArticle gin.HandlerFunc
}

type RouteHandlers struct {
	Health    gin.HandlerFunc
	Ready     gin.HandlerFunc
	NotFound  gin.HandlerFunc
	IssueCSRF gin.HandlerFunc
	AdminAuth gin.HandlerFunc
	AdminCSRF gin.HandlerFunc
	AgentAuth gin.HandlerFunc
	Public    PublicRouteHandlers
	Admin     AdminRouteHandlers
	API       APIRouteHandlers
}

func (server *Server) RouteHandlers() RouteHandlers {
	return RouteHandlers{
		Health:    server.health,
		Ready:     server.ready,
		NotFound:  server.customPageOrNotFound,
		IssueCSRF: server.issueCSRFToken(),
		AdminAuth: server.sessions.RequireAdmin(),
		AdminCSRF: middleware.ValidateCSRF(server.sessions),
		AgentAuth: middleware.RequireAPIToken(server.service, model.ScopeArticleImport),
		Public: PublicRouteHandlers{
			Index:           server.index,
			IndexPage:       server.indexPage,
			Article:         server.article,
			ArticlePreview:  server.articlePreview,
			ArticleDocument: server.articleDocument,
			ArticleLike:     server.articleLike,
			Comment:         server.comment,
			Category:        server.category,
			Tag:             server.tag,
			Search:          server.search,
			Topics:          server.topics,
			Blogs:           server.blogs,
			Projects:        server.projects,
			ProjectRedirect: server.projectRedirect,
			Library:         server.library,
			Archives:        server.archives,
			Links:           server.links,
			Logout:          server.publicLogout,
			ImportAccessKey: server.importAccessKey,
			RevokeAccessKey: server.revokeAccessKey,
		},
		Admin: AdminRouteHandlers{
			Login:              server.adminLogin,
			DoLogin:            server.adminDoLogin,
			Index:              server.adminIndex,
			IndexAlias:         server.adminIndex,
			Logout:             server.adminLogout,
			Profile:            server.adminProfile,
			SaveProfile:        server.adminSaveProfile,
			ChangePassword:     server.adminChangePassword,
			Article:            server.adminArticleList,
			NewArticle:         server.adminArticleNew,
			EditArticle:        server.adminArticleEdit,
			PublishArticle:     server.adminArticlePublish,
			ModifyArticle:      server.adminArticleModify,
			DeleteArticle:      server.adminArticleDelete,
			PreviewArticle:     server.adminArticlePreview,
			UploadArticleImage: server.adminArticleImageUpload,
			ImportArticle:      server.adminArticleImport,
			Page:               server.adminPageList,
			NewPage:            server.adminPageNew,
			EditPage:           server.adminPageEdit,
			PublishPage:        server.adminPagePublish,
			ModifyPage:         server.adminPageModify,
			DeletePage:         server.adminPageDelete,
			ProjectCards:       server.adminProjectCards,
			NewProject:         server.adminProjectNew,
			EditProject:        server.adminProjectEdit,
			SaveProject:        server.adminProjectSave,
			DeleteProject:      server.adminProjectDelete,
			Comments:           server.adminCommentList,
			ReplyComment:       server.adminCommentReply,
			DeleteComment:      server.adminCommentDelete,
			UpdateComment:      server.adminCommentStatus,
			Category:           server.adminCategory,
			SaveCategory:       server.adminCategorySave,
			DeleteCategory:     server.adminMetaDelete,
			Links:              server.adminLinks,
			SaveLink:           server.adminLinkSave,
			DeleteLink:         server.adminMetaDelete,
			Attach:             server.adminAttach,
			UploadAttach:       server.adminAttachUpload,
			DeleteAttach:       server.adminAttachDelete,
			Setting:            server.adminSetting,
			SaveSetting:        server.adminSettingSave,
			Backup:             server.adminBackup,
			APITokens:          server.adminAPITokens,
			CreateAPIToken:     server.adminCreateAPIToken,
			RevokeAPIToken:     server.adminRevokeAPIToken,
		},
		API: APIRouteHandlers{
			Auth:          server.apiAuth,
			ImportArticle: server.apiImportArticle,
		},
	}
}

func (server *Server) ApplicationMiddleware() []gin.HandlerFunc {
	return []gin.HandlerFunc{
		middleware.RequestLogger(),
		middleware.SecurityHeaders(),
		middleware.RequestBodyLimit(),
		middleware.StaticCacheHeaders(),
		server.rateLimiter.Middleware(),
		server.sessions.Load(),
	}
}

func (server *Server) UploadDir() string {
	return server.config.UploadDir
}
