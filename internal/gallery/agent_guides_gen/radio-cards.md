---
packages: ["ui/radiocard"]
---

# Radio Cards (`ui/radiocard`)

Selectable radio option cards (`RadioCards`) supporting wrapping grids or full-width stacked lists with icons, metadata, and previews, plus theme appearance preview cards (`AppearanceCards`).

## Use / Do Not Use

- Use `radiocard.RadioCards` for rich single-choice options that benefit from descriptions, leading icons, metadata tags, or non-interactive `Preview` thumbnails.
- Use `radiocard.AppearanceCards` for explicit `theme.AppearanceMode` (Light / Dark / Black) selection with built-in miniature window previews.
- Do not use `ui/radiocard` for multi-select cards (`ui/checkboxcard`), compact segmented bars (`ui/segmented`), or interactive controls inside `Options.Preview` (nested controls break radio semantics).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/radiocard`.
- Primary calls: `radiocard.RadioCards[T](selected, options, o) ui.Element` (`selected` is `ui.Reader[T]` where `T ~string`, `options` is `ui.ListValue[radiocard.Option]`) and `radiocard.AppearanceCards(selected, o) ui.Element` (`selected` is `ui.Reader[theme.AppearanceMode]`).
- Types & layouts: `radiocard.Option`, `radiocard.Options`, `radiocard.AppearanceCardsOptions`, `radiocard.Layout` (`radiocard.Grid`, `radiocard.List`).
- Static vs reactive options: `Options` and `AppearanceCardsOptions` pair `Label`, `Disabled`, and `ReduceMotion` with reactive `*Func` counterparts (`LabelFunc`, `DisabledFunc`, `ReduceMotionFunc`).
- Forms: `RadioCards-01..RadioCards-06` (responsive card grid, list layout, leading icons, custom non-interactive previews, disabled options with `DisabledReason`, appearance-adaptive surfaces).

## State, Identity & Host Ownership

- Use unique, nonempty sibling `Option.ID` values. Labels may repeat. A static slice is shallow-copied at mount. For a live list, pass `func() []radiocard.Option` or a `*ui.Signal`, `*ui.Memo` or `*ui.Async` of that slice.
- Pass a writable `*ui.Signal[T]` (or `*ui.Signal[theme.AppearanceMode]`) to allow selection changes, or a read-only `ui.Reader[T]` (or `nil`) for a read-only display; no retained widget state struct or public `Close()` method exists on `ui/radiocard`.
- Host owns persistence, theme adoption (`theme.Adopt`), and `OnChange` side effects (fired after native radio input updates the writable signal only when selection changes).

## Key Contracts & Pitfalls

- `Options.Preview(id)` takes no context and must return purely decorative/visual content without focusable or clickable controls inside the card; bind changing preview content to signals.
- `Option.Disabled` or a nonempty `Option.DisabledReason` disables the option while displaying the reason text cleanly inside the card; `Options.Disabled` / `DisabledFunc` gates the group while preserving selected values.
- `Options.MinCardWidth` defaults to `160` DIP in `Grid` mode and collapses cleanly to one column on narrow containers; `Options.DescriptionSize` adjusts supporting copy size (defaulting to caption size); `Options.Compact: true` uses tighter 8-DIP spacing, `10×12` padding, single-line caption titles, and a centered 14-DIP indicator. `List` stacks full-width rows.
- Set `AppearanceCardsOptions` labels explicitly (`LightLabel`, `DarkLabel`, `BlackLabel`) for localized cards, and keep `ReduceMotion` / `ReduceMotionFunc` when disabling selection transitions locally.

## Related & Next Hop

- See [appearance.md](appearance.md) for `AppearanceCards-01`.

- Three-tier mode and preset picker (`ui/appearance`): [appearance.md](appearance.md)
- Form selection controls and picker alternatives: [patterns-forms.md](../patterns-forms.md)
- Theme presets and OLED surfaces: [theme-and-tokens.md](../theme-and-tokens.md)
