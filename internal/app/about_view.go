package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"teletidy/locales"
)

// AboutInfo describes the metadata shown in the About window.
type AboutInfo struct {
	Name         string
	Version      string
	Slogan       string
	WebsiteLabel string
	WebsiteURL   string
	Copyright    string
	Icon         *ui.Bitmap
}

var (
	aboutRoot = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		ambientBackdrop,
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Padding(20),
	)
	aboutCard = s.Of(
		s.Width(s.Fill),
		s.Radius(20),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Padding(22, 20, 18, 20),
		s.Gap(10),
	)
	aboutIcon = s.Of(
		s.Width(96),
		s.Height(96),
	)
	aboutHeader = s.Of(
		s.Align(s.Center),
		s.Gap(4),
	)
	aboutName = s.Of(
		s.FontSize(20),
		s.FontWeight(s.Bold),
		s.TextColor(s.Palette.Text),
	)
	aboutVersion = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.TextColor(s.Palette.TextMuted),
	)
	aboutSlogan = s.Of(
		s.FontSize(12),
		s.TextColor(s.Palette.TextMuted),
		s.TextAlign(s.Center),
	)
	aboutLink = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Medium),
	)
	aboutCopyright = s.Of(
		s.FontSize(11),
		s.TextColor(s.Palette.TextMuted),
	)
)

// AboutView returns the MyGo native UI view function for the About window.
func AboutView(info AboutInfo) func() {
	return func() {
		ui.Column().Style(aboutRoot).DragWindow().Children(func() {
			ui.Column().Style(aboutCard).Material(glassCardMaterial).Children(func() {
				if info.Icon != nil {
					ui.Image(info.Icon).Style(aboutIcon)
				}

				ui.Column().Style(aboutHeader).Children(func() {
					if info.Name != "" {
						ui.Text(info.Name).Style(aboutName)
					}
					if info.Version != "" {
						ui.Text(func() string { return locales.AboutVersion(info.Version) }).Style(aboutVersion)
					}
				})

				if info.Slogan != "" {
					ui.Text(info.Slogan).Style(aboutSlogan)
				} else {
					ui.Text(locales.AppSlogan).Style(aboutSlogan)
				}

				if info.WebsiteLabel != "" && info.WebsiteURL != "" {
					ui.Link(info.WebsiteLabel, info.WebsiteURL).Style(aboutLink)
				}

				if info.Copyright != "" {
					ui.Text(info.Copyright).Style(aboutCopyright)
				}
			})
		})
	}
}
