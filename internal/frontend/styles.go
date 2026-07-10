package frontend

import "image/color"

var palette = struct {
	appBg          color.NRGBA
	sidebar        color.NRGBA
	sidebarAlt     color.NRGBA
	sidebarText    color.NRGBA
	sidebarMuted   color.NRGBA
	onAccent       color.NRGBA
	panel          color.NRGBA
	panelAlt       color.NRGBA
	canvas         color.NRGBA
	card           color.NRGBA
	cardSelected   color.NRGBA
	chip           color.NRGBA
	border         color.NRGBA
	borderStrong   color.NRGBA
	focus          color.NRGBA
	disabledText   color.NRGBA
	disabledBorder color.NRGBA
	shadow         color.NRGBA
	text           color.NRGBA
	muted          color.NRGBA
	accent         color.NRGBA
	accentSoft     color.NRGBA
	info           color.NRGBA
	infoSoft       color.NRGBA
	success        color.NRGBA
	successSoft    color.NRGBA
	warn           color.NRGBA
	warnSoft       color.NRGBA
	danger         color.NRGBA
	dangerSoft     color.NRGBA
	manual         color.NRGBA
	shared         color.NRGBA
	semantic       color.NRGBA
	dot            color.NRGBA
	scrim          color.NRGBA
}{
	appBg:          color.NRGBA{R: 10, G: 12, B: 15, A: 255},
	sidebar:        color.NRGBA{R: 13, G: 16, B: 21, A: 255},
	sidebarAlt:     color.NRGBA{R: 26, G: 31, B: 39, A: 255},
	sidebarText:    color.NRGBA{R: 239, G: 243, B: 248, A: 255},
	sidebarMuted:   color.NRGBA{R: 156, G: 166, B: 179, A: 255},
	onAccent:       color.NRGBA{R: 5, G: 20, B: 13, A: 255},
	panel:          color.NRGBA{R: 27, G: 32, B: 39, A: 255},
	panelAlt:       color.NRGBA{R: 20, G: 25, B: 31, A: 255},
	canvas:         color.NRGBA{R: 15, G: 18, B: 23, A: 255},
	card:           color.NRGBA{R: 28, G: 34, B: 42, A: 255},
	cardSelected:   color.NRGBA{R: 37, G: 46, B: 59, A: 255},
	chip:           color.NRGBA{R: 35, G: 42, B: 51, A: 255},
	border:         color.NRGBA{R: 99, G: 113, B: 130, A: 255},
	borderStrong:   color.NRGBA{R: 132, G: 149, B: 170, A: 255},
	focus:          color.NRGBA{R: 126, G: 177, B: 246, A: 255},
	disabledText:   color.NRGBA{R: 120, G: 130, B: 142, A: 255},
	disabledBorder: color.NRGBA{R: 57, G: 66, B: 77, A: 255},
	shadow:         color.NRGBA{R: 0, G: 0, B: 0, A: 92},
	text:           color.NRGBA{R: 236, G: 240, B: 245, A: 255},
	muted:          color.NRGBA{R: 169, G: 178, B: 189, A: 255},
	accent:         color.NRGBA{R: 70, G: 177, B: 119, A: 255},
	accentSoft:     color.NRGBA{R: 28, G: 52, B: 41, A: 255},
	info:           color.NRGBA{R: 130, G: 178, B: 244, A: 255},
	infoSoft:       color.NRGBA{R: 28, G: 48, B: 77, A: 255},
	success:        color.NRGBA{R: 91, G: 210, B: 139, A: 255},
	successSoft:    color.NRGBA{R: 26, G: 68, B: 45, A: 255},
	warn:           color.NRGBA{R: 244, G: 183, B: 91, A: 255},
	warnSoft:       color.NRGBA{R: 72, G: 50, B: 23, A: 255},
	danger:         color.NRGBA{R: 246, G: 119, B: 119, A: 255},
	dangerSoft:     color.NRGBA{R: 77, G: 34, B: 34, A: 255},
	manual:         color.NRGBA{R: 244, G: 124, B: 124, A: 255},
	shared:         color.NRGBA{R: 244, G: 183, B: 91, A: 255},
	semantic:       color.NRGBA{R: 89, G: 172, B: 222, A: 255},
	dot:            color.NRGBA{R: 46, G: 52, B: 61, A: 255},
	scrim:          color.NRGBA{R: 4, G: 6, B: 9, A: 188},
}
