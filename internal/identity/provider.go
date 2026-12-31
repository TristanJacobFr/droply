package identity

import "context"

type Profile struct {
	ID          string
	DisplayName string
}

type Provider interface {
	Name() string
	AuthCodeURL(state string) string
	Profile(ctx context.Context, code string) (Profile, error)
}
