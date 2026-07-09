package frontend

import "image/color"

var palette = struct {
	appBg        color.NRGBA
	sidebar      color.NRGBA
	sidebarAlt   color.NRGBA
	sidebarText  color.NRGBA
	sidebarMuted color.NRGBA
	panel        color.NRGBA
	panelAlt     color.NRGBA
	canvas       color.NRGBA
	card         color.NRGBA
	cardSelected color.NRGBA
	chip         color.NRGBA
	border       color.NRGBA
	borderStrong color.NRGBA
	shadow       color.NRGBA
	text         color.NRGBA
	muted        color.NRGBA
	accent       color.NRGBA
	accentSoft   color.NRGBA
	info         color.NRGBA
	infoSoft     color.NRGBA
	success      color.NRGBA
	successSoft  color.NRGBA
	warn         color.NRGBA
	warnSoft     color.NRGBA
	danger       color.NRGBA
	dangerSoft   color.NRGBA
	manual       color.NRGBA
	shared       color.NRGBA
	semantic     color.NRGBA
	dot          color.NRGBA
	scrim        color.NRGBA
}{
	appBg:        color.NRGBA{R: 235, G: 240, B: 238, A: 255},
	sidebar:      color.NRGBA{R: 27, G: 42, B: 37, A: 255},
	sidebarAlt:   color.NRGBA{R: 38, G: 60, B: 52, A: 255},
	sidebarText:  color.NRGBA{R: 246, G: 249, B: 245, A: 255},
	sidebarMuted: color.NRGBA{R: 164, G: 183, B: 174, A: 255},
	panel:        color.NRGBA{R: 255, G: 255, B: 255, A: 255},
	panelAlt:     color.NRGBA{R: 244, G: 247, B: 244, A: 255},
	canvas:       color.NRGBA{R: 248, G: 249, B: 245, A: 255},
	card:         color.NRGBA{R: 255, G: 255, B: 255, A: 255},
	cardSelected: color.NRGBA{R: 240, G: 249, B: 244, A: 255},
	chip:         color.NRGBA{R: 238, G: 242, B: 239, A: 255},
	border:       color.NRGBA{R: 214, G: 222, B: 216, A: 255},
	borderStrong: color.NRGBA{R: 47, G: 139, B: 87, A: 255},
	shadow:       color.NRGBA{R: 22, G: 33, B: 29, A: 28},
	text:         color.NRGBA{R: 27, G: 38, B: 34, A: 255},
	muted:        color.NRGBA{R: 103, G: 116, B: 109, A: 255},
	accent:       color.NRGBA{R: 39, G: 119, B: 82, A: 255},
	accentSoft:   color.NRGBA{R: 223, G: 240, B: 229, A: 255},
	info:         color.NRGBA{R: 58, G: 103, B: 164, A: 255},
	infoSoft:     color.NRGBA{R: 229, G: 237, B: 248, A: 255},
	success:      color.NRGBA{R: 50, G: 139, B: 83, A: 255},
	successSoft:  color.NRGBA{R: 225, G: 242, B: 231, A: 255},
	warn:         color.NRGBA{R: 174, G: 111, B: 32, A: 255},
	warnSoft:     color.NRGBA{R: 248, G: 236, B: 213, A: 255},
	danger:       color.NRGBA{R: 191, G: 55, B: 55, A: 255},
	dangerSoft:   color.NRGBA{R: 249, G: 225, B: 224, A: 255},
	manual:       color.NRGBA{R: 205, G: 68, B: 68, A: 255},
	shared:       color.NRGBA{R: 212, G: 132, B: 36, A: 255},
	semantic:     color.NRGBA{R: 36, G: 143, B: 101, A: 255},
	dot:          color.NRGBA{R: 218, G: 226, B: 221, A: 255},
	scrim:        color.NRGBA{R: 20, G: 31, B: 28, A: 92},
}
