package ctc

// Color is a foreground color, a background color and text styles, combined with |
// The foreground and the background each hold one color of one mode: standard, 256-color or true color.
// Any foreground, any background and any styles combine freely, e.g. ForegroundRed | BackgroundTrueColor(1, 2, 3) | Bold.
//
// The three modes of a foreground (or a background) share the same value bits, so combining two colors
// of different modes in it, e.g. ForegroundRed | ForegroundColor256(196), cannot give either color:
// such a foreground (or background) is ignored, as if it was not set, and the conversions clear it.
//
// Layout:
//   - Bits 0-9:   Text styles, bit n-1 is SGR code n (bit 5, SGR 6, and bit 9 are reserved)
//   - Bits 10-12: Foreground mode, one flag per mode (10=Standard, 11=Color256, 12=TrueColor)
//   - Bits 13-36: Foreground value (24 bits: Standard 4bit / Color256 8bit / TrueColor 24bit)
//   - Bits 37-39: Background mode, one flag per mode (37=Standard, 38=Color256, 39=TrueColor)
//   - Bits 40-63: Background value (24 bits: Standard 4bit / Color256 8bit / TrueColor 24bit)
type Color uint64

// Color constant
const (
	Reset Color = 0 // \033[0m

	// Text styles, bit n-1 is SGR code n
	Bold      Color = 1 << 0 // \033[1m
	Dim       Color = 1 << 1 // \033[2m
	Italic    Color = 1 << 2 // \033[3m
	Underline Color = 1 << 3 // \033[4m
	Blink     Color = 1 << 4 // \033[5m
	Negative  Color = 1 << 6 // \033[7m
	Hidden    Color = 1 << 7 // \033[8m
	Strike    Color = 1 << 8 // \033[9m

	ForegroundBright  Color = applyForeground | bright<<foregroundShift
	ForegroundBlack   Color = applyForeground | black<<foregroundShift
	ForegroundRed     Color = applyForeground | red<<foregroundShift
	ForegroundGreen   Color = applyForeground | green<<foregroundShift
	ForegroundYellow  Color = applyForeground | yellow<<foregroundShift
	ForegroundBlue    Color = applyForeground | blue<<foregroundShift
	ForegroundMagenta Color = applyForeground | magenta<<foregroundShift
	ForegroundCyan    Color = applyForeground | cyan<<foregroundShift
	ForegroundWhite   Color = applyForeground | white<<foregroundShift

	BackgroundBright  Color = applyBackground | bright<<backgroundShift
	BackgroundBlack   Color = applyBackground | black<<backgroundShift
	BackgroundRed     Color = applyBackground | red<<backgroundShift
	BackgroundGreen   Color = applyBackground | green<<backgroundShift
	BackgroundYellow  Color = applyBackground | yellow<<backgroundShift
	BackgroundBlue    Color = applyBackground | blue<<backgroundShift
	BackgroundMagenta Color = applyBackground | magenta<<backgroundShift
	BackgroundCyan    Color = applyBackground | cyan<<backgroundShift
	BackgroundWhite   Color = applyBackground | white<<backgroundShift

	// styleMask is the defined text styles
	styleMask = Bold | Dim | Italic | Underline | Blink | Negative | Hidden | Strike

	// The mode flags of the foreground, it is ignored if more than one is set
	applyForeground          Color = 1 << 10
	applyForeground256       Color = 1 << 11
	applyForegroundTrueColor Color = 1 << 12
	foregroundModeMask             = applyForeground | applyForeground256 | applyForegroundTrueColor
	foregroundShift                = 13

	// The mode flags of the background, it is ignored if more than one is set
	applyBackground          Color = 1 << 37
	applyBackground256       Color = 1 << 38
	applyBackgroundTrueColor Color = 1 << 39
	backgroundModeMask             = applyBackground | applyBackground256 | applyBackgroundTrueColor
	backgroundShift                = 40

	valueMask                 = 0xFFFFFF // 24-bit value of a foreground / background
	foregroundValueMask Color = valueMask << foregroundShift
	backgroundValueMask Color = valueMask << backgroundShift

	bright  = 1 << 3             // 0b1000
	black   = 0                  // 0b?000
	red     = 1 << 0             // 0b?001
	green   = 1 << 1             // 0b?010
	yellow  = red | green        // 0b?011
	blue    = 1 << 2             // 0b?100
	magenta = red | blue         // 0b?101
	cyan    = green | blue       // 0b?110
	white   = red | green | blue // 0b?111
)

// ForegroundColor256 returns a 256 color foreground
// color256 is the 256 color code:
// 0-7 standard colors, 8-15 bright colors, 16-231 6x6x6 RGB cube, 232-255 grayscale
func ForegroundColor256(color256 uint8) Color {
	return applyForeground256 | Color(color256)<<foregroundShift
}

// BackgroundColor256 returns a 256 color background
// color256 is the 256 color code:
// 0-7 standard colors, 8-15 bright colors, 16-231 6x6x6 RGB cube, 232-255 grayscale
func BackgroundColor256(color256 uint8) Color {
	return applyBackground256 | Color(color256)<<backgroundShift
}

// ForegroundTrueColor returns a 24-bit true color foreground
// r, g, b are 0-255 for each color channel
func ForegroundTrueColor(r, g, b uint8) Color {
	return applyForegroundTrueColor | (Color(r)<<16|Color(g)<<8|Color(b))<<foregroundShift
}

// BackgroundTrueColor returns a 24-bit true color background
// r, g, b are 0-255 for each color channel
func BackgroundTrueColor(r, g, b uint8) Color {
	return applyBackgroundTrueColor | (Color(r)<<16|Color(g)<<8|Color(b))<<backgroundShift
}

// Standard returns the color with its foreground and background converted to the nearest standard color
// A 256 color of 0-15 is the same standard color, any other color becomes the nearest one in the xterm palette.
// The styles are kept. Use it to fall back on terminals without 256 color support, see IsTerminal256Color
func (c Color) Standard() Color {
	return c.convert(modeStandard)
}

// Color256 returns the color with its foreground and background converted to 256 colors
// A standard color becomes the same color 0-15, a true color becomes the nearest color of the 6x6x6 cube
// or the grayscale ramp (16-255), with the same algorithm as tmux.
// The styles are kept. Use it to fall back on terminals without true color support, see IsTerminalTrueColor
func (c Color) Color256() Color {
	return c.convert(modeColor256)
}

// TrueColor returns the color with its foreground and background converted to true colors
// The RGB values are those of the xterm palette; a terminal may show the standard colors
// (and 256 colors 0-15) differently because they follow its theme.
// The styles are kept.
func (c Color) TrueColor() Color {
	return c.convert(modeTrueColor)
}

// The color modes, in the order of their flags
const (
	modeNone = iota
	modeStandard
	modeColor256
	modeTrueColor
)

// convert returns the color with the foreground and the background converted to the mode to
// A foreground / background with more than one mode is cleared
func (c Color) convert(to uint) Color {
	if c&foregroundModeMask != 0 {
		from, v := mode(c, applyForeground), c.foregroundValue()
		c &^= foregroundModeMask | foregroundValueMask
		if from != modeNone {
			c |= applyForeground<<(to-modeStandard) | Color(convertValue(from, v, to))<<foregroundShift
		}
	}
	if c&backgroundModeMask != 0 {
		from, v := mode(c, applyBackground), c.backgroundValue()
		c &^= backgroundModeMask | backgroundValueMask
		if from != modeNone {
			c |= applyBackground<<(to-modeStandard) | Color(convertValue(from, v, to))<<backgroundShift
		}
	}
	return c
}

// mode returns the mode of the foreground / background whose standard flag is apply
// It is modeNone if no mode or more than one mode is set
func mode(c Color, apply Color) uint {
	switch c & (apply | apply<<1 | apply<<2) {
	case apply:
		return modeStandard
	case apply << 1:
		return modeColor256
	case apply << 2:
		return modeTrueColor
	}
	return modeNone
}

// convertValue converts the value v of the mode from to the mode to
func convertValue(from uint, v uint32, to uint) uint32 {
	if from == to {
		return v & [...]uint32{modeStandard: 0xF, modeColor256: 0xFF, modeTrueColor: valueMask}[from]
	}

	// A standard color is the 256 color of the same index
	if from == modeStandard {
		from, v = modeColor256, v&0xF
	}
	if from == modeColor256 {
		v &= 0xFF
		if to == modeColor256 || to == modeStandard && v < 16 {
			return v
		}
		r, g, b := color256ToRGB(uint8(v))
		v = uint32(r)<<16 | uint32(g)<<8 | uint32(b)
	}

	// v is RGB
	switch to {
	case modeStandard:
		return uint32(rgbToStandard(uint8(v>>16), uint8(v>>8), uint8(v)))
	case modeColor256:
		return uint32(rgbToColor256(uint8(v>>16), uint8(v>>8), uint8(v)))
	}
	return v
}

// foregroundValue returns the 24-bit value of the foreground
func (c Color) foregroundValue() uint32 {
	return uint32(c >> foregroundShift & valueMask)
}

// backgroundValue returns the 24-bit value of the background
func (c Color) backgroundValue() uint32 {
	return uint32(c >> backgroundShift & valueMask)
}
