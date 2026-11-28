# Theme, Semantic Tokens & Syntax Palettes

Package sources include [theme](../../../../ui/theme), [codeblock](../../../../ui/codeblock).

## 1. Three Base Modes and High Contrast

Light, Dark and OLED Pure Black each support the independent `HighContrast` toggle. Construct one `theme.Appearance` per window via `theme.NewAppearance` and resolve tokens with zero heap allocations:

```go
app := theme.NewAppearance(theme.AppearanceOptions{
    Mode:             theme.AppearanceBlack, // AppearanceLight | AppearanceDark | AppearanceBlack
    HighContrast:     false,                 // Boosts text/border contrast & sets Focus.Width = 3
    HighContrastDiff: false,                 // High-contrast diff foregrounds
    OverlayOpacity:   0.92,                  // 0 -> opaque; explicit values clamp to 0.5..1.0
})
c.SetTheme(app.Theme)
tok := theme.TokensForAppearance(app)
```

Resolving tokens from the appearance preserves its overlay opacity and editor diff colors. Child builds that receive only the window theme can use `theme.TokensFor(c.Theme())`. When the appearance changes, adopt the new theme on the context and resolve tokens again before building child controls.

| Configuration | Canvas | Surface Hierarchy |
| --- | --- | --- |
| **Moon Light** (`AppearanceLight`) | `#f7f6f2` | `Inset <= Base < Subtle < Canvas < Raised < Overlay` + soft shadows |
| **Moon Dark** (`AppearanceDark`) | `#1e1e1c` | `Inset < Canvas < Subtle < Base < Raised <= Overlay` + grounded shadows |
| **OLED Pure Black** (`AppearanceBlack`) | `#000000` | Zero gray fills & zero shadows; relies on `Border.*`, spacing & `Focus.Ring` |
| **High Contrast** (`HighContrast: true`) | Same canvas | Stronger text/border contrast, explicit `Border.Control`, `Focus.Width = 3` |

## 2. V3.1 Semantic Token Families

- **`tok.Surface`**: `Canvas`, `Subtle`, `Base`, `Inset`, `Raised`, `Hover`, `Pressed`, `Overlay`, `Scrim`, `ScrimSubtle` (dims anchored panel backdrops while keeping triggers legible), `Inverse`.
- **`tok.Border`**: `Hairline`, `Subtle`, `Base`, `Control` (WCAG >= 3:1 input boundary), `Strong`, `Floating`.
- **`tok.Text` & `tok.Disabled`**: `Primary`, `Secondary`, `Tertiary`, `Muted` (>= 4.5:1 on resting surfaces), `OnAccent`, `OnInverse`, `OnDestructive`. Use `tok.Disabled` (`Text`, `Icon`, `Surface`, `Border`) for unavailable controls instead of `Alpha`.
- **`tok.Action`, `tok.Status` & `tok.Accent`**: Coordinated 10-role `theme.Tone` families (`Status`: `Neutral`, `Info`, `Success`, `Warning`, `Danger`; `Accent`: `Brand`, `Blue`, `Indigo`, `Purple`, `Teal`, `Green`, `Amber`, `Rose`). Custom seeds use `theme.ToneFromSeed(seed, tok.Mode, tok.HighContrast)`.
- **`tok.Selection`, `tok.Focus`, `tok.Progress`, `tok.Chart`, `tok.Diff`**: `Selection.TextSurface` vs row selection (`Surface`, `Border`, `Mark`); `Progress` (`Track`, `Active`, `Complete` for rings/loaders); `Shadow` (`None`, `Subtle`, `Card`, `Floating`, `Modal`).

The zero value of `theme.Tint` uses the caller’s default concentration. Use `theme.TintPercent` for percentages (0–100) or `theme.TintAmount` for ratios (0–1). Both constructors select neutral monochrome at explicit zero. `Tokens.TintTone` scales a semantic tone from neutral and keeps its resting surface pure black on OLED. `Tokens.TintColor` blends a foreground or icon from the supplied neutral color toward its base color.

## 3. Surface, Floating & Focus-Ring Helpers

Prefer built-in recipes over manual `.Background(...)` / `.Shadow(...)` chains:

```go
tok.ApplyPanel(cardEl)                                // Resting Base card + Border
tok.ApplyInset(wellEl)                                // Recessed decorative well
tok.ApplyControl(inputFrameEl)                        // Interactive field with Border.Control
tok.ApplyInteractive(rowEl, selected, hovered, press) // Selection pill + leading Selection.Mark bar
tok.ApplyDisabled(el)                                 // Dedicated Disabled surface & border
tok.ApplyFloating(popupEl, app)                       // Floating fill + Shadow + Border.Floating + RadiusPanel
tok.ApplyFloatingMaterial(customEl, app)              // Translucent blur (Light/Dark) or opaque #000000 (Black)
tok.ConfigureFocusRing(nativeInputEl, invalid)        // Native focus ring on focusable controls
tok.ApplyFocusRingRadius(customEl, theme.RadiusCard, invalid) // Outer DrawOver ring w/ custom radius
// Inside custom Draw/DrawOver painters:
tok.PaintFocusRing(p, rect, theme.RadiusControl, invalid)
```

`ApplyFloatingMaterial` honors system `ReduceTransparency` automatically and strips stale shadows on OLED Black.

## 4. Typography, Spacing & Radius Scales

- **Text styles (`theme.Type*.Apply(el)`)**: `TypeDisplay` (32), `TypeTitle` (28), `TypeHeading` (20), `TypeSection` (18), `TypeSubheading` (16/600), `TypeReading` (16/1.7), `TypeBody` (14/1.6), `TypeLabel` (13/500), `TypeCaption` (12), `TypeCode` (12 mono), `TypeMono` (11 mono).
- **Spacing & Radii**: `SpaceHairline` (2), `SpaceMicro` (4), `SpaceInline` (6), `SpaceTight` (8), `SpaceControl` (12), `SpaceGroup` (16), `SpacePanel` (20), `SpaceSection` (24), `SpacePage` (32); `RadiusMicro` (2), `RadiusSmall` (3), `RadiusControl` (4), `RadiusCard` (5), `RadiusPanel` (6), `RadiusPill` (999). Compute concentric inner corners with `theme.NestedRadius(outer, inset)`.

## 5. Built-In IDE Syntax Palettes (`ui/codeblock`)

`codeblock.CodeStyles()` returns the 6 built-in `codeblock.CodeStyle` presets in display order, each adapting automatically to Light and Dark appearances:

| Constant | Value | Palette |
| --- | --- | --- |
| `codeblock.CodeStyleMila` | `"mila"` | Default Mila theme-integrated syntax & chrome |
| `codeblock.CodeStyleClassic` | `"classic"` | Classic IDE Dark+ / Light+ palette |
| `codeblock.CodeStyleCatppuccin` | `"catppuccin"` | Catppuccin Mocha (Dark) / Latte (Light) |
| `codeblock.CodeStyleGitHub` | `"github"` | GitHub Dark Default / Light Default |
| `codeblock.CodeStyleTokyoNight` | `"tokyo-night"` | Tokyo Night / Tokyo Night Day |
| `codeblock.CodeStyleDracula` | `"dracula"` | Dracula Classic / Alucard |

Resolve an `*editor.Theme` for `codeblock`, `codeeditor`, or `diffviewer` with `codeblock.CodeThemeFor(c.Theme(), codeblock.CodeStyleTokyoNight)`.
