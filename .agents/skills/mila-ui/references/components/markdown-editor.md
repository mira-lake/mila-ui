---
packages: ["ui/markdowneditor"]
---

# Markdown Editor (`ui/markdowneditor`)

Hybrid Markdown editor with MyGo `github.com/egoist/mygo/ui/richtext` and `ui/codeeditor`. It preserves YAML frontmatter and fence language tags.

## Use / Do Not Use

- Use `markdowneditor.MarkdownEditor` to switch between rich text and syntax-highlighted Markdown source.
- Use `markdown.Reader` ([markdown.md](markdown.md)) for read-only formatted documents or streaming assistant replies.
- Use `codeeditor.CodeEditor` ([code-editor.md](code-editor.md)) directly for source-only code files, multi-cursor editing, folding, or find/replace workflows.
- Use `textarea.TextArea` ([textarea.md](textarea.md)) for short plain-text fields without formatting chrome.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/markdowneditor` and `github.com/mira-lake/mila-ui/ui/prop`.
- Primary call: `markdowneditor.MarkdownEditor(state, o)` returning the outer `ui.Element`, with `*markdowneditor.State` and `markdowneditor.Options` (`Label`/`Placeholder` `prop.Text`; `ReadOnly`/`AutoSave` `prop.Bool`; static `Height`/`MaxWidth`/`BodySize`/`Frameless`/`HideToolbar`/`FormattingDefaultOpen`/`HideStatus`/`CodeStyle`/`ColorMode`/`CompactModeToggle`/`HideSaveWhenClean`; `Leading`/`LeadingActions`/`Actions`/`TrailingActions` slots; `OnChange`/`OnSave`/`OnLink`/`OnModeChange`). Panics when `state` is nil. Use native `Element.Disabled`, `Element.Style` (reactive height), and `theme.WithReducedMotion` / `motion.Adopt`.
- Modes & metadata: `markdowneditor.Mode` (`markdowneditor.ModeRich`, `markdowneditor.ModeSource`), `markdowneditor.RoundTripInfo` (`RoundTripInfo.HasLossyBlocks`).
- State methods: `State.SetMarkdown`, `State.RestoreDraft`, `State.Markdown`, `State.Dirty`, `State.Composing`, `State.MarkSaved`, `State.MarkSavedAs`, `State.SaveConfirmation`, `State.Mode`, `State.SetMode`, `State.CodeStyle`, `State.SetCodeStyle`, `State.ColorMode`, `State.SetColorMode`, `State.FormattingOpen`, `State.SetFormattingOpen`, `State.CanUndo`, `State.CanRedo`, `State.Undo`, `State.Redo`, `State.Info`, `State.WordCount`, `State.CharCount`, `State.Document`, `State.SourceState`, `State.Frontmatter`, `State.Dismiss`.
- Forms: `MarkdownEditor-01` (framed rich/source editor with 36-DIP header, sample switcher, read-only/hide-toolbar toggles, save receipt), `MarkdownEditor-02` (frameless surface with host action slots).

## State, Identity & Host Ownership

- Retain one `*markdowneditor.State` per document and window (never copy after first use). Use `.Key(...)` in lists. Wrap chrome toggles (`Frameless`, `HideToolbar`, `HideStatus`, `MaxWidth`, `CompactModeToggle`, `HideSaveWhenClean`) or state switches in `ui.DynamicOn`. Call `State.Dismiss()` before switching states. Update syntax styling via `State.SetCodeStyle` / `State.SetColorMode`.
- No `Close()`. `State.Dismiss()` is nil-safe and idempotent. Dismiss and unmount close overlays and release focus. Canceling rich input clears history only when restoring replaced text.
- Load content with `State.SetMarkdown(raw)` outside rendering (replaces the document and releases focus) or `State.RestoreDraft(saved, draft)` for unsaved baselines. Zero-value `State` starts empty in `ModeRich`.
- Check `State.Composing()` before replacing or saving, even when `State.Dirty()` is false. `Options.OnChange` may include source preedit. Rich input reports only a changed final draft. Read-only and unmount cancel preedit.
- Hosts own persistence and `Options.OnLink`. Mounted source edits through `State.SourceState()` may trigger `Options.OnChange`. Outside rich composition, successful `State.Undo()` and `State.Redo()` notify once while mounted.
- Save and Cmd+S/Ctrl+S require writable, dirty text outside composition. Call `State.MarkSaved()` on synchronous success. For async saves capture `confirm := state.SaveConfirmation()` in `Options.OnSave`, then call `confirm()` on success on the UI thread. Later edits stay dirty. Duplicate and stale receipts are ignored.
- For a peer save, call `State.MarkSavedAs(saved)` on the UI thread with the persisted Markdown. It supersedes prior receipts without disturbing edits, history, focus or composition. The host orders receipts and resolves conflicts.

## Key Contracts & Pitfalls

- `State.Markdown` returns original bytes before edits and after undo to the loaded text. Untouched mode switches preserve rich undo history. Rich edits retain unchanged line endings. New and changed lines use CRLF only when it outnumbers LF in the loaded snapshot.
- **Header `{}` YAML HoverCard & fences**: Leading YAML frontmatter (`State.Frontmatter`) renders a compact `{}` button in the 36-DIP header with a read-only `hovercard.HoverCard` preview (`KeepFocus`); clicking switches to `ModeSource`. Fence info strings bind to paragraph IDs across edits.
- Below 420 DIPs Format and the mode switch use icons. `Options.CompactModeToggle` forces the icon switch. `Options.Leading` adds file identity. `Options.AutoSave` replaces manual Save with a status indicator.
- `Options.HideToolbar` hides the header. `State.SetFormattingOpen(true)` still opens the docked formatting toolbar. Escape collapses it when no popover is open.
- In source mode, editing through `State.Document()` resets source history only when the serialized Markdown changes. Hosts can call `State.Undo()` and `State.Redo()` even with a read-only view.
- `State.SourceState()` returns the `ModeSource` `*editor.State`. `SoftWrap` starts true and survives mode switches and `SetMarkdown`. Lossy blocks show a dismissible `ModeRich` notice. `Cmd+K`/`Ctrl+K` opens the link popover. In rich mode, clicking blank space to dismiss it restores typing focus unless another control takes focus. `/` opens the 8-command block menu at the caret. `Height` defaults to `420`, `MaxWidth` to `720` (`< 0` full width), and `Frameless: true` omits outer chrome.

## Related & Next Hop

- Read-only and streaming Markdown: [markdown.md](markdown.md)
- Raw source code editor: [code-editor.md](code-editor.md)
- Code, diff, and AI workbench patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
