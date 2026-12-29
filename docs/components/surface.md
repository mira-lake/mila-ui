# Overlays and local panels

Use the native MyGo v1.0.0-beta.17 primitives with Mila's theme. These are local
presentation parts, not application tasks or a save/cancel state machine.

| Need | Entry |
| --- | --- |
| Short, nonessential help | native Element.Tooltip; also give a meaningful Label |
| Interactive anchored content | surface.Popover / surface.PopoverWith (native ui.PopoverBase) |
| Content-sized modal, form or confirmation | surface.Dialog / surface.AlertDialog; see [Dialogs](dialog.md) |
| Fixed-height focused reading | surface.Surface with surface.Options |
| Side reading/editing | [Drawer](drawer.md) for animated panels; `surface.Surface` with `Drawer: true` for a fixed side panel |
| Independent disclosure | native ui.Collapsible/CollapsibleBase inside surface.InfoCard |
| Related independent sections with arrow navigation | native ui.Accordion/AccordionBase |
| Shared title and optional actions | surface.PanelHeader |
| Reusable summary with retained folding details | card.ExpandableCard; see [Expandable cards](expandable-card.md) |

Keep necessary instructions inline. Tooltip has no interactive content. Its
keyboard appearance is native and Escape dismisses the tip first. Do not add
redundant tooltips to overlay triggers or close controls that interrupt the
expected layer order. Panel header icon controls have accessible labels and
native focus rings; the title is a real button opening its full text in a
native popover, available without hover.

Example imports for this page:

```go
import (
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)
```

```go
size := ui.Current().Size()
surface.Surface(state.Open, surface.Options{
	Label: prop.Str("Notes"), Drawer: true, Expanded: state.Expanded.Get,
}, func() {
	ui.DynamicOn(func() bool { return size.Get().Width < 720 }, func(narrow bool) {
		surface.PanelHeader(surface.PanelHeaderOptions{
			Title:    prop.Str("Notes"),
			Narrow:   narrow,
			Expanded: state.Expanded.Get,
			OnExpand: func() { state.Expanded.Update(func(v bool) bool { return !v }) },
			OnClose:  func() { state.Open.Set(false) },
		})
	})
}, func() {
	input.StyleInput(ui.TextInput(state.Draft)).Label("Note")
}, func() {
	// Supply footer actions here. Closing leaves the draft intact.
}, state.Scroll)
```

Use `*ui.Signal[bool]` for `Open` and `Expanded` and `*ui.Signal[string]` for
`Draft`. Initialize `state.Scroll` once per panel with `ui.NewScrollState()`
and keep the returned pointer. Call `state.Open.Set(true)`
from the opening action.

`Surface` keeps the same `ui.DialogBase` mounted as the window resizes.
Drawers fill the viewport below 720 DIP; Expanded fills it at any width.
Ordinary dialogs keep a 12 DIP inset, up to 560×620. Wide drawers are 460 DIP. An OLED drawer uses a single boundary against
the exposed page. Full-window OLED drawers omit the outer frame.
The shared 44 DIP header uses 12 DIP horizontal insets, 14 DIP glyphs and
28/32 DIP desktop/narrow controls. Actions build before expand/restore and close;
nil callbacks omit their controls. Actions should use compact, labelled buttons.
The title shrinks before controls; keep optional status short. The header builds `Actions`
when it mounts. Bind changing values inside that slot.

The body scrolls independently with the caller’s `ScrollState`. The footer stays
outside that scroll. Wrap footer actions as needed and keep the footer short
enough for the viewport. Modal focus, backdrop/Escape dismissal
and focus return use native MyGo behavior.

## Popover

Popovers are nonmodal. Tab follows the anchor, and outside presses pass
through to the target. `surface.Popover` uses native anchor placement and
bounds its scroll body to the larger available side of the anchor. It reduces
vertical padding first when the window is short.

If an open popover loses its anchor or has no room for content, its panel
unmounts. Keep draft text outside the panel. If the panel or its attached
menu held focus and another control outside the anchor has focus when the
panel can return, the popover requests dismissal before rebuilding.
With focus on the anchor or nowhere, the panel reopens normally.

`surface.PopoverWith` accepts `PopoverOptions` for explicit placement
(`PlacementAuto`, `PlacementBelowStart`, `PlacementBelowEnd`, `PlacementAboveStart`,
`PlacementAboveEnd`), width resolution (`MatchAnchorWidth` > explicit `Width` >
`AutoWidth`, defaulting to 340 DIP), `MaxWidth`, `MaxHeight`, `Padding` (or
`NoPadding`), `NoScroll` (skips the outer `ui.ScrollView` wrapper), and `Gap`.
Upward placements (`PlacementAboveStart`, `PlacementAboveEnd`) anchor with a 4 DIP
bottom gap and budget height against the space above when at least 80 DIP is available there. Below placements use the same threshold below the anchor. Otherwise the larger side determines the budget. Open popovers track both viewport size
and live anchor bounds so growing or moving anchors remeasure and settle
without idle rebuilds.

`surface.StylePopover` applies the elevated floating surface
and perimeter to a custom PopoverBase. Light mode pairs contact and ambient
shadows with a softened border. Dark mode uses a top highlight and ambient
shadow. OLED uses the full theme border on a shadow-free black face. The
caller sizes the content and supplies a scroll body as needed.

`surface.Banner` (`BannerOptions`) renders inline status banners across
`BannerNeutral`, `BannerInfo`, `BannerWarning`, `BannerDanger`, and
`BannerSuccess` tones; set `Flush` to omit outer padding/radius, `HideIcon` to
suppress the leading tone icon, and `Wrap` to wrap message copy across lines.

## State and disclosure

Keep open signals, the current draft and scroll state on the window model
keyed to the original object. A mounted element remains valid until unmount.
Use `PopoverOptions.AnchorReader` if the anchor can be replaced. Closing only changes presentation. Submission,
confirmation, cancellation and simulated results must be explicitly supplied by
the caller. Clear descendant open state when a consumer intentionally discards
that local presentation. Do not start jobs from render callbacks.

InfoCard supplies only a shared surface; native Collapsible supplies disclosure
semantics, animation and system reduced-motion behavior. Give each card its own
open value and body data. Loading/error is content status, not expanded state.
Persist type preferences in the consumer if needed; this library does not
invent global expansion storage, auto-collapse policy or full tool cards.
The [expandable card guide](expandable-card.md) shows retained disclosure.

`surface.Card` provides the common panel face for its established roles.
`CardInfo` (also used by `InfoCard`) has 12 DIP padding and a border.
`CardMedia` has 16 DIP padding and a border. `CardRequest` and
`CardQuestion` have 20 DIP padding, with a border on `CardRequest`.
In OLED pure black (`theme.AppearanceBlack`), `CardInfo`, `CardMedia` and
`CardRequest` use a uniform quiet 1-DIP perimeter border (`theme.Tokens.OLEDFrameStyle`)
over `#000000` with zero shadow, while `CardQuestion` remains borderless.
Callers own content, identity and layout.

[Implementation](../../ui/surface)
