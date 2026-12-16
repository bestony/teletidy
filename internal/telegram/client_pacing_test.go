package telegram

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gotd/td/tgerr"

	"teletidy/internal/cleaner"
)

func TestCallWithRetryAdaptivePacingPerOp(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	var slept []time.Duration

	svc := NewService(slog.New(slog.NewTextHandler(io.Discard, nil)))
	svc.nowFn = func() time.Time { return now }
	svc.sleepFn = func(_ context.Context, d time.Duration) error {
		slept = append(slept, d)
		now = now.Add(d)
		return nil
	}

	var notices []cleaner.WaitNotice
	ctx := cleaner.WithWaitObserver(context.Background(), func(n cleaner.WaitNotice) {
		notices = append(notices, n)
	})

	// 1) First call hits FLOOD_WAIT_5 once, then succeeds.
	calls := 0
	err := svc.callWithRetry(ctx, "messages.deleteChatUser", func() error {
		calls++
		if calls == 1 {
			return tgerr.New(420, "FLOOD_WAIT_5")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("first callWithRetry failed: %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected 2 attempts on first call, got %d", calls)
	}
	if len(notices) != 1 || !notices[0].FloodWait || notices[0].Op != "messages.deleteChatUser" {
		t.Fatalf("expected 1 FloodWait notice, got %+v", notices)
	}

	// 2) Immediate second call to the same op proactively paces (~5.3s) before sending.
	err = svc.callWithRetry(ctx, "messages.deleteChatUser", func() error {
		return nil
	})
	if err != nil {
		t.Fatalf("second callWithRetry failed: %v", err)
	}
	if len(notices) != 2 {
		t.Fatalf("expected 2 notices total, got %+v", notices)
	}
	if notices[1].FloodWait {
		t.Fatalf("expected proactive pacing notice (FloodWait=false), got %+v", notices[1])
	}
	if notices[1].Duration != 5*time.Second+adaptivePaceMargin {
		t.Fatalf("expected pacing wait %v, got %v", 5*time.Second+adaptivePaceMargin, notices[1].Duration)
	}

	// 3) A different op is NOT blocked by messages.deleteChatUser's pacing.
	beforeOther := len(slept)
	err = svc.callWithRetry(ctx, "channels.leaveChannel", func() error {
		return nil
	})
	if err != nil {
		t.Fatalf("other op failed: %v", err)
	}
	if len(slept) != beforeOther {
		t.Fatalf("expected unrelated op not to sleep, got %d extra sleeps", len(slept)-beforeOther)
	}

	// 4) After idle reset period, messages.deleteChatUser no longer sleeps.
	now = now.Add(adaptivePaceIdleReset + time.Second)
	beforeIdle := len(slept)
	err = svc.callWithRetry(ctx, "messages.deleteChatUser", func() error {
		return nil
	})
	if err != nil {
		t.Fatalf("post-idle call failed: %v", err)
	}
	if len(slept) != beforeIdle {
		t.Fatalf("expected pacing to reset after idle window, got %d extra sleeps", len(slept)-beforeIdle)
	}
}

func TestCallWithRetryBaselineRateLimitAndStrictFloodBlock(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	var slept []time.Duration

	svc := NewService(slog.New(slog.NewTextHandler(io.Discard, nil)))
	svc.nowFn = func() time.Time { return now }
	svc.sleepFn = func(_ context.Context, d time.Duration) error {
		slept = append(slept, d)
		now = now.Add(d)
		return nil
	}

	ctx := context.Background()

	// 1) First channels.leaveChannel call runs immediately; second call proactively waits 1s baseline.
	if err := svc.callWithRetry(ctx, "channels.leaveChannel", func() error { return nil }); err != nil {
		t.Fatalf("first leaveChannel failed: %v", err)
	}
	if len(slept) != 0 {
		t.Fatalf("expected no sleep on first call, got %v", slept)
	}
	if err := svc.callWithRetry(ctx, "channels.leaveChannel", func() error { return nil }); err != nil {
		t.Fatalf("second leaveChannel failed: %v", err)
	}
	if len(slept) != 1 || slept[0] != baseOpIntervals["channels.leaveChannel"] {
		t.Fatalf("expected 1s baseline wait, got %v", slept)
	}

	// 2) Long FLOOD_WAIT (> maxAutoFloodWait) returns error AND prevents subsequent calls from firing RPCs during the window.
	rpcCalls := 0
	err := svc.callWithRetry(ctx, "messages.deleteHistory", func() error {
		rpcCalls++
		return tgerr.New(420, "FLOOD_WAIT_120")
	})
	if err == nil {
		t.Fatal("expected FLOOD_WAIT_120 to return error")
	}
	if rpcCalls != 1 {
		t.Fatalf("expected 1 RPC attempt, got %d", rpcCalls)
	}

	// Immediate follow-up call to the same op must be blocked locally without calling fn().
	err = svc.callWithRetry(ctx, "messages.deleteHistory", func() error {
		rpcCalls++
		return nil
	})
	if err == nil {
		t.Fatal("expected follow-up call during active FLOOD_WAIT window to be blocked")
	}
	if wait, ok := tgerr.AsFloodWait(err); !ok || wait <= 60*time.Second {
		t.Fatalf("expected FLOOD_WAIT error with remaining window > 60s, got %v", err)
	}
	if rpcCalls != 1 {
		t.Fatalf("expected follow-up call not to hit Telegram RPC during active flood window, got %d calls", rpcCalls)
	}
}

func TestCallWithRetryConcurrencyLimitAndCancel(t *testing.T) {
	svc := NewService(slog.New(slog.NewTextHandler(io.Discard, nil)))
	svc.sleepFn = func(_ context.Context, _ time.Duration) error { return nil }

	var inFlight atomic.Int32
	var maxInFlight atomic.Int32
	gate := make(chan struct{})
	firstEntered := make(chan struct{})

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = svc.callWithRetry(context.Background(), "messages.getDialogs", func() error {
			cur := inFlight.Add(1)
			if cur > maxInFlight.Load() {
				maxInFlight.Store(cur)
			}
			close(firstEntered)
			<-gate
			inFlight.Add(-1)
			return nil
		})
	}()

	<-firstEntered

	// Second caller with canceled context must abort while waiting for the RPC slot.
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := svc.callWithRetry(cancelCtx, "contacts.getContacts", func() error {
		t.Error("canceled caller should not execute RPC")
		return nil
	}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	// Second caller with active context runs only after the first finishes.
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = svc.callWithRetry(context.Background(), "contacts.getContacts", func() error {
			cur := inFlight.Add(1)
			if cur > maxInFlight.Load() {
				maxInFlight.Store(cur)
			}
			inFlight.Add(-1)
			return nil
		})
	}()

	close(gate)
	wg.Wait()

	if maxInFlight.Load() != 1 {
		t.Fatalf("expected max concurrent RPCs to be 1, got %d", maxInFlight.Load())
	}
}
