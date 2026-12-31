package httpapi

import (
	"strings"

	"github.com/TristanJacobFr/DroplyBackend/internal/auth"
	"github.com/TristanJacobFr/DroplyBackend/internal/file"
	"github.com/TristanJacobFr/DroplyBackend/internal/httpapi/middleware"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	files         *file.Service
	accounts      *auth.Service
	providers     map[string]auth.Provider
	secureCookies bool
}

func NewRouter(files *file.Service, accounts *auth.Service, providers []auth.Provider, secureCookies bool) *gin.Engine {
	h := &Handler{
		files:         files,
		accounts:      accounts,
		providers:     make(map[string]auth.Provider, len(providers)),
		secureCookies: secureCookies,
	}
	for _, provider := range providers {
		h.providers[provider.Name()] = provider
	}

	r := gin.New()

	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())

	r.Use(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/v1/files/") || c.Request.URL.Path == "/api/v1/upload" {
			c.Header("Access-Control-Allow-Origin", "*")
		}
		c.Next()
	})

	if err := r.SetTrustedProxies([]string{
		"127.0.0.1",
		"::1",
	}); err != nil {
		panic(err)
	}

	r.ForwardedByClientIP = true
	r.RemoteIPHeaders = []string{"X-Frowarded-For"}
	r.HandleMethodNotAllowed = true

	api := r.Group("/api/v1")
	{
		api.GET("/auth/:provider", h.login)
		api.GET("/auth/callback/:provider/", h.callback)
		api.GET("/auth/me", h.me)
		api.POST("/auth/logout", h.logout)
		api.POST("/upload", h.Upload)
		api.GET("/files/:fileId", h.FileInfo)
		api.GET("/download/:fileId", h.Download)
	}
	r.GET("/auth/callback/:provider/", h.callback)
	registerWebRoutes(r)

	return r
}
