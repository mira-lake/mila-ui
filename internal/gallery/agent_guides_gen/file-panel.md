---
packages: ["x/filepanel"]
---

# File Panel (`x/filepanel`)

Experimental workspace file browser, multi-file tab strip, editor, and standalone single-file view (`ThreadInfo-05`).

## Use / Do Not Use

- Browse workspace files, edit Markdown/code/SVG/HTML documents, preview images, or mount a promoted single-file tab.
- Use `ui/filetree` for a standalone tree without tabs or viewer, or `ui/codeeditor` / `ui/markdowneditor` when the host builds its own chrome.
- Hosts own filesystem I/O, snapshots, drafts across tabs, and persistence.
- Never retain `*ui.Context` or `ui.Element` in callbacks or share state across windows.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/filepanel` (experimental `x/*` package, zero `x/*` dependencies).
- `filepanel.Panel(state, data, o)` (`ThreadInfo-05`): `*ui.Signal[*Data]`, `State` (`PreviewTab`, `PreviewPath`, `RevealActive`, `HasUnsavedChanges`, `State.Reset`, `Refresh`), `Data` (`OpenFiles`, `RootPath`, `Tree`, `Document`), `Options` (`Label` `prop.Text`, `ReadOnly` `prop.Bool`, `Prefs`, `OnPrefsChange`, `OnSelectFile`, `OnCloseFile`, `OnCloseFiles`, `OnCopyPath`, `OnOpenInTab`, `OnChange`, `OnDraftChange`, `OnSave`, `OnReadDir`, `OnRefresh`, `OnTreeAction`).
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
- Both editors use `OnSave(req filepanel.SaveRequest, complete func(revision string, err error))`. Track `ID` per state, write `Content` to `Path` against `Revision`, then call that request’s completion once on the UI thread. Pass the new revision (empty if unchanged) and nil for success. Later edits stay dirty. A non-nil error pauses auto-save for the unchanged draft. A matching snapshot alone never confirms a write.
- Publish snapshots in write order. A unique match advances the draft base and blocks older revisions. For overlapping identical writes, report each new revision in order. Ambiguous snapshots wait for replies to identify the write. A dirty `View` keeps its base across unrelated revisions and blocks auto-save. Check `SaveRequest.Revision` against storage before writing. Only an explicit save submitted during the conflict that succeeds for the current text clears it. Empty success revisions then use the published version.
- Retain the latest `Options.OnDraftChange` reader per path (release on nil/close; omit `OnChange` to avoid per-keystroke full-buffer copies).
- `Panel` splits side-by-side at `>= 520` DIP (swapping to an inline tree below `520` DIP while preserving `Prefs.TreeClosed`), shortens Row 2 paths from leading directories while keeping full-path copy/tooltip payloads, binds `Cmd/Ctrl+P/W`, `Shift+Y`, `Alt+C`, `Shift+Alt+C`, flushes `Prefs.AutoSave` on switch, and syncs `Prefs.Editor` across `State.Code` and `State.Markdown` source mode.
- `ViewOptions.RetainOnUnmount` preserves drafts, undo, cursor, selection, and scroll across tab unmounts (`Reveal` wins). Keep `ViewOptions.ScopeKey` stable across workspace directory moves.

## Related & Next Hop

- [thread-info.md](thread-info.md), [file-tree.md](file-tree.md), [code-editor.md](code-editor.md), [markdown-editor.md](markdown-editor.md), [image-viewer.md](image-viewer.md), [split.md](split.md)
