---
packages: ["ui/tag"]
---

# Tag (`ui/tag`)

Compact categorization, semantic status, link, checkable filter, and dual-zone transferable tag pills (`Tag`, `LinkTag`, `CheckableTag`, `AnimatedTags`) separated by native interaction role.

## Use / Do Not Use

- Use `tag.Tag` for static labels, semantic status pills (with optional paint-only `Spin: prop.True`), or host-removable pills (`OnClose`), `tag.LinkTag` for navigable links (`ui.Link`), and `tag.CheckableTag` for boolean filter pills (`ui.CheckboxBase`).
- Use `tag.AnimatedTags` for dual `Selected` / `Available` capability or filter transfer trays with animated soft-focus entry/exit and multi-line flex-wrap reflow.
- Do not use `tag.Tag` for free-text tag creation with keyboard editing and autocomplete; use `ui/taginput`.
- Do not use `tag.CheckableTag` with a `nil` `*ui.Signal[bool]` (or `tag.AnimatedTags` with a `nil` `*ui.Signal[[]string]`) if interactive toggling is expected; those render safely disabled.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/tag`.
- Primary calls: `tag.Tag(label, o)` (`S ui.StringValue`), `tag.LinkTag(label, url, o)` (`S ui.StringValue`), `tag.CheckableTag(checked, label, o)` (`*ui.Signal[bool]`, `S ui.StringValue`), and `tag.AnimatedTags(selected, items, o)` (`*ui.Signal[[]string]`, `V ui.ListValue[AnimatedItem]`). Reactive option fields use `prop.Text`, `prop.Bool` (`Spin`), and getters (`Tone`, `Color`, `Icon`, `CloseIcon`); disable controls via native `.Disabled(...)` on the returned element, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Config & data: `tag.Options`, `tag.LinkTagOptions`, `tag.AnimatedTagsOptions`, `tag.AnimatedItem`.
- Tones, variants & density: `tag.Tone` (`tag.Neutral`, `tag.Brand`, `tag.Processing`, `tag.Success`, `tag.Warning`, `tag.Danger`), `tag.Variant` (`tag.Subtle`, `tag.Solid`, `tag.Outline`), `tag.Size` (`tag.Medium`, `tag.Micro`), `Options.Pill` (full capsule `theme.RadiusPill`), `Options.Dot` (6×6 leading status dot; precedence `Spin` > `Icon` > `Dot`), and `Options.Monospace`.
- Forms: `Tag-01..07` (basic and `LinkTag`, closable tags with prevent-default `OnClose`, status pills with `Spin`, custom `Color` and icons, `CheckableTag` filters, dynamic keyed tags with inline add, dual-zone `AnimatedTags`).

## State, Identity & Host Ownership

- Key dynamic `tag.Tag`, `tag.LinkTag`, `tag.CheckableTag`, and `tag.AnimatedTags` lists with `ui.For` using stable item IDs (never slice indexes; `.Key(...)` alone is only for automation targeting and does not preserve identity or focus across reorders); `AnimatedItem.ID` must be nonempty and unique (duplicates after the first are ignored).
- Caller owns the writable `*ui.Signal[bool]` passed as `checked` on `CheckableTag` (`nil` disables toggling), the `*ui.Signal[[]string]` `selected` and `items` (`ui.ListValue[AnimatedItem]`) on `AnimatedTags`, and the item collection removed on `Tag` `Options.OnClose`.
- No public `Close()` method exists on `ui/tag`; spin, edge, and `AnimatedTags` transfer animations retire automatically on unmount.
- The host owns removal approval (`OnClose` fires intent only—keeping the item in host state prevents removal), `AnimatedTagsOptions.OnClear` custom confirmation, and URL handling on `LinkTag`.

## Key Contracts & Pitfalls

- Use `OnChange` to observe user changes to `tag.CheckableTag` because setting its single `OnClick` handler replaces the built-in toggle.
- `Options.Color` overrides `Options.Tone` and automatically resolves accessible contrast ink across light, dark, and OLED appearances; `Borderless: true` suppresses borders on `Solid` tags and on `Subtle` base surfaces whose resolved fill is neither transparent nor equal to the canvas surface, while keeping `Outline` borders intact (unchecked `Solid` `CheckableTag` uses the `Subtle` base surface, and checked `Subtle` evaluates `Borderless` on its base surface before OLED wash).
- `Options.Spin` (`prop.Bool`) rotates `Icon` at paint time in 24 steps per 1.2s without rebuilding the view, pausing automatically when disabled via `.Disabled(...)`, hidden, offscreen, or under reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or system preference).
- In `tag.AnimatedTags`, clicking or pressing `Enter`/`Space` moves items between zones (`Delete`/`Backspace` also remove focused selected items), while exiting tag copies stay input-inert during transitions and `OnChange` receives a cloned snapshot of selected IDs.
- With `ShowClear`, Clear appears only when a selected ID is in the current catalog, including when `OnClear` is supplied.
- Omit `AnimatedTagsOptions.OnClear` when `ShowClear: true` to clear only unlocked (`!Disabled`) selected items present in the current catalog—retaining locked items and IDs absent from the catalog—or supply `OnClear` to intercept or confirm (`SelectedTitle`, `AvailableTitle`, `SelectedEmpty`, `AvailableEmpty`, and `ClearLabel` override default localized copy via `prop.Text`).

## Related & Next Hop

- Free-text tag creation and suggestions: [tag-input.md](tag-input.md)
- Semantic status tokens and contrast: [theme-and-tokens.md](../theme-and-tokens.md)
