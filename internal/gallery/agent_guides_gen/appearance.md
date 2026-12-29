---
packages: ["ui/appearance"]
---

# Appearance (`ui/appearance`)

Choose a theme with `appearance.ThemePicker` or edit all display preferences with `appearance.SettingsPanel`.

## Use / Do Not Use

- Use `appearance.ThemePicker` for Light, Dark and Pure Black OLED, per-mode presets and an optional workbench preview.
- Use `appearance.SettingsPanel` for theme, accent, tint, corners, materials, contrast, syntax, zoom, reading width, typography and motion.
- Do not pass `*theme.Appearance` into `ui/appearance`; pass `ui.Reader[theme.AppearanceOptions]` to `appearance.ThemePicker` and `ui.Reader[appearance.SettingsValue]` to `appearance.SettingsPanel`, and adopt updates on the host window model inside callbacks.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/appearance` and `github.com/mira-lake/mila-ui/ui/prop`.
- Primary calls: `appearance.ThemePicker(state, value, o)` (`*ThemePickerState`, `ui.Reader[theme.AppearanceOptions]`, `ThemePickerOptions`: `Label`/`PresetLabel` `prop.Text`, `CodeStyle`/`ReadingWidth`/`Motion` closures, static `HidePreview`/`AvailableWidth`, `OnChange`) and `appearance.SettingsPanel(state, value, o)` (`*SettingsState`, `ui.Reader[SettingsValue]`, `SettingsOptions`: `Title`/`Description`/`HostUIFont` `prop.Text`, `Accents`/`UIFonts`/`MonoFonts` closures, static `MaxWidth`/`ViewportHeight`/`FillHeight`/`AvailableWidth`/`HidePreview`/`HideHeader`, callbacks). Use native `Element.Disabled`, `Element.Style` (reactive max width), and `theme.WithReducedMotion` / `motion.Adopt`.
- State & types: `appearance.ThemePickerState`, `appearance.ThemePickerOptions`, `appearance.SettingsValue`, `appearance.SettingsState` (`appearance.NewSettingsState`, `SettingsState.ResetDrafts`), `appearance.SettingsOptions`, `appearance.ReadingWidth` (`appearance.ReadingWidthRegular`, `appearance.ReadingWidthWide`, `appearance.ReadingWidthFull`), `appearance.AccentChoice`, `appearance.FontChoice`.
- Helpers: `appearance.PresetLabel`, `appearance.PresetDescription`, `appearance.DefaultAccents`, `appearance.ThemeModifiedCount`, `appearance.LayoutModifiedCount`, `appearance.MotionModifiedCount`, `appearance.TotalModifiedCount`, `appearance.ContextSummary`.
- Forms: `Appearance-01` (3-tier `ThemePicker` with mode cards, preset swatches or OLED notice, collapsed preview) and `Appearance-02` (3-section `SettingsPanel` with default-collapsed pinnable preview).

## State, Identity & Host Ownership

- Symbolic accents in a preview follow the outer painter's palette. The candidate scope supplies effective contrast.
- Retain one `ThemePickerState` or `SettingsState` per control and window; nil state uses mount-local storage, nil `ui.Reader` disables edits, neither requires `Close()`.
- Wrap `ThemePicker` or `SettingsPanel` in `ui.DynamicOn` keyed by profile/state identity when switching profiles or structural options (`HidePreview`, `HideHeader`, `FillHeight`, `ViewportHeight`); changing owners discards old drafts.
- Use the `*appearance.SettingsState` returned by `appearance.NewSettingsState()` when setting `PreviewPinned` before mounting; zero-initialized `SettingsState` initializes signals lazily on mount (`PreviewPinned` true, `PreviewExpanded` false). Use `SettingsState.PreviewExpanded` (not `SettingsState.Theme.PreviewExpanded`) to control the `SettingsPanel` live preview stage.
- Call `SettingsState.ResetDrafts()` after external reset actions to clear slider-drag, custom accent, and custom reading font drafts while preserving disclosure and scroll state (`SettingsPanel` calls this automatically before `OnResetAll`).
- Hosts own window theme, zoom (`ui.Watch` + `ui.Current().SetZoom`), motion (`motion.Adopt`), `Theme.TooltipDelay`, and persistence via `theme.AdoptAppearance`/`theme.AdoptOptions`, publishing edits from `OnChange`/`OnThemeChange`, `OnTintPreview`, `OnTintCommit`, `OnCodeStyleChange`, `OnZoomChange`, `OnReadingWidthChange`, `OnMotionChange`, `OnTooltipDelayChange`, and `OnResetAll`. Normalize non-positive or non-finite `Zoom` (default `1.0`, clamped to `[0.25, 5.0]`) and non-positive `TooltipDelay` (default `600 ms`) before forwarding them to MyGo, because MyGo applies negative tooltip delays immediately and clamps `+Inf` zoom to `500%`.

## Key Contracts & Pitfalls

- `ThemePicker` stores `LightPreset` and `DarkPreset` independently and collapses Layer 2 into one inset notice under `theme.AppearanceBlack` (zero preset radios). `ThemeModifiedCount` counts both polarities independently so inactive-polarity edits keep reset enabled.
- `SettingsValue.Theme` carries the committed `theme.Tint`; apply `OnTintPreview` drags to the adopted `*theme.Appearance` (e.g., via a preview signal/memo) and store the tint only in `OnTintCommit`. Canceling a tint or reading-size drag restores pre-drag previews; disabling, hiding, unmounting, or replacing `SettingsValue.Theme` aborts in-flight drags without stale callbacks.
- Custom `SettingsOptions.Accents` entries need unique non-empty `ID` and non-transparent unique `Color` after RGB normalization (symbolic theme colors stay dynamic); invalid or duplicate entries are skipped. Custom `SettingsOptions.UIFonts` / `MonoFonts` catalogs may place the empty-`Family` system-default entry at any index.
- Both previews start collapsed (`HidePreview: true` omits them). With `ViewportHeight > 0` or `FillHeight: true`, a collapsed `SettingsPanel` stays in one bounded scroll region (`SettingsState.PreviewScroll`) with Pin hidden until expanded; when `HidePreview: true` and unbounded, it flows naturally inside a scrolling host (such as `surface.Drawer`).
- Pass `SettingsOptions.HostUIFont` to preserve bundled/CJK fallback chains; floating panel material locks to solid under OLED Black or OS `ReduceTransparency`. Swatch caching excludes `theme.Tint` so live tint drags avoid recomputing miniatures.

## Related & Next Hop

- Settings page layout and row primitives: [settings.md](settings.md)
- Base radio cards and compact mode: [radio-cards.md](radio-cards.md)
- Semantic tokens, presets, and OLED rules: [theme-and-tokens.md](../theme-and-tokens.md)
