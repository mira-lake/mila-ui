---
packages: ["ui/appearance"]
---

# Appearance (`ui/appearance`)

Caller-owned progressive-disclosure theme selector (`ThemePicker`) and complete three-section workspace appearance settings panel (`SettingsPanel`) built on `ui/radiocard`, `ui/settings`, `ui/button`, `ui/input`, `ui/picker`, `ui/segmented`, `ui/slider`, `ui/toggle`, `ui/colorpicker`, `ui/card`, and `ui/markdown`.

## Use / Do Not Use

- Use `appearance.ThemePicker` when users pick Moon bright (Light), Moon dark (Dark), or Pure Black OLED mode, per-polarity theme presets (`PresetMoon` Warm Stone / Warm Charcoal, `PresetGraphiteEmber`, and other curated palettes), and an optional collapsed-by-default live workbench preview.
- Use `appearance.SettingsPanel` for a full workspace Appearance & Display page combining `ThemePicker` with primary accent swatches + custom `ColorPicker`, global color tint, corner radius, floating panel material, contrast & code syntax, zoom, reading width, typography, and motion/hover rhythm.
- Use `radiocard.AppearanceCards` when only a minimal 3-mode radio group without presets or live preview is needed.
- Do not pass `*theme.Appearance` into `ui/appearance`; pass `theme.AppearanceOptions` by value and adopt updates on the host window model inside callbacks.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/appearance`.
- Primary calls: `appearance.ThemePicker(c, &state, opts, o)` and `appearance.SettingsPanel(c, &state, val, o)`.
- State & types: `appearance.ThemePickerState`, `appearance.ThemePickerOptions`, `appearance.SettingsValue`, `appearance.SettingsState` (`appearance.NewSettingsState`, `SettingsState.ResetDrafts`), `appearance.SettingsOptions`, `appearance.ReadingWidth` (`appearance.ReadingWidthRegular`, `appearance.ReadingWidthWide`, `appearance.ReadingWidthFull`), `appearance.AccentChoice`, `appearance.FontChoice`.
- Helpers: `appearance.PresetLabel`, `appearance.PresetDescription`, `appearance.DefaultAccents`, `appearance.ThemeModifiedCount`, `appearance.LayoutModifiedCount`, `appearance.MotionModifiedCount`, `appearance.TotalModifiedCount`, `appearance.ContextSummary`.
- Forms: `AppearanceCards-01` (3-tier `ThemePicker` with mode miniature cards, dynamic compact preset swatch cards or OLED notice, and collapsed live workbench preview), `Settings-03` (full `SettingsPanel` with default-collapsed pinnable live preview and three disclosure-tiered sections).

## State, Identity & Host Ownership

- Key `appearance.ThemePicker` and `appearance.SettingsPanel` with `c.Key(...)` and retain `ThemePickerState` or `SettingsState` on the window model.
- No public `Close()` method exists on `ui/appearance`; state structs hold no background timers or OS handles.
- Use `appearance.NewSettingsState()` when setting `PreviewPinned` before the first build; zero-initialized `SettingsState` defaults `PreviewPinned` to `true` and `PreviewExpanded` to `false` on first render.
- Call `SettingsState.ResetDrafts()` after external reset actions to clear transient slider-drag and custom reading font draft strings.
- Hosts own `*theme.Appearance` creation and `theme.Adopt`, `c.SetZoom`, `motion.Adopt`, `Theme.TooltipDelay`, and persistence inside `OnChange` / `OnThemeChange`, `OnTintPreview`, `OnTintCommit`, `OnCodeStyleChange`, `OnZoomChange`, `OnReadingWidthChange`, `OnMotionChange`, `OnTooltipDelayChange`, and `OnResetAll`.

## Key Contracts & Pitfalls

- `ThemePicker` stores Light and Dark presets independently (`LightPreset`, `DarkPreset`) and collapses Layer 2 into a single inset notice strip when `Mode == theme.AppearanceBlack` (OLED renders zero preset radios). `ThemeModifiedCount` counts both `LightPreset` and `DarkPreset` independently so inactive-polarity edits keep reset enabled.
- `SettingsValue.Theme` carries the single committed `theme.Tint` (`theme.AppearanceOptions.Tint`); keep live `OnTintPreview` drags on the host's adopted `*theme.Appearance` and update it only inside `OnTintCommit`. Aborted tint or reading-size drags restore pre-drag previews automatically via `OnCancel`, and external `SettingsValue.Theme` replacements abort an in-flight reading-size drag without stale callbacks.
- Custom `SettingsOptions.Accents` entries require unique non-empty `ID` and unique `Color`; empty or duplicate entries are skipped.
- Both `ThemePicker`'s Layer 3 preview (`HidePreview: true` omits it) and `SettingsPanel`'s top `settings.PinnedStage` preview start collapsed (`PreviewExpanded: false`) to minimize first-paint noise. When `ViewportHeight > 0` or `FillHeight: true`, a collapsed `SettingsPanel` stays inside a single bounded scroll region (`SettingsState.PreviewScroll`) with Pin hidden until expanded; when `HidePreview: true` with `ViewportHeight: 0` and `FillHeight: false`, `SettingsPanel` renders in natural flow so a host `surface.Drawer` owns the sole scroll container.
- Pass `SettingsOptions.HostUIFont` when the host registers bundled or CJK fallback fonts so picking a named UI typeface preserves fallback chains; floating panel material automatically locks to solid under OLED Black or OS `ReduceTransparency` preferences with an inline notice.
- Candidate swatch caching excludes `theme.Tint`, so live `OnTintPreview` slider drags do not recompute mode or preset miniatures.

## Related & Next Hop

- Settings page layout and row primitives: [settings.md](settings.md)
- Base radio cards and compact mode: [radio-cards.md](radio-cards.md)
- Semantic tokens, presets, and OLED rules: [theme-and-tokens.md](../theme-and-tokens.md)
