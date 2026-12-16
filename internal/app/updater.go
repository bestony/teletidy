package app

import "time"

// UpdateState holds the user-visible updater preferences and latest check status.
type UpdateState struct {
	AutomaticChecks    bool
	AutomaticDownloads bool
	AvailableVersion   string
	LastCheck          time.Time
}

// UpdateController decouples Model from the global mygo/plugins/updater singleton
// so update preferences and manual checks can be tested deterministically without mygo.App.Run().
type UpdateController interface {
	CheckForUpdates()
	State() UpdateState
	SetAutomaticChecks(on bool)
	SetAutomaticDownloads(on bool)
}

// SyncUpdateState refreshes the model's reactive update signals from the configured UpdateController.
// Call this on the UI thread (for example from updater.OnChange).
func (m *Model) SyncUpdateState() {
	if m.updater == nil {
		return
	}
	st := m.updater.State()
	m.updateAutoChecks.Set(st.AutomaticChecks)
	m.updateAutoDownloads.Set(st.AutomaticDownloads)
	m.updateAvailableVersion.Set(st.AvailableVersion)
	m.updateLastCheck.Set(st.LastCheck)
	m.logger.Debug("updater_state_synced",
		"auto_checks", st.AutomaticChecks,
		"auto_downloads", st.AutomaticDownloads,
		"available_version", st.AvailableVersion,
		"has_last_check", !st.LastCheck.IsZero(),
	)
}

// CheckForUpdates triggers a user-initiated update check via the configured UpdateController.
func (m *Model) CheckForUpdates() {
	if m.updater == nil {
		return
	}
	m.logger.Info("update_check_requested", "source", "settings")
	m.updater.CheckForUpdates()
}
