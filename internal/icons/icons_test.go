package icons_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"

	"teletidy/internal/icons"
)

func TestAllIconsRenderNonEmpty(t *testing.T) {
	layered := map[string]*ui.SVG{
		"LayeredBroom":      icons.LayeredBroom,
		"LayeredBot":        icons.LayeredBot,
		"LayeredMegaphone":  icons.LayeredMegaphone,
		"LayeredUsersRound": icons.LayeredUsersRound,
		"LayeredBan":        icons.LayeredBan,
		"LayeredUserRound":  icons.LayeredUserRound,
		"LayeredInbox":      icons.LayeredInbox,
		"LayeredKeyRound":   icons.LayeredKeyRound,
		"LayeredLock":       icons.LayeredLock,
		"LayeredSettings":   icons.LayeredSettings,
	}

	line := map[string]*ui.SVG{
		"LineSettings":    icons.LineSettings,
		"LineLogOut":      icons.LineLogOut,
		"LineRotateCW":    icons.LineRotateCW,
		"LineListChecks":  icons.LineListChecks,
		"LineX":           icons.LineX,
		"LineTrash":       icons.LineTrash,
		"LineCheck":       icons.LineCheck,
		"LineArrowLeft":   icons.LineArrowLeft,
		"LineSave":        icons.LineSave,
		"LineCopy":        icons.LineCopy,
		"LinePlug":        icons.LinePlug,
		"LineShieldCheck": icons.LineShieldCheck,
	}

	black := color.NRGBA{A: 255}

	for name, svg := range layered {
		if svg == nil {
			t.Fatalf("%s is nil", name)
		}
		img := svg.Image(48, 48, nil)
		if !hasVisiblePixels(img.Pix) {
			t.Errorf("%s rendered empty image", name)
		}
	}

	for name, svg := range line {
		if svg == nil {
			t.Fatalf("%s is nil", name)
		}
		if unsupported := svg.Unsupported(); len(unsupported) > 0 {
			t.Errorf("%s has unsupported SVG features: %v", name, unsupported)
		}
		img := svg.Image(32, 32, black)
		if !hasVisiblePixels(img.Pix) {
			t.Errorf("%s rendered empty image", name)
		}
	}
}

func hasVisiblePixels(pix []byte) bool {
	for i := 3; i < len(pix); i += 4 {
		if pix[i] > 0 {
			return true
		}
	}
	return false
}
