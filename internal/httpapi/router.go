package httpapi

import (
	"context"
	"io"
	"strings"
	"time"
	"uuid"

	"github.com/TristanJacobFr/DroplyBackend/internal/config"
	"github.com/TristanJacobFr/DroplyBackend/internal/files"
	"github.com/TristanJacobFr/DroplyBackend/internal/httpapi/middleware"
	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
	"github.com/TristanJacobFr/DroplyBackend/internal/metrics"
	"github.com/TristanJacobFr/DroplyBackend/internal/web"
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type FileService interface {
	StageUpload(context.Context, string, io.Reader) (files.PendingUpload, error)
	CompleteUpload(context.Context, files.PendingUpload, *string, string) (uuid.UUID, error)
	AbortUpload(context.Context, files.PendingUpload) error
	FileInfo(context.Context, uuid.UUID) (files.Info, error)
	GetFileByID(context.Context, uuid.UUID) (files.File, error)
	ListByAuthorID(context.Context, string, files.PageRequest) (files.Page, error)
	DeleteOwned(context.Context, uuid.UUID, string) (bool, error)
}

type RouterFileService interface {
	FileService
	AdminFileService
}

type AuthService interface {
	middleware.SessionResolver
	SignIn(context.Context, identity.Provider, string) (identity.Account, string, error)
	Logout(context.Context, string) error
}

type FileHandler struct {
	files          FileService
	maxUploadBytes int64
	uploadSlots    chan struct{}
}

type AuthHandler struct {
	accounts        AuthService
	providers       map[string]identity.Provider
	secureCookies   bool
	sessionDuration time.Duration
}

func NewRouter(ctx context.Context, fileService RouterFileService, accounts AuthService, providers []identity.Provider, cfg config.HTTP, sessionDuration time.Duration, healthCheck func(context.Context) error, counters *metrics.Counters, overview AdminOverview) *gin.Engine {
	adminHandler := &AdminHandler{files: fileService, overview: overview, counters: counters}
	fileHandler := &FileHandler{files: fileService, maxUploadBytes: cfg.MaxUploadBytes, uploadSlots: make(chan struct{}, cfg.MaxConcurrentUploads)}
	authHandler := &AuthHandler{
		accounts:        accounts,
		providers:       make(map[string]identity.Provider, len(providers)),
		secureCookies:   cfg.SecureCookies,
		sessionDuration: sessionDuration,
	}
	for _, provider := range providers {
		authHandler.providers[provider.Name()] = provider
	}

	globalLimiter := middleware.NewRateLimiter(
		rate.Limit(cfg.Global.RequestsPerSecond),
		cfg.Global.Burst,
		cfg.RateLimitMaxKeys,
	)

	uploadLimiter := middleware.NewRateLimiter(
		rate.Limit(cfg.Upload.RequestsPerSecond),
		cfg.Upload.Burst,
		cfg.RateLimitMaxKeys,
	)

	authLimiter := middleware.NewRateLimiter(
		rate.Limit(cfg.Auth.RequestsPerSecond),
		cfg.Auth.Burst,
		cfg.RateLimitMaxKeys,
	)

	downloadLimiter := middleware.NewRateLimiter(
		rate.Limit(cfg.Download.RequestsPerSecond),
		cfg.Download.Burst,
		cfg.RateLimitMaxKeys,
	)

	r := gin.New()

	r.Use(middleware.RequestLog(counters))
	r.Use(gin.CustomRecoveryWithWriter(io.Discard, middleware.Recover))
	r.Use(middleware.SecurityHeaders(cfg.SecureCookies))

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
	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			respondError(c, 404, "NOT_FOUND", "Route not found")
			return
		}
		c.Status(404)
	})
	r.NoMethod(func(c *gin.Context) {
		respondError(c, 405, "METHOD_NOT_ALLOWED", "Method not allowed")
	})

	for _, limiter := range []*middleware.RateLimiter{
		globalLimiter,
		uploadLimiter,
		authLimiter,
		downloadLimiter,
	} {
		go limiter.StartCleanup(
			ctx,
			cfg.RateLimitCleanupInterval,
			cfg.RateLimitMaxAge,
		)
	}

	r.Use(globalLimiter.Middleware(middleware.IPKey))
	r.GET("/healthz", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		if healthCheck != nil {
			ctx, cancel := context.WithTimeout(c.Request.Context(), time.Second)
			defer cancel()
			if err := healthCheck(ctx); err != nil {
				respondError(c, 503, "UNAVAILABLE", "Service unavailable")
				return
			}
		}
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	{
		api.GET("/auth/:provider", authLimiter.Middleware(middleware.IPKey), authHandler.login)
		api.GET("/auth/callback/:provider/", authLimiter.Middleware(middleware.IPKey), authHandler.callback)
		api.GET("/auth/me", middleware.RequireAuth(accounts), authHandler.me)
		api.POST("/auth/logout", middleware.ProtectSessionWrites(cfg.PublicOrigin), authHandler.logout)
		api.GET("/me/files", middleware.RequireAuth(accounts), fileHandler.MyFiles)
		api.POST("/upload", uploadLimiter.Middleware(middleware.IPKey), middleware.ProtectSessionWrites(cfg.PublicOrigin), middleware.OptionalAuth(accounts), fileHandler.Upload)
		api.GET("/files/:fileId", middleware.OptionalAuth(accounts), fileHandler.FileInfo)
		api.DELETE("/files/:fileId", middleware.ProtectSessionWrites(cfg.PublicOrigin), middleware.RequireAuth(accounts), fileHandler.DeleteOwned)
		api.GET("/download/:fileId", downloadLimiter.Middleware(middleware.IPKey), fileHandler.Download)
	}
	adminAPI := api.Group("/admin", middleware.RequireAuth(accounts), middleware.RequireAdmin)
	adminAPI.GET("/overview", adminHandler.Overview)
	adminAPI.GET("/files", adminHandler.ListFiles)
	adminAPI.DELETE("/files/:fileId", middleware.ProtectSessionWrites(cfg.PublicOrigin), adminHandler.DeleteFile)
	r.GET("/auth/callback/:provider/", authLimiter.Middleware(middleware.IPKey), authHandler.callback)
	adminPage := web.AdminPage()
	r.GET("/admin", middleware.RequireAuth(accounts), middleware.RequireAdmin, adminPage)
	r.HEAD("/admin", middleware.RequireAuth(accounts), middleware.RequireAdmin, adminPage)
	web.RegisterRoutes(r, cfg.MaxUploadBytes)

	return r
}
