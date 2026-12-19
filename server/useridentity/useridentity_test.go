package useridentity

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/dexidp/dex/connector"
	"github.com/dexidp/dex/server/tokens"
	"github.com/dexidp/dex/storage/memory"
)

func TestRecordLoginDropsOpenStackToken(t *testing.T) {
	ctx := t.Context()
	logger := slog.New(slog.DiscardHandler)
	s := memory.New(logger)
	ident := connector.Identity{UserID: "u1", Extra: map[string]any{tokens.ClaimOpenStackToken: "ks", "domain_id": "d1"}}

	// First login creates the row, the second updates it: both must drop the token.
	for range 2 {
		require.NoError(t, RecordLogin(ctx, s, logger, time.Now, ident, "keystone"))
		ui, err := s.GetUserIdentity(ctx, "u1", "keystone")
		require.NoError(t, err)
		require.Equal(t, map[string]any{"domain_id": "d1"}, ui.Claims.Extra)
	}
	require.Equal(t, "ks", ident.Extra[tokens.ClaimOpenStackToken], "the caller's identity is left untouched")
}
