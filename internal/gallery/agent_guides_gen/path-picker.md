---
packages: ["ui/pathpicker"]
---

# Path Picker (`ui/pathpicker`)

Filesystem-agnostic directory and file selector (`Browser`, `PathPickerDialog`, and completion-backed `PathInput`) driven by host-owned asynchronous directory loading and folder creation callbacks.

## Use / Do Not Use

- Use `pathpicker.PathPickerDialog` or `pathpicker.Browser` for full directory navigation, quick places (`Shortcuts`, `Favorites`, `Recent`), hidden-file filtering, and optional new-folder creation.
- Use `pathpicker.PathInput` for compact form fields combining a single-line path editor, anchored autocomplete suggestions, and an optional browse button opening `PathPickerDialog`.
- Do not expect `ui/pathpicker` to touch disk or remote RPCs directly; the host owns all filesystem listing and folder creation.
- Do not mutate `pathpicker.State` from background goroutines; capture `ui.Current()` before starting async work and marshal `ApplyDirectoryResult` and `ApplyCreateResult` onto the original UI thread via `Context.Post` or `Window.Update`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/pathpicker` (and `github.com/egoist/mygo/ui` for `*ui.Signal` and `ui.Element`).
- Primary calls: `pathpicker.Browser(state, o)`, `pathpicker.PathPickerDialog(open, state, dialogOpts)` (`open *ui.Signal[bool]`), `pathpicker.PathInput(value, state, inputOpts)` (`value *ui.Signal[string]`), all returning `ui.Element` (a `nil` `state` without `StateFunc`, or `nil` `open`/`value` without `OpenFunc`/`ValueFunc`, returns an empty `ui.Element{}`).
- State & types: `pathpicker.NewState`, `pathpicker.State`, `pathpicker.Options` (with `StateFunc` and `*Func` reactive overrides), `pathpicker.DialogOptions` (with `OpenFunc` and `MaxHeightFunc`), `pathpicker.InputOptions` (with `ValueFunc` and `*Func` field overrides), `pathpicker.Entry`, `pathpicker.Place`, `pathpicker.LoadRequest`, `pathpicker.DirectoryResult`, `pathpicker.CreateRequest`, `pathpicker.CreateResult`, `pathpicker.ConfirmEvent`, `pathpicker.ModeDirectory`, `pathpicker.CreateExplicit`, `pathpicker.PathStyleAuto`.
- Path helpers: `pathpicker.NormalizePath`, `pathpicker.IsRootPath`, `pathpicker.ParentPath`, `pathpicker.BaseName`, `pathpicker.JoinPath` (style-aware POSIX/Windows path normalization and traversal matching `PathStyle`).
- Forms: `PathPicker-01..PathPicker-02` (full directory/file browser and modal dialog; inline `PathInput` with completion popover and browse trigger).

## State, Identity & Host Ownership

- Retain one `*pathpicker.State` (or `pathpicker.NewState(initialPath)`) at a stable address per instance and window; switch owners while mounted via `Options.StateFunc` paired with `DialogOptions.OpenFunc` or `InputOptions.ValueFunc`, and chain `.Key(...)` on the returned `ui.Element` in lists.
- Call `State.Close()` when permanently retiring the picker state to invalidate outstanding request IDs, close `LoadRequest.Done`, and release transient overlay state.
- Echo `LoadRequest.RequestID` and `CreateRequest.RequestID` back in `DirectoryResult` and `CreateResult` passed to `State.ApplyDirectoryResult` and `State.ApplyCreateResult` so stale, out-of-order, or post-`Close` replies are dropped automatically.
- Host owns filesystem/RPC I/O (`Options.OnLoadDirectory`, `Options.OnCreateDirectory`), favorite persistence (`Options.OnToggleFavorite`), and confirmed path adoption (`Options.OnConfirm`, `InputOptions.OnChange`).

## Key Contracts & Pitfalls

- Call `State.ApplyDirectoryResult` and `State.ApplyCreateResult` strictly on the UI thread (`Context.Post` / `Window.Update`); guard callbacks against owner teardown.
- `Options.Mode` defaults to `pathpicker.ModeDirectory`, `Options.CreatePolicy` defaults to `pathpicker.CreateExplicit`, and `Options.PathStyle` defaults to `pathpicker.PathStyleAuto`.
- `Options.IconTint` defaults to `theme.DefaultTintPercent` (`40%`) for file and directory icons; disabled and non-selectable context rows remain monochrome.
- `DialogOptions` defaults to 720 DIP width and 520 DIP `MaxHeight`, clamped to the active viewport.

## Related & Next Hop

- Form field integration patterns: [patterns-forms.md](../patterns-forms.md)
- Modal dialog layering and focus return: [patterns-overlays.md](../patterns-overlays.md)
