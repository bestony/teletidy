package logstore_test

import (
	"bytes"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"teletidy/internal/logstore"
)

func TestStoreSessionsRetentionAndRead(t *testing.T) {
	dir := t.TempDir()
	base := time.Date(2026, 12, 16, 10, 0, 0, 0, time.Local)

	var stores []*logstore.Store
	for i := 0; i < 4; i++ {
		ts := base.Add(time.Duration(i) * time.Minute)
		st, err := logstore.Open(logstore.Options{
			Dir:         dir,
			MaxSessions: 3,
			Level:       slog.LevelDebug,
			Now:         func() time.Time { return ts },
		})
		if err != nil {
			t.Fatalf("open store %d: %v", i, err)
		}
		st.Logger().Info("run_marker", "run_index", i)
		if i < 3 {
			if err := st.Close(); err != nil {
				t.Fatalf("close store %d: %v", i, err)
			}
		}
		stores = append(stores, st)
	}
	latest := stores[len(stores)-1]
	defer latest.Close()

	sessions, err := latest.ListSessions()
	if err != nil {
		t.Fatalf("list sessions: %v", err)
	}
	if len(sessions) != 3 {
		t.Fatalf("expected 3 retained sessions, got %d", len(sessions))
	}
	if !sessions[0].Current {
		t.Fatalf("expected first session to be current, got %+v", sessions[0])
	}
	if sessions[1].Current || sessions[2].Current {
		t.Fatalf("expected older sessions not to be marked current")
	}

	curContent, err := latest.ReadSession(sessions[0].ID)
	if err != nil {
		t.Fatalf("read current session: %v", err)
	}
	if !strings.Contains(curContent, "run_index=3") {
		t.Fatalf("expected current run content to contain run_index=3, got %q", curContent)
	}

	prevContent, err := latest.ReadSession(sessions[1].ID)
	if err != nil {
		t.Fatalf("read previous session: %v", err)
	}
	if !strings.Contains(prevContent, "run_index=2") {
		t.Fatalf("expected previous run content to contain run_index=2, got %q", prevContent)
	}

	if _, err := latest.ReadSession("../secret.log"); err == nil {
		t.Fatalf("expected path traversal session id to fail")
	}
}

func TestStoreRedactionMirrorAndSubscribe(t *testing.T) {
	dir := t.TempDir()
	var mirror bytes.Buffer

	st, err := logstore.Open(logstore.Options{
		Dir:    dir,
		Mirror: &mirror,
		Level:  slog.LevelDebug,
	})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	var notified atomic.Int32
	unsub := st.Subscribe(func() {
		notified.Add(1)
	})

	st.Logger().Info("auth_attempt",
		"api_hash", "super-secret-hash",
		"phone", "+15551234567",
		"password", "my-2fa-pass",
		"authorization", "Bearer xyz",
		"safe_field", "visible",
	)

	if notified.Load() == 0 {
		t.Fatalf("expected subscriber to be notified on write")
	}
	unsub()

	content, err := st.ReadSession(st.CurrentSessionID())
	if err != nil {
		t.Fatalf("read session: %v", err)
	}

	for _, forbidden := range []string{"super-secret-hash", "+15551234567", "my-2fa-pass", "Bearer xyz"} {
		if strings.Contains(content, forbidden) {
			t.Fatalf("sensitive value %q leaked into log file: %s", forbidden, content)
		}
		if strings.Contains(mirror.String(), forbidden) {
			t.Fatalf("sensitive value %q leaked into mirror output: %s", forbidden, mirror.String())
		}
	}
	if !strings.Contains(content, "safe_field=visible") {
		t.Fatalf("expected safe_field=visible in log content, got %s", content)
	}
	if !strings.Contains(content, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] placeholder in log content, got %s", content)
	}
}

func TestStoreRedactsRegisteredSecretsInsideArbitraryFields(t *testing.T) {
	dir := t.TempDir()
	var mirror bytes.Buffer

	const secretHash = "0123456789abcdef9876543210fedcba"
	logstore.RegisterRedactedSecret(secretHash)

	st, err := logstore.Open(logstore.Options{
		Dir:    dir,
		Mirror: &mirror,
		Level:  slog.LevelDebug,
	})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	st.Logger().Error("telegram_connect_failed",
		"reason", "rpc error with leaked hash "+secretHash+" inside message",
		"apihash", "another-secret",
	)

	content, err := st.ReadSession(st.CurrentSessionID())
	if err != nil {
		t.Fatalf("read session: %v", err)
	}
	for _, forbidden := range []string{secretHash, "another-secret"} {
		if strings.Contains(content, forbidden) {
			t.Fatalf("secret %q leaked into log content: %s", forbidden, content)
		}
		if strings.Contains(mirror.String(), forbidden) {
			t.Fatalf("secret %q leaked into mirror output: %s", forbidden, mirror.String())
		}
	}
	if !strings.Contains(content, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] in log content, got %s", content)
	}
}
