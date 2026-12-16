//go:build ignore

// Command check_i18n runs `go tool mygo i18n check -generated` and fails if:
//  1. the command returns a non-zero exit code,
//  2. any catalog warning is emitted (for example, missing translations), or
//  3. any locale catalog is unsupported by MyGo's Windows NSIS 3 installer.
//
// Usage:
//
//	go run ./scripts/check_i18n.go [dir]
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var ansiRegexp = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

// nsisLanguages mirrors the NSIS 3 language set enforced by MyGo's Windows
// installer builder (github.com/egoist/mygo/cmd/mygo/languages.go).
var nsisLanguages = map[string]struct{}{
	"af": {}, "ar": {}, "be": {}, "bg": {}, "bs": {}, "ca": {}, "cs": {}, "cy": {},
	"da": {}, "de": {}, "el": {}, "en": {}, "es": {}, "es-419": {}, "et": {}, "eu": {},
	"fa": {}, "fi": {}, "fr": {}, "ga": {}, "gl": {}, "he": {}, "hr": {}, "hu": {},
	"hy": {}, "id": {}, "is": {}, "it": {}, "ja": {}, "ka": {}, "ko": {}, "lb": {},
	"lt": {}, "lv": {}, "mk": {}, "mn": {}, "ms": {}, "nb": {}, "nl": {}, "nn": {},
	"no": {}, "pl": {}, "pt": {}, "pt-br": {}, "pt-pt": {}, "ro": {}, "ru": {}, "sk": {},
	"sl": {}, "sq": {}, "sr": {}, "sr-latn": {}, "sv": {}, "th": {}, "tr": {}, "uk": {},
	"uz": {}, "vi": {}, "zh-hans": {}, "zh-hant": {},
}

type mygoConfig struct {
	I18n *struct {
		Dir string `json:"dir"`
	} `json:"i18n"`
}

func main() {
	allowWarnings := flag.Bool("allow-warnings", false, "exit 0 even when catalog warnings are reported")
	flag.Parse()

	dir := "."
	if flag.NArg() > 0 {
		dir = flag.Arg(0)
	}

	cmd := exec.Command("go", "tool", "mygo", "i18n", "check", "-generated", dir)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	err := cmd.Run()
	if out.Len() > 0 {
		_, _ = os.Stdout.Write(out.Bytes())
	}

	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.ExitCode())
		}
		fmt.Fprintf(os.Stderr, "check_i18n: failed to run mygo i18n check: %v\n", err)
		os.Exit(1)
	}

	unsupported, err := checkNSISLocales(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "check_i18n: failed to inspect locales for NSIS compatibility: %v\n", err)
		os.Exit(1)
	}

	warnings := 0
	if !*allowWarnings {
		warnings = countWarnings(out.Bytes())
	}

	failed := false
	if warnings > 0 {
		fmt.Fprintf(
			os.Stderr,
			"\ncheck_i18n: failed with %d warning(s); complete missing translations in locales/*.json and run 'go tool mygo generate'\n",
			warnings,
		)
		failed = true
	}
	if len(unsupported) > 0 {
		fmt.Fprintf(
			os.Stderr,
			"\ncheck_i18n: %d locale(s) are not supported by Windows NSIS 3 installers: %s\n",
			len(unsupported),
			strings.Join(unsupported, ", "),
		)
		failed = true
	}
	if failed {
		os.Exit(1)
	}
}

func countWarnings(output []byte) int {
	count := 0
	scanner := bufio.NewScanner(bytes.NewReader(output))
	for scanner.Scan() {
		line := strings.TrimSpace(ansiRegexp.ReplaceAllString(scanner.Text(), ""))
		if strings.Contains(line, ": warning:") || strings.HasPrefix(line, "▲ ") {
			count++
		}
	}
	return count
}

func checkNSISLocales(dir string) ([]string, error) {
	localesDir := filepath.Join(dir, "locales")
	if raw, err := os.ReadFile(filepath.Join(dir, "mygo.json")); err == nil {
		var cfg mygoConfig
		if err := json.Unmarshal(raw, &cfg); err != nil {
			return nil, fmt.Errorf("parse mygo.json: %w", err)
		}
		if cfg.I18n != nil && cfg.I18n.Dir != "" {
			localesDir = filepath.Join(dir, cfg.I18n.Dir)
		}
	}

	files, err := filepath.Glob(filepath.Join(localesDir, "*.json"))
	if err != nil {
		return nil, err
	}

	var unsupported []string
	for _, f := range files {
		tag := strings.TrimSuffix(filepath.Base(f), ".json")
		if !isNSISSupported(tag) {
			unsupported = append(unsupported, tag)
		}
	}
	sort.Strings(unsupported)
	return unsupported, nil
}

func isNSISSupported(tag string) bool {
	parts := strings.Split(strings.ToLower(strings.ReplaceAll(tag, "_", "-")), "-")
	if len(parts) == 0 || parts[0] == "" {
		return false
	}
	lang := parts[0]
	var script, region string
	for _, p := range parts[1:] {
		if len(p) == 4 && script == "" {
			script = p
		} else if (len(p) == 2 || len(p) == 3) && region == "" {
			region = p
		}
	}

	candidates := make([]string, 0, 3)
	if region != "" {
		candidates = append(candidates, lang+"-"+region)
	}
	if script != "" {
		candidates = append(candidates, lang+"-"+script)
	}
	candidates = append(candidates, lang)

	for _, c := range candidates {
		if _, ok := nsisLanguages[c]; ok {
			return true
		}
	}
	return false
}
