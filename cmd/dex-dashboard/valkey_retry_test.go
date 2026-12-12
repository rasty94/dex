package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	dexvalkey "github.com/dexidp/dex/pkg/valkey"
)

// fakeValkey fails the first failures dials with errDial, then returns a client.
type fakeValkey struct {
	failures int
	calls    int
	sleeps   int
	client   *dexvalkey.Client
}

var errDial = errors.New("dial tcp 10.0.0.1:6379: connection refused")

func (f *fakeValkey) open(context.Context, dexvalkey.Config) (*dexvalkey.Client, error) {
	f.calls++
	if f.calls <= f.failures {
		return nil, errDial
	}
	return f.client, nil
}

func (f *fakeValkey) sleep(ctx context.Context, d time.Duration) error {
	f.sleeps++
	return sleepCtx(ctx, d)
}

func (f *fakeValkey) retry(attempts int) valkeyRetry {
	return valkeyRetry{open: f.open, sleep: f.sleep, attempts: attempts, wait: time.Nanosecond}
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

var configured = dexvalkey.Config{Addresses: []string{"10.0.0.1:6379"}}

func TestValkeyRetrySucceedsAfterTwoFailures(t *testing.T) {
	want := &dexvalkey.Client{}
	f := &fakeValkey{failures: 2, client: want}

	got, err := f.retry(5).run(context.Background(), configured, discardLogger())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != want {
		t.Fatalf("got client %p, want %p", got, want)
	}
	if f.calls != 3 {
		t.Fatalf("dial calls = %d, want 3", f.calls)
	}
	if f.sleeps != 2 {
		t.Fatalf("sleeps = %d, want 2 (no sleep after the success)", f.sleeps)
	}
}

func TestValkeyRetryGivesUpWithLastError(t *testing.T) {
	f := &fakeValkey{failures: 1 << 30}

	got, err := f.retry(4).run(context.Background(), configured, discardLogger())
	if !errors.Is(err, errDial) {
		t.Fatalf("err = %v, want errDial", err)
	}
	if got != nil {
		t.Fatalf("client = %v, want nil on failure", got)
	}
	if f.calls != 4 {
		t.Fatalf("dial calls = %d, want 4", f.calls)
	}
	if f.sleeps != 3 {
		t.Fatalf("sleeps = %d, want 3", f.sleeps)
	}
}

func TestValkeyRetryNotConfiguredPassesThrough(t *testing.T) {
	// dexvalkey.New returns (nil, nil) for empty addresses; that is not a failure.
	f := &fakeValkey{failures: 0, client: nil}

	got, err := f.retry(12).run(context.Background(), dexvalkey.Config{}, discardLogger())
	if err != nil || got != nil {
		t.Fatalf("got (%v, %v), want (nil, nil)", got, err)
	}
	if f.calls != 1 {
		t.Fatalf("dial calls = %d, want 1", f.calls)
	}
	if f.sleeps != 0 {
		t.Fatalf("sleeps = %d, want 0", f.sleeps)
	}
}

func TestValkeyRetryInvalidConfigFailsWithoutDialing(t *testing.T) {
	// Sentinel mode without a master set can never connect, so no attempt is spent on it.
	bad := dexvalkey.Config{Mode: dexvalkey.ModeSentinel, Addresses: []string{"10.0.0.1:26379"}}
	f := &fakeValkey{failures: 1 << 30}

	_, err := f.retry(12).run(context.Background(), bad, discardLogger())
	if err == nil {
		t.Fatal("want a validation error")
	}
	if f.calls != 0 {
		t.Fatalf("dial calls = %d, want 0", f.calls)
	}
}

func TestValkeyRetryStopsWhenContextIsCanceled(t *testing.T) {
	f := &fakeValkey{failures: 1 << 30}
	ctx, cancel := context.WithCancel(context.Background())
	// Cancel during the first wait: the next attempt must never happen.
	r := f.retry(12)
	r.sleep = func(ctx context.Context, d time.Duration) error {
		f.sleeps++
		cancel()
		return sleepCtx(ctx, d)
	}

	_, err := r.run(ctx, configured, discardLogger())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if f.calls != 1 {
		t.Fatalf("dial calls = %d, want 1", f.calls)
	}
}

// TestValkeyRetryRealDialUnreachable runs the real dexvalkey.New against a port
// nothing listens on. It proves the unreachable error comes back as a plain
// error that is retried, not as a validation error that fails at once.
func TestValkeyRetryRealDialUnreachable(t *testing.T) {
	calls := 0
	r := valkeyRetry{
		open: func(ctx context.Context, cfg dexvalkey.Config) (*dexvalkey.Client, error) {
			calls++
			return dexvalkey.New(ctx, cfg)
		},
		sleep:    func(context.Context, time.Duration) error { return nil },
		attempts: 3,
		wait:     0,
	}
	cfg := dexvalkey.Config{Addresses: []string{"127.0.0.1:1"}}

	got, err := r.run(context.Background(), cfg, discardLogger())
	if err == nil {
		t.Fatal("want an error from an unreachable valkey")
	}
	if got != nil {
		t.Fatalf("client = %v, want nil", got)
	}
	if calls != 3 {
		t.Fatalf("dial calls = %d, want 3 (unreachable must be retried)", calls)
	}
}

// An address that drops packets never refuses the dial; each attempt must still
// end within the wait instead of blocking on the OS dial timeout.
func TestValkeyRetryBoundsEachAttempt(t *testing.T) {
	calls := 0
	r := valkeyRetry{
		open: func(ctx context.Context, _ dexvalkey.Config) (*dexvalkey.Client, error) {
			calls++
			<-ctx.Done() // a black-holed dial: only the context ends it
			return nil, ctx.Err()
		},
		sleep:    func(context.Context, time.Duration) error { return nil },
		attempts: 2,
		wait:     20 * time.Millisecond,
	}
	cfg := dexvalkey.Config{Addresses: []string{"10.255.255.1:6379"}}

	done := make(chan error, 1)
	go func() {
		_, err := r.run(context.Background(), cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
		done <- err
	}()
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("err = %v, want a per-attempt deadline", err)
		}
		if calls != 2 {
			t.Errorf("attempts = %d, want 2", calls)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("an attempt was not bounded: the retry blocked")
	}
}
