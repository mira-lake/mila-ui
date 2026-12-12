---
packages: ["ui/markdowneditor"]
---

# Markdown Editor (`ui/markdowneditor`)

Hybrid rich-text and raw-source Markdown editor combining MyGo `github.com/egoist/mygo/ui/richtext` for WYSIWYG writing with `ui/codeeditor` for raw source editing, preserving YAML frontmatter and fenced code-block language tags across round-trips.

## Use / Do Not Use

- Use `markdowneditor.MarkdownEditor` for interactive Markdown authoring that switches cleanly between formatted rich text (`markdowneditor.ModeRich`) and raw syntax-highlighted source (`markdowneditor.ModeSource`).
- Use `markdown.MarkdownReader` ([markdown.md](markdown.md)) for read-only formatted documents or streaming assistant replies.
- Use `codeeditor.CodeEditor` ([code-editor.md](code-editor.md)) directly for source-only code files, multi-cursor editing, folding, or find/replace workflows.
- Use `textarea.TextArea` ([textarea.md](textarea.md)) for short plain-text fields without formatting chrome.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/markdowneditor`.
- Primary call: `markdowneditor.MarkdownEditor(state, o)` returning the outer container `ui.Element`, with `*markdowneditor.State` and `markdowneditor.Options` (`Label`/`LabelFunc`, `Placeholder`/`PlaceholderFunc`, `Height`/`HeightFunc`, `MaxWidth`/`MaxWidthFunc`, `BodySize`/`BodySizeFunc`, `ReadOnly`/`ReadOnlyFunc`, `Frameless`/`FramelessFunc`, `HideToolbar`/`HideToolbarFunc`, `HideStatus`/`HideStatusFunc`, `ReduceMotion`/`ReduceMotionFunc`, `CompactModeToggle`/`CompactModeToggleFunc`, `HideSaveWhenClean`/`HideSaveWhenCleanFunc`, `AutoSave`/`AutoSaveFunc`, `CodeStyle`/`CodeStyleFunc`, `ColorMode`/`ColorModeFunc`, `Disabled`/`DisabledFunc`, plus `Leading`, `LeadingActions`, `Actions`, `TrailingActions` `func()` slots). Panics when `state` is nil.
- Modes & metadata: `markdowneditor.Mode` (`markdowneditor.ModeRich`, `markdowneditor.ModeSource`), `markdowneditor.RoundTripInfo` (`RoundTripInfo.HasLossyBlocks`).
- State methods: `State.SetMarkdown`, `State.RestoreDraft`, `State.Markdown`, `State.Dirty`, `State.MarkSaved`, `State.Mode`, `State.SetMode`, `State.FormattingOpen`, `State.SetFormattingOpen`, `State.CanUndo`, `State.CanRedo`, `State.Undo`, `State.Redo`, `State.Info`, `State.WordCount`, `State.CharCount`, `State.Document`, `State.SourceState`, `State.Frontmatter`, `State.Close`.
- Forms: `MarkdownEditor-01` (framed rich/source editor with 36 DIP header, sample switcher, read-only and hide-toolbar toggles, live save receipt), `MarkdownEditor-02` (frameless embedded surface with host action slots).

## State, Identity & Host Ownership

- Retain one `*markdowneditor.State` per document and window on the host model (never copy after first use). Chain `.Key(...)` on the returned `ui.Element` in lists, and call `State.Close()` before switching states with `ui.DynamicOn` to release the previous editor's focus.
- Call `markdowneditor.State.Close` when retiring a document or closing a window to dismiss open toolbar overflow, link URL, and slash-command popovers; unmounting also runs cleanup automatically. `Close` is safe and idempotent on nil or zero-value `State`.
- Initialize content with `State.SetMarkdown(raw)` outside rendering (calling it on a mounted state replaces the document and releases its focus). Zero-value `State` starts empty in `ModeRich`. For an unsaved document, use `State.RestoreDraft(saved, draft)` on load to keep the saved baseline separate from the editable text.
- Hosts own persistence, link navigation (`Options.OnLink`), and save confirmation (`Options.OnSave` signals user intent from the Save button or `Cmd+S` / `Ctrl+S` when writable and `State.Dirty` is true; call `State.MarkSaved` after persistence succeeds).

## Key Contracts & Pitfalls

- **Byte-exact until edited**: Before any edit (and after undoing back to the loaded snapshot), `State.Markdown` returns original bytes verbatim without rewriting tables, YAML frontmatter, or code fences. Mode switches without edits never incur lossy rewrites or discard rich undo history.
- **Header `{}` YAML HoverCard & fence preservation**: Leading YAML frontmatter (`State.Frontmatter`) renders as a compact `{}` button inside the 36-DIP header with a read-only `hovercard.HoverCard` preview (`KeepFocus`, never steals selection); clicking switches to `ModeSource`. Fence info strings bind to paragraph IDs across edits.
- **Unified 36-DIP header & host slots**: Pairs `Undo` and `Redo` with `Format` (`KeepFocus`, disabled in `ModeSource`). Setting `Options.Leading` embeds host identity inline (`LeadingActions` follows `{}`; `TrailingActions` follows the mode switch; `< 420` DIP or `CompactModeToggle` compacts mode switch to a single icon). `HideSaveWhenClean` omits disabled Save; `AutoSave` suppresses manual Save and shows status-bar `Auto-save`.
- **Floating top-right format pill**: Expanding `Format` (`FormattingDefaultOpen` or `State.SetFormattingOpen`) floats a width-bounded `toolbar.Toolbar` + `×` button over `rich-host` with `KeepFocus` (zero downward text shift, automatic overflow `···`). `Escape` collapses it when no link or slash popover is open.
- **Preserved source preferences**: `State.SourceState()` returns the `*editor.State` for `ModeSource`, initializing `SoftWrap: true` once so caller edits to wrap, line numbers, indent guides, whitespace, and tab size survive mode switches and `SetMarkdown`.
- **Overlays, guardrails & sizing**: Lossy blocks show a dismissible `ModeRich` notice. `Cmd+K`/`Ctrl+K` opens the link URL popover; `/` opens the 8-command block menu at the caret. `Height` defaults to `420`, `MaxWidth` to `720` (`< 0` full width), and `Frameless: true` omits outer chrome.

## Related & Next Hop

- Read-only and streaming Markdown: [markdown.md](markdown.md)
- Raw source code editor: [code-editor.md](code-editor.md)
- Code, diff, and AI workbench patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
