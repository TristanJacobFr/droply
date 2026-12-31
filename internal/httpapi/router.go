package httpapi

import (
	"context"
	"strings"
	"time"

	"github.com/TristanJacobFr/DroplyBackend/internal/config"
	"github.com/TristanJacobFr/DroplyBackend/internal/files"
	"github.com/TristanJacobFr/DroplyBackend/internal/httpapi/middleware"
	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type Handler struct {
	files           *files.Service
	accounts        *identity.Service
	providers       map[string]identity.Provider
	secureCookies   bool
	sessionDuration time.Duration
}

func NewRouter(ctx context.Context, files *files.Service, accounts *identity.Service, providers []identity.Provider, cfg config.HTTP, sessionDuration time.Duration) *gin.Engine {
	h := &Handler{
		files:           files,
		accounts:        accounts,
		providers:       make(map[string]identity.Provider, len(providers)),
		secureCookies:   cfg.SecureCookies,
		sessionDuration: sessionDuration,
	}
	for _, provider := range providers {
		h.providers[provider.Name()] = provider
	}

	globalLimiter := middleware.NewRateLimiter(
		rate.Limit(cfg.Global.RequestsPerSecond),
		cfg.Global.Burst,
		10000,
	)

	uploadLimiter := middleware.NewRateLimiter(
		rate.Limit(cfg.Upload.RequestsPerSecond),
		cfg.Upload.Burst,
		10000,
	)

	authLimiter := middleware.NewRateLimiter(
		rate.Limit(cfg.Auth.RequestsPerSecond),
		cfg.Auth.Burst,
		10000,
	)

	downloadLimiter := middleware.NewRateLimiter(
		rate.Limit(cfg.Download.RequestsPerSecond),
		cfg.Download.Burst,
		10000,
	)

	r := gin.New()

	r.Use(gin.LoggerWithConfig(gin.LoggerConfig{SkipQueryString: true}))
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())

	r.Use(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/v1/files/") || c.Request.URL.Path == "/api/v1/upload" {
			c.Header("Access-Control-Allow-Origin", "*")
		}
		c.Next()
	})

	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		panic(err)
	}

	r.ForwardedByClientIP = true
	r.RemoteIPHeaders = []string{"X-Forwarded-For"}
	r.HandleMethodNotAllowed = true

	for _, limiter := range []*middleware.RateLimiter{
		globalLimiter,
		uploadLimiter,
		authLimiter,
		downloadLimiter,
	} {
		go limiter.StartCleanup(
			ctx,
			time.Minute,
			15*time.Minute,
		)
	}

	r.Use(
		globalLimiter.Middleware(middleware.IPKey),
	)

	api := r.Group("/api/v1")
	{
		api.GET("/auth/:provider", authLimiter.Middleware(middleware.IPKey), h.login)
		api.GET("/auth/callback/:provider/", authLimiter.Middleware(middleware.IPKey), h.callback)
		api.GET("/auth/me", h.me)
		api.POST("/auth/logout", h.logout)
		api.GET("/me/files", h.MyFiles)
		api.POST("/upload", uploadLimiter.Middleware(middleware.IPKey), h.Upload)
		api.GET("/files/:fileId", h.FileInfo)
		api.GET("/download/:fileId", downloadLimiter.Middleware(middleware.IPKey), h.Download)
	}
	r.GET("/auth/callback/:provider/", authLimiter.Middleware(middleware.IPKey), h.callback)
	registerWebRoutes(r)

	return r
}
