# Markdown editor

`markdowneditor.MarkdownEditor` provides a hybrid rich-text and raw-source
Markdown editor built over MyGo `ui/richtext` and Mila `ui/codeeditor`. It
reads the scoped theme through `theme.TokensOf()`
across Moon Light, Moon Dark, OLED Pure Black, and High Contrast appearances.

Example imports for this page:

```go
import (
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

Load the initial source into a fresh `markdowneditor.State` before mounting
the view. Call `SetMarkdown` once per document load. It establishes a clean
baseline and clears undo history. To reopen unsaved work, call
`State.RestoreDraft(saved, draft)` on load. The editor displays the draft
and compares it with the saved text, even when the draft is empty.

```go
model.Editor.SetMarkdown(initialSource)
```

Mount the editor in the view. Here `saveDocument` returns true on synchronous
success.

```go
markdowneditor.MarkdownEditor(&model.Editor, markdowneditor.Options{
	Label:       prop.Str("Markdown editor"),
	Placeholder: prop.Str("Start writing or type / to insert a block..."),
	Height:      460,
	OnSave: func(md string) {
		if saveDocument(md) {
			model.Editor.MarkSaved()
		}
	},
})
```

For an asynchronous save, call `confirm := model.Editor.SaveConfirmation()`
inside `OnSave` before starting the write. Persist the supplied Markdown and
call `confirm()` on the UI thread only after success. This confirms the saved
snapshot, so later edits stay dirty. The editor ignores duplicate confirmations,
receipts for a replaced document and receipts older than a confirmed save.
The host controls the order of writes to storage.

When another editor saves this document, call `model.Editor.MarkSavedAs(saved)`
on the UI thread with the exact persisted Markdown, even if this editor never
held it. Both `Dirty()` and the source buffer’s `Modified()` compare against
that text across mode changes. The call preserves text, undo and redo history,
selection, focus and composition. It invalidates earlier confirmations without
writing to storage or firing `OnChange`. Order receipts and resolve revision
conflicts in the host.

Bind `Label`, `Placeholder`, `ReadOnly`, and `AutoSave` to reactive readers,
update syntax styling through `State.SetCodeStyle` / `State.SetColorMode`, and
wrap structural layout or chrome switches (such as `HideToolbar` or `Frameless`)
in `ui.DynamicOn`.

## Forms

| Code | Form | Typical use |
| --- | --- | --- |
| `MarkdownEditor-01` | Rich Markdown Editor | Full hybrid WYSIWYG and source editor with sample switcher, `ReadOnly` / `HideToolbar` toggles, and save receipt |
| `MarkdownEditor-02` | Frameless Embedded Editor | Borderless surface (`Frameless: true`) embedded inside an inspector card with a trailing `Options.Actions` button |

## Round-trip guarantees

- **Byte-exact before editing**: `State.Markdown()` returns the exact bytes supplied to `State.SetMarkdown(raw)` until the user modifies content. Undoing back to the loaded snapshot restores the original bytes. `State.Dirty()` compares the current Markdown with the last loaded or saved baseline.
- Rich edits preserve individual LF and CRLF endings on lines whose serialized text matches the loaded snapshot. New and changed lines use CRLF when it outnumbers LF in that snapshot and LF otherwise. LF-only documents keep the standard rich export.
- **Non-destructive mode switching**: Switching between `ModeRich` and `ModeSource` without editing never rewrites untouched source and preserves the rich-text undo stack.
- **YAML frontmatter preservation**: A leading `---` block (closed by `---` or `...`) is split before rich parsing, exposed via `State.Frontmatter()`, surfaced as a compact `{}` (`icons.Braces`) trigger inside the 36-DIP header with a read-only `hovercard.HoverCard` preview (click to switch to `ModeSource`), and rejoined verbatim on export.
- **Per-block fence language preservation**: Fenced code-block info strings (such as `go` or `json`) are mapped onto stable paragraph IDs (`richtext.Document.IdentifyParagraphs`) so inserting paragraphs above a block or deleting lines inside it preserves each block's language tag on export.
- **Lossy-block guardrail**: `State.Info()` reports `HasFrontmatter`, `FrontmatterLines`, `CodeFenceCount`, `HasTables`, `HasHTMLBlocks`, and `HasMermaid`. When `HasLossyBlocks()` is true in `ModeRich`, a calm dismissible notice invites a one-click switch to `ModeSource`.

## Single-row header, floating format pill, and overlays

- The 36-DIP header includes Undo, Redo, Format, the YAML trigger when applicable, Save and the Rich / Source switch. Use `Options.Leading` for file identity, `Options.LeadingActions` after YAML, `Options.Actions` before Save and `Options.TrailingActions` after the mode switch.
- Below 420 DIPs, both the mode switch and Format use single icons. `Options.CompactModeToggle` forces the icon switch at any width. Format also uses an icon whenever `Options.Leading` is set.
- Save is enabled only when writable, dirty and outside composition. `Options.HideSaveWhenClean` hides it while clean. `Options.AutoSave` replaces it with a status indicator. The host implements persistence.
- Format preserves focus and selection and is disabled in source mode. `Options.FormattingDefaultOpen` opens the floating toolbar on first mount with a visible header. `Options.HideToolbar` hides the header and preserves explicit `State.SetFormattingOpen(true)` requests. The toolbar floats over the rich canvas without shifting text. Press Escape to collapse it when no popover is open.
- In source mode, a programmatic change through `State.Document()` that alters the serialized Markdown replaces the source buffer and resets source history. Equivalent writes preserve the buffer and history.
- **Preserved source preferences**: `State.SourceState()` returns the retained `*editor.State` used in `ModeSource`, initializing `SoftWrap: true` once so caller adjustments (`SoftWrap`, `LineNumbers`, `NoIndentGuides`, `Whitespace`, `TabSize`, `Indent`) persist across mode switches and `SetMarkdown` reloads.
- **Anchored link popover**: `Cmd+K` / `Ctrl+K` or the toolbar link button opens a `surface.PopoverWith` panel anchored at the caret with URL input, `Apply`, `Remove link` (when editing an existing link), and `Cancel`. Closing restores focus to the editor unless the user focuses another control.
- **Slash command menu (`/`)**: Typing `/` at the start of a paragraph or after whitespace (outside code blocks) opens a floating 8-command block menu anchored at `doc.CaretRect()` (`Heading 1..3`, `Bullet list`, `Numbered list`, `Task list`, `Quote`, `Code block`). Type to filter; navigate with `Up`/`Down`, apply with `Enter` or `Tab`, or dismiss with `Escape`.

## Frameless embedding

```go
markdowneditor.MarkdownEditor(&model.Editor, markdowneditor.Options{
	Label:      prop.Str("Inspector notes"),
	Height:     340,
	Frameless:  true,
	HideStatus: true,
	Actions: func() {
		button.IconButton("Open in window", icons.ArrowUpRight(), button.Style{
			Variant: button.Quiet,
			Size:    button.Compact,
		}).OnClick(openFullEditor)
	},
})
```

## Identity, ownership, and cleanup

- `MarkdownEditor` panics if `state` is `nil`.
- Retain one `markdowneditor.State` per mounted document and window; do not copy it after first use.
- Call `State.Dismiss()` to close open toolbar overflow, link, and slash-command popovers and release editing focus while keeping the document reusable. Unmounting also closes them automatically.
- Dismissing, unmounting, replacing the document or switching to read-only cancels pending rich composition. The editor restores the previous text and selection unless the host edited the document during composition. Canceling a replacement preserves independent undo steps. If the input method joined the replacement to the previous commit, restoring the text resets history. Host edits keep their selection and history.
- Before replacing the document, check `State.Composing()` as well as `State.Dirty()`. A rich editor can show text from an input method before the document changes.
- Save clicks and Cmd+S / Ctrl+S are ignored during composition. Submit again after committing the text. Use `State.MarkSaved()` for synchronous success and `State.SaveConfirmation()` for asynchronous saves.
- Direct edits through `State.SourceState()` while mounted in source mode can trigger `Options.OnChange`. Outside rich composition, a successful `State.Undo()` or `State.Redo()` reports the resulting Markdown once while mounted. Empty history produces no notification. `Options.OnChange` can include temporary source text. Skip persistence while `State.Composing()` is true.
- During rich composition the editor withholds temporary changes. When composition ends it reports the final Markdown once if it differs from the previous draft. An empty mark can leave a deletion. Undoing a rich composition in the same action that commits it sends no change if the draft returns to its previous contents. Changing the rich editor configuration can commit preedit and deliver the change after cleanup.
- Read-only views block user edits. Hosts can still call `State.Undo()` and `State.Redo()`.
- `State.WordCount()` and `State.CharCount()` cache counts for the active editing surface (counting each CJK ideograph, kana, or Hangul syllable individually alongside contiguous Latin/numeric tokens).
