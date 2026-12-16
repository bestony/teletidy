package app_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"teletidy/internal/app"
	"teletidy/internal/cleaner"
)

func TestLiquidGlassViewsRenderAndInteractAtMinWindowSize(t *testing.T) {
	items := append(sampleItems(),
		cleaner.Item{
			ID:               301,
			Category:         cleaner.CategoryRestricted,
			EntityKind:       cleaner.EntityChannel,
			Name:              "🚫 Restricted iOS",
			RestrictionScopes: []string{"ios"},
			Order:            10,
		},
	)
	model := app.NewModel(app.Options{
		Service:      &mockService{items: items},
		InitialItems: items,
		StartOnMain:  true,
	})

	// Exercise the Main screen at the configured MinWidth x MinHeight (720x520).
	tt := ui.NewTester(model.View(), 720, 520)

	// Floating glass footer buttons remain clickable at minimum window size.
	if err := tt.Click("Select All"); err != nil {
		t.Fatalf("click Select All at 720x520: %v", err)
	}
	if err := tt.Click("Unselect All"); err != nil {
		t.Fatalf("click Unselect All at 720x520: %v", err)
	}
	if err := tt.Click("Execute"); err != nil {
		t.Fatalf("click Execute at 720x520: %v", err)
	}
	// Dismiss "nothing selected" info alert dialog.
	if err := tt.Click("OK"); err != nil {
		t.Fatalf("dismiss dialog: %v", err)
	}

	// Switch to Restricted tab to exercise merged glass.Group filter pills.
	if err := tt.Click("Restricted (1)"); err != nil {
		t.Fatalf("switch to Restricted tab: %v", err)
	}
	if err := tt.Click("iOS Restricted (1)"); err != nil {
		t.Fatalf("click iOS Restricted filter pill in glass.Group: %v", err)
	}
	tt.Advance(16 * time.Millisecond)

	// Open Settings glass card and return.
	if err := tt.Click("Settings"); err != nil {
		t.Fatalf("open Settings: %v", err)
	}
	if err := tt.Click("Back"); err != nil {
		t.Fatalf("return from Settings: %v", err)
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}

func TestWindowDragRegionsMainAndSettings(t *testing.T) {
	items := sampleItems()
	model := app.NewModel(app.Options{
		Service:      &mockService{items: items},
		InitialItems: items,
		StartOnMain:  true,
	})

	tt := ui.NewTester(model.View(), 920, 680)
	tt.SetTitleBar(ui.TitleBar{Height: 38, Left: 78, Bottom: 30, ControlsLeft: 14})

	dragPoints := []struct {
		name string
		pt   ui.Point
	}{
		{"top edge above header", ui.Point{X: 460, Y: 12}},
		{"sidebar top area", ui.Point{X: 110, Y: 20}},
		{"sidebar empty space", ui.Point{X: 110, Y: 420}},
		{"content header empty area", ui.Point{X: 480, Y: 42}},
	}
	for _, tc := range dragPoints {
		if !tt.DragRegionAt(tc.pt) {
			t.Errorf("%s (%v): expected DragRegionAt=true", tc.name, tc.pt)
		}
		before := tt.WindowDrags()
		tt.ClickAt(tc.pt)
		if tt.WindowDrags() != before+1 {
			t.Errorf("%s (%v): expected WindowDrags to increment (got %d, want %d)", tc.name, tc.pt, tt.WindowDrags(), before+1)
		}
	}

	// Open Settings and verify the top titlebar drag strip works even with ScrollView underneath.
	if err := tt.Click("Settings"); err != nil {
		t.Fatalf("open Settings: %v", err)
	}
	settingsTop := ui.Point{X: 460, Y: 18}
	if !tt.DragRegionAt(settingsTop) {
		t.Errorf("settings top strip (%v): expected DragRegionAt=true", settingsTop)
	}
	before := tt.WindowDrags()
	tt.ClickAt(settingsTop)
	if tt.WindowDrags() != before+1 {
		t.Errorf("settings top strip: expected WindowDrags to increment (got %d, want %d)", tt.WindowDrags(), before+1)
	}
}
