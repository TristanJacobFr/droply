package database

import "testing"

func TestMigrateExistingAuthorColumn(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	for _, name := range []string{"001_init.sql", "002_accounts.sql", "003_add_file_author.sql"} {
		migration, err := migrations.ReadFile("migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(migration)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`
		CREATE TABLE schema_migrations (filename TEXT PRIMARY KEY, applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP);
		INSERT INTO schema_migrations (filename) VALUES
			('migrations/001_init.sql'),
			('migrations/002_accounts.sql'),
			('migrations/003_add_file_author.sql');
		INSERT INTO files (fileId, name, author, expiresAt)
		VALUES ('old-file', 'old.txt', 'legacy-value', '2099-01-01');
		INSERT INTO accounts (id, provider, provider_id, display_name)
		VALUES ('old-account', 'discord', 'old-provider-id', 'Existing user');
	`); err != nil {
		t.Fatal(err)
	}

	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	var oldAuthor string
	var authorID *string
	if err := db.QueryRow("SELECT author, author_id FROM files WHERE fileId = 'old-file'").Scan(&oldAuthor, &authorID); err != nil {
		t.Fatal(err)
	}
	if oldAuthor != "legacy-value" || authorID != nil {
		t.Fatalf("old author = %q, author ID = %v", oldAuthor, authorID)
	}
	var accountType string
	if err := db.QueryRow("SELECT account_type FROM accounts WHERE id = 'old-account'").Scan(&accountType); err != nil {
		t.Fatal(err)
	}
	if accountType != "user" {
		t.Fatalf("existing account type = %q, want user", accountType)
	}
}
