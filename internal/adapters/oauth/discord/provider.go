package discord

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
	"golang.org/x/oauth2"
)

const userURL = "https://discord.com/api/v10/users/@me"

type Provider struct {
	oauth   oauth2.Config
	userURL string
	timeout time.Duration
}

func New(clientID, clientSecret, redirectURL string, timeout time.Duration) *Provider {
	return &Provider{
		userURL: userURL,
		timeout: timeout,
		oauth: oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Scopes:       []string{"identify"},
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://discord.com/oauth2/authorize",
				TokenURL: "https://discord.com/api/oauth2/token",
			},
		},
	}
}

func (*Provider) Name() string { return "discord" }

func (p *Provider) AuthCodeURL(state string) string {
	return p.oauth.AuthCodeURL(state)
}

func (p *Provider) Profile(ctx context.Context, code string) (identity.Profile, error) {
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	token, err := p.oauth.Exchange(ctx, code)
	if err != nil {
		return identity.Profile{}, fmt.Errorf("%w: %v", identity.ErrExchange, err)
	}
	resp, err := p.oauth.Client(ctx, token).Get(p.userURL)
	if err != nil {
		return identity.Profile{}, fmt.Errorf("%w: %v", identity.ErrFetchProfile, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return identity.Profile{}, identity.ErrFetchProfile
	}
	var user struct {
		ID         string `json:"id"`
		Username   string `json:"username"`
		GlobalName string `json:"global_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil || user.ID == "" {
		return identity.Profile{}, identity.ErrInvalidProfile
	}
	displayName := user.GlobalName
	if displayName == "" {
		displayName = user.Username
	}
	return identity.Profile{ID: user.ID, DisplayName: displayName}, nil
}
