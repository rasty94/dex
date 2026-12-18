package authflow

// keystonesso.go is the Keystone SSO bridge: a trusted panel that already holds
// the user's Keystone token posts it to /sso/keystone, Dex keeps it in a cookie,
// and /auth/{connector} logs the user in with it instead of showing the
// password form. Keystone stays the authority: the token is validated again on
// every login, and once it expires or is revoked the form comes back.

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/dexidp/dex/connector"
	"github.com/dexidp/dex/storage"
)

// KeystoneSSOConfig enables the Keystone SSO bridge. A nil config disables it.
type KeystoneSSOConfig struct {
	// ConnectorID is the connector the bridge logs users into. It must
	// implement connector.TokenIdentityConnector (keystone does).
	ConnectorID string `json:"connectorID"`
	// AllowedOrigins are the exact Origin values accepted by /sso/keystone.
	AllowedOrigins []string `json:"allowedOrigins"`
	// AllowedRedirects are https URL prefixes accepted as return_to.
	AllowedRedirects []string `json:"allowedRedirects"`
}

var (
	errEmptySSOToken      = errors.New("empty token")
	errSSONoTokenIdentity = errors.New("connector does not support token identity")
)

const (
	keystoneSSOCookie    = "dex_keystone_sso"
	keystoneSSOTokenType = "urn:ietf:params:oauth:token-type:access_token"
)

// handleKeystoneSSO validates the posted Keystone token, stores it in the SSO
// cookie and sends the browser on to return_to.
func (h *Handler) handleKeystoneSSO(w http.ResponseWriter, r *http.Request) {
	if h.KeystoneSSO == nil {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ctx := r.Context()
	// Login CSRF: only the panel may start a login for a user.
	if origin := r.Header.Get("Origin"); !slices.Contains(h.KeystoneSSO.AllowedOrigins, origin) {
		h.Logger.WarnContext(ctx, "keystone sso: origin not allowed", "origin", origin)
		http.Error(w, "origin not allowed", http.StatusForbidden)
		return
	}
	returnTo := r.PostFormValue("return_to")
	if !allowedRedirect(returnTo, h.KeystoneSSO.AllowedRedirects) {
		h.Logger.WarnContext(ctx, "keystone sso: return_to not allowed", "return_to", returnTo)
		http.Error(w, "return_to not allowed", http.StatusBadRequest)
		return
	}
	token := r.PostFormValue("token")
	identity, _, err := h.keystoneSSOIdentity(r, token)
	if err != nil {
		h.Logger.WarnContext(ctx, "keystone sso: token rejected", "err", err)
		h.renderError(r, w, http.StatusUnauthorized, "Invalid Keystone token.")
		return
	}
	h.Logger.InfoContext(ctx, "keystone sso: token accepted", "user_id", identity.UserID)
	http.SetCookie(w, h.keystoneSSOCookie(token, 0))
	http.Redirect(w, r, returnTo, http.StatusSeeOther)
}

// keystoneSSOIdentity asks the SSO connector who owns token.
func (h *Handler) keystoneSSOIdentity(r *http.Request, token string) (connector.Identity, connector.Connector, error) {
	if token == "" {
		return connector.Identity{}, nil, errEmptySSOToken
	}
	conn, err := h.Connectors.Get(r.Context(), h.KeystoneSSO.ConnectorID)
	if err != nil {
		return connector.Identity{}, nil, err
	}
	tic, ok := conn.Connector.(connector.TokenIdentityConnector)
	if !ok {
		return connector.Identity{}, nil, errSSONoTokenIdentity
	}
	identity, err := tic.TokenIdentity(r.Context(), keystoneSSOTokenType, token)
	return identity, conn.Connector, err
}

// keystoneSSOCookie builds the SSO cookie; maxAge -1 deletes it.
// shortcut: the Keystone token is stored in clear text, bounded by HttpOnly,
// Secure and the /auth path; encrypt it (like mfatrust.go) if it ever has to
// leave the Dex host.
func (h *Handler) keystoneSSOCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     keystoneSSOCookie,
		Value:    value,
		Path:     h.IssuerURL.AbsPath("/auth"),
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.IssuerURL.Scheme == "https",
		SameSite: http.SameSiteLaxMode,
	}
}

// tryKeystoneSSO logs the user in with the token from the SSO cookie. It
// returns false, having at most cleared a stale cookie, when the password form
// must be shown instead. login_hint is ignored: the cookie owner is who logs in.
func (h *Handler) tryKeystoneSSO(w http.ResponseWriter, r *http.Request, authReq storage.AuthRequest) bool {
	if h.KeystoneSSO == nil || authReq.ConnectorID != h.KeystoneSSO.ConnectorID {
		return false
	}
	cookie, err := r.Cookie(keystoneSSOCookie)
	if err != nil {
		return false
	}
	ctx := r.Context()
	identity, conn, err := h.keystoneSSOIdentity(r, cookie.Value)
	if err != nil {
		h.Logger.InfoContext(ctx, "keystone sso: token rejected, showing the login form", "err", err)
		http.SetCookie(w, h.keystoneSSOCookie("", -1))
		return false
	}
	authReq, err = h.finalizeLogin(ctx, identity, authReq, conn)
	if err != nil {
		h.Logger.ErrorContext(ctx, "failed to finalize login", "err", err)
		h.renderError(r, w, http.StatusInternalServerError, "Login error.")
		return true
	}
	h.Logger.InfoContext(ctx, "keystone sso: login", "user_id", identity.UserID, "client_id", authReq.ClientID)
	// No Dex auth session on purpose: the SSO lasts while Keystone accepts the token.
	http.Redirect(w, r, h.buildContinueURL(authReq), http.StatusSeeOther)
	return true
}

// keystoneSSOConnector reports the SSO connector when the request carries the
// SSO cookie and the connector exists, so /auth can skip the connector list.
func (h *Handler) keystoneSSOConnector(r *http.Request, conns []storage.Connector) (string, bool) {
	if h.KeystoneSSO == nil {
		return "", false
	}
	if _, err := r.Cookie(keystoneSSOCookie); err != nil {
		return "", false
	}
	id := h.KeystoneSSO.ConnectorID
	return id, slices.ContainsFunc(conns, func(c storage.Connector) bool { return c.ID == id })
}

// allowedRedirect reports whether raw is an absolute https URL whose host
// matches one of allowed exactly and whose path starts with that entry's path.
func allowedRedirect(raw string, allowed []string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || strings.Contains(u.Path, "..") {
		return false
	}
	for _, a := range allowed {
		p, err := url.Parse(a)
		if err == nil && p.Scheme == "https" && u.Host == p.Host && strings.HasPrefix(u.Path, p.Path) {
			return true
		}
	}
	return false
}
