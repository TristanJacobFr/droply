package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/TristanJacobFr/DroplyBackend/internal/auth"
	"github.com/TristanJacobFr/DroplyBackend/internal/database"
	"github.com/TristanJacobFr/DroplyBackend/internal/repository"
	"github.com/gin-gonic/gin"
)

type fakeProvider struct{}

func (fakeProvider) Name() string { return "discord" }
func (fakeProvider) AuthCodeURL(state string) string {
	return "https://example.test/authorize?state=" + url.QueryEscape(state)
}
func (fakeProvider) Profile(_ context.Context, _ string) (auth.Profile, error) {
	return auth.Profile{ID: "discord-user", DisplayName: "Example"}, nil
}

func TestFrontendAuth(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	router := NewRouter(nil, auth.NewService(repository.NewAccountRepository(db)), []auth.Provider{fakeProvider{}}, false)
	serve := func(method, path string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(method, path, nil)
		for _, cookie := range cookies {
			request.AddCookie(cookie)
		}
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		return response
	}
	findCookie := func(response *httptest.ResponseRecorder, name string) *http.Cookie {
		t.Helper()
		for _, cookie := range response.Result().Cookies() {
			if cookie.Name == name {
				return cookie
			}
		}
		t.Fatalf("missing cookie %s", name)
		return nil
	}

	returnTo := "/file.html?id=example"
	login := serve(http.MethodGet, "/api/v1/auth/discord?return_to="+url.QueryEscape(returnTo))
	if login.Code != http.StatusFound {
		t.Fatalf("login status: %d", login.Code)
	}
	state := findCookie(login, "oauth_state")
	returnCookie := findCookie(login, "oauth_return")
	callback := serve(http.MethodGet, "/auth/callback/discord/?state="+url.QueryEscape(state.Value)+"&code=ok", state, returnCookie)
	if callback.Code != http.StatusFound || callback.Header().Get("Location") != returnTo {
		t.Fatalf("callback: %d, %s", callback.Code, callback.Header().Get("Location"))
	}
	session := findCookie(callback, "session")
	me := serve(http.MethodGet, "/api/v1/auth/me", session)
	if me.Code != http.StatusOK || !strings.Contains(me.Body.String(), `"displayName":"Example"`) {
		t.Fatalf("session: %d, %s", me.Code, me.Body.String())
	}
	logout := serve(http.MethodPost, "/api/v1/auth/logout", session)
	if logout.Code != http.StatusNoContent || serve(http.MethodGet, "/api/v1/auth/me", session).Code != http.StatusUnauthorized {
		t.Fatalf("logout: %d", logout.Code)
	}
	if serve(http.MethodGet, "/api/v1/auth/discord?return_to=https://other.example/").Code != http.StatusBadRequest {
		t.Fatal("external return URL accepted")
	}
	if serve(http.MethodGet, "/api/v1/auth/discord?return_to="+url.QueryEscape("//other.example/")).Code != http.StatusBadRequest {
		t.Fatal("protocol-relative return URL accepted")
	}
	if serve(http.MethodGet, "/auth/callback/discord/?state=wrong&code=ok", state, returnCookie).Code != http.StatusBadRequest {
		t.Fatal("invalid OAuth state accepted")
	}
	denied := serve(http.MethodGet, "/auth/callback/discord/?state="+url.QueryEscape(state.Value)+"&error=access_denied", state, returnCookie)
	deniedURL, err := url.Parse(denied.Header().Get("Location"))
	if err != nil || denied.Code != http.StatusFound || deniedURL.Query().Get("id") != "example" || deniedURL.Query().Get("auth") != "error" {
		t.Fatalf("denied login: %d, %s", denied.Code, denied.Header().Get("Location"))
	}

	plainLogin := serve(http.MethodGet, "/api/v1/auth/discord")
	plainState := findCookie(plainLogin, "oauth_state")
	plainCallback := serve(http.MethodGet, "/api/v1/auth/callback/discord/?state="+url.QueryEscape(plainState.Value)+"&code=ok", plainState)
	if plainCallback.Code != http.StatusOK || !strings.Contains(plainCallback.Body.String(), `"displayName":"Example"`) {
		t.Fatalf("API callback: %d, %s", plainCallback.Code, plainCallback.Body.String())
	}
}
