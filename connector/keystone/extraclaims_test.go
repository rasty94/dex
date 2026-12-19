package keystone

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/dexidp/dex/connector"
)

// extraClaimsServer answers every token request (user and admin) with a token
// for user-42 in domain d1, plus the user, groups and role assignments.
func extraClaimsServer(t *testing.T) *conn {
	srv, mux := mockKeystoneServer(t)
	tokenBody := tokenResponse{Token: token{User: userKeystone{
		ID: "user-42", Name: "jdoe", Domain: domainKeystone{ID: "d1", Name: "Default"},
	}}}
	mux.HandleFunc("/v3/auth/tokens", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.Header().Set("X-Subject-Token", "tok-abc")
			w.WriteHeader(http.StatusCreated)
		}
		json.NewEncoder(w).Encode(tokenBody)
	})
	mux.HandleFunc("/v3/auth/tokens/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Subject-Token", "tok-abc")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(tokenBody)
	})
	mux.HandleFunc("/v3/users/user-42", func(w http.ResponseWriter, r *http.Request) {
		writeUser(w, "jdoe", "jdoe@example.com", "user-42")
	})
	mux.HandleFunc("/v3/users/user-42/groups", func(w http.ResponseWriter, r *http.Request) {
		writeGroups(w, "developers")
	})
	mux.HandleFunc("/v3/role_assignments", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"role_assignments":[{"role":{"name":"member"},"scope":{"project":{"name":"demo"}}}]}`))
	})
	c := newTestConn(srv.URL)
	c.fetchRoles = true
	c.UserIDKey = "email"
	return c
}

func wantExtra(token string) map[string]any {
	m := map[string]any{
		"keystone_user_id": "user-42",
		"domain_id":        "d1",
		"domain_name":      "Default",
		"roles":            []string{"member@demo"},
	}
	if token != "" {
		m["openstack_token"] = token
	}
	return m
}

func checkExtra(t *testing.T, got, want map[string]any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Extra = %#v, want %#v", got, want)
	}
}

func TestLogin_ExtraClaims(t *testing.T) {
	c := extraClaimsServer(t)
	ident, ok, err := c.Login(context.Background(), connector.Scopes{Groups: true}, "jdoe", "pass")
	if err != nil || !ok {
		t.Fatalf("login: ok=%v err=%v", ok, err)
	}
	// keystone_user_id stays the real id although userIDKey: email rewrote UserID.
	checkExtra(t, ident.Extra, wantExtra("tok-abc"))
}

func TestTokenIdentity_ExtraClaims(t *testing.T) {
	c := extraClaimsServer(t)
	ident, err := c.TokenIdentity(context.Background(), "", "presented-token")
	if err != nil {
		t.Fatal(err)
	}
	checkExtra(t, ident.Extra, wantExtra("presented-token"))
}

func TestRefresh_ExtraClaimsWithoutToken(t *testing.T) {
	c := extraClaimsServer(t)
	old := connector.Identity{UserID: "x", ConnectorData: []byte("user-42"), Extra: wantExtra("stale")}
	ident, err := c.Refresh(context.Background(), connector.Scopes{Groups: true}, old)
	if err != nil {
		t.Fatal(err)
	}
	checkExtra(t, ident.Extra, wantExtra(""))
}

func TestLogin_ExtraClaimsWithoutFetchRoles(t *testing.T) {
	c := extraClaimsServer(t)
	c.fetchRoles = false
	ident, _, err := c.Login(context.Background(), connector.Scopes{}, "jdoe", "pass")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := ident.Extra["roles"]; ok {
		t.Fatalf("roles present without fetchRoles: %#v", ident.Extra)
	}
	if ident.Extra["domain_id"] != "d1" {
		t.Fatalf("domain_id missing: %#v", ident.Extra)
	}
}
