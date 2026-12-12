---
packages: ["ui/codeblock"]
---

# CodeBlock (`ui/codeblock`)

Syntax-highlighted read-only code display with optional line numbers, soft wrap, find controls, collapsible header, line highlights, copy button, and live output following.

## Use / Do Not Use

- Use `codeblock.CodeBlock` for read-only source snippets, terminal logs, and streaming output snapshots with per-block syntax palette scoping.
- Use `codeblock.CodeThemeFor` or `codeblock.CodeStyles` when resolving a syntax `*editor.Theme` shared with `ui/codeeditor` ([code-editor.md](code-editor.md)) or `ui/diffviewer` ([diff-viewer.md](diff-viewer.md)).
- Do not use for editable source buffers or find-and-replace editing; use `codeeditor.CodeEditor` ([code-editor.md](code-editor.md)).
- Do not use for prose Markdown blocks or inline code spans; use `ui/markdown`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/codeblock` (and `github.com/egoist/mygo/ui` for `ui.StringValue`, `ui.Signal`, and `ui.Element`).
- Primary call: `codeblock.CodeBlock(state, source, o) ui.Element` for any `ui.StringValue` source and `*codeblock.State` with `codeblock.Options` (including `StateFunc` and `*Func` reactive overrides for `Title`, `Language`, `Label`, `Copy`, `Collapsible`, `Controls`, `HideHeader`, `Compact`, `Embedded`, `FollowOutput`, `ReduceMotion`, `Disabled`, `Height`, `MaxHeight`, `Style`, `ColorMode`, `Theme`, and `Highlights`), `codeblock.CodeLineRange`, `codeblock.CodeStyle` (`codeblock.CodeStyleAuto`, `codeblock.CodeStyleMila`, `codeblock.CodeStyleClassic`, `codeblock.CodeStyleCatppuccin`, `codeblock.CodeStyleGitHub`, `codeblock.CodeStyleTokyoNight`, `codeblock.CodeStyleDracula`), and `codeblock.CodeColorMode` (`codeblock.CodeColorAuto`, `codeblock.CodeColorLight`, `codeblock.CodeColorDark`).
- Theme helpers: `codeblock.CodeTheme`, `codeblock.CodeThemeFor`, `codeblock.CodeStyles`, `codeblock.ResolveStyle`, `codeblock.ResolveStyleFor`, `codeblock.ApplyFace`, and `codeblock.AppearanceState`.
- Forms: `CodeBlock-01..11` (basic, numbered, wrapping, collapsible, languages, host toolbar, highlighted line ranges, live updating/follow-output, large virtualized block, syntax themes, theme comparison).

## State, Identity & Host Ownership

- Retain one `*codeblock.State` per code object and window; the zero value is ready inside or outside a window, and all `State` methods tolerate a nil receiver. Passing `nil` without `StateFunc` allocates element-local state until unmount; use `Options.StateFunc` to switch owners (returning `nil` from `StateFunc` allocates an independent local `State`), and chain `.Key(...)` on the returned `ui.Element` for sibling or dynamic lists.
- No public `Close()` method exists on `ui/codeblock`; release `*codeblock.State` when the reading object is removed.
- The host owns `source` (pass a static `string` for fixed snapshots or `*ui.Signal[string]`/`func() string` for live updates), declared `Options.Language`/`LanguageFunc`, `Options.Highlights`/`HighlightsFunc`, and synchronous `Options.Actions` (`func()`) toolbar slots; `State.SetSource` replaces snapshots while keeping raw byte selection and scroll.

## Key Contracts & Pitfalls

- `State.Source` and `Options.Copy` preserve exact original bytes (including CRLF), whereas native editor `Ctrl+C`/menu copy uses normalized LF buffer semantics; use `State.SelectedSource` (and `State.ViewOffset` / `State.RawOffset`) when exporting exact original bytes.
- `Options.FollowOutput: true` (or `FollowOutputFunc`) scrolls along with incoming snapshots while the reader is at the end, pausing when the user scrolls back or selects text and offering a header jump button; `State.ScrollTo(line)` reveals a one-based line with a brief locate pulse.
- When `Options.Height == 0`, the body sizes to short logical content up to `Options.MaxHeight` (320 DIP by default, with an 84 DIP floor for standard blocks); `Options.Compact` or `Options.Embedded` adapt header chrome and remove the 84 DIP floor for inline cards.
- Passing a custom `Options.Theme` (`*editor.Theme`) overrides `Options.Style` and `Options.ColorMode`; `Options.ReduceMotion` snaps toolbar/copy motion and softens locate-pulse highlights alongside system reduced motion, and both `Options.Disabled`/`DisabledFunc` and outer `.Disabled(...)` are honored.

## Related & Next Hop

- Code, diff, and AI workbench patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Theme and syntax palette overview: [theme-and-tokens.md](../theme-and-tokens.md)
