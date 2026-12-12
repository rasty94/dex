package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/oauth2"
	"google.golang.org/grpc"

	api "github.com/dexidp/dex/api/v2"
)

// recordingDex is a dex API that remembers every state-changing call, so a test
// can assert that a refused request never reached dex. Reads are answered from
// the fields; any other method is nil and panics, which fails the test loudly.
type recordingDex struct {
	api.DexClient
	passwords  []*api.Password
	writes     []string // names of the state-changing RPCs that were called
	created    *api.Password
	mfaDeletes []*api.DeleteMFASecretReq
}

func (f *recordingDex) ListPasswords(context.Context, *api.ListPasswordReq, ...grpc.CallOption) (*api.ListPasswordResp, error) {
	return &api.ListPasswordResp{Passwords: f.passwords}, nil
}

func (f *recordingDex) CreatePassword(_ context.Context, in *api.CreatePasswordReq, _ ...grpc.CallOption) (*api.CreatePasswordResp, error) {
	f.writes = append(f.writes, "CreatePassword")
	f.created = in.Password
	return &api.CreatePasswordResp{}, nil
}

func (f *recordingDex) DeleteMFASecret(_ context.Context, in *api.DeleteMFASecretReq, _ ...grpc.CallOption) (*api.DeleteMFASecretResp, error) {
	f.writes = append(f.writes, "DeleteMFASecret")
	f.mfaDeletes = append(f.mfaDeletes, in)
	return &api.DeleteMFASecretResp{}, nil
}

// newGate wires the authenticator and dashboard the way run() does. The one
// administrator is jane@example.com; writer decides whether the configuration
// grants her write permission, which requireAdmin recomputes on every request.
func newGate(t *testing.T, dex *recordingDex, writer bool) (*authenticator, *dashboard, *sessionStore) {
	t.Helper()
	admin := AdminConfig{Emails: []string{"jane@example.com"}}
	if writer {
		admin.WriteEmails = []string{"jane@example.com"}
	}
	st := newSessionStore(time.Hour, 0)
	a := &authenticator{
		sessions:     st,
		admin:        admin,
		reauthWindow: 15 * time.Minute,
		logger:       testLogger(),
		oauth2:       oauth2.Config{ClientID: "dashboard", Endpoint: oauth2.Endpoint{AuthURL: "https://dex.example.com/auth"}},
		loginLimiter: newAttemptLimiter(10, time.Minute, nil),
	}
	d, err := newDashboard(&dexClient{api: dex}, a, nil, testLogger())
	if err != nil {
		t.Fatalf("newDashboard: %v", err)
	}
	return a, d, st
}

// signIn stores jane's session and returns its id. create stamps AuthAt with the
// current time, so authAt is written afterwards to simulate an older login.
func signIn(t *testing.T, st *sessionStore, csrf string, authAt time.Time) string {
	t.Helper()
	id, err := st.create(t.Context(), &session{Email: "jane@example.com", CSRFToken: csrf})
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	st.s[id].AuthAt = authAt
	return id
}

// formPost builds a form POST that carries the session cookie.
func formPost(path string, form url.Values, sessID string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if sessID != "" {
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: sessID})
	}
	return req
}

// inSession puts jane's session in the request context, as requireAdmin does,
// for tests that call a handler directly.
func inSession(r *http.Request) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), sessionCtxKey,
		&session{Email: "jane@example.com", CanWrite: true}))
}

// The validation checks run before anything is written, so a refused form must
// leave dex untouched and say why on the page.
func TestUserSaveRefusesBeforeDex(t *testing.T) {
	tests := []struct {
		name    string
		form    url.Values
		wantMsg string
	}{
		{
			name:    "missing email",
			form:    url.Values{"password": {"pw-1"}, "password_confirm": {"pw-1"}},
			wantMsg: "A user needs an email address.",
		},
		{
			name:    "missing password on create",
			form:    url.Values{"email": {"jane@example.com"}, "password": {""}, "password_confirm": {""}},
			wantMsg: "A password is required.",
		},
		{
			name:    "confirmation does not match",
			form:    url.Values{"email": {"jane@example.com"}, "password": {"pw-1"}, "password_confirm": {"pw-2"}},
			wantMsg: "The two passwords do not match.",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dex := &recordingDex{}
			_, d, _ := newGate(t, dex, true)
			req := inSession(formPost("/users/save", tc.form, ""))
			rr := httptest.NewRecorder()
			d.handleUserSave(rr, req)

			if len(dex.writes) != 0 || dex.created != nil {
				t.Errorf("dex was called (%v), want no write for a refused form", dex.writes)
			}
			if !strings.Contains(rr.Body.String(), tc.wantMsg) {
				t.Errorf("page does not explain the refusal; want %q", tc.wantMsg)
			}
		})
	}
}

// A created user must reach dex with a bcrypt hash of the submitted password,
// never the plaintext, at the cost the code declares.
func TestUserCreateStoresABcryptHash(t *testing.T) {
	const password = "s3cret-pass"
	dex := &recordingDex{}
	_, d, _ := newGate(t, dex, true)
	form := url.Values{
		"email":            {"jane@example.com"},
		"username":         {"jane"},
		"password":         {password},
		"password_confirm": {password},
		"groups":           {"ops\nadmins"},
	}
	rr := httptest.NewRecorder()
	d.handleUserSave(rr, inSession(formPost("/users/save", form, "")))

	p := dex.created
	if p == nil {
		t.Fatalf("no user reached dex; status %d", rr.Code)
	}
	if p.Email != "jane@example.com" || p.Username != "jane" {
		t.Errorf("created %q/%q, want jane@example.com/jane", p.Email, p.Username)
	}
	if p.UserId != "jane@example.com" {
		t.Errorf("user id = %q, want it to default to the email", p.UserId)
	}
	if len(p.Groups) != 2 || p.Groups[0] != "ops" || p.Groups[1] != "admins" {
		t.Errorf("groups = %q, want [ops admins]", p.Groups)
	}
	if strings.Contains(string(p.Hash), password) {
		t.Error("the plaintext password appears in the hash field")
	}
	if err := bcrypt.CompareHashAndPassword(p.Hash, []byte(password)); err != nil {
		t.Errorf("hash does not verify against the submitted password: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword(p.Hash, []byte(password+"x")); err == nil {
		t.Error("hash verifies a different password")
	}
	if cost, err := bcrypt.Cost(p.Hash); err != nil || cost != bcryptCost {
		t.Errorf("bcrypt cost = %d (%v), want %d", cost, err, bcryptCost)
	}
}

// Through the same middleware chain run() builds for /users/save: a read-only
// administrator, a writer with no token, and a writer with a wrong token are all
// refused before the handler runs; only a writer with the right token gets through.
func TestUserSaveGatesThroughTheRouteChain(t *testing.T) {
	tests := []struct {
		name     string
		writer   bool
		token    string
		wantSeen bool
	}{
		{name: "read-only administrator", writer: false, token: "tok-1"},
		{name: "writer without a token", writer: true, token: ""},
		{name: "writer with a forged token", writer: true, token: "forged"},
		{name: "writer with the session token", writer: true, token: "tok-1", wantSeen: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dex := &recordingDex{}
			a, d, st := newGate(t, dex, tc.writer)
			id := signIn(t, st, "tok-1", time.Now())
			chain := a.requireAdmin(a.requireWrite(a.requireCSRF(d.handleUserSave)))

			form := url.Values{
				"email":            {"jane@example.com"},
				"password":         {"pw-1"},
				"password_confirm": {"pw-1"},
				"csrf_token":       {tc.token},
			}
			rr := httptest.NewRecorder()
			chain(rr, formPost("/users/save", form, id))

			if !tc.wantSeen {
				if rr.Code != http.StatusForbidden {
					t.Errorf("status %d, want %d", rr.Code, http.StatusForbidden)
				}
				if len(dex.writes) != 0 {
					t.Errorf("dex was called (%v) for a refused request", dex.writes)
				}
				return
			}
			if rr.Code != http.StatusSeeOther || dex.created == nil {
				t.Errorf("status %d, created %v; want a redirect and a user at dex", rr.Code, dex.created != nil)
			}
		})
	}
}

// MFA deletion is destructive, so it sits behind requireFreshAuth as main.go
// wires it. A stale login must not delete anything: a POST is refused and a GET
// is sent back through dex with prompt=login. A fresh login goes through.
func TestMFADeleteNeedsARecentLogin(t *testing.T) {
	dex := &recordingDex{}
	a, d, st := newGate(t, dex, true)
	chain := a.requireAdmin(a.requireWrite(a.requireFreshAuth(a.requireCSRF(d.handleDeleteMFASecret))))
	form := url.Values{
		"user_id":          {"u-1"},
		"conn_id":          {"local"},
		"authenticator_id": {"totp-1"},
		"csrf_token":       {"tok-1"},
	}

	stale := signIn(t, st, "tok-1", time.Now().Add(-time.Hour))

	getReq := httptest.NewRequest(http.MethodGet, "/sessions/mfa-delete?user_id=u-1", nil)
	getReq.AddCookie(&http.Cookie{Name: sessionCookie, Value: stale})
	rr := httptest.NewRecorder()
	chain(rr, getReq)
	if rr.Code != http.StatusFound || !strings.Contains(rr.Header().Get("Location"), "prompt=login") {
		t.Errorf("stale GET: status %d, Location %q; want a redirect to a forced login", rr.Code, rr.Header().Get("Location"))
	}

	rr = httptest.NewRecorder()
	chain(rr, formPost("/sessions/mfa-delete", form, stale))
	if rr.Code != http.StatusForbidden {
		t.Errorf("stale POST: status %d, want %d", rr.Code, http.StatusForbidden)
	}
	if len(dex.writes) != 0 {
		t.Fatalf("a stale session reached dex (%v)", dex.writes)
	}

	// The same request on a fresh login must succeed, so the refusal above was
	// the reauth check and not something else in the form.
	st.s[stale].AuthAt = time.Now()
	rr = httptest.NewRecorder()
	chain(rr, formPost("/sessions/mfa-delete", form, stale))
	if rr.Code != http.StatusSeeOther || len(dex.mfaDeletes) != 1 {
		t.Fatalf("fresh POST: status %d, deletes %d; want a redirect and one delete", rr.Code, len(dex.mfaDeletes))
	}
}

// handleDeleteMFASecret must forward exactly the three identifiers it was given,
// and must refuse a request that leaves any of them out without calling dex.
func TestDeleteMFASecretForwardsTheIdentifiers(t *testing.T) {
	t.Run("forwards user, connector and authenticator", func(t *testing.T) {
		dex := &recordingDex{}
		_, d, _ := newGate(t, dex, true)
		form := url.Values{"user_id": {"u-1"}, "conn_id": {"local"}, "authenticator_id": {"totp-1"}}
		rr := httptest.NewRecorder()
		d.handleDeleteMFASecret(rr, inSession(formPost("/sessions/mfa-delete", form, "")))

		if rr.Code != http.StatusSeeOther {
			t.Fatalf("status %d, want %d", rr.Code, http.StatusSeeOther)
		}
		if len(dex.mfaDeletes) != 1 {
			t.Fatalf("dex got %d delete calls, want 1", len(dex.mfaDeletes))
		}
		got := dex.mfaDeletes[0]
		if got.UserId != "u-1" || got.ConnectorId != "local" || got.AuthenticatorId != "totp-1" {
			t.Errorf("dex got user=%q conn=%q authenticator=%q", got.UserId, got.ConnectorId, got.AuthenticatorId)
		}
	})

	t.Run("refuses a request without the authenticator", func(t *testing.T) {
		dex := &recordingDex{}
		_, d, _ := newGate(t, dex, true)
		form := url.Values{"user_id": {"u-1"}, "conn_id": {"local"}, "authenticator_id": {"  "}}
		rr := httptest.NewRecorder()
		d.handleDeleteMFASecret(rr, inSession(formPost("/sessions/mfa-delete", form, "")))

		if rr.Code != http.StatusBadRequest {
			t.Errorf("status %d, want %d", rr.Code, http.StatusBadRequest)
		}
		if len(dex.writes) != 0 {
			t.Errorf("dex was called (%v) for a request missing the authenticator", dex.writes)
		}
	})
}
