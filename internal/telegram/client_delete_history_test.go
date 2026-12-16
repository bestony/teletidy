package telegram

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/gotd/td/tg"
)

func TestDeleteHistoryAllSingleBatch(t *testing.T) {
	peer := &tg.InputPeerUser{UserID: 42, AccessHash: 99}
	var calls []*tg.MessagesDeleteHistoryRequest

	batches, ptsCount, err := deleteHistoryAll(context.Background(), nil, 42, peer, 0, func(_ context.Context, req *tg.MessagesDeleteHistoryRequest) (*tg.MessagesAffectedHistory, error) {
		calls = append(calls, req)
		return &tg.MessagesAffectedHistory{Pts: 10, PtsCount: 7, Offset: 0}, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if batches != 1 || ptsCount != 7 {
		t.Fatalf("got (batches=%d, ptsCount=%d), want (1, 7)", batches, ptsCount)
	}
	if len(calls) != 1 {
		t.Fatalf("got %d calls, want 1", len(calls))
	}
	if calls[0].MaxID != 0 || calls[0].JustClear || !calls[0].Revoke {
		t.Fatalf("unexpected request flags: %+v", calls[0])
	}
}

func TestDeleteHistoryAllMultipleBatches(t *testing.T) {
	peer := &tg.InputPeerUser{UserID: 307373020, AccessHash: 12345}
	responses := []*tg.MessagesAffectedHistory{
		{Pts: 100, PtsCount: 100, Offset: 240},
		{Pts: 200, PtsCount: 100, Offset: 140},
		{Pts: 300, PtsCount: 100, Offset: 40},
		{Pts: 340, PtsCount: 40, Offset: 0},
	}
	idx := 0

	batches, ptsCount, err := deleteHistoryAll(context.Background(), nil, peer.UserID, peer, 0, func(_ context.Context, _ *tg.MessagesDeleteHistoryRequest) (*tg.MessagesAffectedHistory, error) {
		res := responses[idx]
		idx++
		return res, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if batches != 4 || ptsCount != 340 {
		t.Fatalf("got (batches=%d, ptsCount=%d), want (4, 340)", batches, ptsCount)
	}
}

func TestDeleteHistoryAllReturnsErrorMidway(t *testing.T) {
	peer := &tg.InputPeerUser{UserID: 1, AccessHash: 2}
	wantErr := errors.New("rpc failed on batch 2")
	callCount := 0

	batches, ptsCount, err := deleteHistoryAll(context.Background(), nil, peer.UserID, peer, 0, func(_ context.Context, _ *tg.MessagesDeleteHistoryRequest) (*tg.MessagesAffectedHistory, error) {
		callCount++
		if callCount == 1 {
			return &tg.MessagesAffectedHistory{Pts: 50, PtsCount: 50, Offset: 100}, nil
		}
		return nil, wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("got err=%v, want %v", err, wantErr)
	}
	if batches != 1 || ptsCount != 50 {
		t.Fatalf("got (batches=%d, ptsCount=%d), want (1, 50)", batches, ptsCount)
	}
}

func TestDeleteHistoryAllDetectsStalledOffset(t *testing.T) {
	peer := &tg.InputPeerUser{UserID: 7, AccessHash: 8}

	batches, _, err := deleteHistoryAll(context.Background(), nil, peer.UserID, peer, 0, func(_ context.Context, _ *tg.MessagesDeleteHistoryRequest) (*tg.MessagesAffectedHistory, error) {
		return &tg.MessagesAffectedHistory{Pts: 10, PtsCount: 0, Offset: 50}, nil
	})
	if err == nil || !strings.Contains(err.Error(), "stalled") {
		t.Fatalf("got err=%v, want stalled error", err)
	}
	// First call sets prevOffset=50; next maxDeleteHistoryStalledBatches calls trigger stall error.
	wantBatches := 1 + maxDeleteHistoryStalledBatches
	if batches != wantBatches {
		t.Fatalf("got batches=%d, want %d", batches, wantBatches)
	}
}

func TestDeleteHistoryAllRespectsContextCancelBetweenBatches(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	peer := &tg.InputPeerUser{UserID: 9, AccessHash: 10}

	_, _, err := deleteHistoryAll(ctx, nil, peer.UserID, peer, 50*time.Millisecond, func(_ context.Context, _ *tg.MessagesDeleteHistoryRequest) (*tg.MessagesAffectedHistory, error) {
		cancel()
		return &tg.MessagesAffectedHistory{Pts: 10, PtsCount: 10, Offset: 20}, nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDeleteHistoryAllNilResponse(t *testing.T) {
	peer := &tg.InputPeerUser{UserID: 11, AccessHash: 12}

	batches, ptsCount, err := deleteHistoryAll(context.Background(), nil, peer.UserID, peer, 0, func(_ context.Context, _ *tg.MessagesDeleteHistoryRequest) (*tg.MessagesAffectedHistory, error) {
		return nil, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if batches != 1 || ptsCount != 0 {
		t.Fatalf("got (batches=%d, ptsCount=%d), want (1, 0)", batches, ptsCount)
	}
}
