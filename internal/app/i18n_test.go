package app_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"teletidy/internal/app"
	"teletidy/locales"
)

type stubLocaleController struct {
	chosen  string
	langs   []string
	history []string
}

func (s *stubLocaleController) ChosenLocale() string { return s.chosen }
func (s *stubLocaleController) Languages() []string  { return s.langs }
func (s *stubLocaleController) SetLocale(tag string) {
	s.chosen = tag
	s.history = append(s.history, tag)
}

func TestMainViewUpdatesLiveWhenLocaleChanges(t *testing.T) {
	model := app.NewModel(app.Options{
		Service:      &mockService{},
		InitialItems: sampleItems(),
		StartOnMain:  true,
	})
	tt := ui.NewTester(model.View(), 760, 720)
	defer tt.SetLocale("")

	// Default English
	if !tt.HasText(locales.In("en").MainHeaderTitle()) {
		t.Fatalf("expected English header; texts=%q", tt.Texts())
	}

	// Switch to Simplified Chinese
	tt.SetLocale("zh-Hans")
	if !tt.HasText(locales.In("zh-Hans").MainHeaderTitle()) {
		t.Fatalf("expected zh-Hans header %q; texts=%q", locales.In("zh-Hans").MainHeaderTitle(), tt.Texts())
	}
	wantZhBot := locales.In("zh-Hans").TabCountLabel(locales.In("zh-Hans").TabBot(), 2)
	if !tt.HasText(wantZhBot) {
		t.Fatalf("expected zh-Hans bot tab %q; texts=%q", wantZhBot, tt.Texts())
	}

	// Switch to Japanese
	tt.SetLocale("ja")
	if !tt.HasText(locales.In("ja").MainHeaderTitle()) {
		t.Fatalf("expected ja header %q; texts=%q", locales.In("ja").MainHeaderTitle(), tt.Texts())
	}

	// Switch to Arabic (RTL)
	tt.SetLocale("ar")
	if !tt.HasText(locales.In("ar").MainHeaderTitle()) {
		t.Fatalf("expected ar header %q; texts=%q", locales.In("ar").MainHeaderTitle(), tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}

func TestSettingsLanguageSelectorCallsLocaleController(t *testing.T) {
	ctrl := &stubLocaleController{
		chosen: "",
		langs:  []string{"en", "ja", "zh-Hans"},
	}
	model := app.NewModel(app.Options{
		Service:          &mockService{},
		LocaleController: ctrl,
		InitialItems:     sampleItems(),
		StartOnMain:      true,
	})
	tt := ui.NewTester(model.View(), 760, 720)

	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("System Default"); err != nil {
		t.Fatalf("open language selector: %v", err)
	}
	if err := tt.Click(locales.DisplayName("zh-Hans")); err != nil {
		t.Fatalf("select zh-Hans: %v", err)
	}

	if !slices.Contains(ctrl.history, "zh-Hans") {
		t.Fatalf("expected SetLocale(\"zh-Hans\") to be called, history=%v", ctrl.history)
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}
