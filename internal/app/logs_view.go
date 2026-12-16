package app

import (
	"strings"
	"sync/atomic"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"teletidy/internal/icons"
	"teletidy/internal/logstore"
	"teletidy/locales"
)

// LogSource is the minimal contract required by LogsView to browse and copy run logs.
type LogSource interface {
	ListSessions() ([]logstore.Session, error)
	ReadSession(id string) (string, error)
	CurrentSessionID() string
	Dir() string
	Subscribe(fn func()) func()
}

var (
	logsRoot = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Position(s.Relative),
		s.Overflow(s.Clip),
		s.Background(colorContentBg),
	)
	logsHeader = s.Of(
		s.Position(s.Absolute),
		s.Top(10),
		s.Left(12),
		s.Right(12),
		s.Radius(20),
		s.Padding(12, 16),
		s.Gap(8),
	)
	logsToolbar = s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(8),
	)
	logsFilterRow = s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(10),
	)
	logsViewport = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(116, 16, 62, 16),
		s.Gap(8),
	)
	logsMonoText = s.Of(
		s.Width(s.Fill),
		s.Font("monospace"),
		s.FontSize(11.5),
		s.TextColor(s.Palette.Text),
	)
	logsFooter = s.Of(
		s.Position(s.Absolute),
		s.Bottom(10),
		s.Left(12),
		s.Right(12),
		s.Radius(16),
		s.Align(s.Center),
		s.Padding(9, 16),
		s.Gap(8),
	)
	logsMetaText = s.Of(
		s.FontSize(11.5),
		s.TextColor(s.Palette.TextMuted),
		s.FontFeatures("tnum"),
	)
	logsStatusBadge = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.TextColor(colorAccent),
	)
)

func sessionsEqual(a, b []logstore.Session) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].Current != b[i].Current || a[i].Size != b[i].Size || !a[i].StartedAt.Equal(b[i].StartedAt) {
			return false
		}
	}
	return true
}

func stringSliceEqual(a, b []string) bool {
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

// LogsView returns the MyGo native UI view function for the Logs viewer window.
func LogsView(source LogSource) func() {
	return func() {
		ctx := ui.Current()

		sessionsSig := ui.NewSignalFunc([]logstore.Session(nil), sessionsEqual)
		selectedID := ui.NewSignal("")
		rawContent := ui.NewSignal("")
		loadError := ui.NewSignal("")
		filterQuery := ui.NewSignal("")
		errorsOnly := ui.NewSignal(false)
		copyFeedback := ui.NewSignal("")

		var cancelFeedback func()
		setCopyFeedback := func(msg string) {
			if cancelFeedback != nil {
				cancelFeedback()
				cancelFeedback = nil
			}
			copyFeedback.Set(msg)
			if msg != "" {
				cancelFeedback = ctx.After(2*time.Second, func() {
					copyFeedback.Set("")
				})
			}
		}

		loadSelectedContent := func(id string) {
			if source == nil || id == "" {
				rawContent.Set("")
				loadError.Set("")
				return
			}
			content, err := source.ReadSession(id)
			if err != nil {
				rawContent.Set("")
				loadError.Set(locales.LogsReadFailed(err.Error()))
				return
			}
			loadError.Set("")
			rawContent.Set(content)
		}

		reloadSessions := func() {
			if source == nil {
				sessionsSig.Set(nil)
				selectedID.Set("")
				rawContent.Set("")
				loadError.Set(locales.LogsStoreUnavailable())
				return
			}
			list, err := source.ListSessions()
			if err != nil {
				loadError.Set(locales.LogsListFailed(err.Error()))
				return
			}
			sessionsSig.Set(list)

			cur := selectedID.Peek()
			found := false
			for _, sess := range list {
				if sess.ID == cur {
					found = true
					break
				}
			}
			if !found {
				if curID := source.CurrentSessionID(); curID != "" {
					selectedID.Set(curID)
					cur = curID
				} else if len(list) > 0 {
					selectedID.Set(list[0].ID)
					cur = list[0].ID
				} else {
					selectedID.Set("")
					cur = ""
				}
			}
			loadSelectedContent(cur)
		}

		reloadSessions()

		// Load file content whenever the user selects a different run.
		ui.Watch(func() string { return selectedID.Get() }, func(next, _ string) {
			loadSelectedContent(next)
		})

		// Live-refresh when new log lines arrive for the active run.
		var refreshQueued atomic.Bool
		var unsub func()
		if source != nil {
			unsub = source.Subscribe(func() {
				if !refreshQueued.CompareAndSwap(false, true) {
					return
				}
				ctx.Post(func() {
					refreshQueued.Store(false)
					if selectedID.Peek() == source.CurrentSessionID() {
						loadSelectedContent(source.CurrentSessionID())
					}
				})
			})
		}

		ui.OnCleanup(func() {
			if unsub != nil {
				unsub()
			}
			if cancelFeedback != nil {
				cancelFeedback()
			}
		})

		sessionIDsMemo := ui.NewMemoFunc(func() []string {
			list := sessionsSig.Get()
			ids := make([]string, len(list))
			for i, sess := range list {
				ids[i] = sess.ID
			}
			return ids
		}, stringSliceEqual)

		sessionLabel := func(id string) string {
			for _, sess := range sessionsSig.Get() {
				if sess.ID == id {
					if sess.Current {
						ts := sess.StartedAt.Format("2006-01-02 15:04:05")
						if sess.StartedAt.IsZero() {
							ts = strings.TrimSuffix(strings.TrimPrefix(sess.ID, "teletidy-"), ".log")
						}
						return locales.LogsCurrentRun(ts)
					}
					return sess.Label()
				}
			}
			if id == "" {
				return locales.LogsNoRuns()
			}
			return id
		}

		filteredMemo := ui.NewMemo(func() string {
			return filterLogContent(rawContent.Get(), filterQuery.Get(), errorsOnly.Get())
		})

		statsMemo := ui.NewMemo(func() string {
			totalLines := countLogLines(rawContent.Get())
			shownLines := countLogLines(filteredMemo.Get())
			var parts []string
			if strings.TrimSpace(filterQuery.Get()) != "" || errorsOnly.Get() {
				parts = append(parts, locales.LogsShowingLines(shownLines, totalLines))
			} else {
				parts = append(parts, locales.LogsTotalLines(totalLines))
			}
			if source != nil && selectedID.Get() == source.CurrentSessionID() {
				parts = append(parts, locales.LogsLiveBadge())
			}
			if source != nil && source.Dir() != "" {
				parts = append(parts, source.Dir())
			}
			return strings.Join(parts, " · ")
		})

		copyLogs := func() {
			text := filteredMemo.Peek()
			if strings.TrimSpace(text) == "" {
				setCopyFeedback(locales.LogsNothingToCopy())
				return
			}
			ctx.WriteClipboardThen(text, func(err error) {
				if err != nil {
					setCopyFeedback(locales.LogsCopyFailed())
					return
				}
				setCopyFeedback(locales.LogsCopied())
			})
		}

		ui.Box().Style(logsRoot).Children(func() {
			// Scrollable monospace log viewer flowing beneath floating glass header & footer
			ui.ScrollView().Style(logsViewport).Children(func() {
				ui.Show(func() bool { return loadError.Get() != "" }, func() {
					ui.Text(loadError).Style(errorBanner)
				})

				ui.Show(
					func() bool { return strings.TrimSpace(filteredMemo.Get()) == "" },
					func() {
						ui.Column().Style(emptyState, s.Gap(10)).Children(func() {
							ui.Image(icons.LayeredInbox).Style(emptyStateIcon)
							ui.Text(func() string {
								if strings.TrimSpace(rawContent.Get()) == "" {
									return locales.LogsEmptyRun()
								}
								return locales.LogsEmptyFilter()
							}).Style(emptyText)
						})
					},
					func() {
						ui.Column().Selectable().Style(s.Width(s.Fill)).Children(func() {
							ui.Text(filteredMemo).Style(logsMonoText)
						})
					},
				)
			})

			// Top and bottom macOS scroll edge effects
			ui.Box().Style(scrollEdgeTop, s.Height(114)).Material(glassTopScrollEdge)
			ui.Box().Style(scrollEdgeBottom, s.Height(56)).Material(glassBottomScrollEdge)

			// Floating Glass Header: Run selector + Refresh + Copy + Filter row
			ui.Column().Style(logsHeader).Material(glassBarMaterial).Children(func() {
				ui.Row().Style(logsToolbar).Children(func() {
					ui.Text(locales.LogsRunLabel).Style(toolbarLabel)
					ui.SelectNamed(selectedID, sessionIDsMemo, sessionLabel).
						Label(locales.LogsRunSelectLabel()).
						Style(s.Grow(1), s.MinWidth(220))
					iconButton(icons.LineRotateCW, locales.BtnRefresh).
						OnClick(reloadSessions)
					iconButton(icons.LineCopy, locales.BtnCopy).
						Disabled(func() bool { return strings.TrimSpace(filteredMemo.Get()) == "" }).
						OnClick(copyLogs)
				})

				ui.Row().Style(logsFilterRow).Children(func() {
					ui.TextInput(filterQuery).
						Search().
						Placeholder(locales.LogsFilterPlaceholder()).
						Style(s.Grow(1))
					ui.Checkbox(errorsOnly, locales.LogsErrorsOnly())
					ui.Show(func() bool { return copyFeedback.Get() != "" }, func() {
						ui.Text(copyFeedback).Style(logsStatusBadge)
					})
				})
			})

			// Floating Glass Footer metadata
			ui.Row().Style(logsFooter).Material(glassBarMaterial).Children(func() {
				ui.Text(statsMemo).Style(logsMetaText)
			})
		})
	}
}

func filterLogContent(raw, query string, errorsOnly bool) string {
	if raw == "" {
		return ""
	}
	trimmedQuery := strings.ToLower(strings.TrimSpace(query))
	if trimmedQuery == "" && !errorsOnly {
		return strings.TrimRight(raw, "\n")
	}

	lines := strings.Split(strings.TrimRight(raw, "\n"), "\n")
	matched := make([]string, 0, len(lines))
	for _, line := range lines {
		if errorsOnly && !isWarnOrErrorLine(line) {
			continue
		}
		if trimmedQuery != "" && !strings.Contains(strings.ToLower(line), trimmedQuery) {
			continue
		}
		matched = append(matched, line)
	}
	return strings.Join(matched, "\n")
}

func isWarnOrErrorLine(line string) bool {
	return strings.Contains(line, "level=WARN") || strings.Contains(line, "level=ERROR")
}

func countLogLines(text string) int {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return 0
	}
	return strings.Count(trimmed, "\n") + 1
}
