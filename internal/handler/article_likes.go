package handler

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"strconv"

	"myblog/internal/service"

	"github.com/gin-gonic/gin"
)

const (
	articleLikeCookie = "blog_like_visitor"
	likeVisitorBytes  = 16
)

func (server *Server) articleLike(context *gin.Context) {
	context.Header("Cache-Control", "private, no-store")
	context.Writer.Header().Add("Vary", "Cookie")
	cid, err := strconv.Atoi(context.Param("id"))
	if err != nil || cid <= 0 {
		context.Status(http.StatusNotFound)
		return
	}
	visitorHash := articleLikeVisitorHash(context.Request)
	if context.Request.Method == http.MethodGet {
		state, err := server.service.ArticleLikeState(cid, visitorHash)
		if writeArticleLikeError(context, cid, err) {
			return
		}
		if visitorHash == "" {
			var id [likeVisitorBytes]byte
			rand.Read(id[:])
			http.SetCookie(context.Writer, &http.Cookie{
				Name:     articleLikeCookie,
				Value:    hex.EncodeToString(id[:]),
				Path:     "/article/",
				MaxAge:   365 * 24 * 60 * 60,
				HttpOnly: true,
				Secure:   server.config.CookieSecure || context.Request.TLS != nil,
				SameSite: http.SameSiteLaxMode,
			})
		}
		respondOK(context, struct {
			service.ArticleLikeState
			CSRFToken string `json:"csrfToken"`
		}{state, context.GetString("csrf_token")})
		return
	}

	var update struct {
		Liked *bool `json:"liked"`
	}
	if visitorHash == "" || context.ShouldBindJSON(&update) != nil || update.Liked == nil {
		context.Status(http.StatusBadRequest)
		return
	}
	state, err := server.service.SetArticleLike(cid, visitorHash, *update.Liked)
	if !writeArticleLikeError(context, cid, err) {
		respondOK(context, state)
	}
}

func articleLikeVisitorHash(request *http.Request) string {
	cookie, err := request.Cookie(articleLikeCookie)
	if err != nil || len(cookie.Value) != hex.EncodedLen(likeVisitorBytes) {
		return ""
	}
	id, err := hex.DecodeString(cookie.Value)
	if err != nil {
		return ""
	}
	digest := sha256.Sum256(id)
	return hex.EncodeToString(digest[:])
}

func writeArticleLikeError(context *gin.Context, cid int, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, service.ErrLikeArticleUnavailable) {
		context.Status(http.StatusNotFound)
		return true
	}
	log.Printf("article like cid=%d: %v", cid, err)
	context.Status(http.StatusInternalServerError)
	return true
}
