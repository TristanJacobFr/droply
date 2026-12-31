package discord

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
	"golang.org/x/oauth2"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestDiscordProfile(t *testing.T) {
	provider := New("client", "secret", "http://localhost:8080/auth/callback/discord/", time.Second)
	authURL, err := url.Parse(provider.AuthCodeURL("state"))
	if err != nil || authURL.Query().Get("state") != "state" || authURL.Query().Get("scope") != "identify" {
		t.Fatalf("invalid authorization URL: %v", err)
	}
	for _, scenario := range []struct {
		name, profile string
		status        int
		wantErr       error
	}{
		{"global name", `{"id":"123","username":"Alice","global_name":"Alice G"}`, 200, nil},
		{"invalid", `{"username":"Alice"}`, 200, identity.ErrInvalidProfile},
		{"unavailable", `{}`, 503, identity.ErrFetchProfile},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				status, body := 200, `{"access_token":"test-token","token_type":"Bearer","expires_in":3600}`
				if req.URL.String() == userURL {
					if req.Header.Get("Authorization") != "Bearer test-token" {
						t.Fatal("missing bearer token")
					}
					status, body = scenario.status, scenario.profile
				}
				return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
			})}
			ctx := context.WithValue(context.Background(), oauth2.HTTPClient, client)
			got, err := provider.Profile(ctx, "code")
			if scenario.wantErr != nil {
				if !errors.Is(err, scenario.wantErr) {
					t.Fatalf("error=%v", err)
				}
			} else if err != nil || got.ID != "123" || got.DisplayName != "Alice G" {
				t.Fatalf("profile=%+v err=%v", got, err)
			}
		})
	}
}
