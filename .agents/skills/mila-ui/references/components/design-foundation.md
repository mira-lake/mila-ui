---
packages: ["ui/theme"]
extended: true
---

# Design Foundation (`ui/theme`)

Semantic token system, light/dark/OLED-black appearance modes, built-in palette presets, high-contrast rules, typography and radius scales, and painting/focus-ring helpers.

## Use / Do Not Use

- Use `theme.NewAppearance` once per window and call `theme.Adopt(c, app)` at the top of each window build so child controls and floating overlays share coherent semantic tokens.
- Use `theme.TokensOf(c)` (and `Tokens.ApplyPanel`, `Tokens.ApplyControl`, `Tokens.ApplyInset`, `Tokens.ApplyFloating`, `Tokens.ApplyFloatingMaterial`, `Tokens.ApplyInteractive`, `Tokens.ApplyDisabled`, `Tokens.ApplyFocusRing`, `Tokens.PaintFocusRing`) instead of hardcoding colors, shadows, or radii.
- Use `theme.WithAppearance(c, app, build)` only when scoping a nested subtree (such as an embedded preview or code surface) to its own appearance.
- Do not branch widget logic on `Tokens.Preset` or paint gray fills/drop shadows over `theme.AppearanceBlack` (OLED Pure Black relies on `#000000` canvas, `BorderTokens`, spacing, and `FocusTokens`).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/theme`.
- Appearance & token resolution: `theme.NewAppearance`, `theme.Adopt`, `theme.WithAppearance`, `theme.AppearanceOf`, `theme.TokensOf`, `theme.TokensFor`, `theme.DefaultAccent`, `theme.PresetsFor`, `theme.ModeOf`, `theme.Catalog`, and `theme.Theme`.
- Options & structs: `theme.Appearance`, `theme.AppearanceOptions`, `theme.AppearancePrefs` (`theme.AppearancePrefsFrom`, `AppearancePrefs.ToOptions`), `theme.Tokens` (`Tokens.AccentSeed`, `Tokens.ToneFromSeed`), `theme.AppearanceMode` (`theme.AppearanceLight`, `theme.AppearanceDark`, `theme.AppearanceBlack`), `theme.PresetID` (`theme.PresetMoon`, `theme.PresetPaperSlate`, `theme.PresetMistSlate`, `theme.PresetPaperInk`, `theme.PresetQuietNoir`, `theme.PresetGraphiteEmber`, `theme.PresetMidnightSlate`), `theme.ControlSize` (`theme.ControlMini`, `theme.ControlCompact`, `theme.ControlSmall`, `theme.ControlMedium`, `theme.ControlLarge`; heights `theme.ControlHeightMini`..`theme.ControlHeightLarge`), `theme.RadiusStyle` (`theme.RadiusCompact`, `theme.RadiusSharp`, `theme.RadiusSoft`), `theme.PanelMaterial` (`theme.PanelSolid`, `theme.PanelTranslucent`), `theme.Tint` (`theme.TintPercent`, `theme.TintAmount`), and `theme.TypographyOptions`.
- Token families & helpers: `theme.SurfaceTokens`, `theme.BorderTokens`, `theme.TextTokens`, `theme.DisabledTokens`, `theme.ActionTokens` (including `ActionTokens.PrimaryBorder`, `ActionTokens.PrimaryBorderHover`, `ActionTokens.PrimaryBorderPressed`), `theme.StatusTokens`, `theme.AccentTokens`, `theme.FocusTokens`, `theme.SelectionTokens`, `theme.ShadowTokens`, `theme.ChartTokens`, `theme.DiffTokens`, `theme.ProgressTokens`, `theme.TextRole` (`theme.TextDisplay`, `theme.TextTitle`, `theme.TextHeading`, `theme.TextSection`, `theme.TextSubheading`, `theme.TextReading`, `theme.TextBody`, `theme.TextLabel`, `theme.TextCaption`, `theme.TextCode`, `theme.TextMono`), `theme.NestedRadius`, `theme.OuterRadius`, `theme.WithAlpha8`, `theme.ContrastRatio`, `theme.ContrastInk`, `theme.ContrastGradeFor`, `theme.StepZoom`, and `theme.ZoomLevels`.
- Forms: `DesignFoundation-01..04` (design foundations overview, semantic color system, typography and spacing/radius scales, component states and governance).

## State, Identity & Host Ownership

- Construct `*theme.Appearance` outside rendering (or only recreate when `AppearanceOptions` changes) and retain it on the window owner; `theme.TokensOf(c)` resolves tokens with zero heap allocations per frame.
- No public `Close()` method exists on `ui/theme`.
- The host owns user appearance persistence; serialize `theme.AppearancePrefs` (pure-value JSON snapshot whose zero value marshals to `{}` with string-backed `RadiusStyle`/`PanelMaterial` enums and numeric/null `Tint`) and convert via `AppearancePrefs.ToOptions` / `theme.AppearancePrefsFrom` while keeping `AppearanceOptions` as resolved runtime inputs.

## Key Contracts & Pitfalls

- Zero `theme.Tint` inherits the appearance's default concentration (`theme.DefaultTintPercent`, 40%); pass `theme.TintPercent(0)` or `theme.TintAmount(0)` for explicit neutral monochrome, and use `Tokens.TintTone` / `Tokens.TintColor` so OLED resting surfaces remain `#000000`.
- `Tokens.ApplyFloatingMaterial` applies translucent blur on Light/Dark when `PanelTranslucent` is active, automatically degrades to solid when `ReduceTransparency` is enabled, and enforces opaque `#000000` with zero stale shadows on `theme.AppearanceBlack`.
- `AppearanceOptions.HighContrast: true` boosts text/border contrast and widens `FocusTokens.Width` to 3 DIP; use `Tokens.Disabled` roles rather than opacity `Alpha` for disabled controls.
- Compute concentric inner/outer corners with `theme.NestedRadius(outer, inset)` or `theme.OuterRadius(inner, inset)` so nested cards and pills stay visually aligned across `RadiusCompact`, `RadiusSharp`, and `RadiusSoft`.

## Related & Next Hop

- Full token tables and surface recipes: [theme-and-tokens.md](../theme-and-tokens.md)
- Overlay materials and dialogs: [dialog.md](dialog.md)
