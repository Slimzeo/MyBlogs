package handler_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"myblog/config"
	"myblog/internal/cache"
	"myblog/internal/db"
	"myblog/internal/handler"
	"myblog/internal/model"
	"myblog/internal/router"
	"myblog/internal/service"

	"github.com/gin-gonic/gin"
)

func TestArticleLikes(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	directory := t.TempDir()
	cfg := &config.Config{
		DBDriver:             "sqlite",
		DBDSN:                filepath.Join(directory, "likes.db") + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)",
		DBMaxOpenConns:       5,
		DBMaxIdleConns:       2,
		DBConnMaxLifetime:    time.Minute,
		SessionSecret:        "article-like-test-secret-0123456789abcdef",
		UploadDir:            filepath.Join(directory, "upload"),
		HitFlushEvery:        100,
		RateLimitRPS:         1000,
		RateLimitBurst:       2000,
		AdminUsername:        "like-admin",
		AdminEmail:           "likes@example.com",
		AdminInitialPassword: randomTestPassword(t),
	}
	database, err := db.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	applicationCache := cache.New()
	services := service.New(database, applicationCache, cfg)
	server, err := handler.NewServer(cfg, services, filepath.Join("..", "..", "templates"))
	if err != nil {
		t.Fatal(err)
	}
	testServer := httptest.NewServer(router.New(server, filepath.Join("..", "..", "static")))
	t.Cleanup(func() {
		testServer.Close()
		server.Close()
		applicationCache.Close()
		sqlDB, _ := database.DB()
		_ = sqlDB.Close()
	})

	var article model.Content
	if err := database.Where("slug = ?", "welcome").First(&article).Error; err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/article/%d/like", article.Cid)
	first := newCookieClient(t)
	second := newCookieClient(t)
	type likePayload struct {
		service.ArticleLikeState
		CSRFToken string `json:"csrfToken"`
	}
	request := func(client *http.Client, method, path, csrf, body string, wantStatus int, want service.ArticleLikeState) likePayload {
		t.Helper()
		req, err := http.NewRequest(method, testServer.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-CSRF-Token", csrf)
		response, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != wantStatus {
			t.Fatalf("%s %s: status %d, want %d", method, path, response.StatusCode, wantStatus)
		}
		if wantStatus != http.StatusOK {
			return likePayload{}
		}
		if response.Header.Get("Cache-Control") != "private, no-store" {
			t.Fatal("article like state is cacheable")
		}
		result := struct {
			Success bool        `json:"success"`
			Payload likePayload `json:"payload"`
		}{}
		if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
			t.Fatal(err)
		}
		if !result.Success || result.Payload.ArticleLikeState != want {
			t.Fatalf("%s %s: state %+v, want %+v", method, path, result.Payload.ArticleLikeState, want)
		}
		return result.Payload
	}

	empty := service.ArticleLikeState{}
	token := request(first, http.MethodGet, path, "", "", http.StatusOK, empty).CSRFToken
	if token == "" {
		t.Fatal("article like state is missing a CSRF token")
	}
	request(first, http.MethodPost, path, "", `{"liked":true}`, http.StatusBadRequest, empty)
	request(second, http.MethodPost, path, token, `{"liked":true}`, http.StatusBadRequest, empty)
	request(first, http.MethodPost, path, token, `{}`, http.StatusBadRequest, empty)
	oneLike := service.ArticleLikeState{Count: 1, Liked: true}
	for range 2 {
		request(first, http.MethodPost, path, token, `{"liked":true}`, http.StatusOK, oneLike)
	}
	request(first, http.MethodGet, path, "", "", http.StatusOK, oneLike)
	secondToken := request(second, http.MethodGet, path, "", "", http.StatusOK, service.ArticleLikeState{Count: 1}).CSRFToken
	request(second, http.MethodPost, path, secondToken, `{"liked":true}`, http.StatusOK, service.ArticleLikeState{Count: 2, Liked: true})
	for range 2 {
		request(first, http.MethodPost, path, token, `{"liked":false}`, http.StatusOK, service.ArticleLikeState{Count: 1})
	}
	request(second, http.MethodGet, path, "", "", http.StatusOK, oneLike)

	admin := authenticatedClient(t, testServer.URL, cfg.AdminUsername, cfg.AdminInitialPassword)
	response, err := admin.Get(testServer.URL + "/admin/article")
	if err != nil {
		t.Fatal(err)
	}
	adminHTML, err := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if err != nil || response.StatusCode != http.StatusOK ||
		!strings.Contains(string(adminHTML), ">点赞</th>") ||
		!strings.Contains(string(adminHTML), "<td>0</td>\n            <td>1</td>\n            <td>0</td>") {
		t.Fatalf("article list did not render the recorded like: %v", err)
	}

	article.Status = model.TypePrivate
	if err := services.UpdateArticle(&article); err != nil {
		t.Fatal(err)
	}
	request(first, http.MethodGet, path, "", "", http.StatusNotFound, empty)
	request(first, http.MethodPost, path, token, `{"liked":true}`, http.StatusNotFound, empty)
	article.Status = model.TypePublish
	if err := services.UpdateArticle(&article); err != nil {
		t.Fatal(err)
	}
	request(first, http.MethodGet, path, "", "", http.StatusOK, service.ArticleLikeState{Count: 1})
	if err := services.DeleteByCid(article.Cid); err != nil {
		t.Fatal(err)
	}
	request(first, http.MethodPost, path, token, `{"liked":true}`, http.StatusNotFound, empty)
	var remaining int64
	if err := database.Model(&model.ArticleLike{}).Count(&remaining).Error; err != nil || remaining != 0 {
		t.Fatalf("likes after deleting article = %d, err = %v", remaining, err)
	}
}
