package app

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"teletidy/internal/cleaner"
	"teletidy/internal/logstore"
	"teletidy/internal/telegram"
	"teletidy/locales"
)

// Screen identifies the currently active screen of the application.
type Screen int

const (
	ScreenConnect Screen = iota
	ScreenCode
	ScreenPassword
	ScreenLoading
	ScreenMain
	ScreenSettings
)

// RowState holds an item along with its per-row reactive checkbox and disabled signals.
type RowState struct {
	Item     cleaner.Item
	Checked  *ui.Signal[bool]
	Disabled *ui.Signal[bool]
}

// LocaleController decouples the UI from mygo.App's main-thread locale APIs
// so Settings can be tested deterministically without starting mygo.App.Run().
type LocaleController interface {
	ChosenLocale() string
	Languages() []string
	SetLocale(tag string)
}

// Model holds all reactive UI state and coordinates background Telegram operations.
type Model struct {
	service          telegram.Service
	settingsStore    cleaner.SettingsStore
	localeController LocaleController
	desktop          DesktopController
	updater          UpdateController
	appName          string
	logger           *slog.Logger

	sessionPath        string
	builtinCreds       cleaner.Credentials
	hasBuiltinCreds    bool
	autoConnect        bool
	autoConnectStarted bool

	// Screen and auth state
	screen        *ui.Signal[Screen]
	apiID         *ui.Signal[string]
	apiHash       *ui.Signal[string]
	phone         *ui.Signal[string]
	codeInput     *ui.Signal[string]
	passwordInput *ui.Signal[string]
	authBusy      *ui.Signal[bool]
	authError     *ui.Signal[string]
	loadingText   *ui.Signal[string]

	// Settings draft state
	settingsReturnScreen Screen
	settingsAPIID        *ui.Signal[string]
	settingsAPIHash      *ui.Signal[string]
	settingsPhone        *ui.Signal[string]
	settingsHideToTray   *ui.Signal[bool]
	settingsError        *ui.Signal[string]
	settingsNotice       *ui.Signal[string]

	// Desktop tray preference
	hideToTrayOnRun *ui.Signal[bool]

	// Updater preferences and status
	updateAutoChecks       *ui.Signal[bool]
	updateAutoDownloads    *ui.Signal[bool]
	updateAvailableVersion *ui.Signal[string]
	updateLastCheck        *ui.Signal[time.Time]

	// Main cleaner state
	activeTab        *ui.Signal[int]
	sortIndex        *ui.Signal[int]
	restrictedFilter *ui.Signal[cleaner.RestrictedFilter]
	searchQuery      *ui.Signal[string]
	rowsByCat        map[cleaner.Category]*ui.Signal[[]*RowState]
	lastAnchor       map[cleaner.Category]int

	// Execution progress state
	isRunning       *ui.Signal[bool]
	isRefreshing    *ui.Signal[bool]
	refreshGen      uint64
	progressVisible *ui.Signal[bool]
	progressRatio   *ui.Signal[float64]
	progressText    *ui.Signal[string]

	// Confirmation and completion dialogs
	confirmOpen        *ui.Signal[bool]
	confirmTitle       *ui.Signal[string]
	confirmMessage     *ui.Signal[string]
	confirmDestructive *ui.Signal[bool]
	pendingRunCat      cleaner.Category
	pendingRunItems    []*RowState

	resultOpen    *ui.Signal[bool]
	resultTitle   *ui.Signal[string]
	resultMessage *ui.Signal[string]

	// Cancellation for in-flight background work
	bgCtx    context.Context
	bgCancel context.CancelFunc
}

// Options configures a new Model.
type Options struct {
	Service            telegram.Service
	SettingsStore      cleaner.SettingsStore
	LocaleController   LocaleController
	DesktopController  DesktopController
	UpdateController   UpdateController
	AppName            string
	Credentials        cleaner.Credentials
	BuiltinCredentials cleaner.Credentials
	HideToTrayOnRun    *bool
	InitialItems       []cleaner.Item
	StartOnMain        bool
	AutoConnect        bool
	Logger             *slog.Logger
}

// NewModel constructs a Model with initialized signals.
func NewModel(opts Options) *Model {
	logger := opts.Logger
	if logger == nil {
		logger = slog.Default()
	}
	appName := strings.TrimSpace(opts.AppName)
	if appName == "" {
		appName = "TeleTidy"
	}
	bgCtx, bgCancel := context.WithCancel(context.Background())

	saved := cleaner.Settings{
		APIID:           opts.Credentials.APIID,
		APIHash:         opts.Credentials.APIHash,
		Phone:           opts.Credentials.Phone,
		HideToTrayOnRun: opts.HideToTrayOnRun,
	}.Normalized()

	builtin := cleaner.Credentials{
		APIID:   strings.TrimSpace(opts.BuiltinCredentials.APIID),
		APIHash: strings.TrimSpace(opts.BuiltinCredentials.APIHash),
	}
	hasBuiltin := builtin.HasAPICredentials()
	effective, _ := cleaner.ResolveCredentials(
		saved,
		cleaner.Credentials{SessionPath: opts.Credentials.SessionPath},
		builtin,
	)

	hideToTray := saved.ShouldHideToTrayOnRun()
	autoConnect := opts.AutoConnect && !opts.StartOnMain && effective.HasComplete()

	initialScreen := ScreenConnect
	initialLoadingText := locales.LoadingDialogs()
	if opts.StartOnMain {
		initialScreen = ScreenMain
	} else if autoConnect {
		initialScreen = ScreenLoading
		initialLoadingText = locales.LoadingConnecting()
	}

	var initialUpdateState UpdateState
	if opts.UpdateController != nil {
		initialUpdateState = opts.UpdateController.State()
	}

	m := &Model{
		service:              opts.Service,
		settingsStore:        opts.SettingsStore,
		localeController:     opts.LocaleController,
		desktop:              opts.DesktopController,
		updater:              opts.UpdateController,
		appName:              appName,
		logger:               logger,
		sessionPath:          opts.Credentials.SessionPath,
		builtinCreds:         builtin,
		hasBuiltinCreds:      hasBuiltin,
		autoConnect:          autoConnect,
		screen:               ui.NewSignal(initialScreen),
		apiID:                ui.NewSignal(saved.APIID),
		apiHash:              ui.NewSignal(saved.APIHash),
		phone:                ui.NewSignal(saved.Phone),
		codeInput:            ui.NewSignal(""),
		passwordInput:        ui.NewSignal(""),
		authBusy:             ui.NewSignal(false),
		authError:            ui.NewSignal(""),
		loadingText:          ui.NewSignal(initialLoadingText),
		settingsReturnScreen: ScreenConnect,
		settingsAPIID:        ui.NewSignal(saved.APIID),
		settingsAPIHash:      ui.NewSignal(saved.APIHash),
		settingsPhone:        ui.NewSignal(saved.Phone),
		settingsHideToTray:   ui.NewSignal(hideToTray),
		settingsError:        ui.NewSignal(""),
		settingsNotice:       ui.NewSignal(""),
		hideToTrayOnRun:        ui.NewSignal(hideToTray),
		updateAutoChecks:       ui.NewSignal(initialUpdateState.AutomaticChecks),
		updateAutoDownloads:    ui.NewSignal(initialUpdateState.AutomaticDownloads),
		updateAvailableVersion: ui.NewSignal(initialUpdateState.AvailableVersion),
		updateLastCheck:        ui.NewSignal(initialUpdateState.LastCheck),
		activeTab:              ui.NewSignal(0),
		sortIndex:          ui.NewSignal(0),
		restrictedFilter:   ui.NewSignal(cleaner.FilterAll),
		searchQuery:        ui.NewSignal(""),
		rowsByCat:          make(map[cleaner.Category]*ui.Signal[[]*RowState], len(cleaner.Tabs)),
		lastAnchor:         make(map[cleaner.Category]int, len(cleaner.Tabs)),
		isRunning:          ui.NewSignal(false),
		isRefreshing:       ui.NewSignal(false),
		progressVisible:    ui.NewSignal(false),
		progressRatio:      ui.NewSignal(0.0),
		progressText:       ui.NewSignal(""),
		confirmOpen:        ui.NewSignal(false),
		confirmTitle:       ui.NewSignal(locales.DialogConfirm()),
		confirmMessage:     ui.NewSignal(""),
		confirmDestructive: ui.NewSignal(false),
		resultOpen:         ui.NewSignal(false),
		resultTitle:        ui.NewSignal(locales.DialogDoneTitle()),
		resultMessage:      ui.NewSignal(""),
		bgCtx:              bgCtx,
		bgCancel:           bgCancel,
	}

	for _, tab := range cleaner.Tabs {
		m.rowsByCat[tab.Category] = ui.NewSignalFunc([]*RowState(nil), rowSliceEqual)
		m.lastAnchor[tab.Category] = -1
	}

	if len(opts.InitialItems) > 0 {
		m.SetItems(opts.InitialItems)
	}

	return m
}

func rowSliceEqual(a, b []*RowState) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Dispose cancels in-flight background tasks and closes the Telegram service.
func (m *Model) Dispose() {
	m.bgCancel()
	if m.service != nil {
		_ = m.service.Close()
	}
}

// IsRunning reports whether a cleanup task is currently executing.
func (m *Model) IsRunning() bool {
	return m.isRunning.Peek()
}

// HideToTrayOnRun reports whether cleanup execution automatically hides the main window to tray.
func (m *Model) HideToTrayOnRun() bool {
	return m.hideToTrayOnRun.Peek()
}

// SetHideToTrayOnRun updates and persists the auto-hide-to-tray preference.
func (m *Model) SetHideToTrayOnRun(enabled bool) {
	m.hideToTrayOnRun.Set(enabled)
	m.settingsHideToTray.Set(enabled)
	m.persistHideToTrayPreference(enabled)
}

func (m *Model) persistHideToTrayPreference(enabled bool) {
	m.logger.Info("hide_to_tray_preference_changed", "enabled", enabled)
	if m.settingsStore == nil {
		return
	}
	cfg, err := m.settingsStore.Load()
	if err != nil {
		m.logger.Warn("settings_load_before_tray_save_failed", "error", err)
		cfg = cleaner.Settings{
			APIID:   m.apiID.Peek(),
			APIHash: m.apiHash.Peek(),
			Phone:   m.phone.Peek(),
		}
	}
	cfg.HideToTrayOnRun = cleaner.BoolPtr(enabled)
	if err := m.settingsStore.Save(cfg); err != nil {
		m.logger.Warn("hide_to_tray_preference_save_failed", "error", err)
	}
}

// HideWindowToTray hides the main window to the system tray if a DesktopController is configured.
func (m *Model) HideWindowToTray() {
	if m.desktop == nil {
		return
	}
	m.logger.Info("window_hidden_to_tray", "reason", "user_action", "running", m.isRunning.Peek())
	m.desktop.HideToTray()
}

// CurrentCategory returns the Category of the currently active tab (reactive).
func (m *Model) CurrentCategory() cleaner.Category {
	idx := m.activeTab.Get()
	if idx < 0 || idx >= len(cleaner.Tabs) {
		return cleaner.Tabs[0].Category
	}
	return cleaner.Tabs[idx].Category
}

// CurrentSortMode returns the currently selected SortMode (reactive).
func (m *Model) CurrentSortMode() cleaner.SortMode {
	idx := m.sortIndex.Get()
	if idx < 0 || idx >= len(cleaner.SortOptions) {
		return cleaner.SortDefault
	}
	return cleaner.SortOptions[idx].Mode
}

// SetItems replaces all tab rows with the given classified items.
func (m *Model) SetItems(items []cleaner.Item) {
	grouped := cleaner.GroupItemsByCategory(items)
	for _, tab := range cleaner.Tabs {
		catItems := grouped[tab.Category]
		rows := make([]*RowState, len(catItems))
		for i, item := range catItems {
			rows[i] = &RowState{
				Item:     item,
				Checked:  ui.NewSignal(false),
				Disabled: ui.NewSignal(false),
			}
		}
		m.rowsByCat[tab.Category].Set(rows)
		m.lastAnchor[tab.Category] = -1
	}
}

// SetRestrictedFilter updates the active Restricted tab platform filter and resets its shift anchor.
func (m *Model) SetRestrictedFilter(filter cleaner.RestrictedFilter) {
	if m.isRunning.Peek() || m.isRefreshing.Peek() {
		return
	}
	m.restrictedFilter.Set(filter)
	m.lastAnchor[cleaner.CategoryRestricted] = -1
	m.logger.Debug("restricted_filter_applied", "mode", filter)
}

// RestrictedFilterCount returns the number of restricted items matching filter (reactive).
func (m *Model) RestrictedFilterCount(filter cleaner.RestrictedFilter) int {
	rows := m.rowsByCat[cleaner.CategoryRestricted].Get()
	n := 0
	for _, r := range rows {
		if cleaner.MatchesRestrictedFilter(r.Item, filter) {
			n++
		}
	}
	return n
}

// isItemVisibleInTab reports whether an item passes tab-level filters (reactive).
func (m *Model) isItemVisibleInTab(cat cleaner.Category, item cleaner.Item) bool {
	if cat == cleaner.CategoryRestricted {
		return cleaner.MatchesRestrictedFilter(item, m.restrictedFilter.Get())
	}
	return true
}

// VisibleRows returns the sorted and filtered rows for the given category.
// Reads signals reactively so it can be called inside a Memo or binding.
func (m *Model) VisibleRows(cat cleaner.Category) []*RowState {
	base := m.rowsByCat[cat].Get()
	if len(base) == 0 {
		return nil
	}

	mode := m.CurrentSortMode()
	query := strings.ToLower(strings.TrimSpace(m.searchQuery.Get()))

	// Sort using cleaner.SortItems on the underlying items while preserving *RowState identity.
	byID := make(map[int64]*RowState, len(base))
	rawItems := make([]cleaner.Item, len(base))
	for i, r := range base {
		byID[r.Item.ID] = r
		rawItems[i] = r.Item
	}
	sorted := cleaner.SortItems(rawItems, mode)

	out := make([]*RowState, 0, len(sorted))
	for _, item := range sorted {
		if !m.isItemVisibleInTab(cat, item) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(item.Name), query) {
			continue
		}
		if r, ok := byID[item.ID]; ok {
			out = append(out, r)
		}
	}
	return out
}

// peekVisibleRows computes the current sorted/filtered rows without tracking signals (for handlers).
func (m *Model) peekVisibleRows(cat cleaner.Category) []*RowState {
	return ui.Untrack(func() []*RowState {
		return m.VisibleRows(cat)
	})
}

// ResetAnchors clears Shift+Click anchors across all tabs (called when sort or filter changes).
func (m *Model) ResetAnchors() {
	for _, tab := range cleaner.Tabs {
		m.lastAnchor[tab.Category] = -1
	}
}

// ToggleRow handles clicking a row checkbox, including Shift+Click range selection.
func (m *Model) ToggleRow(cat cleaner.Category, itemID int64, shiftHeld bool) {
	if m.isRunning.Peek() || m.isRefreshing.Peek() {
		return
	}
	visible := m.peekVisibleRows(cat)
	idx := -1
	for i, r := range visible {
		if r.Item.ID == itemID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	clicked := visible[idx]
	if clicked.Disabled.Peek() {
		return
	}

	newValue := !clicked.Checked.Peek()
	clicked.Checked.Set(newValue)

	anchor := m.lastAnchor[cat]
	if shiftHeld && anchor >= 0 && anchor < len(visible) {
		targetValue := newValue
		if !visible[anchor].Disabled.Peek() {
			targetValue = visible[anchor].Checked.Peek()
		}
		start, end := anchor, idx
		if start > end {
			start, end = end, start
		}
		for pos := start; pos <= end; pos++ {
			if !visible[pos].Disabled.Peek() {
				visible[pos].Checked.Set(targetValue)
			}
		}
	}

	m.lastAnchor[cat] = idx
}

// SelectAllCurrentTab selects all active visible rows in the current tab.
func (m *Model) SelectAllCurrentTab() {
	if m.isRunning.Peek() || m.isRefreshing.Peek() {
		return
	}
	cat := ui.Untrack(m.CurrentCategory)
	for _, r := range m.peekVisibleRows(cat) {
		if !r.Disabled.Peek() {
			r.Checked.Set(true)
		}
	}
}

// UnselectAllCurrentTab clears selection for all visible rows in the current tab.
func (m *Model) UnselectAllCurrentTab() {
	if m.isRunning.Peek() || m.isRefreshing.Peek() {
		return
	}
	cat := ui.Untrack(m.CurrentCategory)
	for _, r := range m.peekVisibleRows(cat) {
		r.Checked.Set(false)
	}
}

// SelectedCounts returns selected visible item counts per category (reactive).
func (m *Model) SelectedCounts() map[cleaner.Category]int {
	counts := make(map[cleaner.Category]int, len(cleaner.Tabs))
	for _, tab := range cleaner.Tabs {
		rows := m.rowsByCat[tab.Category].Get()
		n := 0
		for _, r := range rows {
			if m.isItemVisibleInTab(tab.Category, r.Item) && r.Checked.Get() {
				n++
			}
		}
		counts[tab.Category] = n
	}
	return counts
}

func localizedTabLabel(cat cleaner.Category) string {
	switch cat {
	case cleaner.CategoryBot:
		return locales.TabBot()
	case cleaner.CategoryChannel:
		return locales.TabChannel()
	case cleaner.CategoryGroup:
		return locales.TabGroup()
	case cleaner.CategoryRestricted:
		return locales.TabRestricted()
	case cleaner.CategoryContact:
		return locales.TabContact()
	default:
		return cleaner.TabLabel(cat)
	}
}

func localizedTabEmptyText(cat cleaner.Category) string {
	switch cat {
	case cleaner.CategoryBot:
		return locales.EmptyNoBots()
	case cleaner.CategoryChannel:
		return locales.EmptyNoChannels()
	case cleaner.CategoryGroup:
		return locales.EmptyNoGroups()
	case cleaner.CategoryRestricted:
		return locales.EmptyNoRestricted()
	case cleaner.CategoryContact:
		return locales.EmptyNoContacts()
	default:
		return locales.EmptyNoItems()
	}
}

func localizedSortLabel(mode cleaner.SortMode) string {
	switch mode {
	case cleaner.SortJoinAsc:
		return locales.SortJoinAsc()
	case cleaner.SortJoinDesc:
		return locales.SortJoinDesc()
	default:
		return locales.SortDefault()
	}
}

func localizedRestrictedFilterLabel(filter cleaner.RestrictedFilter) string {
	switch filter {
	case cleaner.FilterAllPlatform:
		return locales.FilterAllPlatform()
	case cleaner.FilterIOS:
		return locales.FilterIos()
	default:
		return locales.FilterAll()
	}
}

// SummaryText builds the selection summary line (reactive).
func (m *Model) SummaryText() string {
	counts := m.SelectedCounts()
	cat := m.CurrentCategory()
	label := localizedTabLabel(cat)

	parts := make([]string, len(cleaner.Tabs))
	for i, tab := range cleaner.Tabs {
		parts[i] = locales.SummaryCategoryCount(localizedTabLabel(tab.Category), counts[tab.Category])
	}
	return locales.SummaryLine(label, counts[cat], strings.Join(parts, ", "))
}

// RequestExecute validates selection in the current tab and opens the confirmation dialog.
func (m *Model) RequestExecute() {
	if m.isRunning.Peek() || m.isRefreshing.Peek() {
		return
	}
	cat := ui.Untrack(m.CurrentCategory)
	label := localizedTabLabel(cat)

	var selected []*RowState
	for _, r := range m.peekVisibleRows(cat) {
		if r.Checked.Peek() && !r.Disabled.Peek() {
			selected = append(selected, r)
		}
	}

	if len(selected) == 0 {
		m.resultTitle.Set(locales.DialogNoSelectionTitle())
		m.resultMessage.Set(locales.DialogNoSelectionMessage(label))
		m.resultOpen.Set(true)
		return
	}

	m.pendingRunCat = cat
	m.pendingRunItems = selected
	m.confirmTitle.Set(locales.DialogConfirmCleanupTitle())
	if cat == cleaner.CategoryContact {
		m.confirmMessage.Set(locales.DialogConfirmContactMessage(len(selected)))
		m.confirmDestructive.Set(true)
	} else {
		m.confirmMessage.Set(locales.DialogConfirmGeneralMessage(label, len(selected)))
		m.confirmDestructive.Set(true)
	}
	m.confirmOpen.Set(true)
}

func (m *Model) resetProgress() {
	m.progressVisible.Set(false)
	m.progressRatio.Set(0.0)
	m.progressText.Set("")
}

// ConfirmExecute starts the background cleanup for pendingRunItems.
func (m *Model) ConfirmExecute(ctx *ui.Context) {
	if m.isRunning.Peek() || m.isRefreshing.Peek() || len(m.pendingRunItems) == 0 {
		return
	}
	cat := m.pendingRunCat
	label := localizedTabLabel(cat)
	rows := m.pendingRunItems
	m.pendingRunItems = nil

	total := len(rows)
	startingText := locales.ProgressStarting(label, total)
	m.isRunning.Set(true)
	m.progressVisible.Set(true)
	m.progressRatio.Set(0.0)
	m.progressText.Set(startingText)
	m.logger.Info("cleanup_started",
		"category", cat,
		"selected_count", total,
		"hide_to_tray", m.hideToTrayOnRun.Peek(),
	)

	if m.desktop != nil {
		m.desktop.UpdateTaskProgress(TaskProgress{
			Running:     true,
			Category:    cat,
			CategoryLbl: label,
			Done:        0,
			Total:       total,
			StatusText:  startingText,
		})
		if m.hideToTrayOnRun.Peek() {
			m.logger.Info("window_hidden_to_tray", "reason", "cleanup_started", "selected_count", total)
			m.desktop.HideToTray()
		}
	}

	go func() {
		result := cleaner.NewCleanupResult()
		for i, row := range rows {
			if m.bgCtx.Err() != nil {
				break
			}
			idx := i
			itemName := row.Item.Name
			baseProgress := locales.ProgressItem(label, idx+1, total, itemName)
			ctx.Post(func() {
				m.progressText.Set(baseProgress)
				if m.desktop != nil {
					m.desktop.UpdateTaskProgress(TaskProgress{
						Running:     true,
						Category:    cat,
						CategoryLbl: label,
						Done:        idx,
						Total:       total,
						StatusText:  baseProgress,
					})
				}
			})

			itemCtx := cleaner.WithWaitObserver(m.bgCtx, func(notice cleaner.WaitNotice) {
				secs := int(math.Ceil(notice.Duration.Seconds()))
				if secs < 1 {
					secs = 1
				}
				var status string
				if notice.FloodWait {
					status = fmt.Sprintf("%s · FLOOD_WAIT %ds", baseProgress, secs)
				} else {
					status = fmt.Sprintf("%s · rate limit %ds", baseProgress, secs)
				}
				ctx.Post(func() {
					m.progressText.Set(status)
					if m.desktop != nil {
						m.desktop.UpdateTaskProgress(TaskProgress{
							Running:     true,
							Category:    cat,
							CategoryLbl: label,
							Done:        idx,
							Total:       total,
							WaitSeconds: secs,
							FloodWait:   notice.FloodWait,
							StatusText:  status,
						})
					}
				})
			})

			ok := cleaner.ExecuteItem(itemCtx, m.service, row.Item, &result, m.logger)
			doneCount := idx + 1
			targetRow := row
			ctx.Post(func() {
				if ok {
					targetRow.Checked.Set(false)
					targetRow.Disabled.Set(true)
				}
				m.progressRatio.Set(float64(doneCount) / float64(total))
				if m.desktop != nil {
					m.desktop.UpdateTaskProgress(TaskProgress{
						Running:     true,
						Category:    cat,
						CategoryLbl: label,
						Done:        doneCount,
						Total:       total,
						StatusText:  baseProgress,
					})
				}
			})
		}

		canceled := m.bgCtx.Err() != nil
		m.logger.Info("cleanup_completed",
			"category", cat,
			"canceled", canceled,
			"deleted_bots", result.DeletedBots,
			"left_channels", result.LeftChannels,
			"left_groups", result.LeftGroups,
			"left_restricted", result.LeftRestricted,
			"deleted_contacts", result.DeletedContacts,
			"failed", result.Failed,
		)

		ctx.Post(func() {
			summaryLines := formatResultSummary(cat, result)
			joinedOneLine := strings.Join(summaryLines, ", ")
			joinedMulti := strings.Join(summaryLines, "\n")
			m.isRunning.Set(false)
			for _, row := range rows {
				row.Checked.Set(false)
			}
			m.lastAnchor[cat] = -1
			m.resetProgress()
			m.resultTitle.Set(locales.DialogDoneTitle())
			m.resultMessage.Set(joinedMulti)
			m.resultOpen.Set(true)
			m.logger.Debug("cleanup_ui_state_reset",
				"category", cat,
				"cleared_rows", len(rows),
				"failed", result.Failed,
			)

			if m.desktop != nil {
				m.desktop.UpdateTaskProgress(TaskProgress{Running: false})
				if !canceled {
					visible := m.desktop.IsMainWindowVisible()
					focused := m.desktop.IsMainWindowFocused()
					if !visible || !focused {
						notice := CompletionNotice{
							Category: cat,
							Title:    locales.NotificationCleanupCompleteTitle(m.appName),
							Body:     locales.NotificationCleanupCompleteBody(joinedOneLine, m.appName),
							Summary:  joinedOneLine,
							Total:    total,
							Failed:   result.Failed,
						}
						m.logger.Info("cleanup_completion_notification_sent",
							"window_visible", visible,
							"window_focused", focused,
							"total", total,
							"failed", result.Failed,
						)
						m.desktop.NotifyCleanupComplete(notice)
					} else {
						m.logger.Debug("cleanup_completion_notification_skipped",
							"reason", "window_active",
							"total", total,
						)
					}
				}
			}
		})
	}()
}

func formatResultSummary(cat cleaner.Category, result cleaner.CleanupResult) []string {
	var lines []string
	switch cat {
	case cleaner.CategoryBot:
		lines = append(lines, locales.ResultDeletedBots(result.DeletedBots))
	case cleaner.CategoryChannel:
		lines = append(lines, locales.ResultLeftChannels(result.LeftChannels))
	case cleaner.CategoryRestricted:
		lines = append(lines, locales.ResultLeftRestricted(result.LeftRestricted))
	case cleaner.CategoryContact:
		lines = append(lines, locales.ResultDeletedContacts(result.DeletedContacts))
	default:
		lines = append(lines, locales.ResultLeftGroups(result.LeftGroups))
	}
	if result.Failed > 0 {
		lines = append(lines, locales.ResultFailed(result.Failed))
	}
	return lines
}

// OpenSettings navigates to the Settings screen and populates draft fields.
func (m *Model) OpenSettings() {
	if m.isRunning.Peek() || m.authBusy.Peek() {
		return
	}
	cur := m.screen.Peek()
	if cur == ScreenSettings {
		return
	}
	if cur == ScreenMain || cur == ScreenConnect {
		m.settingsReturnScreen = cur
	} else {
		m.settingsReturnScreen = ScreenConnect
	}
	m.settingsAPIID.Set(m.apiID.Peek())
	m.settingsAPIHash.Set(m.apiHash.Peek())
	m.settingsPhone.Set(m.phone.Peek())
	m.settingsHideToTray.Set(m.hideToTrayOnRun.Peek())
	m.SyncUpdateState()
	m.settingsError.Set("")
	m.settingsNotice.Set("")
	m.screen.Set(ScreenSettings)
	m.logger.Debug("settings_opened", "return_screen", m.settingsReturnScreen)
}

// CloseSettings discards unsaved draft edits and returns to the previous screen.
func (m *Model) CloseSettings() {
	m.settingsError.Set("")
	m.settingsNotice.Set("")
	m.screen.Set(m.settingsReturnScreen)
}

// SaveSettings persists the draft credentials to SettingsStore and updates active form signals.
func (m *Model) SaveSettings() error {
	hideToTray := m.settingsHideToTray.Peek()
	cfg := cleaner.Settings{
		APIID:           m.settingsAPIID.Peek(),
		APIHash:         m.settingsAPIHash.Peek(),
		Phone:           m.settingsPhone.Peek(),
		HideToTrayOnRun: cleaner.BoolPtr(hideToTray),
	}.Normalized()

	if m.settingsStore != nil {
		if err := m.settingsStore.Save(cfg); err != nil {
			m.logger.Error("settings_save_failed", "error", err)
			m.settingsNotice.Set("")
			m.settingsError.Set(locales.SettingsSaveFailed(err.Error()))
			return err
		}
	}

	m.apiID.Set(cfg.APIID)
	m.apiHash.Set(cfg.APIHash)
	logstore.RegisterRedactedSecret(cfg.APIHash)
	m.phone.Set(cfg.Phone)
	m.hideToTrayOnRun.Set(hideToTray)
	m.settingsAPIID.Set(cfg.APIID)
	m.settingsAPIHash.Set(cfg.APIHash)
	m.settingsPhone.Set(cfg.Phone)
	m.settingsHideToTray.Set(hideToTray)
	m.settingsError.Set("")
	m.settingsNotice.Set(locales.SettingsSavedNotice())
	effective, credSource := m.effectiveCredentials()
	m.logger.Info("settings_saved",
		"credential_source", credSource,
		"has_complete_credentials", effective.HasComplete(),
		"hide_to_tray_on_run", hideToTray,
	)
	return nil
}

func (m *Model) effectiveCredentials() (cleaner.Credentials, string) {
	return cleaner.ResolveCredentials(
		cleaner.Settings{
			APIID:   m.apiID.Peek(),
			APIHash: m.apiHash.Peek(),
			Phone:   m.phone.Peek(),
		},
		cleaner.Credentials{SessionPath: m.sessionPath},
		m.builtinCreds,
	)
}

func (m *Model) persistCredentials() {
	if m.settingsStore == nil {
		return
	}
	// Persist only user-entered custom overrides and phone number; never write
	// release-bundled built-in API credentials to disk.
	cfg := cleaner.Settings{
		APIID:           m.apiID.Peek(),
		APIHash:         m.apiHash.Peek(),
		Phone:           m.phone.Peek(),
		HideToTrayOnRun: cleaner.BoolPtr(m.hideToTrayOnRun.Peek()),
	}.Normalized()
	if cfg.Phone == "" && !cfg.HasCompleteCredentials() {
		return
	}
	if err := m.settingsStore.Save(cfg); err != nil {
		m.logger.Warn("settings_auto_save_failed", "error", err)
	}
}

// StartAutoConnect kicks off automatic connection once when launched with saved credentials.
func (m *Model) StartAutoConnect(ctx *ui.Context) {
	if !m.autoConnect || m.autoConnectStarted || m.service == nil {
		return
	}
	m.autoConnectStarted = true
	m.logger.Info("auto_connect_started")
	// Defer connect to the next UI tick so signals are never written inside View()'s component body.
	ctx.Post(func() {
		m.connect(ctx, true)
	})
}

// StartConnect connects to Telegram using the credentials entered in the form.
func (m *Model) StartConnect(ctx *ui.Context) {
	m.connect(ctx, false)
}

func (m *Model) connect(ctx *ui.Context, fromAutoConnect bool) {
	if m.authBusy.Peek() || m.service == nil {
		return
	}
	creds, credSource := m.effectiveCredentials()
	logstore.RegisterRedactedSecret(creds.APIHash)
	m.logger.Info("telegram_connect_started",
		"credential_source", credSource,
		"auto_connect", fromAutoConnect,
	)
	m.authBusy.Set(true)
	m.authError.Set("")
	if fromAutoConnect {
		m.loadingText.Set(locales.LoadingConnecting())
		m.screen.Set(ScreenLoading)
	}

	go func() {
		status, err := m.service.Connect(m.bgCtx, creds)
		if err != nil {
			m.logger.Error("telegram_connect_failed", "credential_source", credSource, "reason", err.Error())
		} else {
			m.persistCredentials()
		}
		ctx.Post(func() {
			m.authBusy.Set(false)
			if err != nil {
				m.authError.Set(err.Error())
				if fromAutoConnect {
					m.screen.Set(ScreenConnect)
				}
				return
			}
			switch status {
			case telegram.AuthAuthorized:
				m.LoadItems(ctx)
			case telegram.AuthNeedCode:
				m.codeInput.Set("")
				m.screen.Set(ScreenCode)
			case telegram.AuthNeedPassword:
				m.passwordInput.Set("")
				m.screen.Set(ScreenPassword)
			}
		})
	}()
}

// SubmitCode verifies the Telegram login code.
func (m *Model) SubmitCode(ctx *ui.Context) {
	if m.authBusy.Peek() || m.service == nil {
		return
	}
	code := m.codeInput.Peek()
	m.authBusy.Set(true)
	m.authError.Set("")

	go func() {
		status, err := m.service.SubmitCode(m.bgCtx, code)
		if err != nil {
			m.logger.Error("telegram_code_verification_failed", "reason", err.Error())
		}
		ctx.Post(func() {
			m.authBusy.Set(false)
			if err != nil {
				m.authError.Set(err.Error())
				return
			}
			switch status {
			case telegram.AuthAuthorized:
				m.codeInput.Set("")
				m.LoadItems(ctx)
			case telegram.AuthNeedPassword:
				m.codeInput.Set("")
				m.passwordInput.Set("")
				m.screen.Set(ScreenPassword)
			}
		})
	}()
}

// SubmitPassword verifies the Telegram 2FA cloud password.
func (m *Model) SubmitPassword(ctx *ui.Context) {
	if m.authBusy.Peek() || m.service == nil {
		return
	}
	password := m.passwordInput.Peek()
	m.authBusy.Set(true)
	m.authError.Set("")

	go func() {
		status, err := m.service.SubmitPassword(m.bgCtx, password)
		if err != nil {
			m.logger.Error("telegram_password_verification_failed", "reason", err.Error())
		}
		ctx.Post(func() {
			m.authBusy.Set(false)
			if err != nil {
				m.authError.Set(err.Error())
				return
			}
			if status == telegram.AuthAuthorized {
				m.passwordInput.Set("")
				m.LoadItems(ctx)
			}
		})
	}()
}

// LoadItems fetches dialogs and contacts from Telegram and transitions to ScreenMain.
func (m *Model) LoadItems(ctx *ui.Context) {
	if m.service == nil || m.isRunning.Peek() {
		return
	}
	m.refreshGen++
	gen := m.refreshGen
	m.isRefreshing.Set(false)
	m.loadingText.Set(locales.LoadingDialogsFromTelegram())
	m.screen.Set(ScreenLoading)

	go func() {
		items, err := m.service.FetchItems(m.bgCtx)
		if err != nil {
			m.logger.Error("telegram_fetch_items_failed", "reason", err.Error())
		}
		ctx.Post(func() {
			if gen != m.refreshGen {
				m.logger.Debug("load_items_ignored_stale", "generation", gen)
				return
			}
			if err != nil {
				m.authError.Set(locales.LoadItemsFailed(err.Error()))
				m.screen.Set(ScreenConnect)
				return
			}
			m.SetItems(items)
			m.resetProgress()
			m.screen.Set(ScreenMain)
		})
	}()
}

// RefreshItems reloads dialogs and contacts in place on ScreenMain while covering only the lower area.
func (m *Model) RefreshItems(ctx *ui.Context) {
	if m.service == nil || m.isRunning.Peek() || m.isRefreshing.Peek() {
		return
	}
	m.refreshGen++
	gen := m.refreshGen
	m.loadingText.Set(locales.LoadingRefreshing())
	m.isRefreshing.Set(true)
	m.logger.Info("refresh_started", "generation", gen)

	go func() {
		items, err := m.service.FetchItems(m.bgCtx)
		if err != nil {
			m.logger.Error("telegram_refresh_items_failed", "reason", err.Error())
		}
		ctx.Post(func() {
			if gen != m.refreshGen {
				m.logger.Debug("refresh_ignored_stale", "generation", gen)
				return
			}
			m.isRefreshing.Set(false)
			if err != nil {
				m.resultTitle.Set(locales.RefreshFailedTitle())
				m.resultMessage.Set(locales.RefreshFailedMessage(err.Error()))
				m.resultOpen.Set(true)
				return
			}
			m.SetItems(items)
			m.resetProgress()
			m.logger.Info("refresh_completed", "generation", gen, "item_count", len(items))
		})
	}()
}

// SignOut logs out of Telegram and returns to the Connect screen.
func (m *Model) SignOut(ctx *ui.Context) {
	if m.isRunning.Peek() || m.service == nil {
		return
	}
	m.refreshGen++
	m.isRefreshing.Set(false)
	m.authBusy.Set(true)
	go func() {
		_ = m.service.SignOut(m.bgCtx)
		ctx.Post(func() {
			m.authBusy.Set(false)
			m.SetItems(nil)
			m.resetProgress()
			m.authError.Set("")
			m.screen.Set(ScreenConnect)
		})
	}()
}
