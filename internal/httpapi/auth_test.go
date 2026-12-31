package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/TristanJacobFr/DroplyBackend/internal/adapters/sqlite"
	"github.com/TristanJacobFr/DroplyBackend/internal/config"
	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
)

type fakeProvider struct{}

func (fakeProvider) Name() string { return "discord" }
func (fakeProvider) AuthCodeURL(state string) string {
	return "https://example.test/authorize?state=" + url.QueryEscape(state)
}
func (fakeProvider) Profile(_ context.Context, code string) (identity.Profile, error) {
	if code != "test-code" {
		return identity.Profile{}, errors.New("invalid code")
	}
	return identity.Profile{ID: "provider-id", DisplayName: "Alice"}, nil
}

func TestOAuthSessionAndCrossOriginProtection(t *testing.T) {
	db, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := sqlite.Migrate(db); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cfg := config.Defaults()
	cfg.HTTP.SecureCookies = true
	cfg.HTTP.PublicOrigin = "https://droply.test"
	cfg.HTTP.Auth.Burst = 10
	router := NewRouter(ctx, nil, identity.NewService(sqlite.NewAccountRepository(db), sqlite.NewSessionRepository(db), cfg.SessionDuration), []identity.Provider{fakeProvider{}}, cfg.HTTP, cfg.SessionDuration, db.PingContext, nil, nil)
	login := httptest.NewRecorder()
	router.ServeHTTP(login, httptest.NewRequest(http.MethodGet, "/api/v1/auth/discord?return_to=%2F", nil))
	location, err := url.Parse(login.Header().Get("Location"))
	if err != nil || login.Code != http.StatusFound {
		t.Fatalf("login: %d %v", login.Code, err)
	}
	cookies := login.Result().Cookies()
	callback := func(state string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/auth/callback/discord/?code=test-code&state="+url.QueryEscape(state), nil)
		for _, cookie := range cookies {
			req.AddCookie(cookie)
		}
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		return response
	}
	if response := callback("invalid"); response.Code != http.StatusBadRequest {
		t.Fatalf("invalid state: %d", response.Code)
	}
	response := callback(location.Query().Get("state"))
	if response.Code != http.StatusFound || response.Header().Get("Location") != "/" {
		t.Fatalf("callback: %d %s", response.Code, response.Body)
	}
	var session *http.Cookie
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == "session" {
			session = cookie
		}
	}
	if session == nil || !session.Secure || !session.HttpOnly || session.SameSite != http.SameSiteLaxMode {
		t.Fatalf("session cookie missing or insecure")
	}
	request := func(method, path, origin string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		req.AddCookie(session)
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		return response
	}
	if response := request(http.MethodGet, "/api/v1/auth/me", ""); response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Alice") || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("me: %d %s", response.Code, response.Body)
	}
	if response := request(http.MethodPost, "/api/v1/auth/logout", "https://evil.test"); response.Code != http.StatusForbidden {
		t.Fatalf("cross origin logout: %d", response.Code)
	}
	if response := request(http.MethodPost, "/api/v1/auth/logout", "https://droply.test"); response.Code != http.StatusNoContent {
		t.Fatalf("logout: %d", response.Code)
	}
	if response := request(http.MethodGet, "/api/v1/auth/me", ""); response.Code != http.StatusUnauthorized {
		t.Fatalf("revoked session: %d", response.Code)
	}
}

func TestOAuthRateLimitUsesForwardedIPAndHealth(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cfg := config.Defaults()
	cfg.HTTP.Auth.Burst = 1
	router := NewRouter(ctx, nil, nil, nil, cfg.HTTP, cfg.SessionDuration, func(context.Context) error { return errors.New("offline") }, nil, nil)
	request := func(ip string) int {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/unknown", nil)
		req.RemoteAddr = "127.0.0.1:1234"
		req.Header.Set("X-Forwarded-For", ip)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		return response.Code
	}
	if first, second, other := request("192.0.2.1"), request("192.0.2.1"), request("192.0.2.2"); first != 404 || second != 429 || other != 404 {
		t.Fatalf("rate limit: %d %d %d", first, second, other)
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if response.Code != http.StatusServiceUnavailable || response.Header().Get("X-Request-ID") == "" {
		t.Fatalf("health: %d", response.Code)
	}
}
