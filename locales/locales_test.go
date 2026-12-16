package locales_test

import (
	"slices"
	"strings"
	"testing"

	"teletidy/locales"
)

var expectedLocales = []string{
	"en",
	"af", "sq", "am", "ar", "hy", "az", "eu", "be", "bn",
	"bs", "bg", "my", "ca", "zh-Hans", "zh-Hant", "hr", "cs", "da", "nl",
	"eo", "et", "fil", "fi", "fr", "gl", "ka", "de", "el", "gu",
	"he", "hi", "hu", "id", "ga", "it", "ja", "kn", "kk", "km",
	"ko", "ku", "ckb", "ky", "lv", "lt", "ms", "ml", "mt", "mr",
	"mn", "ne", "nb", "or", "ps", "fa", "pl", "pt-BR", "pt-PT", "pa",
	"ro", "ru", "sr", "si", "sk", "sl", "es", "sw", "sv", "tg",
	"ta", "te", "th", "tr", "tk", "uk", "ur", "uz", "vi",
}

func TestCatalogContainsAllRequestedLanguages(t *testing.T) {
	got := locales.Catalog.Languages()
	if len(got) != len(expectedLocales) {
		t.Fatalf("expected %d languages, got %d: %v", len(expectedLocales), len(got), got)
	}
	for _, want := range expectedLocales {
		if !slices.Contains(got, want) {
			t.Errorf("missing expected locale %q in catalog", want)
		}
	}
}

func TestDisplayNameNonEmptyForAllLanguages(t *testing.T) {
	for _, tag := range expectedLocales {
		name := locales.DisplayName(tag)
		if strings.TrimSpace(name) == "" {
			t.Errorf("DisplayName(%q) returned empty string", tag)
		}
		if name == tag {
			t.Errorf("DisplayName(%q) fell back to raw tag; add native autonym", tag)
		}
	}
}

func TestMessagesFormatAcrossAllLanguages(t *testing.T) {
	for _, tag := range expectedLocales {
		msgs := locales.In(tag)
		if got := strings.TrimSpace(msgs.AppSlogan()); got == "" {
			t.Errorf("locale %q: empty AppSlogan", tag)
		}
		if got := msgs.AboutWindowTitle("TeleTidy"); !strings.Contains(got, "TeleTidy") {
			t.Errorf("locale %q: AboutWindowTitle missing app name: %q", tag, got)
		}
		for _, n := range []int{0, 1, 2, 5, 11, 21} {
			if got := strings.TrimSpace(msgs.DialogConfirmContactMessage(n)); got == "" {
				t.Errorf("locale %q: empty DialogConfirmContactMessage(%d)", tag, n)
			}
			if got := strings.TrimSpace(msgs.LogsTotalLines(n)); got == "" {
				t.Errorf("locale %q: empty LogsTotalLines(%d)", tag, n)
			}
		}
	}
}
