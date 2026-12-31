package identity

import (
	"context"
	"errors"
	"testing"
	"time"
)

const testSessionDuration = 30 * 24 * time.Hour

type testProvider struct {
	profile Profile
	err     error
	calls   int
}

func (*testProvider) Name() string              { return "discord" }
func (*testProvider) AuthCodeURL(string) string { return "" }
func (p *testProvider) Profile(_ context.Context, code string) (Profile, error) {
	p.calls++
	if code != "authorization-code" {
		panic("unexpected authorization code")
	}
	return p.profile, p.err
}

type testRepository struct {
	upsert func(string, string, string) (Account, error)
	create func(string, string, time.Time) error
	lookup func(string) (Account, error)
	delete func(string) error
}

func (r testRepository) UpsertIdentity(ctx context.Context, provider, providerID, displayName string) (Account, error) {
	return r.upsert(provider, providerID, displayName)
}
func (r testRepository) CreateSession(ctx context.Context, accountID, tokenHash string, expiresAt time.Time) error {
	return r.create(accountID, tokenHash, expiresAt)
}
func (r testRepository) AccountBySession(ctx context.Context, tokenHash string) (Account, error) {
	return r.lookup(tokenHash)
}
func (r testRepository) DeleteSession(ctx context.Context, tokenHash string) error {
	return r.delete(tokenHash)
}

func (r testRepository) PurgeExpiredSessions(ctx context.Context, cutoff time.Time) (int64, error) {
	panic("unexpected purge")
}

func TestSignIn(t *testing.T) {
	provider := &testProvider{profile: Profile{ID: "provider-1", DisplayName: "Alice"}}
	want := Account{ID: "account-1", DisplayName: "Alice"}
	before := time.Now()
	var savedHash string
	var createCalls int
	repo := testRepository{
		upsert: func(name, providerID, displayName string) (Account, error) {
			if name != "discord" || providerID != "provider-1" || displayName != "Alice" {
				t.Fatalf("incorrect identity: %q %q %q", name, providerID, displayName)
			}
			return want, nil
		},
		create: func(accountID, hash string, expiresAt time.Time) error {
			createCalls++
			if accountID != want.ID || expiresAt.Before(before.Add(testSessionDuration)) || expiresAt.After(time.Now().Add(testSessionDuration)) {
				t.Fatalf("incorrect session: account=%q expires=%s", accountID, expiresAt)
			}
			savedHash = hash
			return nil
		},
	}
	got, token, err := NewService(repo, repo, testSessionDuration).SignIn(context.Background(), provider, "authorization-code")
	if err != nil || got != want || token == "" || savedHash != tokenHash(token) || savedHash == token || createCalls != 1 || provider.calls != 1 {
		t.Fatalf("account=%+v token=%q hash=%q creates=%d profiles=%d err=%v", got, token, savedHash, createCalls, provider.calls, err)
	}
}

func TestSignInErrors(t *testing.T) {
	providerErr := errors.New("provider unavailable")
	provider := &testProvider{err: providerErr}
	repo := testRepository{upsert: func(string, string, string) (Account, error) {
		t.Fatal("saved identity after provider failure")
		return Account{}, nil
	}}
	account, token, err := NewService(repo, repo, testSessionDuration).SignIn(context.Background(), provider, "authorization-code")
	if account != (Account{}) || token != "" || !errors.Is(err, providerErr) {
		t.Fatalf("provider failure: account=%+v token=%q err=%v", account, token, err)
	}

	provider.err = nil
	provider.profile = Profile{ID: "provider-id", DisplayName: "Alice"}
	saveErr := errors.New("database unavailable")
	repo.upsert = func(string, string, string) (Account, error) { return Account{}, saveErr }
	repo.create = func(string, string, time.Time) error { t.Fatal("created session after identity failure"); return nil }
	account, token, err = NewService(repo, repo, testSessionDuration).SignIn(context.Background(), provider, "authorization-code")
	if account != (Account{}) || token != "" || !errors.Is(err, ErrSaveAccount) {
		t.Fatalf("identity failure: account=%+v token=%q err=%v", account, token, err)
	}

	repo.upsert = func(string, string, string) (Account, error) { return Account{ID: "account-1"}, nil }
	repo.create = func(string, string, time.Time) error { return saveErr }
	account, token, err = NewService(repo, repo, testSessionDuration).SignIn(context.Background(), provider, "authorization-code")
	if account != (Account{}) || token != "" || !errors.Is(err, ErrCreateSession) {
		t.Fatalf("session failure: account=%+v token=%q err=%v", account, token, err)
	}
}

func TestSessionMethodsHashToken(t *testing.T) {
	token := "secret-session-token"
	want := Account{ID: "account-1", DisplayName: "Alice"}
	lookupErr := errors.New("session expired")
	deleteErr := errors.New("database unavailable")
	repo := testRepository{
		lookup: func(hash string) (Account, error) {
			if hash != tokenHash(token) || hash == token {
				t.Fatalf("lookup hash = %q", hash)
			}
			return want, nil
		},
		delete: func(hash string) error {
			if hash != tokenHash(token) || hash == token {
				t.Fatalf("delete hash = %q", hash)
			}
			return nil
		},
	}
	service := NewService(repo, repo, testSessionDuration)
	if got, err := service.AccountBySession(context.Background(), token); err != nil || got != want {
		t.Fatalf("account=%+v err=%v", got, err)
	}
	if err := service.Logout(context.Background(), token); err != nil {
		t.Fatal(err)
	}

	repo.lookup = func(string) (Account, error) { return Account{}, lookupErr }
	repo.delete = func(string) error { return deleteErr }
	service = NewService(repo, repo, testSessionDuration)
	if _, err := service.AccountBySession(context.Background(), token); !errors.Is(err, lookupErr) {
		t.Fatalf("lookup error = %v", err)
	}
	if err := service.Logout(context.Background(), token); !errors.Is(err, deleteErr) {
		t.Fatalf("logout error = %v", err)
	}
}

func TestNewToken(t *testing.T) {
	first, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 43 || first == second {
		t.Fatalf("unexpected tokens: lengths %d/%d, equal=%t", len(first), len(second), first == second)
	}
}
