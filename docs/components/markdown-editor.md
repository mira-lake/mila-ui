# Markdown editor

`markdowneditor.MarkdownEditor` provides a hybrid rich-text and raw-source
Markdown editor built over MyGo `ui/richtext` and Mila `ui/codeeditor`. It
derives every color, radius, and typography metric from `theme.TokensOf(c)`
across Moon Light, Moon Dark, OLED Pure Black, and High Contrast appearances.

Example imports for this page:

```go
import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/button"
    "github.com/mira-lake/mila-ui/ui/icons"
    "github.com/mira-lake/mila-ui/ui/markdowneditor"
)
```

```go
// Initialize retained state outside View:
// model.Editor.SetMarkdown(initialSource)
// Call model.Editor.Close() when retiring the document or window.
c.Key("doc-editor")
markdowneditor.MarkdownEditor(c, &model.Editor, markdowneditor.Options{
    Label:       "Markdown editor",
    Placeholder: "Start writing or type / to insert a block...",
    Height:      460,
    OnSave: func(md string) {
        saveDocument(md)
        model.Editor.MarkSaved()
    },
})
```

## Forms

| Code | Form | Typical use |
| --- | --- | --- |
| `MarkdownEditor-01` | Rich Markdown Editor | Full hybrid WYSIWYG and source editor with sample switcher, `ReadOnly` / `HideToolbar` toggles, and save receipt |
| `MarkdownEditor-02` | Frameless Embedded Editor | Borderless surface (`Frameless: true`) embedded inside an inspector card with a trailing `Options.Actions` button |

## Round-trip guarantees

- **Byte-exact before editing**: `State.Markdown()` returns the exact bytes supplied to `State.SetMarkdown(raw)` until the user modifies content. Undoing back to the loaded snapshot restores the original unedited bytes and clears `State.Dirty()`.
- **Non-destructive mode switching**: Switching between `ModeRich` and `ModeSource` without editing never rewrites untouched source and preserves the rich-text undo stack.
- **YAML frontmatter preservation**: A leading `---` block (closed by `---` or `...`) is split before rich parsing, shown as a compact pill at the top of `ModeRich` (`YAML frontmatter · N lines` — click to switch to `ModeSource`), and rejoined verbatim on export.
- **Per-block fence language preservation**: Fenced code-block info strings (such as `go` or `json`) are mapped onto stable paragraph IDs (`richtext.Document.IdentifyParagraphs`) so inserting paragraphs above a block or deleting lines inside it preserves each block's language tag on export.
- **Lossy-block guardrail**: `State.Info()` reports `HasFrontmatter`, `FrontmatterLines`, `CodeFenceCount`, `HasTables`, `HasHTMLBlocks`, and `HasMermaid`. When `HasLossyBlocks()` is true in `ModeRich`, a calm dismissible notice invites a one-click switch to `ModeSource`.

## Formatting toolbar and overlays

- **Adaptive toolbar (`38` DIP)**: Built on `ui/toolbar.Toolbar` with Undo/Redo, Heading menu (`Body`, `H1`, `H2`, `H3`), inline toggles (`Bold`, `Italic`, `Strikethrough`, `Inline code`, `Link`), and block toggles (`Bullet list`, `Numbered list`, `Task list`, `Quote`, `Code block`). Trailing pinned slots host `Options.Actions`, an optional Save button (`Options.OnSave != nil`), and the `Rich / Source` segmented mode switch.
- **Anchored link popover**: `Cmd+K` / `Ctrl+K` or the toolbar link button opens a `surface.PopoverWith` panel anchored at the caret with URL input, `Apply`, `Remove link` (when editing an existing link), and `Cancel`. Closing restores focus to the editor.
- **Slash command menu (`/`)**: Typing `/` at the start of a paragraph or after whitespace (outside code blocks) opens a floating 8-command block menu anchored at `doc.CaretRect()` (`Heading 1..3`, `Bullet list`, `Numbered list`, `Task list`, `Quote`, `Code block`). Type to filter; navigate with `Up`/`Down`, apply with `Enter` or `Tab`, or dismiss with `Escape`.

## Frameless embedding

```go
c.Key("inspector-notes")
markdowneditor.MarkdownEditor(c, &model.Editor, markdowneditor.Options{
    Label:      "Inspector notes",
    Height:     340,
    Frameless:  true,
    HideStatus: true,
    Actions: func(c *ui.Context) {
        c.Key("popout")
        button.IconButton(c, "Open in window", icons.ArrowUpRight(), button.Style{
            Variant: button.Quiet,
            Size:    button.Compact,
        }).OnClick(openFullEditor)
    },
})
```

## Identity, ownership, and cleanup

- `MarkdownEditor` panics if `state` is `nil`.
- Retain one `markdowneditor.State` per mounted document and window; do not copy it after first use.
- Call `State.Close()` on retirement to dismiss open toolbar overflow, link, and slash-command popovers. Unmounting also closes them automatically.
- `Options.OnSave` emits a user save intent (never an automatic persistence receipt); confirm completion by calling `State.MarkSaved()`.
- `State.WordCount()` and `State.CharCount()` return cached O(1) counts updated on edit (counting each CJK ideograph, kana, or Hangul syllable individually alongside contiguous Latin/numeric tokens).
