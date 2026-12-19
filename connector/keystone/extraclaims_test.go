package keystone

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"testing"

	"github.com/dexidp/dex/connector"
)

// extraClaimsServer answers every token request with a token for user-42 in
// domain d1, plus the user, groups and role assignments. Like Keystone's
// default policy, role assignments are only listed for the admin token.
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
		body, _ := io.ReadAll(r.Body)
		tok := "tok-abc"
		if bytes.Contains(body, []byte("admin-pass")) {
			tok = "admin-tok"
		}
		w.Header().Set("X-Subject-Token", tok)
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
		if r.Header.Get("X-Auth-Token") != "admin-tok" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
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

// With fetchRoles the roles reach groups on every path, not only on refresh:
// login and token exchange hold a user token that cannot list role assignments.
func TestGroupsIncludeRoles(t *testing.T) {
	want := []string{"developers", "member@demo"}
	c := extraClaimsServer(t)
	ctx := context.Background()

	ident, _, err := c.Login(ctx, connector.Scopes{Groups: true}, "jdoe", "pass")
	if err != nil || !reflect.DeepEqual(ident.Groups, want) {
		t.Errorf("login groups = %v (err %v), want %v", ident.Groups, err, want)
	}
	ident, err = c.TokenIdentity(ctx, "", "presented-token")
	if err != nil || !reflect.DeepEqual(ident.Groups, want) {
		t.Errorf("token exchange groups = %v (err %v), want %v", ident.Groups, err, want)
	}
	ident, err = c.Refresh(ctx, connector.Scopes{Groups: true}, connector.Identity{ConnectorData: []byte("user-42")})
	if err != nil || !reflect.DeepEqual(ident.Groups, want) {
		t.Errorf("refresh groups = %v (err %v), want %v", ident.Groups, err, want)
	}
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

// recordingCache keeps what TokenIdentity hands to the cache, as a shared store
// (Valkey) would.
type recordingCache struct{ stored map[string]connector.Identity }

func (r *recordingCache) get(_ context.Context, token string) (connector.Identity, bool, error) {
	id, ok := r.stored[token]
	return id, ok, nil
}

func (r *recordingCache) set(_ context.Context, token string, id connector.Identity) {
	r.stored[token] = id
}

// The identity cache may be shared with other services (Valkey): the reusable
// Keystone token must not be stored as a value, yet a cache hit still yields
// openstack_token for the token being presented.
func TestTokenIdentity_CacheDoesNotStoreToken(t *testing.T) {
	c := extraClaimsServer(t)
	rc := &recordingCache{stored: map[string]connector.Identity{}}
	c.tokenCache = rc

	if _, err := c.TokenIdentity(context.Background(), "", "presented-token"); err != nil {
		t.Fatal(err)
	}
	stored := rc.stored["presented-token"]
	if _, ok := stored.Extra[claimOpenStackToken]; ok {
		t.Fatalf("cached identity carries the Keystone token: %#v", stored.Extra)
	}
	if stored.Extra[claimDomainID] != "d1" {
		t.Fatalf("cached identity lost the other claims: %#v", stored.Extra)
	}

	hit, err := c.TokenIdentity(context.Background(), "", "presented-token")
	if err != nil {
		t.Fatal(err)
	}
	checkExtra(t, hit.Extra, wantExtra("presented-token"))
	if _, ok := rc.stored["presented-token"].Extra[claimOpenStackToken]; ok {
		t.Fatal("a cache hit wrote the token back into the cached entry")
	}
}

func TestRefresh_DropsRolesWithoutFetchRoles(t *testing.T) {
	c := extraClaimsServer(t)
	c.fetchRoles = false
	old := connector.Identity{ConnectorData: []byte("user-42"), Extra: map[string]any{"roles": []any{"admin@demo"}}}
	ident, err := c.Refresh(context.Background(), connector.Scopes{Groups: true}, old)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := ident.Extra["roles"]; ok || !reflect.DeepEqual(ident.Groups, []string{"developers"}) {
		t.Fatalf("roles kept after fetchRoles was turned off: extra=%v groups=%v", ident.Extra, ident.Groups)
	}
}

func TestWithRolesStoredClaim(t *testing.T) {
	got := withRoles([]string{"g"}, map[string]any{"roles": []any{"member@demo"}})
	if !reflect.DeepEqual(got, []string{"g", "member@demo"}) {
		t.Fatalf("withRoles = %v", got)
	}
}
