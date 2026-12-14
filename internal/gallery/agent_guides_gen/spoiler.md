---
packages: ["ui/spoiler"]
---

# Spoiler (`ui/spoiler`)

Native click-to-reveal text cover (`spoiler.Text`) supporting grain, frosted blur, and pixel concealment variants with identical wrapped layout before and after reveal.

## Use / Do Not Use

- Use `spoiler.Text` to mask sensitive or spoiler text already held by the client (keys, account identifiers, secrets) behind an explicit user toggle.
- Use `ui/skeleton` when content is not yet loaded rather than concealing placeholders.
- Do not put the secret value inside `Options.Label`; `Label` is exposed to assistive technology while concealed.
- Do not rely on `ui/spoiler` for authorization, automatic idle timeouts, or clipboard clearing; the host owns access control and `button.CopyButton` actions.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/spoiler`.
- Primary call & state: `spoiler.Text(state, value, o)` (`state` is `*spoiler.State`, `value` accepts any `ui.StringValue`, static or reactive) with `spoiler.Options` (`Label prop.Text`, `Variant`, `Width`) and `spoiler.Variant` (`spoiler.Grain`, `spoiler.Veil`, `spoiler.Pixel`). Disable via native `.Disabled(...)` on the returned element, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- State helpers: `spoiler.NewState()`, `State.Revealed()` (reactive read), `State.PeekRevealed()` (non-subscribing read), `State.SetRevealed(bool)`, and `State.Reset()` (conceals immediately, releases the observed text, and keeps reactive subscribers attached).
- Forms: `Spoiler-01..03` (drifting `spoiler.Grain` speck wave, Gaussian-blurred `spoiler.Veil` capsules with independent `button.CopyButton`, diamond-wave `spoiler.Pixel` cell matrix).

## State, Identity & Host Ownership

- Retain one `spoiler.State` per original record and window (zero value starts concealed; used only on the UI thread), and key reorderable lists with `ui.For` by record ID (or `.Key(...)` on sibling elements). Changing `value` automatically re-conceals; switching between two records that happen to share identical `value` text requires separate states or calling `State.Reset()`.
- No public `Close()` method exists on `spoiler.State`; paint-only frame scheduling stops automatically when revealed, disabled, offscreen, or unmounted.
- The host owns record switching, auto-hide timers, window-blur policies, and optional copy actions.

## Key Contracts & Pitfalls

- `spoiler.Text` renders the exact same native text layout (wrapping, 4/8 DIP padding, `tok.Typography.Body` size on `20/14` line-height, `Options.Width` defaulting to 240 DIPs) in both states so revealing never causes layout reflow.
- While concealed, the native text is marked `Invisible` and omitted from accessibility descriptions and selection; while revealed, the value is exposed as the button's accessible description, and `Escape` on a focused revealed control conceals it again while keeping focus on the toggle button.
- Passing `nil` state or empty `value` disables the concealed control; disabling via native `.Disabled(...)` (or an ancestor) blocks toggling while keeping an already revealed value visible.
- `spoiler.Grain`, `spoiler.Veil`, and `spoiler.Pixel` draw synthetic cover silhouettes rather than blurring real glyphs; scoped `theme.WithReducedMotion`, window `motion.Adopt`, and system reduced motion show a static cover with immediate toggling.

## Related & Next Hop

- Pairing with gated copy actions: [button.md](button.md)
- Semantic tokens and motion preferences: [theme-and-tokens.md](../theme-and-tokens.md)
