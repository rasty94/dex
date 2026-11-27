package main

import (
	"context"
	"crypto/tls"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewLogger(t *testing.T) {
	t.Run("JSON", func(t *testing.T) {
		logger, err := newLogger(slog.LevelInfo, "json", nil)
		require.NoError(t, err)
		require.NotEqual(t, (*slog.Logger)(nil), logger)
	})

	t.Run("Text", func(t *testing.T) {
		logger, err := newLogger(slog.LevelError, "text", nil)
		require.NoError(t, err)
		require.NotEqual(t, (*slog.Logger)(nil), logger)
	})

	t.Run("Unknown", func(t *testing.T) {
		logger, err := newLogger(slog.LevelError, "gofmt", nil)
		require.Error(t, err)
		require.Equal(t, "log format is not one of the supported values (json, text): gofmt", err.Error())
		require.Equal(t, (*slog.Logger)(nil), logger)
	})
}

func TestApplyConfigOverridesValkeyKeyPrefix(t *testing.T) {
	t.Run("defaults when empty", func(t *testing.T) {
		var c Config
		applyConfigOverrides(serveOptions{}, &c)
		require.Equal(t, "dex:", c.Valkey.KeyPrefix)
	})

	t.Run("leaves an explicit prefix alone", func(t *testing.T) {
		c := Config{}
		c.Valkey.KeyPrefix = "custom:"
		applyConfigOverrides(serveOptions{}, &c)
		require.Equal(t, "custom:", c.Valkey.KeyPrefix)
	})
}

func TestApplyWebTLSPreferences(t *testing.T) {
	defaultCiphers := []uint16{tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256}

	t.Run("configured", func(t *testing.T) {
		cfg := &tls.Config{CipherSuites: defaultCiphers}
		err := applyWebTLSPreferences(cfg, Web{
			TLSCiphers:          []string{"TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384"},
			TLSCurvePreferences: []string{"X25519"},
		})
		require.NoError(t, err)
		assert.Equal(t, []uint16{tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384}, cfg.CipherSuites)
		assert.Equal(t, []tls.CurveID{tls.X25519}, cfg.CurvePreferences)
	})

	t.Run("not configured", func(t *testing.T) {
		cfg := &tls.Config{CipherSuites: defaultCiphers}
		require.NoError(t, applyWebTLSPreferences(cfg, Web{}))
		assert.Equal(t, defaultCiphers, cfg.CipherSuites)
		assert.Nil(t, cfg.CurvePreferences)
	})

	t.Run("invalid", func(t *testing.T) {
		cfg := &tls.Config{}
		err := applyWebTLSPreferences(cfg, Web{TLSCiphers: []string{"TLS_FAKE_CIPHER"}})
		assert.ErrorContains(t, err, `invalid TLS cipher suites: unsupported cipher suite "TLS_FAKE_CIPHER"`)
	})
}

func TestParseCurvePreferences(t *testing.T) {
	tests := []struct {
		name        string
		input       []string
		want        []tls.CurveID
		wantErr     bool
		errContains string
	}{
		{
			name:    "empty",
			input:   nil,
			want:    nil,
			wantErr: false,
		},
		{
			name:  "single valid curve",
			input: []string{"X25519"},
			want:  []tls.CurveID{tls.X25519},
		},
		{
			name:  "multiple valid curves",
			input: []string{"X25519", "CurveP256", "CurveP384", "CurveP521"},
			want: []tls.CurveID{
				tls.X25519,
				tls.CurveP256,
				tls.CurveP384,
				tls.CurveP521,
			},
		},
		{
			name:        "unknown curve",
			input:       []string{"X25519", "UnknownCurve"},
			want:        nil,
			wantErr:     true,
			errContains: `unknown curve: "UnknownCurve"`,
		},
		{
			name:        "unknown curve as first entry",
			input:       []string{"UnknownCurve"},
			want:        nil,
			wantErr:     true,
			errContains: `unknown curve: "UnknownCurve"`,
		},
		{
			name:        "unknown curve after valid curves",
			input:       []string{"CurveP256", "UnknownCurve", "CurveP384"},
			want:        nil,
			wantErr:     true,
			errContains: `unknown curve: "UnknownCurve"`,
		},
		{
			name:  "duplicate curves",
			input: []string{"CurveP256", "CurveP256", "X25519"},
			want: []tls.CurveID{
				tls.CurveP256,
				tls.CurveP256,
				tls.X25519,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCurvePreferences(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				assert.Contains(t, err.Error(), tt.errContains)
				if got != nil {
					t.Errorf("got curves = %v, want nil", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseCipherSuites(t *testing.T) {
	tests := []struct {
		name        string
		input       []string
		wantErr     bool
		errContains string
		validate    func(t *testing.T, got []uint16)
	}{
		{
			name:    "empty input",
			input:   []string{},
			wantErr: false,
			validate: func(t *testing.T, got []uint16) {
				assert.Empty(t, got)
			},
		},
		{
			name:    "single valid cipher",
			input:   []string{"TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256"},
			wantErr: false,
			validate: func(t *testing.T, got []uint16) {
				require.Len(t, got, 1)
				assert.Equal(t, tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256, got[0])
			},
		},
		{
			name: "multiple valid ciphers",
			input: []string{
				"TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256",
				"TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384",
			},
			wantErr: false,
			validate: func(t *testing.T, got []uint16) {
				require.Len(t, got, 2)
				assert.Equal(t, tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256, got[0])
				assert.Equal(t, tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384, got[1])
			},
		},
		{
			name:    "insecure cipher",
			input:   []string{"TLS_RSA_WITH_3DES_EDE_CBC_SHA"},
			wantErr: false,
			validate: func(t *testing.T, got []uint16) {
				require.Len(t, got, 1)
				assert.Equal(t, tls.TLS_RSA_WITH_3DES_EDE_CBC_SHA, got[0])
			},
		},
		{
			name:        "unsupported cipher",
			input:       []string{"TLS_FAKE_CIPHER"},
			wantErr:     true,
			errContains: `unsupported cipher suite "TLS_FAKE_CIPHER"`,
		},
		{
			name: "TLS 1.3 cipher",
			input: []string{
				"TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256",
				"TLS_AES_256_GCM_SHA384",
			},
			wantErr:     true,
			errContains: `cipher suite "TLS_AES_256_GCM_SHA384" is TLS 1.3 only`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCipherSuites(tt.input)
			if tt.wantErr {
				require.Error(t, err)
				assert.True(t, strings.Contains(err.Error(), tt.errContains))
				assert.Nil(t, got)
				return
			}
			require.NoError(t, err)
			tt.validate(t, got)
		})
	}
}

// Under the Docker entrypoint the config file dex was started with is a
// snapshot rendered once by gomplate. A reload has to render the template
// again, or edits to the mounted config are never seen.
func TestReadConfigForReload(t *testing.T) {
	dir := t.TempDir()
	snapshot := filepath.Join(dir, "rendered.yaml")
	require.NoError(t, os.WriteFile(snapshot, []byte("from: snapshot\n"), 0o600))
	template := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(template, []byte("from: template\n"), 0o600))

	// A stand-in for gomplate: prints the file after -f, tagged so the test can
	// tell it was rendered, and fails on a missing file like the real one.
	bin := t.TempDir()
	fake := "#!/bin/sh\n[ \"$1\" = -f ] || exit 2\ncat \"$2\" || exit 1\necho rendered: true\n"
	require.NoError(t, os.WriteFile(filepath.Join(bin, "gomplate"), []byte(fake), 0o700))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	t.Run("no template reads the file", func(t *testing.T) {
		t.Setenv(configTemplateEnv, "")
		got, err := readConfigForReload(context.Background(), snapshot)
		require.NoError(t, err)
		assert.Equal(t, "from: snapshot\n", string(got))
	})

	t.Run("template is rendered again", func(t *testing.T) {
		t.Setenv(configTemplateEnv, template)
		got, err := readConfigForReload(context.Background(), snapshot)
		require.NoError(t, err)
		assert.Equal(t, "from: template\nrendered: true\n", string(got))
	})

	t.Run("render failure is an error", func(t *testing.T) {
		t.Setenv(configTemplateEnv, filepath.Join(dir, "missing.yaml"))
		_, err := readConfigForReload(context.Background(), snapshot)
		require.Error(t, err)
	})
}
