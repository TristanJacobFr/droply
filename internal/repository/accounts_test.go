package repository

import (
	"testing"
	"time"

	"github.com/TristanJacobFr/DroplyBackend/internal/auth"
	"github.com/TristanJacobFr/DroplyBackend/internal/database"
)

func TestAccountTypePersistence(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}

	repo := NewAccountRepository(db)
	account, err := repo.UpsertIdentity("discord", "provider-id", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	if account.AccountType != auth.AccountTypeUser {
		t.Fatalf("new account type = %q, want user", account.AccountType)
	}
	if err := repo.CreateSession(account.ID, "session-hash", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec("UPDATE accounts SET account_type = ? WHERE id = ?", "admin", account.ID); err != nil {
		t.Fatal(err)
	}
	updated, err := repo.UpsertIdentity("discord", "provider-id", "Alice Updated")
	if err != nil {
		t.Fatal(err)
	}
	if updated.ID != account.ID || updated.DisplayName != "Alice Updated" || updated.AccountType != "admin" {
		t.Fatalf("unexpected updated account: %+v", updated)
	}
	fromSession, err := repo.AccountBySession("session-hash")
	if err != nil {
		t.Fatal(err)
	}
	if fromSession != updated {
		t.Fatalf("session account = %+v, want %+v", fromSession, updated)
	}
}
