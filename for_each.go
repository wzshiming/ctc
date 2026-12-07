package ctc

// ForEach iterates the standard foreground, background and foreground+background colors in the order ctc_extra.go is generated from
func ForEach(f func(Color)) {
	const (
		foregroundLast = ForegroundBright | ForegroundWhite
		foregroundStep = 1 << foregroundShift
		backgroundLast = BackgroundBright | BackgroundWhite
		backgroundStep = 1 << backgroundShift
	)
	for fg := ForegroundBlack; fg <= foregroundLast; fg += foregroundStep {
		f(fg)
	}
	for bg := BackgroundBlack; bg <= backgroundLast; bg += backgroundStep {
		f(bg)
	}
	for bg := BackgroundBlack; bg <= backgroundLast; bg += backgroundStep {
		for fg := ForegroundBlack; fg <= foregroundLast; fg += foregroundStep {
			f(fg | bg)
		}
	}
}
