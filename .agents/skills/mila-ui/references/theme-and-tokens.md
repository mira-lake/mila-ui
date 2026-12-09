# Theme, Semantic Tokens & Syntax Palettes

Packages covered include `ui/theme` and `ui/codeblock`.

## 1. Three Base Modes and High Contrast

Light, Dark and OLED Pure Black each support the independent `HighContrast` toggle. Construct one `theme.Appearance` per window via `theme.NewAppearance` and resolve tokens with zero heap allocations:

```go
app := theme.NewAppearance(theme.AppearanceOptions{
    Mode:             theme.AppearanceBlack, // AppearanceLight | AppearanceDark | AppearanceBlack
    HighContrast:     false,                 // Boosts text/border contrast & sets Focus.Width = 3
    HighContrastDiff: false,                 // High-contrast diff foregrounds
    PanelMaterial:    theme.PanelTranslucent, // OLED stays opaque
})
theme.Adopt(c, app)
tok := theme.TokensOf(c)
```

Child controls inherit the window’s material, tint and editor colors through `theme.TokensOf(c)`. Use `theme.WithAppearance(c, app, build)` for a subtree.

| Configuration | Canvas | Surface Hierarchy |
| --- | --- | --- |
| **Moon Light** (`AppearanceLight`) | `#f7f6f2` | `Inset <= Base < Subtle < Canvas < Raised < Overlay` + soft shadows |
| **Moon Dark** (`AppearanceDark`) | `#1e1e1c` | `Inset < Canvas < Subtle < Base < Raised <= Overlay` + grounded shadows |
| **OLED Pure Black** (`AppearanceBlack`) | `#000000` | Zero gray fills & zero shadows; relies on `Border.*`, spacing & `Focus.Ring` |
| **High Contrast** (`HighContrast: true`) | Same canvas | Stronger text/border contrast, explicit `Border.Control`, `Focus.Width = 3` |

## 2. V3.1 Semantic Token Families

- **`tok.Surface`**: `Canvas`, `Subtle`, `Base`, `Inset`, `Raised`, `Hover`, `Pressed`, `Overlay`, `Scrim`, `ScrimSubtle` (dims anchored panel backdrops while keeping triggers legible), `Inverse`.
- **`tok.Border`**: `Hairline`, `Subtle`, `Base`, `Control` (WCAG >= 3:1 input boundary), `Strong`, `Floating`.
- **`tok.Text` & `tok.Disabled`**: `Primary`, `Secondary`, `Tertiary`, `Muted` (>= 4.5:1 on resting surfaces), `Faint` (>= 3:1 non-text resting icons & low-weight chrome), `OnAccent`, `OnInverse`, `OnDestructive`. Use `tok.Disabled` (`Text`, `Icon`, `Surface`, `Border`) for unavailable controls instead of `Alpha`.
- **`tok.Action`, `tok.Status` & `tok.Accent`**: `ActionTokens` includes primary border roles (`PrimaryBorder`, `PrimaryBorderHover`, `PrimaryBorderPressed`); coordinated 10-role `theme.Tone` families (`Status`: `Neutral`, `Info`, `Success`, `Warning`, `Danger`; `Accent`: `Brand`, `Blue`, `Indigo`, `Purple`, `Teal`, `Green`, `Amber`, `Rose`). Custom seeds use `tok.ToneFromSeed(seed)` (and `tok.AccentSeed()` returns the raw theme accent seed before contrast fitting; `theme.DefaultAccent` resolves a built-in preset's default accent). For dynamic alpha blending, `theme.WithAlpha8` replaces the alpha channel directly (the token ratchet bars static non-endpoint constants `1`–`254` and constant-only variables, while permitting endpoints `0`/`255` and runtime dynamic alpha).
- **`tok.Selection`, `tok.Focus`, `tok.Progress`, `tok.Chart`, `tok.Diff`**: `Selection.TextSurface` vs row selection (`Surface`, `Border`, `Mark`); `Progress` (`Track`, `Active`, `Complete` for rings/loaders); `Shadow` (`None`, `Subtle`, `Card`, `Floating`, `Modal`).

The zero value of `theme.Tint` inherits the appearance’s default concentration (40% when unset). Use `theme.TintPercent` for percentages (0–100) or `theme.TintAmount` for ratios (0–1). Both constructors select neutral monochrome at explicit zero. `Tokens.TintTone` scales a semantic tone from neutral and keeps its resting surface pure black on OLED. `Tokens.TintColor` blends a foreground or icon from the supplied neutral color toward its base color.

## 3. Surface, Floating & Focus-Ring Helpers

Prefer built-in recipes over manual `.Background(...)` / `.Shadow(...)` chains:

```go
tok.ApplyPanel(cardEl)                                // Resting Base card + Border
tok.ApplyInset(wellEl)                                // Recessed decorative well
tok.ApplyControl(inputFrameEl)                        // Interactive field with Border.Control
tok.ApplyInteractive(rowEl, selected, hovered, press) // Selection pill + leading Selection.Mark bar
tok.ApplyDisabled(el)                                 // Dedicated Disabled surface & border
tok.ApplyFloating(popupEl)                       // Floating fill + Shadow + Border.Floating + tok.Radius.Panel
tok.ApplyFloatingMaterial(customEl)              // Translucent blur (Light/Dark) or opaque #000000 (Black)
tok.ConfigureFocusRing(nativeInputEl, invalid)        // Native focus ring on focusable controls
tok.ApplyFocusRingRadius(customEl, tok.Radius.Card, invalid) // Outer DrawOver ring w/ custom radius
// Inside custom Draw/DrawOver painters:
tok.PaintFocusRing(p, rect, tok.Radius.Control, invalid)
```

`ApplyFloatingMaterial` honors system `ReduceTransparency` automatically and strips stale shadows on OLED Black.

## 4. Typography, Spacing & Radius Scales

- **Text styles (`tok.Typography.Apply(el, role)`)**: `TextDisplay` (32), `TextTitle` (28), `TextHeading` (20), `TextSection` (18), `TextSubheading` (16/600), `TextReading` (16/1.7), `TextBody` (14/1.6), `TextLabel` (13/500), `TextCaption` (12), `TextCode` (12 mono), `TextMono` (11 mono).
- **Spacing, Radii & Control Heights**: `SpaceHairline` (2), `SpaceMicro` (4), `SpaceInline` (6), `SpaceTight` (8), `SpaceControl` (12), `SpaceGroup` (16), `SpacePanel` (20), `SpaceSection` (24), `SpacePage` (32); `tok.Radius.Micro` (2), `tok.Radius.Small` (3), `tok.Radius.Control` (4), `tok.Radius.Card` (5), `tok.Radius.Panel` (6), `RadiusPill` (999); 5-step `theme.ControlSize` (`ControlMini`/`ControlHeightMini` = 20, `ControlCompact`/`ControlHeightCompact` = 24, `ControlSmall`/`ControlHeightSmall` = 28, `ControlMedium`/`ControlHeightMedium` = 36, `ControlLarge`/`ControlHeightLarge` = 44 with `.Height()` and `.IconSize()`). Compute concentric inner corners with `theme.NestedRadius(outer, inset)`.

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
