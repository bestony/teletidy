package main

import (
	_ "embed"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"

	"teletidy/internal/app"
	"teletidy/internal/cleaner"
	"teletidy/internal/logstore"
	"teletidy/internal/telegram"
	"teletidy/locales"
)

const (
	appName         = "TeleTidy"
	appWebsiteLabel = "www.teletidy.com"
	appWebsiteURL   = "https://www.teletidy.com"
	appCopyright    = "© 2026 TeleTidy"
)

var appVersion = "1.0.0"

//go:embed resources/icon.png
var appIconPNG []byte

//go:embed resources/tray_icon.png
var trayIconPNG []byte

func main() {
	mygo.App.SetName(appName)
	cwd, _ := os.Getwd()

	logsDir, _ := mygo.App.Path(mygo.PathLogs)
	if logsDir == "" {
		logsDir = filepath.Join(cwd, "logs")
	}
	var (
		logStore *logstore.Store
		logger   *slog.Logger
	)
	if store, err := logstore.Open(logstore.Options{
		Dir:    logsDir,
		Mirror: os.Stderr,
	}); err == nil {
		logStore = store
		defer func() {
			_ = logStore.Close()
		}()
		logger = logStore.Logger()
	} else {
		logger = cleaner.NewLogger()
		logger.Warn("log_store_open_failed", "dir", logsDir, "error", err.Error())
	}
	version := currentAppVersion()
	logger.Info("app_started",
		"version", version,
		"os", runtime.GOOS,
		"arch", runtime.GOARCH,
	)

	setupUpdater(logger, appIconPNG)

	appIcon, iconErr := ui.DecodeBitmap(appIconPNG)
	if iconErr != nil {
		logger.Warn("failed to decode embedded app icon", "error", iconErr)
	}

	userDataDir, _ := mygo.App.Path(mygo.PathUserData)
	envCreds := cleaner.LoadCredentialsFromEnv(
		filepath.Join(cwd, ".env"),
		filepath.Join(userDataDir, ".env"),
	)
	var settingsPath string
	if userDataDir != "" {
		envCreds.SessionPath = filepath.Join(userDataDir, "teletidy.session.json")
		settingsPath = filepath.Join(userDataDir, "teletidy.settings.json")
	} else {
		envCreds.SessionPath = filepath.Join(cwd, "teletidy.session.json")
		settingsPath = filepath.Join(cwd, "teletidy.settings.json")
	}

	settingsStore := cleaner.NewFileSettingsStore(settingsPath)
	savedSettings, settingsErr := settingsStore.Load()
	if settingsErr != nil {
		logger.Warn("failed to load saved settings", "error", settingsErr)
	}
	builtinCreds := cleaner.BuiltinCredentials()
	creds := cleaner.MergeCredentials(savedSettings, envCreds)
	effectiveCreds, credSource := cleaner.ResolveCredentials(savedSettings, envCreds, builtinCreds)
	logstore.RegisterRedactedSecret(builtinCreds.APIHash)
	logstore.RegisterRedactedSecret(creds.APIHash)
	logstore.RegisterRedactedSecret(effectiveCreds.APIHash)
	logger.Info("credentials_loaded",
		"source", credSource,
		"has_builtin", builtinCreds.HasAPICredentials(),
		"has_complete", effectiveCreds.HasComplete(),
	)

	service := telegram.NewService(logger)

	var (
		model       *app.Model
		desktopCtrl *desktopController
		showLogsWin func()
	)
	openSettings := func() {
		if model != nil {
			model.OpenSettings()
		}
		if desktopCtrl != nil {
			desktopCtrl.ShowFromTray()
		}
	}
	checkForUpdates := func() {
		logger.Info("update_check_requested", "source", "tray")
		updater.CheckForUpdates()
	}
	desktopCtrl = newDesktopController(
		logger,
		openSettings,
		checkForUpdates,
		func() {
			if showLogsWin != nil {
				showLogsWin()
			}
		},
		func() {
			mygo.App.Quit()
		},
	)

	model = app.NewModel(app.Options{
		Service:            service,
		SettingsStore:      settingsStore,
		LocaleController:   mygoLocaleController{},
		DesktopController:  desktopCtrl,
		UpdateController:   mygoUpdateController{logger: logger},
		AppName:            appName,
		Credentials:        creds,
		BuiltinCredentials: builtinCreds,
		HideToTrayOnRun:    savedSettings.HideToTrayOnRun,
		AutoConnect:        (savedSettings.Phone != "" || savedSettings.HasCompleteCredentials()) && effectiveCreds.HasComplete(),
		Logger:             logger,
	})
	updater.OnChange(func() {
		model.SyncUpdateState()
	})

	aboutInfo := app.AboutInfo{
		Name:         appName,
		Version:      version,
		WebsiteLabel: appWebsiteLabel,
		WebsiteURL:   appWebsiteURL,
		Copyright:    appCopyright,
		Icon:         appIcon,
	}

	var aboutWin *mygo.Window
	showAboutWindow := func() {
		if aboutWin != nil {
			aboutWin.Show()
			aboutWin.Focus()
			return
		}
		logger.Debug("opening about window", "version", aboutInfo.Version)
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           locales.AboutWindowTitle(appName),
			Width:           320,
			Height:          300,
			TitleBarStyle:   mygo.TitleBarHidden,
			DisableResize:   true,
			DisableMinimize: true,
			DisableMaximize: true,
			Content:         ui.View(app.AboutView(aboutInfo)),
		})
		aboutWin = win
		win.OnClosed(func() {
			if aboutWin == win {
				aboutWin = nil
			}
		})
	}

	var logsWin *mygo.Window
	showLogsWindow := func() {
		if logsWin != nil {
			logsWin.Show()
			logsWin.Focus()
			return
		}
		logger.Debug("opening logs window")
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:     locales.LogsWindowTitle(appName),
			Width:     780,
			Height:    540,
			MinWidth:  560,
			MinHeight: 360,
			StateKey:  "logs",
			Content:   ui.View(app.LogsView(logStore)),
		})
		logsWin = win
		win.OnClosed(func() {
			if logsWin == win {
				logsWin = nil
			}
		})
	}
	showLogsWin = showLogsWindow

	// Keep the process alive in the system tray when windows are hidden or closed.
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows {
			desktopCtrl.ShowFromTray()
		}
	})
	mygo.App.OnNotificationClick(func(id string) {
		logger.Info("app_notification_clicked", "id", id)
		desktopCtrl.ShowFromTray()
	})
	mygo.App.OnBeforeQuit(func(_ *mygo.QuitEvent) {
		desktopCtrl.MarkQuitting()
	})
	mygo.App.OnQuit(func() {
		desktopCtrl.Destroy()
	})

	mygo.App.WhenReady(func() {
		if err := mygo.App.Dock.SetIcon(appIconPNG); err != nil {
			logger.Warn("failed to set dock icon", "error", err)
		}
		desktopCtrl.InitTray(trayIconPNG)
		if runtime.GOOS == "darwin" {
			mygo.App.SetMenu(buildMacMenu(showAboutWindow, openSettings, showLogsWindow))
		}
		mygo.App.OnLocaleChanged(func(lang string) {
			logger.Info("locale_changed", "locale", lang)
			if aboutWin != nil {
				aboutWin.SetTitle(locales.AboutWindowTitle(appName))
			}
			if logsWin != nil {
				logsWin.SetTitle(locales.LogsWindowTitle(appName))
			}
			if runtime.GOOS == "darwin" {
				mygo.App.SetMenu(buildMacMenu(showAboutWindow, openSettings, showLogsWindow))
			}
			desktopCtrl.RefreshLocale()
		})
		mainWin := mygo.NewWindow(mygo.WindowOptions{
			Title:         appName,
			Width:         920,
			Height:        680,
			MinWidth:      720,
			MinHeight:     520,
			TitleBarStyle: mygo.TitleBarHiddenInset,
			StateKey:      "main",
			Content:       ui.View(model.View()),
		})
		desktopCtrl.AttachMainWindow(mainWin)
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func buildLanguageMenuItems() []*mygo.MenuItem {
	chosen := mygo.App.ChosenLocale()
	items := []*mygo.MenuItem{
		{
			ID:      "lang-system",
			Label:   locales.MenuLanguageSystem(),
			Type:    mygo.MenuItemRadio,
			Checked: chosen == "",
			Click:   func(_ *mygo.MenuItem, _ *mygo.Window) { mygo.App.SetLocale("") },
		},
		mygo.Separator(),
	}
	for _, tag := range mygo.App.Languages() {
		langTag := tag
		items = append(items, &mygo.MenuItem{
			ID:      "lang-" + langTag,
			Label:   locales.DisplayName(langTag),
			Type:    mygo.MenuItemRadio,
			Checked: chosen == langTag,
			Click:   func(_ *mygo.MenuItem, _ *mygo.Window) { mygo.App.SetLocale(langTag) },
		})
	}
	return items
}

func buildMacMenu(onAbout, onSettings, onLogs func()) *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{
			Label: appName,
			Submenu: []*mygo.MenuItem{
				{
					ID:    "about",
					Label: locales.MenuAbout(appName),
					Click: func(_ *mygo.MenuItem, _ *mygo.Window) { onAbout() },
				},
				updater.MenuItem(),
				mygo.Separator(),
				{
					ID:          "settings",
					Label:       locales.MenuSettings(),
					Accelerator: "Cmd+,",
					Click:       func(_ *mygo.MenuItem, _ *mygo.Window) { onSettings() },
				},
				{
					ID:      "language",
					Label:   locales.MenuLanguage(),
					Submenu: buildLanguageMenuItems(),
				},
				mygo.Separator(),
				{Role: mygo.RoleServices},
				mygo.Separator(),
				{Role: mygo.RoleHide},
				{Role: mygo.RoleHideOthers},
				{Role: mygo.RoleUnhide},
				mygo.Separator(),
				{Role: mygo.RoleQuit},
			},
		},
		{Role: mygo.RoleFileMenu},
		{Role: mygo.RoleEditMenu},
		{Role: mygo.RoleViewMenu},
		{Role: mygo.RoleWindowMenu},
		{
			Role: mygo.RoleHelp,
			Submenu: []*mygo.MenuItem{
				{
					ID:          "view-logs",
					Label:       locales.MenuViewLogs(),
					Accelerator: "CmdOrCtrl+Shift+L",
					Click:       func(_ *mygo.MenuItem, _ *mygo.Window) { onLogs() },
				},
			},
		},
	})
}

type mygoLocaleController struct{}

func (mygoLocaleController) ChosenLocale() string { return mygo.App.ChosenLocale() }
func (mygoLocaleController) Languages() []string  { return mygo.App.Languages() }
func (mygoLocaleController) SetLocale(tag string) { mygo.App.SetLocale(tag) }
