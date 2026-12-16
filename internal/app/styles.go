package app

import (
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Cohesive light/dark design tokens tailored for TeleTidy's Liquid Glass desktop aesthetic.
var (
	colorCanvas        = s.LightDark(s.Hex("#EEF3F8"), s.Hex("#10141C"))
	colorAmbientStart  = s.LightDark(s.Hex("#E3EFFB"), s.Hex("#0D1522"))
	colorAmbientEnd    = s.LightDark(s.Hex("#F2EEF9"), s.Hex("#191426"))
	colorSidebarBg     = s.LightDark(s.Hex("#F5F6F8"), s.Hex("#181A1F"))
	colorContentBg     = s.LightDark(s.Hex("#F8FAFD"), s.Hex("#11141B"))
	colorCardBg        = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#1B1E24"))
	colorFooterBg      = s.LightDark(s.Hex("#FAFBFD"), s.Hex("#16181D"))
	colorDivider        = s.LightDark(s.Hex("#0F172A").Alpha(0.08), s.Hex("#FFFFFF").Alpha(0.10))
	colorSurfaceBorder  = s.LightDark(s.Hex("#0F172A").Alpha(0.09), s.Hex("#FFFFFF").Alpha(0.12))
	colorControlBg      = s.LightDark(s.Hex("#0F172A").Alpha(0.045), s.Hex("#FFFFFF").Alpha(0.08))
	colorControlHover   = s.LightDark(s.Hex("#0F172A").Alpha(0.085), s.Hex("#FFFFFF").Alpha(0.13))
	colorControlPressed = s.LightDark(s.Hex("#0F172A").Alpha(0.13), s.Hex("#FFFFFF").Alpha(0.18))
	colorControlBorder  = s.LightDark(s.Hex("#0F172A").Alpha(0.12), s.Hex("#FFFFFF").Alpha(0.14))
	colorAccentBorder   = s.LightDark(s.Hex("#1B84D1").Alpha(0.32), s.Hex("#3BA3EC").Alpha(0.42))
	colorRowHover      = s.LightDark(s.Hex("#0F172A").Alpha(0.045), s.Hex("#FFFFFF").Alpha(0.06))
	colorRowPressed    = s.LightDark(s.Hex("#0F172A").Alpha(0.08), s.Hex("#FFFFFF").Alpha(0.10))
	colorNavHover      = s.LightDark(s.Hex("#0F172A").Alpha(0.055), s.Hex("#FFFFFF").Alpha(0.07))
	colorNavPressed    = s.LightDark(s.Hex("#0F172A").Alpha(0.095), s.Hex("#FFFFFF").Alpha(0.11))
	colorAccent        = s.LightDark(s.Hex("#1B84D1"), s.Hex("#3BA3EC"))
	colorAccentHover   = s.LightDark(s.Hex("#1673B8"), s.Hex("#52B1F2"))
	colorAccentPressed = s.LightDark(s.Hex("#12619C"), s.Hex("#2A8ED6"))
	colorAccentTint    = s.LightDark(s.Hex("#1B84D1").Alpha(0.14), s.Hex("#3BA3EC").Alpha(0.22))
	colorRowSelectedBg = s.LightDark(s.Hex("#1B84D1").Alpha(0.10), s.Hex("#3BA3EC").Alpha(0.16))
	colorAccentText    = s.Hex("#FFFFFF")
	colorDanger        = s.LightDark(s.Hex("#DC2626"), s.Hex("#EF4444"))
	colorDangerHover   = s.LightDark(s.Hex("#B91C1C"), s.Hex("#F87171"))
	colorDangerPressed = s.LightDark(s.Hex("#991B1B"), s.Hex("#DC2626"))
	colorDangerTint    = s.LightDark(s.Hex("#FEF2F2").Alpha(0.88), s.Hex("#3B181A").Alpha(0.88))
	colorDangerBorder  = s.LightDark(s.Hex("#FECACA"), s.Hex("#7F1D1D"))
	colorNoticeTint    = s.LightDark(s.Hex("#EFF6FF").Alpha(0.88), s.Hex("#162A3E").Alpha(0.88))
	colorNoticeBorder  = s.LightDark(s.Hex("#BFDBFE"), s.Hex("#1E40AF"))
	colorBadgeBg       = s.LightDark(s.Hex("#1B84D1").Alpha(0.16), s.Hex("#3BA3EC").Alpha(0.24))

	// Shared Liquid Glass material presets.
	glassSidebarMaterial   = glass.Glass{Clarity: 0.3}
	glassCardMaterial      = glass.Glass{Clarity: 0.25}
	glassBarMaterial       = glass.Glass{}
	glassRefreshBackdrop   = glass.Blur{Radius: 8}
	glassTopScrollEdge     = glass.ScrollEdge{Background: colorContentBg}
	glassBottomScrollEdge  = glass.ScrollEdge{Bottom: true, Background: colorContentBg}
	ambientBackdrop        = ui.GradientFill(ui.LinearGradient{
		From:  colorAmbientStart,
		To:    colorAmbientEnd,
		Angle: 135,
		Oklab: true,
	})
)

var (
	rootPage = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(colorContentBg),
	)

	// Shared hairline divider
	hairlineDivider = s.Of(
		s.Width(s.Fill),
		s.Height(1),
		s.Background(colorDivider),
	)

	// Secondary, primary, and destructive button styles (crisp surfaces without nested glass-on-glass)
	glassButton = s.Of(
		s.Padding(6, 12),
		s.Radius(9),
		s.Gap(6),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(colorControlBg),
		s.BorderWidth(1),
		s.BorderColor(colorControlBorder),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colorControlHover)),
		s.Pressed(s.Background(colorControlPressed)),
		s.Disabled(s.Opacity(0.45), s.Cursor(s.CursorDefault)),
	)
	glassPrimaryButton = s.Of(
		s.Padding(7, 15),
		s.Radius(9),
		s.Gap(6),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(colorAccent),
		s.BorderWidth(1),
		s.BorderColor(colorAccent),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colorAccentHover), s.BorderColor(colorAccentHover)),
		s.Pressed(s.Background(colorAccentPressed), s.BorderColor(colorAccentPressed)),
		s.Disabled(s.Opacity(0.45), s.Cursor(s.CursorDefault)),
	)
	glassDangerButton = s.Of(
		s.Padding(7, 15),
		s.Radius(9),
		s.Gap(6),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(colorDanger),
		s.BorderWidth(1),
		s.BorderColor(colorDanger),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colorDangerHover), s.BorderColor(colorDangerHover)),
		s.Pressed(s.Background(colorDangerPressed), s.BorderColor(colorDangerPressed)),
		s.Disabled(s.Opacity(0.45), s.Cursor(s.CursorDefault)),
	)

	// Shared primary CTA button style (explicit brand accent so it stands out from secondary buttons)
	primaryButton = s.Of(
		s.Radius(9),
		s.Padding(7, 16),
		s.FontWeight(s.Semibold),
		s.Disabled(s.Opacity(0.45)),
	)

	// Auth & Settings screen styles
	authContainer = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		ambientBackdrop,
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Padding(24),
	)
	settingsScroll = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		ambientBackdrop,
	)
	settingsContainer = s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Padding(24),
	)
	updateStatusText = s.Of(
		s.FontSize(12),
		s.TextColor(s.Palette.TextMuted),
	)
	updateAvailableText = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.TextColor(colorAccent),
	)
	advancedToggleButton = s.Of(
		s.Width(s.Fill),
		s.Padding(6, 10),
		s.Radius(8),
		s.Justify(s.Start),
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.TextColor(s.Palette.Text),
		s.Background(colorControlBg),
		s.BorderWidth(1),
		s.BorderColor(colorDivider),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colorControlHover)),
		s.Pressed(s.Background(colorControlPressed)),
	)
	advancedSectionBody = s.Of(
		s.Width(s.Fill),
		s.Padding(8, 0, 0, 0),
		s.Gap(12),
	)
	advancedHintText = s.Of(
		s.FontSize(12),
		s.TextColor(s.Palette.TextMuted),
	)
	authCard = s.Of(
		s.Width(s.Fill),
		s.MaxWidth(440),
		s.Radius(18),
		s.Padding(28),
		s.Gap(16),
		s.BorderWidth(1),
		s.BorderColor(colorSurfaceBorder),
	)
	loadingCard = s.Of(
		s.Width(s.Fill),
		s.MaxWidth(360),
		s.Radius(18),
		s.Padding(28, 30),
		s.Align(s.Center),
		s.Gap(16),
		s.BorderWidth(1),
		s.BorderColor(colorSurfaceBorder),
	)
	loadingStatusRow = s.Of(
		s.Width(s.Fill),
		s.Padding(10, 14),
		s.Radius(10),
		s.Background(colorControlBg),
		s.BorderWidth(1),
		s.BorderColor(colorDivider),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(10),
	)
	loadingStatusText = s.Of(
		s.FontSize(13),
		s.FontWeight(s.Medium),
		s.TextColor(s.Palette.Text),
	)
	authTitle    = s.Of(s.FontSize(20), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	authSubtitle = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	fieldGroup   = s.Of(s.Width(s.Fill), s.Gap(6))
	fieldLabel   = s.Of(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
	fullWidth    = s.Width(s.Fill)
	errorBanner  = s.Of(
		s.Width(s.Fill),
		s.Padding(10, 12),
		s.Radius(8),
		s.Background(colorDangerTint),
		s.BorderWidth(1),
		s.BorderColor(colorDangerBorder),
		s.TextColor(colorDanger),
		s.FontSize(12),
	)
	noticeBanner = s.Of(
		s.Width(s.Fill),
		s.Padding(10, 12),
		s.Radius(8),
		s.Background(colorNoticeTint),
		s.BorderWidth(1),
		s.BorderColor(colorNoticeBorder),
		s.TextColor(colorAccent),
		s.FontSize(12),
	)

	// Main screen: 2-column desktop workspace (Floating Glass Sidebar + Content)
	mainWorkspace = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		ambientBackdrop,
		s.Padding(8),
		s.Gap(8),
	)
	sidebarPane = s.Of(
		s.Width(212),
		s.Height(s.Fill),
		s.Shrink(0),
		s.Radius(16),
		s.BorderWidth(1),
		s.BorderColor(colorSurfaceBorder),
	)
	sidebarBrand = s.Of(
		s.Width(s.Fill),
		s.Padding(18, 16, 14, 16),
		s.Gap(2),
	)
	sidebarBrandTitle = s.Of(
		s.FontSize(16),
		s.FontWeight(s.Semibold),
		s.TextColor(s.Palette.Text),
	)
	sidebarNavList = s.Of(
		s.Width(s.Fill),
		s.Padding(8, 10),
		s.Gap(4),
	)
	sidebarNavItem = s.Of(
		s.Width(s.Fill),
		s.Height(36),
		s.Padding(0, 12),
		s.Radius(8),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colorNavHover)),
		s.Pressed(s.Background(colorNavPressed)),
	)
	sidebarNavItemActive = s.Of(
		s.Background(colorAccentTint),
		s.Hover(s.Background(colorAccentTint)),
		s.Pressed(s.Background(colorAccentTint)),
	)
	sidebarNavLabel = s.Of(
		s.FontSize(13),
		s.FontWeight(s.Medium),
		s.TextColor(s.Palette.Text),
		s.FontFeatures("tnum"),
		s.Grow(1),
		s.Ellipsis("…"),
	)
	sidebarNavLabelActive = s.Of(
		s.FontSize(13),
		s.FontWeight(s.Semibold),
		s.TextColor(colorAccent),
		s.FontFeatures("tnum"),
	)
	sidebarSelectedBadge = s.Of(
		s.Padding(2, 7),
		s.Radius(10),
		s.Background(colorBadgeBg),
		s.Shrink(0),
	)
	sidebarSelectedBadgeText = s.Of(
		s.FontSize(11),
		s.FontWeight(s.Semibold),
		s.TextColor(colorAccent),
		s.FontFeatures("tnum"),
	)
	sidebarFooter = s.Of(
		s.Width(s.Fill),
		s.Padding(10, 10, 12, 10),
		s.Gap(4),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(colorDivider),
	)
	sidebarFooterBtn = s.Of(
		s.Width(s.Fill),
		s.Height(34),
		s.Padding(0, 12),
		s.Radius(8),
		s.Gap(8),
		s.Align(s.Center),
		s.Justify(s.Start),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colorNavHover)),
		s.Pressed(s.Background(colorNavPressed)),
		s.Disabled(s.Opacity(0.45), s.Cursor(s.CursorDefault)),
	)

	// Right content pane (content scrolls underneath floating glass header & footer)
	contentPane = s.Of(
		s.Grow(1),
		s.MinWidth(0),
		s.Height(s.Fill),
		s.Position(s.Relative),
		s.Radius(16),
		s.Overflow(s.Clip),
		s.Background(colorContentBg),
		s.BorderWidth(1),
		s.BorderColor(colorSurfaceBorder),
	)
	contentHeader = s.Of(
		s.Position(s.Absolute),
		s.Top(10),
		s.Left(10),
		s.Right(10),
		s.ZIndex(10),
		s.Radius(14),
		s.Padding(12, 16),
		s.Gap(10),
		s.BorderWidth(1),
		s.BorderColor(colorSurfaceBorder),
	)
	scrollEdgeTop = s.Of(
		s.Position(s.Absolute),
		s.Top(0),
		s.Left(0),
		s.Right(0),
	)
	scrollEdgeBottom = s.Of(
		s.Position(s.Absolute),
		s.Bottom(0),
		s.Left(0),
		s.Right(0),
	)
	headerRow = s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(10),
	)
	headerTitle = s.Of(
		s.FontSize(16),
		s.FontWeight(s.Semibold),
		s.TextColor(s.Palette.Text),
	)
	toolbarRow = s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(10),
	)
	toolbarLabel = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.TextColor(s.Palette.TextMuted),
	)

	// Restricted filter strip styles
	filterStrip = s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Padding(2, 0, 0, 0),
		s.Gap(8),
	)
	filterPillBase = s.Of(
		s.Padding(5, 11),
		s.Radius(8),
		s.Background(colorControlBg),
		s.BorderWidth(1),
		s.BorderColor(colorControlBorder),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colorControlHover)),
		s.Pressed(s.Background(colorControlPressed)),
		s.Disabled(s.Opacity(0.5), s.Cursor(s.CursorDefault)),
	)
	filterPillActive = s.Of(
		s.Background(colorAccentTint),
		s.BorderColor(colorAccentBorder),
		s.Hover(s.Background(colorAccentTint)),
		s.Pressed(s.Background(colorAccentTint)),
	)
	filterPillText = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.TextColor(s.Palette.Text),
		s.FontFeatures("tnum"),
	)
	filterPillTextActive = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Semibold),
		s.TextColor(colorAccent),
		s.FontFeatures("tnum"),
	)

	// List area styles
	mainLowerArea = s.Of(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Position(s.Relative),
	)
	refreshOverlay = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.ZIndex(5),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Cursor(s.CursorDefault),
	)
	refreshOverlayCard = s.Of(
		s.Radius(14),
		s.Padding(14, 20),
		s.Align(s.Center),
		s.Gap(10),
		s.BorderWidth(1),
		s.BorderColor(colorSurfaceBorder),
	)
	listPanel = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
	)
	emptyState = s.Of(
		s.Width(s.Fill),
		s.Grow(1),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Padding(24),
	)
	emptyText = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))

	// Checklist row styles
	itemRowBase = s.Of(
		s.Width(s.Fill),
		s.Height(40),
		s.Padding(0, 12),
		s.Radius(8),
		s.Align(s.Center),
		s.Gap(12),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colorRowHover)),
		s.Pressed(s.Background(colorRowPressed)),
		s.Disabled(s.Opacity(0.45), s.Cursor(s.CursorDefault)),
	)
	itemRowChecked = s.Of(
		s.Background(colorRowSelectedBg),
		s.Hover(s.Background(colorRowSelectedBg)),
	)
	checkBoxVisual = s.Of(
		s.Width(16),
		s.Height(16),
		s.Radius(4),
		s.BorderWidth(1.5),
		s.BorderColor(s.Palette.BorderStrong),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Shrink(0),
	)
	checkBoxChecked = s.Of(
		s.Background(colorAccent),
		s.BorderColor(colorAccent),
	)
	checkMarkText = s.Of(
		s.FontSize(11),
		s.FontWeight(s.Bold),
		s.TextColor(colorAccentText),
	)
	itemNameText = s.Of(
		s.FontSize(13),
		s.TextColor(s.Palette.Text),
		s.Grow(1),
		s.Ellipsis("…"),
	)
	itemDateText = s.Of(
		s.FontSize(12),
		s.TextColor(s.Palette.TextMuted),
		s.FontFeatures("tnum"),
		s.Shrink(0),
	)

	// Floating glass footer & summary dock
	footerBar = s.Of(
		s.Position(s.Absolute),
		s.Bottom(10),
		s.Left(10),
		s.Right(10),
		s.Radius(14),
		s.Padding(12, 16),
		s.Gap(10),
		s.BorderWidth(1),
		s.BorderColor(colorSurfaceBorder),
	)
	summaryTextStyle = s.Of(
		s.FontSize(11.5),
		s.TextColor(s.Palette.TextMuted),
		s.FontFeatures("tnum"),
	)
	progressCard = s.Of(
		s.Width(s.Fill),
		s.Gap(6),
		s.Padding(10, 12),
		s.Radius(12),
		s.Background(colorRowHover),
		s.BorderWidth(1),
		s.BorderColor(colorDivider),
	)
	progressTextStyle = s.Of(
		s.FontSize(12),
		s.TextColor(s.Palette.Text),
		s.FontFeatures("tnum"),
	)
	footerRow = s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(8),
	)
	dangerButton = s.Of(
		s.Background(colorDanger),
		s.TextColor(colorAccentText),
		s.BorderColor(colorDanger),
		s.Radius(8),
		s.Padding(8, 18),
		s.FontWeight(s.Semibold),
		s.Hover(s.Background(colorDangerHover), s.BorderColor(colorDangerHover)),
		s.Pressed(s.Background(colorDangerPressed), s.BorderColor(colorDangerPressed)),
		s.Disabled(s.Opacity(0.5)),
	)
)
