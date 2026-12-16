package app

import (
	"github.com/egoist/mygo/ui"
)

// View returns the root MyGo native UI view function for the Model.
func (m *Model) View() func() {
	return func() {
		ctx := ui.Current()
		ui.OnCleanup(func() {
			m.Dispose()
		})
		m.StartAutoConnect(ctx)

		ui.Column().Style(rootPage).Children(func() {
			ui.DynamicOn(func() Screen { return m.screen.Get() }, func(scr Screen) {
				switch scr {
				case ScreenConnect:
					m.connectView()
				case ScreenCode:
					m.codeView()
				case ScreenPassword:
					m.passwordView()
				case ScreenLoading:
					m.loadingView()
				case ScreenMain:
					m.mainView()
				case ScreenSettings:
					m.settingsView()
				}
			})
		})
	}
}
