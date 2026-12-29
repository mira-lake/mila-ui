---
packages: ["x/filepanel"]
---

# File Panel (`x/filepanel`)

Experimental workspace file browser, multi-file tab strip, editor, and standalone single-file view (`FilePanel-01`).

## Use / Do Not Use

- Browse workspace files, edit Markdown/code/SVG/HTML documents, preview images, or mount a promoted single-file tab.
- Use `ui/filetree` for a standalone tree without tabs or viewer, or `ui/codeeditor` / `ui/markdowneditor` when the host builds its own chrome.
- Hosts own file I/O, snapshots and draft persistence.
- Never retain `*ui.Context` or `ui.Element` in callbacks or share state across windows.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/filepanel` (no `x/*` dependencies).
- `filepanel.Panel(state, data, o)` (`FilePanel-01`): `*ui.Signal[*Data]`, `State` (`PreviewTab`, `PreviewPath`, `RevealActive`, `HasUnsavedChanges`, `State.Reset`, `Refresh`), `Data` (`OpenFiles`, `RootPath`, `Tree`, `Document`), `Options` (`Label` `prop.Text`, `ReadOnly` `prop.Bool`, `Prefs`, `OnPrefsChange`, `OnSelectFile`, `OnCloseFile`, `OnCloseFiles`, `OnCopyPath`, `OnOpenInTab`, `OnChange`, `OnDraftChange`, `OnSave`, `OnReadDir`, `OnRefresh`, `OnTreeAction`).
- `filepanel.View(state, doc, o)`: standalone tab viewer taking `*ui.Signal[*Document]`, `ViewState` (`HasUnsavedChanges`, `ViewState.Reset`, `Refresh`), `ViewOptions` (`RootPath`/`MissingPath` `prop.Text`, `ReadOnly` `prop.Bool`, `RetainOnUnmount`, `ScopeKey`, `OriginSource`, `OriginItem` defaulting to `doc.Path`, `Prefs`, `OnPrefsChange`, `OnChange`, `OnSave`, `OnCopyPath`, `RenderHTML`).
- Shared types & defaults: `Document`, `Location` (1-based `Line`, `Column`, inclusive `EndLine`), `Kind` (`KindAuto`, `KindMarkdown`, `KindCode`, `KindImage`, `KindHTML`, `KindBinary`), `filepanel.ResolveKind`, `filepanel.DefaultSource` (`"filepanel"`), `filepanel.DefaultViewSource` (`"filepanel-view"`), `Prefs` (`TreeClosed`, `TreeWidth`, `TreePosition`, `AutoSave`, `FilterChangedOnly`, `DisablePreview`, `Editor`, `EffectiveTreePosition`, `TreeOpen`, `PreviewMode`, `Clone`), `TreePosition` (`TreeRight`, `TreeLeft`), `EditorPrefs` (`DisableSoftWrap`, `HideLineNumbers`, `HideIndentGuides`, `ShowWhitespace`, `TabSize`, `SoftWrap`, `LineNumbers`, `IndentGuides`, `SetSoftWrap`, `SetLineNumbers`, `SetIndentGuides`).

## State, Identity & Host Ownership

- One zero-value `State` or `ViewState` per view and window. Nil panics. Key siblings.
- Publish immutable snapshots with static options. Call `Refresh()` on the UI thread after direct edits. `Document.Loading` replaces the editor and clears focus. For background reads keep it false and publish the new revision when ready.
- Check `State.HasUnsavedChanges(path)` or `ViewState.HasUnsavedChanges()` before replacing a document. Both report edits, IME composition and in-flight writes that differ from current text. `State.RevealActive(highlight)` reveals the active file.
- No public `Close()`. Call `filepanel.State.Reset()` or `filepanel.ViewState.Reset()` when detaching or clearing tab drafts. Use `Element.Disabled`, `theme.WithReducedMotion`, or `motion.Adopt`.
- Zero-value `Prefs` and `EditorPrefs` marshal to `{}`. Bind `Prefs` and `OnPrefsChange`; the tree splitter commits on release, double-click reset, or keyboard step.

## Key Contracts & Pitfalls

- `Panel` and `View` load `Document.Draft` once per `(Path, Revision)`; keep saved `Content`/`Revision` and set `HasSource` for empty HTML/SVG. Give `Document.Reveal` a fresh `*filepanel.Location` per jump and keep it on refresh.
- Both use `OnSave(req filepanel.SaveRequest, complete func(revision string, err error))`. Writes serialize per document per state. Coordinate peers and direct writes. Check `req.Revision` before writing `req.Content` to `req.Path`. Call complete once on the UI thread with the new revision and nil, or an error. Failure pauses that draft. A different queued draft retries on the unchanged base unless superseded. After a peer saves active Markdown, call `state.Markdown.MarkSavedAs(saved)` on the UI thread. Map revisions in the host. Never confirm parked paths via the active editor.
- Publish snapshots in order before or after completion. Writes defer the latest snapshot. Recent revisions count as echoes. Assign fresh revisions even for rollback. Avoid hashes. A dirty `View` keeps its base and pauses auto-save until explicit save succeeds, undo restores clean text or an edit matches external content. Matching edits adopt the external revision in place. `Panel` does the same for a repeated unsaved `Draft` and loads a different draft normally. Empty success revision adopts the conflicting host revision.
- Keep the latest `Options.OnDraftChange` reader per path until nil or close. Notifications may merge. Nil means committed text matches storage with no different write pending, or a revision or kind replaced the draft. Undo during a write immediately reports the draft and keeps `State.HasUnsavedChanges` true. Retain it on success. Failure releases it if storage matches. Source preserves line endings. Rich Markdown preserves unchanged ones. `Panel` retains dirty or saving files across tabs. `Data.OpenFiles` preserves undo until close or external replacement. Queued manual saves survive tab switches and disabling auto-save. Automatic retries require a visible, enabled, writable panel with auto-save on. Discard via fresh `Revision` and nil `Draft`.
- `Panel` splits at 520 DIP. Inline trees below 520 preserve `Prefs.TreeClosed`. Row 2 shortens paths but keeps full copy and tooltip text. It binds `Cmd/Ctrl+P/W`, `Shift+Y`, `Alt+C`, `Shift+Alt+C`, flushes `Prefs.AutoSave` on switch, and syncs `Prefs.Editor` across `State.Code` and `State.Markdown` source mode.
- `ViewOptions.RetainOnUnmount` preserves drafts, undo, cursor, selection, and scroll across tab unmounts (`Reveal` wins). Keep `ViewOptions.ScopeKey` stable across workspace directory moves.

## Related & Next Hop

- [thread-info.md](thread-info.md), [file-tree.md](file-tree.md), [code-editor.md](code-editor.md), [markdown-editor.md](markdown-editor.md), [image-viewer.md](image-viewer.md), [split.md](split.md)
