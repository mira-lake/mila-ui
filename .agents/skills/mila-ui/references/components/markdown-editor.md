---
packages: ["ui/markdowneditor"]
---

# Markdown Editor (`ui/markdowneditor`)

Hybrid rich-text and raw-source Markdown editor combining MyGo `github.com/egoist/mygo/ui/richtext` for WYSIWYG writing with `ui/codeeditor` for raw source editing, preserving YAML frontmatter and fenced code-block language tags across round-trips.

## Use / Do Not Use

- Use `markdowneditor.MarkdownEditor` for interactive Markdown authoring that switches cleanly between formatted rich text (`markdowneditor.ModeRich`) and raw syntax-highlighted source (`markdowneditor.ModeSource`).
- Use `markdown.Reader` ([markdown.md](markdown.md)) for read-only formatted documents or streaming assistant replies.
- Use `codeeditor.CodeEditor` ([code-editor.md](code-editor.md)) directly for source-only code files, multi-cursor editing, folding, or find/replace workflows.
- Use `textarea.TextArea` ([textarea.md](textarea.md)) for short plain-text fields without formatting chrome.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/markdowneditor` and `github.com/mira-lake/mila-ui/ui/prop`.
- Primary call: `markdowneditor.MarkdownEditor(state, o)` returning the outer `ui.Element`, with `*markdowneditor.State` and `markdowneditor.Options` (`Label`/`Placeholder` `prop.Text`; `ReadOnly`/`AutoSave` `prop.Bool`; static `Height`/`MaxWidth`/`BodySize`/`Frameless`/`HideToolbar`/`FormattingDefaultOpen`/`HideStatus`/`CodeStyle`/`ColorMode`/`CompactModeToggle`/`HideSaveWhenClean`; `Leading`/`LeadingActions`/`Actions`/`TrailingActions` slots; `OnChange`/`OnSave`/`OnLink`/`OnModeChange`). Panics when `state` is nil. Use native `Element.Disabled`, `Element.Style` (reactive height), and `theme.WithReducedMotion` / `motion.Adopt`.
- Modes & metadata: `markdowneditor.Mode` (`markdowneditor.ModeRich`, `markdowneditor.ModeSource`), `markdowneditor.RoundTripInfo` (`RoundTripInfo.HasLossyBlocks`).
- State methods: `State.SetMarkdown`, `State.RestoreDraft`, `State.Markdown`, `State.Dirty`, `State.Composing`, `State.MarkSaved`, `State.Mode`, `State.SetMode`, `State.CodeStyle`, `State.SetCodeStyle`, `State.ColorMode`, `State.SetColorMode`, `State.FormattingOpen`, `State.SetFormattingOpen`, `State.CanUndo`, `State.CanRedo`, `State.Undo`, `State.Redo`, `State.Info`, `State.WordCount`, `State.CharCount`, `State.Document`, `State.SourceState`, `State.Frontmatter`, `State.Dismiss`.
- Forms: `MarkdownEditor-01` (framed rich/source editor with 36-DIP header, sample switcher, read-only/hide-toolbar toggles, save receipt), `MarkdownEditor-02` (frameless surface with host action slots).

## State, Identity & Host Ownership

- Retain one `*markdowneditor.State` per document and window (never copy after first use). Chain `.Key(...)` in lists, wrap structural chrome toggles (`Frameless`, `HideToolbar`, `HideStatus`, `MaxWidth`, `CompactModeToggle`, `HideSaveWhenClean`) or state switches in `ui.DynamicOn` (calling `State.Dismiss()` before switching states to close overlays and release focus), and update syntax styling live via `State.SetCodeStyle` / `State.SetColorMode`.
- No public `Close()` method exists on `ui/markdowneditor`. Call `markdowneditor.State.Dismiss()` to close open overflow, link, and slash-command popovers and release editing focus while keeping the document reusable; unmounting also cleans up automatically (`Dismiss` is nil-safe and idempotent).
- Load content with `State.SetMarkdown(raw)` outside rendering (replaces the document and releases focus) or `State.RestoreDraft(saved, draft)` for unsaved baselines. Zero-value `State` starts empty in `ModeRich`.
- Check `State.Composing()` before replacing the document. Rich text can show an active input method composition while `State.Dirty()` is false.
- Hosts own persistence, link navigation (`Options.OnLink`), and save confirmation (`Options.OnSave` fires on Save or `Cmd+S`/`Ctrl+S` when writable and `State.Dirty`; call `State.MarkSaved` after persistence succeeds).

## Key Contracts & Pitfalls

- **Byte-exact until edited**: Before edits (and after undoing back to baseline), `State.Markdown` returns original bytes verbatim without rewriting tables, YAML frontmatter, or code fences. Untouched mode switches never rewrite or discard rich undo history.
- **Header `{}` YAML HoverCard & fences**: Leading YAML frontmatter (`State.Frontmatter`) renders a compact `{}` button in the 36-DIP header with a read-only `hovercard.HoverCard` preview (`KeepFocus`); clicking switches to `ModeSource`. Fence info strings bind to paragraph IDs across edits.
- **Unified 36-DIP header & slots**: Pairs `Undo`/`Redo` with `Format` (`KeepFocus`, disabled in `ModeSource`). `Options.Leading` embeds file identity inline (`LeadingActions` follows `{}`; `TrailingActions` follows the mode switch; `< 420` DIP or `CompactModeToggle` compacts the mode switch to one icon). `HideSaveWhenClean` hides disabled Save; true `AutoSave` (`prop.Bool`) replaces manual Save with status-bar `Auto-save`.
- **Floating top-right format pill**: Expanding `Format` (`FormattingDefaultOpen` or `State.SetFormattingOpen`) floats a width-bounded `toolbar.Toolbar` + `×` over `rich-host` with `KeepFocus` (zero text shift, automatic overflow `···`); `Escape` collapses it when no link/slash popover is open.
- **Source preferences & overlays**: `State.SourceState()` returns the `*editor.State` for `ModeSource` (`SoftWrap: true` initialized once, surviving mode switches and `SetMarkdown`). Lossy blocks show a dismissible `ModeRich` notice; `Cmd+K`/`Ctrl+K` opens the link popover; `/` opens the 8-command block menu at the caret. `Height` defaults to `420`, `MaxWidth` to `720` (`< 0` full width), and `Frameless: true` omits outer chrome.

## Related & Next Hop

- Read-only and streaming Markdown: [markdown.md](markdown.md)
- Raw source code editor: [code-editor.md](code-editor.md)
- Code, diff, and AI workbench patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
