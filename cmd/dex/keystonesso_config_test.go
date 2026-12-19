package main

import (
	"strings"
	"testing"

	"github.com/dexidp/dex/server/tokens"
	"github.com/dexidp/dex/storage/sql"
)

func TestKeystoneSSOConfigEntries(t *testing.T) {
	for o, bad := range map[string]bool{
		"https://panel.example.com":     false,
		"http://localhost:3000":         false,
		"https://panel.example.com/":    true,
		"https://panel.example.com/app": true,
		"panel.example.com":             true,
		"":                              true,
		" https://panel.example.com":    true,
		"null":                          true,
		"ftp://panel.example.com":       true,
		"https://panel.example.com?x=1": true,
	} {
		if got := badSSOOrigin(o); got != bad {
			t.Errorf("badSSOOrigin(%q) = %v, want %v", o, got, bad)
		}
	}
	for r, bad := range map[string]bool{
		"https://app.example.com/":        false,
		"https://app.example.com/portal/": false,
		"https://app.example.com/portal":  true,
		"https://app.example.com":         true,
		"http://app.example.com/":         true,
		"https:///portal/":                true,
		"https://app.example.com/?x=1":    true,
		"":                                true,
	} {
		if got := badSSORedirect(r); got != bad {
			t.Errorf("badSSORedirect(%q) = %v, want %v", r, got, bad)
		}
	}
}

// A broken keystoneClaims block keeps dex from starting instead of issuing
// tokens without the claims a client relies on.
func TestKeystoneClaimsConfigIsValidated(t *testing.T) {
	c := Config{
		Issuer:  "http://127.0.0.1:5556/dex",
		Storage: Storage{Type: "sqlite3", Config: &sql.SQLite3{File: "x.db"}},
		Web:     Web{HTTP: "127.0.0.1:5556"},
		KeystoneClaims: &tokens.KeystoneClaimsConfig{
			ConnectorID: "keystone",
			Clients:     map[string]tokens.KeystoneClientClaims{"commvault": {EmailFromUPN: true}},
		},
	}
	err := c.Validate()
	if err == nil || !strings.Contains(err.Error(), `client "commvault" sets emailFromUPN without upn`) {
		t.Fatalf("Validate() = %v, want the emailFromUPN error", err)
	}
	c.KeystoneClaims.Clients["commvault"] = tokens.KeystoneClientClaims{UPN: "{keystone_user_id}@{domain_id}", EmailFromUPN: true}
	if err := c.Validate(); err != nil {
		t.Fatalf("valid keystoneClaims rejected: %v", err)
	}
}
