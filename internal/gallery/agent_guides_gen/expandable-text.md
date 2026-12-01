---
packages: ["ui/expandabletext"]
---

# ExpandableText (`ui/expandabletext`)

Measured plain-text preview that clamps overflowing lines with an edge fade and toggles full expansion without mutating or truncating host text.

## Use / Do Not Use

- Use `expandabletext.Text` for plain multi-line instructions, logs, or descriptions that should fold to a bounded line budget (`Options.Lines`, default 3) with a "Read more" / "Show less" disclosure.
- Use `Options.FadeBackground` set to the enclosing opaque surface color to paint an edge fade cleanly instead of alpha-masking the entire text viewport.
- Do not use for rich Markdown, clickable links, or embedded widgets; `expandabletext.Text` has no content slot and renders literal plain text (use `ui/markdown` or [expandable-card.md](expandable-card.md)).
- Do not use for inline rename/editing; use `editabletext.Text` ([editable-text.md](editable-text.md)).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/expandabletext`.
- Primary call: `expandabletext.Text(c, expanded, value, o)` with `*bool`, `string`, and `expandabletext.Options`.
- Forms: `ExpandableText-01..03` (default expandable text, compact custom-line instructions, multi-paragraph expandable text).

## State, Identity & Host Ownership

- Key each `expandabletext.Text` by stable object ID via `c.Key(...)` and retain `expanded` (`*bool`) on the original object and window (`nil` keeps the full text permanently open).
- No public `Close()` method exists on `ui/expandabletext`; the returned `ui.Element` is build-scoped.
- The host owns `value`, localized `Options.MoreLabel` / `Options.LessLabel` overrides, and full-text copy actions (always copying `value`).

## Key Contracts & Pitfalls

- Updating or appending `value` never resets `*expanded`; native text selection is enabled only when fully expanded or when the text fits without clamping (disabled while folded to avoid invisible selection/focus).
- The full plain text remains present in accessibility metadata even while visually clamped.
- `Options.Lines` is a maximum line-box budget (`3` by default) that omits trailing empty preview lines; `Options.LineHeight` is a multiplier defaulting to `1.6`.
- `Options.Duration` defaults to `240 * time.Millisecond` when non-positive, and `Options.Ease` defaults to `ui.EaseOut` (must be monotone `0..1`); both respect `Options.ReduceMotion` and system preferences.

## Related & Next Hop

- Expandable rich containers: [expandable-card.md](expandable-card.md)
- Surface colors for `FadeBackground`: [theme-and-tokens.md](../theme-and-tokens.md)
