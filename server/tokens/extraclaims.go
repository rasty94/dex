package tokens

import (
	"maps"

	"github.com/dexidp/dex/storage"
)

// ClaimOpenStackToken carries the user's Keystone token. It is issued only at
// login and is never stored in long-lived rows (refresh tokens, user identities).
const ClaimOpenStackToken = "openstack_token"

// PersistentClaims returns claims as they may be stored for the long term: a
// copy without the transient extra claims. The input is not modified.
func PersistentClaims(claims storage.Claims) storage.Claims {
	if _, ok := claims.Extra[ClaimOpenStackToken]; !ok {
		return claims
	}
	claims.Extra = maps.Clone(claims.Extra)
	delete(claims.Extra, ClaimOpenStackToken)
	return claims
}
