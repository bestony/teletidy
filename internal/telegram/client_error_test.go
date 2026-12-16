package telegram

import (
	"context"
	"errors"
	"testing"

	"github.com/gotd/td/tgerr"
)

func TestDescribeTelegramError(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantReason string
		wantCode   int
		wantType   string
	}{
		{
			name:       "channel private",
			err:        &tgerr.Error{Code: 400, Type: "CHANNEL_PRIVATE", Message: "CHANNEL_PRIVATE"},
			wantReason: "channel is private or user was banned/removed",
			wantCode:   400,
			wantType:   "CHANNEL_PRIVATE",
		},
		{
			name:       "not participant",
			err:        &tgerr.Error{Code: 400, Type: "USER_NOT_PARTICIPANT", Message: "USER_NOT_PARTICIPANT"},
			wantReason: "user is no longer a participant in this chat or channel",
			wantCode:   400,
			wantType:   "USER_NOT_PARTICIPANT",
		},
		{
			name:       "flood wait",
			err:        &tgerr.Error{Code: 420, Type: "FLOOD_WAIT_120", Message: "FLOOD_WAIT_120"},
			wantReason: "rate limited by Telegram (flood wait exceeded retry limit)",
			wantCode:   420,
			wantType:   "FLOOD_WAIT_120",
		},
		{
			name:       "context canceled",
			err:        context.Canceled,
			wantReason: "operation canceled",
		},
		{
			name:       "generic error",
			err:        errors.New("dial tcp failed"),
			wantReason: "dial tcp failed",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reason, code, rpcType := describeTelegramError(tc.err)
			if reason != tc.wantReason || code != tc.wantCode || rpcType != tc.wantType {
				t.Fatalf("got (%q, %d, %q), want (%q, %d, %q)", reason, code, rpcType, tc.wantReason, tc.wantCode, tc.wantType)
			}
		})
	}
}
