// Package keystone provides authentication strategy using Keystone.
package keystone

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/dexidp/dex/connector"
	dexvalkey "github.com/dexidp/dex/pkg/valkey"
)

// httpTimeout bounds every request to Keystone: with http.DefaultClient, a
// Keystone that accepts the connection and never answers hangs logins and
// refreshes indefinitely.
const httpTimeout = 30 * time.Second

var (
	_ connector.PasswordConnector = (*conn)(nil)
	_ connector.RefreshConnector  = (*conn)(nil)
)

type conn struct {
	Domain        domainKeystone
	Host          string
	AdminUsername string
	AdminPassword string
	client        *http.Client
	Logger        *slog.Logger
	UserIDKey     string
	tokenCache    identityCache
	groupMap      map[string]string
	fetchRoles    bool
}

type contextKey string

var (
	DomainContextKey  = contextKey("domain")
	TOTPContextKey    = contextKey("totp")
	ReceiptContextKey = contextKey("receipt")

	// IssuedTokenContextKey carries a *string that Login fills with the Keystone
	// token it obtained. Callers use it to reuse the token later (trusted
	// devices) instead of re-authenticating the user.
	IssuedTokenContextKey = contextKey("issued-token")
)

type ErrTOTPRequired struct {
	Receipt string
}

func (e ErrTOTPRequired) Error() string {
	return "keystone: totp required"
}

type userKeystone struct {
	Domain domainKeystone `json:"domain"`
	ID     string         `json:"id"`
	Name   string         `json:"name"`
}

type domainKeystone struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

// Config holds the configuration parameters for Keystone connector.
// Keystone should expose API v3
// An example config:
//
//	connectors:
//		type: keystone
//		id: keystone
//		name: Keystone
//		config:
//			keystoneHost: http://example:5000
//			domain: default
//			keystoneUsername: demo
//			keystonePassword: DEMO_PASS
//			cacheTTL: "5m"
//			fetchRoles: true
//			groupMapping:
//			  "admin@my-project": "platform-admins"
type Config struct {
	Domain        string `json:"domain"`
	Host          string `json:"keystoneHost"`
	AdminUsername string `json:"keystoneUsername"`
	AdminPassword string `json:"keystonePassword"`
	UserIDKey     string `json:"userIDKey"`
	CacheTTL      string `json:"cacheTTL"`
	// CacheShared puts the token cache in the shared store instead of this
	// process, so replicas do not each revalidate the same token. It decides
	// where the cache lives, not whether there is one: the lifetime is still
	// CacheTTL, and without CacheTTL there is no cache either way.
	CacheShared  bool              `json:"cacheShared"`
	FetchRoles   bool              `json:"fetchRoles"`
	GroupMapping map[string]string `json:"groupMapping"`
}

type loginRequestData struct {
	auth `json:"auth"`
}

type auth struct {
	Identity identity   `json:"identity"`
	Scope    *authScope `json:"scope,omitempty"`
}

// authScope asks for a scoped token. Only the system scope is used: it is what
// the service account needs to read users and groups under Keystone's
// scope-aware default policies.
type authScope struct {
	System map[string]bool `json:"system,omitempty"`
}

var systemScope = &authScope{System: map[string]bool{"all": true}}

type identity struct {
	Methods               []string               `json:"methods"`
	Password              *password              `json:"password,omitempty"`
	ApplicationCredential *applicationCredential `json:"application_credential,omitempty"`
	TOTP                  *totp                  `json:"totp,omitempty"`
}

type applicationCredential struct {
	ID     string `json:"id"`
	Secret string `json:"secret"`
}

// totp method structure
type totp struct {
	User userTOTP `json:"user"`
}

type userTOTP struct {
	Name     string         `json:"name"`
	Domain   domainKeystone `json:"domain"`
	Passcode string         `json:"passcode"`
}

type password struct {
	User user `json:"user"`
}

type user struct {
	Name     string         `json:"name"`
	Domain   domainKeystone `json:"domain"`
	Password string         `json:"password"`
}

type token struct {
	User userKeystone `json:"user"`
}

type tokenResponse struct {
	Token token `json:"token"`
}

type group struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type groupsResponse struct {
	Groups []group `json:"groups"`
}

type userResponse struct {
	User struct {
		Name  string `json:"name"`
		Email string `json:"email"`
		ID    string `json:"id"`
	} `json:"user"`
}

// Open returns an authentication strategy using Keystone.
func (c *Config) Open(id string, logger *slog.Logger) (connector.Connector, error) {
	_, err := uuid.Parse(c.Domain)
	var domain domainKeystone
	// check if the supplied domain is a UUID or the special "default" value
	// which is treated as an ID and not a name
	if err == nil || c.Domain == "default" {
		domain = domainKeystone{
			ID: c.Domain,
		}
	} else {
		domain = domainKeystone{
			Name: c.Domain,
		}
	}

	var tokenCache identityCache
	if c.CacheTTL != "" {
		importTime, err := time.ParseDuration(c.CacheTTL)
		if err != nil {
			return nil, fmt.Errorf("invalid cacheTTL %q: %v", c.CacheTTL, err)
		}
		if importTime <= 0 {
			return nil, fmt.Errorf("cacheTTL must be positive, got %q", c.CacheTTL)
		}
		if c.CacheShared {
			shared := dexvalkey.Shared()
			if shared == nil {
				// Asking for a shared cache and silently getting a local one is
				// the kind of quiet difference that is only discovered during an
				// incident.
				return nil, errors.New("cacheShared is set but no valkey address is configured")
			}
			tokenCache = newValkeyCache(shared, importTime)
		} else {
			tokenCache = newTimeCache(importTime)
		}
	}

	return &conn{
		Domain:        domain,
		Host:          c.Host,
		AdminUsername: c.AdminUsername,
		AdminPassword: c.AdminPassword,
		Logger:        logger.With(slog.Group("connector", "type", "keystone", "id", id)),
		client:        &http.Client{Timeout: httpTimeout},
		UserIDKey:     c.UserIDKey,
		tokenCache:    tokenCache,
		groupMap:      c.GroupMapping,
		fetchRoles:    c.FetchRoles,
	}, nil
}

func (p *conn) Close() error { return nil }

func (p *conn) Login(ctx context.Context, scopes connector.Scopes, username, password string) (identity connector.Identity, validPassword bool, err error) {
	// A login carrying a receipt is the second factor step of a login that
	// already cleared the password, so both are counted separately.
	step := "password"
	if receipt, ok := ctx.Value(ReceiptContextKey).(string); ok && receipt != "" {
		step = "totp"
	}
	defer func() { loginAttempts.WithLabelValues(step, loginResult(validPassword, err)).Inc() }()

	// determine domain to use for this login: either an override from context
	// or the connector-configured domain.
	domain := p.Domain
	if v := ctx.Value(DomainContextKey); v != nil {
		if ds, ok := v.(string); ok && ds != "" {
			if _, err := uuid.Parse(ds); err == nil || ds == "default" {
				domain = domainKeystone{ID: ds}
			} else {
				domain = domainKeystone{Name: ds}
			}
		}
	}

	resp, err := p.getTokenResponse(ctx, username, password, domain, nil)
	if err != nil {
		return identity, false, fmt.Errorf("keystone: error %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode/100 != 2 {
		bodyBytes, _ := io.ReadAll(resp.Body)

		if resp.StatusCode == 401 {
			receipt := resp.Header.Get("openstack-auth-receipt")
			if receipt != "" {
				return identity, false, ErrTOTPRequired{Receipt: receipt}
			}
			// If it's 401 without receipt, the password or TOTP is invalid
			return identity, false, nil
		}

		p.Logger.Error("keystone: token validation failed", "status", resp.Status, "username", username, "body", string(bodyBytes))
		return identity, false, fmt.Errorf("keystone login: error %v, body: %s", resp.StatusCode, string(bodyBytes))
	}
	if resp.StatusCode != 201 {
		return identity, false, nil
	}
	token := resp.Header.Get("X-Subject-Token")
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return identity, false, err
	}
	tokenResp := new(tokenResponse)
	err = json.Unmarshal(data, &tokenResp)
	if err != nil {
		return identity, false, fmt.Errorf("keystone: invalid token response: %v", err)
	}
	if scopes.Groups {
		groups, err := p.getUserGroups(ctx, tokenResp.Token.User.ID, token)
		if err != nil {
			return identity, false, err
		}
		identity.Groups = groups
	}
	identity.Username = username
	identity.UserID = tokenResp.Token.User.ID
	// Stash the real Keystone user id in ConnectorData: when UserIDKey is email or
	// username, UserID is overwritten below with a synthetic UUID that Refresh
	// cannot use to address the Keystone API.
	identity.ConnectorData = []byte(identity.UserID)

	user, err := p.getUser(ctx, tokenResp.Token.User.ID, token)
	if err != nil {
		return identity, false, err
	}
	// getUser returns no user and no error only on a 404 from Keystone.
	if user == nil {
		return identity, false, fmt.Errorf("keystone: failed to get user %q", tokenResp.Token.User.ID)
	}
	if user.User.Email != "" {
		identity.Email = user.User.Email
		identity.EmailVerified = true
	}

	if p.UserIDKey == "email" && identity.Email != "" {
		identity.UserID = uuid.NewSHA1(uuid.NameSpaceURL, []byte(identity.Email)).String()
	} else if p.UserIDKey == "username" && identity.Username != "" {
		identity.UserID = uuid.NewSHA1(uuid.NameSpaceURL, []byte(identity.Username)).String()
	}

	identity.Extra = p.extraClaims(ctx, tokenResp.Token.User, token)
	if scopes.Groups {
		identity.Groups = withRoles(identity.Groups, identity.Extra)
	}

	if out, ok := ctx.Value(IssuedTokenContextKey).(*string); ok && out != nil {
		*out = token
	}

	return identity, true, nil
}

func (p *conn) TokenIdentity(ctx context.Context, subjectTokenType, subjectToken string) (identity connector.Identity, err error) {
	if p.tokenCache != nil {
		cached, ok, err := p.tokenCache.get(ctx, subjectToken)
		switch {
		case err != nil:
			// The shared cache is unreachable. The login carries on to Keystone,
			// but this is not a miss: counted as one, an outage would look like
			// a burst of first-time tokens instead of a store that has stopped
			// answering while every login pays the full round trip.
			tokenCacheLookups.WithLabelValues("error").Inc()
		case ok:
			tokenCacheLookups.WithLabelValues("hit").Inc()
			return withToken(cached, subjectToken), nil
		default:
			tokenCacheLookups.WithLabelValues("miss").Inc()
		}
	}

	// Only the calls that actually reach Keystone are timed; cache hits above
	// would otherwise flatten the latency we care about.
	start := time.Now()
	defer func() {
		r := result(err)
		tokenValidations.WithLabelValues(r).Inc()
		tokenValidationDuration.WithLabelValues(r).Observe(time.Since(start).Seconds())
	}()

	// Validate the provided subject token using the connector's admin credentials.
	// Validate the provided subject token using the token itself (self-validation).
	// We use the subjectToken as the X-Auth-Token to validate itself.
	adminToken := subjectToken

	// Ask Keystone to validate the subject token and return token details.
	validateURL := p.Host + "/v3/auth/tokens"
	req, err := http.NewRequest("GET", validateURL, nil)
	if err != nil {
		return identity, err
	}
	req.Header.Set("X-Auth-Token", adminToken)
	req.Header.Set("X-Subject-Token", subjectToken)
	req = req.WithContext(ctx)

	resp, err := p.client.Do(req)
	if err != nil {
		return identity, err
	}
	defer resp.Body.Close()

	if resp.StatusCode/100 != 2 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		p.Logger.Error("keystone: token validation failed", "status", resp.Status, "body", string(bodyBytes))
		return identity, fmt.Errorf("keystone: token validation failed: %v, body: %s", resp.Status, string(bodyBytes))
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return identity, err
	}

	tr := new(tokenResponse)
	if err := json.Unmarshal(data, &tr); err != nil {
		return identity, fmt.Errorf("keystone: invalid token response: %v", err)
	}

	userID := tr.Token.User.ID
	if userID == "" {
		return identity, fmt.Errorf("keystone: token did not contain user id")
	}

	identity.UserID = userID
	identity.ConnectorData = []byte(userID)
	identity.Username = tr.Token.User.Name

	// Use admin token to fetch user details (email) and groups.
	user, err := p.getUser(ctx, userID, adminToken)
	if err == nil && user != nil && user.User.Email != "" {
		identity.Email = user.User.Email
		identity.EmailVerified = true
	}
	groups, groupsErr := p.getUserGroups(ctx, userID, adminToken)

	if p.UserIDKey == "email" && identity.Email != "" {
		identity.UserID = uuid.NewSHA1(uuid.NameSpaceURL, []byte(identity.Email)).String()
	} else if p.UserIDKey == "username" && identity.Username != "" {
		identity.UserID = uuid.NewSHA1(uuid.NameSpaceURL, []byte(identity.Username)).String()
	}

	identity.Extra = p.extraClaims(ctx, tr.Token.User, "")
	if groupsErr == nil {
		identity.Groups = withRoles(groups, identity.Extra)
	}

	// The cache may be shared with other services (Valkey), so it never holds
	// the reusable token; it is added back on the way out and on every hit.
	if p.tokenCache != nil {
		p.tokenCache.set(ctx, subjectToken, identity)
	}
	identity = withToken(identity, subjectToken)

	return identity, nil
}

func (p *conn) Prompt() string { return "username" }

func (p *conn) Refresh(
	ctx context.Context, scopes connector.Scopes, identity connector.Identity,
) (_ connector.Identity, err error) {
	defer func() { refreshAttempts.WithLabelValues(result(err)).Inc() }()

	token, err := p.getAdminToken(ctx)
	if err != nil {
		return identity, fmt.Errorf("keystone: failed to obtain admin token: %v", err)
	}
	// The Keystone API is addressed by the Keystone user id, which is not always
	// identity.UserID: when UserIDKey is email or username, UserID is a synthetic
	// UUID and /v3/users/<id> would return 404. Login/TokenIdentity stash the real
	// id in ConnectorData; fall back to UserID for sessions stored before that,
	// where the two were the same value.
	userID := identity.UserID
	if len(identity.ConnectorData) > 0 {
		userID = string(identity.ConnectorData)
	}

	ok, err := p.checkIfUserExists(ctx, userID, token)
	if err != nil {
		return identity, err
	}
	if !ok {
		return identity, fmt.Errorf("keystone: user %q does not exist", userID)
	}
	if scopes.Groups {
		groups, err := p.getUserGroups(ctx, userID, token)
		if err != nil {
			return identity, err
		}
		identity.Groups = groups
	}
	identity.Extra = p.refreshExtraClaims(ctx, identity.Extra, userID, token)
	if scopes.Groups {
		identity.Groups = withRoles(identity.Groups, identity.Extra)
	}
	return identity, nil
}

// Extra claim names. They mirror the server's claim names as literals because
// a connector does not import the server packages.
const (
	claimKeystoneUserID = "keystone_user_id"
	claimDomainID       = "domain_id"
	claimDomainName     = "domain_name"
	claimRoles          = "roles"
	claimOpenStackToken = "openstack_token"
)

// extraClaims builds the claims the server may add to tokens for this user;
// which ones each client gets is the server's decision. userToken becomes
// openstack_token. Roles are only looked up with fetchRoles, using the
// connector's admin token: listing role assignments needs it.
func (p *conn) extraClaims(ctx context.Context, user userKeystone, userToken string) map[string]any {
	extra := map[string]any{claimKeystoneUserID: user.ID}
	if user.Domain.ID != "" {
		extra[claimDomainID] = user.Domain.ID
	}
	if user.Domain.Name != "" {
		extra[claimDomainName] = user.Domain.Name
	}
	if p.fetchRoles {
		if adminToken, err := p.getAdminToken(ctx); err != nil {
			p.Logger.WarnContext(ctx, "keystone: roles claim skipped, no admin token", "err", err)
		} else {
			p.setRoles(ctx, extra, user.ID, adminToken)
		}
	}
	if userToken != "" {
		extra[claimOpenStackToken] = userToken
	}
	return extra
}

// withToken returns identity with openstack_token set to token, on a copy of
// Extra so a cached entry is never modified.
func withToken(identity connector.Identity, token string) connector.Identity {
	extra := maps.Clone(identity.Extra)
	if extra == nil {
		extra = map[string]any{}
	}
	extra[claimOpenStackToken] = token
	identity.Extra = extra
	return identity
}

// refreshExtraClaims carries the stored claims forward without the Keystone
// token, which a refresh cannot renew, and with the roles looked up again.
func (p *conn) refreshExtraClaims(ctx context.Context, old map[string]any, userID, adminToken string) map[string]any {
	extra := make(map[string]any, len(old)+1)
	for k, v := range old {
		if k != claimOpenStackToken {
			extra[k] = v
		}
	}
	extra[claimKeystoneUserID] = userID
	if p.fetchRoles {
		p.setRoles(ctx, extra, userID, adminToken)
	} else {
		// fetchRoles was turned off since the login: stop carrying the roles.
		delete(extra, claimRoles)
	}
	return extra
}

// setRoles stores the user's roles in extra. A lookup failure keeps whatever
// was there instead of failing the login, as fetchRoles does for groups.
func (p *conn) setRoles(ctx context.Context, extra map[string]any, userID, token string) {
	roles, err := p.getUserRoles(ctx, userID, token)
	switch {
	case err != nil:
		p.Logger.WarnContext(ctx, "keystone: roles claim skipped", "user_id", userID, "err", err)
	case len(roles) == 0:
		delete(extra, claimRoles)
	default:
		extra[claimRoles] = roles
	}
}

func (p *conn) getTokenResponse(ctx context.Context, username, pass string, domain domainKeystone, scope *authScope) (response *http.Response, err error) {
	var methods []string
	var pwd *password
	var appCred *applicationCredential
	var totpData *totp

	if strings.HasPrefix(username, "appcred:") {
		methods = []string{"application_credential"}
		appCred = &applicationCredential{
			ID:     strings.TrimPrefix(username, "appcred:"),
			Secret: pass,
		}
	} else {
		receipt, _ := ctx.Value(ReceiptContextKey).(string)
		code, _ := ctx.Value(TOTPContextKey).(string)

		// A receipt is Keystone's own record that the password was already
		// accepted, so the second step only has to supply the method still
		// missing. Resending the password would be allowed but pointless, and it
		// is what forced the login form to carry the plaintext through the TOTP
		// step. See the auth receipt spec:
		// https://docs.openstack.org/keystone/latest/user/multi-factor-authentication.html
		if receipt != "" && code != "" {
			methods = []string{"totp"}
		} else {
			methods = []string{"password"}
			pwd = &password{
				User: user{
					Name:     username,
					Domain:   domain,
					Password: pass,
				},
			}
			if code != "" {
				methods = append(methods, "totp")
			}
		}

		if code != "" {
			totpData = &totp{
				User: userTOTP{
					Name:     username,
					Domain:   domain,
					Passcode: code,
				},
			}
		}
	}

	jsonData := loginRequestData{
		auth: auth{
			Identity: identity{
				Methods:               methods,
				Password:              pwd,
				ApplicationCredential: appCred,
				TOTP:                  totpData,
			},
			Scope: scope,
		},
	}
	jsonValue, err := json.Marshal(jsonData)
	if err != nil {
		return nil, err
	}
	// https://developer.openstack.org/api-ref/identity/v3/#password-authentication-with-unscoped-authorization
	authTokenURL := p.Host + "/v3/auth/tokens/"
	req, err := http.NewRequest("POST", authTokenURL, bytes.NewBuffer(jsonValue))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	if receipt, ok := ctx.Value(ReceiptContextKey).(string); ok && receipt != "" {
		req.Header.Set("openstack-auth-receipt", receipt)
	}
	req = req.WithContext(ctx)

	return p.client.Do(req)
}

// getAdminToken signs the service account in. Keystone's scope-aware default
// policies (2026.2) refuse an unscoped token on /v3/users and its groups even
// to a system reader, so it asks for a system-scoped token first. Keystone
// answers 401 both when the account has no system role and when the password
// is wrong, so any 401 falls back to the unscoped token older deployments
// grant; a bad password then fails there with the usual error.
func (p *conn) getAdminToken(ctx context.Context) (string, error) {
	// An application credential carries its own scope and cannot ask for another.
	if !strings.HasPrefix(p.AdminUsername, "appcred:") {
		token, status, err := p.adminToken(ctx, systemScope)
		if err == nil || status != http.StatusUnauthorized {
			return token, err
		}
	}
	token, _, err := p.adminToken(ctx, nil)
	return token, err
}

// adminToken requests one token for the service account, returning the HTTP
// status alongside any error so the caller can tell a refused scope apart.
func (p *conn) adminToken(ctx context.Context, scope *authScope) (string, int, error) {
	resp, err := p.getTokenResponse(ctx, p.AdminUsername, p.AdminPassword, p.Domain, scope)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode/100 != 2 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", resp.StatusCode, fmt.Errorf("keystone admin login failed: %v, body: %s", resp.Status, string(bodyBytes))
	}

	token := resp.Header.Get("X-Subject-Token")
	if token == "" {
		return "", resp.StatusCode, fmt.Errorf("keystone admin login: no token returned in X-Subject-Token header")
	}
	io.Copy(io.Discard, resp.Body)
	return token, resp.StatusCode, nil
}

func (p *conn) checkIfUserExists(ctx context.Context, userID string, token string) (bool, error) {
	user, err := p.getUser(ctx, userID, token)
	return user != nil, err
}

func (p *conn) getUser(ctx context.Context, userID string, token string) (*userResponse, error) {
	// https://developer.openstack.org/api-ref/identity/v3/#show-user-details
	userURL := p.Host + "/v3/users/" + url.PathEscape(userID)
	req, err := http.NewRequest("GET", userURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("X-Auth-Token", token)
	req = req.WithContext(ctx)
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("keystone: unexpected HTTP status %d fetching user", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	user := userResponse{}
	err = json.Unmarshal(data, &user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (p *conn) getUserGroups(ctx context.Context, userID string, token string) ([]string, error) {
	// https://developer.openstack.org/api-ref/identity/v3/#list-groups-to-which-a-user-belongs
	groupsURL := p.Host + "/v3/users/" + url.PathEscape(userID) + "/groups"
	req, err := http.NewRequest("GET", groupsURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Auth-Token", token)
	req = req.WithContext(ctx)
	resp, err := p.client.Do(req)
	if err != nil {
		p.Logger.Error("error while fetching user groups", "user_id", userID, "err", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("keystone: unexpected HTTP status %d fetching user groups", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	groupsResp := new(groupsResponse)

	err = json.Unmarshal(data, &groupsResp)
	if err != nil {
		return nil, err
	}

	groups := make([]string, len(groupsResp.Groups))
	for i, group := range groupsResp.Groups {
		gName := group.Name
		if mapped, ok := p.groupMap[gName]; ok && mapped != "" {
			gName = mapped
		}
		groups[i] = gName
	}
	return groups, nil
}

// withRoles appends the roles claim to groups, as fetchRoles promises. The
// roles come from extraClaims, which lists them with the admin token: the
// user's own token is refused role assignments by Keystone's default policy.
// A claim carried over from storage decodes as []any.
func withRoles(groups []string, extra map[string]any) []string {
	switch roles := extra[claimRoles].(type) {
	case []string:
		return append(groups, roles...)
	case []any:
		for _, r := range roles {
			if s, ok := r.(string); ok {
				groups = append(groups, s)
			}
		}
	}
	return groups
}

type roleAssignment struct {
	Role struct {
		Name string `json:"name"`
	} `json:"role"`
	Scope struct {
		Project struct {
			Name string `json:"name"`
		} `json:"project"`
		Domain struct {
			Name string `json:"name"`
		} `json:"domain"`
	} `json:"scope"`
}

type roleAssignmentsResponse struct {
	RoleAssignments []roleAssignment `json:"role_assignments"`
}

func (p *conn) getUserRoles(ctx context.Context, userID string, token string) ([]string, error) {
	// https://docs.openstack.org/api-ref/identity/v3/index.html#list-role-assignments
	rolesURL := p.Host + "/v3/role_assignments?user.id=" + userID + "&include_names=1"
	req, err := http.NewRequest("GET", rolesURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Auth-Token", token)
	req = req.WithContext(ctx)
	resp, err := p.client.Do(req)
	if err != nil {
		p.Logger.Error("error while fetching user roles", "user_id", userID, "err", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("keystone roles: unexpected status %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	rolesResp := new(roleAssignmentsResponse)
	err = json.Unmarshal(data, &rolesResp)
	if err != nil {
		return nil, err
	}

	var roles []string
	seen := make(map[string]bool)

	for _, ra := range rolesResp.RoleAssignments {
		if ra.Role.Name == "" {
			continue
		}
		var roleName string
		if ra.Scope.Project.Name != "" {
			roleName = ra.Role.Name + "@" + ra.Scope.Project.Name
		} else if ra.Scope.Domain.Name != "" {
			roleName = ra.Role.Name + "@" + ra.Scope.Domain.Name
		} else {
			roleName = ra.Role.Name
		}

		if mapped, ok := p.groupMap[roleName]; ok && mapped != "" {
			roleName = mapped
		}

		if !seen[roleName] {
			seen[roleName] = true
			roles = append(roles, roleName)
		}
	}

	return roles, nil
}
