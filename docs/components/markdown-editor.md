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

For asynchronous saves, verify the document identity and revision on the UI
thread before calling `MarkSaved`.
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
- **Non-destructive mode switching**: Switching between `ModeRich` and `ModeSource` without editing never rewrites untouched source and preserves the rich-text undo stack.
- **YAML frontmatter preservation**: A leading `---` block (closed by `---` or `...`) is split before rich parsing, exposed via `State.Frontmatter()`, surfaced as a compact `{}` (`icons.Braces`) trigger inside the 36-DIP header with a read-only `hovercard.HoverCard` preview (click to switch to `ModeSource`), and rejoined verbatim on export.
- **Per-block fence language preservation**: Fenced code-block info strings (such as `go` or `json`) are mapped onto stable paragraph IDs (`richtext.Document.IdentifyParagraphs`) so inserting paragraphs above a block or deleting lines inside it preserves each block's language tag on export.
- **Lossy-block guardrail**: `State.Info()` reports `HasFrontmatter`, `FrontmatterLines`, `CodeFenceCount`, `HasTables`, `HasHTMLBlocks`, and `HasMermaid`. When `HasLossyBlocks()` is true in `ModeRich`, a calm dismissible notice invites a one-click switch to `ModeSource`.

## Single-row header, floating format pill, and overlays

- **Unified header (`36` DIP)**: Pairs `Undo` and `Redo` side by side with a `Format` toggle (`KeepFocus` preserves editor focus and selection; disabled in `ModeSource`), compact `{}` YAML trigger when frontmatter is present, `Options.Actions`, a compact icon-only `Save` button (`button.Primary` when writable and dirty, hidden when clean if `Options.HideSaveWhenClean` is true, or omitted when `Options.AutoSave` is true in favor of a quiet status-bar `Auto-save` indicator), the `Rich / Source` mode switch (`Options.CompactModeToggle` or automatic `< 420` DIP width when `Options.Leading != nil` compacts it to a single icon toggle), and optional `Options.TrailingActions`. Setting `Options.Leading` (and optional `Options.LeadingActions`) lets hosts embed file identity right inside the single 36-DIP row without stacking duplicate headers.
- **Top-right floating format pill**: Expanding `Format` (`Options.FormattingDefaultOpen: true` or `State.SetFormattingOpen(bool)`) floats a bounded `ui/toolbar.Toolbar` (`Heading`, inline toggles, block toggles, automatic overflow `···`, and an `×` dismiss button) over the top-right corner of the rich canvas with `.KeepFocus()` so body text never shifts downward. Pressing `Escape` (when no link or slash popover is open) collapses it and restores focus cleanly.
- **Preserved source preferences**: `State.SourceState()` returns the retained `*editor.State` used in `ModeSource`, initializing `SoftWrap: true` once so caller adjustments (`SoftWrap`, `LineNumbers`, `NoIndentGuides`, `Whitespace`, `TabSize`, `Indent`) persist across mode switches and `SetMarkdown` reloads.
- **Anchored link popover**: `Cmd+K` / `Ctrl+K` or the toolbar link button opens a `surface.PopoverWith` panel anchored at the caret with URL input, `Apply`, `Remove link` (when editing an existing link), and `Cancel`. Closing restores focus to the editor.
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
- Before replacing the document, check `State.Composing()` as well as `State.Dirty()`. A rich editor can show text from an input method before the document changes.
- `Options.OnSave` emits a user save intent (never an automatic persistence receipt); confirm completion by calling `State.MarkSaved()`.
- `State.WordCount()` and `State.CharCount()` cache counts for the active editing surface (counting each CJK ideograph, kana, or Hangul syllable individually alongside contiguous Latin/numeric tokens).
