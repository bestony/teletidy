package app

import "teletidy/internal/cleaner"

// TaskProgress describes the current cleanup task status for system tray display.
type TaskProgress struct {
	Running     bool
	Category    cleaner.Category
	CategoryLbl string
	Done        int
	Total       int
	WaitSeconds int
	FloodWait   bool
	StatusText  string
}

// CompletionNotice describes a finished cleanup task for desktop notification delivery.
type CompletionNotice struct {
	Category cleaner.Category
	Title    string
	Body     string
	Summary  string
	Total    int
	Failed   int
}

// DesktopController decouples Model from native window, tray, and notification APIs
// so background-tray workflows can be tested deterministically without starting mygo.App.Run().
type DesktopController interface {
	HideToTray()
	ShowFromTray()
	IsMainWindowVisible() bool
	IsMainWindowFocused() bool
	UpdateTaskProgress(progress TaskProgress)
	NotifyCleanupComplete(notice CompletionNotice)
}
