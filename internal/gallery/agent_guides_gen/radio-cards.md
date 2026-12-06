---
packages: ["ui/radiocard"]
---

# Radio Cards (`ui/radiocard`)

Selectable radio option cards (`RadioCards`) supporting wrapping grids or full-width stacked lists with icons, metadata, and previews, plus theme appearance preview cards (`AppearanceCards`).

## Use / Do Not Use

- Use `radiocard.RadioCards` for rich single-choice options that benefit from descriptions, leading icons, metadata tags, or non-interactive `Preview` thumbnails.
- Use `radiocard.AppearanceCards` for explicit `theme.AppearanceMode` (Light / Dark / Black) selection with built-in miniature window previews.
- Do not use `ui/radiocard` for multi-select cards (`ui/checkboxcard`), compact segmented bars (`ui/segmented`), or interactive controls inside `RadioCardsOptions.Preview` (nested controls break radio semantics).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/radiocard`.
- Primary calls: `radiocard.RadioCards[T](c, &selected, options, o)` and `radiocard.AppearanceCards(c, &mode, appOpts)`.
- Types & layouts: `radiocard.RadioCardOption`, `radiocard.RadioCardsOptions`, `radiocard.AppearanceCardsOptions`, `radiocard.RadioCardsLayout` (`radiocard.RadioCardsGrid`, `radiocard.RadioCardsList`).
- Forms: `RadioCards-01..RadioCards-06` (responsive card grid, list layout, leading icons, custom non-interactive previews, disabled options with `DisabledReason`, appearance-adaptive surfaces).

## State, Identity & Host Ownership

- Key `radiocard.RadioCards` and `radiocard.AppearanceCards` with `c.Key(...)` among siblings, and supply unique, non-empty `RadioCardOption.ID` values.
- Retain the `*T` (`~string`) or `*theme.AppearanceMode` selection pointer in host state; no retained widget state struct or public `Close()` method exists on `ui/radiocard`.
- Host owns persistence, theme adoption (`theme.Adopt`), and `OnChange` side effects (fired after native radio input updates `*selected`).

## Key Contracts & Pitfalls

- `RadioCardsOptions.Preview` must return purely decorative/visual content without focusable or clickable controls inside the card.
- `RadioCardOption.DisabledReason` disables the option (`Disabled` behavior) while displaying the reason text cleanly inside the card.
- `RadioCardsOptions.MinCardWidth` defaults to `160` DIP in `RadioCardsGrid` mode and collapses cleanly to one column on narrow containers; `RadioCardsOptions.Compact: true` uses tighter 8-DIP spacing, `10×12` padding, single-line caption titles, and a centered 14-DIP indicator. `RadioCardsList` stacks full-width rows.
- Set `AppearanceCardsOptions` labels explicitly for localized Light, Dark, and Black cards, and keep `ReduceMotion: true` when disabling selection transitions locally.

## Related & Next Hop

- Three-tier mode and preset picker (`ui/appearance`): [appearance.md](appearance.md)
- Form selection controls and picker alternatives: [patterns-forms.md](../patterns-forms.md)
- Theme presets and OLED surfaces: [theme-and-tokens.md](../theme-and-tokens.md)
