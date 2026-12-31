package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

func TestRateLimiterIsolatesKeysAndLimitsCapacity(t *testing.T) {
	limiter := NewRateLimiter(rate.Limit(0.001), 1, 2)
	if !limiter.Allow("alice") {
		t.Fatal("first request was rejected")
	}
	if limiter.Allow("alice") {
		t.Fatal("second request exceeded burst")
	}
	if !limiter.Allow("bob") {
		t.Fatal("second key did not get its own burst")
	}
	if limiter.Allow("charlie") {
		t.Fatal("visitor capacity was exceeded")
	}
}

func TestRateLimiterCleanup(t *testing.T) {
	limiter := NewRateLimiter(rate.Limit(0.001), 1, 1)
	if !limiter.Allow("expired") {
		t.Fatal("first request was rejected")
	}
	limiter.visitors["expired"].lastSeen = time.Now().Add(-2 * time.Hour)
	limiter.Cleanup(time.Hour)
	if !limiter.Allow("new") {
		t.Fatal("expired visitor still occupies capacity")
	}
	limiter.Cleanup(time.Hour)
	if limiter.Allow("another") {
		t.Fatal("active visitor was removed")
	}
}

func TestRateLimiterMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := NewRateLimiter(rate.Limit(0.001), 1, 1)
	router := gin.New()
	router.Use(limiter.Middleware(func(*gin.Context) string { return "same-client" }))
	router.GET("/", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	request := func() *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
		return recorder
	}
	if got := request(); got.Code != http.StatusNoContent {
		t.Fatalf("first status = %d", got.Code)
	}
	if got := request(); got.Code != http.StatusTooManyRequests || got.Body.String() != "{\"code\":\"RATE_LIMITED\",\"error\":\"Too many requests\"}" {
		t.Fatalf("limited response: status=%d body=%q", got.Code, got.Body.String())
	}
}
