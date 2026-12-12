---
packages: ["ui/tag"]
---

# Tag (`ui/tag`)

Compact categorization, semantic status, link, checkable filter, and dual-zone transferable tag pills (`Tag`, `LinkTag`, `CheckableTag`, `AnimatedTags`) separated by native interaction role.

## Use / Do Not Use

- Use `tag.Tag` for static labels, semantic status pills (with optional paint-only `Spin: true`), or host-removable pills (`OnClose`), `tag.LinkTag` for navigable links (`ui.Link`), and `tag.CheckableTag` for boolean filter pills (`ui.CheckboxBase`).
- Use `tag.AnimatedTags` for dual `Selected` / `Available` capability or filter transfer trays with animated soft-focus entry/exit and multi-line flex-wrap reflow.
- Do not use `tag.Tag` for free-text tag creation with keyboard editing and autocomplete; use `ui/taginput`.
- Do not use `tag.CheckableTag` with a `nil` or read-only `ui.Reader[bool]` (or `tag.AnimatedTags` with a `nil` `*ui.Signal[[]string]`) if interactive toggling is expected; those render safely disabled.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/tag`.
- Primary calls: `tag.Tag(label, o)` (`S ui.StringValue`), `tag.LinkTag(label, url, o)` (`S ui.StringValue`), `tag.CheckableTag(checked, label, o)` (`ui.Reader[bool]`, `S ui.StringValue`), and `tag.AnimatedTags(selected, items, o)` (`*ui.Signal[[]string]`, `V ui.ListValue[AnimatedItem]`). Non-nil `*Func` option fields (`ToneFunc`, `VariantFunc`, `SizeFunc`, `PillFunc`, `DotFunc`, `MonospaceFunc`, `ColorFunc`, `BorderlessFunc`, `IconFunc`, `SpinFunc`, `CloseIconFunc`, `CloseLabelFunc`, `DisabledFunc`, `ReduceMotionFunc`, `ExternalFunc`, `ShowClearFunc`, and zone-label `*Func` fields) override their static counterparts reactively.
- Config & data: `tag.Options`, `tag.LinkTagOptions`, `tag.AnimatedTagsOptions`, `tag.AnimatedItem`.
- Tones, variants & density: `tag.Tone` (`tag.TagNeutral`, `tag.TagBrand`, `tag.TagProcessing`, `tag.TagSuccess`, `tag.TagWarning`, `tag.TagDanger`), `tag.Variant` (`tag.Subtle`, `tag.Solid`, `tag.Outline`), `tag.Size` (`tag.TagMedium`, `tag.TagMicro`), `Options.Pill` (full capsule `theme.RadiusPill`), `Options.Dot` (6×6 leading status dot; precedence `Spin` > `Icon` > `Dot`), and `Options.Monospace`.
- Forms: `Tag-01..07` (basic and `LinkTag`, closable tags with prevent-default `OnClose`, status pills with `Spin`, custom `Color` and icons, `CheckableTag` filters, dynamic keyed tags with inline add, dual-zone `AnimatedTags`).

## State, Identity & Host Ownership

- Key dynamic `tag.Tag`, `tag.LinkTag`, `tag.CheckableTag`, and `tag.AnimatedTags` calls with `ui.For` or a stable `.Key(...)` on the returned element using stable item IDs (never slice indexes); `AnimatedItem.ID` must be nonempty and unique (duplicates after the first are ignored).
- Caller owns the writable `*ui.Signal[bool]` passed as `checked` on `CheckableTag` (non-writable `ui.Reader[bool]` or `nil` disables toggling), the `*ui.Signal[[]string]` `selected` and `items` (`ui.ListValue[AnimatedItem]`) on `AnimatedTags`, and the item collection removed on `Tag` `Options.OnClose`.
- No public `Close()` method exists on `ui/tag`; spin, edge, and `AnimatedTags` transfer animations retire automatically on unmount.
- The host owns removal approval (`OnClose` fires intent only—keeping the item in host state prevents removal), `AnimatedTagsOptions.OnClear` custom confirmation, and URL handling on `LinkTag`.

## Key Contracts & Pitfalls

- `Options.Color` overrides `Options.Tone` and automatically resolves accessible contrast ink across light, dark, and OLED appearances; `Borderless: true` suppresses borders on `Subtle` and `Solid` while keeping `Outline` borders intact.
- `Options.Spin` rotates `Icon` at paint time in 24 steps per 1.2s without rebuilding the view, pausing automatically when `Disabled`, hidden, offscreen, or under `ReduceMotion`.
- In `tag.AnimatedTags`, clicking or pressing `Enter`/`Space` moves items between zones (`Delete`/`Backspace` also remove focused selected items), while exiting tag copies stay input-inert during transitions and `OnChange` receives a cloned snapshot of selected IDs.
- Omit `AnimatedTagsOptions.OnClear` when `ShowClear: true` to clear all unlocked (`!Disabled`) selected items automatically, or supply `OnClear` to intercept or confirm.

## Related & Next Hop

- Free-text tag creation and suggestions: [tag-input.md](tag-input.md)
- Semantic status tokens and contrast: [theme-and-tokens.md](../theme-and-tokens.md)
