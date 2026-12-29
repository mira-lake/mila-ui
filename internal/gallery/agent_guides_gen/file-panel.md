---
packages: ["x/filepanel"]
---

# File Panel (`x/filepanel`)

Experimental workspace file browser, multi-file tab strip, editor, and standalone single-file view (`FilePanel-01`).

## Use / Do Not Use

- Browse workspace files, edit Markdown/code/SVG/HTML documents, preview images, or mount a promoted single-file tab.
- Use `ui/filetree` for a standalone tree without tabs or viewer, or `ui/codeeditor` / `ui/markdowneditor` when the host builds its own chrome.
- Hosts own filesystem I/O, snapshots, persistent drafts, and persistence.
- Never retain `*ui.Context` or `ui.Element` in callbacks or share state across windows.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/filepanel` (experimental `x/*` package, zero `x/*` dependencies).
- `filepanel.Panel(state, data, o)` (`FilePanel-01`): `*ui.Signal[*Data]`, `State` (`PreviewTab`, `PreviewPath`, `RevealActive`, `HasUnsavedChanges`, `State.Reset`, `Refresh`), `Data` (`OpenFiles`, `RootPath`, `Tree`, `Document`), `Options` (`Label` `prop.Text`, `ReadOnly` `prop.Bool`, `Prefs`, `OnPrefsChange`, `OnSelectFile`, `OnCloseFile`, `OnCloseFiles`, `OnCopyPath`, `OnOpenInTab`, `OnChange`, `OnDraftChange`, `OnSave`, `OnReadDir`, `OnRefresh`, `OnTreeAction`).
- `filepanel.View(state, doc, o)`: standalone tab viewer taking `*ui.Signal[*Document]`, `ViewState` (`HasUnsavedChanges`, `ViewState.Reset`, `Refresh`), `ViewOptions` (`RootPath`/`MissingPath` `prop.Text`, `ReadOnly` `prop.Bool`, `RetainOnUnmount`, `ScopeKey`, `OriginSource`, `OriginItem` defaulting to `doc.Path`, `Prefs`, `OnPrefsChange`, `OnChange`, `OnSave`, `OnCopyPath`, `RenderHTML`).
- Shared types & defaults: `Document`, `Location` (1-based `Line`, `Column`, inclusive `EndLine`), `Kind` (`KindAuto`, `KindMarkdown`, `KindCode`, `KindImage`, `KindHTML`, `KindBinary`), `filepanel.ResolveKind`, `filepanel.DefaultSource` (`"filepanel"`), `filepanel.DefaultViewSource` (`"filepanel-view"`), `Prefs` (`TreeClosed`, `TreeWidth`, `TreePosition`, `AutoSave`, `FilterChangedOnly`, `DisablePreview`, `Editor`, `EffectiveTreePosition`, `TreeOpen`, `PreviewMode`, `Clone`), `TreePosition` (`TreeRight`, `TreeLeft`), `EditorPrefs` (`DisableSoftWrap`, `HideLineNumbers`, `HideIndentGuides`, `ShowWhitespace`, `TabSize`, `SoftWrap`, `LineNumbers`, `IndentGuides`, `SetSoftWrap`, `SetLineNumbers`, `SetIndentGuides`).

## State, Identity & Host Ownership

- One zero-value `State` or `ViewState` per view and window. Nil panics. Key siblings.
- Publish immutable `*ui.Signal[*Data]` or `*ui.Signal[*Document]` with static options. Call `Refresh()` on the UI thread after direct state edits.
- Check `State.HasUnsavedChanges(path)` or `ViewState.HasUnsavedChanges()` before replacing a document. `State.RevealActive(highlight)` locates the active file in the tree.
- No public `Close()`. Call `filepanel.State.Reset()` or `filepanel.ViewState.Reset()` when detaching or clearing tab drafts. Use `Element.Disabled`, `theme.WithReducedMotion`, or `motion.Adopt`.
- Zero-value `Prefs` and `EditorPrefs` marshal to `{}`. Bind `Prefs` and `OnPrefsChange`; the tree splitter commits on release, double-click reset, or keyboard step.

## Key Contracts & Pitfalls

- `Panel` and `View` load `Document.Draft` once per `(Path, Revision)`; keep saved `Content`/`Revision` and set `HasSource` for empty HTML/SVG. Give `Document.Reveal` a fresh `*filepanel.Location` per jump and keep it on refresh.
- Both editors use `OnSave(req filepanel.SaveRequest, complete func(revision string, err error))`. Writes serialize per document within one `State` or `ViewState` instance. Coordinate other instances and direct writes in the host. Check the draft base `req.Revision` against storage before writing `req.Content` to `req.Path`. Call complete once on the UI thread with the new revision (required if changed) and nil, or a non-nil error. Failure pauses the failed draft. A different queued draft follows immediately on the unchanged base unless an external revision intervenes. Other edits follow normal auto-save timing. After a peer saves the active Markdown document, call `state.Markdown.MarkSavedAs(saved)` on the UI thread. The host maps revisions. Never use the active editor to confirm a parked path.
- Publish snapshots before or after completion, preferably in order. The editor defers the latest publication during a write and ignores recent versions as echoes. Give every storage change, including rollback, a fresh `Revision`. Do not use content hashes. External revisions reload `Panel` and clean views. A dirty `View` retains its base and pauses auto-save until an explicit save succeeds or undo restores clean text. An empty success revision during conflict adopts the host version.
- Keep the latest `Options.OnDraftChange` reader per path until nil or close. Notifications may merge per path. Nil means saved or replaced by a new revision or kind. Source preserves line endings. Rich Markdown keeps unchanged ones. `Panel` retains dirty or saving files across tabs. `Data.OpenFiles` preserves code and Markdown undo history until close or external revision. Queued manual saves survive tab switches and disabling auto-save. Automatic follow-ups require a visible, enabled, writable panel with auto-save on. Discard a draft by reopening saved text with a fresh `Revision` and nil `Draft`.
- `Panel` splits side-by-side at `>= 520` DIP (swapping to an inline tree below `520` DIP while preserving `Prefs.TreeClosed`), shortens Row 2 paths from leading directories while keeping full-path copy/tooltip payloads, binds `Cmd/Ctrl+P/W`, `Shift+Y`, `Alt+C`, `Shift+Alt+C`, flushes `Prefs.AutoSave` on switch, and syncs `Prefs.Editor` across `State.Code` and `State.Markdown` source mode.
- `ViewOptions.RetainOnUnmount` preserves drafts, undo, cursor, selection, and scroll across tab unmounts (`Reveal` wins). Keep `ViewOptions.ScopeKey` stable across workspace directory moves.

## Related & Next Hop

- [thread-info.md](thread-info.md), [file-tree.md](file-tree.md), [code-editor.md](code-editor.md), [markdown-editor.md](markdown-editor.md), [image-viewer.md](image-viewer.md), [split.md](split.md)
