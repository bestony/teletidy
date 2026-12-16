package cleaner_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"teletidy/internal/cleaner"
)

type failingExecutor struct {
	leaveChannelErr  error
	deleteContactErr error
}

func (f *failingExecutor) DeleteBotHistory(_ context.Context, _, _ int64) error { return nil }
func (f *failingExecutor) DeleteContactAndHistory(_ context.Context, _, _ int64) error {
	return f.deleteContactErr
}
func (f *failingExecutor) LeaveChannel(_ context.Context, _, _ int64) error {
	return f.leaveChannelErr
}
func (f *failingExecutor) LeaveLegacyChat(_ context.Context, _ int64) error { return nil }

func TestExecuteItemLogsFailureReasonForChannelAndContact(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	exec := &failingExecutor{
		leaveChannelErr: &cleaner.ActionError{
			Op:      "channels.leaveChannel",
			Reason:  "channel is private or user was banned/removed",
			RPCCode: 400,
			RPCType: "CHANNEL_PRIVATE",
			Err:     errors.New("rpcDoRequest: rpc error code 400: CHANNEL_PRIVATE"),
		},
		deleteContactErr: errors.New("network timeout"),
	}

	res := cleaner.NewCleanupResult()
	ok := cleaner.ExecuteItem(context.Background(), exec, cleaner.Item{
		ID:                999,
		AccessHash:        0,
		Category:          cleaner.CategoryRestricted,
		EntityKind:        cleaner.EntityChannel,
		Name:              "🚫 Banned Channel",
		RestrictionScopes: []string{"all"},
	}, &res, logger)
	if ok {
		t.Fatalf("expected channel leave to fail")
	}

	ok = cleaner.ExecuteItem(context.Background(), exec, cleaner.Item{
		ID:         555,
		AccessHash: 12345,
		Category:   cleaner.CategoryContact,
		EntityKind: cleaner.EntityUser,
		Name:       "Private Contact Name",
	}, &res, logger)
	if ok {
		t.Fatalf("expected contact delete to fail")
	}

	out := buf.String()
	for _, want := range []string{
		"msg=cleanup_item_failed",
		"action=leave_channel",
		"category=restricted",
		"item_id=999",
		"has_access_hash=false",
		"restriction_scopes=all",
		"rpc_op=channels.leaveChannel",
		"rpc_code=400",
		"rpc_type=CHANNEL_PRIVATE",
		`reason="channel is private or user was banned/removed"`,
		"action=delete_contact_and_history",
		"item_id=555",
		`reason="network timeout"`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected log output to contain %q, got:\n%s", want, out)
		}
	}

	for _, forbidden := range []string{"Private Contact Name", "Banned Channel", "item_name="} {
		if strings.Contains(out, forbidden) {
			t.Fatalf("item name must not be logged, found %q in:\n%s", forbidden, out)
		}
	}
}

func TestExecuteItemLogsSuccessAtInfoWithIDOnly(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))

	exec := &failingExecutor{}
	res := cleaner.NewCleanupResult()

	if ok := cleaner.ExecuteItem(context.Background(), exec, cleaner.Item{
		ID:         101,
		Category:   cleaner.CategoryGroup,
		EntityKind: cleaner.EntityChat,
		Name:       "Legacy Test Group",
	}, &res, logger); !ok {
		t.Fatalf("expected legacy chat leave to succeed")
	}

	if ok := cleaner.ExecuteItem(context.Background(), exec, cleaner.Item{
		ID:         202,
		AccessHash: 999,
		Category:   cleaner.CategoryContact,
		EntityKind: cleaner.EntityUser,
		Name:       "Private Contact Name",
	}, &res, logger); !ok {
		t.Fatalf("expected contact delete to succeed")
	}

	out := buf.String()
	for _, want := range []string{
		"level=INFO",
		"msg=cleanup_item_succeeded",
		"action=leave_legacy_chat",
		"category=group",
		"entity_kind=chat",
		"item_id=101",
		"action=delete_contact_and_history",
		"category=contact",
		"item_id=202",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected log output to contain %q, got:\n%s", want, out)
		}
	}

	for _, forbidden := range []string{"Legacy Test Group", "Private Contact Name", "item_name="} {
		if strings.Contains(out, forbidden) {
			t.Fatalf("item name must not be logged on success, found %q in:\n%s", forbidden, out)
		}
	}
}
