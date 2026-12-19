//go:build cgo
// +build cgo

package sql

import (
	"database/sql"
	"log/slog"
	"testing"
	"time"

	sqlite3 "github.com/mattn/go-sqlite3"
)

func TestMigrate(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	logger := slog.New(slog.DiscardHandler)

	errCheck := func(err error) bool {
		sqlErr, ok := err.(sqlite3.Error)
		if !ok {
			return false
		}
		return sqlErr.ExtendedCode == sqlite3.ErrConstraintUnique
	}

	var sqliteMigrations []migration
	for _, m := range migrations {
		if m.flavor == nil || m.flavor == &flavorSQLite3 {
			sqliteMigrations = append(sqliteMigrations, m)
		}
	}

	c := &conn{db, &flavorSQLite3, logger, errCheck}
	for _, want := range []int{len(sqliteMigrations), 0} {
		got, err := c.migrate()
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("expected %d migrations, got %d", want, got)
		}
	}
}

// A refresh token written before claims_extra existed must still be readable
// after the migration, with no extra claims.
func TestMigrateClaimsExtraKeepsOldRows(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c := &conn{db, &flavorSQLite3, slog.New(slog.DiscardHandler), func(error) bool { return false }}

	all := migrations
	t.Cleanup(func() { migrations = all })
	migrations = all[:len(all)-1]
	if _, err := c.migrate(); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Exec(`insert into refresh_token (
		id, client_id, scopes, nonce, claims_user_id, claims_username, claims_preferred_username,
		claims_email, claims_email_verified, claims_groups, connector_id, connector_data,
		token, obsolete_token, created_at, last_used
	) values ('old', 'c', $1, '', 'u', 'jane', '', '', false, $2, 'k', null, 't', '', $3, $4);`,
		[]byte("[]"), []byte("[]"), time.Now(), time.Now()); err != nil {
		t.Fatal(err)
	}

	migrations = all
	if _, err := c.migrate(); err != nil {
		t.Fatal(err)
	}
	r, err := c.GetRefresh(t.Context(), "old")
	if err != nil {
		t.Fatalf("read pre-migration refresh token: %v", err)
	}
	if r.Claims.Extra != nil || r.Claims.Username != "jane" {
		t.Fatalf("got claims %#v, want the old row with no extra claims", r.Claims)
	}
}
