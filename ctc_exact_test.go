package ctc

import (
	"io/ioutil"
	"strings"
	"testing"
)

const allStyles = Bold | Dim | Italic | Underline | Blink | Negative | Hidden | Strike

func TestExactSequences(t *testing.T) {
	cases := []struct {
		expr string
		c    Color
		str  string
		name string
		info string
	}{
		// Color
		{"Reset", Reset,
			"\x1b[0m", "Reset", "Reset"},
		{"ForegroundRed", ForegroundRed,
			"\x1b[0;31m", "ForegroundRed", "ForegroundRed"},
		{"ForegroundBright", ForegroundBright,
			"\x1b[0;90m", "ForegroundBrightBlack", "ForegroundBright | ForegroundBlack"},
		{"ForegroundBright|ForegroundRed", ForegroundBright | ForegroundRed,
			"\x1b[0;91m", "ForegroundBrightRed", "ForegroundBright | ForegroundRed"},
		{"BackgroundBright|BackgroundWhite", BackgroundBright | BackgroundWhite,
			"\x1b[0;107m", "BackgroundBrightWhite", "BackgroundBright | BackgroundWhite"},
		{"ForegroundBlue|BackgroundYellow|Underline", ForegroundBlue | BackgroundYellow | Underline,
			"\x1b[0;34;43;4m", "ForegroundBlueBackgroundYellowUnderline", "ForegroundBlue | BackgroundYellow | Underline"},
		{"Bold|Italic|Underline", Bold | Italic | Underline,
			"\x1b[0;1;3;4m", "BoldItalicUnderline", "Bold | Italic | Underline"},
		{"Negative", Negative,
			"\x1b[0;7m", "Negative", "Negative"},
		{"ForegroundBright|ForegroundWhite|BackgroundBright|BackgroundWhite|allStyles", ForegroundBright | ForegroundWhite | BackgroundBright | BackgroundWhite | allStyles,
			"\x1b[0;97;107;1;2;3;4;5;7;8;9m",
			"ForegroundBrightWhiteBackgroundBrightWhiteBoldDimItalicUnderlineBlinkNegativeHiddenStrike",
			"ForegroundBright | ForegroundWhite | BackgroundBright | BackgroundWhite | Bold | Dim | Italic | Underline | Blink | Negative | Hidden | Strike"},

		// Color256
		{"ForegroundColor256(0)", ForegroundColor256(0),
			"\x1b[0;38;5;0m", "ForegroundColor256(0)", "ForegroundColor256(0)"},
		{"ForegroundColor256(196)", ForegroundColor256(196),
			"\x1b[0;38;5;196m", "ForegroundColor256(196)", "ForegroundColor256(196)"},
		{"BackgroundColor256(16)", BackgroundColor256(16),
			"\x1b[0;48;5;16m", "BackgroundColor256(16)", "BackgroundColor256(16)"},
		{"BackgroundColor256(7)|ForegroundColor256(200)", BackgroundColor256(7) | ForegroundColor256(200),
			"\x1b[0;38;5;200;48;5;7m", "ForegroundColor256(200)BackgroundColor256(7)", "ForegroundColor256(200) | BackgroundColor256(7)"},
		{"ForegroundColor256(208)|Bold|Underline", ForegroundColor256(208) | Bold | Underline,
			"\x1b[0;38;5;208;1;4m", "ForegroundColor256(208)BoldUnderline", "ForegroundColor256(208) | Bold | Underline"},
		{"ForegroundColor256(255)|BackgroundColor256(255)|allStyles", ForegroundColor256(255) | BackgroundColor256(255) | allStyles,
			"\x1b[0;38;5;255;48;5;255;1;2;3;4;5;7;8;9m",
			"ForegroundColor256(255)BackgroundColor256(255)BoldDimItalicUnderlineBlinkNegativeHiddenStrike",
			"ForegroundColor256(255) | BackgroundColor256(255) | Bold | Dim | Italic | Underline | Blink | Negative | Hidden | Strike"},

		// TrueColor
		{"ForegroundTrueColor(0,0,0)", ForegroundTrueColor(0, 0, 0),
			"\x1b[0;38;2;0;0;0m", "ForegroundTrueColor(0,0,0)", "ForegroundTrueColor(0,0,0)"},
		{"ForegroundTrueColor(1,2,3)", ForegroundTrueColor(1, 2, 3),
			"\x1b[0;38;2;1;2;3m", "ForegroundTrueColor(1,2,3)", "ForegroundTrueColor(1,2,3)"},
		{"BackgroundTrueColor(255,128,0)", BackgroundTrueColor(255, 128, 0),
			"\x1b[0;48;2;255;128;0m", "BackgroundTrueColor(255,128,0)", "BackgroundTrueColor(255,128,0)"},
		{"BackgroundTrueColor(4,5,6)|ForegroundTrueColor(1,2,3)", BackgroundTrueColor(4, 5, 6) | ForegroundTrueColor(1, 2, 3),
			"\x1b[0;38;2;1;2;3;48;2;4;5;6m", "ForegroundTrueColor(1,2,3)BackgroundTrueColor(4,5,6)", "ForegroundTrueColor(1,2,3) | BackgroundTrueColor(4,5,6)"},
		{"ForegroundTrueColor(255,255,255)|BackgroundTrueColor(255,255,255)|allStyles", ForegroundTrueColor(255, 255, 255) | BackgroundTrueColor(255, 255, 255) | allStyles,
			"\x1b[0;38;2;255;255;255;48;2;255;255;255;1;2;3;4;5;7;8;9m",
			"ForegroundTrueColor(255,255,255)BackgroundTrueColor(255,255,255)BoldDimItalicUnderlineBlinkNegativeHiddenStrike",
			"ForegroundTrueColor(255,255,255) | BackgroundTrueColor(255,255,255) | Bold | Dim | Italic | Underline | Blink | Negative | Hidden | Strike"},

		// Different modes in the foreground and the background
		{"ForegroundRed|BackgroundColor256(200)", ForegroundRed | BackgroundColor256(200),
			"\x1b[0;31;48;5;200m", "ForegroundRedBackgroundColor256(200)", "ForegroundRed | BackgroundColor256(200)"},
		{"BackgroundRed|ForegroundColor256(200)", BackgroundRed | ForegroundColor256(200),
			"\x1b[0;38;5;200;41m", "ForegroundColor256(200)BackgroundRed", "ForegroundColor256(200) | BackgroundRed"},
		{"ForegroundTrueColor(1,2,3)|BackgroundColor256(7)|Bold", ForegroundTrueColor(1, 2, 3) | BackgroundColor256(7) | Bold,
			"\x1b[0;38;2;1;2;3;48;5;7;1m", "ForegroundTrueColor(1,2,3)BackgroundColor256(7)Bold", "ForegroundTrueColor(1,2,3) | BackgroundColor256(7) | Bold"},
		{"BackgroundTrueColor(4,5,6)|ForegroundBright|ForegroundBlue", BackgroundTrueColor(4, 5, 6) | ForegroundBright | ForegroundBlue,
			"\x1b[0;94;48;2;4;5;6m", "ForegroundBrightBlueBackgroundTrueColor(4,5,6)", "ForegroundBright | ForegroundBlue | BackgroundTrueColor(4,5,6)"},
		{"ForegroundColor256(1)|BackgroundBright|BackgroundWhite", ForegroundColor256(1) | BackgroundBright | BackgroundWhite,
			"\x1b[0;38;5;1;107m", "ForegroundColor256(1)BackgroundBrightWhite", "ForegroundColor256(1) | BackgroundBright | BackgroundWhite"},

		// Two modes in the same foreground / background: it is ignored
		{"ForegroundRed|ForegroundColor256(1)", ForegroundRed | ForegroundColor256(1),
			"\x1b[0m", "Reset", "Reset"},
		{"ForegroundRed|ForegroundColor256(196)", ForegroundRed | ForegroundColor256(196),
			"\x1b[0m", "Reset", "Reset"},
		{"ForegroundColor256(196)|ForegroundBright", ForegroundColor256(196) | ForegroundBright,
			"\x1b[0m", "Reset", "Reset"},
		{"ForegroundBlack|ForegroundTrueColor(1,2,3)", ForegroundBlack | ForegroundTrueColor(1, 2, 3),
			"\x1b[0m", "Reset", "Reset"},
		{"ForegroundColor256(1)|ForegroundTrueColor(1,2,4)", ForegroundColor256(1) | ForegroundTrueColor(1, 2, 4),
			"\x1b[0m", "Reset", "Reset"},
		{"ForegroundBlack|ForegroundColor256(1)|ForegroundTrueColor(1,2,4)", ForegroundBlack | ForegroundColor256(1) | ForegroundTrueColor(1, 2, 4),
			"\x1b[0m", "Reset", "Reset"},
		{"BackgroundRed|BackgroundColor256(1)", BackgroundRed | BackgroundColor256(1),
			"\x1b[0m", "Reset", "Reset"},
		{"BackgroundRed|BackgroundColor256(196)", BackgroundRed | BackgroundColor256(196),
			"\x1b[0m", "Reset", "Reset"},
		{"BackgroundColor256(196)|BackgroundBright", BackgroundColor256(196) | BackgroundBright,
			"\x1b[0m", "Reset", "Reset"},
		{"BackgroundBlack|BackgroundTrueColor(1,2,3)", BackgroundBlack | BackgroundTrueColor(1, 2, 3),
			"\x1b[0m", "Reset", "Reset"},
		{"BackgroundColor256(1)|BackgroundTrueColor(1,2,4)", BackgroundColor256(1) | BackgroundTrueColor(1, 2, 4),
			"\x1b[0m", "Reset", "Reset"},
		{"BackgroundBlack|BackgroundColor256(1)|BackgroundTrueColor(1,2,4)", BackgroundBlack | BackgroundColor256(1) | BackgroundTrueColor(1, 2, 4),
			"\x1b[0m", "Reset", "Reset"},
		{"ForegroundRed|ForegroundColor256(1)|Bold", ForegroundRed | ForegroundColor256(1) | Bold,
			"\x1b[0;1m", "Bold", "Bold"},
		{"ForegroundRed|ForegroundColor256(1)|BackgroundColor256(4)|Bold", ForegroundRed | ForegroundColor256(1) | BackgroundColor256(4) | Bold,
			"\x1b[0;48;5;4;1m", "BackgroundColor256(4)Bold", "BackgroundColor256(4) | Bold"},
		{"ForegroundRed|BackgroundColor256(4)|BackgroundTrueColor(0,0,0)|Bold", ForegroundRed | BackgroundColor256(4) | BackgroundTrueColor(0, 0, 0) | Bold,
			"\x1b[0;31;1m", "ForegroundRedBold", "ForegroundRed | Bold"},
		{"ForegroundRed|ForegroundColor256(1)|BackgroundColor256(4)|BackgroundTrueColor(0,0,0)", ForegroundRed | ForegroundColor256(1) | BackgroundColor256(4) | BackgroundTrueColor(0, 0, 0),
			"\x1b[0m", "Reset", "Reset"},

		// The reserved style bits (SGR 6 and bit 9) are ignored
		{"ForegroundRed|1<<5|1<<9", ForegroundRed | 1<<5 | 1<<9,
			"\x1b[0;31m", "ForegroundRed", "ForegroundRed"},
		{"Color(1<<5|1<<9)", Color(1<<5 | 1<<9),
			"\x1b[0m", "Reset", "Reset"},
	}
	for _, tc := range cases {
		if got := tc.c.String(); got != tc.str {
			t.Errorf("%s String(): got %q want %q", tc.expr, got, tc.str)
		}
		if got := string(tc.c.Bytes()); got != tc.str {
			t.Errorf("%s Bytes(): got %q want %q", tc.expr, got, tc.str)
		}
		if got := tc.c.Name(); got != tc.name {
			t.Errorf("%s Name(): got %q want %q", tc.expr, got, tc.name)
		}
		if got := tc.c.Info(); got != tc.info {
			t.Errorf("%s Info(): got %q want %q", tc.expr, got, tc.info)
		}
	}
}

// The layout of Color, bit n-1 of the styles is SGR code n
func TestLayout(t *testing.T) {
	cases := []struct {
		name string
		c    Color
		want uint64
	}{
		{"Bold", Bold, 1 << 0},
		{"Dim", Dim, 1 << 1},
		{"Italic", Italic, 1 << 2},
		{"Underline", Underline, 1 << 3},
		{"Blink", Blink, 1 << 4},
		{"Negative", Negative, 1 << 6},
		{"Hidden", Hidden, 1 << 7},
		{"Strike", Strike, 1 << 8},
		{"ForegroundBlack", ForegroundBlack, 1 << 10},
		{"ForegroundWhite", ForegroundWhite, 1<<10 | 7<<13},
		{"ForegroundBright", ForegroundBright, 1<<10 | 8<<13},
		{"ForegroundColor256(255)", ForegroundColor256(255), 1<<11 | 0xFF<<13},
		{"ForegroundTrueColor(255,255,255)", ForegroundTrueColor(255, 255, 255), 1<<12 | 0xFFFFFF<<13},
		{"BackgroundBlack", BackgroundBlack, 1 << 37},
		{"BackgroundWhite", BackgroundWhite, 1<<37 | 7<<40},
		{"BackgroundBright", BackgroundBright, 1<<37 | 8<<40},
		{"BackgroundColor256(255)", BackgroundColor256(255), 1<<38 | 0xFF<<40},
		{"BackgroundTrueColor(255,255,255)", BackgroundTrueColor(255, 255, 255), 1<<39 | 0xFFFFFF<<40},
	}
	for _, tc := range cases {
		if uint64(tc.c) != tc.want {
			t.Errorf("%s: got %#x want %#x", tc.name, uint64(tc.c), tc.want)
		}
	}
	for _, st := range styles {
		if want := Color(1) << (st.code - '1'); st.bit != want {
			t.Errorf("%s (SGR %c): got bit %#x want %#x", st.name, st.code, uint64(st.bit), uint64(want))
		}
	}

	// No field overlaps another one, the reserved style bits included, and together they are all 64 bits
	fields := []Color{0x3FF, foregroundModeMask, foregroundValueMask, backgroundModeMask, backgroundValueMask}
	var all Color
	for _, f := range fields {
		if all&f != 0 {
			t.Errorf("field %#x overlaps %#x", uint64(f), uint64(all))
		}
		all |= f
	}
	if all != ^Color(0) {
		t.Errorf("fields cover %#x, want all 64 bits", uint64(all))
	}
	if styleMask&^0x3FF != 0 {
		t.Errorf("styleMask %#x is outside of the style bits", uint64(styleMask))
	}
}

// Every value survives being spread over the bits of a Color, next to any other field
func TestValueFields(t *testing.T) {
	noise := []Color{0, allStyles, BackgroundTrueColor(255, 255, 255) | allStyles, BackgroundBright | BackgroundWhite}
	bgNoise := []Color{0, allStyles, ForegroundTrueColor(255, 255, 255) | allStyles, ForegroundBright | ForegroundWhite}
	for bit := uint(0); bit < 24; bit++ {
		v := uint32(1) << bit
		r, g, b := uint8(v>>16), uint8(v>>8), uint8(v)
		for i := range noise {
			if got := (ForegroundTrueColor(r, g, b) | noise[i]).foregroundValue(); got != v {
				t.Errorf("foreground value %#x with %s: got %#x", v, noise[i].Info(), got)
			}
			if got := (BackgroundTrueColor(r, g, b) | bgNoise[i]).backgroundValue(); got != v {
				t.Errorf("background value %#x with %s: got %#x", v, bgNoise[i].Info(), got)
			}
		}
	}
}

func TestConvert(t *testing.T) {
	cases := []struct {
		expr      string
		c         Color
		standard  Color
		color256  Color
		trueColor Color
	}{
		{"Reset", Reset, Reset, Reset, Reset},
		{"Bold", Bold, Bold, Bold, Bold},

		// From standard colors
		{"ForegroundRed", ForegroundRed,
			ForegroundRed, ForegroundColor256(1), ForegroundTrueColor(128, 0, 0)},
		{"BackgroundBright|BackgroundBlue", BackgroundBright | BackgroundBlue,
			BackgroundBright | BackgroundBlue, BackgroundColor256(12), BackgroundTrueColor(0, 0, 255)},
		{"ForegroundBright", ForegroundBright,
			ForegroundBright, ForegroundColor256(8), ForegroundTrueColor(128, 128, 128)},
		{"ForegroundBlue|BackgroundYellow|Underline", ForegroundBlue | BackgroundYellow | Underline,
			ForegroundBlue | BackgroundYellow | Underline,
			ForegroundColor256(4) | BackgroundColor256(3) | Underline,
			ForegroundTrueColor(0, 0, 128) | BackgroundTrueColor(128, 128, 0) | Underline},

		// From 256 colors
		{"ForegroundColor256(0)", ForegroundColor256(0),
			ForegroundBlack, ForegroundColor256(0), ForegroundTrueColor(0, 0, 0)},
		{"BackgroundColor256(15)", BackgroundColor256(15),
			BackgroundBright | BackgroundWhite, BackgroundColor256(15), BackgroundTrueColor(255, 255, 255)},
		{"ForegroundColor256(196)", ForegroundColor256(196),
			ForegroundBright | ForegroundRed, ForegroundColor256(196), ForegroundTrueColor(255, 0, 0)},
		{"BackgroundColor256(208)", BackgroundColor256(208),
			BackgroundBright | BackgroundYellow, BackgroundColor256(208), BackgroundTrueColor(255, 135, 0)},
		{"ForegroundColor256(244)", ForegroundColor256(244),
			ForegroundBright | ForegroundBlack, ForegroundColor256(244), ForegroundTrueColor(128, 128, 128)},
		{"ForegroundColor256(16)", ForegroundColor256(16),
			ForegroundBlack, ForegroundColor256(16), ForegroundTrueColor(0, 0, 0)},

		// From true colors
		{"ForegroundTrueColor(255,0,0)", ForegroundTrueColor(255, 0, 0),
			ForegroundBright | ForegroundRed, ForegroundColor256(196), ForegroundTrueColor(255, 0, 0)},
		{"BackgroundTrueColor(0,0,255)", BackgroundTrueColor(0, 0, 255),
			BackgroundBright | BackgroundBlue, BackgroundColor256(21), BackgroundTrueColor(0, 0, 255)},
		{"ForegroundTrueColor(0,0,0)", ForegroundTrueColor(0, 0, 0),
			ForegroundBlack, ForegroundColor256(16), ForegroundTrueColor(0, 0, 0)},
		{"ForegroundTrueColor(120,10,10)", ForegroundTrueColor(120, 10, 10),
			ForegroundRed, ForegroundColor256(88), ForegroundTrueColor(120, 10, 10)},
		{"ForegroundTrueColor(128,128,128)|BackgroundTrueColor(255,135,0)",
			ForegroundTrueColor(128, 128, 128) | BackgroundTrueColor(255, 135, 0),
			ForegroundBright | ForegroundBlack | BackgroundBright | BackgroundYellow,
			ForegroundColor256(244) | BackgroundColor256(208),
			ForegroundTrueColor(128, 128, 128) | BackgroundTrueColor(255, 135, 0)},
		{"ForegroundTrueColor(0,255,0)|allStyles", ForegroundTrueColor(0, 255, 0) | allStyles,
			ForegroundBright | ForegroundGreen | allStyles,
			ForegroundColor256(46) | allStyles,
			ForegroundTrueColor(0, 255, 0) | allStyles},

		// Different modes in the foreground and the background
		{"ForegroundRed|BackgroundTrueColor(255,255,255)|Bold", ForegroundRed | BackgroundTrueColor(255, 255, 255) | Bold,
			ForegroundRed | BackgroundBright | BackgroundWhite | Bold,
			ForegroundColor256(1) | BackgroundColor256(231) | Bold,
			ForegroundTrueColor(128, 0, 0) | BackgroundTrueColor(255, 255, 255) | Bold},
		{"ForegroundColor256(21)|BackgroundBlack", ForegroundColor256(21) | BackgroundBlack,
			ForegroundBright | ForegroundBlue | BackgroundBlack,
			ForegroundColor256(21) | BackgroundColor256(0),
			ForegroundTrueColor(0, 0, 255) | BackgroundTrueColor(0, 0, 0)},

		// Two modes in the same foreground / background: it is cleared
		{"ForegroundRed|ForegroundTrueColor(0,0,0)", ForegroundRed | ForegroundTrueColor(0, 0, 0),
			Reset, Reset, Reset},
		{"BackgroundColor256(9)|BackgroundTrueColor(0,0,0)", BackgroundColor256(9) | BackgroundTrueColor(0, 0, 0),
			Reset, Reset, Reset},
		{"ForegroundRed|ForegroundColor256(196)|ForegroundTrueColor(1,2,3)", ForegroundRed | ForegroundColor256(196) | ForegroundTrueColor(1, 2, 3),
			Reset, Reset, Reset},
		{"ForegroundRed|ForegroundColor256(196)|BackgroundColor256(9)|Bold", ForegroundRed | ForegroundColor256(196) | BackgroundColor256(9) | Bold,
			BackgroundBright | BackgroundRed | Bold, BackgroundColor256(9) | Bold, BackgroundTrueColor(255, 0, 0) | Bold},
		{"ForegroundColor256(9)|BackgroundRed|BackgroundTrueColor(1,2,3)|Bold", ForegroundColor256(9) | BackgroundRed | BackgroundTrueColor(1, 2, 3) | Bold,
			ForegroundBright | ForegroundRed | Bold, ForegroundColor256(9) | Bold, ForegroundTrueColor(255, 0, 0) | Bold},
	}
	for _, tc := range cases {
		if got := tc.c.Standard(); got != tc.standard {
			t.Errorf("%s Standard(): got %q want %q", tc.expr, got.Info(), tc.standard.Info())
		}
		if got := tc.c.Color256(); got != tc.color256 {
			t.Errorf("%s Color256(): got %q want %q", tc.expr, got.Info(), tc.color256.Info())
		}
		if got := tc.c.TrueColor(); got != tc.trueColor {
			t.Errorf("%s TrueColor(): got %q want %q", tc.expr, got.Info(), tc.trueColor.Info())
		}
	}

	// Converting to a higher mode and back gives the same color
	ForEach(func(c Color) {
		if got := c.Color256().Standard(); got != c {
			t.Errorf("%s Color256().Standard(): got %q", c.Info(), got.Info())
		}
		if got := c.TrueColor().Standard(); got != c {
			t.Errorf("%s TrueColor().Standard(): got %q", c.Info(), got.Info())
		}
	})
	for n := 16; n < 256; n++ {
		c := ForegroundColor256(uint8(n)) | BackgroundColor256(uint8(n))
		if got := c.TrueColor().Color256(); got != c {
			t.Errorf("%s TrueColor().Color256(): got %q", c.Info(), got.Info())
		}
	}
}

func TestCubeLevelBoundaries(t *testing.T) {
	levels := []struct{ v, want uint8 }{
		{0, 0}, {47, 0}, {48, 1}, {95, 1}, {114, 1}, {115, 2}, {135, 2}, {154, 2},
		{155, 3}, {175, 3}, {194, 3}, {195, 4}, {215, 4}, {234, 4}, {235, 5}, {255, 5},
	}
	for _, tc := range levels {
		if got := rgbToCubeLevel(tc.v); got != tc.want {
			t.Errorf("rgbToCubeLevel(%d): got %d want %d", tc.v, got, tc.want)
		}
	}
}

func TestRGBToColor256(t *testing.T) {
	cases := []struct{ r, g, b, want uint8 }{
		// Exact cube colors
		{0, 0, 0, 16},
		{255, 0, 0, 196},
		{0, 255, 0, 46},
		{0, 0, 255, 21},
		{255, 255, 255, 231},
		{95, 95, 95, 59},
		{255, 135, 0, 208},
		// Nearest cube color
		{115, 155, 195, 110},
		{250, 10, 10, 196},
		// Grays go to the grayscale ramp when it is closer
		{1, 1, 1, 16},
		{2, 2, 2, 16},
		{5, 5, 5, 232},
		{8, 8, 8, 232},
		{18, 18, 18, 233},
		{128, 128, 128, 244},
		{238, 238, 238, 255},
		{240, 240, 240, 255},
		{250, 250, 250, 231},
		// Near gray
		{130, 128, 126, 244},
	}
	for _, tc := range cases {
		if got := rgbToColor256(tc.r, tc.g, tc.b); got != tc.want {
			t.Errorf("rgbToColor256(%d,%d,%d): got %d want %d", tc.r, tc.g, tc.b, got, tc.want)
		}
	}
}

// rgbToColor256 must never pick a color that is further away than both
// the nearest cube color and the nearest gray, and must invert color256ToRGB
func TestRGBToColor256Nearest(t *testing.T) {
	for n := 16; n < 256; n++ {
		r, g, b := color256ToRGB(uint8(n))
		got := rgbToColor256(r, g, b)
		if gr, gg, gb := color256ToRGB(got); gr != r || gg != g || gb != b {
			t.Errorf("rgbToColor256(color256ToRGB(%d)): got %d (%d,%d,%d) want (%d,%d,%d)", n, got, gr, gg, gb, r, g, b)
		}
	}

	for r := 0; r < 256; r += 5 {
		for g := 0; g < 256; g += 5 {
			for b := 0; b < 256; b += 5 {
				got := rgbToColor256(uint8(r), uint8(g), uint8(b))
				if got < 16 {
					t.Fatalf("rgbToColor256(%d,%d,%d): got standard color %d", r, g, b, got)
				}
				gr, gg, gb := color256ToRGB(got)
				d := distanceSquare(gr, gg, gb, uint8(r), uint8(g), uint8(b))
				for n := 16; n < 232; n++ {
					cr, cg, cb := color256ToRGB(uint8(n))
					if distanceSquare(cr, cg, cb, uint8(r), uint8(g), uint8(b)) < d {
						t.Fatalf("rgbToColor256(%d,%d,%d): got %d but cube color %d is closer", r, g, b, got, n)
					}
				}
			}
		}
	}
}

func TestColor256ToRGB(t *testing.T) {
	cases := []struct{ n, r, g, b uint8 }{
		{0, 0, 0, 0},
		{7, 192, 192, 192},
		{9, 255, 0, 0},
		{15, 255, 255, 255},
		{16, 0, 0, 0},
		{196, 255, 0, 0},
		{208, 255, 135, 0},
		{231, 255, 255, 255},
		{232, 8, 8, 8},
		{244, 128, 128, 128},
		{255, 238, 238, 238},
	}
	for _, tc := range cases {
		if r, g, b := color256ToRGB(tc.n); r != tc.r || g != tc.g || b != tc.b {
			t.Errorf("color256ToRGB(%d): got (%d,%d,%d) want (%d,%d,%d)", tc.n, r, g, b, tc.r, tc.g, tc.b)
		}
	}
}

func TestStandardRGB(t *testing.T) {
	cases := []struct{ n, r, g, b uint8 }{
		{0, 0, 0, 0},
		{1, 128, 0, 0},
		{7, 192, 192, 192},
		{8, 128, 128, 128},
		{9, 255, 0, 0},
		{15, 255, 255, 255},
	}
	for _, tc := range cases {
		if r, g, b := standardToRGB(tc.n); r != tc.r || g != tc.g || b != tc.b {
			t.Errorf("standardToRGB(%d): got (%d,%d,%d) want (%d,%d,%d)", tc.n, r, g, b, tc.r, tc.g, tc.b)
		}
	}

	// standardToRGB and rgbToStandard are the inverse of each other, and the first 16 of the 256 colors are the standard colors
	for n := uint8(0); n < 16; n++ {
		r, g, b := standardToRGB(n)
		if got := rgbToStandard(r, g, b); got != n {
			t.Errorf("rgbToStandard(standardToRGB(%d)): got %d", n, got)
		}
		if cr, cg, cb := color256ToRGB(n); cr != r || cg != g || cb != b {
			t.Errorf("color256ToRGB(%d): got (%d,%d,%d) want (%d,%d,%d)", n, cr, cg, cb, r, g, b)
		}
	}

	nearest := []struct{ r, g, b, want uint8 }{
		{10, 10, 10, 0},
		{120, 10, 10, 1},
		{200, 200, 200, 7},
		{100, 100, 100, 8},
		{255, 135, 0, 11},
		{250, 250, 250, 15},
	}
	for _, tc := range nearest {
		if got := rgbToStandard(tc.r, tc.g, tc.b); got != tc.want {
			t.Errorf("rgbToStandard(%d,%d,%d): got %d want %d", tc.r, tc.g, tc.b, got, tc.want)
		}
	}
}

func standardLists() (fgList, bgList [16]Color) {
	fg := []Color{ForegroundBlack, ForegroundRed, ForegroundGreen, ForegroundYellow,
		ForegroundBlue, ForegroundMagenta, ForegroundCyan, ForegroundWhite}
	bg := []Color{BackgroundBlack, BackgroundRed, BackgroundGreen, BackgroundYellow,
		BackgroundBlue, BackgroundMagenta, BackgroundCyan, BackgroundWhite}
	for k := 0; k < 8; k++ {
		fgList[k] = fg[k]
		fgList[8+k] = ForegroundBright | fg[k]
		bgList[k] = bg[k]
		bgList[8+k] = BackgroundBright | bg[k]
	}
	return fgList, bgList
}

func TestForEachOrder(t *testing.T) {
	var got []Color
	ForEach(func(c Color) { got = append(got, c) })

	fgList, bgList := standardLists()
	var want []Color
	want = append(want, fgList[:]...)
	want = append(want, bgList[:]...)
	for i := 0; i < 16; i++ {
		for j := 0; j < 16; j++ {
			want = append(want, fgList[j]|bgList[i])
		}
	}

	if len(got) != len(want) {
		t.Fatalf("ForEach count: got %d want %d", len(got), len(want))
	}
	for k := range want {
		if got[k] != want[k] {
			t.Fatalf("ForEach order at index %d: got %q want %q", k, got[k].Name(), want[k].Name())
		}
	}
}

func TestExtraGenerated(t *testing.T) {
	data, err := ioutil.ReadFile("ctc_extra.go")
	if err != nil {
		t.Fatal(err)
	}
	type pair struct{ name, info string }
	var got []pair
	for _, line := range strings.Split(string(data), "\n") {
		s := strings.TrimSpace(line)
		s = strings.TrimPrefix(s, "// ")
		if i := strings.Index(s, " = "); i >= 0 {
			got = append(got, pair{s[:i], s[i+len(" = "):]})
		}
	}

	var want []pair
	ForEach(func(c Color) { want = append(want, pair{c.Name(), c.Info()}) })

	if len(got) != len(want) {
		t.Fatalf("ctc_extra.go entries: got %d want %d", len(got), len(want))
	}
	for k := range want {
		if got[k] != want[k] {
			t.Fatalf("ctc_extra.go entry %d: got %q = %q want %q = %q", k, got[k].name, got[k].info, want[k].name, want[k].info)
		}
	}
}
