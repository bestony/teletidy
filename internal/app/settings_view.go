package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"teletidy/internal/icons"
	"teletidy/locales"
)

func (m *Model) settingsView() {
	initialLocale := ""
	var supportedLangs []string
	if m.localeController != nil {
		initialLocale = m.localeController.ChosenLocale()
		supportedLangs = m.localeController.Languages()
	} else if locales.Catalog != nil {
		supportedLangs = locales.Catalog.Languages()
	}

	selectedLocale := ui.NewSignal(initialLocale)
	langOptions := append([]string{""}, supportedLangs...)
	advancedOpen := ui.NewSignal(false)

	ui.Watch(func() string { return selectedLocale.Get() }, func(next, _ string) {
		if m.localeController != nil && next != m.localeController.ChosenLocale() {
			m.localeController.SetLocale(next)
		}
	})

	if m.updater != nil {
		ui.Watch(func() bool { return m.updateAutoChecks.Get() }, func(next, _ bool) {
			if next != m.updater.State().AutomaticChecks {
				m.logger.Info("updater_auto_checks_changed", "enabled", next)
				m.updater.SetAutomaticChecks(next)
			}
		})
		ui.Watch(func() bool { return m.updateAutoDownloads.Get() }, func(next, _ bool) {
			if next != m.updater.State().AutomaticDownloads {
				m.logger.Info("updater_auto_downloads_changed", "enabled", next)
				m.updater.SetAutomaticDownloads(next)
			}
		})
	}

	localeLabel := func(tag string) string {
		if tag == "" {
			return locales.MenuLanguageSystem()
		}
		return locales.DisplayName(tag)
	}

	ctx := ui.Current()
	titleBar := ctx.TitleBar()

	ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Position(s.Relative)).Children(func() {
		ui.ScrollView().Style(settingsScroll).Children(func() {
			ui.Column().DragWindow().Style(settingsContainer, s.Dynamic(func() s.Attr {
				b := titleBar.Get()
				top := max(b.Bottom+16, float32(28))
				return s.Padding(top, 24, 28, 24)
			})).Children(func() {
			ui.Column().Style(authCard).Material(glassCardMaterial).Children(func() {
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.Row().Style(authHeaderRow).Children(func() {
						ui.Image(icons.LayeredSettings).Style(authHeaderIcon)
						ui.Text(locales.SettingsTitle).Style(authTitle)
					})
					ui.Text(locales.SettingsSubtitle).Style(authSubtitle)
				})

				ui.Box().Style(hairlineDivider)

				ui.Show(func() bool { return m.settingsError.Get() != "" }, func() {
					ui.Text(m.settingsError).Style(errorBanner)
				})

				ui.Show(func() bool { return m.settingsNotice.Get() != "" }, func() {
					ui.Text(m.settingsNotice).Style(noticeBanner)
				})

				ui.Column().Style(fieldGroup).Children(func() {
					ui.Text(locales.FieldPhone).Style(fieldLabel)
					ui.TextInput(m.settingsPhone).
						Placeholder(locales.FieldPhonePlaceholder()).
						OnSubmit(func() { _ = m.SaveSettings() }).
						Style(fullWidth)
				})

				ui.Column().Style(fieldGroup).Children(func() {
					ui.Text(locales.FieldLanguage).Style(fieldLabel)
					ui.SelectNamed(selectedLocale, langOptions, localeLabel).
						Label(locales.FieldLanguage()).
						Style(fullWidth)
				})

				ui.Column().Style(fieldGroup).Children(func() {
					ui.Checkbox(m.settingsHideToTray, locales.OptionHideToTrayOnRun())
				})

				if m.updater != nil {
					ui.Box().Style(hairlineDivider)

					ui.Column().Style(fieldGroup).Children(func() {
						ui.Text(locales.SettingsUpdatesTitle).Style(fieldLabel)
						ui.Checkbox(m.updateAutoChecks, locales.OptionAutoCheckUpdates())
						ui.Checkbox(m.updateAutoDownloads, locales.OptionAutoDownloadUpdates())

						ui.Show(func() bool { return m.updateAvailableVersion.Get() != "" }, func() {
							ui.Text(func() string {
								return locales.UpdateAvailableNotice(m.updateAvailableVersion.Get())
							}).Style(updateAvailableText)
						})

						ui.Show(func() bool { return !m.updateLastCheck.Get().IsZero() }, func() {
							ui.Text(func() string {
								t := m.updateLastCheck.Get()
								if t.IsZero() {
									return ""
								}
								return locales.UpdateLastChecked(t.Local().Format("2006-01-02 15:04"))
							}).Style(updateStatusText)
						})

						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(6, 0, 0, 0)).Children(func() {
							iconButton(icons.LineRotateCW, locales.BtnCheckForUpdates).
								OnClick(m.CheckForUpdates)
						})
					})
				}

				ui.Box().Style(hairlineDivider)

				ui.Column().Style(fieldGroup).Children(func() {
					ui.Button(func() string {
						prefix := "▸ "
						if advancedOpen.Get() {
							prefix = "▾ "
						}
						return prefix + locales.SettingsAdvancedTitle()
					}).
						Style(advancedToggleButton).
						OnClick(func() {
							advancedOpen.Set(!advancedOpen.Peek())
						})

					ui.Show(advancedOpen, func() {
						ui.Column().Style(advancedSectionBody).Children(func() {
							if m.hasBuiltinCreds {
								ui.Text(locales.SettingsAdvancedBuiltinHint).Style(advancedHintText)
							} else {
								ui.Text(locales.SettingsAdvancedCustomHint).Style(advancedHintText)
							}

							apiIDPlaceholder := locales.FieldApiIdPlaceholder()
							apiHashPlaceholder := locales.FieldApiHashPlaceholder()
							if m.hasBuiltinCreds {
								apiIDPlaceholder = locales.FieldApiOptionalPlaceholder()
								apiHashPlaceholder = locales.FieldApiOptionalPlaceholder()
							}

							ui.Column().Style(fieldGroup).Children(func() {
								ui.Text(locales.FieldApiId).Style(fieldLabel)
								ui.TextInput(m.settingsAPIID).
									Placeholder(apiIDPlaceholder).
									OnSubmit(func() { _ = m.SaveSettings() }).
									Style(fullWidth)
							})

							ui.Column().Style(fieldGroup).Children(func() {
								ui.Text(locales.FieldApiHash).Style(fieldLabel)
								ui.TextInput(m.settingsAPIHash).
									Placeholder(apiHashPlaceholder).
									Password(true).
									OnSubmit(func() { _ = m.SaveSettings() }).
									Style(fullWidth)
							})
						})
					})
				})

				ui.Box().Style(hairlineDivider)

				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					iconButton(icons.LineArrowLeft, locales.BtnBack).
						OnClick(m.CloseSettings)
					ui.Spacer()
					primaryIconButton(icons.LineSave, locales.BtnSave).
						Style(primaryButton).
						OnClick(func() { _ = m.SaveSettings() })
				})
				})
			})
		})

		// Dedicated top titlebar drag strip outside ScrollView so dragging always works even when scrollable.
		ui.Box().DragWindow().Style(
			s.Position(s.Absolute),
			s.Top(0),
			s.Left(0),
			s.Right(0),
			s.ZIndex(20),
			s.Dynamic(func() s.Attr {
				b := titleBar.Get()
				return s.Height(max(b.Height, float32(36)))
			}),
		)
	})
}
