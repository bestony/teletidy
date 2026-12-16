package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"teletidy/internal/app"
	"teletidy/internal/cleaner"
	"teletidy/internal/telegram"
)

type mockService struct {
	mu               sync.Mutex
	connectState     telegram.AuthStatus
	connectErr       error
	connectGate      chan struct{}
	lastCreds        cleaner.Credentials
	codeState        telegram.AuthStatus
	passState        telegram.AuthStatus
	items            []cleaner.Item
	fetchErr         error
	fetchGate        chan struct{}
	leaveChannelErrs map[int64]error
	calls            []string
}

func (s *mockService) Connect(_ context.Context, creds cleaner.Credentials) (telegram.AuthStatus, error) {
	if s.connectGate != nil {
		<-s.connectGate
	}
	s.mu.Lock()
	s.lastCreds = creds
	s.calls = append(s.calls, "connect")
	s.mu.Unlock()
	if s.connectErr != nil {
		return 0, s.connectErr
	}
	return s.connectState, nil
}

func (s *mockService) SubmitCode(_ context.Context, _ string) (telegram.AuthStatus, error) {
	return s.codeState, nil
}

func (s *mockService) SubmitPassword(_ context.Context, _ string) (telegram.AuthStatus, error) {
	return s.passState, nil
}

func (s *mockService) FetchItems(_ context.Context) ([]cleaner.Item, error) {
	if s.fetchGate != nil {
		<-s.fetchGate
	}
	if s.fetchErr != nil {
		return nil, s.fetchErr
	}
	return s.items, nil
}

func (s *mockService) DeleteBotHistory(_ context.Context, _ int64, _ int64) error {
	s.mu.Lock()
	s.calls = append(s.calls, "delete_bot")
	s.mu.Unlock()
	return nil
}

func (s *mockService) DeleteContactAndHistory(_ context.Context, _ int64, _ int64) error {
	s.mu.Lock()
	s.calls = append(s.calls, "delete_contact")
	s.mu.Unlock()
	return nil
}

func (s *mockService) LeaveChannel(_ context.Context, channelID int64, _ int64) error {
	s.mu.Lock()
	s.calls = append(s.calls, "leave_channel")
	err := s.leaveChannelErrs[channelID]
	s.mu.Unlock()
	return err
}

func (s *mockService) LeaveLegacyChat(_ context.Context, _ int64) error {
	s.mu.Lock()
	s.calls = append(s.calls, "leave_chat")
	s.mu.Unlock()
	return nil
}

func (s *mockService) SignOut(_ context.Context) error { return nil }
func (s *mockService) Close() error                    { return nil }

func (s *mockService) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.calls)
}

func sampleItems() []cleaner.Item {
	t2022 := time.Date(2022, 1, 15, 0, 0, 0, 0, time.UTC).Unix()
	t2024 := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC).Unix()
	t2025 := time.Date(2025, 11, 20, 0, 0, 0, 0, time.UTC).Unix()

	return []cleaner.Item{
		{ID: 1, Category: cleaner.CategoryBot, EntityKind: cleaner.EntityUser, Name: "🤖 Bot1 @b1", Order: 0},
		{ID: 2, Category: cleaner.CategoryBot, EntityKind: cleaner.EntityUser, Name: "🤖 Bot2 @b2", Order: 1},
		{ID: 10, Category: cleaner.CategoryChannel, EntityKind: cleaner.EntityChannel, Name: "📢 Mid  (2024-06-01)", JoinTimestamp: &t2024, Order: 2},
		{ID: 11, Category: cleaner.CategoryChannel, EntityKind: cleaner.EntityChannel, Name: "📢 Oldest  (2022-01-15)", JoinTimestamp: &t2022, Order: 3},
		{ID: 12, Category: cleaner.CategoryChannel, EntityKind: cleaner.EntityChannel, Name: "📢 Newest  (2025-11-20)", JoinTimestamp: &t2025, Order: 4},
		{ID: 20, Category: cleaner.CategoryGroup, EntityKind: cleaner.EntityChannel, Name: "👥 Group1", Order: 5},
		{ID: 21, Category: cleaner.CategoryGroup, EntityKind: cleaner.EntityChat, Name: "👥 Group2", Order: 6},
	}
}

func waitForText(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tt.Advance(16 * time.Millisecond)
		if tt.HasText(want) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for text %q; current texts: %q", want, tt.Texts())
}

func TestMainViewTabsSelectionAndExecution(t *testing.T) {
	svc := &mockService{}
	model := app.NewModel(app.Options{
		Service:      svc,
		InitialItems: sampleItems(),
		StartOnMain:  true,
	})
	tt := ui.NewTester(model.View(), 760, 720)

	// Verify tab labels and counts
	for _, want := range []string{"Bot (2)", "Channel (3)", "Group (2)", "Restricted (0)", "Contact (0)"} {
		if !tt.HasText(want) {
			t.Fatalf("missing tab label %q; texts=%q", want, tt.Texts())
		}
	}

	// Select All in Bot tab
	if err := tt.Click("Select All"); err != nil {
		t.Fatal(err)
	}
	wantSummary := "Current tab (Bot) selected: 2 | All tabs — Bot: 2, Channel: 0, Group: 0, Restricted: 0, Contact: 0"
	if !tt.HasText(wantSummary) {
		t.Fatalf("missing summary %q; texts=%q", wantSummary, tt.Texts())
	}

	// Switch to Channel tab and Select All
	if err := tt.Click("Channel (3)"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Select All"); err != nil {
		t.Fatal(err)
	}
	wantChannelSummary := "Current tab (Channel) selected: 3 | All tabs — Bot: 2, Channel: 3, Group: 0, Restricted: 0, Contact: 0"
	if !tt.HasText(wantChannelSummary) {
		t.Fatalf("missing channel summary %q; texts=%q", wantChannelSummary, tt.Texts())
	}

	// Execute while on Channel tab -> opens Confirm dialog
	if err := tt.Click("Execute"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Confirm Cleanup") {
		t.Fatalf("expected confirmation dialog; texts=%q", tt.Texts())
	}

	// Confirm execution
	if err := tt.Click("Confirm"); err != nil {
		t.Fatal(err)
	}

	waitForText(t, tt, "Left channels: 3")

	if svc.callCount() != 3 {
		t.Fatalf("expected 3 leave_channel calls, got %d", svc.callCount())
	}

	// Close Done dialog
	if err := tt.Click("OK"); err != nil {
		t.Fatal(err)
	}

	// Progress banner is hidden and reset after completion.
	if tt.HasText("Completed") {
		t.Fatalf("expected progress banner to be hidden after completion; texts=%q", tt.Texts())
	}

	// Channel items are now disabled & unchecked; Bot selections remain intact
	afterSummary := "Current tab (Channel) selected: 0 | All tabs — Bot: 2, Channel: 0, Group: 0, Restricted: 0, Contact: 0"
	if !tt.HasText(afterSummary) {
		t.Fatalf("expected %q; texts=%q", afterSummary, tt.Texts())
	}

	// Select All on Channel tab should not re-select disabled items
	if err := tt.Click("Select All"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText(afterSummary) {
		t.Fatalf("disabled channel items should stay unselected; texts=%q", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}

func TestExecutionWithPartialFailureResetsSelectionAndProgress(t *testing.T) {
	svc := &mockService{
		leaveChannelErrs: map[int64]error{
			11: errors.New("CHANNEL_PRIVATE"),
		},
	}
	model := app.NewModel(app.Options{
		Service:      svc,
		InitialItems: sampleItems(),
		StartOnMain:  true,
	})
	tt := ui.NewTester(model.View(), 760, 720)

	// Select one Bot to verify selections in other tabs are preserved.
	if err := tt.Click("🤖 Bot1 @b1"); err != nil {
		t.Fatal(err)
	}

	// Switch to Channel tab and select all 3 channels (ID=11 will fail).
	if err := tt.Click("Channel (3)"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Select All"); err != nil {
		t.Fatal(err)
	}
	wantBefore := "Current tab (Channel) selected: 3 | All tabs — Bot: 1, Channel: 3, Group: 0, Restricted: 0, Contact: 0"
	if !tt.HasText(wantBefore) {
		t.Fatalf("expected %q before execute; texts=%q", wantBefore, tt.Texts())
	}

	if err := tt.Click("Execute"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Confirm"); err != nil {
		t.Fatal(err)
	}

	waitForText(t, tt, "Left channels: 2\nFailed: 1")

	// Even before dismissing the Done dialog, the executed tab selection and progress card are reset.
	if tt.HasText("Completed") {
		t.Fatalf("expected progress banner to be hidden after completion; texts=%q", tt.Texts())
	}
	wantAfter := "Current tab (Channel) selected: 0 | All tabs — Bot: 1, Channel: 0, Group: 0, Restricted: 0, Contact: 0"
	if !tt.HasText(wantAfter) {
		t.Fatalf("expected %q after completion; texts=%q", wantAfter, tt.Texts())
	}

	if err := tt.Click("OK"); err != nil {
		t.Fatal(err)
	}

	// Only the failed item remains enabled and selectable; succeeded items stay disabled.
	if err := tt.Click("Select All"); err != nil {
		t.Fatal(err)
	}
	wantRetrySelect := "Current tab (Channel) selected: 1 | All tabs — Bot: 1, Channel: 1, Group: 0, Restricted: 0, Contact: 0"
	if !tt.HasText(wantRetrySelect) {
		t.Fatalf("expected only the 1 failed channel to be re-selectable; want %q, texts=%q", wantRetrySelect, tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}

func TestShiftRangeSelectionAndSorting(t *testing.T) {
	items := []cleaner.Item{
		{ID: 1, Category: cleaner.CategoryBot, EntityKind: cleaner.EntityUser, Name: "🤖 Bot1 @b1", Order: 0},
		{ID: 2, Category: cleaner.CategoryBot, EntityKind: cleaner.EntityUser, Name: "🤖 Bot2 @b2", Order: 1},
		{ID: 3, Category: cleaner.CategoryBot, EntityKind: cleaner.EntityUser, Name: "🤖 Bot3 @b3", Order: 2},
		{ID: 4, Category: cleaner.CategoryBot, EntityKind: cleaner.EntityUser, Name: "🤖 Bot4 @b4", Order: 3},
		{ID: 5, Category: cleaner.CategoryBot, EntityKind: cleaner.EntityUser, Name: "🤖 Bot5 @b5", Order: 4},
	}

	model := app.NewModel(app.Options{
		Service:      &mockService{},
		InitialItems: items,
		StartOnMain:  true,
	})

	// Click index 1 (ID=2), then Shift+Click index 3 (ID=4) -> IDs 2, 3, 4 checked
	model.ToggleRow(cleaner.CategoryBot, 2, false)
	model.ToggleRow(cleaner.CategoryBot, 4, true)

	counts := model.SelectedCounts()
	if counts[cleaner.CategoryBot] != 3 {
		t.Fatalf("expected 3 bots selected after shift range, got %d", counts[cleaner.CategoryBot])
	}

	// Reverse Shift+Click: toggle ID=5 on then off, then Shift+Click ID=3 -> IDs 3, 4, 5 unchecked
	model.ToggleRow(cleaner.CategoryBot, 5, false)
	model.ToggleRow(cleaner.CategoryBot, 5, false)
	model.ToggleRow(cleaner.CategoryBot, 3, true)

	counts = model.SelectedCounts()
	if counts[cleaner.CategoryBot] != 1 {
		t.Fatalf("expected 1 bot selected after reverse uncheck range, got %d", counts[cleaner.CategoryBot])
	}
}

func TestAuthFlowTransitions(t *testing.T) {
	svc := &mockService{
		connectState: telegram.AuthNeedCode,
		codeState:    telegram.AuthNeedPassword,
		passState:    telegram.AuthAuthorized,
		items:        sampleItems(),
	}
	model := app.NewModel(app.Options{
		Service: svc,
		Credentials: cleaner.Credentials{
			APIID:   "12345",
			APIHash: "hash",
			Phone:   "+15551234567",
		},
		StartOnMain: false,
	})
	tt := ui.NewTester(model.View(), 760, 720)

	if !tt.HasText("TeleTidy") {
		t.Fatalf("expected Connect screen; texts=%q", tt.Texts())
	}

	if err := tt.Click("Connect"); err != nil {
		t.Fatal(err)
	}
	waitForText(t, tt, "Verification Code")

	if err := tt.Click("Verify Code"); err != nil {
		t.Fatal(err)
	}
	waitForText(t, tt, "Two-Factor Authentication")

	if err := tt.Click("Sign In"); err != nil {
		t.Fatal(err)
	}
	waitForText(t, tt, "Bot (2)")

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}

func TestRestrictedTabFilterSelectionAndExecution(t *testing.T) {
	items := []cleaner.Item{
		{
			ID:                101,
			Category:          cleaner.CategoryRestricted,
			EntityKind:        cleaner.EntityChannel,
			Name:              "🚫 ToS Banned [All-Platform · ToS]",
			RestrictionScopes: []string{"all"},
			Order:             0,
		},
		{
			ID:                102,
			Category:          cleaner.CategoryRestricted,
			EntityKind:        cleaner.EntityChannel,
			Name:              "🚫 iOS Only [iOS]",
			RestrictionScopes: []string{"ios"},
			Order:             1,
		},
		{
			ID:                103,
			Category:          cleaner.CategoryRestricted,
			EntityKind:        cleaner.EntityChannel,
			Name:              "🚫 Both Scopes [All-Platform · ToS, iOS]",
			RestrictionScopes: []string{"all", "ios"},
			Order:             2,
		},
	}

	svc := &mockService{}
	model := app.NewModel(app.Options{
		Service:      svc,
		InitialItems: items,
		StartOnMain:  true,
	})
	tt := ui.NewTester(model.View(), 760, 720)

	if err := tt.Click("Restricted (3)"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"All (3)", "All-Platform Ban (2)", "iOS Restricted (2)"} {
		if !tt.HasText(want) {
			t.Fatalf("missing filter pill %q; texts=%q", want, tt.Texts())
		}
	}

	// Filter to All-Platform Ban (2) and Select All -> only IDs 101 and 103 selected
	if err := tt.Click("All-Platform Ban (2)"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Select All"); err != nil {
		t.Fatal(err)
	}
	wantAllPlatformSummary := "Current tab (Restricted) selected: 2 | All tabs — Bot: 0, Channel: 0, Group: 0, Restricted: 2, Contact: 0"
	if !tt.HasText(wantAllPlatformSummary) {
		t.Fatalf("expected %q; texts=%q", wantAllPlatformSummary, tt.Texts())
	}

	// Switch to iOS Restricted (2): only ID 103 is both selected and visible -> summary shows 1, Execute leaves only 1
	if err := tt.Click("iOS Restricted (2)"); err != nil {
		t.Fatal(err)
	}
	wantIOSSummary := "Current tab (Restricted) selected: 1 | All tabs — Bot: 0, Channel: 0, Group: 0, Restricted: 1, Contact: 0"
	if !tt.HasText(wantIOSSummary) {
		t.Fatalf("expected %q; texts=%q", wantIOSSummary, tt.Texts())
	}

	if err := tt.Click("Execute"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Confirm"); err != nil {
		t.Fatal(err)
	}
	waitForText(t, tt, "Left restricted chats: 1")

	if svc.callCount() != 1 {
		t.Fatalf("expected only 1 visible restricted item to be left, got %d calls", svc.callCount())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}

func TestAboutViewRendersIconAndMetadata(t *testing.T) {
	iconBytes, err := os.ReadFile(filepath.Join("..", "..", "resources", "icon.png"))
	if err != nil {
		t.Fatalf("read icon.png: %v", err)
	}
	icon, err := ui.DecodeBitmap(iconBytes)
	if err != nil {
		t.Fatalf("decode icon.png: %v", err)
	}

	info := app.AboutInfo{
		Name:         "TeleTidy",
		Version:      "0.1.0",
		Slogan:       "Tidy up Telegram in seconds, not hours.",
		WebsiteLabel: "www.teletidy.com",
		WebsiteURL:   "https://www.teletidy.com",
		Copyright:    "© 2026 TeleTidy",
		Icon:         icon,
	}

	tt := ui.NewTester(app.AboutView(info), 320, 300)

	for _, want := range []string{
		"TeleTidy",
		"Version 0.1.0",
		"Tidy up Telegram in seconds, not hours.",
		"www.teletidy.com",
		"© 2026 TeleTidy",
	} {
		if !tt.HasText(want) {
			t.Fatalf("missing text %q; texts=%q", want, tt.Texts())
		}
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}

func TestSettingsPageSavesAndReturnsToPreviousScreen(t *testing.T) {
	store := cleaner.NewFileSettingsStore(filepath.Join(t.TempDir(), "teletidy.settings.json"))
	model := app.NewModel(app.Options{
		Service:       &mockService{},
		SettingsStore: store,
		Credentials: cleaner.Credentials{
			APIID:   "12345",
			APIHash: "initial_hash",
			Phone:   "+15551234567",
		},
		InitialItems: sampleItems(),
		StartOnMain:  true,
	})
	tt := ui.NewTester(model.View(), 760, 720)

	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Save your Telegram API credentials locally for automatic sign-in on launch.") {
		t.Fatalf("expected Settings screen; texts=%q", tt.Texts())
	}

	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Settings saved.") {
		t.Fatalf("expected saved confirmation; texts=%q", tt.Texts())
	}

	saved, err := store.Load()
	if err != nil {
		t.Fatalf("load settings: %v", err)
	}
	if saved.APIID != "12345" || saved.APIHash != "initial_hash" || saved.Phone != "+15551234567" {
		t.Fatalf("unexpected persisted settings: %+v", saved)
	}

	if err := tt.Click("Back"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Bot (2)") {
		t.Fatalf("expected return to Main screen; texts=%q", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}

func TestAutoConnectStartsInLoadingStateAndLoadsMain(t *testing.T) {
	gate := make(chan struct{})
	svc := &mockService{
		connectState: telegram.AuthAuthorized,
		connectGate:  gate,
		items:        sampleItems(),
	}
	model := app.NewModel(app.Options{
		Service: svc,
		Credentials: cleaner.Credentials{
			APIID:   "12345",
			APIHash: "hash",
			Phone:   "+15551234567",
		},
		AutoConnect: true,
	})
	tt := ui.NewTester(model.View(), 760, 720)

	// Immediately in loading state before Connect returns.
	if !tt.HasText("Connecting to Telegram…") {
		t.Fatalf("expected initial loading screen; texts=%q", tt.Texts())
	}

	close(gate)
	waitForText(t, tt, "Bot (2)")

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}

func TestAutoConnectFallsBackToConnectOnError(t *testing.T) {
	svc := &mockService{
		connectErr: errors.New("network unreachable"),
	}
	model := app.NewModel(app.Options{
		Service: svc,
		Credentials: cleaner.Credentials{
			APIID:   "12345",
			APIHash: "hash",
			Phone:   "+15551234567",
		},
		AutoConnect: true,
	})
	tt := ui.NewTester(model.View(), 760, 720)

	waitForText(t, tt, "network unreachable")
	if !tt.HasText("Connect") {
		t.Fatalf("expected fallback to Connect screen; texts=%q", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}

func TestRefreshCoversLowerAreaWhileTopControlsStayUsable(t *testing.T) {
	gate := make(chan struct{})
	svc := &mockService{
		fetchGate: gate,
		items: []cleaner.Item{
			{ID: 1, Category: cleaner.CategoryBot, EntityKind: cleaner.EntityUser, Name: "🤖 UpdatedBot @u1", Order: 0},
		},
	}
	model := app.NewModel(app.Options{
		Service:      svc,
		InitialItems: sampleItems(),
		StartOnMain:  true,
	})
	tt := ui.NewTester(model.View(), 760, 720)

	if err := tt.Click("Refresh"); err != nil {
		t.Fatal(err)
	}

	// Still on Main screen with header and tabs visible, plus the lower refresh overlay.
	for _, want := range []string{
		"Select chats/bots to remove",
		"Refreshing…",
		"Settings",
		"Sign Out",
		"Bot (2)",
		"Channel (3)",
		"Refreshing dialogs and contacts…",
	} {
		if !tt.HasText(want) {
			t.Fatalf("expected %q while refreshing; texts=%q", want, tt.Texts())
		}
	}

	// Top controls remain usable while refreshing: switch tabs and open/close Settings.
	if err := tt.Click("Channel (3)"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Current tab (Channel) selected: 0") {
		t.Fatalf("expected tab switch to Channel while refreshing; texts=%q", tt.Texts())
	}

	// Lower-area selection actions are blocked while refreshing.
	model.SelectAllCurrentTab()
	if counts := model.SelectedCounts(); counts[cleaner.CategoryChannel] != 0 {
		t.Fatalf("expected lower-area Select All to be ignored while refreshing, got %d selected", counts[cleaner.CategoryChannel])
	}

	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Save your Telegram API credentials locally for automatic sign-in on launch.") {
		t.Fatalf("expected Settings screen to open during refresh; texts=%q", tt.Texts())
	}
	if err := tt.Click("Back"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Refreshing dialogs and contacts…") {
		t.Fatalf("expected refresh overlay to remain visible after returning from Settings; texts=%q", tt.Texts())
	}

	// Complete refresh and verify updated items appear and overlay clears.
	close(gate)
	waitForText(t, tt, "Bot (1)")
	if tt.HasText("Refreshing dialogs and contacts…") {
		t.Fatalf("expected refresh overlay to disappear after completion; texts=%q", tt.Texts())
	}
	if !tt.HasText("Refresh") {
		t.Fatalf("expected Refresh button label to be restored; texts=%q", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}

func TestRefreshFailureKeepsMainScreenAndShowsError(t *testing.T) {
	svc := &mockService{
		fetchErr: errors.New("temporary timeout"),
	}
	model := app.NewModel(app.Options{
		Service:      svc,
		InitialItems: sampleItems(),
		StartOnMain:  true,
	})
	tt := ui.NewTester(model.View(), 760, 720)

	if err := tt.Click("Refresh"); err != nil {
		t.Fatal(err)
	}

	waitForText(t, tt, "Refresh Failed")
	if !tt.HasText("temporary timeout") {
		t.Fatalf("expected error details in dialog; texts=%q", tt.Texts())
	}
	if !tt.HasText("Bot (2)") {
		t.Fatalf("expected existing Main screen items to remain intact; texts=%q", tt.Texts())
	}
	if tt.HasText("Refreshing dialogs and contacts…") {
		t.Fatalf("expected refresh overlay to clear on error; texts=%q", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}

func TestSignOutDuringRefreshIgnoresStaleResult(t *testing.T) {
	gate := make(chan struct{})
	svc := &mockService{
		fetchGate: gate,
		items: []cleaner.Item{
			{ID: 99, Category: cleaner.CategoryBot, EntityKind: cleaner.EntityUser, Name: "🤖 StaleBot", Order: 0},
		},
	}
	model := app.NewModel(app.Options{
		Service:      svc,
		InitialItems: sampleItems(),
		StartOnMain:  true,
	})
	tt := ui.NewTester(model.View(), 760, 720)

	if err := tt.Click("Refresh"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Refreshing dialogs and contacts…") {
		t.Fatalf("expected refresh overlay; texts=%q", tt.Texts())
	}

	// Sign Out remains usable during refresh.
	if err := tt.Click("Sign Out"); err != nil {
		t.Fatal(err)
	}
	waitForText(t, tt, "TeleTidy")

	// Release stale refresh and ensure we remain on Connect screen.
	close(gate)
	for range 10 {
		tt.Advance(16 * time.Millisecond)
		time.Sleep(5 * time.Millisecond)
	}
	if !tt.HasText("TeleTidy") || tt.HasText("Bot (1)") {
		t.Fatalf("expected stale refresh to be ignored after Sign Out; texts=%q", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}

func TestConnectWithBuiltinCredentialsHidesAPIFieldsAndDoesNotPersistBuiltin(t *testing.T) {
	store := cleaner.NewFileSettingsStore(filepath.Join(t.TempDir(), "teletidy.settings.json"))
	svc := &mockService{
		connectState: telegram.AuthNeedCode,
	}
	model := app.NewModel(app.Options{
		Service:       svc,
		SettingsStore: store,
		Credentials: cleaner.Credentials{
			Phone: "+15551234567",
		},
		BuiltinCredentials: cleaner.Credentials{
			APIID:   "99999",
			APIHash: "builtin_secret_hash",
		},
	})
	tt := ui.NewTester(model.View(), 760, 720)

	if tt.HasText("API ID") || tt.HasText("API Hash") {
		t.Fatalf("expected API ID / API Hash fields to be hidden on Connect when builtin credentials exist; texts=%q", tt.Texts())
	}
	if !tt.HasText("Phone Number") {
		t.Fatalf("expected Phone Number field on Connect; texts=%q", tt.Texts())
	}

	if err := tt.Click("Connect"); err != nil {
		t.Fatal(err)
	}
	waitForText(t, tt, "Verification Code")

	svc.mu.Lock()
	gotCreds := svc.lastCreds
	svc.mu.Unlock()
	if gotCreds.APIID != "99999" || gotCreds.APIHash != "builtin_secret_hash" || gotCreds.Phone != "+15551234567" {
		t.Fatalf("expected Connect to receive builtin credentials, got %+v", gotCreds)
	}

	saved, err := store.Load()
	if err != nil {
		t.Fatalf("load saved settings: %v", err)
	}
	if saved.Phone != "+15551234567" {
		t.Fatalf("expected phone to be persisted, got %+v", saved)
	}
	if saved.APIID != "" || saved.APIHash != "" {
		t.Fatalf("expected builtin API credentials NOT to be persisted to disk, got %+v", saved)
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}

func TestSettingsAdvancedCollapsibleWithBuiltinCredentials(t *testing.T) {
	store := cleaner.NewFileSettingsStore(filepath.Join(t.TempDir(), "teletidy.settings.json"))
	model := app.NewModel(app.Options{
		Service:       &mockService{},
		SettingsStore: store,
		BuiltinCredentials: cleaner.Credentials{
			APIID:   "99999",
			APIHash: "builtin_secret_hash",
		},
		InitialItems: sampleItems(),
		StartOnMain:  true,
	})
	tt := ui.NewTester(model.View(), 760, 720)

	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	// Collapsed by default when built-in credentials exist and no custom override is saved.
	if !tt.HasText("▸ Advanced Settings (Optional)") {
		t.Fatalf("expected collapsed Advanced Settings toggle; texts=%q", tt.Texts())
	}
	if tt.HasText("API ID") || tt.HasText("API Hash") {
		t.Fatalf("expected API fields to be hidden while Advanced Settings is collapsed; texts=%q", tt.Texts())
	}

	if err := tt.Click("▸ Advanced Settings (Optional)"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("▾ Advanced Settings (Optional)") {
		t.Fatalf("expected expanded Advanced Settings toggle; texts=%q", tt.Texts())
	}
	if !tt.HasText("API ID") || !tt.HasText("API Hash") {
		t.Fatalf("expected API ID / API Hash fields after expanding Advanced Settings; texts=%q", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}
