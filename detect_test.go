package ctc

import (
	"testing"
)

type env map[string]string

func (e env) get(key string) string { return e[key] }

var detectCases = []struct {
	env       env
	trueColor bool
	color256  bool
}{
	{env{}, false, false},
	{env{"TERM": "xterm"}, false, false},
	{env{"TERM": "dumb"}, false, false},
	{env{"COLORTERM": "yes", "TERM": "xterm"}, false, false},

	// 256 colors only
	{env{"TERM": "xterm-256color"}, false, true},
	{env{"TERM": "screen-256color"}, false, true},
	{env{"COLORTERM": "yes", "TERM": "xterm-256color"}, false, true},
	{env{"TERM_PROGRAM": "Apple_Terminal", "TERM": "xterm"}, false, true},
	{env{"VTE_VERSION": "3400", "TERM": "xterm-256color"}, false, true},
	{env{"VTE_VERSION": "abc", "TERM": "xterm-256color"}, false, true},

	// COLORTERM
	{env{"COLORTERM": "truecolor"}, true, true},
	{env{"COLORTERM": "24bit"}, true, true},
	{env{"COLORTERM": "TrueColor"}, true, true},
	{env{"COLORTERM": "truecolor", "TERM": "dumb"}, true, true},

	// TERM
	{env{"TERM": "xterm-direct"}, true, true},
	{env{"TERM": "iterm2-truecolor"}, true, true},
	{env{"TERM": "st-24bit"}, true, true},
	{env{"TERM": "xterm-kitty"}, true, true},
	{env{"TERM": "xterm-ghostty"}, true, true},
	{env{"TERM": "alacritty"}, true, true},
	{env{"TERM": "alacritty-direct"}, true, true},
	{env{"TERM": "foot"}, true, true},
	{env{"TERM": "foot-extra"}, true, true},
	{env{"TERM": "wezterm"}, true, true},
	{env{"TERM": "footloose"}, false, false},

	// Terminal specific variables
	{env{"WT_SESSION": "c8a1b5f2-0000-0000-0000-000000000000"}, true, true},
	{env{"TERM_PROGRAM": "iTerm.app", "TERM": "xterm-256color"}, true, true},
	{env{"TERM_PROGRAM": "vscode", "TERM": "xterm-256color"}, true, true},
	{env{"TERM_PROGRAM": "WezTerm"}, true, true},
	{env{"TERM_PROGRAM": "ghostty"}, true, true},
	{env{"TERM_PROGRAM": "Hyper"}, true, true},
	{env{"KONSOLE_VERSION": "230804", "TERM": "xterm-256color"}, true, true},
	{env{"VTE_VERSION": "3600", "TERM": "xterm-256color"}, true, true},
	{env{"VTE_VERSION": "7200", "TERM": "xterm-256color"}, true, true},
}

func TestDetect(t *testing.T) {
	for _, tc := range detectCases {
		if got := detectTrueColor(tc.env.get); got != tc.trueColor {
			t.Errorf("detectTrueColor(%v): got %v want %v", tc.env, got, tc.trueColor)
		}
		if got := detect256Color(tc.env.get); got != tc.color256 {
			t.Errorf("detect256Color(%v): got %v want %v", tc.env, got, tc.color256)
		}
	}
}

func TestDetectStandard(t *testing.T) {
	cases := []struct {
		env  env
		want bool
	}{
		{env{}, false},
		{env{"TERM": "dumb"}, false},
		{env{"TERM": "DUMB"}, false},
		{env{"TERM": "xterm"}, true},
		{env{"TERM": "linux"}, true},
		{env{"TERM": "vt100"}, true},
		{env{"TERM": "screen"}, true},
		{env{"COLORTERM": "yes"}, true},
		{env{"COLORTERM": "yes", "TERM": "dumb"}, true},
		{env{"TERM_PROGRAM": "Apple_Terminal"}, true},
	}
	for _, tc := range cases {
		if got := detectStandard(tc.env.get); got != tc.want {
			t.Errorf("detectStandard(%v): got %v want %v", tc.env, got, tc.want)
		}
	}

	// 256 colors always imply the standard colors
	for _, tc := range detectCases {
		if tc.color256 && !detectStandard(tc.env.get) {
			t.Errorf("detectStandard(%v): got false but detect256Color is true", tc.env)
		}
	}
}

// The exported functions read the real environment, a mode always implies the lower ones
func TestIsTerminal(t *testing.T) {
	trueColor, color256, standard := IsTerminalTrueColor(), IsTerminal256Color(), IsTerminalStandard()
	if trueColor && !color256 {
		t.Errorf("IsTerminalTrueColor() is true but IsTerminal256Color() is false")
	}
	if color256 && !standard {
		t.Errorf("IsTerminal256Color() is true but IsTerminalStandard() is false")
	}
}
