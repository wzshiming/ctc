package ctc

// standardPalette is the xterm RGB values of the 16 standard colors (0-15)
var standardPalette = [16][3]uint8{
	{0, 0, 0},
	{128, 0, 0},
	{0, 128, 0},
	{128, 128, 0},
	{0, 0, 128},
	{128, 0, 128},
	{0, 128, 128},
	{192, 192, 192},
	{128, 128, 128},
	{255, 0, 0},
	{0, 255, 0},
	{255, 255, 0},
	{0, 0, 255},
	{255, 0, 255},
	{0, 255, 255},
	{255, 255, 255},
}

// standardToRGB converts a standard color (0-15, bit 3 is the bright flag) to its xterm RGB values (0-255)
func standardToRGB(standard uint8) (r, g, b uint8) {
	c := standardPalette[standard&0xF]
	return c[0], c[1], c[2]
}

// color256ToRGB converts a 256 color code to its xterm RGB values (0-255)
// For standard colors (0-15): returns the standard palette values
// For the RGB cube (16-231): each channel level n (0-5) maps to 0 or n*40+55
// For grayscale (232-255): 232 + n maps to gray value n*10 + 8
func color256ToRGB(color256 uint8) (r, g, b uint8) {
	if color256 < 16 {
		return standardToRGB(color256)
	}
	if color256 >= 232 {
		gray := (color256-232)*10 + 8
		return gray, gray, gray
	}
	// RGB cube: 16 + 36*r + 6*g + b
	v := color256 - 16
	return cubeLevelToRGB(v / 36), cubeLevelToRGB((v / 6) % 6), cubeLevelToRGB(v % 6)
}

// cubeLevelToRGB converts a cube channel level (0-5) to its xterm RGB value
func cubeLevelToRGB(level uint8) uint8 {
	if level == 0 {
		return 0
	}
	return level*40 + 55
}

// rgbToColor256 converts RGB values (0-255) to the nearest 256 color code
// The result is in the RGB cube (16-231) or the grayscale ramp (232-255), whichever is closer;
// the standard colors (0-15) are never returned because their RGB values depend on the terminal theme
// The algorithm follows colour_find_rgb of tmux
func rgbToColor256(r, g, b uint8) uint8 {
	qr, qg, qb := rgbToCubeLevel(r), rgbToCubeLevel(g), rgbToCubeLevel(b)
	cr, cg, cb := cubeLevelToRGB(qr), cubeLevelToRGB(qg), cubeLevelToRGB(qb)
	cube := 16 + 36*qr + 6*qg + qb

	// The cube hits the color exactly
	if cr == r && cg == g && cb == b {
		return cube
	}

	// The closest gray of the average of RGB, gray level n (0-23) is n*10 + 8
	avg := (int(r) + int(g) + int(b)) / 3
	level := 23
	if avg < 3 {
		level = 0
	} else if avg <= 238 {
		level = (avg - 3) / 10
	}
	gray := uint8(8 + 10*level)

	if distanceSquare(gray, gray, gray, r, g, b) < distanceSquare(cr, cg, cb, r, g, b) {
		return uint8(232 + level)
	}
	return cube
}

// rgbToStandard converts RGB values (0-255) to the nearest standard color (0-15) of the xterm palette
func rgbToStandard(r, g, b uint8) uint8 {
	nearest, min := 0, -1
	for i, c := range standardPalette {
		if d := distanceSquare(c[0], c[1], c[2], r, g, b); min < 0 || d < min {
			nearest, min = i, d
		}
	}
	return uint8(nearest)
}

func distanceSquare(r1, g1, b1, r2, g2, b2 uint8) int {
	dr, dg, db := int(r1)-int(r2), int(g1)-int(g2), int(b1)-int(b2)
	return dr*dr + dg*dg + db*db
}

// rgbToCubeLevel quantizes an RGB channel value (0-255) to the nearest cube level (0-5)
func rgbToCubeLevel(v uint8) uint8 {
	if v < 48 {
		return 0
	}
	if v < 115 {
		return 1
	}
	return (v - 35) / 40
}
