---
packages: ["ui/link"]
---

# Link (`ui/link`)

Accessible native hyperlink and inline navigation target wrapping `ui.Link`, supporting standalone decorated links with leading or external indicators as well as plain inline links inside `ui.RichText`.

## Use / Do Not Use

- Use `link.Link` for meaningful navigation destinations (routed in-app pages or external URLs) where native link accessibility and focus apply.
- Use `link.Navigation` for navigation-styled links that support muted secondary states.
- Do not use `ui/link` for in-page actions without a destination URL; use `ui/button` instead.
- Do not set `Options.Icon` or `Options.External` on links embedded inside `ui.RichText`; native inline text ignores element padding and breaks flow wrapping.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/link`.
- Primary calls: `link.Link(label, url, o)` and `link.Navigation(label, url, o, muted)` with `link.Options` (where `label` accepts any `ui.StringValue`: `string`, `func() string`, `*ui.Signal[string]`, `*ui.Memo[string]`, or `*ui.Async[string]`).
- `link.Options` fields: `Disabled`, `DisabledFunc`, `Underline`, `UnderlineFunc`, `External`, `ExternalFunc`, `Icon` (`*ui.SVG`), `IconFunc` (non-nil `*Func` fields reactively override their static counterparts).
- Forms: `Link-01..Link-03` (basic standalone link, inline undecorated links inside `ui.RichText`, decorated standalone links with `Icon` and `External`).

## State, Identity & Host Ownership

- `url` is fixed at mount (wrap in `ui.DynamicOn` if the destination URL changes), while `label` and `*Func` options update reactively; key dynamic lists of links with `ui.For`.
- No retained state struct or public `Close()` method exists on `ui/link`; returned elements remain valid until unmount.
- The host owns destination validity, URL policy, authorization, and opening mechanism (`ui.Router` push for relative paths or host URL opener for external resources).

## Key Contracts & Pitfalls

- An empty URL disables the link just like `Options{Disabled: true}`, rendering with disabled text tokens and suppressing activation.
- `Options{Underline: true}` (or `UnderlineFunc`) keeps the underline continuously visible; omitting it still shows the native hover underline.
- `Options{External: true}` (or `ExternalFunc`) adds a trailing external glyph and localized accessible description without forcing a new browser tab or skipping host URL policy.
- Standalone links with `Icon`/`IconFunc` or `External`/`ExternalFunc` install `DrawOver` to paint icon slots (leaving `Draw` free), while undecorated links leave both untouched so `ui.RichText` inline wrapping stays intact.
- `Click` and `Enter` activate the destination; `Space` retains native scroll behavior rather than activating links.

## Related & Next Hop

- Inline action triggers vs navigation: [button.md](button.md)
- Semantic tokens and focus contrast: [theme-and-tokens.md](../theme-and-tokens.md)
