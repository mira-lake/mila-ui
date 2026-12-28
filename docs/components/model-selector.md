# Model selector

`github.com/mira-lake/mila-ui/x/modelpicker` combines session model choice,
reasoning effort, speed, and permissions. The host owns all selections.
Use `modelpicker.Options.HasChoices()` to hide empty controls. Set
`CompactTrigger: prop.True` for a fixed compact trigger or pass a live getter
such as `narrow.Get`. This affects only the popover trigger.

Mount `modelpicker.Picker(state, options)` for the popover or
`modelpicker.Panel(state, options, width)` for an inline panel.
Both require a non-nil `*modelpicker.State` and panic on a nil
owner. `Options.Placement` (`surface.Placement`) sets the preferred popover
placement for `Picker` (zero value defaults to `surface.PlacementAboveEnd`).
`Options.ShowPermissionInTrigger` shows the active permission badge inside the
collapsed trigger capsule (when false, only `PermissionToneWarning` or
`PermissionToneDanger` postures appear in the trigger). `Options.OnSearchInput`
(`func(*ui.TextInputElement)`) receives the mounted native search field (no-op
when `nil`). Call `state.Dismiss()` to close the picker and clear its search
query and highlight while keeping the state reusable. A nonpositive panel width selects the desktop default
of 564 DIP with providers or 520 DIP without them. The panel stacks its
columns at narrow widths.

1. **Provider rail**. The optional 44-DIP column starts with a Favorites
   shortcut. The scrollable provider buttons have tooltips and support
   two-character account badges such as `"EU"`. On narrow screens the
   column becomes a horizontally scrolling top bar.
2. **Search and model list**. The header shows the provider scope and
   model count. Click the search icon, press `/` or start typing to
   search across all providers. Use the arrow keys to move the highlight,
   Enter to select and Escape to close search. The list scrolls to the
   highlighted row. Each row shows the model icon and capacity, with the
   provider name added to distinguish duplicate names. A gold dot marks
   favorites. Supply `OnToggleFavorite` to let users toggle the star on
   hover or with the keyboard. When different providers share a model
   name, the trigger tooltip and accessible name include the selected
   model's source. The compact label stays unchanged.
3. **Level, speed and permissions**. The level slot uses the first
   available renderer in this order — `modelpicker.Model.RenderLevel`,
   `modelpicker.Options.RenderLevel`, then
   `modelpicker.BasicSlider`. Set `RenderLevel` to
   `modelpicker.ReasoningLevelRenderer()` for the capsule-style
   `modelpicker.ReasoningSlider` with Ultra highlighting and Fast or Ultrafast
   particles. Both sliders use a 24-DIP track, 36-DIP hit box, 6-DIP gap
   and 18-DIP label row. The slot reserves 60 DIP under a 24-DIP header
   even for the automatic-reasoning card, keeping permissions in place
   across model changes.

   The 24-DIP Fast and Ultrafast header buttons are mutually exclusive.
   Ultrafast uses `modelpicker.UltrafastIcon()`. An enabled Standard tier
   lets the user toggle off the active booster. Models with an empty tier
   list can offer a binary Fast switch through `SupportsFast`.
   On desktop, up to three permission modes use a single
   `segmented.Segmented` row. Four or more modes, or narrow layouts,
   use a two-column `ui.RadioGroup` grid.

The host can control the browsed group with `ProviderID`. Selecting a
search result calls `OnModelChange` only. To reveal that model after search
closes, update `ProviderID` when accepting the selection. Keep
`modelpicker.ProviderFavorites` if the item is already in the open
Favorites list. `OnProviderChange` handles explicit rail choices.

The host owns `ModelID`, `Effort`, `Speed`, and `Fast`. `DefaultEffort` is an
optional hint for the host when initializing effort or adopting a different
model. A host can validate the hint against `SupportedEfforts` and choose its
own fallback if it is empty or unknown. The built-in sliders show a small dot
under the default label when both levels are valid and the selection differs
from the default. Changing the default leaves the selection intact.
Pass `modelpicker.Options.Effort`
(`prop.Text`: `prop.Str(...)` for a fixed value or a `func() string` getter for
a live selection). An empty or unknown effort leaves the slider unselected. An
empty effort catalog shows the automatic-reasoning card. For a persistent
custom control, `RenderLevel` (`modelpicker.LevelRenderer`, i.e.,
`func(ui.Reader[*modelpicker.LevelContext])`) receives a live reader over the
current `modelpicker.LevelContext` and stays mounted across effort, speed, and
fast updates.

For a model with a non-empty `SupportedSpeeds` list, the picker and panel use
the first applicable choice in this order:

1. The enabled tier named by `modelpicker.Options.Speed`.
2. The first enabled Fast tier if `Fast` is true.
3. The enabled tier named by `modelpicker.Model.DefaultSpeed`.
4. The first enabled tier in catalog order.

Empty, unknown, and disabled IDs cannot select a tier. If no tier is enabled,
the trigger has no speed icon or accessible speed suffix, and custom level
renderers receive Standard visuals, an empty `SpeedID`, and
`HasActiveSpeed == false`. Disabled booster pills remain unchecked and
unavailable. A resolved Standard tier also uses neutral visuals, with
`HasActiveSpeed == true` and its ID available to the level renderer. An empty
tier list uses the binary `SupportsFast` and `Fast` contract.

`DefaultSpeed` supplies a display fallback, and a host may also adopt a valid
default into its own state. Rendering and fallback selection leave host values
and callbacks untouched. A user action on a tier pill sends `OnSpeedChange`
with the requested tier ID and `OnFastChange` with its boosted state when
provided. The binary switch sends only `OnFastChange`. The host can adopt or
decline those requests.

For a standalone picker or panel, pass live getters directly on
`modelpicker.Options` (`Providers`, `Models`, `Permissions`, `ProviderID`,
`ModelID`, `Effort`, `Speed`, `Fast`, `PermissionID`). Wrap in `ui.DynamicOn`
to switch between non-nil `*modelpicker.State` owners. Update exported
`modelpicker.State` fields either by calling `SetOpen` / `SetQuery` directly, or
by mutating `Open`, `Query`, or `ActiveProvider` directly and calling
`Refresh()` (never assign a field first and then call its setter, which
early-returns on equality).

```go
package modelpickerexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

type Model struct {
	Exec       modelpicker.State
	ProviderID *ui.Signal[string]
	ModelID    *ui.Signal[string]
	Effort     *ui.Signal[string]
	Speed      *ui.Signal[string]
	PermID     *ui.Signal[string]
}

func NewModel() *Model {
	return &Model{
		ProviderID: ui.NewSignal("local"),
		ModelID:    ui.NewSignal("general"),
		Effort:     ui.NewSignal("medium"),
		Speed:      ui.NewSignal("standard"),
		PermID:     ui.NewSignal("ask"),
	}
}

func (m *Model) View() {
	providers := []modelpicker.Provider{
		{ID: "local", Label: "Local", Icon: icons.Laptop()},
		{ID: "remote", Label: "Remote", Icon: icons.Server()},
		{ID: "cloud", Label: "Cloud", Badge: "EU", Icon: icons.Cloud()},
	}
	models := []modelpicker.Model{
		{
			ID:          "general",
			Label:       "General",
			ProviderID:  "local",
			Provider:    "Local",
			Meta:        "1M ctx",
			Icon:        icons.Laptop(),
			Favorite:    true,
			RenderLevel: modelpicker.ReasoningLevelRenderer(),
			SupportedSpeeds: []modelpicker.SpeedMode{
				{ID: "standard", Label: "Standard", Speed: modelpicker.SpeedStandard},
				{ID: "fast", Label: "Fast", Icon: icons.Zap(), Speed: modelpicker.SpeedFast},
				{ID: "ultrafast", Label: "Ultrafast", Icon: modelpicker.UltrafastIcon(), Speed: modelpicker.SpeedUltrafast},
			},
			SupportedEfforts: []modelpicker.Level{
				{ID: "low", Label: "low"},
				{ID: "medium", Label: "medium", ShortLabel: "med"},
				{ID: "high", Label: "high"},
				{ID: "xhigh", Label: "xhigh"},
				{ID: "max", Label: "max"},
				{ID: "ultra", Label: "ultra", Ultra: true},
			},
		},
	}
	perms := []modelpicker.Permission{
		{ID: "read-only", Label: "Read-only", Icon: icons.Eye(), Tone: modelpicker.PermissionToneMuted},
		{ID: "ask", Label: "Ask before edits", ShortLabel: "Ask", Icon: icons.Shield()},
		{ID: "auto-review", Label: "Auto Review", Icon: icons.ShieldCheck()},
		{ID: "full-access", Label: "Full Access", ShortLabel: "Full", Icon: icons.ShieldAlert(), Tone: modelpicker.PermissionToneWarning},
	}
	modelpicker.Picker(&m.Exec, modelpicker.Options{
		Providers:          func() []modelpicker.Provider { return providers },
		ProviderID:         m.ProviderID.Get,
		OnProviderChange:   m.ProviderID.Set,
		Models:             func() []modelpicker.Model { return models },
		ModelID:            m.ModelID.Get,
		OnModelChange:      m.ModelID.Set,
		Effort:             m.Effort.Get,
		OnEffortChange:     m.Effort.Set,
		Speed:              m.Speed.Get,
		OnSpeedChange:      m.Speed.Set,
		Permissions:        func() []modelpicker.Permission { return perms },
		PermissionID:       m.PermID.Get,
		OnPermissionChange: m.PermID.Set,
	}).Key("session-execution")
}
```

The following bar examples use `github.com/mira-lake/mila-ui/ui/prop`
and a host callback `reportEffort` of type `func(string)`.

## Unified reasoning bar height contract

All reasoning bars in `x/modelpicker` (`modelpicker.BasicSlider`, `modelpicker.ReasoningSlider`,
and any future model-family or custom `modelpicker.Panel` `RenderLevel`) MUST share
the exact same vertical geometry exported from `x/modelpicker` so switching models
in `ModelPicker-01` never causes a vertical layout jump:

- `modelpicker.BarTrackHeight` = **`24 DIP`** (visual bar / track height)
- `modelpicker.BarControlHeight` = **`36 DIP`** (interactive slider hit box, matching the 36 DIP desktop slider row and giving protruding thumbs/focus rings breathing room)
- `modelpicker.BarGap` = **`6 DIP`** (vertical gap between the hit box and the label/readout row)
- `modelpicker.BarLabelHeight` = **`18 DIP`** (stop labels or compact single-line readout below the track)
- `modelpicker.BarTotalHeight` = **`60 DIP`** (`36 + 6 + 18`; also matched by `modelpicker.Panel`'s automatic-reasoning fallback card, below a fixed `24 DIP` header row)

Both built-in reasoning sliders accept an optional `DefaultID` (`prop.Text`).
A small dot appears below the default label when the selected and default IDs
are valid and different. It disappears in the compact readout. Updating
`DefaultID` preserves the selection and leaves `OnChange` untouched.

## Basic reasoning bar

`modelpicker.BasicSlider` selects one discrete reasoning effort stop from an
ordered `[]modelpicker.Level` slice using neutral theme tokens: a 24 DIP rounded
track inside a 36 DIP hit target (total height 60 DIP, matching
`modelpicker.ReasoningSlider`), a flush tonal progress fill, subtle dot stop ticks, and a
narrow vertical pill handle (4×15 DIP resting, 4×19 DIP while dragging). When
maxed out at the final stop of a multi-stop scale, a neutral monochrome
PixelButton-01-style 3×3 pixel field launches an accelerating entry surge and
sustains an accelerating chevron pixel stream toward the handle (with
phosphorescent trails and subtle pointer wake), fading back to zero idle frames
below max and freezing to a static snapshot under `ReduceMotion`, `Disabled`,
or inactive/hidden windows. Dragging tracks the pointer continuously and snaps
to the nearest stop on release (or jumps immediately when `ReduceMotion` is
enabled); clicks, keyboard arrows, `Home`/`End`, and RTL mirroring share the
same stops. Stop labels below the track automatically switch to a single-line
compact readout (`<active label>` + `i/n`) when the available width, stop
count, or label lengths would otherwise crowd or overlap.

```go
effort := ui.NewSignal("high")
modelpicker.BasicSlider(effort, []modelpicker.Level{
	{ID: "low", Label: "Low"},
	{ID: "medium", Label: "Medium"},
	{ID: "high", Label: "High"},
	{ID: "xhigh", Label: "Extra High", ShortLabel: "xhigh"},
}, modelpicker.BasicSliderOptions{
	Label:    prop.Str("Reasoning effort"),
	OnChange: reportEffort,
})
```

Both reasoning controls write the selected ID to `effort` before calling
`reportEffort`. The callback can use the supplied ID directly.

`ModelPicker-02` (`model-selector-basic-reasoning`, page 783) in **AI
Conversation → Model Selector** demonstrates the universal neutral reasoning bar
across 3-, 4-, 5-long-label, and 7-stop presets, narrow 220 DIP layouts, and
reduced motion. `modelpicker.Panel` uses `modelpicker.BasicSlider`
as its default reasoning control whenever neither `modelpicker.Model.RenderLevel`
nor `modelpicker.Options.RenderLevel` is supplied.

## Reasoning effort capsule slider

`modelpicker.ReasoningSlider` selects one discrete reasoning effort stop from an ordered
`[]modelpicker.Level` slice on a 24 DIP capsule track inside a 36 DIP hit target.
Normal stops fill in semantic accent blue (`tok.Accent.Blue.Fill`), while stops marked `Ultra: true`
shift to a blue-violet gradient with ambient glow pools and 14 fine particles.
Set `Speed` (`modelpicker.SpeedStandard`, `modelpicker.SpeedFast`, or
`modelpicker.SpeedUltrafast`) to control particle velocity and
tint independently of the chosen effort level: `modelpicker.SpeedFast` streams
14 particles right-to-left, and `modelpicker.SpeedUltrafast` shifts the track into
a luminous electric-cyan gradient (or cyan-to-violet plasma on `Ultra` stops)
with `1.85×` warp-velocity particles and comet tails. Endpoint ticks and the
white circular thumb share a 16 DIP horizontal inset so endpoints stay flush
inside the capsule without clipping, and continuous animation frames pause
automatically when `Speed == modelpicker.SpeedStandard` and no `Ultra` stop is
active (or when `ReduceMotion` is enabled).

```go
effort := ui.NewSignal("high")
modelpicker.ReasoningSlider(effort, []modelpicker.Level{
	{ID: "low", Label: "Low"},
	{ID: "medium", Label: "Medium"},
	{ID: "high", Label: "High"},
	{ID: "xhigh", Label: "Extra High", ShortLabel: "Max", Ultra: true},
}, modelpicker.ReasoningSliderOptions{
	Label:    prop.Str("Reasoning effort"),
	Speed:    func() modelpicker.Speed { return modelpicker.SpeedUltrafast },
	OnChange: reportEffort,
})
```

The standalone workbench on page 748 in **AI Conversation → Model Selector**
shows four visual states and mutually exclusive Fast and Ultrafast toggles.
To use the capsule in `modelpicker.Panel`, set `modelpicker.Model.RenderLevel` to
`modelpicker.ReasoningLevelRenderer()`.

[Implementation](../../x/modelpicker)
