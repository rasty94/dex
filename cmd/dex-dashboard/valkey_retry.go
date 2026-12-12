package main

import (
	"context"
	"log/slog"
	"time"

	dexvalkey "github.com/dexidp/dex/pkg/valkey"
)

// Valkey gets the same minute dex gets in newAuthenticatorWithRetry before the
// panel gives up on it.
const (
	valkeyAttempts = 12
	valkeyWait     = 5 * time.Second
)

// valkeyRetry holds the dial and the sleep so tests can swap in instant fakes.
type valkeyRetry struct {
	open     func(context.Context, dexvalkey.Config) (*dexvalkey.Client, error)
	sleep    func(context.Context, time.Duration) error
	attempts int
	wait     time.Duration
}

// newValkeyWithRetry is dexvalkey.New with a startup retry. It returns (nil, nil)
// when no shared store is configured, and fails at once on a configuration that
// cannot succeed by waiting.
func newValkeyWithRetry(ctx context.Context, cfg dexvalkey.Config, logger *slog.Logger) (*dexvalkey.Client, error) {
	return valkeyRetry{
		open:     dexvalkey.New,
		sleep:    sleepCtx,
		attempts: valkeyAttempts,
		wait:     valkeyWait,
	}.run(ctx, cfg, logger)
}

// run validates the config before any dial, so invalid settings fail at once.
// Everything New reports after that (the TLS files, the dial, the ping) is
// retried: separating a bad certificate file from an unreachable server would
// mean duplicating New's TLS setup.
func (r valkeyRetry) run(ctx context.Context, cfg dexvalkey.Config, logger *slog.Logger) (*dexvalkey.Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	var lastErr error
	for attempt := 1; attempt <= r.attempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		// New uses the context only for its first ping, so bounding each attempt
		// keeps an address that drops packets from stalling startup on the OS
		// dial timeout.
		actx, cancel := context.WithTimeout(ctx, r.wait)
		vk, err := r.open(actx, cfg)
		cancel()
		if err == nil {
			return vk, nil
		}
		lastErr = err
		logger.Warn("waiting for valkey", "addresses", cfg.Addresses, "attempt", attempt, "of", r.attempts, "err", err)
		if attempt < r.attempts {
			if serr := r.sleep(ctx, r.wait); serr != nil {
				return nil, serr
			}
		}
	}
	return nil, lastErr
}

// sleepCtx waits for d, or returns early with the context's error.
func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
