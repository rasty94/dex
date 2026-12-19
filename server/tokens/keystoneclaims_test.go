package tokens

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func decodePayload(t *testing.T, jwt string) map[string]any {
	t.Helper()
	parts := strings.Split(jwt, ".")
	require.Len(t, parts, 3)
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	require.NoError(t, err)
	var claims map[string]any
	require.NoError(t, json.Unmarshal(raw, &claims))
	return claims
}

func TestSignTokenKeystoneClaims(t *testing.T) {
	cfg := &KeystoneClaimsConfig{
		ConnectorID: "keystone",
		Clients: map[string]KeystoneClientClaims{
			"commvault": {UPN: "{keystone_user_id}@{domain_id}.commvault", EmailFromUPN: true},
			"tokenapp":  {OpenStackToken: true},
		},
	}
	fullExtra := map[string]any{
		"keystone_user_id": "u1", "domain_id": "d1", "domain_name": "Default",
		"roles": []any{"member@demo"}, ClaimOpenStackToken: "t",
	}
	common := []string{"keystone_user_id", "domain_id", "domain_name", "roles"}
	all := append([]string{"upn", ClaimOpenStackToken}, common...)

	for _, tc := range []struct {
		name      string
		cfg       *KeystoneClaimsConfig
		client    string
		connector string
		extra     map[string]any
		present   []string
		absent    []string
		want      map[string]any
	}{
		{
			name: "no config", client: "commvault", connector: "keystone", extra: fullExtra, absent: all,
			want: map[string]any{"email": "alice@example.com"},
		},
		{name: "other connector", cfg: cfg, client: "commvault", connector: "ldap", extra: fullExtra, absent: all},
		{
			name: "unlisted client", cfg: cfg, client: "other", connector: "keystone", extra: fullExtra,
			present: common, absent: []string{"upn", ClaimOpenStackToken},
			want: map[string]any{"email": "alice@example.com", "domain_id": "d1"},
		},
		{
			name: "upn and email", cfg: cfg, client: "commvault", connector: "keystone", extra: fullExtra,
			absent: []string{ClaimOpenStackToken},
			want:   map[string]any{"upn": "u1@d1.commvault", "email": "u1@d1.commvault"},
		},
		{
			name: "upn field missing keeps real email", cfg: cfg, client: "commvault", connector: "keystone",
			extra: map[string]any{"keystone_user_id": "u1"}, absent: []string{"upn"},
			want: map[string]any{"email": "alice@example.com"},
		},
		{
			name: "openstack token opted in", cfg: cfg, client: "tokenapp", connector: "keystone", extra: fullExtra,
			want: map[string]any{ClaimOpenStackToken: "t"},
		},
		{
			name: "standard claims win", cfg: cfg, client: "other", connector: "keystone",
			extra: map[string]any{"email": "evil@example.com", "sub": "evil", "iss": "evil"},
			want:  map[string]any{"email": "alice@example.com", "iss": "https://issuer.example.com"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			iss, _ := newTestIssuer(t)
			iss.KeystoneClaims = tc.cfg
			auth := testAuthorization()
			auth.Client.ID = tc.client
			auth.ConnectorID = tc.connector
			auth.Claims.Extra = tc.extra

			idToken, _, err := iss.SignIDToken(t.Context(), auth, "", "")
			require.NoError(t, err)
			got := decodePayload(t, idToken)
			for _, k := range tc.present {
				require.Contains(t, got, k)
			}
			for _, k := range tc.absent {
				require.NotContains(t, got, k)
			}
			for k, v := range tc.want {
				require.Equal(t, v, got[k], k)
			}
			if tc.name == "standard claims win" {
				require.NotEqual(t, "evil", got["sub"])
			}
		})
	}

	t.Run("email from upn needs the email scope", func(t *testing.T) {
		iss, _ := newTestIssuer(t)
		iss.KeystoneClaims = cfg
		auth := testAuthorization()
		auth.Client.ID, auth.ConnectorID, auth.Claims.Extra = "commvault", "keystone", fullExtra
		auth.Scopes = []string{"openid"}
		idToken, _, err := iss.SignIDToken(t.Context(), auth, "", "")
		require.NoError(t, err)
		got := decodePayload(t, idToken)
		require.NotContains(t, got, "email")
		require.Equal(t, "u1@d1.commvault", got["upn"])
	})
}

func TestKeystoneClaimsValidate(t *testing.T) {
	for _, tc := range []struct {
		name string
		cfg  KeystoneClaimsConfig
		err  string
	}{
		{"valid", KeystoneClaimsConfig{ConnectorID: "k", Clients: map[string]KeystoneClientClaims{"c": {UPN: "{a}@{b}", EmailFromUPN: true}}}, ""},
		{"no connector", KeystoneClaimsConfig{}, "keystoneClaims: connectorID is required"},
		{
			"email without upn",
			KeystoneClaimsConfig{ConnectorID: "k", Clients: map[string]KeystoneClientClaims{"c": {EmailFromUPN: true}}},
			`keystoneClaims: client "c" sets emailFromUPN without upn`,
		},
		{
			"malformed template",
			KeystoneClaimsConfig{ConnectorID: "k", Clients: map[string]KeystoneClientClaims{"c": {UPN: "{a@b"}}},
			`keystoneClaims: client "c" has a malformed upn template`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cfg.Validate()
			if tc.err == "" {
				require.NoError(t, err)
				return
			}
			require.EqualError(t, err, tc.err)
		})
	}
}

// Only the Keystone claims are emitted: any other key a connector puts in Extra,
// including a standard claim the token left out for lack of scope, stays out.
func TestSignTokenKeystoneClaimsAllowlist(t *testing.T) {
	iss, _ := newTestIssuer(t)
	iss.KeystoneClaims = &KeystoneClaimsConfig{ConnectorID: "keystone"}
	auth := testAuthorization()
	auth.ConnectorID = "keystone"
	auth.Scopes = []string{"openid"} // no email, groups or profile scope
	auth.Claims.Extra = map[string]any{
		"domain_id": "d1", "email": "x@example.com", "groups": []any{"admins"},
		"name": "mallory", "custom": "v",
	}
	idToken, _, err := iss.SignIDToken(t.Context(), auth, "", "")
	require.NoError(t, err)
	got := decodePayload(t, idToken)
	require.Equal(t, "d1", got["domain_id"])
	for _, k := range []string{"email", "groups", "name", "custom"} {
		require.NotContains(t, got, k)
	}
}

// A UPN template cannot be used to smuggle the Keystone token to a client that
// has not opted into openstack_token.
func TestSignTokenUPNCannotCarryToken(t *testing.T) {
	iss, _ := newTestIssuer(t)
	iss.KeystoneClaims = &KeystoneClaimsConfig{ConnectorID: "keystone", Clients: map[string]KeystoneClientClaims{
		"client-1": {UPN: "{openstack_token}", EmailFromUPN: true},
	}}
	auth := testAuthorization()
	auth.ConnectorID = "keystone"
	auth.Claims.Extra = map[string]any{ClaimOpenStackToken: "ks-secret", "domain_id": "d1"}
	idToken, _, err := iss.SignIDToken(t.Context(), auth, "", "")
	require.NoError(t, err)
	require.NotContains(t, string(must(decodePayloadRaw(idToken))), "ks-secret")
}

func decodePayloadRaw(jwt string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(strings.Split(jwt, ".")[1])
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}
