package cleaner

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Settings holds persisted user Telegram credentials and desktop behavior preferences.
type Settings struct {
	APIID           string `json:"api_id"`
	APIHash         string `json:"api_hash"`
	Phone           string `json:"phone"`
	HideToTrayOnRun *bool  `json:"hide_to_tray_on_run,omitempty"`
}

// BoolPtr returns a pointer to a copy of v.
func BoolPtr(v bool) *bool {
	return &v
}

// Normalized returns a copy of Settings with surrounding whitespace trimmed.
func (s Settings) Normalized() Settings {
	var hideToTray *bool
	if s.HideToTrayOnRun != nil {
		hideToTray = BoolPtr(*s.HideToTrayOnRun)
	}
	return Settings{
		APIID:           strings.TrimSpace(s.APIID),
		APIHash:         strings.TrimSpace(s.APIHash),
		Phone:           strings.TrimSpace(s.Phone),
		HideToTrayOnRun: hideToTray,
	}
}

// ShouldHideToTrayOnRun reports whether the main window should automatically hide
// to the system tray when a cleanup task starts. Defaults to true when unset.
func (s Settings) ShouldHideToTrayOnRun() bool {
	if s.HideToTrayOnRun == nil {
		return true
	}
	return *s.HideToTrayOnRun
}

// HasCompleteCredentials reports whether API ID, API Hash, and Phone are all set.
func (s Settings) HasCompleteCredentials() bool {
	n := s.Normalized()
	return n.APIID != "" && n.APIHash != "" && n.Phone != ""
}

// SettingsStore loads and persists user Settings.
type SettingsStore interface {
	Load() (Settings, error)
	Save(Settings) error
}

// FileSettingsStore persists Settings as a JSON file with restricted permissions.
type FileSettingsStore struct {
	path string
}

// NewFileSettingsStore returns a FileSettingsStore backed by path.
func NewFileSettingsStore(path string) *FileSettingsStore {
	return &FileSettingsStore{path: path}
}

// Path returns the underlying settings file path.
func (s *FileSettingsStore) Path() string {
	return s.path
}

// Load reads Settings from disk. Missing files return empty Settings and nil error.
func (s *FileSettingsStore) Load() (Settings, error) {
	if s == nil || strings.TrimSpace(s.path) == "" {
		return Settings{}, nil
	}
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Settings{}, nil
		}
		return Settings{}, err
	}
	var cfg Settings
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Settings{}, err
	}
	return cfg.Normalized(), nil
}

// Save writes Settings atomically to disk with 0600 permissions.
func (s *FileSettingsStore) Save(cfg Settings) error {
	if s == nil || strings.TrimSpace(s.path) == "" {
		return nil
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg.Normalized(), "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmpPath := s.path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, s.path); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

// MergeCredentials combines saved Settings with fallback Credentials (such as .env).
// Non-empty fields in saved Settings take precedence over fallback values.
func MergeCredentials(saved Settings, fallback Credentials) Credentials {
	n := saved.Normalized()
	out := fallback
	if n.APIID != "" {
		out.APIID = n.APIID
	}
	if n.APIHash != "" {
		out.APIHash = n.APIHash
	}
	if n.Phone != "" {
		out.Phone = n.Phone
	}
	return out
}
