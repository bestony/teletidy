package main

import (
	"log/slog"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"

	"teletidy/internal/app"
	"teletidy/locales"
)

func currentAppVersion() string {
	if v := strings.TrimSpace(mygo.App.Version()); v != "" {
		return v
	}
	return appVersion
}

func setupUpdater(logger *slog.Logger, iconPNG []byte) {
	if logger == nil {
		logger = slog.Default()
	}

	mygo.Use(updater.New(updater.Options{
		Icon: iconPNG,
		ErrorDetail: func(err error) string {
			logger.Warn("update_check_failed", "error", err)
			return locales.In(mygo.App.Locale()).UpdateCheckFailedDetail()
		},
	}))

	updater.OnInstalled(func() {
		logger.Info("update_installed", "current_version", currentAppVersion())
	})

	logger.Info("updater_initialized",
		"enabled", mygo.Updater.Enabled(),
		"version", currentAppVersion(),
		"auto_checks", updater.AutomaticChecks(),
		"auto_downloads", updater.AutomaticDownloads(),
	)
}

type mygoUpdateController struct {
	logger *slog.Logger
}

func (c mygoUpdateController) CheckForUpdates() {
	if c.logger != nil {
		c.logger.Info("update_check_started")
	}
	updater.CheckForUpdates()
}

func (mygoUpdateController) State() app.UpdateState {
	return app.UpdateState{
		AutomaticChecks:    updater.AutomaticChecks(),
		AutomaticDownloads: updater.AutomaticDownloads(),
		AvailableVersion:   updater.AvailableVersion(),
		LastCheck:          updater.LastCheck(),
	}
}

func (mygoUpdateController) SetAutomaticChecks(on bool) {
	updater.SetAutomaticChecks(on)
}

func (mygoUpdateController) SetAutomaticDownloads(on bool) {
	updater.SetAutomaticDownloads(on)
}
