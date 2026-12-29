---
packages: ["ui/segmented"]
---

# Segmented (`ui/segmented`)

Single-choice segmented control built on native radio semantics with animated selection indicator, supporting text, icon+text, icon-only, equal-width block, capsule round, and vertical layouts.

## Use / Do Not Use

- Use `segmented.Segmented` for 2–5 mutually exclusive, always-visible mode or view switches (`Day` / `Week` / `Month`, `List` / `Grid`, compact density/size modes). Set `Options.Recessed` on cards matching the default track (`theme.SurfaceTokens.Base`). Leave it off on `theme.SurfaceTokens.Canvas` and flat settings rows. Pure black keeps its standard track.
- Use `segmented.StyleChoice` when applying the same segmented face styling to custom native `SegmentedBase` or `TabsBase` choices.
- Do not use `ui/segmented` for long or searchable option lists ([picker.md](picker.md)), rich descriptions ([radio-cards.md](radio-cards.md)), or independent boolean toggles (`ui/toggle`).
- Do not omit `SegmentOption.Label` when `Options.IconOnly: true`; labels remain mandatory for tooltips and screen-reader accessibility.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/segmented`.
- `segmented.Segmented[T](selected, options, o) ui.Element` takes `*ui.Signal[T]` for `T ~string` and `ui.ListValue[segmented.SegmentOption]`.
- `segmented.StyleChoice(item, selected) ui.Element` accepts `ui.BoolValue` (`~bool`, `func() bool`, `*ui.Signal[bool]`, or `*ui.Memo[bool]`). For a `ui.Reader[bool]` variable, pass its `Get` method as a function.
- Types: `segmented.SegmentOption` (`ID`, `Label`, `Description`, `Icon`, `Disabled`, `Width`, `MenuOpen`, `MenuLabel`, `RenderMenu func(parts *ui.MenuParts)`) and `segmented.Options` (`Label prop.Text`, `Size theme.ControlSize`, `Block`, `Vertical`, `Round`, `Recessed`, `IconOnly`, `OnChange`). Disable via native `.Disabled(...)` on the returned element, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Forms: `Segmented-01..Segmented-08` (text, icon+text, icon-only, equal-width `Block`, `Size` Small/Medium/Large, `Round` capsule, `Vertical` stack, fixed-width integrated dropdown menu segment).

## State, Identity & Host Ownership

- Supply unique, nonempty sibling `SegmentOption.ID` values. A static slice is shallow-copied at mount. For a live list, pass `func() []segmented.SegmentOption`, `*ui.Signal`, or `*ui.Memo` of that slice.
- Pass a writable `*ui.Signal[T]` (`T ~string`) for interactive selection, or `nil` for a disabled display; retain any `SegmentOption.MenuOpen` (`*ui.Signal[bool]`) on host state. No retained widget state struct or public `Close()` method exists on `ui/segmented`.
- Host owns persistence, view switching, menu item selection (typically updating `selected`, option label, and calling `Set(false)` on `MenuOpen`), and `Options.OnChange(id)` side effects (called after native radio input updates the writable signal).

## Key Contracts & Pitfalls

- `Tab` enters the segmented control as a single group stop; `Left`/`Right` (or `Up`/`Down` when `Vertical: true`) and `Home`/`End` move selection across enabled options.
- `SegmentOption.Width > 0` pins a horizontal non-`Block` segment's width in DIPs, clipping overlong labels with an ellipsis and tooltip so dynamic label renames never resize or shift neighboring segments.
- Pairing `SegmentOption.MenuOpen` (`*ui.Signal[bool]`) with `SegmentOption.RenderMenu(parts *ui.MenuParts)` embeds a divider-free dropdown chevron inside the shared segment capsule and sliding thumb: clicking an unselected segment selects it directly, clicking the chevron or an already-selected segment toggles `*MenuOpen`, and disabling or hiding the window closes it.
- `Options.Size` defaults to `theme.ControlMedium` (`36` DIP item height), with `theme.ControlMini` (`20`), `theme.ControlCompact` (`24`), `theme.ControlSmall` (`28`), and `theme.ControlLarge` (`44`) sharing control heights with `ui/button` and `ui/input`.
- `Options.Block: true` splits available parent width equally and wraps cleanly if uniform minimum item widths exceed a single row (falling back to zero minimum width when the track itself is narrower); `Options.IconOnly` items stay square unless no `Icon` is provided (which falls back to text).
- Scoped `theme.WithReducedMotion`, window motion policy (`motion.Adopt`), and system `ReduceMotion` snap the sliding indicator immediately with zero idle frames.

## Related & Next Hop

- Form choice ergonomics: [patterns-forms.md](../patterns-forms.md)
- Rich multi-line option cards: [radio-cards.md](radio-cards.md)
