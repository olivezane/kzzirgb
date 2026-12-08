package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// themes are the app's looks: the system's, with a violet accent and the
// darker greys a lit keyboard shows best on.
func themes() (light, dark *ui.Theme) {
	light = ui.LightTheme()
	light.Background = s.Hex("#f6f6f9")
	light.Accent = s.Hex("#6d4aff")
	light.AccentHover = s.Hex("#5b37f0")
	light.AccentPressed = s.Hex("#4a2bd6")
	light.Selection = s.RGBA(109, 74, 255, 0.25)
	light.Focus = s.RGBA(109, 74, 255, 0.5)
	light.Radius = 8

	dark = ui.DarkTheme()
	dark.Background = s.Hex("#0f1015")
	dark.Surface = s.Hex("#1e2029")
	dark.SurfaceHover = s.Hex("#272a35")
	dark.SurfacePressed = s.Hex("#30333f")
	dark.Border = s.Hex("#2c2f3b")
	dark.Text = s.Hex("#eceef4")
	dark.TextMuted = s.Hex("#9295a3")
	dark.Accent = s.Hex("#7c5cff")
	dark.AccentHover = s.Hex("#9277ff")
	dark.AccentPressed = s.Hex("#6846f5")
	dark.Selection = s.RGBA(124, 92, 255, 0.4)
	dark.Focus = s.RGBA(146, 119, 255, 0.6)
	dark.Radius = 8
	return
}

// applyTheme shows the theme chosen: "system", "dark" or "light".
func (a *App) applyTheme(c *ui.Context, which string) {
	light, dark := themes()
	switch which {
	case "dark":
		c.SetTheme(dark)
	case "light":
		c.SetTheme(light)
	default:
		c.SetThemes(light, dark)
	}
}

var (
	cardBg = s.LightDark(s.Hex("#ffffff"), s.Hex("#171921"))
	sideBg = s.LightDark(s.Hex("#eeeef3"), s.Hex("#13141b"))
	kbBg   = s.Hex("#0b0c10")

	shell   = s.Of(s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch))
	sideCol = s.Of(s.Width(232), s.NoShrink(true), s.Background(sideBg), s.Padding(18, 12, 14), s.Gap(14))
	brand   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.PaddingX(8))
	brandT  = s.Of(s.FontSize(15), s.FontWeight(s.Bold))
	mainCol = s.Of(s.Grow(1), s.Width(0), s.Height(s.Fill))
	header  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12), s.Padding(18, 28, 14))
	hTitle  = s.Of(s.FontSize(22), s.FontWeight(s.Bold), s.Grow(1))
	scroll  = s.Of(s.Grow(1), s.Height(0), s.Width(s.Fill))
	pageCol = s.Of(s.Padding(0, 28, 28), s.Gap(16), s.Width(s.Fill))

	card    = s.Of(s.Padding(18), s.Gap(12), s.Radius(14), s.Background(cardBg), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Width(s.Fill))
	cardT   = s.Of(s.FontSize(15), s.FontWeight(s.Semibold))
	muted   = s.Of(s.TextColor(s.Palette.TextMuted), s.FontSize(12.5))
	row     = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10))
	rowWrap = s.Of(row, s.Wrap(true))
	grow    = s.Grow(1)
	label   = s.Of(s.Width(110), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))

	chip = s.Of(s.PaddingX(12), s.PaddingY(7), s.Radius(8), s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Transparent), s.Cursor(s.CursorPointer), s.FontSize(13),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)))
	chipOn = s.Of(chip, s.Background(s.Palette.Accent.Alpha(0.16)), s.BorderColor(s.Palette.Accent),
		s.Hover(s.Background(s.Palette.Accent.Alpha(0.24))))

	tile = s.Of(s.Padding(12), s.Gap(8), s.Radius(12), s.Background(s.Palette.Surface), s.BorderWidth(1.5),
		s.BorderColor(s.Transparent), s.Cursor(s.CursorPointer), s.Align(s.Center),
		s.Hover(s.Background(s.Palette.SurfaceHover)))
	tileOn = s.Of(tile, s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.14)),
		s.Hover(s.Background(s.Palette.Accent.Alpha(0.2))))

	dangerBtn = s.Of(s.TextColor(s.Palette.Danger))
)

// sw makes a colour swatch style.
func sw(size float32) s.Attr {
	return s.Of(s.Width(size), s.Height(size), s.Radius(size/2), s.NoShrink(true), s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.25)))
}

func svg(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var (
	icDevice   = svg(`<rect x="2" y="6" width="20" height="12" rx="2"/><path d="M6 10h.01M10 10h.01M14 10h.01M18 10h.01M8 14h8"/>`)
	icKeys     = svg(`<path d="M15 6v12a3 3 0 1 0 3-3H6a3 3 0 1 0 3 3V6a3 3 0 1 0-3 3h12a3 3 0 1 0-3-3"/>`)
	icLight    = svg(`<path d="M9 18h6M10 22h4"/><path d="M15.09 14c.18-.98.65-1.74 1.41-2.5A4.65 4.65 0 0 0 18 8 6 6 0 0 0 6 8c0 1 .23 2.23 1.5 3.5A4.61 4.61 0 0 1 8.91 14"/>`)
	icPalette  = svg(`<circle cx="13.5" cy="6.5" r=".5" fill="currentColor"/><circle cx="17.5" cy="10.5" r=".5" fill="currentColor"/><circle cx="8.5" cy="7.5" r=".5" fill="currentColor"/><circle cx="6.5" cy="12.5" r=".5" fill="currentColor"/><path d="M12 2C6.5 2 2 6.5 2 12s4.5 10 10 10c.93 0 1.65-.75 1.65-1.69 0-.44-.18-.84-.44-1.13-.29-.29-.44-.65-.44-1.13a1.64 1.64 0 0 1 1.67-1.67h2c3.05 0 5.56-2.5 5.56-5.55C21.97 6.01 17.46 2 12 2z"/>`)
	icSparkle  = svg(`<path d="m12 3-1.9 5.8a2 2 0 0 1-1.3 1.3L3 12l5.8 1.9a2 2 0 0 1 1.3 1.3L12 21l1.9-5.8a2 2 0 0 1 1.3-1.3L21 12l-5.8-1.9a2 2 0 0 1-1.3-1.3Z"/>`)
	icMusic    = svg(`<path d="M9 18V5l12-2v13"/><circle cx="6" cy="18" r="3"/><circle cx="18" cy="16" r="3"/>`)
	icMacro    = svg(`<circle cx="12" cy="12" r="10"/><circle cx="12" cy="12" r="3" fill="currentColor"/>`)
	icSettings = svg(`<path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/>`)
	icUpload   = svg(`<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" x2="12" y1="3" y2="15"/>`)
	icPlus     = svg(`<path d="M5 12h14M12 5v14"/>`)
	icTrash    = svg(`<path d="M3 6h18M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/>`)
	icRecord   = svg(`<circle cx="12" cy="12" r="6" fill="currentColor" stroke="none"/>`)
	icStop     = svg(`<rect x="6" y="6" width="12" height="12" rx="2" fill="currentColor" stroke="none"/>`)
)
