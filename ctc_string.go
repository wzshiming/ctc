package ctc

import (
	"strconv"
	"strings"
	"unsafe"

	_ "github.com/wzshiming/winseq" // Use Unix like Sequences in Windows
)

var cc = []string{
	"Black",
	"Red",
	"Green",
	"Yellow",
	"Blue",
	"Magenta",
	"Cyan",
	"White",
}

var pre = []byte("\x1b[0")

// styles is the text styles in SGR code order
var styles = [...]struct {
	bit  Color
	code byte
	name string
}{
	{Bold, '1', "Bold"},
	{Dim, '2', "Dim"},
	{Italic, '3', "Italic"},
	{Underline, '4', "Underline"},
	{Blink, '5', "Blink"},
	{Negative, '7', "Negative"},
	{Hidden, '8', "Hidden"},
	{Strike, '9', "Strike"},
}

// String returns UnixLike markup
func (c Color) String() string {
	return bytesToString(c.Bytes())
}

// Bytes returns UnixLike markup
func (c Color) Bytes() []byte {
	s := make([]byte, 0, 32)
	s = append(s, pre...)
	if c&applyForeground == applyForeground {
		if c&ForegroundBright == ForegroundBright {
			s = appendColor(s, uint8(c&foregroundMask), 90)
		} else {
			s = appendColor(s, uint8(c&foregroundMask), 30)
		}
	}
	if c&applyBackground == applyBackground {
		if c&BackgroundBright == BackgroundBright {
			s = appendColor(s, uint8(c&backgroundMask>>4), 100)
		} else {
			s = appendColor(s, uint8(c&backgroundMask>>4), 40)
		}
	}
	s = appendStyles(s, c)
	s = append(s, 'm')

	return s
}

// Name returns color name
func (c Color) Name() string {
	if c&(applyForeground|applyBackground|styleMask) == 0 {
		return "Reset"
	}
	return strings.Join(c.parts(false), "")
}

// Info returns color details info
func (c Color) Info() string {
	if c&(applyForeground|applyBackground|styleMask) == 0 {
		return "Reset"
	}
	return strings.Join(c.parts(true), " | ")
}

// parts returns the names of the constants the color is made of
// The bright flag is its own part if split is true, otherwise it is merged into the color name
func (c Color) parts(split bool) []string {
	ss := []string{}
	if c&applyForeground == applyForeground {
		ss = appendStandardName(ss, "Foreground", c&ForegroundBright == ForegroundBright, int(c&foregroundMask&white), split)
	}
	if c&applyBackground == applyBackground {
		ss = appendStandardName(ss, "Background", c&BackgroundBright == BackgroundBright, int(((c&backgroundMask)>>4)&white), split)
	}
	return appendStyleNames(ss, c)
}

func appendStandardName(ss []string, ground string, bright bool, index int, split bool) []string {
	if !bright {
		return append(ss, ground+cc[index])
	}
	if split {
		return append(ss, ground+"Bright", ground+cc[index])
	}
	return append(ss, ground+"Bright"+cc[index])
}

func appendColor(s []byte, c uint8, off uint8) []byte {
	s = append(s, ';')
	n := uint64(off + c&uint8(white))
	s = strconv.AppendUint(s, n, 10)
	return s
}

// appendStyles appends the SGR codes of the text styles in style
func appendStyles(s []byte, style Color) []byte {
	for _, st := range styles {
		if style&st.bit != 0 {
			s = append(s, ';', st.code)
		}
	}
	return s
}

// appendStyleNames appends the names of the text styles in style
func appendStyleNames(ss []string, style Color) []string {
	for _, st := range styles {
		if style&st.bit != 0 {
			ss = append(ss, st.name)
		}
	}
	return ss
}

func bytesToString(b []byte) string {
	return *(*string)(unsafe.Pointer(&b))
}
