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
- Primary call & state: `spoiler.Text(c, s, value, o)` with `*spoiler.State`, `spoiler.Options`, and `spoiler.Variant` (`spoiler.Grain`, `spoiler.Veil`, `spoiler.Pixel`).
- State helper: `State.Reset()` clears the observed text and re-conceals on the next build; `State.Revealed` can also be read or written directly by the host.
- Forms: `Spoiler-01..03` (drifting `spoiler.Grain` speck wave, Gaussian-blurred `spoiler.Veil` capsules with independent `button.CopyButton`, diamond-wave `spoiler.Pixel` cell matrix).

## State, Identity & Host Ownership

- Key every `spoiler.Text` call with `c.Key(...)` tied to the original record ID.
- Retain one `spoiler.State` per record and window (zero value starts concealed; used only on the UI thread). Changing `value` automatically re-conceals; switching between two records that happen to share identical `value` text requires separate states or calling `State.Reset()`.
- No public `Close()` method exists on `spoiler.State`; paint-only frame scheduling stops automatically when revealed, disabled, offscreen, or unmounted.
- The host owns record switching, auto-hide timers, window-blur policies, and optional copy actions.

## Key Contracts & Pitfalls

- `spoiler.Text` renders the exact same native text layout (wrapping, 4/8 DIP padding, 14/20 DIP typography, `Options.Width` defaulting to 240 DIPs) in both states so revealing never causes layout reflow.
- While concealed, the native text is marked `Invisible` and omitted from accessibility descriptions and selection; `Escape` on a focused revealed control conceals it again and keeps focus on the toggle button.
- Passing `nil` state or empty `value` disables the concealed control; setting `Options.Disabled` blocks toggling while keeping an already revealed value visible.
- `spoiler.Grain`, `spoiler.Veil`, and `spoiler.Pixel` draw synthetic cover silhouettes rather than blurring real glyphs; `Options.ReduceMotion` or system reduced motion shows a static cover with immediate toggling.

## Related & Next Hop

- Pairing with gated copy actions: [button.md](button.md)
- Semantic tokens and motion preferences: [theme-and-tokens.md](../theme-and-tokens.md)
