package cleaner

import (
	"path/filepath"
	"testing"
)

func TestSettingsHideToTrayDefaultsAndPersistence(t *testing.T) {
	var empty Settings
	if !empty.ShouldHideToTrayOnRun() {
		t.Fatal("expected ShouldHideToTrayOnRun to default to true when unset")
	}

	orig := Settings{
		APIID:           " 12345 ",
		APIHash:         " hash ",
		Phone:           " +1234567890 ",
		HideToTrayOnRun: BoolPtr(false),
	}
	norm := orig.Normalized()
	if norm.ShouldHideToTrayOnRun() {
		t.Fatal("expected normalized false preference to stay false")
	}
	*orig.HideToTrayOnRun = true
	if norm.ShouldHideToTrayOnRun() {
		t.Fatal("expected Normalized to copy HideToTrayOnRun pointer")
	}

	store := NewFileSettingsStore(filepath.Join(t.TempDir(), "settings.json"))
	if err := store.Save(Settings{
		APIID:           "12345",
		APIHash:         "abcdef",
		Phone:           "+1234567890",
		HideToTrayOnRun: BoolPtr(false),
	}); err != nil {
		t.Fatalf("Save false: %v", err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load false: %v", err)
	}
	if loaded.HideToTrayOnRun == nil || loaded.ShouldHideToTrayOnRun() {
		t.Fatalf("expected persisted false, got %+v", loaded.HideToTrayOnRun)
	}

	if err := store.Save(Settings{
		APIID:           "12345",
		APIHash:         "abcdef",
		Phone:           "+1234567890",
		HideToTrayOnRun: BoolPtr(true),
	}); err != nil {
		t.Fatalf("Save true: %v", err)
	}
	loaded, err = store.Load()
	if err != nil {
		t.Fatalf("Load true: %v", err)
	}
	if loaded.HideToTrayOnRun == nil || !loaded.ShouldHideToTrayOnRun() {
		t.Fatalf("expected persisted true, got %+v", loaded.HideToTrayOnRun)
	}
}
