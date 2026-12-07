package ctc

import (
	"fmt"
	"io/ioutil"
	"strings"
	"testing"
)

const allStyles = Bold | Dim | Italic | Underline | Blink | Negative | Hidden | Strike

type color interface {
	fmt.Stringer
	Bytes() []byte
	Name() string
	Info() string
}

func TestExactSequences(t *testing.T) {
	cases := []struct {
		expr string
		c    color
		str  string
		name string
		info string
	}{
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

// The values of the constants that exist since before 256 colors and true colors must never change
func TestLegacyValues(t *testing.T) {
	cases := []struct {
		name string
		c    Color
		want uint64
	}{
		{"Reset", Reset, 0},
		{"ForegroundBright", ForegroundBright, 0x808},
		{"ForegroundBlack", ForegroundBlack, 0x800},
		{"ForegroundRed", ForegroundRed, 0x801},
		{"ForegroundGreen", ForegroundGreen, 0x802},
		{"ForegroundYellow", ForegroundYellow, 0x803},
		{"ForegroundBlue", ForegroundBlue, 0x804},
		{"ForegroundMagenta", ForegroundMagenta, 0x805},
		{"ForegroundCyan", ForegroundCyan, 0x806},
		{"ForegroundWhite", ForegroundWhite, 0x807},
		{"BackgroundBright", BackgroundBright, 0x8080},
		{"BackgroundBlack", BackgroundBlack, 0x8000},
		{"BackgroundRed", BackgroundRed, 0x8010},
		{"BackgroundGreen", BackgroundGreen, 0x8020},
		{"BackgroundYellow", BackgroundYellow, 0x8030},
		{"BackgroundBlue", BackgroundBlue, 0x8040},
		{"BackgroundMagenta", BackgroundMagenta, 0x8050},
		{"BackgroundCyan", BackgroundCyan, 0x8060},
		{"BackgroundWhite", BackgroundWhite, 0x8070},
		{"Underline", Underline, 0x80000000},
		{"Negative", Negative, 0x40000000},
	}
	for _, tc := range cases {
		if uint64(tc.c) != tc.want {
			t.Errorf("%s: got %#x want %#x", tc.name, uint64(tc.c), tc.want)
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
