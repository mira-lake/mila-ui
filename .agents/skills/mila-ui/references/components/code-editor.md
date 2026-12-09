---
packages: ["ui/codeeditor"]
extended: true
---

# CodeEditor (`ui/codeeditor`)

Native editable code editor surface with find/replace, go-to-line, multi-cursor, code folding, completion hooks, and version-checked `FileDocument` read/save state.

## Use / Do Not Use

- Use `codeeditor.CodeEditor` over a caller-retained `*editor.State` for interactive code editing, find/replace, folding, multi-cursor input, and custom completions.
- Use `codeeditor.NewFileDocument` (`*codeeditor.FileDocument`) when managing open workspace tabs with versioned disk reads, conflict detection, dirty tracking, and explicit save receipts.
- Do not use for read-only snippets or log streams; use `codeblock.CodeBlock` ([code-block.md](code-block.md)).
- Do not use for inline diffs or single-line inputs; use `ui/diffviewer` ([diff-viewer.md](diff-viewer.md)) or `ui/input`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/codeeditor` (and `github.com/egoist/mygo/ui/editor` for `*editor.State` and `*editor.Buffer`).
- Primary call: `codeeditor.CodeEditor(c, s, o)` with `codeeditor.Options`, returning the native `ui.Element` for focus, handles, and per-build modifiers.
- Document lifecycle APIs: `codeeditor.NewFileDocument`, `codeeditor.FileDocument`, `codeeditor.FileSnapshot`, `codeeditor.FileRead`, `codeeditor.FileSave`, `codeeditor.FileSaveReply`, `codeeditor.FileLocation`, and `codeeditor.FileContent` (`codeeditor.FileWaiting`, `codeeditor.FileComplete`, `codeeditor.FilePartial`, `codeeditor.FileMissing`, `codeeditor.FileDenied`, `codeeditor.FileUnsupported`, `codeeditor.FileReadFailed`).
- Forms: `CodeEditor-01..13` (basic, read-only, soft-wrap, gutter/line numbers, find and replace, multi-cursor, folding, custom completions, languages and themes, tabbed documents, shared buffer, versioned file save, large file).

## State, Identity & Host Ownership

- Key every `codeeditor.CodeEditor` with `c.Key(...)` per document and view; retain `*editor.State` and its `editor.Buffer` outside rendering so buffers, selection, and undo survive rebuilds.
- For file-backed tabs, retain one `*codeeditor.FileDocument` via `codeeditor.NewFileDocument(ref)` (zero value has no native buffers and cannot adopt reads); never recreate it while rendering or retarget `FileDocument.Ref`.
- Call `FileDocument.Close` on the owning UI thread when retiring a document tab or window to permanently invalidate read/save receipts and allow retained native buffers to be reclaimed; the host must handle unsaved/unknown-write guards before closing.
- The host owns disk I/O, language detection, completion providers on `editor.State`, and save confirmation (`Options.OnSave` only emits an intent; `Ctrl/Cmd+S` calls it when writable and modified).

## Key Contracts & Pitfalls

- `codeeditor.CodeEditor` never replaces `s.Buffer`, clears undo, writes files, or marks saves done; it installs library find and go-to-line UI only when `s.RenderFindBar` or `s.RenderGoToLine` is nil.
- Set `Options.Modified` (`*bool`) when a versioned host tracks a different saved baseline than `editor.Buffer.Modified()`; a non-nil `Modified` overrides `editor.Buffer.Modified()` without querying it.
- With `FileDocument`, run `BeginRead` -> host I/O -> `ApplyRead` and `BeginSave` -> host write -> `ApplySave` on the original UI thread via `Window.Update`; `ApplySave` requires a non-empty new `Version` to confirm, keeps `SaveUnknown` pending (`FileDocument.PendingSave`), and records `Conflict` without overwriting local edits when `FileDocument.Protected()` is true.
- `FileDocument.Locate` uses one-based lines and Unicode scalar columns (not byte columns) and switches to source mode once per distinct location; repeating the same location preserves the user's mode and caret.
- Calling `LineTop` or `SetScrollY` outside a build right after replacing `s.Buffer` can use the native default font until the next build applies `theme.TokensOf(c).Typography.MonoFont`.

## Layout & Sizing

- `codeeditor.CodeEditor` fills its parent width (`FillWidth`); set `Options.Height` (defaults to 320 DIP) to size the editor body, omit header/status with `Options.HideHeader` and `Options.HideStatus`, or set `Options.Frameless: true` to drop the outer border and corner radius when embedding inside a parent frame.

## Related & Next Hop

- Code, diff, and AI workbench patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Read-only code blocks and syntax styles: [code-block.md](code-block.md)
