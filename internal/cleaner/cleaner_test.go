package cleaner_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"teletidy/internal/cleaner"
)

func int64Ptr(v int64) *int64 { return &v }

func utcUnix(year int, month time.Month, day int) *int64 {
	ts := time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Unix()
	return &ts
}

type fakeExecutor struct {
	calls     []string
	failOnID  map[int64]error
}

func (f *fakeExecutor) DeleteBotHistory(_ context.Context, userID, _ int64) error {
	f.calls = append(f.calls, "delete_bot")
	if err, ok := f.failOnID[userID]; ok {
		return err
	}
	return nil
}

func (f *fakeExecutor) DeleteContactAndHistory(_ context.Context, userID, _ int64) error {
	f.calls = append(f.calls, "delete_contact")
	if err, ok := f.failOnID[userID]; ok {
		return err
	}
	return nil
}

func (f *fakeExecutor) LeaveChannel(_ context.Context, channelID, _ int64) error {
	f.calls = append(f.calls, "leave_channel")
	if err, ok := f.failOnID[channelID]; ok {
		return err
	}
	return nil
}

func (f *fakeExecutor) LeaveLegacyChat(_ context.Context, chatID int64) error {
	f.calls = append(f.calls, "leave_chat")
	if err, ok := f.failOnID[chatID]; ok {
		return err
	}
	return nil
}

func TestClassifyDialog(t *testing.T) {
	t.Run("bot with username", func(t *testing.T) {
		item, ok := cleaner.ClassifyDialog(cleaner.RawDialog{
			User: &cleaner.RawUser{ID: 1, Bot: true, FirstName: "Feed Bot", Username: "FeedBot"},
		}, 0)
		if !ok {
			t.Fatal("expected bot to be classified")
		}
		if item.Category != cleaner.CategoryBot || item.Name != "🤖 Feed Bot @FeedBot" || item.ID != 1 {
			t.Fatalf("unexpected item: %+v", item)
		}
	})

	t.Run("bot without username", func(t *testing.T) {
		item, ok := cleaner.ClassifyDialog(cleaner.RawDialog{
			User: &cleaner.RawUser{ID: 2, Bot: true, FirstName: "Anon"},
		}, 0)
		if !ok {
			t.Fatal("expected bot to be classified")
		}
		if item.Name != "🤖 Anon @no_username" {
			t.Fatalf("got %q, want %q", item.Name, "🤖 Anon @no_username")
		}
	})

	t.Run("private user skipped", func(t *testing.T) {
		if _, ok := cleaner.ClassifyDialog(cleaner.RawDialog{
			User: &cleaner.RawUser{ID: 3, Bot: false, FirstName: "Alice"},
		}, 0); ok {
			t.Fatal("expected private user to be skipped")
		}
	})

	t.Run("owned channel and supergroup skipped", func(t *testing.T) {
		if _, ok := cleaner.ClassifyDialog(cleaner.RawDialog{
			Channel: &cleaner.RawChannel{ID: 10, Title: "My Channel", Creator: true, Broadcast: true},
		}, 0); ok {
			t.Fatal("expected owned broadcast channel to be skipped")
		}
		if _, ok := cleaner.ClassifyDialog(cleaner.RawDialog{
			Channel: &cleaner.RawChannel{ID: 11, Title: "My Group", Creator: true, Megagroup: true},
		}, 0); ok {
			t.Fatal("expected owned megagroup to be skipped")
		}
	})

	t.Run("broadcast channel classified as channel", func(t *testing.T) {
		item, ok := cleaner.ClassifyDialog(cleaner.RawDialog{
			Channel: &cleaner.RawChannel{ID: 20, Title: "News", Broadcast: true},
		}, 0)
		if !ok || item.Category != cleaner.CategoryChannel || item.Name != "📢 News" {
			t.Fatalf("unexpected item: ok=%v item=%+v", ok, item)
		}
	})

	t.Run("megagroup and gigagroup classified as group", func(t *testing.T) {
		mg, ok := cleaner.ClassifyDialog(cleaner.RawDialog{
			Channel: &cleaner.RawChannel{ID: 21, Title: "Dev Chat", Megagroup: true},
		}, 0)
		if !ok || mg.Category != cleaner.CategoryGroup || mg.Name != "👥 Dev Chat" {
			t.Fatalf("unexpected megagroup: ok=%v item=%+v", ok, mg)
		}

		gg, ok := cleaner.ClassifyDialog(cleaner.RawDialog{
			Channel: &cleaner.RawChannel{ID: 22, Title: "Mega Town", Broadcast: true, Gigagroup: true},
		}, 0)
		if !ok || gg.Category != cleaner.CategoryGroup || gg.Name != "👥 Mega Town" {
			t.Fatalf("unexpected gigagroup: ok=%v item=%+v", ok, gg)
		}
	})

	t.Run("legacy chat classified as group", func(t *testing.T) {
		item, ok := cleaner.ClassifyDialog(cleaner.RawDialog{
			Chat: &cleaner.RawChat{ID: 30, Title: "Old Group"},
		}, 0)
		if !ok || item.Category != cleaner.CategoryGroup || item.EntityKind != cleaner.EntityChat || item.Name != "👥 Old Group" {
			t.Fatalf("unexpected legacy chat: ok=%v item=%+v", ok, item)
		}
	})

	t.Run("restricted channels classified into restricted category", func(t *testing.T) {
		tosItem, ok := cleaner.ClassifyDialog(cleaner.RawDialog{
			Channel: &cleaner.RawChannel{
				ID:         40,
				Title:      "Banned Chan",
				Broadcast:  true,
				Restricted: true,
				RestrictionReasons: []cleaner.RestrictionReason{
					{Platform: "all", Reason: "terms", Text: "Violated Telegram Terms of Service"},
				},
			},
		}, 0)
		if !ok || tosItem.Category != cleaner.CategoryRestricted || tosItem.Name != "🚫 Banned Chan [All-Platform · ToS]" {
			t.Fatalf("unexpected ToS restricted item: ok=%v item=%+v", ok, tosItem)
		}
		if !cleaner.MatchesRestrictedFilter(tosItem, cleaner.FilterAllPlatform) || cleaner.MatchesRestrictedFilter(tosItem, cleaner.FilterIOS) {
			t.Fatalf("unexpected filter match for ToS item: %+v", tosItem.RestrictionScopes)
		}

		iosItem, ok := cleaner.ClassifyDialog(cleaner.RawDialog{
			Channel: &cleaner.RawChannel{
				ID:         41,
				Title:      "iOS Group",
				Megagroup:  true,
				Restricted: true,
				RestrictionReasons: []cleaner.RestrictionReason{
					{Platform: "appstore", Reason: "porno", Text: "Unavailable on iOS"},
				},
			},
		}, 1)
		if !ok || iosItem.Category != cleaner.CategoryRestricted || iosItem.Name != "🚫 iOS Group [iOS]" {
			t.Fatalf("unexpected iOS restricted item: ok=%v item=%+v", ok, iosItem)
		}
		if !cleaner.MatchesRestrictedFilter(iosItem, cleaner.FilterIOS) || cleaner.MatchesRestrictedFilter(iosItem, cleaner.FilterAllPlatform) {
			t.Fatalf("unexpected filter match for iOS item: %+v", iosItem.RestrictionScopes)
		}

		fallbackItem, ok := cleaner.ClassifyDialog(cleaner.RawDialog{
			Channel: &cleaner.RawChannel{
				ID:         42,
				Title:      "Fallback Restricted",
				Broadcast:  true,
				Restricted: true,
			},
		}, 2)
		if !ok || fallbackItem.Category != cleaner.CategoryRestricted || fallbackItem.Name != "🚫 Fallback Restricted [All-Platform]" {
			t.Fatalf("unexpected fallback restricted item: ok=%v item=%+v", ok, fallbackItem)
		}

		// Owned restricted channel must still be skipped.
		if _, ok := cleaner.ClassifyDialog(cleaner.RawDialog{
			Channel: &cleaner.RawChannel{
				ID:         43,
				Title:      "My Restricted",
				Creator:    true,
				Broadcast:  true,
				Restricted: true,
			},
		}, 3); ok {
			t.Fatal("expected owned restricted channel to be skipped")
		}
	})
}

func TestClassifyContact(t *testing.T) {
	ts := utcUnix(2025, time.March, 10)
	alice, ok := cleaner.ClassifyContact(cleaner.RawUser{
		ID:        101,
		FirstName: "Alice",
		LastName:  "Smith",
		Username:  "alice",
	}, ts, 0)
	if !ok || alice.Category != cleaner.CategoryContact || alice.Name != "👤 Alice Smith @alice  (2025-03-10)" {
		t.Fatalf("unexpected contact: ok=%v item=%+v", ok, alice)
	}

	deleted, ok := cleaner.ClassifyContact(cleaner.RawUser{
		ID:      102,
		Deleted: true,
	}, nil, 1)
	if !ok || deleted.Name != "👤 Deleted Account (102)" {
		t.Fatalf("unexpected deleted contact: ok=%v item=%+v", ok, deleted)
	}

	if _, ok := cleaner.ClassifyContact(cleaner.RawUser{ID: 103, Self: true}, nil, 2); ok {
		t.Fatal("expected self contact to be skipped")
	}
	if _, ok := cleaner.ClassifyContact(cleaner.RawUser{ID: 104, Bot: true}, nil, 3); ok {
		t.Fatal("expected bot contact to be skipped")
	}
}

func TestSortItems(t *testing.T) {
	items := []cleaner.Item{
		{ID: 1, Name: "Mid", JoinTimestamp: utcUnix(2024, time.June, 1), Order: 0},
		{ID: 2, Name: "Oldest", JoinTimestamp: utcUnix(2022, time.January, 15), Order: 1},
		{ID: 3, Name: "NoDate", JoinTimestamp: nil, Order: 2},
		{ID: 4, Name: "Newest", JoinTimestamp: utcUnix(2025, time.November, 20), Order: 3},
	}

	ids := func(list []cleaner.Item) []int64 {
		out := make([]int64, len(list))
		for i, it := range list {
			out[i] = it.ID
		}
		return out
	}

	assertEqualIDs := func(got, want []int64) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("got %v, want %v", got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("got %v, want %v", got, want)
			}
		}
	}

	assertEqualIDs(ids(cleaner.SortItems(items, cleaner.SortDefault)), []int64{1, 2, 3, 4})
	assertEqualIDs(ids(cleaner.SortItems(items, cleaner.SortJoinAsc)), []int64{2, 1, 4, 3})
	assertEqualIDs(ids(cleaner.SortItems(items, cleaner.SortJoinDesc)), []int64{4, 1, 2, 3})
}

func TestExecuteCleanup(t *testing.T) {
	bot, _ := cleaner.ClassifyDialog(cleaner.RawDialog{User: &cleaner.RawUser{ID: 1, Bot: true}}, 0)
	ch, _ := cleaner.ClassifyDialog(cleaner.RawDialog{Channel: &cleaner.RawChannel{ID: 2, Title: "News", Broadcast: true}}, 1)
	sg, _ := cleaner.ClassifyDialog(cleaner.RawDialog{Channel: &cleaner.RawChannel{ID: 3, Title: "SG", Megagroup: true}}, 2)
	chat, _ := cleaner.ClassifyDialog(cleaner.RawDialog{Chat: &cleaner.RawChat{ID: 4, Title: "Legacy"}}, 3)
	restricted, _ := cleaner.ClassifyDialog(cleaner.RawDialog{Channel: &cleaner.RawChannel{ID: 6, Title: "Banned", Broadcast: true, Restricted: true}}, 4)
	contact, _ := cleaner.ClassifyContact(cleaner.RawUser{ID: 5, FirstName: "Alice"}, nil, 5)

	exec := &fakeExecutor{}
	res := cleaner.ExecuteCleanup(context.Background(), exec, []cleaner.Item{bot, ch, sg, chat, restricted, contact}, nil)

	if res.DeletedBots != 1 || res.LeftChannels != 1 || res.LeftGroups != 2 || res.LeftRestricted != 1 || res.DeletedContacts != 1 || res.Failed != 0 {
		t.Fatalf("unexpected result counts: %+v", res)
	}
	if len(res.SucceededIDs) != 6 {
		t.Fatalf("expected 6 succeeded IDs, got %d", len(res.SucceededIDs))
	}

	// Continues after error
	execErr := &fakeExecutor{failOnID: map[int64]error{1: errors.New("api error")}}
	resErr := cleaner.ExecuteCleanup(context.Background(), execErr, []cleaner.Item{bot, ch}, nil)
	if resErr.DeletedBots != 0 || resErr.LeftChannels != 1 || resErr.Failed != 1 {
		t.Fatalf("unexpected error result: %+v", resErr)
	}
	if _, ok := resErr.SucceededIDs[2]; !ok {
		t.Fatalf("expected channel 2 to succeed, got %+v", resErr.SucceededIDs)
	}
}

func TestLoadCredentialsFromEnv(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	content := "# comment\nAPI_ID=12345\nAPI_HASH=\"secret_hash\"\nPHONE=+15551234567\n"
	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("API_ID", "")
	t.Setenv("API_HASH", "")
	t.Setenv("PHONE", "+19990001111")

	creds := cleaner.LoadCredentialsFromEnv(envPath)
	if creds.APIID != "12345" || creds.APIHash != "secret_hash" || creds.Phone != "+19990001111" {
		t.Fatalf("unexpected credentials: %+v", creds)
	}
}

func TestFileSettingsStoreAndMerge(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "teletidy.settings.json")
	store := cleaner.NewFileSettingsStore(path)

	// Missing file returns empty settings without error.
	empty, err := store.Load()
	if err != nil {
		t.Fatalf("load missing settings: %v", err)
	}
	if empty.HasCompleteCredentials() {
		t.Fatalf("expected empty settings to be incomplete: %+v", empty)
	}

	// Save trims whitespace and uses restricted 0600 permissions.
	if err := store.Save(cleaner.Settings{
		APIID:   " 12345 ",
		APIHash: " hash_val ",
		Phone:   " +15550001111 ",
	}); err != nil {
		t.Fatalf("save settings: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat settings file: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("expected 0600 permissions, got %o", perm)
	}

	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("load saved settings: %v", err)
	}
	if !loaded.HasCompleteCredentials() {
		t.Fatalf("expected complete credentials, got %+v", loaded)
	}
	if loaded.APIID != "12345" || loaded.APIHash != "hash_val" || loaded.Phone != "+15550001111" {
		t.Fatalf("unexpected loaded settings: %+v", loaded)
	}

	// MergeCredentials gives saved settings precedence over fallback .env values.
	merged := cleaner.MergeCredentials(
		cleaner.Settings{APIID: "99999", Phone: "+18881112222"},
		cleaner.Credentials{APIID: "11111", APIHash: "env_hash", Phone: "+10000000000", SessionPath: "/tmp/s.json"},
	)
	if merged.APIID != "99999" || merged.APIHash != "env_hash" || merged.Phone != "+18881112222" || merged.SessionPath != "/tmp/s.json" {
		t.Fatalf("unexpected merged credentials: %+v", merged)
	}
}
