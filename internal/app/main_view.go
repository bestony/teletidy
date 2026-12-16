package app

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"teletidy/internal/cleaner"
	"teletidy/internal/icons"
	"teletidy/locales"
)

func (m *Model) mainView() {
	ctx := ui.Current()

	// Reset shift-click anchors whenever sort mode or search query changes.
	ui.Watch(func() int { return m.sortIndex.Get() }, func(_, _ int) {
		m.ResetAnchors()
	})
	ui.Watch(func() string { return m.searchQuery.Get() }, func(_, _ string) {
		m.ResetAnchors()
	})
	hideToTrayInitialized := false
	ui.Watch(func() bool { return m.hideToTrayOnRun.Get() }, func(next, prev bool) {
		if !hideToTrayInitialized {
			hideToTrayInitialized = true
			return
		}
		if next == prev {
			return
		}
		m.persistHideToTrayPreference(next)
	})

	visibleMemo := ui.NewMemoFunc(func() []*RowState {
		return m.VisibleRows(m.CurrentCategory())
	}, rowSliceEqual)

	summaryMemo := ui.NewMemo(m.SummaryText)
	lowerBusy := func() bool { return m.isRunning.Get() || m.isRefreshing.Get() }
	titleBar := ctx.TitleBar()

	ui.Row().DragWindow().Style(mainWorkspace, s.Dynamic(func() s.Attr {
		b := titleBar.Get()
		var top float32 = 8
		if b.Right > 0 && b.Height > top {
			top = b.Height
		}
		return s.Padding(top, 8, 8, 8)
	})).Children(func() {
		// Left Floating Glass Navigation Sidebar
		ui.Column().DragWindow().Style(sidebarPane).Material(glassSidebarMaterial).Children(func() {
			ui.Row().DragWindow().Style(
				sidebarBrand,
				s.Align(s.Center),
				s.Gap(8),
				s.Dynamic(func() s.Attr {
					b := titleBar.Get()
					var top float32 = 16
					if b.Bottom > 0 && b.Right == 0 {
						// Clear macOS traffic lights inside the hidden-inset title bar.
						top = max(b.Bottom+6, 16)
					}
					return s.Padding(top, 16, 14, 16)
				}),
			).Children(func() {
				ui.Image(icons.LayeredBroom).Style(sidebarBrandIcon)
				ui.Text("TeleTidy").Style(sidebarBrandTitle)
			})

			ui.Box().Style(hairlineDivider)

			// Category navigation list with live counts and per-category selected indicator
			ui.Column().Style(sidebarNavList).Children(func() {
				for i, tab := range cleaner.Tabs {
					tabIdx := i
					tabCfg := tab
					isActive := func() bool { return m.activeTab.Get() == tabIdx }
					selectedCountMemo := ui.NewMemo(func() int {
						n := 0
						for _, r := range m.rowsByCat[tabCfg.Category].Get() {
							if r.Checked.Get() && !r.Disabled.Get() {
								n++
							}
						}
						return n
					})

					ui.ButtonBase().
						Style(
							sidebarNavItem,
							s.When(isActive, sidebarNavItemActive),
						).
						OnClick(func() {
							m.activeTab.Set(tabIdx)
						}).
						Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
								ui.Image(categoryIcon(tabCfg.Category)).Style(sidebarNavIcon)
								ui.Text(func() string {
									count := len(m.rowsByCat[tabCfg.Category].Get())
									return locales.TabCountLabel(localizedTabLabel(tabCfg.Category), count)
								}).Style(
									sidebarNavLabel,
									s.When(isActive, sidebarNavLabelActive),
								)
								ui.Show(func() bool { return selectedCountMemo.Get() > 0 }, func() {
									ui.Box().Style(sidebarSelectedBadge).Children(func() {
										ui.Text(func() string {
											return fmt.Sprintf("%d", selectedCountMemo.Get())
										}).Style(sidebarSelectedBadgeText)
									})
								})
							})
						})
				}
			})

			ui.Spacer()

			// Utility actions tucked cleanly at the bottom of the sidebar
			ui.Column().Style(sidebarFooter).Children(func() {
				sidebarActionButton(icons.LineSettings, locales.BtnSettings).
					Disabled(m.isRunning).
					OnClick(m.OpenSettings)
				sidebarActionButton(icons.LineLogOut, locales.BtnSignOut).
					Disabled(m.isRunning).
					OnClick(func() { m.SignOut(ctx) })
			})
		})

		// Right Main Content Workspace (list scrolls beneath floating glass header & footer)
		ui.Box().Style(contentPane).Children(func() {
			// Virtualized checklist panel / empty state
			ui.Column().Style(listPanel).Children(func() {
				ui.Show(
					func() bool { return len(visibleMemo.Get()) == 0 },
					func() {
						ui.Column().Style(emptyState, s.Gap(10), s.Dynamic(func() s.Attr {
							var topPad float32 = 122
							if m.CurrentCategory() == cleaner.CategoryRestricted {
								topPad = 164
							}
							var bottomPad float32 = 114
							if m.progressVisible.Get() {
								bottomPad = 182
							}
							return s.Padding(topPad, 24, bottomPad, 24)
						})).Children(func() {
							ui.Image(func() ui.ImageSource {
								if strings.TrimSpace(m.searchQuery.Get()) != "" {
									return icons.LayeredInbox
								}
								return categoryIcon(m.CurrentCategory())
							}).Style(emptyStateIcon)
							ui.Text(func() string {
								if strings.TrimSpace(m.searchQuery.Get()) != "" {
									return locales.EmptyNoMatchingItems()
								}
								cat := m.CurrentCategory()
								if cat == cleaner.CategoryRestricted && len(m.rowsByCat[cat].Get()) > 0 {
									return locales.EmptyNoMatchingRestricted()
								}
								return localizedTabEmptyText(cat)
							}).Style(emptyText)
						})
					},
					func() {
						ui.List(
							visibleMemo,
							func(r *RowState) int64 { return r.Item.ID },
							func(r *RowState, _ ui.ListRow) {
								m.renderItemRow(r)
							},
						).RowHeight(40).Style(
							s.Width(s.Fill),
							s.Grow(1),
							s.Dynamic(func() s.Attr {
								var topPad float32 = 120
								if m.CurrentCategory() == cleaner.CategoryRestricted {
									topPad = 162
								}
								var bottomPad float32 = 114
								if m.progressVisible.Get() {
									bottomPad = 182
								}
								return s.Padding(topPad, 12, bottomPad, 12)
							}),
						)
					},
				)
			})

			// Top and bottom macOS scroll edge effects (no pointer handlers so scroll/clicks pass through)
			ui.Box().Style(s.Dynamic(func() s.Attr {
				var h float32 = 122
				if m.CurrentCategory() == cleaner.CategoryRestricted {
					h = 164
				}
				return s.Of(scrollEdgeTop, s.Height(h))
			})).Material(glassTopScrollEdge)

			ui.Box().Style(s.Dynamic(func() s.Attr {
				var h float32 = 116
				if m.progressVisible.Get() {
					h = 184
				}
				return s.Of(scrollEdgeBottom, s.Height(h))
			})).Material(glassBottomScrollEdge)

			// Floating Glass Footer Bar: summary, optional progress, and selection/execute actions
			ui.Column().Style(footerBar).Material(glassBarMaterial).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(summaryMemo).Style(summaryTextStyle, s.Grow(1), s.Ellipsis("…"))
					ui.Checkbox(m.hideToTrayOnRun, locales.OptionHideToTrayOnRun()).
						Disabled(lowerBusy)
				})

				ui.Show(m.progressVisible, func() {
					ui.Column().Style(progressCard).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
							ui.Text(m.progressText).Style(progressTextStyle, s.Grow(1))
							ui.Show(func() bool { return m.isRunning.Get() && m.desktop != nil }, func() {
								ui.ButtonBase().
									Label(locales.BtnHideToTray).
									Style(glassButton, s.Padding(5, 12)).
									OnClick(m.HideWindowToTray).
									Children(func() {
										ui.Text(locales.BtnHideToTray).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.NoWrap(true), s.MaxLines(1))
									})
							})
						})
						ui.ProgressBar(m.progressRatio).Style(s.Width(s.Fill))
					})
				})

				ui.Row().Style(footerRow).Children(func() {
					iconButton(icons.LineListChecks, locales.BtnSelectAll).
						Disabled(lowerBusy).
						OnClick(m.SelectAllCurrentTab)
					iconButton(icons.LineX, locales.BtnUnselectAll).
						Disabled(lowerBusy).
						OnClick(m.UnselectAllCurrentTab)
					ui.Spacer()
					dangerIconButton(icons.LineTrash, locales.BtnExecute).
						Disabled(lowerBusy).
						OnClick(m.RequestExecute)
				})
			})

			// Refresh blur overlay covering the list and footer while top header stays usable (z-index 10)
			ui.Show(m.isRefreshing, func() {
				ui.Column().
					Style(refreshOverlay).
					Material(glassRefreshBackdrop).
					OnPointer(func(ui.PointerEvent) {}).
					Children(func() {
						ui.Row().Style(refreshOverlayCard).Material(glassCardMaterial).Children(func() {
							dualSpinner(18)
							ui.Text(m.loadingText).Style(loadingStatusText)
						})
					})
			})

			// Top drag strip covering the gap above the floating header so the entire top edge drags the window
			ui.Box().DragWindow().Style(
				s.Position(s.Absolute),
				s.Top(0),
				s.Left(0),
				s.Right(0),
				s.Height(10),
				s.ZIndex(11),
			)

			// Floating Glass Header, Sort Toolbar, and optional Restricted Filter Strip
			ui.Column().DragWindow().Style(contentHeader).Material(glassBarMaterial).Children(func() {
				ui.Row().DragWindow().Style(headerRow).Children(func() {
					ui.Text(locales.MainHeaderTitle).Style(headerTitle)
					ui.Spacer()
					ui.TextInput(m.searchQuery).
						Search().
						Placeholder(locales.MainFilterPlaceholder()).
						ReadOnly(m.isRunning).
						Style(s.Width(210))
					iconButton(icons.LineRotateCW, func() string {
						if m.isRefreshing.Get() {
							return locales.BtnRefreshing()
						}
						return locales.BtnRefresh()
					}).
						Disabled(lowerBusy).
						OnClick(func() { m.RefreshItems(ctx) })
				})

				ui.Row().Style(toolbarRow).Children(func() {
					ui.Text(locales.MainSortLabel).Style(toolbarLabel)
					seg := ui.Segmented(
						m.sortIndex,
						localizedSortLabel(cleaner.SortOptions[0].Mode),
						localizedSortLabel(cleaner.SortOptions[1].Mode),
						localizedSortLabel(cleaner.SortOptions[2].Mode),
					)
					seg.Label(locales.MainSortOrderAccessibility())
					for i := range cleaner.SortOptions {
						seg.Choice(i).Disabled(m.isRunning)
					}
				})

				// Restricted tab platform filter strip
				ui.Show(func() bool { return m.CurrentCategory() == cleaner.CategoryRestricted }, func() {
					ui.Row().Style(filterStrip).Children(func() {
						ui.Text(locales.MainFilterLabel).Style(toolbarLabel)
						ui.Row().Style(s.Gap(6)).Children(func() {
							for _, opt := range cleaner.RestrictedFilterOptions {
								filterOpt := opt
								isSelected := func() bool { return m.restrictedFilter.Get() == filterOpt.Filter }
								ui.ButtonBase().
									Disabled(lowerBusy).
									Style(
										filterPillBase,
										s.When(isSelected, filterPillActive),
									).
									OnClick(func() {
										m.SetRestrictedFilter(filterOpt.Filter)
									}).
									Children(func() {
										ui.Text(func() string {
											count := m.RestrictedFilterCount(filterOpt.Filter)
											return locales.TabCountLabel(localizedRestrictedFilterLabel(filterOpt.Filter), count)
										}).Style(
											filterPillText,
											s.When(isSelected, filterPillTextActive),
										)
									})
							}
						})
					})
				})
			})
		})
	})

	// Confirmation dialog
	ui.AlertDialog(
		m.confirmOpen,
		m.confirmTitle,
		m.confirmMessage,
		ui.AlertButton{Label: locales.DialogCancel()},
		ui.AlertButton{
			Label:       locales.DialogConfirm(),
			Destructive: true,
			OnClick:     func() { m.ConfirmExecute(ctx) },
		},
	)

	// Result / Info dialog
	ui.AlertDialog(
		m.resultOpen,
		m.resultTitle,
		m.resultMessage,
		ui.AlertButton{Label: locales.DialogOk()},
	)
}

// splitItemDisplay separates the leading category emoji prefix and trailing "(YYYY-MM-DD)" date
// from Item.Name so rows render with clean title + right-aligned tabular metadata.
func splitItemDisplay(raw string) (title, date string) {
	s := strings.TrimSpace(raw)
	for _, prefix := range []string{"🤖 ", "📢 ", "👥 ", "🚫 ", "👤 "} {
		if strings.HasPrefix(s, prefix) {
			s = strings.TrimSpace(strings.TrimPrefix(s, prefix))
			break
		}
	}
	// Trailing date formatted by cleaner.FormatDateSuffix as "  (YYYY-MM-DD)" or " (YYYY-MM-DD)".
	if len(s) > 13 && strings.HasSuffix(s, ")") {
		openIdx := strings.LastIndex(s, "(")
		if openIdx > 0 && len(s)-openIdx == 12 {
			candidate := s[openIdx+1 : len(s)-1]
			if len(candidate) == 10 && candidate[4] == '-' && candidate[7] == '-' {
				return strings.TrimSpace(s[:openIdx]), candidate
			}
		}
	}
	return s, ""
}

func (m *Model) renderItemRow(row *RowState) {
	var pendingShift bool
	cat := row.Item.Category
	itemID := row.Item.ID
	displayTitle, displayDate := splitItemDisplay(row.Item.Name)

	ui.ButtonBase().
		Label(row.Item.Name).
		Disabled(func() bool { return row.Disabled.Get() || m.isRunning.Get() || m.isRefreshing.Get() }).
		Style(
			itemRowBase,
			s.When(row.Checked, itemRowChecked),
		).
		OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress && ev.Button == 0 {
				pendingShift = ev.Mods&ui.Shift != 0
			}
		}).
		OnClick(func() {
			shift := pendingShift
			pendingShift = false
			m.ToggleRow(cat, itemID, shift)
		}).
		Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
				ui.Box().Style(
					checkBoxVisual,
					s.When(row.Checked, checkBoxChecked),
				).Children(func() {
					ui.Show(row.Checked, func() {
						ui.Icon(icons.LineCheck).Style(checkMarkIcon)
					})
				})
				ui.Text(displayTitle).Style(itemNameText)
				if displayDate != "" {
					ui.Text(displayDate).Style(itemDateText)
				}
			})
		})
}
