package store

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"SeeAll/internal/database"

	_ "github.com/mattn/go-sqlite3"
)

func TestTokenExpiration(t *testing.T) {

	db, err := sql.Open(
		"sqlite3",
		filepath.Join(
			t.TempDir(),
			"tokens.db",
		),
	)

	if err != nil {
		t.Fatal(err)
	}

	db.SetMaxOpenConns(1)

	previousDB := database.DB

	database.DB = db

	t.Cleanup(func() {

		database.DB = previousDB

		db.Close()
	})

	schema, err := os.ReadFile(
		"../schema/001_tokens.sql",
	)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatal(err)
	}

	store := NewAuthTokenStore()

	now := time.Now().Unix()

	if err := store.SaveToken(
		"session-1",
		"valid-jti",
		"access",
		now+3600,
	); err != nil {

		t.Fatal(err)
	}

	if err := store.SaveToken(
		"session-2",
		"expired-jti",
		"access",
		now-3600,
	); err != nil {

		t.Fatal(err)
	}

	tests := []struct {
		jti  string
		want bool
	}{
		{"valid-jti", true},
		{"expired-jti", false},
		{"missing-jti", false},
	}

	for _, tt := range tests {

		exists, err := store.TokenExists(tt.jti)

		if err != nil {
			t.Fatal(err)
		}

		if exists != tt.want {

			t.Fatalf(
				"%s: expected %v, got %v",
				tt.jti,
				tt.want,
				exists,
			)
		}
	}

	if err := store.DeleteToken("valid-jti"); err != nil {
		t.Fatal(err)
	}

	exists, err := store.TokenExists("valid-jti")

	if err != nil {
		t.Fatal(err)
	}

	if exists {
		t.Fatal("deleted token remains valid")
	}
}
