// Package icons provides embedded Kubai Icons (MIT License, https://icons.kubai.design)
// parsed once for MyGo v1.0 native UI rendering via ui.Image (layered) and ui.Icon (line).
package icons

import (
	"embed"
	"path"

	"github.com/egoist/mygo/ui"
)

//go:embed svg/layered/*.svg svg/line/*.svg
var svgFS embed.FS

func mustLoadSVG(relPath string) *ui.SVG {
	data, err := svgFS.ReadFile(path.Join("svg", relPath))
	if err != nil {
		panic("icons: read embedded svg " + relPath + ": " + err.Error())
	}
	return ui.MustParseSVG(data)
}

// Layered multi-tone Kubai icons (render with ui.Image).
var (
	LayeredBroom      = mustLoadSVG("layered/broom.svg")
	LayeredBot        = mustLoadSVG("layered/bot.svg")
	LayeredMegaphone  = mustLoadSVG("layered/megaphone.svg")
	LayeredUsersRound = mustLoadSVG("layered/users-round.svg")
	LayeredBan        = mustLoadSVG("layered/ban.svg")
	LayeredUserRound  = mustLoadSVG("layered/user-round.svg")
	LayeredInbox      = mustLoadSVG("layered/inbox.svg")
	LayeredKeyRound   = mustLoadSVG("layered/key-round.svg")
	LayeredLock       = mustLoadSVG("layered/lock.svg")
	LayeredSettings   = mustLoadSVG("layered/settings.svg")
)

// Line monochrome Kubai icons (render with ui.Icon so they inherit text color).
var (
	LineSettings    = mustLoadSVG("line/settings.svg")
	LineLogOut      = mustLoadSVG("line/log-out.svg")
	LineRotateCW    = mustLoadSVG("line/rotate-cw.svg")
	LineListChecks  = mustLoadSVG("line/list-checks.svg")
	LineX           = mustLoadSVG("line/x.svg")
	LineTrash       = mustLoadSVG("line/trash.svg")
	LineCheck       = mustLoadSVG("line/check.svg")
	LineArrowLeft   = mustLoadSVG("line/arrow-left.svg")
	LineSave        = mustLoadSVG("line/save.svg")
	LineCopy        = mustLoadSVG("line/copy.svg")
	LinePlug        = mustLoadSVG("line/plug.svg")
	LineShieldCheck = mustLoadSVG("line/shield-check.svg")
)
