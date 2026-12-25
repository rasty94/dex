package authflow

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/dexidp/dex/connector"
	"github.com/dexidp/dex/server/connectors"
	"github.com/dexidp/dex/storage"
)

const (
	ssoGoodToken = "good-keystone-token"
	ssoOrigin    = "https://panel.example.com"
	ssoReturnTo  = "https://app.example.com/portal/?username=kilgore"
)

// ssoConn is a password connector that also resolves Keystone tokens, as the
// keystone connector does.
type ssoConn struct{}

func (ssoConn) Prompt() string { return "" }

func (ssoConn) Login(context.Context, connector.Scopes, string, string) (connector.Identity, bool, error) {
	return connector.Identity{}, false, nil
}

func (ssoConn) TokenIdentity(_ context.Context, _, token string) (connector.Identity, error) {
	if token != ssoGoodToken {
		return connector.Identity{}, errors.New("token rejected by keystone")
	}
	return connector.Identity{UserID: "u1", Username: "kilgore", Email: "kilgore@example.com", EmailVerified: true}, nil
}

func newSSOTestHandler(t *testing.T, sso *KeystoneSSOConfig) *testServer {
	ctx := t.Context()
	_, s := newTestHandler(t, func(c *testFlowConfig) {
		c.KeystoneSSO = sso
		c.Connectors = connectors.NewCache(ctx, c.Storage, func(storage.Connector) (connector.Connector, error) {
			return ssoConn{}, nil
		})
	})
	for _, id := range []string{"keystone", "other"} {
		require.NoError(t, s.Storage.CreateConnector(ctx, storage.Connector{ID: id, Type: "keystone", Name: id, ResourceVersion: "1"}))
	}
	require.NoError(t, s.Storage.CreateClient(ctx, storage.Client{ID: "cli", Secret: "secret", Name: "cli", RedirectURIs: []string{"https://example.com/cb"}}))
	return s
}

func ssoConfig() *KeystoneSSOConfig {
	return &KeystoneSSOConfig{ConnectorID: "keystone", AllowedOrigins: []string{ssoOrigin}, AllowedRedirects: []string{"https://app.example.com/portal/"}}
}

func ssoPost(s *testServer, method, origin, token, returnTo string) *httptest.ResponseRecorder {
	form := url.Values{"token": {token}, "return_to": {returnTo}}
	req := httptest.NewRequest(method, "/sso/keystone", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	rr := httptest.NewRecorder()
	s.ServeHTTP(rr, req)
	return rr
}

func ssoCookie(rr *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rr.Result().Cookies() {
		if c.Name == keystoneSSOCookie {
			return c
		}
	}
	return nil
}

func TestKeystoneSSOEndpoint(t *testing.T) {
	t.Run("disabled", func(t *testing.T) {
		s := newSSOTestHandler(t, nil)
		rr := ssoPost(s, http.MethodPost, ssoOrigin, ssoGoodToken, ssoReturnTo)
		require.Equal(t, http.StatusNotFound, rr.Code)
	})

	s := newSSOTestHandler(t, ssoConfig())
	for _, tc := range []struct {
		name, method, origin, token, returnTo string
		status                                int
	}{
		{"get", http.MethodGet, ssoOrigin, ssoGoodToken, ssoReturnTo, http.StatusMethodNotAllowed},
		{"no origin", http.MethodPost, "", ssoGoodToken, ssoReturnTo, http.StatusForbidden},
		{"foreign origin", http.MethodPost, "https://evil.example.com", ssoGoodToken, ssoReturnTo, http.StatusForbidden},
		{"foreign return_to", http.MethodPost, ssoOrigin, ssoGoodToken, "https://evil.example.com/portal/", http.StatusBadRequest},
		{"rejected token", http.MethodPost, ssoOrigin, "stale", ssoReturnTo, http.StatusUnauthorized},
		{"empty token", http.MethodPost, ssoOrigin, "", ssoReturnTo, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rr := ssoPost(s, tc.method, tc.origin, tc.token, tc.returnTo)
			require.Equal(t, tc.status, rr.Code)
			require.Nil(t, ssoCookie(rr), "a refused request must not start an SSO session")
		})
	}

	t.Run("accepted", func(t *testing.T) {
		rr := ssoPost(s, http.MethodPost, ssoOrigin, ssoGoodToken, ssoReturnTo)
		require.Equal(t, http.StatusSeeOther, rr.Code)
		require.Equal(t, ssoReturnTo, rr.Header().Get("Location"))
		c := ssoCookie(rr)
		require.NotNil(t, c)
		require.Equal(t, ssoGoodToken, c.Value)
		require.True(t, c.HttpOnly)
		require.Equal(t, http.SameSiteLaxMode, c.SameSite)
		require.True(t, strings.HasSuffix(c.Path, "/auth"), c.Path)
	})
}

// authWithCookie runs GET path with the SSO cookie set to token ("" = none).
func authWithCookie(s *testServer, path, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.AddCookie(&http.Cookie{Name: keystoneSSOCookie, Value: token})
	}
	rr := httptest.NewRecorder()
	s.ServeHTTP(rr, req)
	return rr
}

func authQuery(extra ...string) string {
	q := url.Values{"client_id": {"cli"}, "redirect_uri": {"https://example.com/cb"}, "response_type": {"code"}, "scope": {"openid email"}, "state": {"st"}}
	for i := 0; i+1 < len(extra); i += 2 {
		q.Set(extra[i], extra[i+1])
	}
	return q.Encode()
}

func TestKeystoneSSOLogin(t *testing.T) {
	s := newSSOTestHandler(t, ssoConfig())

	t.Run("valid cookie issues a code without the form", func(t *testing.T) {
		rr := authWithCookie(s, "/auth/keystone?"+authQuery(), ssoGoodToken)
		require.Equal(t, http.StatusSeeOther, rr.Code)
		cont := rr.Header().Get("Location")
		require.NotContains(t, cont, "/login", "the password form must be skipped")

		rr = authWithCookie(s, cont, "")
		loc, err := url.Parse(rr.Header().Get("Location"))
		require.NoError(t, err)
		require.Equal(t, "example.com", loc.Host, "body: %s", rr.Body.String())
		code := loc.Query().Get("code")
		require.NotEmpty(t, code)

		authCode, err := s.Storage.GetAuthCode(t.Context(), code)
		require.NoError(t, err)
		require.Equal(t, "u1", authCode.Claims.UserID)
		require.Equal(t, "keystone", authCode.ConnectorID)
	})

	formCases := []struct{ name, path, token string }{
		{"rejected cookie", "/auth/keystone?" + authQuery(), "stale"},
		{"no cookie", "/auth/keystone?" + authQuery(), ""},
		{"other connector", "/auth/other?" + authQuery(), ssoGoodToken},
		{"prompt=login", "/auth/keystone?" + authQuery("prompt", "login"), ssoGoodToken},
	}
	for _, tc := range formCases {
		t.Run(tc.name+" shows the form", func(t *testing.T) {
			rr := authWithCookie(s, tc.path, tc.token)
			require.Equal(t, http.StatusFound, rr.Code)
			require.Contains(t, rr.Header().Get("Location"), "/login")
			if tc.name == "rejected cookie" {
				c := ssoCookie(rr)
				require.NotNil(t, c, "a stale cookie must be cleared")
				require.Negative(t, c.MaxAge)
			}
		})
	}

	t.Run("cookie skips the connector list", func(t *testing.T) {
		rr := authWithCookie(s, "/auth?"+authQuery(), ssoGoodToken)
		require.Equal(t, http.StatusFound, rr.Code)
		require.Contains(t, rr.Header().Get("Location"), "/auth/keystone?")
	})

	t.Run("connector_id still wins", func(t *testing.T) {
		rr := authWithCookie(s, "/auth?"+authQuery("connector_id", "other"), ssoGoodToken)
		require.Equal(t, http.StatusFound, rr.Code)
		require.Contains(t, rr.Header().Get("Location"), "/auth/other?")
	})
}

func TestAllowedRedirect(t *testing.T) {
	allowed := []string{"https://app.example.com/portal/"}
	for raw, want := range map[string]bool{
		"https://app.example.com/portal/":                     true,
		"https://app.example.com/portal/x?username=u":         true,
		"https://app.example.com.evil.com/portal/":            false,
		"https://evil.com/?x=https://app.example.com/portal/": false,
		"//app.example.com/portal/":                           false,
		"/portal/":                                            false,
		"http://app.example.com/portal/":                      false,
		"https://app.example.com:8443/portal/":                false,
		"https://app.example.com/portalevil/":                 false,
		"https://app.example.com/portal/../admin":             false,
		"https://user@app.example.com/portal/":                false,
		"https://APP.EXAMPLE.COM/portal/":                     false,
		"https://app.example.com/other/":                      false,
	} {
		require.Equal(t, want, allowedRedirect(raw, allowed), raw)
	}
}
