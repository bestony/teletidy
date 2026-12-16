package main

import (
	"context"
	"fmt"
	"log/slog"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"teletidy/internal/app"
	"teletidy/locales"
)

const (
	trayID                = "teletidy-main"
	cleanupNotificationID = "teletidy-cleanup-completed"
	notificationTimeout   = 30 * time.Second
)

// desktopController bridges app.Model with MyGo's native tray, window, and notification APIs.
type desktopController struct {
	mu            sync.Mutex
	tray          *mygo.Tray
	mainWin       *mygo.Window
	logger         *slog.Logger
	onSettings     func()
	onCheckUpdates func()
	onLogs         func()
	onQuit         func()
	progress      app.TaskProgress
	windowVisible bool
	quitting      bool
}

func newDesktopController(logger *slog.Logger, onSettings, onCheckUpdates, onLogs, onQuit func()) *desktopController {
	if logger == nil {
		logger = slog.Default()
	}
	return &desktopController{
		logger:         logger,
		onSettings:     onSettings,
		onCheckUpdates: onCheckUpdates,
		onLogs:         onLogs,
		onQuit:         onQuit,
		windowVisible:  true,
	}
}

func (d *desktopController) InitTray(iconPNG []byte) {
	d.mu.Lock()
	menu := d.buildMenuLocked()
	tooltip := formatTrayTooltip(d.progress)
	d.mu.Unlock()

	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:              trayID,
		Icon:            iconPNG,
		IconIsTemplate:  false,
		MonospacedTitle: true,
		ToolTip:         tooltip,
		Menu:            menu,
	})
	if err != nil {
		d.logger.Warn("tray_init_failed", "error", err)
		return
	}

	tray.OnClick(func() {
		d.ShowFromTray()
	})

	d.mu.Lock()
	d.tray = tray
	d.mu.Unlock()
	d.logger.Info("tray_initialized", "id", trayID)
}

func (d *desktopController) AttachMainWindow(win *mygo.Window) {
	d.mu.Lock()
	d.mainWin = win
	d.windowVisible = true
	d.mu.Unlock()

	win.OnShow(func() {
		d.setWindowVisible(true)
	})
	win.OnHide(func() {
		d.setWindowVisible(false)
	})
	win.OnClose(func(e *mygo.CloseEvent) {
		d.mu.Lock()
		quitting := d.quitting
		running := d.progress.Running
		d.mu.Unlock()
		if quitting {
			return
		}
		e.PreventDefault()
		d.logger.Info("window_close_hidden_to_tray", "running", running)
		d.HideToTray()
	})
	d.syncTray()
}

func (d *desktopController) MarkQuitting() {
	d.mu.Lock()
	d.quitting = true
	d.mu.Unlock()
}

func (d *desktopController) Destroy() {
	d.mu.Lock()
	tray := d.tray
	d.tray = nil
	d.mu.Unlock()
	if tray != nil {
		tray.Destroy()
	}
}

func (d *desktopController) setWindowVisible(visible bool) {
	d.mu.Lock()
	if d.windowVisible == visible {
		d.mu.Unlock()
		return
	}
	d.windowVisible = visible
	d.mu.Unlock()
	d.syncTray()
}

// HideToTray hides the main application window while keeping the process and tray icon active.
func (d *desktopController) HideToTray() {
	d.mu.Lock()
	win := d.mainWin
	d.windowVisible = false
	d.mu.Unlock()

	if win != nil {
		win.Hide()
	}
	d.syncTray()
}

// ShowFromTray restores and focuses the main application window.
func (d *desktopController) ShowFromTray() {
	d.mu.Lock()
	win := d.mainWin
	d.windowVisible = true
	d.mu.Unlock()

	if win != nil {
		if win.IsMinimized() {
			win.Restore()
		}
		win.Show()
		win.Focus()
	}
	mygo.App.Focus()
	d.syncTray()
}

// IsMainWindowVisible reports whether the main window is currently visible.
func (d *desktopController) IsMainWindowVisible() bool {
	d.mu.Lock()
	win := d.mainWin
	d.mu.Unlock()
	if win == nil {
		return false
	}
	return win.IsVisible()
}

// IsMainWindowFocused reports whether the main window currently has focus.
func (d *desktopController) IsMainWindowFocused() bool {
	d.mu.Lock()
	win := d.mainWin
	d.mu.Unlock()
	if win == nil {
		return false
	}
	return win.IsFocused()
}

// UpdateTaskProgress refreshes the tray title, tooltip, and status menu item.
func (d *desktopController) UpdateTaskProgress(progress app.TaskProgress) {
	d.mu.Lock()
	d.progress = progress
	d.mu.Unlock()
	d.syncTray()
}

// RefreshLocale rebuilds the tray menu and tooltip in the active application language.
func (d *desktopController) RefreshLocale() {
	d.syncTray()
}

// NotifyCleanupComplete displays a native desktop notification and brings the user back on click.
func (d *desktopController) NotifyCleanupComplete(notice app.CompletionNotice) {
	n := mygo.NewNotification(mygo.NotificationOptions{
		ID:    cleanupNotificationID,
		Title: notice.Title,
		Body:  notice.Body,
	})
	n.OnClick(func() {
		d.logger.Info("cleanup_notification_clicked", "id", n.ID())
		n.Close()
		d.ShowFromTray()
	})

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), notificationTimeout)
		defer cancel()
		if err := n.ShowContext(ctx); err != nil {
			d.logger.Warn("desktop_notification_failed", "id", n.ID(), "error", err)
			return
		}
		d.logger.Info("desktop_notification_delivered", "id", n.ID())
	}()
}

func (d *desktopController) syncTray() {
	d.mu.Lock()
	tray := d.tray
	progress := d.progress
	menu := d.buildMenuLocked()
	d.mu.Unlock()

	if tray == nil {
		return
	}
	if runtime.GOOS == "darwin" {
		tray.SetTitle(formatTrayTitle(progress))
	}
	tray.SetToolTip(formatTrayTooltip(progress))
	tray.SetMenu(menu)
}

func (d *desktopController) buildMenuLocked() *mygo.Menu {
	statusLabel := locales.TrayStatusIdle(appName)
	if d.progress.Running {
		if strings.TrimSpace(d.progress.StatusText) != "" {
			statusLabel = d.progress.StatusText
		} else {
			statusLabel = locales.TrayStatusRunning(d.progress.Done, d.progress.Total)
		}
	}

	var toggleItem *mygo.MenuItem
	if d.windowVisible {
		toggleItem = &mygo.MenuItem{
			ID:    "tray-hide",
			Label: locales.TrayHideWindow(),
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) { d.HideToTray() },
		}
	} else {
		toggleItem = &mygo.MenuItem{
			ID:    "tray-show",
			Label: locales.TrayShowWindow(appName),
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) { d.ShowFromTray() },
		}
	}

	return mygo.NewMenu([]*mygo.MenuItem{
		{
			ID:       "tray-status",
			Label:    statusLabel,
			Disabled: true,
		},
		mygo.Separator(),
		toggleItem,
		{
			ID:       "tray-settings",
			Label:    locales.MenuSettings(),
			Disabled: d.progress.Running,
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				d.ShowFromTray()
				if d.onSettings != nil {
					d.onSettings()
				}
			},
		},
		{
			ID:    "tray-check-updates",
			Label: locales.BtnCheckForUpdates(),
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				if d.onCheckUpdates != nil {
					d.onCheckUpdates()
				}
			},
		},
		{
			ID:    "tray-logs",
			Label: locales.MenuViewLogs(),
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				if d.onLogs != nil {
					d.onLogs()
				}
			},
		},
		mygo.Separator(),
		{
			ID:    "tray-quit",
			Label: locales.TrayQuit(appName),
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				if d.onQuit != nil {
					d.onQuit()
				}
			},
		},
	})
}

func formatTrayTitle(progress app.TaskProgress) string {
	if !progress.Running || progress.Total <= 0 {
		return ""
	}
	if progress.WaitSeconds > 0 {
		return fmt.Sprintf("%d/%d · %ds", progress.Done, progress.Total, progress.WaitSeconds)
	}
	return fmt.Sprintf("%d/%d", progress.Done, progress.Total)
}

func formatTrayTooltip(progress app.TaskProgress) string {
	if !progress.Running {
		return appName
	}
	status := strings.TrimSpace(progress.StatusText)
	if status == "" {
		return fmt.Sprintf("%s — %s", appName, locales.TrayStatusRunning(progress.Done, progress.Total))
	}
	return fmt.Sprintf("%s — %s", appName, status)
}
