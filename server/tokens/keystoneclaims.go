package tokens

import (
	"errors"
	"fmt"
	"strings"
)

// KeystoneClaimsConfig decides which of the extra claims a connector contributes
// (see connector.Identity.Extra) reach each client's tokens. Every client of
// ConnectorID gets the common ones; the UPN, the email override and the
// Keystone token are opt-in per client.
type KeystoneClaimsConfig struct {
	ConnectorID string                          `json:"connectorID"`
	Clients     map[string]KeystoneClientClaims `json:"clients"`
}

// KeystoneClientClaims is the per-client part of KeystoneClaimsConfig.
type KeystoneClientClaims struct {
	// UPN is a template over the extra claims, e.g. "{keystone_user_id}@{domain_id}".
	UPN string `json:"upn"`
	// EmailFromUPN puts the UPN in the email claim when there is one.
	EmailFromUPN bool `json:"emailFromUPN"`
	// OpenStackToken emits the user's Keystone token as openstack_token.
	OpenStackToken bool `json:"openstackToken"`
}

// Validate reports configuration that cannot work.
func (c *KeystoneClaimsConfig) Validate() error {
	if c.ConnectorID == "" {
		return errors.New("keystoneClaims: connectorID is required")
	}
	for id, cc := range c.Clients {
		if cc.EmailFromUPN && cc.UPN == "" {
			return fmt.Errorf("keystoneClaims: client %q sets emailFromUPN without upn", id)
		}
		if _, ok := templateKeys(cc.UPN); !ok {
			return fmt.Errorf("keystoneClaims: client %q has a malformed upn template", id)
		}
	}
	return nil
}

// keystoneClaimNames are the extra claims every client of the connector gets.
// Anything else a connector puts in Extra is never emitted.
var keystoneClaimNames = []string{"keystone_user_id", "domain_id", "domain_name", "roles"}

// extraClaims returns the claims to add to a token for clientID and, if not
// empty, the value that replaces the email claim. A nil config adds nothing.
func (c *KeystoneClaimsConfig) extraClaims(clientID, connectorID string, extra map[string]any) (map[string]any, string) {
	if c == nil || connectorID != c.ConnectorID || len(extra) == 0 {
		return nil, ""
	}
	cc := c.Clients[clientID]
	out := make(map[string]any, len(keystoneClaimNames)+2)
	for _, k := range keystoneClaimNames {
		if v, ok := extra[k]; ok {
			out[k] = v
		}
	}
	// Rendered before the token is added, so no template can leak it.
	upn, ok := "", false
	if cc.UPN != "" {
		upn, ok = renderTemplate(cc.UPN, out)
	}
	if v, has := extra[ClaimOpenStackToken]; has && cc.OpenStackToken {
		out[ClaimOpenStackToken] = v
	}
	if !ok {
		return out, ""
	}
	out["upn"] = upn
	if cc.EmailFromUPN {
		return out, upn
	}
	return out, ""
}

// templateKeys lists the {key} placeholders of tmpl, or false if a brace is
// unbalanced or a placeholder is empty.
func templateKeys(tmpl string) ([]string, bool) {
	var keys []string
	for rest := tmpl; rest != ""; {
		open, closing := strings.IndexByte(rest, '{'), strings.IndexByte(rest, '}')
		switch {
		case open < 0 && closing < 0:
			return keys, true
		case open < 0 || (closing >= 0 && closing < open):
			return nil, false
		}
		end := strings.IndexByte(rest[open:], '}')
		if end <= 1 || strings.ContainsRune(rest[open+1:open+end], '{') {
			return nil, false
		}
		keys = append(keys, rest[open+1:open+end])
		rest = rest[open+end+1:]
	}
	return keys, true
}

// renderTemplate fills tmpl from extra. It fails when a placeholder has no
// value, so a half-built UPN is never issued.
func renderTemplate(tmpl string, extra map[string]any) (string, bool) {
	keys, ok := templateKeys(tmpl)
	if !ok {
		return "", false
	}
	pairs := make([]string, 0, 2*len(keys))
	for _, k := range keys {
		v, ok := extra[k]
		s := fmt.Sprint(v)
		if !ok || v == nil || s == "" {
			return "", false
		}
		pairs = append(pairs, "{"+k+"}", s)
	}
	return strings.NewReplacer(pairs...).Replace(tmpl), true
}
