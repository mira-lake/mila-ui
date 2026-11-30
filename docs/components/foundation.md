# Design foundations

Canonical design standard & governance contract: [Mila UI Visual & Semantic Design System Standard](../architecture/design-tokens.md).

Call `c.SetTheme(theme.Theme(dark))` before building a window. The returned theme
is independent and can be adjusted by the caller. Resolve system-following from the host’s actual system observation before
overriding the window theme; an already overridden `c.Theme().Dark` is not a
new observation of the operating system.

Example imports for this page:

```go
import (
    "github.com/mira-lake/mila-ui/ui/button"
    "github.com/mira-lake/mila-ui/ui/icons"
    "github.com/mira-lake/mila-ui/ui/markdown"
    "github.com/mira-lake/mila-ui/ui/theme"
)
```

For an explicit three-mode setting, build a window appearance with
`theme.NewAppearance(theme.AppearanceOptions{Mode: mode})`. Apply its
`Theme` through `c.SetTheme` and share the appearance with consumers that take
an overlay or editor configuration. `theme.PaletteFor(c.Theme())` provides
supplemental neutral and brand roles for the adopted window.

`AppearanceBlack` targets OLED displays and uses opaque `#000000` for the
window and neutral unselected resting surfaces—ordinary controls, cards, inset
editors and floating panels—never layered dark-gray elevation fills. For
components that adopt the `Selection.Surface` token ladder, persistent row/item
selection tokens step through restrained charcoal (`Selection.Surface` `#202020`,
`Selection.SurfaceHover` `#2c2c2c`, `Selection.SurfacePressed` `#383838`)
alongside `Selection.Border` and `Selection.Mark`, while neutral unselected
resting surfaces (and outline-only patterns such as connected sidebars) remain
`#000000`. Group
content with spacing, draw a thin neutral line
(`Border.Base` / `Border.Floating`) where a boundary matters, and use a brighter
line (`Focus`) for keyboard focus. A check, underline, outline or leading bar
identifies the current choice while another item has focus. Reserve colored
fills for primary actions such as Send or Apply, destructive actions, and
Working indicators; keep ordinary buttons black with neutral strokes. Keep
color that carries content, including images, syntax tokens and change marks,
local to that content. Native tooltips and toasts use light text on black
(`Inverse` / `InverseText`), including when high contrast is enabled.

The Gallery toolbar offers three [appearance segments](segmented.md) with
full labels on wide windows and icons with the same names in tooltips on
compact windows. Click a segment, or Tab to the current choice and use the
arrow keys to switch immediately. [Appearance Cards](radio-cards.md#appearance-composition)
shares the current window selection, which persists as you navigate. Each
launch starts with the dark appearance, or light
when the existing `-light` option is supplied. The host owns any saved
preference or system-following behavior.

The theme maps to native MyGo roles: warm background/surface and their hover and
pressed values; subtle borders; primary text and metadata; blue interaction,
selection and keyboard focus; danger/success/warning. `theme.Colors(dark)` adds
clay `Brand`, `Secondary`, `Tertiary`, `Muted` and `Inset` roles, plus
`DestructiveFill` / `OnDestructive` for legible filled destructive highlights. Brand is not a
second primary-button accent. No logo or external artwork is included.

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

Shared constants live in [theme.go](../../ui/theme/theme.go) and
[typography.go](../../ui/theme/typography.go). The compact interface scale is
caption/body/section/title 12/14/18/28; `FontReading` adds a 16 DIP continuous-reading
body. These are roles in one system, not a requirement to give every surface the
same font size.

| Text role | Size | Line-height multiplier | Purpose |
| --- | --- | --- | --- |
| UI title / section | 28 / 18, weight 600 | `LineHeightHeading` = 1.3 | Locate a task or a related content group |
| UI body / help | 14 | `LineHeightBody` = 1.6 | Explain controls and support scanning |
| Caption / metadata | 12 | `LineHeightCaption` = 1.5 | Source, version and supporting details |
| Reading body | 16 in long-reading examples; compact default 14 | `LineHeightReading` = 1.7 | Continuous Markdown prose |

The interface specimen uses 8 DIP between a heading and its related body, 4 DIP
between closely related body/help or metadata rows, and 16 DIP between groups.
This demonstrates grouping, rather than an equal gap after every text size.
Explicit line heights keep wrapped headings and longer help text legible on
narrow surfaces. Short title copy should remain meaningful when it wraps.

The reading specimen renders the **same public MarkdownReader** as the Markdown
gallery, with `BodySize: theme.FontReading`, a reading surface up to 760 DIP and
20 DIP inner padding. It includes a real heading, paragraphs, list and inline
code; it is not a separate imitation made from labels. Markdown heading and block
spacing ratios follow its body size: at body 14, H1–H6 are 28/22/18/16/14/14; at
body 16 they are approximately 32/25.1/20.6/18.3/16/16. The last heading is muted.
See the [reading scale](markdown-reader.md#typography-and-code-appearance) for
paragraph, code and spacing values. Preserve that reading rhythm rather than
forcing it into the compact interface title scale.

Spacing tokens remain 4/6/12/24/32, control/panel radii 4/6 and glyphs 14/16/20.
Use `c.Theme().Space(n)` when a component should follow an adjusted spacing unit.
Heights and glyph sizes for buttons come from `button.Size`.

Font family is the platform default (`ui.Theme.Font == ""`), including MyGo's
CJK fallback; code specimens use `monospace`.
Custom theme fonts, desktop text scaling and high contrast must be applied by
the consuming application. Button heights are fixed presets; at enlarged font
sizes choose larger controls or an appropriate height instead of clipping text.
This batch does not implement an application-wide typography preferences system.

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

The gallery's **Visual Standards → Design Foundations** module now spans four pages (`DesignFoundation-01`..`04`). **Design Foundations** (`DesignFoundation-01`) documents and
demonstrates the full token contract: appearances & OLED surface hierarchy
(with live High Contrast toggling and click-to-copy neutral/boundary swatches),
semantic color roles & live WCAG text contrast, action emphasis, combined
states, a composed toolbar, grouped interface typography, actual Markdown
reading typography, visual spacing/radius/icon/capacity-rail rulers, and
interactive control sizes. Busy uses a static outline so this reading page stays
still.
The 390 DIP layout stacks navigation above a vertical
scroll area; the desktop layout keeps navigation beside it. A wrapped action
row must have enough width for its longest individual label. Do not truncate an
important action or force a row of fixed controls into a narrow container.

Find `DesignFoundation-01` (`foundation`, page 0) in **Visual Standards → Design Foundations**.

## One adopted appearance per window

`NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true,
OverlayOpacity: .75, HighContrastDiff: true})` derives the UI, overlay face and
native editor themes from the same source in `ui/theme/theme.go`. Modes are resolved
light/dark/black; system-following and preference persistence belong to the host.
Construct once on actual adoption and call `c.SetTheme(appearance.Theme)`.
Pass that same appearance to `surface.Popover`, `surface.StylePopover`,
`menu.StyleMenuPanel`, `picker.SearchOptions.Appearance`, `menu.ActionMenuOptions.Appearance` and
`surface.Options.Appearance` as applicable.
Defaults retain the existing light/dark appearance. Opacity changes only the
supplied overlay background, keeping child text opaque. Translucent Mila surfaces
use the same official glass.Blur backdrop material so underlying labels do not
collide with foreground text; it has software and GPU renderer implementations. A host must pass the
appearance into its composed surfaces; there is no process-global registry or
automatic override of upstream high-level `ui.Select` menus. Native primitives
with their own faces remain governed by their public styling APIs.

Adopt a new appearance when the host accepts its corresponding preference.
Unknown system appearance keeps the last adopted value. A font preview does not
assert platform installation or application-wide typography adoption.

Dropdown menus and selection popups use the shared floating neutral surface:
white in light mode and `#2a2a27` in dark mode, above the page/inset layers, with
a restrained shadow. `NewAppearance` derives its default overlay face from that
same role; explicit overlay opacity still applies to the supplied material.

The control group is Basic Controls, distinct from the Design Foundations reference. Display names do not change group or module identity.


## Semantic tokens, live introspection & style recipes

For all new components and application surfaces, resolve semantic colors from the
adopted appearance instead of hardcoding `ui.Hex`/`ui.RGB`/`ui.RGBA`, non-empty
`ui.Color{...}` literals, or static `.Alpha` / `theme.ScaleAlpha` derivations:

- **Zero-alloc live token resolution** (`ui/theme/tokens.go`): call
  `theme.TokensForAppearance(appearance)` or `theme.TokensFor(c.Theme())` to obtain
  223 reflection-verified color fields across
  `Surface` (strictly monotonic elevation in Light/Dark, `#000000` in OLED), `Border`
  (including WCAG 1.4.11 >= 3:1 `Border.Control`), `Text` (`Primary`..`Muted` all
  clearing AA >= 4.5:1), `Disabled` (dedicated unavailable tokens), `Brand`, `Action`
  (including `InlineText`/`InlineHover` and OLED-safe hover/press borders), `Status`
  (5 families × 10 roles), `Accent` (8 categorical families × 10 roles, plus
  `ToneFromSeed` for custom seeds), `Focus`, `Selection` (decoupled `TextSurface` vs
  row `Surface`/`SurfaceHover`/`SurfacePressed`/`Border`/`Mark`/`Text`/`Track`,
  where OLED pure black keeps neutral unselected resting surfaces at `#000000`
  and supplies charcoal `#202020`/`#2c2c2c`/`#383838` token values for components
  that paint `Selection.Surface`/`SurfaceHover`/`SurfacePressed`, while
  outline-only patterns such as connected sidebars stay on `#000000` with borders),
  `Shadow` (5 elevation layers, zero-alpha on OLED with explicit `el.NoShadow()`),
  `Chart` (8 data series + AA >= 4.5:1 `Axis`), `Diff` (plus `DiffTokensFor`),
  and `Progress` (track, active peak, breathing trough, and completed arc).
- **Semantic tint** uses `theme.TintPercent` for 0–100% or `theme.TintAmount`
  for a 0–1 ratio. Both clamp out-of-range inputs and treat NaN as explicit 0%.
  Explicit 0% gives neutral monochrome. The zero value of `theme.Tint` uses
  the component's default. `Amount(defaultAmount)` clamps that default to
  [0, 1] and treats NaN as zero. `DefaultTagTintPercent` and
  `DefaultTagTintAmount` express the shared tag default as 40% and 0.4.
  `Tokens.TintTone` blends from `Status.Neutral` toward the supplied semantic
  tone in Oklab. In OLED, the resting `Surface` stays at `Surface.Base` while
  the other tone roles still follow the tint. `Tokens.TintColor` uses the same
  concentration to blend an individual foreground or icon color from a
  caller-supplied neutral color toward its base color.
- **Host surfaces** use their resolved backdrop to keep neutral text readable.
  A readable `Theme.Text` carries through to `Text.Primary`, and corrections
  apply to the returned tokens. For a per-window appearance, pass it to
  `TokensForAppearance` to retain its explicit options. `TokensForOptions(opts)`
  is a convenience for callers that need to construct and resolve an appearance
  together. [Neutral text contrast and backdrop limits](../architecture/design-tokens.md#neutral-text-on-host-surfaces)
- **Live catalog & WCAG helpers** (`ui/theme/catalog.go`, `ui/theme/contrast.go`):
  `theme.Catalog(c.Theme())` and `theme.CatalogForAppearance(appearance)` enumerate all
  223 color tokens across 13 color groups. `Composite`, `ContrastRatio`,
  `ContrastInk`, `ContrastGrade`, `ContrastGradeFor`, and `FormatHex` are verified
  by an independent WCAG matrix across all 12 appearance combinations in
  `tests/theme/tokens_test.go`.
- **Named text styles & extended scales** (`ui/theme/typography.go`, `ui/theme/scale.go`):
  apply the 11 read-only presets (`theme.TypeDisplay` through `theme.TypeMono`,
  including `TypeHeading` at 20 DIP) with `.Apply(ui.Text(c, ...))`, and use the 9-step
  spacing (`SpaceHairline`..`SpacePage`), 6-step radius (`RadiusMicro`..`RadiusPill`)
  plus strict concentric `NestedRadius(outer, inset)`, 4-step control height
  (`ControlHeightCompact`..`ControlHeightLarge`), 5-step elevation shadow ladder,
  2-step border width, and 7-step motion duration (`DurationInstant`, `DurationPress`,
  `DurationFast`, `DurationNormal`, `DurationSlow`, `DurationSpring`, `DurationRelease`)
  constants.
- **Shared surface & state recipes** (`ui/theme/recipes.go`): `ApplyPanel`,
  `ApplyInset`, `ApplyControl`, `ApplyFloating` (opaque `#000000` + `NoShadow()` on
  OLED; `ReduceTransparency`-aware frosted blur in translucent Light/Dark),
  `ApplyFloatingMaterial` (floating fill and shadow with caller-owned corners and border),
  `ApplyToneSurface`, `ApplyToneInteractive`, `ConfigureFocusRing`, `ApplyFocusRing`
  (`DrawOver` outer ring that preserves borders and selection marks),
  `Tokens.ApplyFocusRingRadius` (outer ring around custom corners),
  `Tokens.PaintFocusRing` (the same ring in a custom draw callback),
  `ApplyInteractive` (`Draw` leading `Selection.Mark` bar + 6 distinct states), and
  `ApplyDisabled`.
- **Gallery Visual Standards suite**:
  - `DesignFoundation-01` — Design Foundations (appearances & OLED contract, neutral swatches, emphasis, states, composed toolbar, interface & Markdown reading typography, core geometry).
  - `DesignFoundation-02` — Semantic Color System (three-appearance live comparison, five 10-role status families & eight 10-role categorical accent families with `Surface.Base` WCAG readouts, cached 13-group filterable live token catalog with High Contrast & High Contrast Diff toggles, click-to-copy with failure receipts, and `ContrastGradeFor` badges, plus 8-series chart palette).
  - `DesignFoundation-03` — Typography & Scales (11-step named `TextStyle` ramp with live `TypeMono` sample, full 9-step spacing, 6-step radius & border-aware concentric `NestedRadius` rulers, 5-step elevation shadow ladder, cross-control height alignment bench at 28/36/44 DIP, responsive 7-step motion duration scale).
  - `DesignFoundation-04` — States & Governance (variant × state matrix, deterministic 9-state interactive row matrix, Focus & Invalid rings on `ApplyControl`, shared surface & state recipes, and the 4-point `go/types` Semantic Token Ratchet contract).
