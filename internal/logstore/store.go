package logstore

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	filePrefix          = "teletidy-"
	fileSuffix          = ".log"
	fileTimeLayout      = "20060102-150405"
	displayTimeLayout   = "2006-01-02 15:04:05"
	defaultMaxSessions  = 10
	defaultMaxReadBytes = 2 * 1024 * 1024
)

// Options configures a persistent per-run log store.
type Options struct {
	Dir         string
	MaxSessions int
	Mirror      io.Writer
	Level       slog.Leveler
	Now         func() time.Time
}

// Session describes a single run's log file.
type Session struct {
	ID        string
	Path      string
	StartedAt time.Time
	Current   bool
	Size      int64
}

// Label returns a human-readable label for display in UI selectors.
func (s Session) Label() string {
	ts := s.StartedAt.Format(displayTimeLayout)
	if s.StartedAt.IsZero() {
		ts = strings.TrimSuffix(strings.TrimPrefix(s.ID, filePrefix), fileSuffix)
	}
	if s.Current {
		return fmt.Sprintf("Current Run (%s)", ts)
	}
	return ts
}

// Store manages per-run log files, retention, live notifications, and a redacted slog.Logger.
type Store struct {
	dir         string
	maxSessions int
	currentID   string
	currentPath string

	writeMu sync.Mutex
	file    *os.File
	mirror  io.Writer
	closed  bool

	subMu  sync.RWMutex
	nextID int
	subs   map[int]func()

	logger *slog.Logger
}

// ParseLevel parses a LOG_LEVEL string into a slog.Level (defaulting to Info).
func ParseLevel(raw string) slog.Level {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "DEBUG":
		return slog.LevelDebug
	case "WARN", "WARNING":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// Open initializes a new log session file in opts.Dir, prunes old sessions,
// and returns a ready Store.
func Open(opts Options) (*Store, error) {
	if strings.TrimSpace(opts.Dir) == "" {
		return nil, errors.New("logstore: directory is required")
	}
	if err := os.MkdirAll(opts.Dir, 0o700); err != nil {
		return nil, fmt.Errorf("logstore: create log dir: %w", err)
	}

	maxSessions := opts.MaxSessions
	if maxSessions <= 0 {
		maxSessions = defaultMaxSessions
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	level := opts.Level
	if level == nil {
		level = ParseLevel(os.Getenv("LOG_LEVEL"))
	}

	now := nowFn()
	file, id, fullPath, err := createSessionFile(opts.Dir, now)
	if err != nil {
		return nil, err
	}

	st := &Store{
		dir:         opts.Dir,
		maxSessions: maxSessions,
		currentID:   id,
		currentPath: fullPath,
		file:        file,
		mirror:      opts.Mirror,
		subs:        make(map[int]func()),
	}

	handler := slog.NewTextHandler(&storeWriter{store: st}, &slog.HandlerOptions{
		Level:       level,
		ReplaceAttr: redactAttr,
	})
	st.logger = slog.New(handler)

	_ = st.pruneOldSessions()
	return st, nil
}

func createSessionFile(dir string, now time.Time) (*os.File, string, string, error) {
	base := filePrefix + now.Format(fileTimeLayout)
	for seq := 0; seq < 100; seq++ {
		name := base + fileSuffix
		if seq > 0 {
			name = fmt.Sprintf("%s-%02d%s", base, seq, fileSuffix)
		}
		fullPath := filepath.Join(dir, name)
		f, err := os.OpenFile(fullPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			return f, name, fullPath, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, "", "", fmt.Errorf("logstore: open session file: %w", err)
		}
	}
	return nil, "", "", errors.New("logstore: could not allocate unique log file name")
}

// Logger returns the structured logger writing to this Store.
func (s *Store) Logger() *slog.Logger {
	return s.logger
}

// Dir returns the directory containing session log files.
func (s *Store) Dir() string {
	return s.dir
}

// CurrentSessionID returns the filename ID of the active run's log.
func (s *Store) CurrentSessionID() string {
	return s.currentID
}

// CurrentSessionPath returns the full path of the active run's log file.
func (s *Store) CurrentSessionPath() string {
	return s.currentPath
}

// Subscribe registers a callback invoked whenever new log bytes are written.
// The returned function removes the subscription.
func (s *Store) Subscribe(fn func()) func() {
	if fn == nil {
		return func() {}
	}
	s.subMu.Lock()
	s.nextID++
	id := s.nextID
	s.subs[id] = fn
	s.subMu.Unlock()

	return func() {
		s.subMu.Lock()
		delete(s.subs, id)
		s.subMu.Unlock()
	}
}

func (s *Store) notify() {
	s.subMu.RLock()
	if len(s.subs) == 0 {
		s.subMu.RUnlock()
		return
	}
	fns := make([]func(), 0, len(s.subs))
	for _, fn := range s.subs {
		fns = append(fns, fn)
	}
	s.subMu.RUnlock()

	for _, fn := range fns {
		fn()
	}
}

// Close closes the active session log file.
func (s *Store) Close() error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	if s.file != nil {
		return s.file.Close()
	}
	return nil
}

// ListSessions returns all available log sessions sorted newest-first,
// with the current session always first.
func (s *Store) ListSessions() ([]Session, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, fmt.Errorf("logstore: list sessions: %w", err)
	}

	sessions := make([]Session, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !isSessionFilename(name) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		startedAt := parseSessionTime(name, info.ModTime())
		sessions = append(sessions, Session{
			ID:        name,
			Path:      filepath.Join(s.dir, name),
			StartedAt: startedAt,
			Current:   name == s.currentID,
			Size:      info.Size(),
		})
	}

	sort.Slice(sessions, func(i, j int) bool {
		if sessions[i].Current != sessions[j].Current {
			return sessions[i].Current
		}
		if !sessions[i].StartedAt.Equal(sessions[j].StartedAt) {
			return sessions[i].StartedAt.After(sessions[j].StartedAt)
		}
		return sessions[i].ID > sessions[j].ID
	})

	return sessions, nil
}

// ReadSession reads the contents of the log session identified by id.
// If the file exceeds defaultMaxReadBytes, only the trailing portion is returned.
func (s *Store) ReadSession(id string) (string, error) {
	if !isSessionFilename(id) || strings.ContainsAny(id, `/\`) {
		return "", fmt.Errorf("logstore: invalid session id %q", id)
	}
	fullPath := filepath.Join(s.dir, id)
	f, err := os.Open(fullPath)
	if err != nil {
		return "", fmt.Errorf("logstore: open session %q: %w", id, err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return "", fmt.Errorf("logstore: stat session %q: %w", id, err)
	}

	truncated := false
	if info.Size() > defaultMaxReadBytes {
		if _, err := f.Seek(info.Size()-defaultMaxReadBytes, io.SeekStart); err != nil {
			return "", fmt.Errorf("logstore: seek session %q: %w", id, err)
		}
		truncated = true
	}

	data, err := io.ReadAll(f)
	if err != nil {
		return "", fmt.Errorf("logstore: read session %q: %w", id, err)
	}

	if truncated {
		if idx := bytes.IndexByte(data, '\n'); idx >= 0 && idx+1 < len(data) {
			data = data[idx+1:]
		}
		return "... [earlier log lines truncated] ...\n" + string(data), nil
	}
	return string(data), nil
}

func (s *Store) pruneOldSessions() error {
	sessions, err := s.ListSessions()
	if err != nil {
		return err
	}
	if len(sessions) <= s.maxSessions {
		return nil
	}
	for _, old := range sessions[s.maxSessions:] {
		if old.Current {
			continue
		}
		_ = os.Remove(old.Path)
	}
	return nil
}

type storeWriter struct {
	store *Store
}

func (w *storeWriter) Write(p []byte) (int, error) {
	w.store.writeMu.Lock()
	var fileErr error
	if !w.store.closed && w.store.file != nil {
		_, fileErr = w.store.file.Write(p)
	}
	if w.store.mirror != nil {
		_, _ = w.store.mirror.Write(p)
	}
	w.store.writeMu.Unlock()

	w.store.notify()
	if fileErr != nil {
		return 0, fileErr
	}
	return len(p), nil
}

func isSessionFilename(name string) bool {
	return strings.HasPrefix(name, filePrefix) && strings.HasSuffix(name, fileSuffix) && len(name) > len(filePrefix)+len(fileSuffix)
}

func parseSessionTime(name string, fallback time.Time) time.Time {
	trimmed := strings.TrimSuffix(strings.TrimPrefix(name, filePrefix), fileSuffix)
	if len(trimmed) >= len(fileTimeLayout) {
		if t, err := time.ParseInLocation(fileTimeLayout, trimmed[:len(fileTimeLayout)], time.Local); err == nil {
			return t
		}
	}
	return fallback
}

var (
	redactedSecretsMu sync.RWMutex
	redactedSecrets   []string
)

// RegisterRedactedSecret registers a sensitive literal (such as an API hash) so
// that any occurrence inside string log attributes is replaced with [REDACTED].
func RegisterRedactedSecret(secret string) {
	s := strings.TrimSpace(secret)
	if len(s) < 6 {
		return
	}
	redactedSecretsMu.Lock()
	defer redactedSecretsMu.Unlock()
	for _, existing := range redactedSecrets {
		if existing == s {
			return
		}
	}
	redactedSecrets = append(redactedSecrets, s)
}

func scrubRegisteredSecrets(val string) string {
	redactedSecretsMu.RLock()
	secrets := redactedSecrets
	redactedSecretsMu.RUnlock()
	if len(secrets) == 0 || val == "" {
		return val
	}
	out := val
	for _, secret := range secrets {
		if strings.Contains(out, secret) {
			out = strings.ReplaceAll(out, secret, "[REDACTED]")
		}
	}
	return out
}

// redactAttr replaces values of sensitive keys and scrubs registered secrets
// so credentials and personal auth secrets are never persisted in log files.
func redactAttr(_ []string, a slog.Attr) slog.Attr {
	key := strings.ToLower(strings.TrimSpace(a.Key))
	for _, sensitive := range []string{
		"api_hash",
		"apihash",
		"api-hash",
		"phone",
		"password",
		"token",
		"cookie",
		"authorization",
		"secret",
		"code_hash",
		"verification_code",
	} {
		if key == sensitive || strings.Contains(key, sensitive) {
			return slog.String(a.Key, "[REDACTED]")
		}
	}
	if a.Value.Kind() == slog.KindString {
		if scrubbed := scrubRegisteredSecrets(a.Value.String()); scrubbed != a.Value.String() {
			return slog.String(a.Key, scrubbed)
		}
	}
	return a
}
