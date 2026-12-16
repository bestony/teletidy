package cleaner

import (
	"bufio"
	"log/slog"
	"os"
	"strings"
)

// Credentials holds Telegram API credentials and session file location.
type Credentials struct {
	APIID       string
	APIHash     string
	Phone       string
	SessionPath string
}

// HasAPICredentials reports whether both API ID and API Hash are non-empty.
func (c Credentials) HasAPICredentials() bool {
	return strings.TrimSpace(c.APIID) != "" && strings.TrimSpace(c.APIHash) != ""
}

// HasComplete reports whether API ID, API Hash, and Phone are all non-empty.
func (c Credentials) HasComplete() bool {
	return c.HasAPICredentials() && strings.TrimSpace(c.Phone) != ""
}

// LoadCredentialsFromEnv reads API_ID, API_HASH, and PHONE from environment variables,
// falling back to values in the provided .env file paths (first match wins per key).
func LoadCredentialsFromEnv(envPaths ...string) Credentials {
	fileVals := make(map[string]string)
	for _, path := range envPaths {
		if path == "" {
			continue
		}
		parseEnvFile(path, fileVals)
	}

	lookup := func(key string) string {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return v
		}
		return strings.TrimSpace(fileVals[key])
	}

	return Credentials{
		APIID:   lookup("API_ID"),
		APIHash: lookup("API_HASH"),
		Phone:   lookup("PHONE"),
	}
}

func parseEnvFile(path string, dst map[string]string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		if _, exists := dst[key]; !exists {
			dst[key] = val
		}
	}
}

// NewLogger creates a structured, redacted slog.Logger configured from LOG_LEVEL (default INFO).
func NewLogger() *slog.Logger {
	level := slog.LevelInfo
	switch strings.ToUpper(strings.TrimSpace(os.Getenv("LOG_LEVEL"))) {
	case "DEBUG":
		level = slog.LevelDebug
	case "WARN", "WARNING":
		level = slog.LevelWarn
	case "ERROR":
		level = slog.LevelError
	}
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level:       level,
		ReplaceAttr: redactFallbackAttr,
	})
	return slog.New(handler)
}

func redactFallbackAttr(_ []string, a slog.Attr) slog.Attr {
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
	return a
}
