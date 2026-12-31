# Design foundations

Canonical design standard & governance contract: [Mila UI Visual & Semantic Design System Standard](../architecture/design-tokens.md).

For a fixed light or dark theme, call `ui.Current().SetTheme(theme.Theme(dark))`
at the start of the window view. The returned theme
is independent and can be adjusted by the caller. Resolve system-following from the host’s actual system observation before
overriding the window theme; an already overridden `ui.Current().Theme().Dark` is not a
new observation of the operating system.

Example imports for this page:

```go
import (
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/theme"
)
```

For an explicit three-mode setting, adopt the mode signal once at the start
of the view. Set it from the appearance controls to update mounted content.

```go
mode := ui.NewSignal(theme.AppearanceDark)
theme.Adopt(mode)
ui.Text("Workspace").Style(theme.TextRoleStyle(theme.TextHeading))
```

Capture `root := theme.TokensOf()` after adopting the window theme. Inside
a preview, `theme.WithTokens(root, build)` restores the window palette and
follows semantic changes such as reduced motion. A reader that delegates
back to this root during adoption leaves the current binding in place.
An equal native theme copy retains the adopted semantic values until
the owner unmounts, then readers follow the host copy. Calling
`theme.AdoptTokens(nil)` clears these values even when the window
already displays the system palette.

Use the current `*theme.Tokens` for stateful paint roles. `FieldSurface()` supplies
the resting face of editable outlined inputs (white in Light, `Surface.Inset` in Dark,
and `Surface.Canvas` on flat surfaces), and `FilledSurface()` supplies
the idle filled-input face. `HighlightOutline()` returns an ink and a drawing
decision. Test the decision separately from the ink's alpha, then resolve the
ink against the painter's theme. For a disabled chart or grid value, apply
`theme.DisabledValueColor(base, value)` to the resolved scale base and the
value after filtering and selection.

`FrameStyle(radius, hovered, focused)` uses the card face and shadow with a
1-DIP border. Focus wins over hover. For a permanently black frame, call it
on `theme.Resolve(theme.AppearanceBlack, highContrast)`. For a forced
high-contrast separator or quiet edge, use `Border.Base` directly. Otherwise
use `Border.Separator` or `Border.Quiet` from the resolved tokens.

`AppearanceBlack` targets OLED displays and uses opaque `#000000` for the
window and neutral unselected resting surfaces—ordinary controls, cards, inset
editors and floating panels—never layered dark-gray elevation fills. Interactive
states step through a neutral grayscale ladder without adding hover or press
borders: unselected `Surface.Hover` (`#242424`) and `Surface.Pressed`
(`#3c3c3c`), and persistent selection `Selection.Surface` (`#383838`),
`Selection.SurfaceHover` (`#464646`), and `Selection.SurfacePressed` (`#525252`)
alongside `Selection.Border` and `Selection.Mark`, while neutral unselected
resting surfaces remain `#000000`. Group
content with spacing, draw a thin neutral line
(`Border.Base` / `Border.Floating`) where a boundary matters, and use a brighter
line (`Focus`) for keyboard focus. A check, underline, outline or leading bar
identifies the current choice while another item has focus. Reserve colored
fills for primary actions such as Send or Apply, destructive actions, and
Working indicators; keep ordinary buttons black with neutral strokes. Keep
color that carries content, including images, syntax tokens and change marks,
local to that content. Native tooltips and toasts use dark text on a contrasting light surface
(`Inverse` / `InverseText`), including when high contrast is enabled.

The Gallery toolbar offers three [appearance segments](segmented.md) with
full labels on wide windows and icons with the same names in tooltips on
compact windows. Click a segment, or Tab to the current choice and use the
arrow keys to switch immediately. [Appearance Cards](appearance.md)
shares the current window selection, which persists as you navigate. Each
launch starts with the dark appearance, or light
when the existing `-light` option is supplied. The host owns any saved
preference or system-following behavior.

The theme maps to native MyGo roles: warm background/surface and their hover and
pressed values; subtle borders; primary text and metadata; blue interaction,
selection and keyboard focus; danger/success/warning. The resolved tokens expose brand, text, inset surface and destructive action colors.

For custom native themes, supply an opaque canvas beneath translucent
surfaces so the theme can measure their painted contrast. Primary action
fills and inline links use an opaque accent hue. Pair `IconWellStyle`
with `IconWellText` for initials or `IconWellGlyph` for icons, using the
same seed on resting and floating surfaces. With reduced transparency,
a fully transparent floating tint falls back to the opaque overlay.
If a single diff text color cannot meet the contrast target on both
the editor and the base surface, the editor takes priority.
`PaintFocusRing` keeps square corners sharp and skips empty rectangles.

Capacity rails share `theme.CapacityTrackHeight` (16 DIPs),
`CapacityTrackCompactHeight` (6 DIPs) and `CapacityTrackRadius` (4 DIPs).
The radius clamps to half the rail height. Category seams remain square;
composition tracks keep their established density while using the same radius
policy. These tokens describe capacity geometry, independent of task progress
or editable sliders. See [usage meters](usage-meter.md) for reading semantics.

## Color meaning and emphasis

Theme roles distinguish brand identity, primary actions, selection, focus and status. Changing the palette preserves those roles.

| Role | Default expression | Meaning |
| --- | --- | --- |
| Brand | Restrained clay details | Product identity; not a second action hierarchy |
| Main action | Solid blue `button.Primary` | The action that leads the current task area |
| Ordinary action | Neutral bordered `button.Neutral` | Available action that supports the main task |
| Supporting action | Low emphasis `button.Quiet` | Utility that should recede until needed |
| Selection | Tinted face, accent ink or an indicator | A choice that remains active after the pointer leaves |
| Keyboard focus | An outer ring | Where keyboard input goes; independent of selection |
| Outcome or risk | Success, warning or danger plus explicit text/icon | A supplied result or consequence, not decoration |

Choose emphasis within a related task area, rather than imposing a single primary
button on an entire application. Independent regions may each have a main action.
Avoid giving every available action or active mode a solid blue face: a current
choice and the next action should remain distinguishable when shown together.
Danger describes consequences independently of prominence; promote a destructive
action only when that consequence is itself the user's confirmed task.

A mode button remains one control that swaps its label, icon and optional face in
place. Neutral presentations for both modes are a useful default alongside a
primary action. A deliberately emphasized mode is also valid when the workflow
calls for it; blue is not reserved exclusively for actions. Preserve the mode's
visible name and native state rather than relying on color alone. See
[button forms](button.md#in-place-mode-switching).

## Combining interaction states

Treat emphasis, persistent selection, keyboard focus, pointer feedback and
availability as separate properties that can coexist:

- Hover and press are temporary feedback. Releasing or leaving restores the
  current action/selection appearance, not an unrelated default face.
- A selected control still needs distinct hover and pressed feedback. Its
  persistent text, mark or indicator must remain identifiable during that feedback.
- Focus identifies the keyboard target on selected, neutral and primary controls;
  it must not erase their other meaning or be mistaken for an error border.
- Busy reports ongoing work and blocks repeated activation. Keep the label and
  icon readable and the geometry stable, using progress to express activity.
  Explicitly disabled controls and disabled parent groups retain native dimming.
- Completion and failure follow supplied outcomes. Clearing Busy does not imply
  success; the host chooses the resulting label, actions and recovery path.
- Reduced motion keeps a visible state marker. It does not remove the distinction
  between ongoing work, a selected option and a completed operation.

Light, dark and black appearances preserve these meanings and relative emphasis;
they need not reuse identical colors or reverse every hover effect mechanically.
Check readable foreground/background pairs in idle, hover, pressed, selected and
busy states on the actual containing surface. A readable idle face does not
establish readable interaction states.

## Evaluate a real composition

The foundation gallery places a neutral in-place Review/Edit mode, a tinted Fast
toggle and a primary Apply action in one wrapping toolbar. They share the same
blue vocabulary while answering different questions: which mode, which option,
and what to do next. Change the mode and option, use pointer and keyboard input,
then compare the three appearances at desktop and narrow widths. The Apply receipt is a local
demo click, not a document write.

## Typography and control scale

The typography defaults are defined in [theme.go](../../ui/theme/theme.go) and
[typography.go](../../ui/theme/typography.go). Caption, body, section and title default to 12, 14, 18 and 28 DIP.
For continuous reading, use `tok.Typography.ReadingSize` (16 DIP by default).
Set `TypographyOptions.ReadingSize` to customize it, `TypographyOptions.BaseSize`
for the interface body size (clamped to `[BaseSizeMin, BaseSizeMax]`),
`TypographyOptions.MonoFont` for code and tabular monospace text (defaults to
`DefaultMonoFont`), and `TypographyOptions.ReadingFont` for continuous reading
prose.

| Text role | Size | Line-height multiplier | Purpose |
| --- | --- | --- | --- |
| UI title / section | 28 / 18, weight 600 | `LineHeightHeading` = 1.3 | Locate a task or a related content group |
| UI body / help | 14 | `LineHeightBody` = 1.6 | Explain controls and support scanning |
| Caption / metadata | 12 | `LineHeightCaption` = 1.5 | Source, version and supporting details |
| Reading body | 16 by default | `LineHeightReading` = 1.7 | Continuous Markdown prose |

The interface specimen uses 8 DIP between a heading and its related body, 4 DIP
between closely related body/help or metadata rows, and 16 DIP between groups.
This demonstrates grouping, rather than an equal gap after every text size.
Explicit line heights keep wrapped headings and longer help text legible on
narrow surfaces. Short title copy should remain meaningful when it wraps.

The reading specimen uses the same public `markdown.Reader` as the Markdown
gallery, with a reading surface up to 760 DIP wide and 20 DIP inner padding.
Pass `markdown.ReaderOptions{}` with a zero `BodySize` so the reader
follows `tok.Typography.ReadingSize` from the active theme scope automatically,
or set an explicit `BodySize` in DIPs to override it. The specimen includes a heading, paragraphs, a list and inline code. Markdown heading and block
spacing ratios follow its body size: at body 14, H1–H6 are 28/22/18/16/14/14; at
body 16 they are approximately 32/25.1/20.6/18.3/16/16. The last heading is muted.
See the [reading scale](markdown-reader.md#typography-and-code-appearance) for
paragraph, code and spacing values. Preserve that reading rhythm rather than
forcing it into the compact interface title scale.

Spacing tokens remain 4/6/12/24/32, control/panel radii 4/6 and glyphs 14/16/20.
Use `ui.Current().Theme().Space(n)` in a binding when a component should follow an adjusted spacing unit.
Shared control heights and glyph sizes come from `theme.ControlSize` (`button.Size` is an alias), spanning `ControlMini` (20 DIP) through `ControlLarge` (44 DIP).

Font family is the platform default (`ui.Theme.Font == ""`), including MyGo's
CJK fallback; code specimens use `monospace`.
Custom theme fonts, desktop text scaling and high contrast must be applied by
the consuming application. Button heights are fixed presets; at enlarged font
sizes choose larger controls or an appropriate height instead of clipping text.
The host manages application-wide typography preferences.

### Interface fonts

The gallery uses Geist for Latin text/digits and Noto Sans SC for Chinese by
default, without changing component sizes, weights or spacing. Native startup
registers the complete app-private fonts before its first window. The adopted
family survives light/dark/black appearance changes. Code and terminal fonts
retain explicit monospace settings. Consuming applications still own their font
registration and theme configuration; importing a component embeds no font.

`python3 scripts/publish-web.py` includes the licensed Web fonts automatically.
The host waits for normal/italic Geist and Noto's variable weights before
starting Wasm. A failed or timed-out load selects the system family before
layout; no partially loaded family is adopted. For diagnostics, `--font=system`
on native or `?font=system` on Web explicitly restores the platform family.

The [font asset record](../../licenses/interface-fonts/README.md) lists the bundled files, versions, licenses and checksums.

The gallery's **Foundations & Motion → Design Foundations** module now spans four pages (`DesignFoundation-01`..`04`). **Design Foundations** (`DesignFoundation-01`) documents and
demonstrates the full token contract: appearances & OLED surface hierarchy
(with live High Contrast toggling and click-to-copy neutral/boundary swatches),
semantic color roles & live WCAG text contrast, action emphasis, combined
states, a composed toolbar, grouped interface typography, actual Markdown
reading typography, visual spacing/radius/icon/capacity-rail rulers, and
interactive control sizes. Busy uses a static outline so this reading page stays
still.
The desktop layout keeps navigation beside the vertical scroll area. A wrapped action
row must have enough width for its longest individual label. Do not truncate an
important action or force a row of fixed controls into a narrow container.

Find `DesignFoundation-01` in **Foundations & Motion → Design Foundations**.

## One adopted appearance per window

`theme.AdoptOptions` takes a `ui.Reader[theme.AppearanceOptions]` and follows
native high contrast and reduced transparency. Pass a signal directly or
wrap derived options in `ui.NewMemo` at the start of the view.

```go
package example

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func View(mode *ui.Signal[theme.AppearanceMode]) {
	theme.AdoptOptions(ui.NewMemo(func() theme.AppearanceOptions {
		return theme.AppearanceOptions{Mode: mode.Get()}
	}))
	ui.Text("Workspace")
}
```

For a precomputed appearance, pass
`theme.NewAppearance(options)` or a signal holding it to `theme.AdoptAppearance`.
Use `theme.WithAppearance(appearance, build)` for a local preview; both
`AdoptAppearance` and `WithAppearance` merge live window `HighContrast` and
`ReduceTransparency` preferences into the resolved tokens without mutating the
source `*theme.Appearance`. Set `AppearanceOptions.HighContrastDiff: true` to
enable higher-contrast added, deleted, and modified diff colors independently of
`HighContrast`.
Floating components read the current scope. Light and dark panels support
`theme.PanelSolid` and `theme.PanelTranslucent`; OLED panels use opaque black.

Update the source signal when the host accepts a preference.
Unknown system appearance keeps the last adopted value. A font preview does not
assert platform installation or application-wide typography adoption.

Dropdown menus and selection popups use the shared floating neutral surface:
white in light mode and `#2a2a27` in dark mode, above the page/inset layers, with
a restrained shadow.

Display names do not change group or module identity.


## Semantic tokens, live introspection & style recipes

For all new components and application surfaces, resolve semantic colors from the
adopted appearance instead of hardcoding `s.Hex`/`s.RGB`/`s.RGBA` (with `s "github.com/egoist/mygo/style"`), non-empty
`s.Color{...}` literals, static `.Alpha` / `theme.ScaleAlpha`, or static
non-endpoint `theme.WithAlpha8` (`1`–`254`; endpoints `0`/`255` and runtime
dynamic alpha remain allowed) derivations:

- **Live token resolution** (`ui/theme/scope.go` and `ui/theme/tokens.go`):
  capture `tokens := theme.TokensOf()` at mount. Use `tokens.Get()` in bindings
  and `tokens.Peek()` in handlers. In custom paint callbacks resolve colors
  against `p.Theme()` with `theme.TokensPtrFor(p.Theme())`. A retained
  `*theme.Appearance` also exposes `app.Tokens()`. These tokens include
  243 reflection-verified color fields across
  `Surface` (strictly monotonic elevation in Light/Dark, `#000000` in OLED, plus
  `Well`, `WellHighlight`, `Card`, `ActivePill`, and `OverlayOpaque`), `Border`
  (including WCAG 1.4.11 >= 3:1 `Border.Control`, container frame states
  `Frame`/`FrameHover`/`FrameFocus`, strong-border-aware `Separator`/`Quiet`/`ControlInset`,
  and dark-only `TopHighlight`), `Text` (`Primary`..`Muted` all
  clearing AA >= 4.5:1, plus `Faint` as a quieter non-text >= 3:1 step for resting
  icons and low-weight chrome), `Disabled` (dedicated unavailable tokens), `Brand`, `Action`
  (including `PrimaryBorder`/`PrimaryBorderHover`/`PrimaryBorderPressed`, `InlineText`/`InlineHover`, and OLED-safe hover/press borders), `Status`
  (5 families × 10 roles), `Accent` (8 categorical families × 10 roles, plus
  `ToneFromSeed` and `AccentSeed` for custom and live-accent seeds), `Focus`
  (including `CompactWidth` for inset focus strokes on compact controls), `Selection` (decoupled `TextSurface` vs
  row `Surface`/`SurfaceHover`/`SurfacePressed`/`Border`/`Mark`/`Text`/`Track`,
  plus conditional `Outline`, AA-verified inline `MatchSurface`, and checked
  indicator pair `ControlFill`/`ControlInk`, where OLED pure black keeps neutral
  unselected resting surfaces at `#000000` and supplies neutral grayscale
  interactive fills (`Surface.Hover` `#242424`, `Surface.Pressed` `#3c3c3c`,
  `Selection.Surface` `#383838`, `Selection.SurfaceHover` `#464646`, and
  `Selection.SurfacePressed` `#525252`)),
  `Shadow` (5 elevation layers plus Light-only `LightSubtle`, zero-alpha on OLED with `s.Shadow(s.BoxShadow{})`),
  `Chart` (8 data series + AA >= 4.5:1 `Axis`), `Diff` (plus `DiffTokensFor`),
  and `Progress` (track, active peak, breathing trough, and completed arc).
- **Semantic tint** uses `theme.TintPercent` for 0–100% or `theme.TintAmount`
  for a 0–1 ratio. Both clamp out-of-range inputs and treat NaN as explicit 0%.
  Explicit 0% gives neutral monochrome. The zero value of `theme.Tint` uses
  the adopted appearance’s default tint. `Amount(defaultAmount)` clamps its argument to
  [0, 1] and treats NaN as zero. `DefaultTintPercent` and
  `DefaultTintAmount` express the default concentration as 40% and 0.4.
  `Tokens.TintTone` blends from `Status.Neutral` toward the supplied semantic
  tone in Oklab. In OLED, the resting `Surface` stays at `Surface.Base` while
  the other tone roles still follow the tint. `Tokens.TintColor` uses the same
  concentration to blend an individual foreground or icon color from a
  caller-supplied neutral color toward its base color.
- **Host surfaces** use their resolved backdrop to keep neutral text readable.
  A readable `Theme.Text` carries through to `Text.Primary`, and corrections
  apply to the returned tokens. Call `app.Tokens()` on a `*theme.Appearance` to resolve explicit appearance options. [Neutral text contrast and backdrop limits](../architecture/design-tokens.md#neutral-text-on-host-surfaces)
- **Live catalog & WCAG helpers** (`ui/theme/catalog.go`, `ui/theme/contrast.go`):
  `theme.Catalog(ui.Current().Theme())` in a binding, `tokens.Get().Catalog()` and `app.Catalog()` enumerate all
  243 color tokens across 13 color groups (`theme.ColorRoleCount()` reports 248 including the 5 non-empty elevation shadow specs). `Composite`, `ContrastRatio`,
  `ContrastInk`, `ContrastGrade`, `ContrastGradeFor`, and `FormatHex` are verified
  by an independent WCAG matrix across all 12 appearance combinations in
  `tests/theme/tokens_test.go`.
- **Named text styles & extended scales** (`ui/theme/typography.go`, `ui/theme/scale.go`):
  apply a role using `el.Style(theme.TextRoleStyle(theme.TextHeading))`, and use the 9-step
  spacing (`SpaceHairline`..`SpacePage`), 6-step radius (`tok.Radius.Micro`..`RadiusPill`)
  plus strict concentric `NestedRadius(outer, inset)`, 5-step control height
  (`ControlHeightMini`..`ControlHeightLarge`) and `theme.ControlSize`, 5-step elevation shadow ladder,
  2-step border width, and 7-step motion duration (`DurationInstant`, `DurationPress`,
  `DurationFast`, `DurationNormal`, `DurationSlow`, `DurationSpring`, `DurationRelease`)
  constants.
- **Window zoom & reading layout helpers** (`ui/theme/layout.go`):
  `theme.ZoomLevels()` returns the five canonical zoom stops (`{0.85, 1.0, 1.10, 1.25, 1.50}`),
  and `theme.StepZoom(current, dir)` steps up (`dir > 0`), down (`dir < 0`), or
  snaps to the nearest stop (`dir == 0`) while guarding non-finite or out-of-range
  values cleanly. Conversation layouts align reading columns using
  `ReadingWidthRegular` (680), `ReadingWidthWide` (960), `ReadingSafePaddingX`
  (24), `UserBubbleRegularMaxWidth` (640), and `UserBubbleWideMaxWidth` (760).
- **Shared surface & state recipes** (`ui/theme/recipes.go`, `ui/theme/recipes_compiled.go`):
  use `theme.Style` to bind `PanelStyle`, `InsetStyle`, `ControlStyle` and
  `FloatingStyle`, or return precompiled `tok.Recipes.*` bundles including
  `Recipes.Dialog`, `Recipes.FloatingOpaque`, and `Recipes.QuietInteractive`. `Tokens.FieldSurface()` provides the resting face for editable outlined inputs (white in Light, `Surface.Inset` in Dark, `Surface.Canvas` in OLED), while `Surface.Inset` and `InsetStyle` remain for recessed wells, tracks, and code cavities; `ControlStyle` does not observe read-only state, so read-only or non-editable boxes should use `InsetStyle` or override the background with `Surface.Inset`. For translucent panels, bind
  `FloatingMaterial` through `el.MaterialFunc` alongside `FloatingStyle`. OLED uses opaque black without
  shadows. `FloatingFillFor`, `FloatingElevationStyle` and `FloatingMaterialFor`
  support caller-owned corners and borders. Use `(*Tokens).InlineWash(tone)` for
  borderless inline span washes that remain legible on OLED. Use
  `theme.BindCompactControl(el, tokens, framed, active)` to apply the compact
  control recipe and automatically coordinate the native focus ring across
  appearances, or `(*Tokens).CompactControlStyle(framed, active)` when you only
  need the style attribute. Use `ToneSurfaceStyle`,
  `ToneInteractiveStyle`, `InteractiveStyle` and `DisabledStyle` for state
  styling. `ConfigureFocusRing` sets the native ring. For custom painting,
  `PaintFocusRing` accepts a radius and `PaintSelectionMark` draws the leading
  indicator independently of focus.
- **Design Foundations suite**:
  - `DesignFoundation-01` — Design Foundations (appearances & OLED contract, neutral swatches, emphasis, states, composed toolbar, interface & Markdown reading typography, core geometry).
  - `DesignFoundation-02` — Semantic Color System (three-appearance live comparison, five 10-role status families & eight 10-role categorical accent families with `Surface.Base` WCAG readouts, cached 13-group filterable live token catalog with High Contrast & High Contrast Diff toggles, click-to-copy with failure receipts, and `ContrastGradeFor` badges, plus 8-series chart palette).
  - `DesignFoundation-03` — Typography & Scales (11-step named `TextStyle` ramp with live `TextMono` sample, full 9-step spacing, 6-step radius & border-aware concentric `NestedRadius` rulers, 5-step elevation shadow ladder, cross-control height alignment bench at 28/36/44 DIP, responsive 7-step motion duration scale).
  - `DesignFoundation-04` — States & Governance (variant × state matrix, deterministic 9-state interactive row matrix, Focus & Invalid rings on controls using `ControlStyle`, shared surface & state recipes, and the 4-point `go/types` Semantic Token Ratchet contract).
