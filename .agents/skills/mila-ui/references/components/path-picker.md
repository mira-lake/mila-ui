---
packages: ["ui/pathpicker"]
---

# Path Picker (`ui/pathpicker`)

Select files and directories with host callbacks for asynchronous listing and folder creation.

## Use / Do Not Use

- Use `pathpicker.PathPickerDialog` or `pathpicker.Browser` for full directory navigation, quick places (`Shortcuts`, `Favorites`, `Recent`), hidden-file filtering, and optional new-folder creation.
- Use `pathpicker.PathInput` for a single-line field with anchored suggestions and an optional button opening `PathPickerDialog`.
- The host handles disk and RPC access for listing and creation.
- Capture `ui.Current()` before async work. Only mutate `pathpicker.State` on the original UI thread. Use `Context.Post` or `Window.Update` for `State.ApplyDirectoryResult` and `State.ApplyCreateResult` and guard against owner teardown.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/pathpicker` (with `github.com/mira-lake/mila-ui/ui/prop` for static `prop.Str` / `prop.Flag` helpers and `github.com/egoist/mygo/ui` for `*ui.Signal` and `ui.Element`).
- Primary calls: `pathpicker.Browser(state, o)`, `pathpicker.PathPickerDialog(open, state, dialogOpts)` (`open *ui.Signal[bool]`), `pathpicker.PathInput(value, state, inputOpts)` (`value *ui.Signal[string]`), all returning `ui.Element` (a `nil` `state`, `open`, or `value` returns an empty `ui.Element{}`).
- State & types: `pathpicker.NewState`, `pathpicker.State`, `pathpicker.Options` (`Title`, `ContextSubtitle`, `Placeholder`, `ConfirmLabel`, `HomePath` as `prop.Text`; `Shortcuts`, `Favorites`, `Recent` as `func() []Place`; structural fields `Mode`, `ShowFilesInDirectoryMode`, `AllowedExtensions`, `CreatePolicy`, `PathStyle`, `Width`, `Height`, `HideFooter`, `IconTint` static at mount), `pathpicker.DialogOptions` (`MaxHeight`), `pathpicker.InputOptions` (`Label`, `DialogTitle` as `prop.Text`; `ReadOnly`, `Invalid` as `prop.Bool`; `Compact`, `HideBrowseButton`, `MaxSuggestions` static at mount), `pathpicker.Entry`, `pathpicker.Place`, `pathpicker.LoadRequest`, `pathpicker.DirectoryResult`, `pathpicker.CreateRequest`, `pathpicker.CreateResult`, `pathpicker.ConfirmEvent`, `pathpicker.ModeDirectory`, `pathpicker.CreateExplicit`, `pathpicker.PathStyleAuto`. Disable via native `Element.Disabled` on the returned `ui.Element` or an ancestor, and control reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Path helpers: `pathpicker.NormalizePath`, `pathpicker.IsRootPath`, `pathpicker.ParentPath`, `pathpicker.BaseName`, `pathpicker.JoinPath` (style-aware POSIX/Windows path normalization and traversal matching `PathStyle`).
- POSIX accepts literal backslashes in folder names. Windows sibling and creation reply comparisons ignore case and trailing ASCII spaces. Avoid trailing spaces in new Windows names.
- Forms: `PathPicker-01..PathPicker-02` (full directory/file browser and modal dialog; inline `PathInput` with completion popover and browse trigger).

## State, Identity & Host Ownership

- Retain one `*pathpicker.State` (or `pathpicker.NewState(initialPath)`) at a stable address per instance and window; wrap in `ui.DynamicOn` keyed by state pointer (or structural mode/policy options) when switching owners while mounted, and chain `.Key(...)` on the returned `ui.Element` in lists.
- Call `State.Close()` when permanently retiring the picker state to invalidate outstanding request IDs, close `LoadRequest.Done`, and release transient overlay state; a closed `State` cannot be reused.
- `State.OpenDialog()` ignores calls on a nil or closed state or while folder creation is pending. The Browse button stays disabled until creation finishes or is canceled.
- Echo `LoadRequest.RequestID` in `DirectoryResult` and `CreateRequest.RequestID` in `CreateResult`. The picker drops stale, out-of-order and post-`Close` replies.
- Only an empty `DirectoryResult.Path` counts as omitted. A create reply without an ID cannot change an unsubmitted draft. Return a child path in `CreateResult.CreatedPath`, never a parent step.
- Use `LoadRequest.Inline` and `CreateRequest.Inline` to scope any retained directory metadata to the requesting surface (inline suggestions or browser dialog).
- Host owns filesystem/RPC I/O (`Options.OnLoadDirectory`, `Options.OnCreateDirectory`), favorite persistence (`Options.OnToggleFavorite`), and confirmed path adoption (`Options.OnConfirm`, `InputOptions.OnChange`).

## Key Contracts & Pitfalls

- Defaults are `pathpicker.ModeDirectory` for `Options.Mode`, `pathpicker.CreateExplicit` for `Options.CreatePolicy` and `pathpicker.PathStyleAuto` for `Options.PathStyle`. Auto follows the target syntax. Relative paths without Windows markers inherit the active style, initially inferred from `Options.HomePath` and `Options.Shortcuts`.
- With `pathpicker.CreateExplicit` and `Options.OnCreateDirectory` in directory mode, Enter on a valid unmatched name in a loaded directory opens a draft in the browser or dialog. A second Enter requests creation. New Folder also accepts a valid, unused filter as the initial name. Compact suggestions do not open drafts.
- A folder is starred when listed in `Options.Favorites` or marked by `Entry.Favorite`. Toggling a star keeps the row in place until refresh, a return to the directory, or reopening the picker.
- Parent navigation stops at unresolved `..` steps. For missing directories, `pathpicker.CreateAuto` validates each folder name below the root.
- `Options.IconTint` defaults to `theme.DefaultTintPercent` (`40%`) for file and directory icons; disabled and non-selectable context rows remain monochrome.
- `DialogOptions` defaults to 720 DIP width and 520 DIP `MaxHeight`, clamped to the active viewport.

## Related & Next Hop

- Form field integration patterns: [patterns-forms.md](../patterns-forms.md)
- Modal dialog layering and focus return: [patterns-overlays.md](../patterns-overlays.md)
