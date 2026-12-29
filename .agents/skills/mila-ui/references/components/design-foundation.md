---
packages: ["ui/theme"]
extended: true
---

# Design Foundation (`ui/theme`)

Semantic token system, light/dark/OLED-black appearance modes, built-in palette presets, high-contrast rules, typography and radius scales, and painting/focus-ring helpers.

## Use / Do Not Use

- Use `theme.NewAppearance` once per window (or pass a reactive `ui.Reader` of `AppearanceMode` / `AppearanceOptions`) and call `theme.Adopt(mode)`, `theme.AdoptOptions(opts)`, `theme.AdoptAppearance(app)`, or `theme.AdoptTokens(tokens)` at the top of the window view so child controls and floating overlays share coherent semantic tokens.
- Capture `tok := theme.TokensOf()` once at mount, reading `tok.Get()` inside reactive bindings/memos (or using `theme.Style`, `theme.Color`, `theme.TextRoleStyle`, and precompiled `Tokens.Recipes` including `Recipes.Dialog`, `Recipes.FloatingOpaque`, `Recipes.QuietInteractive`) and `tok.Peek()` in `Draw` callbacks or event handlers (or `theme.TokensPtrFor(p.Theme())` in custom paint callbacks). Use `Tokens.PanelStyle`, `Tokens.ControlStyle`, `Tokens.InsetStyle`, `Tokens.FloatingStyle`, `Tokens.FloatingMaterial`, `Tokens.InteractiveStyle`, `Tokens.DisabledStyle`, `Tokens.InlineWash`, and `theme.BindCompactControl`. Use `Tokens.ConfigureFocusRing` for native focus rings or `Tokens.PaintFocusRing` for custom drawing.
- On a `*theme.Tokens` snapshot use `Tokens.FieldSurface` for editable outlined inputs (`SurfaceTokens.Inset` and `Tokens.InsetStyle` stay for recessed wells, tracks, and code cavities; `Tokens.ControlStyle` does not observe read-only state, so read-only or non-editable boxes should use `InsetStyle` or override the background with `SurfaceTokens.Inset`), `Tokens.FilledSurface` for filled inputs, `Tokens.HighlightOutline` for highlighted choices (check the returned draw flag) and `Tokens.FrameStyle` for framed cards (focus wins over hover). Use `theme.DisabledValueColor` only for disabled data values after filtering and selection.
- Use `theme.WithAppearance(app, build)`, `theme.WithOptions(opts, build)`, or `theme.WithTokens(tokens, build)` only when scoping a nested subtree (such as an embedded preview or code surface) to its own appearance; raw `ui.Themed` inherits only statically at mount time.
- Do not branch widget logic on `Tokens.Preset` or paint gray fills/drop shadows over `theme.AppearanceBlack` (OLED Pure Black relies on `#000000` canvas, `BorderTokens`, spacing, and `FocusTokens`).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/theme`.
- Appearance & token resolution: `theme.NewAppearance`, `theme.Adopt`, `theme.AdoptOptions`, `theme.AdoptAppearance`, `theme.AdoptTokens`, `theme.WithAppearance`, `theme.WithOptions`, `theme.WithTokens`, `theme.TokensOf`, `theme.TokensFor`, `theme.TokensPtrFor`, `theme.Resolve`, `theme.ResolveOptions`, `theme.Style`, `theme.Color`, `theme.TextRoleStyle`, `theme.BindCompactControl`, `theme.DefaultAccent`, `theme.PresetsFor`, `theme.ModeOf`, `theme.Catalog`, `theme.ColorRoleCount`, and `theme.Theme`.
- Options & structs: `theme.Appearance`, `theme.AppearanceSource`, `theme.AppearanceOptions`, `theme.AppearancePrefs` (`theme.AppearancePrefsFrom`, `AppearancePrefs.ToOptions`), `theme.Tokens` (`Tokens.Recipes`, `Tokens.AccentSeed`, `Tokens.ToneFromSeed`, `Tokens.InlineWash`, `Tokens.CompactControlStyle`, `Tokens.EqualValues`), `theme.Recipes` (`Recipes.Dialog`, `Recipes.FloatingOpaque`, `Recipes.QuietInteractive`, `Recipes.CompactBare`, `Recipes.CompactFramed`, `Recipes.CompactActive`), `theme.AppearanceMode` (`theme.AppearanceLight`, `theme.AppearanceDark`, `theme.AppearanceBlack`), `theme.PresetID` (`theme.PresetMoon`, `theme.PresetPaperSlate`, `theme.PresetMistSlate`, `theme.PresetPaperInk`, `theme.PresetQuietNoir`, `theme.PresetGraphiteEmber`, `theme.PresetMidnightSlate`), `theme.ControlSize` (`theme.ControlMini`, `theme.ControlCompact`, `theme.ControlSmall`, `theme.ControlMedium`, `theme.ControlLarge`; heights `theme.ControlHeightMini`..`theme.ControlHeightLarge`), `theme.RadiusStyle` (`theme.RadiusCompact`, `theme.RadiusSharp`, `theme.RadiusSoft`), `theme.PanelMaterial` (`theme.PanelSolid`, `theme.PanelTranslucent`), `theme.Tint` (`theme.TintPercent`, `theme.TintAmount`), and `theme.TypographyOptions`.
- Token families & helpers: `theme.SurfaceTokens` (including `Well`, `WellHighlight`, `Card`, `ActivePill`, `OverlayOpaque`), `theme.BorderTokens` (including `Frame`, `FrameHover`, `FrameFocus`, `Separator`, `Quiet`, `ControlInset`, `TopHighlight`), `theme.TextTokens`, `theme.DisabledTokens`, `theme.ActionTokens` (including `ActionTokens.PrimaryBorder`, `ActionTokens.PrimaryBorderHover`, `ActionTokens.PrimaryBorderPressed`), `theme.StatusTokens`, `theme.AccentTokens`, `theme.FocusTokens` (including `CompactWidth`), `theme.SelectionTokens` (including `Outline`, `MatchSurface`, `ControlFill`, `ControlInk`), `theme.ShadowTokens` (including `LightSubtle`), `theme.ChartTokens`, `theme.DiffTokens`, `theme.ProgressTokens`, `theme.TextRole` (`theme.TextDisplay`, `theme.TextTitle`, `theme.TextHeading`, `theme.TextSection`, `theme.TextSubheading`, `theme.TextReading`, `theme.TextBody`, `theme.TextLabel`, `theme.TextCaption`, `theme.TextCode`, `theme.TextMono`), `theme.NestedRadius`, `theme.OuterRadius`, `theme.WithAlpha8`, `theme.ContrastRatio`, `theme.ContrastInk`, `theme.ContrastGradeFor`, `theme.StepZoom`, and `theme.ZoomLevels`.
- Forms: `DesignFoundation-01..04` (design foundations overview, semantic color system, typography and spacing/radius scales, component states and governance).

## State, Identity & Host Ownership

- Construct `*theme.Appearance` outside rendering (or bind reactive `AppearanceOptions` / `AppearanceSource` via `AdoptOptions` / `AdoptAppearance`) and retain it on the window owner; `Adopt*` installs the native theme synchronously via `ui.Untrack` for zero Frame-1 flash and keeps it synchronized via `ui.Watch`, while `ResolveOptions` reuses cached `*Tokens` snapshots.
- No public `Close()` method exists on `ui/theme`; scope registrations from `Adopt*` and `With*` clean up automatically via `ui.OnCleanup` on unmount (passing `nil` to `theme.AdoptTokens(nil)` clears root adoption and restores system-appearance following).
- The host owns user appearance persistence; serialize `theme.AppearancePrefs` (pure-value JSON snapshot whose zero value marshals to `{}` with string-backed `RadiusStyle`/`PanelMaterial` enums and numeric/null `Tint`) and convert via `AppearancePrefs.ToOptions` / `theme.AppearancePrefsFrom` while keeping `AppearanceOptions` as resolved runtime inputs.

## Key Contracts & Pitfalls

- Capture the adopted window reader with `theme.TokensOf()` and pass it to `theme.WithTokens` to restore the live window theme inside a preview. Avoid adopting a reader that delegates back to the same window. Calling `theme.AdoptTokens(nil)` clears semantic overrides even if the native palette stays the same.
- Give translucent custom surfaces an opaque canvas. Action fills and inline links use an opaque accent hue. Diff text prioritizes contrast on the editor when a single color cannot satisfy both editor and base surfaces. Pair `Tokens.IconWellStyle` with `Tokens.IconWellText` or `Tokens.IconWellGlyph` using the same seed. `Tokens.PaintFocusRing` preserves square corners and skips empty rectangles.

- Zero `theme.Tint` inherits the appearance's default concentration (`theme.DefaultTintPercent`, 40%); pass `theme.TintPercent(0)` or `theme.TintAmount(0)` for explicit neutral monochrome, and use `Tokens.TintTone` / `Tokens.TintColor` so OLED resting surfaces remain `#000000`.
- Pair `Tokens.FloatingStyle()` with `Element.MaterialFunc` returning `Tokens.FloatingMaterial()` (or `FloatingMaterialFor` + `FloatingFillFor` for custom fills): it returns a blur `ui.Material` for translucent Light/Dark surfaces and `nil` for solid panels, OLED Pure Black, or `ReduceTransparency`. A transparent tint falls back to the opaque overlay when transparency is reduced.
- `AppearanceOptions.HighContrast: true` (or live system `HighContrast` preference across `Adopt`, `AdoptOptions`, `AdoptAppearance`, `WithOptions`, and `WithAppearance`) boosts text/border contrast and widens `FocusTokens.Width` to 3 DIP (`FocusTokens.CompactWidth` to 3 DIP); `AppearanceOptions.HighContrastDiff: true` raises diff color contrast, `TypographyOptions` configures `UIFont`/`MonoFont`/`ReadingFont`/`BaseSize`/`ReadingSize`, and `Tokens.Disabled` roles replace opacity `Alpha` for disabled controls.
- Compute concentric inner/outer corners with `theme.NestedRadius(outer, inset)` or `theme.OuterRadius(inner, inset)` so nested cards and pills stay visually aligned across `RadiusCompact`, `RadiusSharp`, and `RadiusSoft`.

## Related & Next Hop

- Full token tables and surface recipes: [theme-and-tokens.md](../theme-and-tokens.md)
- Overlay materials and dialogs: [dialog.md](dialog.md)
