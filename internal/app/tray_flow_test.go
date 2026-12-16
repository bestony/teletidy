package app_test

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"teletidy/internal/app"
	"teletidy/internal/cleaner"
	"teletidy/locales"
)

type stubDesktopController struct {
	mu              sync.Mutex
	visible         bool
	focused         bool
	hideCalls       int
	showCalls       int
	progressUpdates []app.TaskProgress
	notices         []app.CompletionNotice
}

func newStubDesktopController(visible, focused bool) *stubDesktopController {
	return &stubDesktopController{
		visible: visible,
		focused: focused,
	}
}

func (d *stubDesktopController) HideToTray() {
	d.mu.Lock()
	d.hideCalls++
	d.visible = false
	d.focused = false
	d.mu.Unlock()
}

func (d *stubDesktopController) ShowFromTray() {
	d.mu.Lock()
	d.showCalls++
	d.visible = true
	d.focused = true
	d.mu.Unlock()
}

func (d *stubDesktopController) IsMainWindowVisible() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.visible
}

func (d *stubDesktopController) IsMainWindowFocused() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.focused
}

func (d *stubDesktopController) UpdateTaskProgress(progress app.TaskProgress) {
	d.mu.Lock()
	d.progressUpdates = append(d.progressUpdates, progress)
	d.mu.Unlock()
}

func (d *stubDesktopController) NotifyCleanupComplete(notice app.CompletionNotice) {
	d.mu.Lock()
	d.notices = append(d.notices, notice)
	d.mu.Unlock()
}

func (d *stubDesktopController) snapshot() (hideCalls int, progress []app.TaskProgress, notices []app.CompletionNotice) {
	d.mu.Lock()
	defer d.mu.Unlock()
	p := append([]app.TaskProgress(nil), d.progressUpdates...)
	n := append([]app.CompletionNotice(nil), d.notices...)
	return d.hideCalls, p, n
}

type gatedDeleteService struct {
	mockService
	deleteStarted chan struct{}
	deleteGate    chan struct{}
}

func (s *gatedDeleteService) DeleteBotHistory(ctx context.Context, userID int64, accessHash int64) error {
	if s.deleteStarted != nil {
		select {
		case s.deleteStarted <- struct{}{}:
		default:
		}
	}
	if s.deleteGate != nil {
		select {
		case <-s.deleteGate:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return s.mockService.DeleteBotHistory(ctx, userID, accessHash)
}

func TestExecuteAutoHidesToTrayAndNotifiesOnCompletion(t *testing.T) {
	svc := &mockService{}
	desktop := newStubDesktopController(true, true)
	model := app.NewModel(app.Options{
		Service:           svc,
		DesktopController: desktop,
		AppName:           "TeleTidy",
		InitialItems:      sampleItems(),
		StartOnMain:       true,
	})
	tt := ui.NewTester(model.View(), 920, 680)

	if err := tt.Click("🤖 Bot1 @b1"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Execute"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Confirm"); err != nil {
		t.Fatal(err)
	}

	waitForText(t, tt, "Deleted bot chats: 1")

	hideCalls, progress, notices := desktop.snapshot()
	if hideCalls != 1 {
		t.Fatalf("expected HideToTray to be called once, got %d", hideCalls)
	}
	if len(progress) < 2 {
		t.Fatalf("expected multiple progress updates, got %d", len(progress))
	}
	if !progress[0].Running || progress[0].Total != 1 {
		t.Fatalf("expected initial progress running with total=1, got %+v", progress[0])
	}
	if last := progress[len(progress)-1]; last.Running {
		t.Fatalf("expected final progress Running=false, got %+v", last)
	}
	if len(notices) != 1 {
		t.Fatalf("expected 1 completion notification, got %d", len(notices))
	}
	if !strings.Contains(notices[0].Title, "TeleTidy") {
		t.Fatalf("expected notification title to contain app name, got %q", notices[0].Title)
	}
	if !strings.Contains(notices[0].Body, "Deleted bot chats: 1") {
		t.Fatalf("expected notification body to include cleanup summary, got %q", notices[0].Body)
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}

func TestExecuteSkipsAutoHideAndNotificationWhenDisabledAndActive(t *testing.T) {
	store := cleaner.NewFileSettingsStore(filepath.Join(t.TempDir(), "settings.json"))
	svc := &mockService{}
	desktop := newStubDesktopController(true, true)
	model := app.NewModel(app.Options{
		Service:           svc,
		SettingsStore:     store,
		DesktopController: desktop,
		InitialItems:      sampleItems(),
		StartOnMain:       true,
	})
	tt := ui.NewTester(model.View(), 920, 680)

	// Toggle off "Hide to tray after starting" right in the footer.
	if err := tt.Click(locales.In("en").OptionHideToTrayOnRun()); err != nil {
		t.Fatalf("toggle auto-hide checkbox: %v", err)
	}
	tt.Advance(16 * time.Millisecond)

	saved, err := store.Load()
	if err != nil {
		t.Fatalf("load saved settings: %v", err)
	}
	if saved.ShouldHideToTrayOnRun() {
		t.Fatal("expected HideToTrayOnRun=false to be persisted after unchecking")
	}

	if err := tt.Click("🤖 Bot1 @b1"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Execute"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Confirm"); err != nil {
		t.Fatal(err)
	}
	waitForText(t, tt, "Deleted bot chats: 1")

	hideCalls, _, notices := desktop.snapshot()
	if hideCalls != 0 {
		t.Fatalf("expected HideToTray not to be called, got %d", hideCalls)
	}
	if len(notices) != 0 {
		t.Fatalf("expected no notification when window is visible and focused, got %d", len(notices))
	}
}

func TestExecuteNotifiesWhenWindowUnfocusedEvenIfVisible(t *testing.T) {
	svc := &mockService{}
	desktop := newStubDesktopController(true, false)
	model := app.NewModel(app.Options{
		Service:           svc,
		DesktopController: desktop,
		HideToTrayOnRun:   cleaner.BoolPtr(false),
		InitialItems:      sampleItems(),
		StartOnMain:       true,
	})
	tt := ui.NewTester(model.View(), 920, 680)

	if err := tt.Click("🤖 Bot1 @b1"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Execute"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Confirm"); err != nil {
		t.Fatal(err)
	}
	waitForText(t, tt, "Deleted bot chats: 1")

	hideCalls, _, notices := desktop.snapshot()
	if hideCalls != 0 {
		t.Fatalf("expected HideToTray not to be called, got %d", hideCalls)
	}
	if len(notices) != 1 {
		t.Fatalf("expected 1 notification when window is unfocused, got %d", len(notices))
	}
}

func TestManualHideToTrayButtonWhileRunning(t *testing.T) {
	svc := &gatedDeleteService{
		deleteStarted: make(chan struct{}, 1),
		deleteGate:    make(chan struct{}),
	}
	desktop := newStubDesktopController(true, true)
	model := app.NewModel(app.Options{
		Service:           svc,
		DesktopController: desktop,
		HideToTrayOnRun:   cleaner.BoolPtr(false),
		InitialItems:      sampleItems(),
		StartOnMain:       true,
	})
	tt := ui.NewTester(model.View(), 920, 680)

	if err := tt.Click("🤖 Bot1 @b1"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Execute"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Confirm"); err != nil {
		t.Fatal(err)
	}

	select {
	case <-svc.deleteStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for cleanup to start")
	}
	tt.Advance(16 * time.Millisecond)

	if err := tt.Click(locales.In("en").BtnHideToTray()); err != nil {
		t.Fatalf("click manual Hide to Tray button: %v", err)
	}

	close(svc.deleteGate)
	waitForText(t, tt, "Deleted bot chats: 1")

	hideCalls, _, notices := desktop.snapshot()
	if hideCalls != 1 {
		t.Fatalf("expected 1 manual HideToTray call, got %d", hideCalls)
	}
	if len(notices) != 1 {
		t.Fatalf("expected completion notification after manual hide, got %d", len(notices))
	}
}

func TestSettingsPersistsHideToTrayPreference(t *testing.T) {
	store := cleaner.NewFileSettingsStore(filepath.Join(t.TempDir(), "settings.json"))
	model := app.NewModel(app.Options{
		Service:       &mockService{},
		SettingsStore: store,
		InitialItems:  sampleItems(),
		StartOnMain:   true,
	})
	tt := ui.NewTester(model.View(), 920, 680)

	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(locales.In("en").OptionHideToTrayOnRun()); err != nil {
		t.Fatalf("toggle HideToTrayOnRun in settings: %v", err)
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}

	if model.HideToTrayOnRun() {
		t.Fatal("expected Model.HideToTrayOnRun() to be false after saving Settings")
	}
	saved, err := store.Load()
	if err != nil {
		t.Fatalf("load saved settings: %v", err)
	}
	if saved.ShouldHideToTrayOnRun() {
		t.Fatal("expected SettingsStore to persist HideToTrayOnRun=false")
	}
}
