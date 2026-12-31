---
packages: ["ui/codeeditor"]
extended: true
---

# CodeEditor (`ui/codeeditor`)

Editable source with native find and replace, navigation, multiple carets, folding, completions and versioned file saves.

## Use / Do Not Use

- Use `codeeditor.CodeEditor` when the host owns a long-lived draft and supplies editor services.
- Use `codeeditor.NewFileDocument` for workspace tabs that need version checks, conflict handling and asynchronous saves.
- For snippets, comparisons and single-line input, see [code-block.md](code-block.md), [diff-viewer.md](diff-viewer.md) and [input.md](input.md).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/codeeditor`, `github.com/mira-lake/mila-ui/ui/prop`, `github.com/egoist/mygo/ui/editor` and `github.com/egoist/mygo/ui`.
- `codeeditor.CodeEditor(st, opts)` takes an `*editor.State` and `codeeditor.Options` (`Title` and `Label` are `prop.Text`; `ReadOnly`, `Modified`, and `SaveDisabled` are `prop.Bool`; `Revision` is `func() uint64`). It returns the native input `ui.Element` for `Ref`, `Focus`, `AutoFocus`, or native `Element.Disabled` / `Style` chaining.
- Versioned file types: `codeeditor.FileDocument`, `codeeditor.FileContent` (`FileWaiting`, `FileComplete`, `FilePartial`, `FileMissing`, `FileDenied`, `FileUnsupported`, `FileReadFailed`), `codeeditor.FileSnapshot`, `codeeditor.FileRead`, `codeeditor.FileSave`, `codeeditor.FileSaveReply`, and `codeeditor.FileLocation`.
- CodeEditor-01..13 cover editing, read-only views, wrapping, line numbers, search, multi-cursor input, folding, completions, syntax styling, tabs, shared buffers, file receipts and large files.

## State, Identity & Host Ownership

- Retain one `editor.State` per view. Two states can share an `editor.Buffer` and undo history while keeping independent carets. Use `ui.DynamicOn` keyed by state pointer (or structural options such as `Style`, `ColorMode`, `Theme`, `Controls`, `Copy`, `HideHeader`, `HideStatus`, `Frameless`) when switching views or chrome configuration.
- Retain the `*codeeditor.FileDocument` returned by `codeeditor.NewFileDocument(ref)` with its original reference and window. The zero value has no native buffers.
- Deliver `FileDocument.BeginRead` (`codeeditor.FileRead`) and `FileDocument.BeginSave` (`codeeditor.FileSave`) requests to host I/O. Return the original token with its `codeeditor.FileSnapshot` (carrying `codeeditor.FileContent`) or `codeeditor.FileSaveReply` to `FileDocument.ApplyRead` or `FileDocument.ApplySave` on the owning UI thread via `Window.Update`.
- Resolve unsaved changes, conflicts and unknown writes before calling `FileDocument.Close()` on that thread. Closing permanently invalidates outstanding receipts. The host cancels its I/O.

## Key Contracts & Pitfalls

- Supply `codeeditor.Options.Revision` (`func() uint64`) and advance the revision after replacing `editor.State.Buffer`, setting language or calling `editor.Buffer.MarkSaved()`. Ordinary typing tracks natively. Call `editor.State.Refresh()` after programmatic caret changes.
- For a file draft pass `&doc.Editor`, bind `Revision` to `doc.Revision`, `Modified` to `doc.Dirty` and `ReadOnly` to `func() bool { return !doc.Editable() }`. Call `doc.Refresh()` after direct document field changes.
- `codeeditor.Options.OnSave` emits intent for a writable, modified draft with saving enabled. Gate pending writes and conflicts with `SaveDisabled`. Confirmation needs a new nonempty disk version. Reconcile `status.SaveUnknown` with `FileDocument.PendingSave()`.
- `FileDocument.Locate` takes a `codeeditor.FileLocation` with one-based lines and Unicode scalar columns. Repeating an identical location preserves the current mode and caret.
- The toolbar remembers the line number mode for one mount. After remounting with line numbers off, enabling them selects absolute numbers.
- Host `editor.State.RenderFindBar` and `editor.State.RenderGoToLine` override the default panels. The host supplies completion candidates via `editor.State.OnCompletion`.

## Layout & Sizing

- The editor fills its parent width. `codeeditor.Options.Height` defaults to 320 DIP for the body (chain native `Element.Style` with a reactive height attribute when resizing dynamically). The default find strip and optional replacement row share this height with the code, leaving at least one code row visible. Use `HideHeader`, `HideStatus` and `Frameless` inside existing chrome.

## Related & Next Hop

- [Code and workbench patterns](../patterns-code-and-ai.md)
- [Code palette and read-only snippets](code-block.md)
