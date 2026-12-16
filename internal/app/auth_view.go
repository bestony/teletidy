package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"teletidy/internal/icons"
	"teletidy/locales"
)

func (m *Model) connectView() {
	ctx := ui.Current()
	ui.Column().DragWindow().Style(authContainer).Children(func() {
		ui.Column().Style(authCard).Material(glassCardMaterial).Children(func() {
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Row().Style(authHeaderRow).Children(func() {
					ui.Image(icons.LayeredBroom).Style(authHeaderIcon)
					ui.Text("TeleTidy").Style(authTitle)
				})
				ui.Text(locales.AppSlogan).Style(authSubtitle)
				if m.hasBuiltinCreds {
					ui.Text(locales.AuthConnectSubtitleBuiltin).Style(authSubtitle)
				} else {
					ui.Text(locales.AuthConnectSubtitle).Style(authSubtitle)
				}
			})

			ui.Box().Style(hairlineDivider)

			ui.Show(func() bool { return m.authError.Get() != "" }, func() {
				ui.Text(m.authError).Style(errorBanner)
			})

			if !m.hasBuiltinCreds {
				ui.Column().Style(fieldGroup).Children(func() {
					ui.Text(locales.FieldApiId).Style(fieldLabel)
					ui.TextInput(m.apiID).
						Placeholder(locales.FieldApiIdPlaceholder()).
						ReadOnly(m.authBusy).
						OnSubmit(func() { m.StartConnect(ctx) }).
						Style(fullWidth)
				})

				ui.Column().Style(fieldGroup).Children(func() {
					ui.Text(locales.FieldApiHash).Style(fieldLabel)
					ui.TextInput(m.apiHash).
						Placeholder(locales.FieldApiHashPlaceholder()).
						Password(true).
						ReadOnly(m.authBusy).
						OnSubmit(func() { m.StartConnect(ctx) }).
						Style(fullWidth)
				})
			}

			ui.Column().Style(fieldGroup).Children(func() {
				ui.Text(locales.FieldPhone).Style(fieldLabel)
				ui.TextInput(m.phone).
					Placeholder(locales.FieldPhonePlaceholderFirstSignIn()).
					ReadOnly(m.authBusy).
					OnSubmit(func() { m.StartConnect(ctx) }).
					Style(fullWidth)
			})

			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				iconButton(icons.LineSettings, locales.BtnSettings).
					Disabled(m.authBusy).
					OnClick(m.OpenSettings)
				ui.Spacer()
				ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.Show(m.authBusy, func() {
						dualSpinner(18)
					})
					primaryIconButton(icons.LinePlug, func() string {
						if m.authBusy.Get() {
							return locales.BtnConnecting()
						}
						return locales.BtnConnect()
					}).
						Style(primaryButton).
						Disabled(m.authBusy).
						OnClick(func() { m.StartConnect(ctx) })
				})
			})
		})
	})
}

func (m *Model) codeView() {
	ctx := ui.Current()
	ui.Column().DragWindow().Style(authContainer).Children(func() {
		ui.Column().Style(authCard).Material(glassCardMaterial).Children(func() {
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Row().Style(authHeaderRow).Children(func() {
					ui.Image(icons.LayeredKeyRound).Style(authHeaderIcon)
					ui.Text(locales.AuthCodeTitle).Style(authTitle)
				})
				ui.Text(locales.AuthCodeSubtitle).Style(authSubtitle)
			})

			ui.Box().Style(hairlineDivider)

			ui.Show(func() bool { return m.authError.Get() != "" }, func() {
				ui.Text(m.authError).Style(errorBanner)
			})

			ui.Column().Style(fieldGroup).Children(func() {
				ui.Text(locales.FieldTelegramCode).Style(fieldLabel)
				ui.TextInput(m.codeInput).
					Placeholder("12345").
					ReadOnly(m.authBusy).
					OnSubmit(func() { m.SubmitCode(ctx) }).
					Style(fullWidth)
			})

			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				iconButton(icons.LineArrowLeft, locales.BtnBack).
					Disabled(m.authBusy).
					OnClick(func() {
						m.authError.Set("")
						m.screen.Set(ScreenConnect)
					})
				ui.Spacer()
				ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.Show(m.authBusy, func() {
						dualSpinner(18)
					})
					primaryIconButton(icons.LineShieldCheck, func() string {
						if m.authBusy.Get() {
							return locales.BtnVerifying()
						}
						return locales.BtnVerifyCode()
					}).
						Style(primaryButton).
						Disabled(m.authBusy).
						OnClick(func() { m.SubmitCode(ctx) })
				})
			})
		})
	})
}

func (m *Model) passwordView() {
	ctx := ui.Current()
	ui.Column().DragWindow().Style(authContainer).Children(func() {
		ui.Column().Style(authCard).Material(glassCardMaterial).Children(func() {
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Row().Style(authHeaderRow).Children(func() {
					ui.Image(icons.LayeredLock).Style(authHeaderIcon)
					ui.Text(locales.AuthPasswordTitle).Style(authTitle)
				})
				ui.Text(locales.AuthPasswordSubtitle).Style(authSubtitle)
			})

			ui.Box().Style(hairlineDivider)

			ui.Show(func() bool { return m.authError.Get() != "" }, func() {
				ui.Text(m.authError).Style(errorBanner)
			})

			ui.Column().Style(fieldGroup).Children(func() {
				ui.Text(locales.FieldPassword).Style(fieldLabel)
				ui.TextInput(m.passwordInput).
					Placeholder(locales.FieldPasswordPlaceholder()).
					Password(true).
					ReadOnly(m.authBusy).
					OnSubmit(func() { m.SubmitPassword(ctx) }).
					Style(fullWidth)
			})

			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				iconButton(icons.LineArrowLeft, locales.BtnBack).
					Disabled(m.authBusy).
					OnClick(func() {
						m.authError.Set("")
						m.screen.Set(ScreenConnect)
					})
				ui.Spacer()
				ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.Show(m.authBusy, func() {
						dualSpinner(18)
					})
					primaryIconButton(icons.LineShieldCheck, func() string {
						if m.authBusy.Get() {
							return locales.BtnSigningIn()
						}
						return locales.BtnSignIn()
					}).
						Style(primaryButton).
						Disabled(m.authBusy).
						OnClick(func() { m.SubmitPassword(ctx) })
				})
			})
		})
	})
}

func (m *Model) loadingView() {
	ui.Column().DragWindow().Style(authContainer).Children(func() {
		ui.Column().Style(loadingCard).Material(glassCardMaterial).Children(func() {
			ui.Column().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Row().Style(authHeaderRow).Children(func() {
					ui.Image(icons.LayeredBroom).Style(authHeaderIcon)
					ui.Text("TeleTidy").Style(authTitle)
				})
				ui.Text(locales.AppSlogan).Style(authSubtitle, s.TextAlign(s.Center))
			})

			ui.Box().Style(hairlineDivider)

			ui.Row().Style(loadingStatusRow).Children(func() {
				dualSpinner(18)
				ui.Text(m.loadingText).Style(loadingStatusText)
			})
		})
	})
}
