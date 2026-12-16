package ui

import (
	"image/color"
	"strings"

	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"dot/internal/canvas"
	"dot/internal/settings"
)

var (
	gSun  = iconGlyph(icons.ImageWBSunny)
	gMoon = iconGlyph(icons.ImageBrightness3)
)

// toggleTheme switches between light and dark everywhere, and keeps it.
func (a *App) toggleTheme() {
	next := lastLightTheme
	if lightTheme {
		next = lastDarkTheme
	}
	a.setTheme(next)
}

// setTheme switches the whole app to a named theme and persists it.
func (a *App) setTheme(name string) {
	applyThemeNamed(name, a.th)
	a.cfg.Theme = currentThemeName()
	settings.Save(a.collectSettings())
	if a.pane != nil { // a split view's other side shares the window
		a.pane.cfg.Theme = a.cfg.Theme
	}
}

// Themes. Every screen draws with the colours below (cText, cardBG, …),
// read fresh each frame, so switching the theme changes the whole app at
// once: Home, Analytics, the toolbar, panels, dialogs, the desk around the
// pages. Paper keeps the colour it was given.

type palette struct {
	surface, surface2, border, text, muted, shadow        color.NRGBA
	homeBG, cardBG, cardHover, cardLine, cardLineHi, well color.NRGBA
	desk                                                  color.NRGBA
	accent                                                color.NRGBA
	button, buttonLine                                    color.NRGBA // a quiet button
	track, mark                                           color.NRGBA // a switch's groove, and what slides in it
}

type themeDef struct {
	id, name string
	light    bool
	p        palette
	glow2    color.NRGBA // optional secondary backdrop bloom (glass, aurora, synthwave)
}

var darkPalette = palette{
	surface: rgb(0x222329), surface2: rgb(0x2e2f38), border: rgb(0x3a3b45),
	text: rgb(0xececf1), muted: rgb(0x9a9ba8), shadow: color.NRGBA{0, 0, 0, 0x55},
	homeBG: rgb(0x141519), cardBG: rgb(0x1c1d23), cardHover: rgb(0x212229),
	cardLine: rgb(0x2a2b33), cardLineHi: rgb(0x4a4b58), well: rgb(0x17181d),
	desk: rgb(0x17181c), accent: canvas.Accent,
	button: rgb(0x1c1d23), buttonLine: rgb(0x2a2b33), track: rgb(0x1c1d23), mark: rgb(0x3a3b45),
}

// The light theme is warm and easy on the eyes: cream pages, a pale
// sage-teal sidebar, teal for what's chosen.
var lightPalette = palette{
	surface: rgb(0xfdfaef), surface2: rgb(0xeeebdb), border: rgb(0xd8d5c0),
	text: rgb(0x23281f), muted: rgb(0x62685a), shadow: color.NRGBA{0x3a, 0x36, 0x1c, 0x24},
	homeBG: rgb(0xf3f0e2), cardBG: rgb(0xfaf7ea), cardHover: rgb(0xfffdf4),
	cardLine: rgb(0xdcd8c3), cardLineHi: rgb(0xb5b299), well: rgb(0xe3eae0),
	desk: rgb(0xdedfd0), accent: rgb(0x0c7c73),
	button: rgb(0xfffdf5), buttonLine: rgb(0xccc8b0), track: rgb(0xe7e5d3), mark: rgb(0xfffef8),
}

// themes lists dot!'s distinct built-in themes. "dark" and "light" stay first so
// dark/light defaults and toggles keep their exact identity.
var themes = []themeDef{
	{id: "dark", name: "Midnight", light: false, p: darkPalette},
	{id: "light", name: "Warm cream", light: true, p: lightPalette},
	{
		id: "oled", name: "Pitch obsidian", light: false,
		p: palette{
			surface: rgb(0x13141b), surface2: rgb(0x1f212b), border: rgb(0x323545),
			text: rgb(0xf4f4f8), muted: rgb(0x989aa8), shadow: color.NRGBA{0x00, 0x00, 0x00, 0x70},
			homeBG: rgb(0x040406), cardBG: rgb(0x0f1015), cardHover: rgb(0x171820),
			cardLine: rgb(0x252734), cardLineHi: rgb(0x45495e), well: rgb(0x08080c),
			desk: rgb(0x050507), accent: rgb(0x0ea5e9),
			button: rgb(0x0f1015), buttonLine: rgb(0x282b38), track: rgb(0x0b0c10), mark: rgb(0x3a3e52),
		},
	},
	{
		id: "onyx", name: "Smoked onyx", light: false,
		glow2: rgb(0xcbd5e1),
		p: palette{
			surface: rgba(0x14151b, 0xec), surface2: rgba(0x262833, 0xcc), border: rgba(0xffffff, 0x2c),
			text: rgb(0xf4f5f7), muted: rgb(0x9ca3af), shadow: color.NRGBA{0x00, 0x00, 0x00, 0x78},
			homeBG: rgb(0x050507), cardBG: rgba(0x16171d, 0xb4), cardHover: rgba(0x20222b, 0xd4),
			cardLine: rgba(0xffffff, 0x24), cardLineHi: rgba(0xffffff, 0x5c), well: rgba(0x101116, 0xb8),
			desk: rgb(0x060608), accent: rgb(0x475569),
			button: rgba(0x181920, 0xc0), buttonLine: rgba(0xffffff, 0x2a), track: rgba(0x0d0e12, 0xcc), mark: rgba(0xe2e8f0, 0x85),
		},
	},
	{
		id: "eclipse", name: "Eclipse glass", light: false,
		glow2: rgb(0x7c3aed),
		p: palette{
			surface: rgba(0x161318, 0xed), surface2: rgba(0x29232c, 0xc8), border: rgba(0xfb923c, 0x36),
			text: rgb(0xfbf8f6), muted: rgb(0xb8aeb5), shadow: color.NRGBA{0x00, 0x00, 0x00, 0x78},
			homeBG: rgb(0x060507), cardBG: rgba(0x171419, 0xb6), cardHover: rgba(0x221d24, 0xd4),
			cardLine: rgba(0xfb923c, 0x2e), cardLineHi: rgba(0xfdba74, 0x70), well: rgba(0x120f14, 0xb8),
			desk: rgb(0x070608), accent: rgb(0xc24d18),
			button: rgba(0x1a161d, 0xc0), buttonLine: rgba(0xfb923c, 0x36), track: rgba(0x100e12, 0xcc), mark: rgba(0xfdba74, 0x8a),
		},
	},
	{
		id: "glass-dark", name: "Obsidian glass", light: false,
		glow2: rgb(0x2dd4bf),
		p: palette{
			surface: rgba(0x161f33, 0xeb), surface2: rgba(0x283757, 0xc8), border: rgba(0x94b9ff, 0x42),
			text: rgb(0xf0f7ff), muted: rgb(0x9fb8db), shadow: color.NRGBA{0x02, 0x06, 0x17, 0x68},
			homeBG: rgb(0x0b101d), cardBG: rgba(0x18233a, 0xb4), cardHover: rgba(0x22314f, 0xd2),
			cardLine: rgba(0x94b9ff, 0x36), cardLineHi: rgba(0x7dd3fc, 0x8a), well: rgba(0x11192b, 0xb0),
			desk: rgb(0x0d1322), accent: rgb(0x0b7ec8),
			button: rgba(0x1b2740, 0xb8), buttonLine: rgba(0x94b9ff, 0x40), track: rgba(0x101829, 0xc0), mark: rgba(0x60a5fa, 0x80),
		},
	},
	{
		id: "aurora", name: "Aurora", light: false,
		glow2: rgb(0xa855f7),
		p: palette{
			surface: rgba(0x0e2938, 0xec), surface2: rgba(0x173e52, 0xcc), border: rgba(0x34d399, 0x45),
			text: rgb(0xe8fff7), muted: rgb(0x88c9b8), shadow: color.NRGBA{0x02, 0x0d, 0x14, 0x6c},
			homeBG: rgb(0x071722), cardBG: rgba(0x0e2b3a, 0xba), cardHover: rgba(0x143b4f, 0xd6),
			cardLine: rgba(0x34d399, 0x36), cardLineHi: rgba(0x6ee7b7, 0x88), well: rgba(0x081e2a, 0xb8),
			desk: rgb(0x081b26), accent: rgb(0x0d9468),
			button: rgba(0x103040, 0xc0), buttonLine: rgba(0x34d399, 0x48), track: rgba(0x081f2b, 0xcc), mark: rgba(0x34d399, 0x85),
		},
	},
	{
		id: "synthwave", name: "Synthwave", light: false,
		glow2: rgb(0x22d3ee),
		p: palette{
			surface: rgba(0x260f44, 0xee), surface2: rgba(0x3a1963, 0xd4), border: rgba(0xe879f9, 0x52),
			text: rgb(0xfdf2ff), muted: rgb(0xd4a5eb), shadow: color.NRGBA{0x0b, 0x02, 0x18, 0x72},
			homeBG: rgb(0x160829), cardBG: rgba(0x240e40, 0xc2), cardHover: rgba(0x331659, 0xdc),
			cardLine: rgba(0xc084fc, 0x42), cardLineHi: rgba(0xf472b6, 0x99), well: rgba(0x1d0a36, 0xc2),
			desk: rgb(0x19092e), accent: rgb(0xd12472),
			button: rgba(0x2c124d, 0xc8), buttonLine: rgba(0xe879f9, 0x48), track: rgba(0x1a0830, 0xd0), mark: rgba(0xf472b6, 0x90),
		},
	},
	{
		id: "crimson", name: "Velvet crimson", light: false,
		glow2: rgb(0xd4946a),
		p: palette{
			surface: rgba(0x240a14, 0xf2), surface2: rgb(0x381120), border: rgba(0xc98a76, 0x52),
			text: rgb(0xfbf0ed), muted: rgb(0xc99ca6), shadow: color.NRGBA{0x0d, 0x02, 0x06, 0x72},
			homeBG: rgb(0x16050b), cardBG: rgba(0x240a14, 0xd4), cardHover: rgba(0x310e1c, 0xe4),
			cardLine: rgba(0xb57766, 0x3c), cardLineHi: rgba(0xd99b82, 0x8a), well: rgba(0x1d0710, 0xd8),
			desk: rgb(0x1a070e), accent: rgb(0xb81d46),
			button: rgb(0x2c0d19), buttonLine: rgb(0x6b2b3d), track: rgb(0x1c070f), mark: rgb(0xd4946a),
		},
	},
	{
		id: "deco", name: "Champagne noir", light: false,
		glow2: rgb(0xd97706),
		p: palette{
			surface: rgb(0x1e1a15), surface2: rgb(0x2b251d), border: rgb(0x614e2e),
			text: rgb(0xfaf3e0), muted: rgb(0xc4b38f), shadow: color.NRGBA{0x05, 0x04, 0x03, 0x70},
			homeBG: rgb(0x12100d), cardBG: rgb(0x1b1712), cardHover: rgb(0x252019),
			cardLine: rgb(0x4a3b22), cardLineHi: rgb(0x9e7d43), well: rgb(0x16130f),
			desk: rgb(0x14120f), accent: rgb(0xa67016),
			button: rgb(0x201c16), buttonLine: rgb(0x5c4a2b), track: rgb(0x171410), mark: rgb(0x8c6d38),
		},
	},
	{
		id: "glass-light", name: "Frosted glass", light: true,
		glow2: rgb(0xa855f7),
		p: palette{
			surface: rgba(0xf6faff, 0xeb), surface2: rgba(0xd8e8fa, 0xc2), border: rgba(0xffffff, 0xdc),
			text: rgb(0x0f172a), muted: rgb(0x475569), shadow: color.NRGBA{0x0f, 0x23, 0x42, 0x22},
			homeBG: rgb(0xdce8f7), cardBG: rgba(0xffffff, 0xb0), cardHover: rgba(0xffffff, 0xd8),
			cardLine: rgba(0xffffff, 0xe8), cardLineHi: rgba(0x38bdf8, 0xb0), well: rgba(0xffffff, 0x9c),
			desk: rgb(0xd7e4f4), accent: rgb(0x0284c7),
			button: rgba(0xffffff, 0xb8), buttonLine: rgba(0xffffff, 0xe0), track: rgba(0xcbdcf0, 0xb8), mark: rgba(0xffffff, 0xf5),
		},
	},
	{
		id: "matcha", name: "Matcha glass", light: true,
		glow2: rgb(0xa3c962),
		p: palette{
			surface: rgba(0xf3f7ee, 0xed), surface2: rgba(0xd5e3cc, 0xc8), border: rgba(0x9ec094, 0x96),
			text: rgb(0x182b1e), muted: rgb(0x4f6b56), shadow: color.NRGBA{0x12, 0x26, 0x16, 0x20},
			homeBG: rgb(0xf1ead6), cardBG: rgba(0xe3ecdc, 0xb8), cardHover: rgba(0xeff5eb, 0xdc),
			cardLine: rgba(0xffffff, 0xe2), cardLineHi: rgba(0x2e7d54, 0x99), well: rgba(0xd8e5d0, 0xb2),
			desk: rgb(0xe7e5d2), accent: rgb(0x1b7a4b),
			button: rgba(0xeef4e9, 0xc8), buttonLine: rgba(0xaac79f, 0xa8), track: rgba(0xcfdcc6, 0xc8), mark: rgb(0xffffff),
		},
	},
	{
		id: "eink", name: "E-Ink paper", light: true,
		p: palette{
			surface: rgb(0xffffff), surface2: rgb(0xe6e6e2), border: rgb(0x27272a),
			text: rgb(0x09090b), muted: rgb(0x52525b), shadow: color.NRGBA{0x00, 0x00, 0x00, 0x16},
			homeBG: rgb(0xf4f4f1), cardBG: rgb(0xffffff), cardHover: rgb(0xfafaf8),
			cardLine: rgb(0x27272a), cardLineHi: rgb(0x09090b), well: rgb(0xeaeae6),
			desk: rgb(0xe6e6e2), accent: rgb(0x18181b),
			button: rgb(0xffffff), buttonLine: rgb(0x27272a), track: rgb(0xd4d4d0), mark: rgb(0xffffff),
		},
	},
}

func rgb(v uint32) color.NRGBA {
	return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xff}
}

func rgba(v uint32, a uint8) color.NRGBA {
	return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), a}
}

// Quiet buttons and switches (see palette).
var buttonBG, buttonLine, trackBG, markBG = darkPalette.button, darkPalette.buttonLine, darkPalette.track, darkPalette.mark

// lightTheme is true while a light theme is on; themeID holds the active
// theme id, and lastDarkTheme / lastLightTheme remember each side's latest pick.
var (
	lightTheme     bool
	themeID        = "dark"
	lastDarkTheme  = "dark"
	lastLightTheme = "light"
)

func findTheme(name string) themeDef {
	for _, t := range themes {
		if strings.EqualFold(t.id, name) || strings.EqualFold(t.name, name) {
			return t
		}
	}
	return themes[0]
}

func currentTheme() themeDef { return findTheme(themeID) }

func currentThemeName() string { return currentTheme().id }

// accents are the main colours to choose from; the first is the theme's own.
// White reads on all of them.
var accents = []struct {
	name string
	c    color.NRGBA
}{{"", color.NRGBA{}}, {"blue", rgb(0x2f7be8)}, {"green", rgb(0x2a9160)}, {"orange", rgb(0xd2691a)}, {"red", rgb(0xd9434a)}, {"pink", rgb(0xcf4296)}}

// accentName is the accent chosen, and uiScale how big everything but the
// page is, in %: the same in every window.
var (
	accentName string
	uiScale    = defaultUIScale
)

// setUIScale takes a saved size; anything odd is 100.
func setUIScale(pct int) {
	uiScale = defaultUIScale
	if pct >= 80 && pct <= 140 {
		uiScale = pct
	}
}

// scaled is gtx with everything drawn k times as big.
func scaled(gtx C, k float32) C {
	gtx.Metric.PxPerDp *= k
	gtx.Metric.PxPerSp *= k
	return gtx
}

// applyTheme switches every colour of the app to the light or dark theme.
func applyTheme(light bool, th *material.Theme) {
	applyThemeNamed(themeName(light), th)
}

// applyThemeNamed switches every colour of the app to the named theme.
func applyThemeNamed(name string, th *material.Theme) {
	def := findTheme(name)
	themeID = def.id
	p := def.p
	lightTheme = def.light
	if def.light {
		lastLightTheme = def.id
	} else {
		lastDarkTheme = def.id
	}
	for _, c := range accents {
		if c.name == accentName && c.name != "" {
			p.accent = c.c
		}
	}
	cSurface, cSurface2, cBorder, cText, cMuted, cShadow = p.surface, p.surface2, p.border, p.text, p.muted, p.shadow
	homeBG, cardBG, cardHover, cardLine, cardLineHi, previewWell = p.homeBG, p.cardBG, p.cardHover, p.cardLine, p.cardLineHi, p.well
	cAccent, buttonBG, buttonLine, trackBG, markBG = p.accent, p.button, p.buttonLine, p.track, p.mark
	canvas.SetLightDesk(def.light, p.desk)
	if th != nil {
		th.Palette.Fg, th.Palette.Bg = cText, cSurface
	}
}

// themeName is how settings keep light/dark.
func themeName(light bool) string {
	if light {
		return "light"
	}
	return "dark"
}
