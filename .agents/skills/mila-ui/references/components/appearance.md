---
packages: ["ui/appearance"]
---

# Appearance (`ui/appearance`)

Choose a theme with `appearance.ThemePicker` or edit all display preferences with `appearance.SettingsPanel`.

## Use / Do Not Use

- Use `appearance.ThemePicker` for Light, Dark and Pure Black OLED, per-mode presets and an optional workbench preview.
- Use `appearance.SettingsPanel` for theme, accent, tint, corners, materials, contrast, syntax, zoom, reading width, typography and motion.
- Use `radiocard.AppearanceCards` when only a minimal 3-mode radio group without presets or live preview is needed.
- Do not pass `*theme.Appearance` into `ui/appearance`; pass `theme.AppearanceOptions` by value and adopt updates on the host window model inside callbacks.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/appearance`.
- Primary calls: `appearance.ThemePicker(state, value, o)` (`*ThemePickerState`, `ui.Reader[theme.AppearanceOptions]`, `ThemePickerOptions`) and `appearance.SettingsPanel(state, value, o)` (`*SettingsState`, `ui.Reader[SettingsValue]`, `SettingsOptions`). Non-nil `*Func` option fields (such as `DisabledFunc`, `ReduceMotionFunc`, `HidePreviewFunc`, `ValueFunc`, `StateFunc`) override their static counterparts.
- State & types: `appearance.ThemePickerState`, `appearance.ThemePickerOptions`, `appearance.SettingsValue`, `appearance.SettingsState` (`appearance.NewSettingsState`, `SettingsState.ResetDrafts`), `appearance.SettingsOptions`, `appearance.ReadingWidth` (`appearance.ReadingWidthRegular`, `appearance.ReadingWidthWide`, `appearance.ReadingWidthFull`), `appearance.AccentChoice`, `appearance.FontChoice`.
- Helpers: `appearance.PresetLabel`, `appearance.PresetDescription`, `appearance.DefaultAccents`, `appearance.ThemeModifiedCount`, `appearance.LayoutModifiedCount`, `appearance.MotionModifiedCount`, `appearance.TotalModifiedCount`, `appearance.ContextSummary`.
- Forms: `AppearanceCards-01` (3-tier `ThemePicker` with mode miniature cards, dynamic compact preset swatch cards or OLED notice, and collapsed live workbench preview), `Settings-03` (full `SettingsPanel` with default-collapsed pinnable live preview and three disclosure-tiered sections).

## State, Identity & Host Ownership

- Retain one `ThemePickerState` or `SettingsState` per control and window. A nil state uses mount-local storage. A nil `ui.Reader` disables edits.
- Both `ThemePickerOptions` and `SettingsOptions` accept `ValueFunc` and `StateFunc` overrides. Keep their identities stable per profile. Changing owners discards old drafts.
- Neither state requires `Close()`.
- Use `appearance.NewSettingsState()` when setting `PreviewPinned` (e.g., `state.PreviewPinned.Set(false)`) before mounting; zero-initialized `SettingsState` initializes disclosure/pin signals lazily on mount (`PreviewPinned` defaults to `true`, `PreviewExpanded` to `false`).
- Call `SettingsState.ResetDrafts()` after external reset actions to clear transient slider-drag and custom reading font draft strings while preserving disclosure and scroll state (`SettingsPanel` calls this automatically before `OnResetAll`).
- Hosts own window theme, zoom (`ui.Watch` + `ui.Current().SetZoom`), motion (`motion.Adopt`), `Theme.TooltipDelay`, and persistence via `theme.AdoptAppearance`/`theme.AdoptOptions` and publish accepted edits from `OnChange` / `OnThemeChange`, `OnTintPreview`, `OnTintCommit`, `OnCodeStyleChange`, `OnZoomChange`, `OnReadingWidthChange`, `OnMotionChange`, `OnTooltipDelayChange`, and `OnResetAll`.

## Key Contracts & Pitfalls

- `ThemePicker` stores Light and Dark presets independently (`LightPreset`, `DarkPreset`) and collapses Layer 2 into a single inset notice strip when `Mode == theme.AppearanceBlack` (OLED renders zero preset radios). `ThemeModifiedCount` counts both `LightPreset` and `DarkPreset` independently so inactive-polarity edits keep reset enabled.
- `SettingsValue.Theme` carries the single committed `theme.Tint` (`theme.AppearanceOptions.Tint`); apply `OnTintPreview` drags to the host's adopted `*theme.Appearance` (e.g., via a separate preview signal/memo) and store the new tint only in `OnTintCommit`. Canceling a tint or reading-size drag restores pre-drag previews via `OnTintPreview` or `OnThemeChange`; disabling, hiding, or unmounting also cancels active drags, and external `SettingsValue.Theme` replacements abort an in-flight reading-size drag without stale callbacks.
- Custom `SettingsOptions.Accents` entries require unique non-empty `ID` and unique `Color`; empty or duplicate entries are skipped.
- Both `ThemePicker`'s Layer 3 preview (`HidePreview: true` omits it) and `SettingsPanel`'s top `settings.PinnedStage` preview start collapsed (`PreviewExpanded` false) to minimize first-paint noise. When `ViewportHeight > 0` or `FillHeight: true`, a collapsed `SettingsPanel` stays inside a single bounded scroll region (`SettingsState.PreviewScroll`) with Pin hidden until expanded; when `HidePreview: true` with `ViewportHeight: 0` and `FillHeight: false`, `SettingsPanel` flows naturally inside a scrolling host (such as `surface.Drawer`).
- Pass `SettingsOptions.HostUIFont` when the host registers bundled or CJK fallback fonts so picking a named UI typeface preserves fallback chains; floating panel material automatically locks to solid under OLED Black or OS `ReduceTransparency` preferences with an inline notice.
- Candidate swatch caching excludes `theme.Tint`, so live `OnTintPreview` slider drags do not recompute mode or preset miniatures.

## Related & Next Hop

- Settings page layout and row primitives: [settings.md](settings.md)
- Base radio cards and compact mode: [radio-cards.md](radio-cards.md)
- Semantic tokens, presets, and OLED rules: [theme-and-tokens.md](../theme-and-tokens.md)
