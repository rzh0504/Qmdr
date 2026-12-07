package main

import (
	"runtime"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type colors struct {
	dark bool

	bg, sidebar, card, cardAlt, chip, cardHover, border s.Color
	text, muted, faint                                  s.Color
	accent, accentHover, accentPressed, accentText      s.Color
	accentSoft, accentBorder                            s.Color
	gold, red, green, blue                              s.Color
	vipGold, vipGreen                                   s.Color
	shadow, shadow2, floatShadow                        s.Color
	control, controlHover                               s.Color
	rowSelected, rowSelBorder, rowShadow                s.Color
	fieldStroke, sheetHover, segThumb, edge             s.Color
}

func (a *app) themeColors(c *ui.Context) colors {
	a.applyTheme(c)
	return a.buildColors(c)
}

// themeApplyKey identifies the look the applied theme was built for, so
// SetTheme only runs when it changes: SetTheme notifies theme readers,
// and a view that reads the theme and sets it again would loop.
type themeApplyKey struct {
	appearance string
	background string
}

// applyTheme sets the window theme for the appearance the app asks for:
// the palette of that appearance, not of the theme in effect, so a switch
// from the light look to the dark one really is dark. The base is the
// window's current theme so fields the app does not name keep the
// platform's. A system appearance registers both looks for the desktop's
// to choose from.
func (a *app) applyTheme(c *ui.Context) {
	key := themeApplyKey{appearance: a.appearance, background: a.background}
	if a.appliedTheme != nil && a.themeKey == key {
		return
	}
	a.themeKey = key
	if a.appearance == "system" {
		light := a.themeFor(c, a.paletteColors(false))
		dark := a.themeFor(c, a.paletteColors(true))
		c.SetThemes(&light, &dark)
		a.appliedTheme = &light
		return
	}
	t := a.themeFor(c, a.paletteColors(a.appearance == "dark"))
	a.appliedTheme = &t
	c.SetTheme(a.appliedTheme)
}

func (a *app) themeFor(c *ui.Context, col colors) ui.Theme {
	t := *c.Theme()
	t.Dark = col.dark
	t.Background = col.bg
	t.Surface = col.control
	t.SurfaceHover = col.controlHover
	t.SurfacePressed = s.Hex("#ececf0")
	if col.dark {
		t.SurfacePressed = s.Hex("#4f4f58")
	}
	t.Border = s.Transparent
	t.Font = platformUIFont()
	t.Text = col.text
	t.TextMuted = col.muted
	t.Accent = col.accent
	t.AccentHover = col.accentHover
	t.AccentPressed = col.accentPressed
	t.AccentText = col.accentText
	t.Danger = col.red
	t.Warning = col.gold
	t.Success = col.green
	t.Selection = col.accent.Alpha(0.25)
	t.Focus = col.accent.Alpha(0.55)
	t.Scrollbar = s.RGBA(0, 0, 0, 0.16)
	if col.dark {
		t.Selection = col.accent.Alpha(0.35)
		t.Focus = col.accent.Alpha(0.65)
		t.Scrollbar = s.RGBA(255, 255, 255, 0.22)
	}
	t.ScrollbarWidth = 7
	t.Radius = 8
	t.Spacing = 4
	return t
}

// buildColors resolves the palette of the theme in effect, reading the
// window's theme as it is now: the regions that must follow the theme
// read it in their own bindings.
func (a *app) buildColors(c *ui.Context) colors {
	dark := ui.Untrack(func() bool { return c.Theme().Dark })
	return a.paletteColors(dark)
}

// paletteColors resolves the palette for a dark or light look.
func (a *app) paletteColors(dark bool) colors {
	w := washByID(a.background)
	col := colors{dark: dark}
	if dark {
		col.bg = s.Hex(w.dark[0])
		col.sidebar = s.Hex("#141418")
		col.card = s.Hex("#232328")
		col.cardAlt = s.Hex("#2b2b31")
		col.chip = s.RGBA(255, 255, 255, 0.07)
		col.cardHover = s.RGBA(255, 255, 255, 0.05)
		col.border = s.RGBA(255, 255, 255, 0.08)
		col.text = s.Hex("#ececf0")
		col.muted = s.Hex("#a9a9b4")
		col.faint = s.Hex("#83838f")
		col.accent = s.Hex("#6b93ff")
		col.accentHover = s.Hex("#8aabff")
		col.accentPressed = s.Hex("#5a7fe6")
		col.accentText = s.Hex("#ffffff")
		col.accentSoft = s.RGBA(107, 147, 255, 0.14)
		col.accentBorder = s.RGBA(107, 147, 255, 0.35)
		col.gold = s.Hex("#f0a33a")
		col.red = s.Hex("#ff6961")
		col.green = s.Hex("#4fd17a")
		col.vipGold = s.Hex("#f5c451")
		col.vipGreen = s.Hex("#3ddc84")
		col.blue = col.accent
		col.shadow = s.RGBA(0, 0, 0, 0.35)
		col.shadow2 = s.RGBA(0, 0, 0, 0.20)
		col.floatShadow = s.RGBA(0, 0, 0, 0.45)
		col.control = s.Hex("#404047")
		col.controlHover = s.Hex("#4a4a52")
		col.rowSelected = s.RGBA(255, 255, 255, 0.10)
		col.rowSelBorder = s.RGBA(255, 255, 255, 0.06)
		col.rowShadow = s.RGBA(0, 0, 0, 0.25)
		col.fieldStroke = s.RGBA(255, 255, 255, 0.13)
		col.sheetHover = s.RGBA(255, 255, 255, 0.05)
		col.segThumb = s.RGBA(255, 255, 255, 0.20)
		col.edge = s.RGBA(255, 255, 255, 0.09)
	} else {
		col.bg = s.Hex(w.light[0])
		col.sidebar = s.Hex("#eceef4")
		col.card = s.Hex("#ffffff")
		col.cardAlt = s.Hex("#f4f3f6")
		col.chip = s.RGBA(0, 0, 0, 0.045)
		col.cardHover = s.RGBA(0, 0, 0, 0.04)
		col.border = s.RGBA(0, 0, 0, 0.07)
		col.text = s.Hex("#1d1d1f")
		col.muted = s.Hex("#6e6e78")
		col.faint = s.Hex("#a3a3ad")
		col.accent = s.Hex("#3b6cf6")
		col.accentHover = s.Hex("#2f5bd8")
		col.accentPressed = s.Hex("#2448b0")
		col.accentText = s.Hex("#ffffff")
		col.accentSoft = s.RGBA(59, 108, 246, 0.10)
		col.accentBorder = s.RGBA(59, 108, 246, 0.28)
		col.gold = s.Hex("#c27b0f")
		col.red = s.Hex("#d93a35")
		col.green = s.Hex("#22863a")
		col.vipGold = s.Hex("#d19a16")
		col.vipGreen = s.Hex("#00a854")
		col.blue = col.accent
		col.shadow = s.RGBA(0, 0, 0, 0.07)
		col.shadow2 = s.RGBA(0, 0, 0, 0.035)
		col.floatShadow = s.RGBA(20, 20, 40, 0.14)
		col.control = s.Hex("#ffffff")
		col.controlHover = s.Hex("#f7f7f9")
		col.rowSelected = s.Hex("#ffffff")
		col.rowSelBorder = s.RGBA(0, 0, 0, 0.05)
		col.rowShadow = s.RGBA(20, 20, 50, 0.08)
		col.fieldStroke = s.RGBA(0, 0, 0, 0.13)
		col.sheetHover = s.RGBA(255, 255, 255, 0.55)
		col.segThumb = s.Hex("#ffffff")
		col.edge = s.Transparent
	}

	return col
}

// wash is a window's wash of color: a base gradient and the light that
// comes over it from the top right.
type wash struct {
	id, name            string
	light, dark         []string
	lightGlow, darkGlow s.Color
}

var backgroundWashes = []wash{
	{
		id: "rex", name: "花瓣",
		light:     []string{"#ebe0f3", "#f3e7f1", "#f7eee4", "#f6efcf"},
		dark:      []string{"#17141f", "#191620", "#1b1916"},
		lightGlow: s.RGBA(247, 220, 241, 0.75),
		darkGlow:  s.RGBA(120, 70, 120, 0.22),
	},
	{
		id: "mist", name: "薄雾",
		light:     []string{"#e3e9f4", "#ebeff6", "#f1f2f3", "#f2f1ec"},
		dark:      []string{"#12151b", "#14171d", "#17181b"},
		lightGlow: s.RGBA(210, 225, 248, 0.75),
		darkGlow:  s.RGBA(70, 100, 150, 0.22),
	},
	{
		id: "meadow", name: "草甸",
		light:     []string{"#e2eee5", "#ebf2e7", "#f3f2e2", "#f5f0d6"},
		dark:      []string{"#111814", "#141a16", "#181a14"},
		lightGlow: s.RGBA(214, 240, 222, 0.75),
		darkGlow:  s.RGBA(70, 130, 95, 0.20),
	},
	{
		id: "dusk", name: "黄昏",
		light:     []string{"#e4dbf3", "#efdeee", "#f6e3dc", "#f7e6cf"},
		dark:      []string{"#191321", "#1e161e", "#221a17"},
		lightGlow: s.RGBA(246, 206, 222, 0.80),
		darkGlow:  s.RGBA(150, 80, 110, 0.25),
	},
	{
		id: "plain", name: "纯色",
		light:     []string{"#eceef4", "#eceef4", "#eceef4"},
		dark:      []string{"#141418", "#141418", "#141418"},
		lightGlow: s.RGBA(0, 0, 0, 0),
		darkGlow:  s.RGBA(0, 0, 0, 0),
	},
}

func washByID(id string) wash {
	for _, w := range backgroundWashes {
		if w.id == id {
			return w
		}
	}
	return backgroundWashes[0]
}

func validBackground(id string) bool {
	for _, w := range backgroundWashes {
		if w.id == id {
			return true
		}
	}
	return false
}

func validAppearance(value string) bool {
	return value == "light" || value == "dark" || value == "system"
}

// platformUIFont returns the families to name on Windows, whose system UI
// font leaves CJK text to a fallback; macOS and Linux draw with their own
// interface font, and their own fallback for other scripts, when it is "".
func platformUIFont() string {
	if runtime.GOOS == "windows" {
		return "Microsoft YaHei UI, Noto Sans SC"
	}
	return ""
}

func themeSource(value string) mygo.ThemeSource {
	switch value {
	case "dark":
		return mygo.ThemeDark
	case "system":
		return mygo.ThemeSystem
	default:
		return mygo.ThemeLight
	}
}

func (w wash) backgroundCSS() string {
	return "light-dark(" + w.light[0] + ", " + w.dark[0] + ")"
}

func (w wash) gradients(dark bool) (ui.LinearGradient, ui.LinearGradient) {
	hexes, glow := w.light, w.lightGlow
	if dark {
		hexes, glow = w.dark, w.darkGlow
	}
	stops := make([]ui.GradientStop, len(hexes))
	for i, hex := range hexes {
		at := float32(0)
		if len(hexes) > 1 {
			at = float32(i) / float32(len(hexes)-1)
		}
		stops[i] = ui.GradientStop{Color: s.Hex(hex), At: at}
	}
	base := ui.LinearGradient{Angle: 180, Oklab: true, Stops: stops}
	light := ui.LinearGradient{
		Angle: 225,
		Oklab: true,
		Stops: []ui.GradientStop{
			{Color: glow, At: 0},
			{Color: glow.Alpha(0), At: 0.5},
		},
	}
	return base, light
}

func (a *app) backdrop(dark bool) (ui.LinearGradient, ui.LinearGradient) {
	return washByID(a.background).gradients(dark)
}

func (a *app) backgroundCSS() string {
	return washByID(a.background).backgroundCSS()
}
