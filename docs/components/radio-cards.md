# Radio cards

Use `RadioCards` for a small set of exclusive choices that benefit from a
larger hit area, descriptions, icons, metadata or visual previews. Use ordinary
radios for simple text, segments for compact instant view modes and Select for
long lists. Multi-select cards require checkbox semantics and are not this API.

Use these imports for the window view examples.

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/theme"
)
```

```go
selected := ui.NewSignal("local")
radiocard.RadioCards(selected, []radiocard.Option{
	{ID: "local", Label: "Local", Description: "On this device", Meta: "Free"},
	{ID: "shared", Label: "Shared", Description: "For a small team", Meta: "Recommended"},
	{ID: "dedicated", Label: "Dedicated", DisabledReason: "Unavailable in this region"},
}, radiocard.Options{
	Label:    prop.Str("Workspace plan"),
	OnChange: func(id string) { host.PlanChanged(id) },
})
```

Use a writable `*ui.Signal[T]` for selection with a string or named string
type for `T`. A read-only `ui.Reader[T]` displays the current choice without
allowing edits. The group makes a shallow copy of a static slice at mount.
For a live list, pass `func() []radiocard.Option` or a `*ui.Signal`, `*ui.Memo`
or `*ui.Async` that supplies `[]radiocard.Option`.
IDs must be unique and nonempty. Names may repeat. The host owns current availability and selection.
Unknown, removed and newly disabled IDs remain untouched. Empty selection stays
empty until an explicit choice. Reordering uses original IDs as native keys.

`Grid` is the default: a wrapping row, minimum preferred card basis
160 DIP, equal flexible cards per row, one column inside narrower parents.
`MinCardWidth` changes that basis. `List` stacks full-width rows,
placing metadata after the text. Long labels, descriptions and metadata wrap. Set `DescriptionSize` to a DIP size when the supporting copy needs a larger reading size; the default is the caption size.
Chaining `.Disabled(...)` on the returned group element disables the whole group; option `Disabled` or a nonempty
`DisabledReason` blocks that option. Essential reasons remain visibly readable.
The group uses the actual parent's available width, not the window width.
Selection carries more emphasis than hover. Disabled selected cards retain a
neutral border and filled dot, preserving the chosen value without an active
accent. Metadata uses secondary caption text and aligns at the bottom of grid
cards; a lock marks an unavailable option's reason.

`Icon` is optional and uses the shared SVG vocabulary. `Preview(id)` builds
noninteractive caller-owned content above each card's label. Do not put buttons,
links, inputs or other focusable controls inside a radio card. Bind changing preview content to signals. `OnChange` receives the
original ID after native input, only for a changed selection; render and
repeated clicks on the selected item do not emit it.

The group exposes native radio roles, group naming and checked and disabled
states. Tab enters the selected/first enabled option; arrows
wrap and select while skipping disabled options, Home/End select first/last,
Space selects. Focus has a distinct native ring; a filled dot and selected border
avoid relying on color alone. A single decorative ring uses native shared-element
`Transition.Match` to move and resize between selected cards with a 320 ms spring;
rapid changes continue from the current position. The dot scales
with the same spring. The decoration does not take pointer events or focus.
Window resizing snaps the ring to layout instead of replaying selection travel.
Reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or the system reduced-motion preference) shows the target
immediately. Each mounted group owns its own native match identity, even when
multiple groups bind the same value. Motion settles at rest, with no external
timer or persistent frame loop.
In the pure-black appearance both selected and unselected cards have a black
interior. Selection moves the neutral perimeter and fills the radio dot. The Web SDK draws to a canvas. See [Web accessibility support](../architecture/publish-web.md#web-accessibility-support).

## Appearance composition

```go
mode := ui.NewSignal(host.Appearance.Options.Mode)
radiocard.AppearanceCards(mode, radiocard.AppearanceCardsOptions{
	Label: prop.Str("Appearance"), LightLabel: prop.Str("Light"), DarkLabel: prop.Str("Dark"), BlackLabel: prop.Str("Black"),
	OnChange: func(next theme.AppearanceMode) {
		opts := host.Appearance.Options
		opts.Mode = next
		host.AdoptAppearance(theme.NewAppearance(opts))
	},
})
```

`AppearanceCards` reuses RadioCards and the existing Appearance theme roles for
its miniature surfaces. The host supplies localized labels and the current
window’s `*theme.Appearance`. The cards update the bound mode and call
`OnChange`. Copy the current options before changing the mode to preserve
settings such as high contrast. Scoped and system reduced motion also apply to this composition.
The gallery host adopts the new appearance for this window and shares the
mode signal with the
[appearance segments](segmented.md). Selecting a segment also updates the
cards. Selection lasts for that window.
A host that offers “System” must resolve it from
real system observations; this composition provides explicit Light/Dark/Black
modes only. Saving a preference and handling its receipt remain host concerns.

The six `RadioCards-01` through `RadioCards-06` forms live under **Selection & Date
→ Radio Cards**. `Options.Compact` switches to tighter 8-DIP spacing,
`10×12` card padding, single-line caption titles, and a centered 14-DIP radio
indicator. The upgraded `AppearanceCards-01` (`appearance.ThemePicker`) lives in
the separate [Appearance](appearance.md) module while `radiocard.AppearanceCards`
remains available for lightweight 3-mode radio groups. Each form has an
independently interactive preview and matching usage; module pages remain pure
style showcases.

[Implementation](../../ui/radiocard)
