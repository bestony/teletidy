package app_test

import (
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"teletidy/internal/app"
	"teletidy/internal/logstore"
)

func TestLogsViewCurrentPreviousFilterAndCopy(t *testing.T) {
	dir := t.TempDir()
	tPrev := time.Date(2026, 12, 15, 20, 0, 0, 0, time.Local)
	tCurr := time.Date(2026, 12, 16, 22, 0, 0, 0, time.Local)

	prevStore, err := logstore.Open(logstore.Options{
		Dir:   dir,
		Level: slog.LevelDebug,
		Now:   func() time.Time { return tPrev },
	})
	if err != nil {
		t.Fatalf("open prev store: %v", err)
	}
	prevStore.Logger().Warn("previous_run_failure", "reason", "channel is private")
	if err := prevStore.Close(); err != nil {
		t.Fatalf("close prev store: %v", err)
	}

	currStore, err := logstore.Open(logstore.Options{
		Dir:   dir,
		Level: slog.LevelDebug,
		Now:   func() time.Time { return tCurr },
	})
	if err != nil {
		t.Fatalf("open curr store: %v", err)
	}
	defer currStore.Close()

	currStore.Logger().Info("app_started", "version", "0.1.0")
	currStore.Logger().Error("cleanup_item_failed", "action", "leave_channel", "reason", "CHANNEL_PRIVATE")

	tt := ui.NewTester(app.LogsView(currStore), 780, 540)

	// Current run logs are visible on open.
	if !tt.HasText("app_started") || !tt.HasText("cleanup_item_failed") {
		t.Fatalf("expected current run logs; texts=%q", tt.Texts())
	}

	// Copy current run logs to clipboard.
	if err := tt.Click("Copy"); err != nil {
		t.Fatalf("click Copy: %v", err)
	}
	if !strings.Contains(tt.Clipboard(), "cleanup_item_failed") || !strings.Contains(tt.Clipboard(), "CHANNEL_PRIVATE") {
		t.Fatalf("expected copied clipboard to contain failure log, got %q", tt.Clipboard())
	}
	if !tt.HasText("Copied!") {
		t.Fatalf("expected Copied! feedback; texts=%q", tt.Texts())
	}

	// Advance clock past 2s feedback timeout.
	tt.Advance(2100 * time.Millisecond)
	if tt.HasText("Copied!") {
		t.Fatalf("expected Copied! feedback to clear after timeout")
	}

	// Toggle Warnings & Errors only: INFO line should be filtered out.
	if err := tt.Click("Warnings & Errors only"); err != nil {
		t.Fatalf("toggle Warnings & Errors only: %v", err)
	}
	if tt.HasText("app_started") {
		t.Fatalf("expected INFO log to be filtered out when errors-only is enabled")
	}
	if !tt.HasText("cleanup_item_failed") {
		t.Fatalf("expected ERROR log to remain visible")
	}

	// Live update: writing a new ERROR to current store appears in view.
	currStore.Logger().Error("live_leave_failed", "reason", "USER_NOT_PARTICIPANT")
	waitForText(t, tt, "live_leave_failed")

	// Switch to previous run via Run selector.
	if err := tt.Click("Current Run (2026-12-16 22:00:00)"); err != nil {
		t.Fatalf("open run selector: %v", err)
	}
	if err := tt.Click("2026-12-15 20:00:00"); err != nil {
		t.Fatalf("select previous run: %v", err)
	}
	if !tt.HasText("previous_run_failure") {
		t.Fatalf("expected previous run log to be displayed; texts=%q", tt.Texts())
	}

	// Copy previous run log.
	tt.SetClipboard("")
	if err := tt.Click("Copy"); err != nil {
		t.Fatalf("click Copy on previous run: %v", err)
	}
	if !strings.Contains(tt.Clipboard(), "previous_run_failure") {
		t.Fatalf("expected clipboard to contain previous run log, got %q", tt.Clipboard())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}
