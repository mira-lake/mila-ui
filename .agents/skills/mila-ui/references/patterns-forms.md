# Forms, Inputs, Controls & Settings Patterns

Packages covered include `ui/button` ([button](components/button.md)), `ui/input`, `ui/numberinput`, `ui/codeinput`, `ui/floatinput`, `ui/textarea`, `ui/editabletext`, `ui/picker`, `ui/segmented`, `ui/toggle`, `ui/checkbox`, `ui/slider`, `ui/calendar`, and `ui/settings`.

## 1. Choosing Input & Choice Controls

In a decision row, including icon buttons and destructive actions, place Confirm or Continue at the trailing edge (far right in left-to-right layouts), Cancel, Reject or Keep before it, and the most consequential refusal (such as “Reject and Stop”) at the leading edge. Match Tab order to the visual order. For destructive or consequential choices, focus the safe option by default. Otherwise keep the component’s usual initial focus. When a control ends the action it started, keep it in place.

- **Buttons (`ui/button`, `ui/holdbutton`, `ui/slideconfirm`, `ui/undobutton`, `ui/pixelbutton`)**: `button.Button` (`Variant`: `Neutral`, `Primary`, `Quiet`, `Danger`; `Size`: `Mini`, `Compact`, `Small`, `Medium`, `Large`), `IconButton`, `ToggleButton`, `ModeButton`, `MenuButton`, `SplitButton`, `LoadingButton`, `CopyButton`, `holdbutton.Button` (`ui/holdbutton`, 600 ms deliberate press), `slideconfirm.Confirm` (`ui/slideconfirm`, `SlideConfirm-01`, horizontal slide-to-confirm), `undobutton.Button` (`ui/undobutton`, reversible wait window), and `pixelbutton.Button` (`ui/pixelbutton`). For chat submit/stop triggers, use experimental `sendbutton.Button` (`x/sendbutton`, `SendButton-01`).
- **Text & structured fields**:
  - `input.Input` / `floatinput.Input` (`floatinput.Notch` default 36 DIP, `floatinput.Inside` 52 DIP) / `numberinput.AutoValue` / `input.PasswordInput` / `input.ActionInput` / `numberinput.DecimalInput` / `numberinput.NumberInput` / `codeinput.Input` / `input.Group` (`Input-01`..`09`, `FloatInput-01`, `CodeInput-01`, `NumberInput-01`..`02`).
  - `textarea.TextArea` for multi-line plain prose (`TextArea-01`..`02`); Enter inserts newlines.
  - `editabletext.Text` (`EditableText-01`..`02`) for click/F2 in-place rename bound to host `Source{ID, Revision, Value}`.
  - `taginput.Input` (`TagInput-01`..`02`) for free tags (`Suggestions: nil`) or completion-backed tags (`Suggestions != nil`).
  - `enveditor.Editor` (`EnvEditor-01`) for `.env` / key-value pairs with stable row IDs.
- **Single vs. multi-selection**:
  - 2–5 short visible choices (exclusive): `segmented.Segmented` (`Segmented-01`..`08`).
  - Multi-select compact bordered strip: `button.ToggleGroup` (`ToggleGroup-01`..`03`).
  - Larger/searchable/grouped lists: `picker.Select`, `picker.MultiSelect`, `picker.SearchSelect`, `picker.TreeSelect`, `picker.TreeMultiSelect` (`Select-01`..`13`).
  - Rich option descriptions or previews: `radiocard.RadioCards` (`RadioCards-01`..`06`) or `checkboxcard.CheckboxCards` (`CheckboxCards-01`..`03`).
  - Binary switches & checks: `checkbox.Checkbox`, `checkbox.Group`, `toggle.Switch`, `toggle.SwitchRow`, `settings.AutoSaveSwitch` (bound to `*settings.PreferenceField[bool]`; close on disposal).
- **Specialized pickers & settings**:
  - `slider.Slider`, `RangeSlider`, `SliderInput`, `ElasticSlider` (`ElasticSliderOptions.Segments` sets a positive target tick count clamped to `12..64`; narrow tracks reduce drawn ticks down to as few as `1`) (`Slider-01`..`08`).
  - For reasoning levels use `modelpicker.BasicSlider` and `modelpicker.ReasoningSlider` from `x/modelpicker` (`ModelPicker-02` and `ModelPicker-03`).
  - `calendar.Calendar`, `DatePicker`, `DateRangePicker` (civil dates) vs `DateReel` / `DateReelPicker` (local date-time drums).
  - `colorpicker.ColorPicker` (WCAG contrast readout + swatches), `iconpicker.Picker`, `dropzone.View`, `shortcut.Recorder` + `shortcut.IndexBindings` / `BindingIndex` / `ConflictBanner` (call `RecorderState.Reset()` to detach active capture), `filter.Editor`.
  - `settings.Page`, `PageHeader`, `Section`, `Row`, `StackedRow`, `TintRow`, `DisclosureRow`, `SubNavLayout`, `PinnedStage` (`Settings-01`, `Settings-02`).
  - `appearance.ThemePicker` and `appearance.SettingsPanel` (`Appearance-01`, `Appearance-02`) for caller-owned theme mode, preset, accent, tint, zoom, reading width, typography, and motion preferences.

Dropzone’s `OnChange` receives `[]dropzone.ItemSummary` metadata. Fetch cloned
bytes for one item with `state.ItemData(id)`, or use `state.Items()` for full
item snapshots and look up the ID in that slice.

## 2. Key Composition Patterns

### Asynchronous directory reads

Supply the following callback as `pathpicker.Options.OnLoadDirectory`. Here
`read` is a host directory reader returning `([]pathpicker.Entry, error)`,
`state` belongs to the picker and `window` is its original MyGo window.

```go
onLoad := func(req pathpicker.LoadRequest) {
    go func() {
        entries, err := read(req.Path, req.IncludeHidden)
        result := pathpicker.DirectoryResult{
            RequestID: req.RequestID, Path: req.Path, Status: pathpicker.LoadReady, Entries: entries,
        }
        if err != nil {
            result.Status, result.ErrorMessage = pathpicker.LoadError, err.Error()
        }
        window.Update(func() { state.ApplyDirectoryResult(result) })
    }()
}
```

The request ID and path identify the read. A superseded ID, a duplicate
terminal reply or a reply to that request after `state.Close()` is discarded.

### Loading a saved switch

Retain `w.field` as a `settings.PreferenceField[bool]` with its real owner and
field ID. Its initial `Known == false` shows the unloaded state. When the host
reads the stored value, hydrate it once on the UI thread and call `w.field.Refresh()` after direct mutations to exported fields so mounted switches observe the new values.

```go
w.field.Value, w.field.Stored = stored, stored
w.field.Known, w.field.StoredKnown = true, true
w.field.Refresh()
```

Mount the switch with the host’s `func(settings.PreferenceChange)` save handler.

```go
settings.AutoSaveSwitch(&w.field, settings.AutoSaveSwitchOptions{
    Title: prop.Str("Auto-save"), OnSave: w.savePreference,
})
```

Hydration leaves the save handler idle. A toggle or explicit retry invokes it.
Return the original request to `w.field.Receive` on the owning window. Call `w.field.Close()` when permanently disposing the field.

### Sliders and dynamic rows

Retain one value signal per model parameter. Here `w.temperature` is a `*ui.Signal[float64]`. Bind two signals for `slider.RangeSlider` and a string signal for the selected level of `modelpicker.ReasoningSlider`. For reorderable rows, let `ui.For` identify the row by its stable parameter ID.

```go
slider.Slider(w.temperature, 0, 2, slider.Options{
    Label:    prop.Str("Temperature"),
    Step:     0.1,
    Marks:    []slider.SliderMark{{Value: 0, Label: "0"}, {Value: 1, Label: "1"}, {Value: 2, Label: "2"}},
    OnChange: w.onModelParamChange,
})
```

For multi-row keybinding tables (`ui/shortcut`), pre-index bindings with `shortcut.IndexBindings` (`*shortcut.BindingIndex`) and render pending conflicts via `shortcut.ConflictBanner`, calling `RecorderState.Reset()` when detaching or clearing each recorder state.

### Settings Page with Sub-Navigation & Inline Reset (`ui/settings`)

Here `w.activeTab` holds a string signal, `w.autoSave` holds a boolean signal and `w.defaultAutoSave` is a bool. `w.dirtyCount` reads the current signals and returns an int.

```go
settings.Page(settings.PageOptions{}, func() {
    settings.PageHeader(settings.PageHeaderOptions{Title: prop.Str("Preferences")})
    settings.SubNavLayout(w.activeTab, navItems, settings.SubNavOptions{}, func(id string) {
        settings.Section(settings.SectionOptions{
            Title:         prop.Str("Behavior"),
            ModifiedCount: w.dirtyCount,
            OnReset:       w.resetBehavior,
        }, func(s *settings.Scope) {
            s.Row(settings.RowOptions{
                Title:    prop.Str("Auto-save drafts"),
                Modified: func() bool { return w.autoSave.Get() != w.defaultAutoSave },
                OnReset:  func() { w.autoSave.Set(w.defaultAutoSave) },
            }, func() {
                toggle.Switch(w.autoSave, toggle.SwitchOptions{Label: prop.Str("Auto-save drafts")})
            })
        })
    })
})
```

## 3. Common Anti-Patterns

- Keep the value signal with its data owner. A signal created inside a row mount disappears when the row leaves the tree.
- Writable signals passed to `checkbox.Checkbox`, `toggle.Switch`, and `button.ToggleItem.On` update before the change callback. Use the callback for persistence or other side effects.
- **Never use `Segmented` for multi-select or > 5 long items**: Use `button.ToggleGroup` for multi-toggle strips and `picker.Select` when choices exceed compact horizontal width.
- **Never render unloaded settings as `false`**: Use `settings.AutoSaveSwitch` with `*settings.PreferenceField[bool]` so unloaded state stays `Unknown` until the host loads the preference.
- **Never assume `Step` can be arbitrary on `slider.Slider`**: `Step` must be `0` or divide `max - min` evenly (`(max-min)/Step` integer); `RangeSlider` requires finite `min < max`.
