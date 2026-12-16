package app

import (
	"github.com/egoist/mygo/plugins/loading"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"teletidy/internal/cleaner"
	"teletidy/internal/icons"
)

var (
	authHeaderRow    = s.Of(s.Align(s.Center), s.Gap(10))
	authHeaderIcon   = s.Of(s.Width(28), s.Height(28), s.Shrink(0))
	sidebarBrandIcon = s.Of(s.Width(24), s.Height(24), s.Shrink(0))
	sidebarNavIcon   = s.Of(s.Width(20), s.Height(20), s.Shrink(0))
	btnIconStyle     = s.Of(s.Width(14), s.Height(14), s.Shrink(0))
	emptyStateIcon   = s.Of(s.Width(44), s.Height(44), s.Shrink(0))
	checkMarkIcon    = s.Of(s.Width(11), s.Height(11), s.TextColor(colorAccentText))
)

// categoryIcon returns the Kubai layered SVG associated with a cleanup category.
func categoryIcon(cat cleaner.Category) *ui.SVG {
	switch cat {
	case cleaner.CategoryBot:
		return icons.LayeredBot
	case cleaner.CategoryChannel:
		return icons.LayeredMegaphone
	case cleaner.CategoryGroup:
		return icons.LayeredUsersRound
	case cleaner.CategoryRestricted:
		return icons.LayeredBan
	case cleaner.CategoryContact:
		return icons.LayeredUserRound
	default:
		return icons.LayeredInbox
	}
}

// dualSpinner renders the Dual arc loading indicator sized for inline status and loading cards.
func dualSpinner(size float32) ui.Element {
	return loading.Dual(loading.Options{
		Size: size,
	}).Style(s.Shrink(0))
}

// iconButton renders a secondary control button with a leading Kubai line icon.
func iconButton[V ui.StringValue](svg *ui.SVG, label V) ui.Element {
	return ui.ButtonBase().
		Label(label).
		Style(glassButton).
		Children(func() {
			ui.Icon(svg).Style(btnIconStyle, s.TextColor(s.Palette.Text))
			ui.Text(label).Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.NoWrap(true), s.MaxLines(1))
		})
}

// sidebarActionButton renders a left-aligned utility row button inside the navigation sidebar footer.
func sidebarActionButton[V ui.StringValue](svg *ui.SVG, label V) ui.Element {
	return ui.ButtonBase().
		Label(label).
		Style(sidebarFooterBtn).
		Children(func() {
			ui.Icon(svg).Style(btnIconStyle, s.TextColor(s.Palette.TextMuted))
			ui.Text(label).Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.NoWrap(true), s.MaxLines(1))
		})
}

// primaryIconButton renders a solid accent primary CTA button with a leading icon.
func primaryIconButton[V ui.StringValue](svg *ui.SVG, label V) ui.Element {
	return ui.ButtonBase().
		Label(label).
		Style(glassPrimaryButton).
		Children(func() {
			ui.Icon(svg).Style(btnIconStyle, s.TextColor(colorAccentText))
			ui.Text(label).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(colorAccentText), s.NoWrap(true), s.MaxLines(1))
		})
}

// dangerIconButton renders a solid destructive CTA button with a leading icon.
func dangerIconButton[V ui.StringValue](svg *ui.SVG, label V) ui.Element {
	return ui.ButtonBase().
		Label(label).
		Style(glassDangerButton).
		Children(func() {
			ui.Icon(svg).Style(btnIconStyle, s.TextColor(colorAccentText))
			ui.Text(label).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(colorAccentText), s.NoWrap(true), s.MaxLines(1))
		})
}
