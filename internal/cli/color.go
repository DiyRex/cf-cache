package cli

import "os"

// colorEnabled is true when stdout is a terminal and NO_COLOR is unset.
// We probe once at init to keep the formatting helpers allocation-free.
var colorEnabled = detectColor()

func detectColor() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	// Character device => an interactive terminal rather than a pipe/file.
	if fi.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	// On Windows, ANSI escapes only render once virtual-terminal processing
	// is enabled on the console; enableVirtualTerminal is a no-op elsewhere.
	return enableVirtualTerminal()
}

func wrap(code, s string) string {
	if !colorEnabled {
		return s
	}
	return "\033[" + code + "m" + s + "\033[0m"
}

func red(s string) string    { return wrap("31", s) }
func green(s string) string  { return wrap("32", s) }
func yellow(s string) string { return wrap("33", s) }
func cyan(s string) string   { return wrap("36", s) }
func bold(s string) string   { return wrap("1", s) }
func dim(s string) string    { return wrap("2", s) }
