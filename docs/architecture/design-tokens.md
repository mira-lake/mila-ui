# Mila UI Visual & Semantic Design System Standard

Usage guide & gallery overview: [Design foundations](../components/foundation.md) (`DesignFoundation-01`..`04`).

This document defines the canonical visual and semantic design standard for `github.com/mira-lake/mila-ui/ui/*`. It establishes a single shared vocabulary for color semantics, contrast verification, elevation shadows, disabled states, categorical accent families, typography, spacing, concentric corner radii, control heights, motion timing, and surface recipes across all appearances, backed by automated WCAG 2.1 gates and a `go/types`-enforced **Semantic Token Ratchet**.

---

## 1. Three First-Class Appearances

Every semantic token in `ui/theme` is resolved live for three distinct visual philosophies rather than inverted mechanically:

| Appearance | Option | Canvas | Hierarchy Mechanism |
| --- | --- | --- | --- |
| **Moon Light** (`月之亮面`) | `theme.AppearanceLight` | `#f7f6f2` warm stone | Strictly monotonic surface stepping toward the viewer (`Inset #eeece6` ≤ `Base #eeede8` < `Subtle #f3f2ed` < `Canvas #f7f6f2` < `Raised #fcfbf9` < `Overlay #ffffff`) with subtle hairline borders and soft elevation shadows. |
| **Moon Dark** (`月之暗面`) | `theme.AppearanceDark` | `#1e1e1c` moonlit charcoal | Strictly monotonic upward surface stepping (`Inset #191918` < `Canvas #1e1e1c` < `Subtle #232320` < `Base #272725` < `Raised #2a2a27` ≤ `Overlay #2a2a27`) with grounded dark shadows and crisp separation. |
| **OLED Pure Black** (`OLED 纯黑`) | `theme.AppearanceBlack` | `#000000` true black | **Zero gray fills and zero shadows** on resting windows, panels, inputs, ordinary buttons, and floating overlays (with either `theme.PanelSolid` or `theme.PanelTranslucent`). Interactive states step through a neutral grayscale ladder without extra hover/press borders: `Surface.Hover` (`#242424`), `Surface.Pressed` (`#3c3c3c`), `Selection.Surface` (`#383838`), `Selection.SurfaceHover` (`#464646`), and `Selection.SurfacePressed` (`#525252`). Spacing, quiet resting borders, keyboard focus rings, and leading selection marks distinguish structure and focus. |

Two orthogonal modifiers compose cleanly onto all three appearances (12 tested combinations total):

- **`HighContrast: true`**: read explicitly from `Appearance.Options.HighContrast` (never guessed from `FocusRingWidth`), elevating text contrast, border clarity, disabled-control legibility, tone border alphas, and focus-ring stroke (`Focus.Width = 3`) while preserving each appearance's surface philosophy (OLED stays `#000000` with `#ffffff` focus rings and zero shadows).
- **`HighContrastDiff: true`**: elevates diff foreground contrast while keeping semantic green/red/blue hues (`#125a2b / #92232f / #064c8e` on Moon Light; `#8ee6a1 / #ffaaaa / #a5cfff` on Moon Dark and OLED Pure Black), paired with explicit `+/-` markers so change meaning never relies on hue alone.

---

## 2. Semantic Token Taxonomy (`ui/theme`)

Component styling resolves with **zero heap allocations** through [`TokensOf`](../../ui/theme/scope.go) when a window has an adopted `*theme.Appearance` or [`TokensFor`](../../ui/theme/tokens.go) when it has a `*ui.Theme`. To resolve standalone options, use `theme.NewAppearance(options).Tokens()`.

```go
tok := app.Tokens()
```

Both live resolvers use the window's current theme fields. `TokensOf` reads High Contrast from the adopted options. Host changes to `Accent` supply the primary action seed, and changes to `Danger`, `Success`, and `Warning` supply status seeds. `tok.AccentSeed()` exposes that raw theme accent color before solid-action contrast fitting (falling back to `Action.Primary` for manually constructed `Tokens`), and `tok.ToneFromSeed(seed)` derives its contrast pairs using the standard backdrops for the selected appearance.

The `theme.Tokens` structure organizes **243 reflection-verified color fields** plus shadows and focus geometry into 14 semantic families (`theme.ColorRoleCount()` reports 248 including the 5 non-empty elevation shadow specs):

| Family | Struct | Key Roles |
| --- | --- | --- |
| **Surface** | `SurfaceTokens` | `Canvas`, `Subtle`, `Base`, `Inset`, `Raised`, `Hover`, `Pressed`, `Overlay`, `Scrim`, `ScrimSubtle` (anchored overlays), `Inverse`, `Well`, `WellHighlight`, `Card`, `ActivePill`, `OverlayOpaque` |
| **Border** | `BorderTokens` | `Hairline`, `Subtle`, `Base`, **`Control`** (WCAG 1.4.11 >= 3:1 input/control boundary), `Strong`, `Floating` (>= 3:1 on Canvas and Base in High Contrast), `Frame`, `FrameHover`, `FrameFocus`, `Separator`, `Quiet`, `ControlInset`, `TopHighlight` |
| **Text** | `TextTokens` | `Primary`, `Secondary`, `Tertiary`, `Muted` (AA >= 4.5:1 on the resolved neutral resting surfaces, subject to the bounds below), `Faint` (WCAG 1.4.11 non-text >= 3:1 for quiet resting icons and low-weight chrome), `OnAccent`, `OnInverse`, `OnDestructive` |
| **Disabled** | `DisabledTokens` | `Text`, `Icon`, `Surface`, `Border` (dedicated unavailable state; replaces ad-hoc `Text.Alpha(0.38)` and stays distinct from readable `Text.Muted`) |
| **Brand** | `BrandTokens` | `Primary`, `Surface`, `Border`, `Text` (restrained clay identity; shares the clay palette with `Accent.Brand` while staying distinct from primary action emphasis) |
| **Action** | `ActionTokens` | Primary (`Primary`, `PrimaryHover`, `PrimaryPressed`, `PrimaryBorder`, `PrimaryBorderHover`, `PrimaryBorderPressed`, `OnPrimary`), Inline (`InlineText`, `InlineHover`), Secondary (`Secondary`, `SecondaryHover`, `SecondaryPressed`, `SecondaryBorder`, `SecondaryBorderHover`, `SecondaryBorderPressed`, `OnSecondary`), Ghost (`GhostHover`, `GhostPressed`, `GhostBorderHover`, `GhostBorderPressed`, `OnGhost`), Danger (`DangerSurface`, `DangerSurfaceHover`, `DangerSurfacePressed`, `DangerBorder`, `DangerText`, `DangerFill`, `OnDangerFill`) |
| **Status** | `StatusTokens` | Five coordinated **10-role** `Tone` families (`Neutral`, `Info`, `Success`, `Warning`, `Danger`), each exposing quiet (`Text`, `Mark`, `Surface`, `SurfaceHover`, `SurfacePressed`, `Border`) and solid (`Fill`, `FillHover`, `FillPressed`, `OnFill`) states |
| **Accent** | `AccentTokens` | Eight non-status categorical/role **10-role** `Tone` families (`Brand`, `Blue`, `Indigo`, `Purple`, `Teal`, `Green`, `Amber`, `Rose`); custom content seeds use `tok.ToneFromSeed(seed)` |
| **Focus** | `FocusTokens` | `Ring`, `Halo`, `InvalidRing`, `InvalidHalo`, `Width`, `Offset`, `CompactWidth` |
| **Selection** | `SelectionTokens` | Decoupled inline text highlight (`TextSurface`, `MatchSurface`) vs persistent row/item selection (`Surface`, `SurfaceHover`, `SurfacePressed`, `Border`, `Mark`, `Text`, `Track`, `Outline`, `ControlFill`, `ControlInk`) |
| **Shadow** | `ShadowTokens` | Five elevation `ShadowSpec` layers (`None`, `Subtle`, `Card`, `Floating`, `Modal`) plus Light-only `LightSubtle` (zero in Dark and OLED Pure Black) applied via `el.Style(spec.Attr())` — zero-alpha specs emit `s.Shadow(s.BoxShadow{})` to clear stale shadows, and all shadows collapse to zero alpha on OLED Pure Black |
| **Chart** | `ChartTokens` | `Axis` (AA >= 4.5:1 tick labels), `Grid`, `Cursor`, `Baseline`, `Live`, `Threshold`, `Series [8]ui.Color` |
| **Diff** | `DiffTokens` | `AddedText`, `AddedSurface`, `DeletedText`, `DeletedSurface`, `ModifiedText`, `ModifiedSurface` (partial custom `*editor.Theme` supported via `theme.DiffTokensFor`) |
| **Progress** | `ProgressTokens` | Monochrome neutral `Track`, `Active`, `ActiveDim` (contrast-verified breathing trough), and `Complete` tones for progress rings, rails, and hold indicators |

The zero value of `theme.Tint` uses the caller’s default concentration. Use `theme.TintPercent` for percentages (0–100) or `theme.TintAmount` for ratios (0–1). Both constructors select neutral monochrome at explicit zero. `Tokens.TintTone` scales a semantic tone from neutral and keeps its resting surface pure black on OLED. `Tokens.TintColor` blends a foreground or icon from the supplied neutral color toward its base color.

Use `Surface.ScrimSubtle` for anchored floating panels and inline rename flows
where the backdrop should leave the trigger visible. Across all appearances, `Progress.Active`, `Progress.ActiveDim`, and
`Progress.Complete` maintain strict prominence (`Active > ActiveDim > Complete >= 3:1`)
against Canvas, Base, Inset, and Raised. High Contrast lifts `Progress.Track` to
at least 2:1 against Canvas, Base, and Inset and keeps all three active/complete
tones at least 3:1 against the track.

### Neutral text on host surfaces

The four neutral text levels target 4.5:1 against the resolved Canvas, Base,
Inset, Subtle, Raised, and Overlay. Tertiary also covers Hover and Pressed.
Chart.Axis inherits Tertiary. OnSecondary, OnGhost, OnInverse, Status.Neutral.Text,
and Selection.Text are checked against their own faces and states. Neutral status
and row selection washes are checked over Canvas, Base, and Inset.

The resolver keeps readable host `Theme.Text` in `Text.Primary`. When more
contrast is needed, it first tries the original RGB at full opacity, then moves
the ink toward black or white. Supporting text levels move together when the
appearance's polarity can satisfy their backgrounds. Corrections apply to the
returned tokens. Standard Light, Dark, and OLED resolve to their original colors.

Checks use 8-bit sRGB. Translucent surfaces use source-over on the known canvas,
and washes use their resolved backing surfaces. A translucent canvas leaves its
external backdrop unknown, so correction covers the opaque surfaces that can
still be resolved. The host is responsible for custom rendering, placement over a
different backing color, and ink used directly by MyGo controls.

A shared ink can reach 4.5:1 only if its luminance falls outside every
backdrop's low-contrast range. For backdrop luminance `L`, the ink needs
`l <= (L + .05) / 4.5 - .05` or `l >= 4.5 * (L + .05) - .05`.
For example, black and white together permit a narrow range of intermediate gray.
Adding `#777777` makes those three surfaces incompatible with one AA ink. If
neither black nor white works across all faces, the resolver chooses an 8-bit gray
that meets the floor, or the gray with the highest worst-case contrast when none
does. Use a coherent group of host surfaces to keep shared inks readable.

### Live Introspection (`Catalog`)

[`theme.Catalog`](../../ui/theme/catalog.go) and [`theme.Appearance.Catalog`](../../ui/theme/catalog.go) enumerate all **243** semantic color tokens across 13 color groups with their Go expression, resolved `ui.Color`, comparison backdrop (`Against` / `AgainstName`), stroke flag (`IsStroke`), and WCAG requirement (`ContrastKind`). Reflection tests guarantee zero drift between `Tokens` fields and `Catalog`.

---

## 3. Automated WCAG 2.1, Pixel & Structural Gates

Contrast utilities live in [contrast.go](../../ui/theme/contrast.go):

- Thresholds: `ContrastNormalText = 4.5`, `ContrastLargeText = 3.0`, `ContrastNonText = 3.0`, `ContrastAAA = 7.0`.
- Helpers: `Composite(fg, bg)`, `ContrastRatio(fg, bg)`, `ContrastInk(bg, lightInk, darkInk)`, `ContrastGrade(ratio)`, `ContrastGradeFor(ratio, kind)`, `FormatHex(col)`.

Automated tests in [`tests/theme/tokens_test.go`](../../tests/theme/tokens_test.go) verify every contract:

- **`TestCatalogCoversEveryTokensColorField`**: recursively reflects `theme.Tokens` (excluding `Shadow`) and fails if even one `ui.Color` field is missing from `theme.Catalog`.
- **`TestIndependentWCAGMatrixAcrossAllAppearances`**: enforces a test-owned WCAG 2.1 matrix (independent of production `Catalog.Contrast`) across all **12 combinations** (`Light / Dark / Black × HighContrast × HighContrastDiff`) over `Canvas`, `Base`, `Inset`, `Hover`, `Pressed`, and solid fills — including all 13 `Tone` families across quiet rest/hover/pressed and solid rest/hover/pressed, `Border.Control`, `Selection.Border`, `Chart.Axis`, `Action.DangerText/DangerSurfacePressed`, and `Diff`.
- **`TestOLEDFloatingOpaqueAndStripsStaleShadow`**: renders real pixels via MyGo Tester to prove OLED `ApplyFloating` stays exact `#000000` over bright white backdrops even with `PanelMaterial: theme.PanelTranslucent`, strips pre-attached red shadows, and honors `ReduceTransparency` in Light/Dark.
- **`TestInteractiveAndFocusRingCoexistence`**: verifies in rendered pixels across all 3 appearances that Focused-only, Selected-only, Focused+Selected, Selected+Hovered, and Selected+Pressed all differ, and that changing `Focus.Offset` visibly moves the outer ring.
- **V3.1 theme regressions** cover subtle scrim opacity, progress and floating-border contrast independently of the catalog, floating material with caller-owned border and corners, and exact custom focus-ring geometry and halo behavior.
- **`TestTokensForZeroAlloc`**, **`TestCustomNeutralInkZeroAlloc`**, and **`TestTokensForDoesNotGuessHighContrastFromFocusRingWidth`** cover allocation-free window resolution and High Contrast provenance.
- **`TestNeutralInkFollowsLiveBackdrops`** covers host-modified light and dark surfaces, alpha compositing, the derived chart axis, and role-specific states. Additional neutral-ink cases cover readable host ink, preset preservation, mixed polarity, and an unknown backdrop under a translucent canvas.
- **`TestSurfaceElevationMonotonicity`**, **`TestTokensOLEDBlackSurfaceContract`**, **`TestShadowAndDisabledContracts`**, **`TestNestedRadiusConcentricFormula`**, **`TestTypographyPresetsTable`**, **`TestTokensFollowLiveThemeOverrides`**, and **`TestDiffTokensForPartialCustomEditorTheme`**.

---

## 4. Typography, Geometry, Control Height, Shadows & Motion Scales

### Named Text Styles ([typography.go](../../ui/theme/typography.go))

Use `tok.Typography.Style(role)` to inspect a resolved style or `tok.Typography.Apply(el, role)` to apply it.

| Role | Size (DIP) | Weight | Line Height | Font | Use |
| --- | --- | --- | --- | --- | --- |
| `TextDisplay` | `32` | `600` | `1.2` (`LineHeightDisplay`) | UI | KPI figures and hero numbers |
| `TextTitle` | `28` | `600` | `1.3` (`LineHeightHeading`) | UI | Page titles |
| `TextHeading` | `20` | `600` | `1.3` (`LineHeightHeading`) | UI | Settings and prominent subsection headings |
| `TextSection` | `18` | `600` | `1.3` (`LineHeightHeading`) | UI | Section and panel headings |
| `TextSubheading` | `16` | `600` | `1.4` (`LineHeightCompact`) | UI | Card titles, drawer headers |
| `TextReading` | `16` | `400` | `1.7` (`LineHeightReading`) | UI | Continuous prose / Markdown |
| `TextBody` | `14` | `400` | `1.6` (`LineHeightBody`) | UI | Default interface prose |
| `TextLabel` | `13` | `500` | `1.5` (`LineHeightCaption`) | UI | Field labels, tabs, compact controls |
| `TextCaption` | `12` | `400` | `1.5` (`LineHeightCaption`) | UI | Metadata, timestamps, helper text |
| `TextCode` | `12` | `400` | `1.4` (`LineHeightCompact`) | `monospace` | Inline code, paths, shortcuts |
| `TextMono` | `11` | `400` | `1.4` (`LineHeightCompact`) | `monospace` | Dense badges, hex readouts, tabular telemetry |

### Spacing, Radii, Concentric Corners, Control Heights, Shadows & Motion ([scale.go](../../ui/theme/scale.go))

- **Spacing (9 steps)**: `SpaceHairline = 2`, `SpaceMicro = 4`, `SpaceInline = 6`, `SpaceTight = 8`, `SpaceControl = 12`, `SpaceGroup = 16`, `SpacePanel = 20`, `SpaceSection = 24`, `SpacePage = 32`.
- **Corner Radii (6 steps + Strict Concentric Helper)**: `tok.Radius.Micro = 2`, `tok.Radius.Small = 3`, `tok.Radius.Control = 4` (`Theme.Radius = 4`), `tok.Radius.Card = 5`, `tok.Radius.Panel = 6`, `RadiusPill = 999` (shared uniformly across Moon Light, Moon Dark, and OLED Pure Black). `theme.NestedRadius(outer, inset)` computes strict concentric `max(0, outer - inset)` (preserving `RadiusPill`, returning `0` for non-finite inputs or when `outer <= inset`). Include the outer border width in `inset` (`padding + BorderWidthBase`) when the container is bordered.
- **Control Heights (5 steps)** and shared `theme.ControlSize` (`Height()` / `IconSize()`): buttons, inputs, and toolbar items share these exact heights; framed controls like `segmented` use them for inner items while adding outer track padding.

  | `theme.ControlSize` | Height constant (DIP) | `IconSize()` (DIP) | Role |
  | --- | --- | --- | --- |
  | `ControlMini` | `ControlHeightMini = 20` | `IconMicro` (`12`) | Inline chip actions, embedded clear buttons, micro utility bars |
  | `ControlCompact` | `ControlHeightCompact = 24` | `IconMicro` (`12`) | Dense inline chips, popovers, table row tools |
  | `ControlSmall` | `ControlHeightSmall = 28` | `IconSmall` (`14`) | Compact desktop controls |
  | `ControlMedium` (zero value default) | `ControlHeightMedium = 36` | `IconDefault` (`16`) | Standard controls |
  | `ControlLarge` | `ControlHeightLarge = 44` | `IconLarge` (`20`) | Spacious and touch-friendly controls |
- **Elevation Shadows (5 steps)**: `tok.Shadow.None / Subtle / Card / Floating / Modal` (plus Light-only `LightSubtle`) applied via `el.Style(spec.Attr())`. Zero-alpha specs emit `s.Shadow(s.BoxShadow{})` to clear stale shadows; all shadows collapse to zero alpha on OLED Pure Black.
- **Border Widths**: `BorderWidthBase = 1`, `BorderWidthStrong = 2`.
- **Motion Durations (7 steps)**: `DurationInstant = 0`, `DurationPress = 60ms`, `DurationFast = 120ms`, `DurationNormal = 180ms`, `DurationSlow = 260ms`, `DurationSpring = 320ms`, `DurationRelease = 450ms`. Always collapse to `DurationInstant` when `ReduceMotion` is active.

---

## 5. Shared Surface & State Recipes ([recipes.go](../../ui/theme/recipes.go))

Use a resolved `Tokens` value to style related elements consistently. For example, call `tok.ApplyPanel(el)`.

- `ApplyPanel` — resting card/panel container (`Surface.Base`, `Border.Subtle` or `Border.Base` in HC, `tok.Radius.Card`; in OLED Pure Black renders opaque `#000000` with a uniform 1-DIP dark-gray perimeter hairline via `ApplyOLEDFrame`).
- `InsetStyle` — decorative recessed well, track, or code cavity (`Surface.Inset`, `Border.Subtle` or `Border.Base` in OLED/HC, `tok.Radius.Control`).
- `ControlStyle` — editable outlined input or control container whose border is its sole visible boundary (`Tokens.FieldSurface()`, **`Border.Control`** >= 3:1, `tok.Radius.Control`). `ControlStyle` does not observe read-only state; read-only or non-editable containers should use `InsetStyle` or override the background with `Surface.Inset`.
- `ApplyFloating` — floating popover, menu, or dialog surface (`ReduceTransparency`-aware frosted blur in translucent Light/Dark; opaque `#000000` with explicit `el.NoShadow()` and uniform 1-DIP perimeter hairline on OLED Pure Black regardless of `PanelMaterial`).
- `OLEDFrameState` / `OLEDFrameBorder` / `ApplyOLEDFrame` ([oled_frame.go](../../ui/theme/oled_frame.go)) — constant `1.0 DIP` perimeter hairline across Rest / Hover / Focus (standard OLED `#2E2E2E/#454545/#5C5C5C`, HC OLED `Border.Base/Border.Strong/Focus.Ring`) without shadows or `DrawOver` slot contention.
- `ApplyFloatingMaterial` — uses the same floating fill and shadow with the caller's border and corner geometry.
- `ApplyToneSurface` / `ApplyToneInteractive` — quiet (`Surface/SurfaceHover/SurfacePressed` + `Border`) and solid (`Fill/FillHover/FillPressed`) status or accent badges/chips.
- `ConfigureFocusRing` — configures MyGo's native keyboard focus ring (`FocusRing`, `FocusRingColor`, `FocusRingOffset`) without modifying borders.
- `ApplyFocusRing` — paints an outer focus or invalid ring at exact `Focus.Width` and `Focus.Offset` via `DrawOver`, composing cleanly with `ApplyInteractive`, `ApplyControl`, and underlined inputs without erasing borders or selection marks.
- `Tokens.ApplyFocusRingRadius` takes the radius of the control it surrounds. `Tokens.PaintFocusRing` draws the same ring onto a painter for controls that own their draw callbacks. OLED omits the halo.
- `ApplyInteractive` — list rows, menu items, and selectable cards across all 6 states (`rest`, `hover`, `pressed`, `selected`, `selected+hover`, `selected+pressed`), painting a dedicated leading `Selection.Mark` bar via `Draw`.
- `ApplyDisabled` — unavailable control container (`Disabled.Surface` + `Disabled.Border`, paired with `Disabled.Text` / `Disabled.Icon`).

---

## 6. Governance: Extension Rules & `go/types` Semantic Token Ratchet

1. **New code uses semantic tokens only**: outside `ui/theme` and third-party brand trademarks in `ui/icons/brands`, component code must not use `ui.Hex`, `ui.RGB`, `ui.RGBA`, non-empty `ui.Color{...}` literals, static `.Alpha(...)` / `theme.ScaleAlpha(...)`, or static non-endpoint `theme.WithAlpha8(..., 1..254)` derivations (exact `0` transparent and `255` opaque endpoints remain permitted alongside dynamic runtime values).
2. **Extend `ui/theme` when no token fits**: add a named semantic field in `ui/theme/tokens.go` across all three appearances (and High Contrast), register it in `ui/theme/catalog.go`, and verify WCAG contrast in `tests/theme/tokens_test.go`.
3. **Dynamic animation opacity stays allowed**: parameter- or state-driven `.Alpha(progress * 0.5)` and dynamic `theme.WithAlpha8` remain permitted; compile-time constants (including `const`, `1-.5`, `+.5`, and `1`–`254` for `theme.WithAlpha8`) and constant-only branch variables are gated.
4. **`go/types` Ratchet (`tests/architecture/tokens_ratchet_test.go`)**:
   - Type-checks UI components via stdlib `go/types`, catching import aliases, dot imports, function/method values, `ui.RGB/RGBA`, non-empty `ui.Color{...}`, `theme.ScaleAlpha`, static non-endpoint `theme.WithAlpha8` (`1`–`254`), constant folding, and constant-only local branch variables. Palette data is scoped to `ui/theme`, `ui/icons/brands`, and the file-level exemptions below.
   - Keys ceilings by **full package path relative to `ui/`** so subpackages cannot borrow a parent's budget.
   - Enforces **strict downward-only monotonicity**: fails on `got > limit`, fails on `got < limit` (stale ceiling must be ratcheted down immediately), and fails on stale or `{0, 0}` entries in `legacyTokenDebt`.

---

## Palette boundaries

The live `legacyTokenDebt` map in
[`tests/architecture/tokens_ratchet_test.go`](../../tests/architecture/tokens_ratchet_test.go)
is the single source of truth for per-package budgets: every package absent from
it has an implicit `{0, 0}` ceiling, and currently only narrow verified
static-alpha budgets remain—two entries in `ui/codeblock` (standalone IDE
syntax-palette selection and scrollbar opacity in `syntax_resolve.go`) and one
in `ui/diffviewer` (translucent OLED intraline word highlight in `gutter.go`).
Outside `ui/theme` and third-party brand marks in `ui/icons/brands`,
`exemptPaletteDataFiles` scopes raw palette data to
`ui/appearance/accent_data.go`, `ui/codeblock/syntax_themes.go`, and
`ui/colorpicker/spectrum_data.go`.

---

## 8. Gallery Design Foundations

The Gallery's **Foundations & Motion → Design Foundations** (`#components/module/design-foundations`) organizes the live specification into four pages:

- **`DesignFoundation-01`** (*Design Foundations*): appearances & OLED contract, neutral/surface swatch copier, emphasis, interaction states, composed toolbar, interface & Markdown reading typography, and core geometry.
- **`DesignFoundation-02`** (*Semantic Color System*): Moon Light / Moon Dark / OLED Pure Black side-by-side miniature comparison, five 10-role `Status` families & eight 10-role `Accent` families with real `Surface.Base` WCAG readouts, cached 13-group filterable live token catalog (accessible toggle buttons, High Contrast & High Contrast Diff toggles, 3-mode hexes, click-to-copy with failure receipts, and `ContrastGradeFor` + backing badges), plus the 8-series chart palette.
- **`DesignFoundation-03`** (*Typography & Scales*): 11-step named `TextStyle` ramp (with live `TextMono` sample), complete 9-step spacing, 6-step radius & border-aware concentric `NestedRadius` rulers, 5-step elevation shadow ladder, cross-control height alignment bench (`28 / 36 / 44` DIP), and responsive 7-step motion duration scale.
- **`DesignFoundation-04`** (*States & Governance*): Variant × State matrix, deterministic 9-state interactive row matrix (`ApplyInteractive × ApplyFocusRing × ApplyDisabled`), Focus & Invalid rings on `ApplyControl`, shared recipes (`ApplyPanel`, `ApplyInset`, `ApplyControl`, `ApplyFloating`, `ApplyInteractive`, `ApplyDisabled`), and the 4-point `go/types` Semantic Token Ratchet contract.
