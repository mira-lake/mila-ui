# Theming and display

Keep one preference source per window. Adopt it once when the view mounts. Use `theme.WithAppearance` to give a subtree its own theme, including deferred list rows.

- Light and Dark remember independent selections from `theme.PresetsFor(mode)`. OLED uses opaque black resting surfaces. High contrast adjusts borders and ink, and high contrast diff changes the editor diff palette independently. A nontransparent accent overrides the primary action.
- Compact, Sharp and Soft select the corner ladder. Use scoped control, card and panel radii. Pill geometry remains round at every setting. Solid is the default floating material. OLED and reduced transparency use opaque faces.
- An unset tint inherits the window setting, which defaults to 40%. Explicit 0% selects monochrome and 100% selects full concentration. Error and warning semantics remain legible at every setting.
- UI, monospace and reading font families are independent. Base size spans 12–16 DIP, reading size spans 12–24 DIP. Use reading size for prose and the monospace family for code. The automatic code palette follows the UI preset.
- Native window zoom scales the whole interface from 85% to 150% in the host example. On Wasm, use browser zoom. Center prose at 680 DIP (regular), 960 DIP (wide), or fill the available width. A full-width conversation can still cap its composer at 960 DIP.
- Automatic motion follows the display on accelerated surfaces. The software budgets are 60 FPS for interactive motion and 30 FPS for ambient motion. Explicit choices include 30, 60 and 120 FPS. Inactive windows cap at 30 FPS unless the host opts out. Reduced motion combines local, window and system preferences.
- Store hover delay as a duration in the native theme. The host owns persistence, system-mode notifications and the lifetime of each window.

## Host preferences

Call `Build` once in the window view. Pass readers for preferences and the system mode. The body receives a code style getter so edits keep their focus and undo history when the palette changes. A zero zoom uses 100%. An absent tint percentage preserves inheritance when loading older files.

```go
package display

import (
	"encoding/hex"
	"runtime"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type Preferences struct {
	FollowSystem                        bool
	Mode                                theme.AppearanceMode
	LightPreset, DarkPreset             theme.PresetID
	AccentHex                           string
	TintPercent                         *float32
	RadiusStyle                         theme.RadiusStyle
	PanelMaterial                       theme.PanelMaterial
	HighContrast, HighContrastDiff      bool
	Zoom, BaseFontSize, ReadingFontSize float32
	ReadingWidth                        string // regular, wide, full
	UIFont, MonoFont, ReadingFont       string
	CodeStyle                           codeblock.CodeStyle
	MaxFPS                              float32
	NoBackgroundThrottle, ReduceMotion  bool
	TooltipDelayMs                      int
}

func (p Preferences) Appearance(system theme.AppearanceMode) *theme.Appearance {
	mode := p.Mode
	if p.FollowSystem {
		mode = system
	}
	o := theme.AppearanceOptions{
		Mode: mode, LightPreset: p.LightPreset, DarkPreset: p.DarkPreset,
		Radius: p.RadiusStyle, PanelMaterial: p.PanelMaterial,
		HighContrast: p.HighContrast, HighContrastDiff: p.HighContrastDiff,
		Typography: theme.TypographyOptions{
			UIFont: p.UIFont, MonoFont: p.MonoFont, ReadingFont: p.ReadingFont,
			BaseSize: p.BaseFontSize, ReadingSize: p.ReadingFontSize,
		},
	}
	if rgb, err := hex.DecodeString(strings.TrimPrefix(p.AccentHex, "#")); err == nil && len(rgb) == 3 {
		o.Accent = s.RGB(rgb[0], rgb[1], rgb[2])
	}
	if p.TintPercent != nil {
		o.Tint = theme.TintPercent(*p.TintPercent)
	}
	app := theme.NewAppearance(o)
	app.Theme.TooltipDelay = time.Duration(p.TooltipDelayMs) * time.Millisecond
	return app
}

func Build(p ui.Reader[Preferences], system ui.Reader[theme.AppearanceMode], body func(func() codeblock.CodeStyle)) {
	c := ui.Current()
	theme.AdoptAppearance(func() *theme.Appearance {
		return p.Get().Appearance(system.Get())
	})
	motion.Adopt(func() motion.Policy {
		v := p.Get()
		return motion.Policy{
			MaxFPS: v.MaxFPS, NoBackgroundThrottle: v.NoBackgroundThrottle, ReduceMotion: v.ReduceMotion,
		}
	})
	if runtime.GOOS != "js" {
		ui.Watch(func() float32 { return p.Get().Zoom }, func(zoom, _ float32) {
			if zoom == 0 {
				zoom = 1
			}
			c.SetZoom(max(float32(.85), min(float32(1.5), zoom)))
		})
	}
	ui.Column().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Dynamic(func() s.Attr {
			switch p.Get().ReadingWidth {
			case "full":
				return s.Of()
			case "wide":
				return s.MaxWidth(theme.ReadingWidthWide)
			default:
				return s.MaxWidth(theme.ReadingWidthRegular)
			}
		})).Children(func() {
			body(func() codeblock.CodeStyle { return p.Get().CodeStyle })
		})
	})
}
```
