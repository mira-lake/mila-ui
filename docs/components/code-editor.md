# Native code editor

`CodeEditor` composes MyGo's native `editor.View` with the shared code palette,
header, optional commands and cursor/status line. Retain one `*editor.State`
per view to keep its buffer, selection, undo history, folds, scroll position
and service callbacks available to the host.

The following snippets use these packages.

```go
import (
    "github.com/egoist/mygo/ui/editor"
    "github.com/mira-lake/mila-ui/ui/codeblock"
    "github.com/mira-lake/mila-ui/ui/codeeditor"
    "github.com/mira-lake/mila-ui/ui/prop"
    "github.com/mira-lake/mila-ui/ui/status"
)
```

```go
// Initialize once per view.
buffer := editor.NewBuffer(source)
buffer.SetLanguage(editor.LanguageNamed("go"))
view := editor.State{Buffer: buffer, KeepScrollbars: true, NoScrollPastEnd: true}

// Mount inside the view.
codeeditor.CodeEditor(&view, codeeditor.Options{
    Title: prop.Str("main.go"), Label: prop.Str("Main source"),
    Height: 320, Controls: true, Copy: true,
    Style: codeblock.CodeStyleClassic, ColorMode: codeblock.CodeColorDark,
})
```

## Ownership and editing

Retain the state and buffer with the original document, view and window. Do not
recreate the buffer or call `Buffer.Set`/`Reset` during rendering. Keep all native
mutations and received host results on the owning UI thread. Use `ui.DynamicOn`
with the state pointer when switching the document at a mount point. A hidden
view keeps its state. Mount each state in one editor at a time.

The return value is the native editor element. Use `Ref`, `Focus` or
`AutoFocus` on that element. The surrounding frame fills its parent.
`Height` sizes the bounded body viewport (default 320 DIPs). `HideHeader` and
`HideStatus` omit the corresponding chrome, and `Frameless` omits the outer
border and corner radius for edge-to-edge embedding inside an existing host
frame. `Label` names the native input. By default,
the editor uses an existing state label, then Title or the library's
content label is used. `Actions` builds host controls in the trailing header.

Configure `ReadOnly`, `SoftWrap`, `LineNumbers`, `Whitespace`, `WrapGuides`,
`NoFolding` and other native options directly on the state. `Controls` exposes
undo/redo, find/replace, go-to-line, wrapping, line numbers and folding commands.
Read-only views still permit reading, selection and search. Library search and
go-to-line faces are installed only if the host has not supplied its own native
renderer. The native engine owns matching, replacement undo, multi-cursor edits,
keyboard bindings and context menus.

For host-controlled fields, supply `Revision` with a signal's `Get` method
and advance the revision after replacing `State.Buffer`, changing the language
or calling `Buffer.MarkSaved()`. A replacement can have the same text version
as its predecessor. Ordinary typing needs no extra notification. Call
`State.Refresh()` after moving the caret programmatically with `Select` or
`GoTo` so the status line follows the new location.

The default find strip spans the editor above the code, directly below the
header if present. The replacement field aligns with the query on a second
row. Controls wrap as space narrows. The strip shares the body height with
the code and leaves at least one code row visible. At the start of the file
it moves the first line down. Farther down, scrolling compensates for the
strip height where possible. Find again selects the current query.

The toolbar's find, replace and go-to-line buttons close their panel on a second
click. Switching tools closes the previous panel. Escape and panel close buttons
remain native. Button emphasis follows the actual native panel, including panels
opened through shortcuts or host renderers. Within one mount, toggling line
numbers off and on restores the previous absolute or relative mode. If the
editor remounts with line numbers off, the toolbar turns them back on in
absolute mode.

Enable both `Controls` and `Copy` to show the toolbar action that copies the complete **current editing buffer**
with its normalized LF line endings. The toolbar shows “Edited text copied”
after the clipboard accepts the write. “Copy failed” allows an immediate retry.
The two-second result belongs to that buffer and edit version. For immutable
original-source reading/export, use [CodeBlock](code-block.md). Cursor positions
show one-based logical lines and Unicode scalar columns.

`Style`, `ColorMode` and `Theme` have the same independent language/palette and
local appearance rules as [CodeBlock](code-block.md#shared-code-palette). The
editor, search and menus share the local appearance. Automatic Mila on OLED
keeps the caret row black and uses the caret and
active line number to locate it. Native text selection keeps its own highlight.
Changing appearance preserves the draft and undo history. MyGo colors lexical
tokens.

## Documents and host save receipts

Two independent documents use two states and two buffers. Two views of one
document can share a buffer while retaining separate states for their carets,
folds and scroll positions. Shared text also shares undo history. Keep the
view state with its document when switching [Tabs](tabs.md).

The accessible editor name comes from `Options.Label`, the native
`editor.State.Label`, or `Options.Title`, in that order. When all are empty,
the name follows the current window locale. Give separate views distinct
labels when their purpose needs to be distinguished.

`OnSave` emits an intent from the header or scoped Ctrl+S/Cmd+S. It runs only when
the editor is editable, modified and not `SaveDisabled`. No file is written and
no saved baseline is changed by this component. A non-nil `Modified` getter takes precedence
over the native `Buffer.Modified()` check.

For versioned files, initialize a `codeeditor.FileDocument` once with
`NewFileDocument(ref)` for the original file/window. Its zero value has no native
buffers and cannot adopt file content. Keep the owner until permanent disposal.
`BeginRead` returns a `FileRead` request token to pass back unchanged to
`ApplyRead` alongside the host-read `FileSnapshot` (whose `State` is a
`FileContent` such as `FileWaiting`, `FileComplete`, `FilePartial`,
`FileMissing`, `FileDenied`, `FileUnsupported`, or `FileReadFailed`).
`BeginSave` freezes a `FileSave` write intent to deliver to host persistence and
confirm via `ApplySave` with a `FileSaveReply`.

```go
// Use the original file and window identity.
doc := codeeditor.NewFileDocument(ref)
// Read in the host and deliver the result to this same document/window.
read := doc.BeginRead()
// originalWindow.Update(func() { doc.ApplyRead(read, snapshot) })
_ = read
```

`Editor` owns the editable draft. `Code` holds the read-only source used by
`Locate`. The initial `Mode` label is Reading. A successful new location selects
Source. Use `doc.ModeText(locale)` with a locale string for localized or
host-supplied labels. Pass a
`FileLocation` with the original `Ref`, current disk `Version`, nonempty `ID`,
and one-based line and Unicode scalar column. Repeating the identical location
preserves the current mode and caret.

An open document is editable after adopting a `FileComplete` snapshot with a
nonempty version, kind `text`, `code` or `markdown`, `Outside == false`,
`Writable == true`, and encoding exactly `"UTF-8"`. Text must be valid UTF-8,
contain no NUL or lone CR, and use consistent LF or CRLF endings.
`Discard()` adopts the observed conflict if present, otherwise the disk snapshot.
It synchronizes both buffers to that text, resets the normalized baseline,
clears the conflict and marks the document unchanged. Unresolved writes block discard.

Bind the editor to the original document so a save receipt updates its
controls even when the text stays unchanged.

```go
codeeditor.CodeEditor(&doc.Editor, codeeditor.Options{
    Title: prop.Str("main.go"), Controls: true,
    Revision: doc.Revision,
    Modified: doc.Dirty,
    ReadOnly: func() bool { return !doc.Editable() },
    SaveDisabled: func() bool {
        doc.Revision()
        return doc.Feedback == status.Saving || doc.Feedback == status.SaveUnknown || doc.Conflict != nil
    },
    OnSave: func() {
        frozen, ok := doc.BeginSave()
        if !ok { return }
        hostSave(frozen, func(reply codeeditor.FileSaveReply) {
            // Deliver to the original window and document, even after a tab switch.
            originalWindow.Update(func() { doc.ApplySave(frozen, reply) })
        })
    },
})
```

Read and save receipts, discard, location changes and close publish the
document revision. Call `doc.Refresh()` after directly changing document fields
or replacing the buffer. `doc.Dirty()` tracks edits and caches its comparison
against the saved baseline.

Here `hostSave` is the consuming application's asynchronous service. Preserve
the frozen reference, expected disk version, request ID and submitted bytes.
`ApplySave` accepts `status.Confirmed` only with a nonempty version different from the submitted version. A confirmation advances the baseline
for those bytes while preserving newer typing and undo. It invalidates reads
begun before confirmation, so delayed old content cannot undo a confirmed write.
A subsequent refresh uses a new `BeginRead` token. Observations already applied
before confirmation still participate in conflict reconciliation. If the editor
has changed since the confirmed write, feedback becomes `status.Unsaved`.

`status.SaveFailed` retires the request and retains the draft.
`status.SaveUnknown` blocks another request until the host reconciles the write.
The boolean from `PendingSave()` is true only for an unknown outcome. The
document rejects other receipt states. Check every open document for unsaved
work, conflicts and unresolved writes before calling `doc.Close()`. Closing
invalidates receipts. The host remains responsible for canceling outstanding
I/O. The gallery simulates receipts in memory.

## Native services and discoverable forms

Completion candidates and other native service callbacks stay on the retained
state. Resolve results to the original document, request and UI thread. The
component provides no LSP process, formatter, diagnostic backend or persistence.
The completion example supplies local candidates to the native completion menu.

Under **Reading & Developer → Code Editor**, `CodeEditor-01`–`13` show basic editing,
read-only toggling, wrapping, gutter/guides, find/replace, multiple carets,
folding, host completion candidates, language/palette selection, document tabs,
shared-buffer views, versioned save receipts and 10,000-line editing.
Large content renders through the native viewport. Initialization, full copy
and host full-document operations still process the complete text.

## Complete application

This scratch editor retains its buffer, caret and undo history across frames.
Native input updates that same buffer. The window owns it until closure.
For saved files, use the versioned document flow above.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func main() {
	mygo.App.WhenReady(func() {
		buffer := editor.NewBuffer("package main\n\nfunc main() {}\n")
		buffer.SetLanguage(editor.LanguageNamed("go"))
		state := &editor.State{Buffer: buffer, KeepScrollbars: true, NoScrollPastEnd: true}
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Scratch editor", Width: 800, Height: 560,
			Content: ui.View(func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(theme.SpaceGroup)).Children(func() {
					codeeditor.CodeEditor(state, codeeditor.Options{
						Title: prop.Str("main.go"), Label: prop.Str("Scratch source"), Height: 400,
						Controls: true, Copy: true,
					})
				})
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

### Run the completion example

`CodeEditor-08` (自定义代码补全 / Custom Code Completions) uses local
completion candidates supplied by the application.

See the complete
[main.go](../../examples/apps/code-completions/main.go) for `CodeEditor-08`,
save it in a new module, and follow the
[dependency setup and launch commands](../../README.md#run-the-example).
Choose **Request completions**, then click `Println` or highlight it with the
arrow keys and press Enter. The initial caret follows `Pr` in
`fmt.Pr("你好，世界")`, so the completion replaces that prefix with `Println`.
The window retains one editor state and answers each
completion request with a small list supplied by the host.

[Implementation](../../ui/codeeditor)
