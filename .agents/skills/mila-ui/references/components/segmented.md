---
packages: ["ui/segmented"]
---

# Segmented (`ui/segmented`)

Single-choice segmented control built on native radio semantics with animated selection indicator, supporting text, icon+text, icon-only, equal-width block, capsule round, and vertical layouts.

## Use / Do Not Use

- Use `segmented.Segmented` for 2–5 mutually exclusive, always-visible mode or view switches (`Day` / `Week` / `Month`, `List` / `Grid`, compact density/size modes).
- Use `segmented.StyleChoice` when applying the same segmented face styling to custom native `SegmentedBase` or `TabsBase` choices.
- Do not use `ui/segmented` for long or searchable option lists (`components/picker.md`), rich descriptions (`components/radio-cards.md`), or independent boolean toggles (`ui/toggle`).
- Do not omit `SegmentOption.Label` when `Options.IconOnly: true`; labels remain mandatory for tooltips and screen-reader accessibility.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/segmented`.
- Primary calls: `segmented.Segmented[T](c, &selected, options, o)` and `segmented.StyleChoice(c, item, selected)`.
- Types: `segmented.SegmentOption` (`ID`, `Label`, `Description`, `Icon`, `Disabled`, `Width`, `MenuOpen`, `MenuLabel`, `RenderMenu`) and `segmented.Options` (`Label`, `Size`, `Block`, `Vertical`, `Round`, `IconOnly`, `Disabled`, `ReduceMotion`, `OnChange`).
- Forms: `Segmented-01..Segmented-08` (text, icon+text, icon-only, equal-width `Block`, `Size` Small/Medium/Large, `Round` capsule, `Vertical` stack, fixed-width integrated dropdown menu segment).

## State, Identity & Host Ownership

- Key `segmented.Segmented` with `c.Key(...)` among siblings and supply unique, non-empty `SegmentOption.ID` values.
- Retain the `*T` (`~string`) selected ID pointer and any `SegmentOption.MenuOpen` (`*bool`) pointer on host state; no retained widget state struct or public `Close()` method exists on `ui/segmented`.
- Host owns persistence, view switching, menu item selection (typically updating `*selected`, option label, and `*MenuOpen = false`), and `Options.OnChange(id)` side effects (called after native radio input updates `*selected`).

## Key Contracts & Pitfalls

- `Tab` enters the segmented control as a single group stop; `Left`/`Right` (or `Up`/`Down` when `Vertical: true`) and `Home`/`End` move selection across enabled options.
- `SegmentOption.Width > 0` pins a horizontal non-`Block` segment's width in DIPs, clipping overlong labels with an ellipsis and tooltip so dynamic label renames never resize or shift neighboring segments.
- Pairing `SegmentOption.MenuOpen` with `SegmentOption.RenderMenu` embeds a divider-free dropdown chevron inside the shared segment capsule and sliding thumb: clicking an unselected segment selects it directly, clicking the chevron or an already-selected segment toggles the menu, and disabling or hiding the window closes `*MenuOpen`.
- `Options.Size` defaults to `button.Medium` (`36` DIP item height), with `button.Mini` (`20`), `button.Compact` (`24`), `button.Small` (`28`), and `button.Large` (`44`) sharing control heights with `ui/button` and `ui/input`.
- `Options.Block: true` splits available parent width equally and wraps cleanly if uniform minimum item widths exceed a single row; `Options.IconOnly` items stay square unless no `Icon` is provided (which falls back to text).
- `Options.ReduceMotion` and system `ReduceMotion` snap the sliding indicator immediately with zero idle frames.

## Related & Next Hop

- Form choice ergonomics: [patterns-forms.md](../patterns-forms.md)
- Rich multi-line option cards: [radio-cards.md](radio-cards.md)
