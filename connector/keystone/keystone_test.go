package keystone

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/dexidp/dex/connector"
)

// mockKeystoneServer builds a test HTTP server that simulates Keystone v3.
// The returned mux can be extended per test case.
func mockKeystoneServer(t *testing.T) (*httptest.Server, *http.ServeMux) {
	t.Helper()
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, mux
}

// newTestConn returns a conn pointing at the given test server.
func newTestConn(host string) *conn {
	return &conn{
		Host:          host,
		AdminUsername: "admin",
		AdminPassword: "admin-pass",
		Domain:        domainKeystone{ID: "default"},
		client:        http.DefaultClient,
		Logger:        slog.New(slog.NewTextHandler(os.Stderr, nil)),
	}
}

// ─────────────────────────────────────────────
// Helpers: standard JSON responses
// ─────────────────────────────────────────────

func writeToken(w http.ResponseWriter, userID, userName, userToken string) {
	w.Header().Set("X-Subject-Token", userToken)
	w.WriteHeader(http.StatusCreated)
	resp := tokenResponse{
		Token: token{
			User: userKeystone{
				ID:   userID,
				Name: userName,
			},
		},
	}
	json.NewEncoder(w).Encode(resp)
}

func writeUser(w http.ResponseWriter, name, email, id string) {
	w.WriteHeader(http.StatusOK)
	resp := userResponse{}
	resp.User.Name = name
	resp.User.Email = email
	resp.User.ID = id
	json.NewEncoder(w).Encode(resp)
}

func writeGroups(w http.ResponseWriter, groups ...string) {
	w.WriteHeader(http.StatusOK)
	gs := make([]group, len(groups))
	for i, g := range groups {
		gs[i] = group{ID: fmt.Sprintf("id-%d", i), Name: g}
	}
	json.NewEncoder(w).Encode(groupsResponse{Groups: gs})
}

// ─────────────────────────────────────────────
// Tests: Login — standard flow
// ─────────────────────────────────────────────

func TestLogin_Success(t *testing.T) {
	srv, mux := mockKeystoneServer(t)
	c := newTestConn(srv.URL)

	mux.HandleFunc("/v3/auth/tokens/", func(w http.ResponseWriter, r *http.Request) {
		writeToken(w, "user-42", "jdoe", "tok-abc")
	})
	mux.HandleFunc("/v3/users/user-42", func(w http.ResponseWriter, r *http.Request) {
		writeUser(w, "jdoe", "jdoe@example.com", "user-42")
	})
	mux.HandleFunc("/v3/users/user-42/groups", func(w http.ResponseWriter, r *http.Request) {
		writeGroups(w, "admins", "developers")
	})

	identity, valid, err := c.Login(context.Background(), connector.Scopes{Groups: true}, "jdoe", "pass")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !valid {
		t.Fatal("expected valid=true")
	}
	if identity.UserID != "user-42" {
		t.Errorf("UserID: got %q, want %q", identity.UserID, "user-42")
	}
	if identity.Email != "jdoe@example.com" {
		t.Errorf("Email: got %q, want %q", identity.Email, "jdoe@example.com")
	}
	if len(identity.Groups) != 2 {
		t.Errorf("Groups: got %v, want 2 entries", identity.Groups)
	}
}

func TestLogin_InvalidPassword(t *testing.T) {
	srv, mux := mockKeystoneServer(t)
	c := newTestConn(srv.URL)

	mux.HandleFunc("/v3/auth/tokens/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})

	_, valid, err := c.Login(context.Background(), connector.Scopes{}, "jdoe", "wrong")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if valid {
		t.Fatal("expected valid=false for bad credentials")
	}
}

// ─────────────────────────────────────────────
// Tests: Login — TOTP/MFA flow
// ─────────────────────────────────────────────

func TestLogin_TOTPRequired(t *testing.T) {
	srv, mux := mockKeystoneServer(t)
	c := newTestConn(srv.URL)

	// Step 1: Keystone returns 401 + receipt → ErrTOTPRequired
	mux.HandleFunc("/v3/auth/tokens/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("openstack-auth-receipt", "receipt-xyz")
		w.WriteHeader(http.StatusUnauthorized)
	})

	_, _, err := c.Login(context.Background(), connector.Scopes{}, "jdoe", "pass")
	if err == nil {
		t.Fatal("expected ErrTOTPRequired, got nil")
	}
	totpErr, ok := err.(ErrTOTPRequired)
	if !ok {
		t.Fatalf("expected ErrTOTPRequired, got %T: %v", err, err)
	}
	if totpErr.Receipt != "receipt-xyz" {
		t.Errorf("Receipt: got %q, want %q", totpErr.Receipt, "receipt-xyz")
	}
}

func TestLogin_TOTPSuccessWithReceipt(t *testing.T) {
	srv, mux := mockKeystoneServer(t)
	c := newTestConn(srv.URL)

	callCount := 0
	mux.HandleFunc("/v3/auth/tokens/", func(w http.ResponseWriter, r *http.Request) {
		callCount++
		// Verify receipt header is forwarded
		if r.Header.Get("openstack-auth-receipt") == "" {
			t.Error("expected openstack-auth-receipt header in TOTP step")
		}
		writeToken(w, "user-42", "jdoe", "tok-totp")
	})
	mux.HandleFunc("/v3/users/user-42", func(w http.ResponseWriter, r *http.Request) {
		writeUser(w, "jdoe", "jdoe@example.com", "user-42")
	})
	mux.HandleFunc("/v3/users/user-42/groups", func(w http.ResponseWriter, r *http.Request) {
		writeGroups(w, "users")
	})

	ctx := context.WithValue(context.Background(), TOTPContextKey, "123456")
	ctx = context.WithValue(ctx, ReceiptContextKey, "receipt-xyz")

	identity, valid, err := c.Login(ctx, connector.Scopes{Groups: true}, "jdoe", "pass")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !valid {
		t.Fatal("expected valid=true after TOTP")
	}
	if identity.Email != "jdoe@example.com" {
		t.Errorf("Email: got %q", identity.Email)
	}
}

// The receipt is Keystone's own record that the password was already accepted,
// so the second step must not resend it. This is what lets the login form stop
// carrying the plaintext password through the TOTP step.
func TestLogin_ReceiptStepOmitsPassword(t *testing.T) {
	tests := []struct {
		name            string
		receipt         string
		wantMethods     []string
		wantPasswordKey bool
	}{
		{
			name:            "with receipt, only the missing method travels",
			receipt:         "receipt-xyz",
			wantMethods:     []string{"totp"},
			wantPasswordKey: false,
		},
		{
			name:            "without receipt, both methods travel in one request",
			receipt:         "",
			wantMethods:     []string{"password", "totp"},
			wantPasswordKey: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv, mux := mockKeystoneServer(t)
			c := newTestConn(srv.URL)

			var identityBody map[string]any
			mux.HandleFunc("/v3/auth/tokens/", func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Auth struct {
						Identity map[string]any `json:"identity"`
					} `json:"auth"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decoding request body: %v", err)
				}
				identityBody = body.Auth.Identity
				writeToken(w, "user-42", "jdoe", "tok-totp")
			})
			mux.HandleFunc("/v3/users/user-42", func(w http.ResponseWriter, r *http.Request) {
				writeUser(w, "jdoe", "jdoe@example.com", "user-42")
			})

			ctx := context.WithValue(context.Background(), TOTPContextKey, "123456")
			if tc.receipt != "" {
				ctx = context.WithValue(ctx, ReceiptContextKey, tc.receipt)
			}

			if _, _, err := c.Login(ctx, connector.Scopes{}, "jdoe", "hunter2"); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			methods, _ := identityBody["methods"].([]any)
			got := make([]string, 0, len(methods))
			for _, m := range methods {
				got = append(got, fmt.Sprintf("%v", m))
			}
			if fmt.Sprint(got) != fmt.Sprint(tc.wantMethods) {
				t.Errorf("methods: got %v, want %v", got, tc.wantMethods)
			}

			if _, present := identityBody["password"]; present != tc.wantPasswordKey {
				t.Errorf("password block present = %v, want %v", present, tc.wantPasswordKey)
			}
		})
	}
}

func TestLogin_InvalidTOTP(t *testing.T) {
	srv, mux := mockKeystoneServer(t)
	c := newTestConn(srv.URL)

	mux.HandleFunc("/v3/auth/tokens/", func(w http.ResponseWriter, r *http.Request) {
		// Wrong TOTP → 401 without new receipt means invalid code
		w.WriteHeader(http.StatusUnauthorized)
	})

	ctx := context.WithValue(context.Background(), TOTPContextKey, "000000")
	ctx = context.WithValue(ctx, ReceiptContextKey, "receipt-xyz")

	_, valid, err := c.Login(ctx, connector.Scopes{}, "jdoe", "pass")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if valid {
		t.Fatal("expected valid=false for invalid TOTP")
	}
}

// ─────────────────────────────────────────────
// Tests: Login — UserIDKey derivation
// ─────────────────────────────────────────────

func TestLogin_UserIDKey_Email(t *testing.T) {
	srv, mux := mockKeystoneServer(t)
	c := newTestConn(srv.URL)
	c.UserIDKey = "email"

	mux.HandleFunc("/v3/auth/tokens/", func(w http.ResponseWriter, r *http.Request) {
		writeToken(w, "native-id", "jdoe", "tok-abc")
	})
	mux.HandleFunc("/v3/users/native-id", func(w http.ResponseWriter, r *http.Request) {
		writeUser(w, "jdoe", "jdoe@example.com", "native-id")
	})
	mux.HandleFunc("/v3/users/native-id/groups", func(w http.ResponseWriter, r *http.Request) {
		writeGroups(w)
	})

	identity, valid, err := c.Login(context.Background(), connector.Scopes{}, "jdoe", "pass")
	if err != nil || !valid {
		t.Fatalf("Login failed: valid=%v err=%v", valid, err)
	}
	// UserID must be a UUID derived from email, not the native Keystone ID
	if identity.UserID == "native-id" {
		t.Error("UserID should be SHA1-UUID of email, not native Keystone ID")
	}
	if identity.UserID == "" {
		t.Error("UserID should not be empty")
	}
}

// ─────────────────────────────────────────────
// Tests: TokenIdentity
// ─────────────────────────────────────────────

func TestTokenIdentity_Success(t *testing.T) {
	srv, mux := mockKeystoneServer(t)
	c := newTestConn(srv.URL)

	mux.HandleFunc("/v3/auth/tokens", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.Header.Get("X-Subject-Token") == "" {
			t.Error("expected X-Subject-Token header")
		}
		w.WriteHeader(http.StatusOK)
		resp := tokenResponse{
			Token: token{User: userKeystone{ID: "user-99", Name: "alice"}},
		}
		json.NewEncoder(w).Encode(resp)
	})
	mux.HandleFunc("/v3/users/user-99", func(w http.ResponseWriter, r *http.Request) {
		writeUser(w, "alice", "alice@example.com", "user-99")
	})
	mux.HandleFunc("/v3/users/user-99/groups", func(w http.ResponseWriter, r *http.Request) {
		writeGroups(w, "ops")
	})

	identity, err := c.TokenIdentity(context.Background(), "urn:ietf:params:oauth:token-type:access_token", "ks-token-xyz")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if identity.UserID != "user-99" {
		t.Errorf("UserID: got %q, want %q", identity.UserID, "user-99")
	}
	if identity.Email != "alice@example.com" {
		t.Errorf("Email: got %q", identity.Email)
	}
}

// getUser answers a nil user, not an error, when Keystone no longer has it.
func TestTokenIdentity_UserNotFound(t *testing.T) {
	srv, mux := mockKeystoneServer(t)
	c := newTestConn(srv.URL)

	mux.HandleFunc("/v3/auth/tokens", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(tokenResponse{
			Token: token{User: userKeystone{ID: "user-99", Name: "alice"}},
		})
	})
	mux.HandleFunc("/v3/users/", http.NotFound)

	identity, err := c.TokenIdentity(context.Background(), "", "ks-token-xyz")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if identity.UserID != "user-99" || identity.Email != "" || identity.EmailVerified {
		t.Errorf("got %+v, want user-99 with no email", identity)
	}
}

func TestTokenIdentity_InvalidToken(t *testing.T) {
	srv, mux := mockKeystoneServer(t)
	c := newTestConn(srv.URL)

	mux.HandleFunc("/v3/auth/tokens", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprintln(w, `{"error": {"message": "The token is invalid"}}`)
	})

	var logs bytes.Buffer
	c.Logger = slog.New(slog.NewTextHandler(&logs, nil))

	_, err := c.TokenIdentity(context.Background(), "", "bad-token")
	if err == nil {
		t.Fatal("expected error for invalid token, got nil")
	}
	// A rejection is not always a dead token (a 5xx or a policy error also
	// lands here), so the token itself must never reach the logs.
	if strings.Contains(logs.String(), "bad-token") {
		t.Fatalf("subject token leaked into the logs: %s", logs.String())
	}
}

// ─────────────────────────────────────────────
// Tests: Refresh
// ─────────────────────────────────────────────

func TestRefresh_UserExists(t *testing.T) {
	srv, mux := mockKeystoneServer(t)
	c := newTestConn(srv.URL)

	// Admin auth
	mux.HandleFunc("/v3/auth/tokens/", func(w http.ResponseWriter, r *http.Request) {
		writeToken(w, "admin-id", "admin", "admin-tok")
	})
	mux.HandleFunc("/v3/users/user-42", func(w http.ResponseWriter, r *http.Request) {
		writeUser(w, "jdoe", "jdoe@example.com", "user-42")
	})
	mux.HandleFunc("/v3/users/user-42/groups", func(w http.ResponseWriter, r *http.Request) {
		writeGroups(w, "devs")
	})

	existing := connector.Identity{UserID: "user-42", Username: "jdoe"}
	refreshed, err := c.Refresh(context.Background(), connector.Scopes{Groups: true}, existing)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(refreshed.Groups) == 0 {
		t.Error("expected groups to be refreshed")
	}
}

// TestRefresh_AdminTokenScope checks that the service account asks for a
// system-scoped token, which Keystone's scope-aware policies require to read
// users, and falls back to an unscoped one where the account has no system
// role. The mock grants the system scope only to such an account, and with
// modern policies lets only a system token read users, as a real Keystone does.
func TestRefresh_AdminTokenScope(t *testing.T) {
	cases := []struct {
		name          string
		adminUser     string
		systemRole    bool // the service account holds a system role
		modernPolicy  bool // only a system-scoped token may read users
		wrongPassword bool
		wantScopes    []string // scope of each admin token request, in order
		wantUserToken string   // token that read the user; "" if none did
		wantErr       bool
	}{
		{"system reader on modern policy", "admin", true, true, false, []string{"system"}, "system-tok", false},
		{"no system role on old policy falls back", "admin", false, false, false, []string{"system", "none"}, "unscoped-tok", false},
		{"application credential never asks for a scope", "appcred:abc", false, false, false, []string{"none"}, "unscoped-tok", false},
		{"wrong password fails after the fallback", "admin", true, true, true, []string{"system", "none"}, "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, mux := mockKeystoneServer(t)
			c := newTestConn(srv.URL)
			c.AdminUsername = tc.adminUser

			var scopes []string
			var userToken string
			mux.HandleFunc("/v3/auth/tokens/", func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					Auth struct {
						Scope *struct {
							System map[string]bool `json:"system"`
						} `json:"scope"`
					} `json:"auth"`
				}
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Fatalf("decode token request: %v", err)
				}
				system := req.Auth.Scope != nil && req.Auth.Scope.System["all"]
				if system {
					scopes = append(scopes, "system")
				} else {
					scopes = append(scopes, "none")
				}
				switch {
				case tc.wrongPassword, system && !tc.systemRole:
					w.WriteHeader(http.StatusUnauthorized)
				case system:
					writeToken(w, "admin-id", "admin", "system-tok")
				default:
					writeToken(w, "admin-id", "admin", "unscoped-tok")
				}
			})
			mux.HandleFunc("/v3/users/user-42", func(w http.ResponseWriter, r *http.Request) {
				tok := r.Header.Get("X-Auth-Token")
				if tc.modernPolicy && tok != "system-tok" {
					w.WriteHeader(http.StatusForbidden)
					return
				}
				userToken = tok
				writeUser(w, "jdoe", "jdoe@example.com", "user-42")
			})

			_, err := c.Refresh(context.Background(), connector.Scopes{}, connector.Identity{UserID: "user-42"})
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if fmt.Sprint(scopes) != fmt.Sprint(tc.wantScopes) {
				t.Errorf("admin token scopes = %v, want %v", scopes, tc.wantScopes)
			}
			if userToken != tc.wantUserToken {
				t.Errorf("user read with %q, want %q", userToken, tc.wantUserToken)
			}
		})
	}
}

func TestRefresh_UserDeleted(t *testing.T) {
	srv, mux := mockKeystoneServer(t)
	c := newTestConn(srv.URL)

	mux.HandleFunc("/v3/auth/tokens/", func(w http.ResponseWriter, r *http.Request) {
		writeToken(w, "admin-id", "admin", "admin-tok")
	})
	// User not found
	mux.HandleFunc("/v3/users/deleted-user", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	existing := connector.Identity{UserID: "deleted-user"}
	_, err := c.Refresh(context.Background(), connector.Scopes{}, existing)
	if err == nil {
		t.Fatal("expected error when user is deleted")
	}
}

// TestRefresh_UsesConnectorDataUserID checks that Refresh addresses the
// Keystone API with the id stashed in ConnectorData rather than Identity.UserID.
// With UserIDKey set to email or username the two differ: UserID is a
// synthetic UUID derived from that field and would make every /v3/users/<id>
// call return 404, breaking the refresh grant.
func TestRefresh_UsesConnectorDataUserID(t *testing.T) {
	srv, mux := mockKeystoneServer(t)
	c := newTestConn(srv.URL)

	const (
		keystoneID   = "user-42"
		syntheticUID = "6f1a2b3c-4d5e-5f60-8a9b-0c1d2e3f4a5b"
	)

	mux.HandleFunc("/v3/auth/tokens/", func(w http.ResponseWriter, r *http.Request) {
		writeToken(w, "admin-id", "admin", "admin-tok")
	})
	mux.HandleFunc("/v3/users/user-42", func(w http.ResponseWriter, r *http.Request) {
		writeUser(w, "jdoe", "jdoe@example.com", keystoneID)
	})
	mux.HandleFunc("/v3/users/user-42/groups", func(w http.ResponseWriter, r *http.Request) {
		writeGroups(w, "devs")
	})
	// If Refresh addressed the synthetic UUID instead, this handler would fire
	// a 404 by falling through to ServeMux's default NotFound response.

	existing := connector.Identity{UserID: syntheticUID, ConnectorData: []byte(keystoneID)}
	refreshed, err := c.Refresh(context.Background(), connector.Scopes{Groups: true}, existing)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(refreshed.Groups) == 0 {
		t.Error("expected groups to be refreshed")
	}
	// The identity keeps its own UserID: only the API calls are remapped.
	if refreshed.UserID != syntheticUID {
		t.Errorf("Refresh changed UserID to %q, want %q", refreshed.UserID, syntheticUID)
	}
}

// TestRefresh_FallsBackToUserID covers offline sessions stored before
// ConnectorData carried the Keystone user id, where UserID held it directly.
func TestRefresh_FallsBackToUserID(t *testing.T) {
	srv, mux := mockKeystoneServer(t)
	c := newTestConn(srv.URL)

	mux.HandleFunc("/v3/auth/tokens/", func(w http.ResponseWriter, r *http.Request) {
		writeToken(w, "admin-id", "admin", "admin-tok")
	})
	mux.HandleFunc("/v3/users/user-42", func(w http.ResponseWriter, r *http.Request) {
		writeUser(w, "jdoe", "jdoe@example.com", "user-42")
	})

	existing := connector.Identity{UserID: "user-42"}
	if _, err := c.Refresh(context.Background(), connector.Scopes{}, existing); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestLoginUserDetailsUnavailable checks that a login fails with an error, and
// does not panic, when Keystone accepts the password but does not return the
// user's details. It runs against a stub, so it needs no Keystone instance.
func TestLoginUserDetailsUnavailable(t *testing.T) {
	const (
		userID       = "user-id"
		testUser     = "test_user"
		testPass     = "test_pass"
		testDomainID = "default"
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v3/auth/tokens/":
			w.Header().Set("X-Subject-Token", "user-token")
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]any{"token": map[string]any{"user": map[string]any{"id": userID, "name": testUser}}})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/users/"+userID:
			w.WriteHeader(http.StatusForbidden)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := conn{client: srv.Client(), Host: srv.URL, Domain: domainKeystone{ID: testDomainID}}
	_, validPW, err := c.Login(t.Context(), connector.Scopes{}, testUser, testPass)
	if err == nil {
		t.Fatal("expected an error when the user's details cannot be read")
	}
	if validPW {
		t.Fatal("expected the login not to be reported as valid")
	}
}

func TestOpenSetsHTTPTimeout(t *testing.T) {
	c, err := (&Config{Domain: "default", Host: "http://keystone.invalid"}).Open("keystone", slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	if got := c.(*conn).client.Timeout; got != httpTimeout {
		t.Fatalf("keystone HTTP client timeout = %v, want %v", got, httpTimeout)
	}
}

func TestGetUserAndGroupsErrorHandling(t *testing.T) {
	t.Run("getUser_returns_error_on_500", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()

		c := conn{client: srv.Client(), Host: srv.URL}
		user, err := c.getUser(t.Context(), "u1", "tok")
		if err == nil {
			t.Fatalf("expected error on HTTP 500, got user=%v err=nil", user)
		}
	})

	t.Run("getUser_returns_nil_on_404", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer srv.Close()

		c := conn{client: srv.Client(), Host: srv.URL}
		user, err := c.getUser(t.Context(), "u1", "tok")
		if err != nil || user != nil {
			t.Fatalf("expected (nil, nil) on HTTP 404, got (%v, %v)", user, err)
		}
	})

	t.Run("getUserGroups_returns_error_on_500_json", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":{"code":500,"message":"backend failure"}}`))
		}))
		defer srv.Close()

		c := conn{client: srv.Client(), Host: srv.URL}
		groups, err := c.getUserGroups(t.Context(), "u1", "tok")
		if err == nil {
			t.Fatalf("expected error on HTTP 500, got groups=%v err=nil", groups)
		}
	})

	t.Run("userID_is_path_escaped", func(t *testing.T) {
		var gotPaths []string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPaths = append(gotPaths, r.URL.RawPath)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"user":{"id":"a/b?c=1"},"groups":[{"name":"g1"}]}`))
		}))
		defer srv.Close()

		c := conn{client: srv.Client(), Host: srv.URL}
		if _, err := c.getUser(t.Context(), "a/b?c=1", "tok"); err != nil {
			t.Fatalf("getUser failed: %v", err)
		}
		if _, err := c.getUserGroups(t.Context(), "a/b?c=1", "tok"); err != nil {
			t.Fatalf("getUserGroups failed: %v", err)
		}
		want := []string{"/v3/users/a%2Fb%3Fc=1", "/v3/users/a%2Fb%3Fc=1/groups"}
		if !reflect.DeepEqual(gotPaths, want) {
			t.Fatalf("escaped paths = %v, want %v", gotPaths, want)
		}
	})
}
