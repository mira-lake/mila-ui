# Forms, Inputs, Controls & Settings Patterns

Package sources include [button](../../../../ui/button), [input](../../../../ui/input), [textarea](../../../../ui/textarea), [editabletext](../../../../ui/editabletext), [picker](../../../../ui/picker), [segmented](../../../../ui/segmented), [toggle](../../../../ui/toggle), [checkbox](../../../../ui/checkbox), [slider](../../../../ui/slider), [calendar](../../../../ui/calendar), [settings](../../../../ui/settings).

## 1. Choosing Input & Choice Controls

- **Buttons (`ui/button`)**: `Button` (`Variant`: `Neutral`, `Primary`, `Quiet`, `Danger`; `Size`: `Small`, `Medium`, `Large`), `IconButton`, `ToggleButton`, `ModeButton`, `MenuButton`, `SplitButton`, `LoadingButton`, `CopyButton`, `HoldButton` (600 ms deliberate press), `UndoButton` (reversible wait window), `PixelButton`, and `SendButton` (`SendButton-01`).
- **Text & structured fields**:
  - `input.Input` / `PasswordInput` / `ActionInput` / `DecimalInput` / `CodeInput` / `InputGroup` (`Input-01`..`09`, `CodeInput-01`, `NumberInput-01`).
  - `textarea.TextArea` for multi-line plain prose (`TextArea-01`..`02`); Enter inserts newlines.
  - `editabletext.Text` (`EditableText-01`..`02`) for click/F2 in-place rename bound to host `Source{ID, Revision, Value}`.
  - `taginput.Input` (`TagInput-01`..`02`) for free tags (`Suggestions: nil`) or completion-backed tags (`Suggestions != nil`).
  - `enveditor.Editor` (`EnvEditor-01`) for `.env` / key-value pairs with stable row IDs.
- **Single vs. multi-selection**:
  - 2–5 short visible choices (exclusive): `segmented.Segmented` (`Segmented-01`..`07`).
  - Multi-select compact bordered strip: `button.ToggleGroup` (`ToggleGroup-01`..`03`).
  - Larger/searchable/grouped lists: `picker.Select`, `picker.MultiSelect`, `picker.SearchSelect`, `picker.TreeSelect`, `picker.TreeMultiSelect` (`Select-01`..`13`).
  - Rich option descriptions or previews: `radiocard.RadioCards` / `AppearanceCards` (`RadioCards-01`..`06`, `AppearanceCards-01`) or `checkboxcard.CheckboxCards` (`CheckboxCards-01`..`03`).
  - Binary switches & checks: `checkbox.Checkbox`, `checkbox.CheckboxGroup`, `toggle.Switch`, `toggle.SwitchRow`, `toggle.AutoSaveSwitch` (bound to `*status.PreferenceField[bool]`; close on disposal).
- **Specialized pickers & settings**:
  - `slider.Slider`, `RangeSlider`, `SliderInput`, `ElasticSlider`, `ReasoningSlider` (`Slider-01`..`08`).
  - `calendar.Calendar`, `DatePicker`, `DateRangePicker` (civil dates) vs `DateReel` / `DateReelPicker` (local date-time drums).
  - `colorpicker.ColorPicker` (WCAG contrast readout + swatches), `iconpicker.Picker`, `dropzone.View`, `shortcut.Recorder`, `filter.Editor`.
  - `settings.Page`, `PageHeader`, `Section`, `Row`, `StackedRow`, `DisclosureRow`, `SubNavLayout`, `PinnedStage` (`Settings-01`..`02`).

## 2. Key Composition Patterns

### Sliders & Dynamic Rows: Stable Keys + Host Pointers

`slider.Slider`, `slider.RangeSlider`, and `slider.ReasoningSlider` bind directly to caller-owned pointers and manage native pointer capture across builds:

```go
c.Key("temp-slider")
slider.Slider(c, &w.temperature, 0, 2, slider.Options{
    Label:    "Temperature",
    Step:     0.1,
    Marks:    []slider.SliderMark{{Value: 0, Label: "0"}, {Value: 1, Label: "1"}, {Value: 2, Label: "2"}},
    OnChange: w.onModelParamChange,
})
```

### Settings Page with Sub-Navigation & Inline Reset (`ui/settings`)

```go
settings.Page(c, settings.PageOptions{}, func() {
    settings.PageHeader(c, settings.PageHeaderOptions{Title: "Preferences"})
    settings.SubNavLayout(c, &w.activeTab, navItems, settings.SubNavOptions{}, func(id string) {
        settings.Section(c, settings.SectionOptions{
            Title:         "Behavior",
            ModifiedCount: w.dirtyCount,
            OnReset:       w.resetBehavior,
        }, func(s *settings.Scope) {
            s.Row(c, settings.RowOptions{
                Title:    "Auto-save drafts",
                Modified: w.autoSave != w.defaultAutoSave,
                OnReset:  func() { w.autoSave = w.defaultAutoSave },
            }, func() {
                c.Key("autosave")
                toggle.Switch(c, &w.autoSave, toggle.SwitchOptions{Label: "Auto-save drafts"})
            })
        })
    })
})
```

## 3. Common Anti-Patterns

- **Never bind sliders or inputs to temporary loop variables**: Taking `&item.Val` of a range copy loses edits and breaks native pointer capture; index `&slice[i].Val` or pass a stable model pointer, preceded by `c.Key(item.ID)`.
- **Never double-toggle in `OnChange`**: `checkbox.Checkbox`, `toggle.Switch`, and `button.ToggleGroup` mutate `*bool` before calling `OnChange`; use `OnChange` only to persist or schedule side effects.
- **Never use `Segmented` for multi-select or > 5 long items**: Use `button.ToggleGroup` for multi-toggle strips and `picker.Select` when choices exceed compact horizontal width.
- **Never render unloaded settings as `false`**: Use `toggle.AutoSaveSwitch` with `*status.PreferenceField[bool]` so unloaded state stays `Unknown` until the host loads the preference.
- **Never assume `Step` can be arbitrary on `slider.Slider`**: `Step` must be `0` or divide `max - min` evenly (`(max-min)/Step` integer); `RangeSlider` requires finite `min < max`.
