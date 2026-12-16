package app_test

import (
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"teletidy/internal/app"
	"teletidy/locales"
)

type stubUpdateController struct {
	mu                sync.Mutex
	state             app.UpdateState
	checkCalls        int
	autoChecksCalls   []bool
	autoDownloadCalls []bool
}

func (u *stubUpdateController) CheckForUpdates() {
	u.mu.Lock()
	u.checkCalls++
	u.mu.Unlock()
}

func (u *stubUpdateController) State() app.UpdateState {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.state
}

func (u *stubUpdateController) SetAutomaticChecks(on bool) {
	u.mu.Lock()
	u.state.AutomaticChecks = on
	u.autoChecksCalls = append(u.autoChecksCalls, on)
	u.mu.Unlock()
}

func (u *stubUpdateController) SetAutomaticDownloads(on bool) {
	u.mu.Lock()
	u.state.AutomaticDownloads = on
	u.autoDownloadCalls = append(u.autoDownloadCalls, on)
	u.mu.Unlock()
}

func (u *stubUpdateController) setExternalState(st app.UpdateState) {
	u.mu.Lock()
	u.state = st
	u.mu.Unlock()
}

func TestSettingsUpdaterControlsAndSync(t *testing.T) {
	upd := &stubUpdateController{
		state: app.UpdateState{
			AutomaticChecks:    true,
			AutomaticDownloads: false,
		},
	}

	model := app.NewModel(app.Options{
		Service:          &mockService{},
		UpdateController: upd,
		AppName:          "TeleTidy",
		StartOnMain:      true,
	})
	tt := ui.NewTester(model.View(), 920, 680)
	model.OpenSettings()
	tt.Advance(16 * time.Millisecond)

	if !tt.HasText(locales.SettingsUpdatesTitle()) {
		t.Fatalf("expected Updates section heading %q in Settings", locales.SettingsUpdatesTitle())
	}

	if err := tt.Click(locales.BtnCheckForUpdates()); err != nil {
		t.Fatalf("click Check for Updates: %v", err)
	}
	if upd.checkCalls != 1 {
		t.Fatalf("checkCalls = %d, want 1", upd.checkCalls)
	}

	if err := tt.Click(locales.OptionAutoCheckUpdates()); err != nil {
		t.Fatalf("toggle auto check updates: %v", err)
	}
	if got := upd.State().AutomaticChecks; got {
		t.Fatalf("AutomaticChecks = true, want false after toggle")
	}

	if err := tt.Click(locales.OptionAutoDownloadUpdates()); err != nil {
		t.Fatalf("toggle auto download updates: %v", err)
	}
	if got := upd.State().AutomaticDownloads; !got {
		t.Fatalf("AutomaticDownloads = false, want true after toggle")
	}

	// Simulate an external update check completing and notifying via updater.OnChange.
	checkedAt := time.Date(2026, 12, 16, 23, 30, 0, 0, time.Local)
	prevAutoChecksCalls := len(upd.autoChecksCalls)
	prevAutoDownloadCalls := len(upd.autoDownloadCalls)
	upd.setExternalState(app.UpdateState{
		AutomaticChecks:    true,
		AutomaticDownloads: true,
		AvailableVersion:   "0.2.0",
		LastCheck:          checkedAt,
	})
	model.SyncUpdateState()
	tt.Advance(16 * time.Millisecond)

	if !tt.HasText(locales.UpdateAvailableNotice("0.2.0")) {
		t.Fatalf("expected available version notice %q", locales.UpdateAvailableNotice("0.2.0"))
	}
	wantLastChecked := locales.UpdateLastChecked(checkedAt.Local().Format("2006-01-02 15:04"))
	if !tt.HasText(wantLastChecked) {
		t.Fatalf("expected last checked text %q", wantLastChecked)
	}
	if len(upd.autoChecksCalls) != prevAutoChecksCalls {
		t.Fatalf("SyncUpdateState should not loop back into SetAutomaticChecks (calls: %d -> %d)", prevAutoChecksCalls, len(upd.autoChecksCalls))
	}
	if len(upd.autoDownloadCalls) != prevAutoDownloadCalls {
		t.Fatalf("SyncUpdateState should not loop back into SetAutomaticDownloads (calls: %d -> %d)", prevAutoDownloadCalls, len(upd.autoDownloadCalls))
	}

	if untracked := tt.Untracked(); len(untracked) > 0 {
		t.Fatalf("unexpected untracked signal reads: %v", untracked)
	}
	if staticEffects := tt.StaticEffects(); len(staticEffects) > 0 {
		t.Fatalf("unexpected static effects: %v", staticEffects)
	}
}

func TestSettingsOmitsUpdaterSectionWhenNil(t *testing.T) {
	model := app.NewModel(app.Options{
		Service:     &mockService{},
		AppName:     "TeleTidy",
		StartOnMain: true,
	})
	tt := ui.NewTester(model.View(), 920, 680)
	model.OpenSettings()
	tt.Advance(16 * time.Millisecond)

	if tt.HasText(locales.SettingsUpdatesTitle()) {
		t.Fatalf("did not expect Updates section when UpdateController is nil")
	}
}
