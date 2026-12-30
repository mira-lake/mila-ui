---
packages: ["x/filepanel"]
---

# File Panel (`x/filepanel`)

Workspace file browser and editor (`FilePanel-01`).

## Use / Do Not Use

- Edit Markdown/code/SVG/HTML, preview images or promote tabs.
- Use `ui/filetree` for just a tree, or `ui/codeeditor` / `ui/markdowneditor` when the host builds its own chrome.
- Hosts own file I/O, snapshots and draft persistence.
- Never retain `*ui.Context` or `ui.Element` in callbacks or share state across windows.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/filepanel` (no `x/*` dependencies).
- `filepanel.Panel(state, data, o)` (`FilePanel-01`): `*ui.Signal[*Data]`, `State` (`PreviewTab`, `PreviewPath`, `RevealActive`, `HasUnsavedChanges`, `State.Reset`, `Refresh`), `Data` (`OpenFiles`, `RootPath`, `Tree`, `Document`), `Options` (`Label` `prop.Text`, `ReadOnly` `prop.Bool`, `Prefs`, `OnPrefsChange`, `OnSelectFile`, `OnCloseFile`, `OnCloseFiles`, `OnCopyPath`, `OnOpenInTab`, `OnChange`, `OnDraftChange`, `OnSave`, `OnReadDir`, `OnRefresh`, `OnTreeAction`).
- `filepanel.View(state, doc, o)`: `*ui.Signal[*Document]`, `ViewState` (`HasUnsavedChanges`, `ViewState.Reset`, `Refresh`), `ViewOptions` (`RootPath`/`MissingPath` `prop.Text`, `ReadOnly` `prop.Bool`, `RetainOnUnmount`, `ScopeKey`, `OriginSource`, `OriginItem` defaulting to `doc.Path`, `Prefs`, `OnPrefsChange`, `OnChange`, `OnSave`, `OnCopyPath`, `RenderHTML`).
- Shared types & defaults: `Document`, `Location` (1-based `Line`, `Column`, inclusive `EndLine`), `Kind` (`KindAuto`, `KindMarkdown`, `KindCode`, `KindImage`, `KindHTML`, `KindBinary`), `filepanel.ResolveKind`, `filepanel.DefaultSource` (`"filepanel"`), `filepanel.DefaultViewSource` (`"filepanel-view"`), `Prefs` (`TreeClosed`, `TreeWidth`, `TreePosition`, `AutoSave`, `FilterChangedOnly`, `DisablePreview`, `Editor`, `EffectiveTreePosition`, `TreeOpen`, `PreviewMode`, `Clone`), `TreePosition` (`TreeRight`, `TreeLeft`), `EditorPrefs` (`DisableSoftWrap`, `HideLineNumbers`, `HideIndentGuides`, `ShowWhitespace`, `TabSize`, `SoftWrap`, `LineNumbers`, `IndentGuides`, `SetSoftWrap`, `SetLineNumbers`, `SetIndentGuides`).

## State, Identity & Host Ownership

- One zero-value `State` or `ViewState` per view and window. Nil panics. Key siblings.
- Use immutable snapshots and static options. Call `Refresh()` on the UI thread after edits. Avoid `Document.Loading` for background reads. It clears focus.
- Check `State.HasUnsavedChanges(path)` or `ViewState.HasUnsavedChanges()` before replacing a document. Both report edits, IME composition and in-flight writes that differ from current text. `State.RevealActive(highlight)` reveals the active file.
- No public `Close()`. Call `filepanel.State.Reset()` or `filepanel.ViewState.Reset()` when detaching or clearing tab drafts. Use `Element.Disabled`, `theme.WithReducedMotion`, or `motion.Adopt`.
- Zero-value `Prefs` and `EditorPrefs` marshal to `{}`. Bind `Prefs` and `OnPrefsChange`; the tree splitter commits on release, double-click reset, or keyboard step.

## Key Contracts & Pitfalls

- Use the same pointer to resend `Document.Draft`. Give each new draft (even empty) a new immutable pointer. Never mutate or share it. Without `OnDraftChange`, never resend old text as new after an empty save receipt. Keep saved `Content`/`Revision` and set `HasSource` for empty HTML/SVG. Give `Document.Reveal` a fresh `*filepanel.Location` per jump and keep it on refresh.
- Both use `OnSave(req filepanel.SaveRequest, complete func(revision string, err error))`. Writes serialize per document per state. Coordinate peers and direct writes. Check `req.Revision` before writing `req.Content` to `req.Path`. Call complete once on the UI thread with the new revision and nil, or an error. Failure pauses that draft. A different queued draft retries on the unchanged base unless superseded. After a peer saves active Markdown, call `state.Markdown.MarkSavedAs(saved)` on the UI thread. Map revisions in the host. Never confirm parked paths via the active editor.
- Publish snapshots in order before or after completion. Writes defer the latest snapshot. Recent revisions count as echoes. Assign fresh revisions even for rollback. Avoid hashes. A dirty `View` keeps its base and pauses auto-save until explicit save succeeds, undo restores clean text or an edit matches external content. Matching edits adopt the external revision in place. `Panel` does the same for a repeated unsaved `Draft` and loads a different draft normally. Empty success revision adopts the conflicting host revision.
- Keep the latest `Options.OnDraftChange` reader per path until nil or close. Notifications may merge. Replace it even for repeated text on a new saved baseline. Nil means committed text matches storage with no different write pending, or a revision or kind replaced the draft. Undo during a write reports the draft immediately. Failure releases it if storage matches. Source preserves line endings. Rich Markdown preserves unchanged ones. `Panel` retains dirty or saving files across tabs. `Data.OpenFiles` preserves undo until close or external replacement. Queued manual saves survive tab switches and disabling auto-save. Automatic retries require a visible, enabled, writable panel with auto-save on. Discard via fresh `Revision` and nil `Draft`.
- `Panel` splits at 520 DIP; narrow inline trees preserve `Prefs.TreeClosed`. Row 2 shortens paths while keeping copy/tooltip text. Binds `Cmd/Ctrl+S/P/W`, `Shift+Y`, `Alt+C`, `Shift+Alt+C`, flushes `Prefs.AutoSave` on switch, syncs `Prefs.Editor` across `Code`/`Markdown` source. On `OnCloseFile`/`OnCloseFiles` of active tab, activate right neighbor (else left); `Panel` focuses it on direct close.
- `ViewOptions.RetainOnUnmount` preserves drafts, undo, cursor, selection, and scroll across tab unmounts (`Reveal` wins). Keep `ViewOptions.ScopeKey` stable across workspace directory moves.

## Related & Next Hop

- [thread-info.md](thread-info.md), [file-tree.md](file-tree.md), [code-editor.md](code-editor.md), [markdown-editor.md](markdown-editor.md), [image-viewer.md](image-viewer.md), [split.md](split.md)
