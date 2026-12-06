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
- Primary call: `markdowneditor.MarkdownEditor(c, &state, o)` with `markdowneditor.Options`, returning the outer container `ui.Element`. Panics when `state` is nil.
- Modes & metadata: `markdowneditor.Mode` (`markdowneditor.ModeRich`, `markdowneditor.ModeSource`), `markdowneditor.RoundTripInfo` (`RoundTripInfo.HasLossyBlocks`).
- State methods: `State.SetMarkdown`, `State.Markdown`, `State.Dirty`, `State.MarkSaved`, `State.Mode`, `State.SetMode`, `State.CanUndo`, `State.CanRedo`, `State.Undo`, `State.Redo`, `State.Info`, `State.WordCount`, `State.CharCount`, `State.Document`, `State.Close`.
- Forms: `MarkdownEditor-01` (framed rich/source editor with adaptive 38 DIP toolbar, sample switcher, read-only and hide-toolbar toggles, live save receipt), `MarkdownEditor-02` (frameless embedded surface with trailing host action slot).

## State, Identity & Host Ownership

- Key every `markdowneditor.MarkdownEditor` with `c.Key(...)` per document and window, and retain `markdowneditor.State` on the host model (never copy after first use).
- Call `markdowneditor.State.Close` when retiring a document or closing a window to dismiss open toolbar overflow, link URL, and slash-command popovers; unmounting also triggers `State.Close` automatically. It is safe and idempotent on nil or zero-value `State`.
- Initialize content with `State.SetMarkdown(raw)` outside rendering. Zero-value `State` starts empty in `ModeRich`.
- Hosts own persistence, link navigation (`Options.OnLink`), and save confirmation (`Options.OnSave` signals user intent from the Save button or `Cmd+S` / `Ctrl+S` when writable and `State.Dirty` is true; call `State.MarkSaved` after persistence succeeds).

## Key Contracts & Pitfalls

- **Byte-exact until edited**: Before any edit (and after undoing back to the loaded snapshot), `State.Markdown` returns the original input bytes verbatim without rewriting tables, YAML frontmatter, or code fences. Switching `Rich` ↔ `Source` without editing never triggers a lossy rewrite or discards rich undo history.
- **Frontmatter & fence preservation**: Leading YAML frontmatter (`---` closed by `---` or `...`) displays as a compact pill in `ModeRich` (click to switch to `ModeSource`) and rejoins on export. Fenced code-block info strings map to stable paragraph IDs so inserting paragraphs above a code block preserves its language tag.
- **Lossy-block guardrail**: Documents containing GFM pipe tables, standalone HTML blocks, or Mermaid fences show a dismissible single-line info notice in `ModeRich` with a one-click switch to `ModeSource`.
- **Overlays & shortcuts**: `Cmd+K` / `Ctrl+K` or the toolbar link button opens an anchored URL popover (`Apply`, `Remove link`, `Cancel`, restoring editor focus on close). Typing `/` at paragraph start or after whitespace opens an 8-command block menu at the caret (`Up`/`Down`/`Enter`/`Tab`/`Escape`).
- **Layout & sizing**: `Options.Height` defaults to `420` DIPs; `Options.MaxWidth` centers the `ModeRich` reading column at `720` DIPs (`< 0` fills width); `Options.BodySize` defaults to `theme.TokensOf(c).Typography.ReadingSize`. Set `Options.Frameless: true` to omit outer panel chrome inside parent cards or inspectors.

## Related & Next Hop

- Read-only and streaming Markdown: [markdown.md](markdown.md)
- Raw source code editor: [code-editor.md](code-editor.md)
- Code, diff, and AI workbench patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
