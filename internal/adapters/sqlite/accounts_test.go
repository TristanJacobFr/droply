package sqlite_test

import (
	"context"
	"testing"
	"time"

	"github.com/TristanJacobFr/DroplyBackend/internal/adapters/sqlite"
	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
)

func TestAccountTypePersistence(t *testing.T) {
	db, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if err := sqlite.Migrate(db); err != nil {
		t.Fatal(err)
	}

	repo := sqlite.NewAccountRepository(db)
	sessions := sqlite.NewSessionRepository(db)
	account, err := repo.UpsertIdentity(context.Background(), "discord", "provider-id", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	if account.AccountType != identity.AccountTypeUser {
		t.Fatalf("new account type = %q, want user", account.AccountType)
	}
	if err := sessions.CreateSession(context.Background(), account.ID, "session-hash", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec("UPDATE accounts SET account_type = ? WHERE id = ?", "admin", account.ID); err != nil {
		t.Fatal(err)
	}
	updated, err := repo.UpsertIdentity(context.Background(), "discord", "provider-id", "Alice Updated")
	if err != nil {
		t.Fatal(err)
	}
	if updated.ID != account.ID || updated.DisplayName != "Alice Updated" || updated.AccountType != "admin" {
		t.Fatalf("unexpected updated account: %+v", updated)
	}
	fromSession, err := sessions.AccountBySession(context.Background(), "session-hash")
	if err != nil {
		t.Fatal(err)
	}
	if fromSession != updated {
		t.Fatalf("session account = %+v, want %+v", fromSession, updated)
	}
}
