# Native code editor

`CodeEditor` composes MyGo's native `editor.View` with the shared code palette,
header, optional commands and cursor/status line. It accepts a retained
`*editor.State`: its native buffer, selection, undo, folds, scrolling and service
callbacks remain available to the host.

Example imports for this page:

```go
import (
    "github.com/egoist/mygo/ui/editor"
    "github.com/mira-lake/mila-ui/ui/codeblock"
    "github.com/mira-lake/mila-ui/ui/codeeditor"
    "github.com/mira-lake/mila-ui/ui/status"
)
```

```go
// Once per document/view, outside rendering:
buffer := editor.NewBuffer(source)
buffer.SetLanguage(editor.LanguageNamed("go"))
view := editor.State{Buffer: buffer, KeepScrollbars: true, NoScrollPastEnd: true}

// Inside View, with a stable key:
codeeditor.CodeEditor(c.Key("main-view"), &view, codeeditor.Options{
    Title: "main.go", Label: "Main source",
    Height: 320, Controls: true, Copy: true,
    Style: codeblock.CodeStyleClassic, ColorMode: codeblock.CodeColorDark,
})
```

## Ownership and editing

Retain the state and buffer with the original document, view and window. Do not
recreate the buffer or call `Buffer.Set`/`Reset` during rendering. Keep all native
mutations and received host results on the owning UI thread. Hide/tab changes
retain the original owner; permanent removal releases it.

The return value is the actual native editor element, so `Bind`, `Focus` and
`AutoFocus` address the editing surface. The surrounding frame fills its parent;
`Height` sizes the bounded body viewport (default 320 DIPs). `HideHeader` and
`HideStatus` omit the corresponding chrome, and `Frameless` omits the outer
border and corner radius for edge-to-edge embedding inside an existing host
frame. `Label` names the native input;
without it an existing state label is preserved, then Title or the library's
content label is used. `Actions` builds host controls in the trailing header.

Configure `ReadOnly`, `SoftWrap`, `LineNumbers`, `Whitespace`, `WrapGuides`,
`NoFolding` and other native options directly on the state. `Controls` exposes
undo/redo, find/replace, go-to-line, wrapping, line numbers and folding commands.
Read-only views still permit reading, selection and search. Library search and
go-to-line faces are installed only if the host has not supplied its own native
renderer. The native engine owns matching, replacement undo, multi-cursor edits,
keyboard bindings and context menus.

The toolbar's find, replace and go-to-line buttons close their panel on a second
click. Switching tools closes the previous panel; Escape and panel close buttons
remain native. Button emphasis follows the actual native panel, including panels
opened through shortcuts or host renderers. Toggling line numbers off and on
restores the previous absolute/relative mode.

Enable both `Controls` and `Copy` to show the toolbar action that copies the complete **current editing buffer**
with its normalized LF line endings. The toolbar shows “Edited text copied”
after the clipboard accepts the write. “Copy failed” allows an immediate retry.
The two-second result belongs to that buffer and edit version. For immutable
original-source reading/export, use [CodeBlock](code-block.md). Cursor positions
show one-based logical lines and Unicode scalar columns, rather than UTF-8 byte
columns or grapheme/display-cell widths.

`Style`, `ColorMode` and `Theme` have the same independent language/palette and
local appearance rules as [CodeBlock](code-block.md#shared-code-palette). The
entire editor, including search and menus, receives the native `ui.Themed`
scope. Automatic Mila on OLED keeps the caret row black and uses the caret and
active line number to locate it. Native text selection keeps its own highlight.
Changing appearance preserves the draft and undo history. MyGo colors lexical
tokens.

## Documents and host save receipts

Two independent documents use two states and two buffers. Two views of one
document can share a buffer while retaining separate states for their carets,
folds and scroll positions. Shared text also shares undo history. Use stable
keys for each native view and [Tabs](tabs.md) for local document switching.

The accessible editor name comes from `Options.Label`, the native
`editor.State.Label`, or `Options.Title`, in that order. When all are empty,
the name follows the current window locale. Give separate views distinct
labels when their purpose needs to be distinguished.

`OnSave` emits an intent from the header or scoped Ctrl+S/Cmd+S. It runs only when
the editor is editable, modified and not `SaveDisabled`. No file is written and
no saved baseline is changed by this component. `Modified` optionally overrides
native `Buffer.Modified()` when the host owns a versioned baseline.

For versioned files, directly use the existing `FileDocument` in `ui/codeeditor`
rather than maintaining a second editor model. Initialize it once with
`NewFileDocument(ref)` for the original file/window. Its zero value has no native
buffers and cannot adopt file content. Keep the owner until permanent disposal:

```go
// Once, outside rendering; ref is the host's original file/window identity.
doc := codeeditor.NewFileDocument(ref)
// Read in the host and deliver the result to this same document/window.
read := doc.BeginRead()
// originalWindow.Update(func() { doc.ApplyRead(read, snapshot) })
_ = read
```

`Editor` owns the editable draft. `Code` holds the read-only source used by
`Locate`. The initial `Mode` label is Reading. A successful new location selects
Source. Use `ModeText(c)` for localized or host-supplied labels. Pass a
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

In the view:

```go
doc.Editor.ReadOnly = !doc.Editable()
modified := doc.Dirty() // Compares the full buffer with the baseline on each call.
codeeditor.CodeEditor(c.Key("original-file-view"), &doc.Editor, codeeditor.Options{
    Title: "main.go", Controls: true, Modified: &modified,
    SaveDisabled: doc.Feedback == status.Saving || doc.Feedback == status.SaveUnknown || doc.Conflict != nil,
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

Across rebuilds, callers can cache the dirty result by editor buffer version and disk version.

Here `hostSave` is the consuming application's asynchronous service. Preserve
the frozen reference, expected disk version, request ID and submitted bytes.
`ApplySave` accepts `status.Confirmed` only with a nonempty version different from the submitted version. A confirmation advances the baseline
for those bytes while preserving newer typing and undo. It invalidates reads
begun before confirmation, so delayed old content cannot undo a confirmed write.
A subsequent refresh uses a new `BeginRead` token. Observations already applied
before confirmation still participate in conflict reconciliation. Other receipt states are rejected. If the editor has changed since the confirmed write, feedback becomes `status.Unsaved`. `status.SaveFailed` retires the write request and retains the
draft. `status.SaveUnknown` results retain `PendingSave` for explicit reconciliation and
block another request. The `PendingSave` boolean specifically means an unknown
outcome; it is false during ordinary `Saving`. `Close` invalidates receipts but
does not cancel host I/O or resolve a write: apply leave/save guards first, then
release the owner to reclaim its buffers. Existing conflict and all-open-document leave guards
remain part of the file/workspace contract. The gallery simulates receipts in
memory; it does not connect to a filesystem or application service.

## Native services and discoverable forms

Completion candidates and other native service callbacks stay on the retained
state. Resolve results to the original document, request and UI thread. The
component provides no LSP process, formatter, diagnostic backend or persistence.
The completion example supplies local candidates to the native completion menu.

Under **Reading & Developer → Code Editor**, `CodeEditor-01`–`13` show basic editing,
read-only toggling, wrapping, gutter/guides, find/replace, multiple carets,
folding, language/palette selection, document tabs, shared-buffer views,
versioned save receipts, 10,000-line editing and host completion candidates.
Large content renders through the native viewport; initialization, full copy
and host full-document operations still process the complete text.

## Complete application

This scratch editor retains its buffer, caret and undo history across frames.
Native input updates that same buffer. The window owns it until closure; no
background service or persistence is installed. For saved files, use
the versioned document flow above instead of treating this scratch buffer as
a disk receipt.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
)

func main() {
	mygo.App.WhenReady(func() {
		buffer := editor.NewBuffer("package main\n\nfunc main() {}\n")
		buffer.SetLanguage(editor.LanguageNamed("go"))
		state := &editor.State{Buffer: buffer, KeepScrollbars: true, NoScrollPastEnd: true}
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Scratch editor", Width: 800, Height: 560,
			Content: ui.View(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(16).Children(func() {
					codeeditor.CodeEditor(c.Key("scratch"), state, codeeditor.Options{
						Title: "main.go", Label: "Scratch source", Height: 400,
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

`CodeEditor-08` is 自定义代码补全 / Custom Code Completions: completions are application-supplied, with no implied language-server connection.

### Run the completion example

See the complete
[main.go](../../internal/gallery/examples/code-completions/main.go) for `CodeEditor-08`,
save it in a new module, and follow the
[dependency setup and launch commands](../../README.md#run-the-example).
Choose **Request completions**, then click `Println` or highlight it with the
arrow keys and press Enter. The initial caret follows `Pr` in
`fmt.Pr("你好，世界")`, so the completion replaces that prefix with `Println`.
The window retains one editor state and answers each
completion request with a small list supplied by the host.

[Implementation](../../ui/codeeditor)
