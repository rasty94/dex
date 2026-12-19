package keystone

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/dexidp/dex/connector"
)

// These tests run against a real Keystone, the one in Ejemplos/keystone, and
// are skipped unless DEX_KEYSTONE_URL points at it. The users, groups and TOTP
// secret below are the ones that example seeds. The mocks in keystone_test.go
// cannot tell whether Keystone's default policies let the connector read what
// it needs; only a real Keystone can.
func openRealKeystone(t *testing.T) *conn {
	t.Helper()
	host := os.Getenv("DEX_KEYSTONE_URL")
	if host == "" {
		t.Skip("DEX_KEYSTONE_URL not set; start Ejemplos/keystone to run these")
	}
	user := envOr("DEX_KEYSTONE_ADMIN_USER", "dex-service")
	pass := envOr("DEX_KEYSTONE_ADMIN_PASS", "dex-pass")
	cfg := Config{Host: host, Domain: "default", AdminUsername: user, AdminPassword: pass}
	c, err := cfg.Open("keystone", slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	return c.(*conn)
}

func envOr(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

// totpNow computes the current RFC 6238 code (SHA-1, 6 digits, 30 s step),
// the defaults Keystone uses.
func totpNow(t *testing.T, secret string) string {
	t.Helper()
	key, err := base32.StdEncoding.DecodeString(secret)
	if err != nil {
		t.Fatal(err)
	}
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(time.Now().Unix()/30))
	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	code := binary.BigEndian.Uint32(sum[off:off+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", code%1000000)
}

func TestRealKeystoneLogin(t *testing.T) {
	c := openRealKeystone(t)
	ctx := context.Background()

	id, ok, err := c.Login(ctx, connector.Scopes{Groups: true}, "ana", "ana-pass")
	if err != nil || !ok {
		t.Fatalf("login: ok=%v err=%v", ok, err)
	}
	if id.Email != "ana@example.com" {
		t.Errorf("email = %q", id.Email)
	}
	slices.Sort(id.Groups)
	if !slices.Equal(id.Groups, []string{"admins", "developers"}) {
		t.Errorf("groups = %v", id.Groups)
	}

	_, ok, err = c.Login(ctx, connector.Scopes{}, "ana", "wrong")
	if err != nil || ok {
		t.Errorf("wrong password: ok=%v err=%v, want rejected without error", ok, err)
	}
}

func TestRealKeystoneTOTP(t *testing.T) {
	c := openRealKeystone(t)
	ctx := context.Background()

	_, ok, err := c.Login(ctx, connector.Scopes{}, "totp", "totp-pass")
	var need ErrTOTPRequired
	if ok || !errors.As(err, &need) || need.Receipt == "" {
		t.Fatalf("password step: ok=%v err=%v, want ErrTOTPRequired with a receipt", ok, err)
	}

	ctx = context.WithValue(ctx, ReceiptContextKey, need.Receipt)
	ctx = context.WithValue(ctx, TOTPContextKey, totpNow(t, envOr("DEX_KEYSTONE_TOTP_SECRET", "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP")))
	id, ok, err := c.Login(ctx, connector.Scopes{}, "totp", "")
	if err != nil || !ok {
		t.Fatalf("totp step: ok=%v err=%v", ok, err)
	}
	if id.Email != "totp@example.com" {
		t.Errorf("email = %q", id.Email)
	}
}

// Refresh is the one path that reads the user with the service account's token
// instead of the user's own, so it is the one that depends on that account's
// roles and on the scope of the token it asks for.
func TestRealKeystoneRefresh(t *testing.T) {
	c := openRealKeystone(t)
	ctx := context.Background()

	id, ok, err := c.Login(ctx, connector.Scopes{Groups: true}, "ana", "ana-pass")
	if err != nil || !ok {
		t.Fatalf("login: ok=%v err=%v", ok, err)
	}
	got, err := c.Refresh(ctx, connector.Scopes{Groups: true}, id)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	slices.Sort(got.Groups)
	if !slices.Equal(got.Groups, []string{"admins", "developers"}) {
		t.Errorf("refreshed groups = %v", got.Groups)
	}
}

func TestRealKeystoneTokenIdentity(t *testing.T) {
	c := openRealKeystone(t)
	ctx := context.Background()

	var token string
	ctx = context.WithValue(ctx, IssuedTokenContextKey, &token)
	if _, ok, err := c.Login(ctx, connector.Scopes{}, "ana", "ana-pass"); err != nil || !ok {
		t.Fatalf("login: ok=%v err=%v", ok, err)
	}
	id, err := c.TokenIdentity(context.Background(), "urn:ietf:params:oauth:token-type:access_token", token)
	if err != nil {
		t.Fatalf("token identity: %v", err)
	}
	if id.Email != "ana@example.com" {
		t.Errorf("email = %q", id.Email)
	}
}

// With fetchRoles, the roles reach groups at login too. The user's own token
// is refused role assignments by the default policy, so a lookup made with it
// fails silently and only the refresh, made with the admin token, had them.
func TestRealKeystoneFetchRolesGroups(t *testing.T) {
	c := openRealKeystone(t)
	c.fetchRoles = true
	ctx := context.Background()
	want := []string{"admins", "developers", "member@demo"}

	id, ok, err := c.Login(ctx, connector.Scopes{Groups: true}, "ana", "ana-pass")
	if err != nil || !ok {
		t.Fatalf("login: ok=%v err=%v", ok, err)
	}
	slices.Sort(id.Groups)
	if !slices.Equal(id.Groups, want) {
		t.Errorf("login groups = %v, want %v", id.Groups, want)
	}

	id, err = c.Refresh(ctx, connector.Scopes{Groups: true}, id)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(id.Groups)
	if !slices.Equal(id.Groups, want) {
		t.Errorf("refresh groups = %v, want %v", id.Groups, want)
	}
}
