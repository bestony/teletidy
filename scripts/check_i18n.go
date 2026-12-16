//go:build ignore

// Command check_i18n runs `go tool mygo i18n check -generated` and fails if
// the command returns an error or emits any catalog warning (for example,
// missing translations in locale files).
//
// Usage:
//
//	go run ./scripts/check_i18n.go [dir]
package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

var ansiRegexp = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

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

	if *allowWarnings {
		return
	}

	warnings := countWarnings(out.Bytes())
	if warnings > 0 {
		fmt.Fprintf(
			os.Stderr,
			"\ncheck_i18n: failed with %d warning(s); complete missing translations in locales/*.json and run 'go tool mygo generate'\n",
			warnings,
		)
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
