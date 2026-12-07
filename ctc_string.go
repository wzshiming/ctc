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
	// Worst case (fg + bg truecolor 255,255,255 plus all eight styles) is 54 bytes
	s := make([]byte, 0, 64)
	s = append(s, pre...)

	// A foreground / background with more than one mode is ignored
	switch v := c.foregroundValue(); c & foregroundModeMask {
	case applyForeground:
		s = appendStandard(s, v, 30, 90)
	case applyForeground256:
		s = append(s, ";38;5;"...)
		s = strconv.AppendUint(s, uint64(uint8(v)), 10)
	case applyForegroundTrueColor:
		s = appendRGB(s, ";38;2;", v)
	}
	switch v := c.backgroundValue(); c & backgroundModeMask {
	case applyBackground:
		s = appendStandard(s, v, 40, 100)
	case applyBackground256:
		s = append(s, ";48;5;"...)
		s = strconv.AppendUint(s, uint64(uint8(v)), 10)
	case applyBackgroundTrueColor:
		s = appendRGB(s, ";48;2;", v)
	}
	s = appendStyles(s, c)
	s = append(s, 'm')

	return s
}

// Name returns color name
func (c Color) Name() string {
	ss := c.parts(false)
	if len(ss) == 0 {
		return "Reset"
	}
	return strings.Join(ss, "")
}

// Info returns color details info
func (c Color) Info() string {
	ss := c.parts(true)
	if len(ss) == 0 {
		return "Reset"
	}
	return strings.Join(ss, " | ")
}

// parts returns the names of the constants and constructors the color is made of
// The bright flag is its own part if split is true, otherwise it is merged into the color name
func (c Color) parts(split bool) []string {
	ss := []string{}

	// A foreground / background with more than one mode is ignored
	switch v := c.foregroundValue(); c & foregroundModeMask {
	case applyForeground:
		ss = appendStandardName(ss, "Foreground", v&bright != 0, int(v&white), split)
	case applyForeground256:
		ss = append(ss, "ForegroundColor256("+strconv.Itoa(int(uint8(v)))+")")
	case applyForegroundTrueColor:
		ss = append(ss, "ForegroundTrueColor("+rgbString(v)+")")
	}
	switch v := c.backgroundValue(); c & backgroundModeMask {
	case applyBackground:
		ss = appendStandardName(ss, "Background", v&bright != 0, int(v&white), split)
	case applyBackground256:
		ss = append(ss, "BackgroundColor256("+strconv.Itoa(int(uint8(v)))+")")
	case applyBackgroundTrueColor:
		ss = append(ss, "BackgroundTrueColor("+rgbString(v)+")")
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

// appendStandard appends the SGR code of a standard color, v is the color (bits 0-2) and the bright flag (bit 3)
func appendStandard(s []byte, v uint32, normal, bright8 uint64) []byte {
	s = append(s, ';')
	if v&bright != 0 {
		return strconv.AppendUint(s, bright8+uint64(v&white), 10)
	}
	return strconv.AppendUint(s, normal+uint64(v&white), 10)
}

func appendRGB(s []byte, prefix string, rgb uint32) []byte {
	s = append(s, prefix...)
	s = strconv.AppendUint(s, uint64(uint8(rgb>>16)), 10)
	s = append(s, ';')
	s = strconv.AppendUint(s, uint64(uint8(rgb>>8)), 10)
	s = append(s, ';')
	s = strconv.AppendUint(s, uint64(uint8(rgb)), 10)
	return s
}

func rgbString(rgb uint32) string {
	return strconv.Itoa(int(uint8(rgb>>16))) + "," + strconv.Itoa(int(uint8(rgb>>8))) + "," + strconv.Itoa(int(uint8(rgb)))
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
