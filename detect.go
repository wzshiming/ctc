package ctc

import (
	"os"
	"strconv"
	"strings"
)

// IsTerminal256Color reports whether the terminal is likely to support 256 colors
// It is a heuristic that only reads environment variables (see IsTerminalTrueColor, plus TERM containing "256color"
// and Apple Terminal); it does not check whether stdout is a terminal or NO_COLOR.
func IsTerminal256Color() bool {
	return detect256Color(os.Getenv)
}

// IsTerminalTrueColor reports whether the terminal is likely to support 24-bit true color
// It is a heuristic that only reads environment variables: COLORTERM, TERM, TERM_PROGRAM, WT_SESSION,
// KONSOLE_VERSION and VTE_VERSION; it does not check whether stdout is a terminal or NO_COLOR.
// A false result does not prove the lack of support, e.g. over ssh most of these variables are not forwarded.
func IsTerminalTrueColor() bool {
	return detectTrueColor(os.Getenv)
}

// trueColorTerms are the TERM values (or prefixes followed by '-') of terminals that always support true color
var trueColorTerms = []string{
	"xterm-kitty",
	"xterm-ghostty",
	"alacritty",
	"foot",
	"wezterm",
	"ghostty",
}

// trueColorTermPrograms are the TERM_PROGRAM values of terminals that support true color
var trueColorTermPrograms = []string{
	"iTerm.app",
	"vscode",
	"WezTerm",
	"ghostty",
	"Hyper",
}

func detect256Color(getenv func(string) string) bool {
	// TrueColor terminals also support 256 colors
	if detectTrueColor(getenv) {
		return true
	}
	if strings.Contains(getenv("TERM"), "256color") {
		return true
	}
	return getenv("TERM_PROGRAM") == "Apple_Terminal"
}

func detectTrueColor(getenv func(string) string) bool {
	// The de facto standard, set by most true color terminals
	switch strings.ToLower(getenv("COLORTERM")) {
	case "truecolor", "24bit":
		return true
	}

	term := strings.ToLower(getenv("TERM"))
	if strings.HasSuffix(term, "-direct") || strings.Contains(term, "truecolor") || strings.Contains(term, "24bit") {
		return true
	}
	for _, t := range trueColorTerms {
		if term == t || strings.HasPrefix(term, t+"-") {
			return true
		}
	}

	// Windows Terminal does not set COLORTERM
	if getenv("WT_SESSION") != "" {
		return true
	}

	program := getenv("TERM_PROGRAM")
	for _, p := range trueColorTermPrograms {
		if program == p {
			return true
		}
	}

	if getenv("KONSOLE_VERSION") != "" {
		return true
	}

	// VTE based terminals (GNOME Terminal, ...) support true color since 0.36
	if v, err := strconv.Atoi(getenv("VTE_VERSION")); err == nil && v >= 3600 {
		return true
	}
	return false
}
