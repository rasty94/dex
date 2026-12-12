package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
	"google.golang.org/grpc"

	api "github.com/dexidp/dex/api/v2"
)

// prefixDex answers the reads the panel's pages make, with one row each, and
// revokes successfully. Anything else is nil and panics, which fails loudly.
type prefixDex struct {
	api.DexClient
}

func (prefixDex) GetVersion(context.Context, *api.VersionReq, ...grpc.CallOption) (*api.VersionResp, error) {
	return &api.VersionResp{Server: "test", Api: 2}, nil
}

func (prefixDex) ListClients(context.Context, *api.ListClientReq, ...grpc.CallOption) (*api.ListClientResp, error) {
	return &api.ListClientResp{Clients: []*api.ClientInfo{{Id: "app", Name: "App", RedirectUris: []string{"https://app.example/callback"}}}}, nil
}

func (prefixDex) GetClient(context.Context, *api.GetClientReq, ...grpc.CallOption) (*api.GetClientResp, error) {
	return &api.GetClientResp{Client: &api.Client{Id: "app", Name: "App"}}, nil
}

func (prefixDex) ListConnectors(context.Context, *api.ListConnectorReq, ...grpc.CallOption) (*api.ListConnectorResp, error) {
	return &api.ListConnectorResp{Connectors: []*api.Connector{{Id: "mock", Name: "Mock", Type: "mockPassword"}}}, nil
}

func (prefixDex) ListPasswords(context.Context, *api.ListPasswordReq, ...grpc.CallOption) (*api.ListPasswordResp, error) {
	return &api.ListPasswordResp{Passwords: []*api.Password{{Email: "ana@example.com", Username: "ana", UserId: "u1"}}}, nil
}

func (prefixDex) ListRefresh(context.Context, *api.ListRefreshReq, ...grpc.CallOption) (*api.ListRefreshResp, error) {
	return &api.ListRefreshResp{}, nil
}

func (prefixDex) ListAuthSessions(context.Context, *api.ListAuthSessionsReq, ...grpc.CallOption) (*api.ListAuthSessionsResp, error) {
	return &api.ListAuthSessionsResp{}, nil
}

func (prefixDex) GetDiscovery(context.Context, *api.DiscoveryReq, ...grpc.CallOption) (*api.DiscoveryResp, error) {
	return &api.DiscoveryResp{}, nil
}

func (prefixDex) RevokeRefresh(context.Context, *api.RevokeRefreshReq, ...grpc.CallOption) (*api.RevokeRefreshResp, error) {
	return &api.RevokeRefreshResp{}, nil
}

// newPrefixedPanel wires the panel the way run() does, published under prefix.
// The administrator is jane@example.com, who may write.
func newPrefixedPanel(t *testing.T, prefix string) (http.Handler, *sessionStore) {
	t.Helper()
	st := newSessionStore(time.Hour, 0)
	a := &authenticator{
		sessions:     st,
		admin:        AdminConfig{Emails: []string{"jane@example.com"}, WriteEmails: []string{"jane@example.com"}},
		prefix:       prefix,
		reauthWindow: 15 * time.Minute,
		logger:       testLogger(),
		oauth2:       oauth2.Config{ClientID: "dashboard", Endpoint: oauth2.Endpoint{AuthURL: "https://dex.example.com/auth"}},
		loginLimiter: newAttemptLimiter(10, time.Minute, nil),
	}
	d, err := newDashboard(&dexClient{api: prefixDex{}}, a, nil, testLogger())
	if err != nil {
		t.Fatalf("newDashboard: %v", err)
	}
	return securityHeaders(withPathPrefix(prefix, newRoutes(d, a, nil, testLogger()))), st
}

// serve sends one request through the panel and returns the recorded response.
func serve(h http.Handler, method, target string, cookies []*http.Cookie, form url.Values) *httptest.ResponseRecorder {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req := httptest.NewRequest(method, target, body)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

const testPrefix = "/dex-dashboard"

func TestPrefixLoginRedirectsBackUnderPrefix(t *testing.T) {
	h, _ := newPrefixedPanel(t, testPrefix)

	rr := serve(h, http.MethodGet, testPrefix+"/", nil, nil)
	if rr.Code != http.StatusFound {
		t.Fatalf("GET %s/ without session: got %d, want %d", testPrefix, rr.Code, http.StatusFound)
	}
	if loc := rr.Header().Get("Location"); !strings.HasPrefix(loc, "https://dex.example.com/auth") {
		t.Fatalf("Location = %q, want dex's authorization endpoint", loc)
	}
	// The browser comes back to the page it asked for, under the prefix.
	if got := cookieValue(rr, nextCookie); got != testPrefix+"/" {
		t.Errorf("next cookie = %q, want %q", got, testPrefix+"/")
	}

	rr = serve(h, http.MethodGet, testPrefix+"/clients", nil, nil)
	if got := cookieValue(rr, nextCookie); got != testPrefix+"/clients" {
		t.Errorf("next cookie for /clients = %q, want %q", got, testPrefix+"/clients")
	}
}

func TestPrefixCallbackReachesCallbackHandler(t *testing.T) {
	h, _ := newPrefixedPanel(t, testPrefix)

	// No state cookie: the callback handler refuses with its own message. Had the
	// request fallen into the catch-all, it would start a login instead (a 302).
	rr := serve(h, http.MethodGet, testPrefix+"/callback?code=x&state=y", nil, nil)
	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "Login session expired") {
		t.Fatalf("callback under prefix: got %d %q, want the callback handler's 400", rr.Code, rr.Body.String())
	}
}

// hrefOrAction captures the target of every href and action attribute.
var hrefOrAction = regexp.MustCompile(`(?:href|action)="([^"]*)"`)

func TestPrefixEveryLocalLinkCarriesPrefix(t *testing.T) {
	h, st := newPrefixedPanel(t, testPrefix)
	id := signIn(t, st, "csrf-token", time.Now())
	cookies := []*http.Cookie{{Name: sessionCookie, Value: id}}

	pages := []string{
		"/",
		"/clients",
		"/connectors",
		"/users",
		"/sessions",
		"/sessions?sub=ana",
		"/clients/new",
		"/clients/edit?id=app",
		"/clients/delete?id=app",
		"/users/new",
		"/users/edit?email=ana@example.com",
		"/users/delete?email=ana@example.com",
		"/connectors/new",
		"/status",
		"/discovery",
	}
	for _, p := range pages {
		rr := serve(h, http.MethodGet, testPrefix+p, cookies, nil)
		if rr.Code != http.StatusOK {
			t.Errorf("GET %s: got %d, want 200", testPrefix+p, rr.Code)
			continue
		}
		links := hrefOrAction.FindAllStringSubmatch(rr.Body.String(), -1)
		if len(links) < 5 {
			t.Errorf("GET %s: only %d href/action attributes; the scan would prove nothing", testPrefix+p, len(links))
		}
		for _, m := range links {
			target := m[1]
			if !strings.HasPrefix(target, "/") {
				continue // relative or absolute external links are not the panel's own paths
			}
			if target != testPrefix && !strings.HasPrefix(target, testPrefix+"/") {
				t.Errorf("GET %s: link %q is outside the prefix", testPrefix+p, target)
			}
		}
	}
}

func TestPrefixRedirectsCarryPrefix(t *testing.T) {
	h, st := newPrefixedPanel(t, testPrefix)
	id := signIn(t, st, "csrf-token", time.Now())
	cookies := []*http.Cookie{{Name: sessionCookie, Value: id}}
	csrf := url.Values{"csrf_token": {"csrf-token"}}

	// A write redirects to its listing with a notice in the query string.
	rr := serve(h, http.MethodPost, testPrefix+"/sessions/revoke",
		cookies, url.Values{"csrf_token": {"csrf-token"}, "sub": {"ana"}, "client_id": {"app"}})
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("revoke: got %d, want %d", rr.Code, http.StatusSeeOther)
	}
	if loc := rr.Header().Get("Location"); !strings.HasPrefix(loc, testPrefix+"/sessions?") {
		t.Errorf("revoke Location = %q, want it under %s/sessions", loc, testPrefix)
	}

	// Logout returns to the panel's own root, not the site's.
	rr = serve(h, http.MethodPost, testPrefix+"/logout", cookies, csrf)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("logout: got %d, want %d", rr.Code, http.StatusSeeOther)
	}
	if loc := rr.Header().Get("Location"); loc != testPrefix+"/" {
		t.Errorf("logout Location = %q, want %q", loc, testPrefix+"/")
	}
}

func TestPrefixProbesAnswerAtRoot(t *testing.T) {
	h, _ := newPrefixedPanel(t, testPrefix)

	for _, p := range []string{"/healthz", "/readyz"} {
		rr := serve(h, http.MethodGet, p, nil, nil)
		if rr.Code != http.StatusOK || !strings.HasPrefix(rr.Body.String(), "ok") {
			t.Errorf("GET %s at root: got %d %q, want 200 ok", p, rr.Code, rr.Body.String())
		}
	}
}

func TestPrefixOutsidePathIsNotFound(t *testing.T) {
	h, _ := newPrefixedPanel(t, testPrefix)

	for _, p := range []string{"/", "/clients", "/callback", "/dex-dashboardx/", "/other/clients"} {
		if rr := serve(h, http.MethodGet, p, nil, nil); rr.Code != http.StatusNotFound {
			t.Errorf("GET %s: got %d, want 404", p, rr.Code)
		}
	}

	// The bare prefix goes to the slash form, so the panel has one address.
	rr := serve(h, http.MethodGet, testPrefix, nil, nil)
	if rr.Code != http.StatusFound || rr.Header().Get("Location") != testPrefix+"/" {
		t.Errorf("GET %s: got %d Location %q, want 302 to %s/", testPrefix, rr.Code, rr.Header().Get("Location"), testPrefix)
	}
}

func TestSanitizeNextWithPrefix(t *testing.T) {
	tests := map[string]string{
		"":                                  "",
		testPrefix + "/":                    testPrefix + "/",
		testPrefix + "/clients?id=x":        testPrefix + "/clients?id=x",
		"/clients":                          "", // the panel's own path without the prefix
		testPrefix:                          "", // the bare prefix is not a page of the panel
		testPrefix + "x/clients":            "",
		"/DEX-dashboard/clients":            "",
		"//evil.example" + testPrefix + "/": "",
		"/\\evil.example":                   "",
		"/dex-dashboard//evil.example":      "/dex-dashboard//evil.example", // still a path under the prefix
		"https://evil.example" + testPrefix: "",
		"https://evil.example/":             "",
		"javascript:alert(1)":               "",
		"relative/path":                     "",
	}
	for in, want := range tests {
		if got := sanitizeNext(testPrefix, in); got != want {
			t.Errorf("sanitizeNext(prefix, %q) = %q, want %q", in, got, want)
		}
	}
}

func TestSanitizeNextRejectsOpenRedirectUnderPrefix(t *testing.T) {
	// Each of these starts with the prefix in some form, and none may be
	// followed by the browser to another origin.
	for _, in := range []string{
		"//evil.example",
		"/\\evil.example",
		"https://evil.example/dex-dashboard/",
		"//evil.example/dex-dashboard/",
		"/dex-dashboard//evil.example",
	} {
		got := sanitizeNext(testPrefix, in)
		if got != "" && (strings.HasPrefix(got, "//") || strings.HasPrefix(got, "/\\") || !strings.HasPrefix(got, testPrefix+"/")) {
			t.Errorf("sanitizeNext(prefix, %q) = %q: could leave the panel", in, got)
		}
	}
}

// cookieValue returns the value the response set for name, or "".
func cookieValue(rr *httptest.ResponseRecorder, name string) string {
	for _, c := range rr.Result().Cookies() {
		if c.Name == name {
			return c.Value
		}
	}
	return ""
}

// A baseURL path that cannot become a ServeMux pattern must be refused by the
// config check, not panic when the routes are registered.
func TestConfigRefusesAnUnusablePrefix(t *testing.T) {
	for base, ok := range map[string]bool{
		"https://dash.example.com":              true,
		"https://dash.example.com/":             true,
		"https://dash.example.com/dex-admin/":   true,
		"https://dash.example.com/a/b.c_d~e":    true,
		"https://dash.example.com/a%7Bb%7D":     false,
		"https://dash.example.com/with%20space": false,
		"https://dash.example.com//double":      false,
	} {
		c := &Config{
			BaseURL: base,
			Dex:     DexConfig{GRPCAddress: "127.0.0.1:5557"},
			OIDC:    OIDCConfig{Issuer: "https://dex.example.com", ClientID: "dashboard"},
			Admin:   AdminConfig{Groups: []string{"dex-admins"}},
		}
		if err := c.validate(); (err == nil) != ok {
			t.Errorf("baseURL %q: err = %v, want accepted=%v", base, err, ok)
		}
	}
}
