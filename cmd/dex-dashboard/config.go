package main

import (
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/ghodss/yaml"

	dexvalkey "github.com/dexidp/dex/pkg/valkey"
)

// Config is the dashboard's YAML configuration. It is deliberately separate
// from dex's own config: the dashboard is a client of dex, not part of it.
type Config struct {
	// Listen is the address the dashboard serves on. Bind it to a private
	// interface; this panel is not meant to face the internet.
	Listen string `json:"listen"`

	// BaseURL is the dashboard's own public URL, used to build the OIDC
	// redirect URI. Must match the redirect URI registered on the dex client.
	// A path in it (https://host/dex-dashboard) publishes the panel under that
	// prefix; see pathPrefix.
	BaseURL string `json:"baseURL"`

	// TrustForwardedFor makes the login throttle read the client address from
	// the X-Forwarded-For header instead of the connection it arrived on.
	//
	// Off by default, and it must stay off unless a proxy this panel trusts
	// sets that header on every request: it is the caller who chooses what the
	// header says, so with it on anyone can hand the throttle a fresh key per
	// request -- and those keys are now written to a shared Valkey that runs
	// with noeviction, so filling it stops administrator sessions from being
	// created at all. Behind a load balancer the opposite is true: without
	// this, every administrator arrives from the balancer's address and shares
	// one bucket. The deployment declares which of the two it is.
	TrustForwardedFor bool `json:"trustForwardedFor"`

	Dex   DexConfig   `json:"dex"`
	OIDC  OIDCConfig  `json:"oidc"`
	Admin AdminConfig `json:"admin"`

	// Valkey shares administrator sessions between replicas of this panel.
	// Leaving the address empty keeps them in this process.
	//
	// Whatever can write here can sign itself in as an administrator: the
	// session carries the email and groups the permissions are computed from.
	// Authenticate the connection.
	Valkey dexvalkey.Config `json:"valkey"`
}

// DexConfig points at the dex gRPC API the dashboard administers.
type DexConfig struct {
	// GRPCAddress is the host:port of dex's gRPC API.
	GRPCAddress string `json:"grpcAddress"`

	// Token authenticates against the gRPC API. It stays in this process and is
	// never sent to a browser: that is the whole reason the dashboard is a
	// backend and not a single-page app talking to dex directly.
	Token string `json:"token"`

	// TokenFile reads the token from disk instead, so it can come from a secret
	// mount rather than the config file. Takes precedence over Token.
	TokenFile string `json:"tokenFile"`

	// CACert enables TLS against the gRPC API with the given root. Without it
	// the connection is plaintext, which is only acceptable over loopback.
	CACert string `json:"caCert"`

	// TelemetryURL is dex's telemetry endpoint, e.g. http://dex:5558. It backs
	// the Status view. That endpoint has no authentication of its own, so it
	// must be reachable from the dashboard and from nowhere else; the dashboard
	// reads it server-side and never proxies it to a browser.
	TelemetryURL string `json:"telemetryURL"`
}

// OIDCConfig is how administrators log in: against dex itself.
type OIDCConfig struct {
	Issuer       string `json:"issuer"`
	ClientID     string `json:"clientID"`
	ClientSecret string `json:"clientSecret"`

	// Scopes requested at login. "groups" is added automatically because the
	// authorization check below depends on it.
	Scopes []string `json:"scopes"`
}

// AdminConfig decides who gets in, and who may change anything once in.
type AdminConfig struct {
	// Groups lists the groups that grant access. A user needs one of them.
	Groups []string `json:"groups"`

	// Emails grants access to specific addresses. It exists for the
	// chicken-and-egg case: the connector that carries the admin group may be
	// the one that is broken, and someone still has to get in and fix it.
	Emails []string `json:"emails"`

	// WriteGroups and WriteEmails grant permission to change things. Read
	// access is not enough: a panel that lets everyone who can look also delete
	// is one careless click from an outage, and plenty of people need to read
	// dex's state without needing to edit it.
	//
	// Leaving both empty makes the panel read-only for everybody, which is the
	// safe default for a console that administers the identity provider.
	WriteGroups []string `json:"writeGroups"`
	WriteEmails []string `json:"writeEmails"`

	// SessionTTL bounds a dashboard session. Defaults to 8h.
	SessionTTL time.Duration `json:"-"`
	// SessionTTLRaw is the YAML form, e.g. "8h".
	SessionTTLRaw string `json:"sessionTTL"`

	// IdleTTL ends a session that has gone untouched for this long, on top of
	// the absolute SessionTTL. A console left open on an unlocked laptop is the
	// realistic threat here, not a stolen cookie. Defaults to 1h; 0 disables it.
	IdleTTL    time.Duration `json:"-"`
	IdleTTLRaw string        `json:"idleTTL"`

	// ReauthWindow requires a fresh login before a destructive action when the
	// administrator authenticated longer ago than this. Deleting a connector
	// eight hours into a session should cost more than two clicks.
	// Defaults to 15m; 0 disables the check.
	ReauthWindow    time.Duration `json:"-"`
	ReauthWindowRaw string        `json:"reauthWindow"`
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var c Config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if c.Dex.TokenFile != "" {
		token, err := os.ReadFile(c.Dex.TokenFile)
		if err != nil {
			return nil, fmt.Errorf("read dex.tokenFile: %w", err)
		}
		c.Dex.Token = string(trimSpace(token))
	}

	if c.Admin.SessionTTLRaw != "" {
		d, err := time.ParseDuration(c.Admin.SessionTTLRaw)
		if err != nil {
			return nil, fmt.Errorf("invalid admin.sessionTTL %q: %w", c.Admin.SessionTTLRaw, err)
		}
		c.Admin.SessionTTL = d
	}
	if c.Admin.SessionTTL <= 0 {
		c.Admin.SessionTTL = 8 * time.Hour
	}

	for _, d := range []struct {
		raw   string
		field *time.Duration
		name  string
		def   time.Duration
	}{
		{c.Admin.IdleTTLRaw, &c.Admin.IdleTTL, "admin.idleTTL", time.Hour},
		{c.Admin.ReauthWindowRaw, &c.Admin.ReauthWindow, "admin.reauthWindow", 15 * time.Minute},
	} {
		if d.raw == "" {
			*d.field = d.def
			continue
		}
		parsed, err := time.ParseDuration(d.raw)
		if err != nil {
			return nil, fmt.Errorf("invalid %s %q: %w", d.name, d.raw, err)
		}
		*d.field = parsed
	}
	if c.Listen == "" {
		c.Listen = "127.0.0.1:5556"
	}
	if c.Valkey.KeyPrefix == "" {
		// A Valkey shared with dex itself must not have the two mix keys.
		c.Valkey.KeyPrefix = "dex-dashboard:"
	}

	return &c, c.validate()
}

// validate refuses a configuration that would start an admin panel nobody can
// administer, or one that anybody can walk into.
func (c *Config) validate() error {
	if _, err := url.Parse(c.BaseURL); err != nil {
		return fmt.Errorf("baseURL is not a valid URL: %w", err)
	}
	// The prefix becomes a ServeMux pattern, which panics on characters such as
	// "{" or a space; refuse them here with a message instead.
	if p := pathPrefix(c.BaseURL); !validPrefix.MatchString(p) {
		return fmt.Errorf("baseURL path %q may only contain letters, digits and - . _ ~ between slashes", p)
	}
	switch {
	case c.BaseURL == "":
		return fmt.Errorf("baseURL is required: it builds the OIDC redirect URI")
	case c.Dex.GRPCAddress == "":
		return fmt.Errorf("dex.grpcAddress is required")
	case c.OIDC.Issuer == "":
		return fmt.Errorf("oidc.issuer is required")
	case c.OIDC.ClientID == "":
		return fmt.Errorf("oidc.clientID is required")
	case len(c.Admin.Groups) == 0 && len(c.Admin.Emails) == 0:
		// Without this the gate would admit every user dex can authenticate,
		// which for an administration panel is the same as no gate at all.
		return fmt.Errorf("admin.groups or admin.emails is required: refusing to grant every authenticated user administrative access")
	}
	return nil
}

// pathPrefix is the path BaseURL serves the panel under, without a trailing
// slash: "" when the panel sits at the root. Routes, links and redirects are all
// built on it, so "https://host/dex-dashboard/" answers under /dex-dashboard/.
// validate has already refused a BaseURL that does not parse.
// validPrefix is the empty prefix or one or more "/segment" parts of unreserved
// URL characters.
var validPrefix = regexp.MustCompile(`^(/[A-Za-z0-9._~-]+)*$`)

func pathPrefix(baseURL string) string {
	u, err := url.Parse(baseURL)
	if err != nil {
		return ""
	}
	return strings.TrimRight(u.EscapedPath(), "/")
}

func trimSpace(b []byte) []byte {
	start, end := 0, len(b)
	for start < end && isSpace(b[start]) {
		start++
	}
	for end > start && isSpace(b[end-1]) {
		end--
	}
	return b[start:end]
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}
