# Reorderable list

`ui/reorderlist` provides a priority-editing stack (`reorderlist.List`), finite
grouped ordering (`reorderlist.Groups`)
and caller-retained gesture/viewport state (`reorderlist.State`) for user-curated
sequences such as preferred model fallback chains, personal quick commands, or
pinned task priorities.

Under **Content & Collections → Reorderable List** (`#components/module/reorderable-list`),
seven concrete forms cover distinct product responsibilities:

| Form | Code | Purpose |
| --- | --- | --- |
| Priority stack | `ReorderList-01` | Spacious priority cards with leading 6-dot grip handles, optional icon chips, selectable title/detail copy, rolling two-digit ordinals (`01`..`05`), and host-policy validation (immediate adoption vs. declined spring-back) |
| Bounded actionable list | `ReorderList-02` | Scroll-bounded sequence (`MaxHeight`) with trailing shortcut tags, independent row controls (`toggle.Switch`, remove button), locked/disabled entries (`Item.Disabled`), and bounded edge auto-scroll during grip drag |
| Compact single line | `ReorderList-03` | 40-DIP single-line rows, 32-DIP grips, elided selectable names and independent switches |
| Grouped commands | `ReorderList-04` | Vertical groups with counts, empty receiving groups, membership and order committed together |
| Visibility groups | `ReorderList-05` | Two host-owned sections with an independent switch per row; switching appends the row to the other section, and dragging across a boundary performs the same membership transfer |
| Header drag | `ReorderList-06` | Start a drag on a title while switches and readings remain independent |
| Grid | `ReorderList-07` | Drag across rows of equal-sized tiles or move one slot with Alt and an arrow key |

Use `reorderlist.HandleHeader` for cards. The drag area shows the title by default.
Supply `Options.Header` to customize that area and keep actions in the body or the
actions slot. Bump the item revision when replacing a retained header renderer.

Give `reorderlist.Grid` a bounded height. Each `GridItem` needs a stable unique ID
and a label. `GridOptions.MinWidth` sets the minimum tile width in DIP (default `156`),
and the native grid fits as many columns as that width allows.
Keep custom cells presentational. Pass `SelectedID` to retain keyboard selection,
`OnActivate` for click, Enter or Space, and `OnReorder` to apply the final indices with
`MoveSlice`. A changed ID sequence cancels a pending drop.

Use [information lists](list.md) for compact inspection rows. For order editing,
`reorderlist.List` separates grip gestures from selectable prose and row
controls. In the default `HandleGripOnly` mode, body text remains selectable
when `OnSelect == nil` and touch and wheel scrolling stay available.
`HandleRow` extends dragging to the non-action row surface. `Groups` supports
finite vertical groups with the same row and gesture behavior.

```go
package example

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type ModelEntry struct {
	ID     string
	Name   string
	Detail string
}

type PrioritySettings struct {
	List   reorderlist.State
	PinTop bool
	Models *ui.Signal[[]ModelEntry]
}

func NewPrioritySettings(models []ModelEntry) *PrioritySettings {
	return &PrioritySettings{Models: ui.NewSignalFunc(models, nil)}
}

func (p *PrioritySettings) View() {
	ui.Current().SetTheme(theme.Theme(false))
	items := func() []reorderlist.Item {
		models := p.Models.Get()
		rows := make([]reorderlist.Item, len(models))
		for i, m := range models {
			rows[i] = reorderlist.Item{
				ID:     m.ID,
				Title:  m.Name,
				Detail: m.Detail,
				Icon:   icons.Sparkles(),
			}
		}
		return rows
	}

	reorderlist.List(&p.List, items, reorderlist.Options{
		Label: prop.Str("Model routing priority"),
		OnReorder: func(mv reorderlist.Move) {
			if p.PinTop && (mv.From == 0 || mv.To == 0) {
				// Decline moves that change the first slot.
				return
			}
			p.Models.Set(reorderlist.MoveSlice(p.Models.Peek(), mv.From, mv.To))
		},
	})
}
```

Create one `PrioritySettings` per mounted list with `NewPrioritySettings`.
The example sets the window's light theme. Omit `SetTheme` when the host
already manages appearance. `PinTop` is a host policy checked only when a
move arrives. Set it to true to decline moves into or out of the first slot.
`Options.Accent` (`s.Color`) optionally overrides the active drag and selection
highlight color (zero uses the theme default), and `Options.HideNumbers: true`
omits the trailing two-digit 1-based ordinal readout.

## Stable IDs, host authority, and `OnReorder` lifecycle

- **Stable item identity (`Item.ID`)**:
  - Every `Item` must carry a nonempty, unique `ID` representing the underlying
    host object across reorders, copy edits, and locale switches.
  - Grip focus, ordinal history and row state follow `Item.ID`. Use the same
    nonzero `Item.Revision` to keep custom slots mounted across updates.
    Change it when replacing slot content. Keep editable values in host signals.
  - Pass a slice for fixed data or bind a function or signal returning the
    current slice. In the example, `NewPrioritySettings(models)` creates the
    signal once. Each accepted move publishes a new slice.
  - Fewer than two items, a nil `OnReorder` or invalid IDs make the grips
    inert. Use `Item.Disabled` to lock a single entry while leaving its
    actions independently available. Disabling the returned list element
    (via `.Disabled(...)`) disables the entire list, including its controls.
- **Local preview vs. host commit**:
  - During a pointer drag on a grip handle, `reorderlist.List` previews neighbor
    displacement locally without mutating caller data (`State.Dragging()`,
    `State.ActiveID()`, `State.TargetIndex()`).
  - A drop on a different slot or a keyboard move queues a reorder request.
    `Options.OnReorder(Move{ID, From, To})` fires once after layout confirms
    the list is visible and enabled and the move is still valid. In the callback,
    `reorderlist.MoveSlice(slice, mv.From, mv.To)` applies the move to a shallow
    copy of the host slice.
  - If the host publishes the new order inside the callback, displaced and dropped
    cards settle smoothly from their residual preview offsets into their new
    slots with zero visual jump, and the trailing ordinal badge rolls via
    `motion.NumericText` (holding the pre-move value while FLIP seeds the row's
    starting position so digits roll in sync with row movement).
  - If the host declines the move (leaving `items` unchanged), the previewed
    card and its neighbors spring back to the authoritative host order.
- **Cancellation, external mutation, and unmount safety**:
  - Pressing `Escape` during a grip press or drag, losing pointer capture,
    calling `State.Cancel()`, disabling the list or active item mid-drag, or
    unmounting `List` aborts the gesture immediately without calling `OnReorder`.
  - Before delivering a drop, `List` verifies that the host's
    `Item.ID` sequence still matches the snapshot captured at press start; if an
    external update inserted, removed, or reordered rows mid-drag, the list
    discards the stale gesture.

## Grip-only initiation, selectable text, and independent actions

- **4-DIP movement threshold and crisp 1:1 elevation**:
  - Only the leading grip handle (`40×40` DIP on standard widths, `36×36` DIP on
    narrow `< 440` DIP containers) captures pointer drag input. Crossing a
    `4`-DIP movement threshold lifts the card at crisp 1:1 geometry (without
    horizontal scale distortion or glyph re-rasterization), applying layered
    ambient/key shadows, dark-surface luminance elevation, and a quiet recessed
    landing cavity while tracking the exact pointer grab offset.
  - Clicking a grip handle without crossing the drag threshold neither emits
    `OnReorder` nor activates row controls.
- **Unimpeded prose and row slots**:
  - When `DragHandle == HandleGripOnly` and `OnSelect == nil`, `Title` and
    `Detail` use native `Selectable()` text so users can highlight and copy
    names or descriptions directly without starting a drag; enabling `HandleRow`
    or `OnSelect` disables text selection on `Title` and `Detail` so row
    clicks and drags never fight text highlighting. By default
    long text elides on a single line with a tooltip; `Options.Wrap: true`
    allows multi-line wrapping in narrow containers while neighbor displacement
    uses each row's measured height plus gap.
  - `Leading`, `Trailing`, and `Actions` build synchronously when their slots
    mount. Switches, icon buttons, and tags inside `Actions` or `Trailing`
    receive normal pointer and keyboard input independently of grip handles. On
    narrow containers (`< 440` DIP to enter, `> 468` DIP to exit), grip handles
    step down to `36×36` DIP and rows with `Trailing` or `Actions` automatically
    group those accessories cleanly on a compact secondary shelf beneath the
    primary title/ordinal line so copy stays legible on mobile and narrow panels.
  - Setting `Item.Disabled: true` renders a subtle lock glyph in that entry's
    grip slot and blocks pointer/keyboard movement on it while keeping its prose
    at full legible contrast and leaving `Actions` to manage their own enabled
    states.

## Keyboard reordering and accessibility

- Each enabled grip handle exposes a localized accessible name including the
  item title and 1-based position/total (`"Alpha, item 2 of 3"` in English),
  paired with movement shortcut hints via `Description`.
- When a grip handle has focus:
  - `ArrowUp` / `ArrowDown` (as well as `Alt+ArrowUp` / `Alt+ArrowDown`) emit
    `OnReorder` for one step toward the start or end of the list, skipping past
    disabled boundary no-ops cleanly.
  - `Home` and `End` request moving the focused item to index `0` or
    `len(items)-1`.
  - After the host updates slice order, keyboard focus stays on the moved
    item's grip. A live announcement reports the new position and total.
    To request focus explicitly, call `State.FocusHandle(id)`.
- For WebAssembly screen-reader boundaries, see the
  [Web accessibility limitation](../architecture/publish-web.md#web-accessibility-support).

## Surfaces, drag handles, selection, and `CanMove` validation

- **Container surfaces (`Options.Surface`)**:
  - `SurfaceCards` (default): wraps elevated individual row cards inside a subtle recessed tray with inter-row gaps.
  - `SurfaceInset`: groups rows inside a single rounded bordered container with crisp hairline dividers; only the actively pressed or lifted row elevates into a floating card. Ideal for embedded settings blocks and popovers without card-in-card nesting.
  - `SurfaceFlush`: removes the outer container border and background so rows drop directly inside an already-framed `settings.Section`, card, or drawer.
- **Drag handle modes (`Options.DragHandle`)**:
  - `HandleGripOnly` (default): restricts pointer drag initiation to the leading grip handle so `Title` and `Detail` stay freely selectable whenever `OnSelect` is `nil`.
  - `HandleRow`: extends pointer drag initiation across the row's non-action surface (grip, icon, and body) while keeping `Trailing` and `Actions` controls independent and clickable. `Title` and `Detail` disable text selection in this mode so pointer drags never fight text highlighting.
- **Row selection and custom body (`Options.SelectedID`, `Options.OnSelect`, `Item.Body`)**:
  - Supply `SelectedID` (`prop.Text`, passing a signal getter for live selection) and `OnSelect` when clicking a row's non-action body should select it for side-pane inspection or detail editing without interfering with drag gestures: on reorderable `HandleRow` rows, pointer travel of `>= 4` DIP suppresses tap selection (`OnSelect`), lifting the row requires at least `4` DIP of vertical displacement, and a reorder commits only when dropped on a valid new slot. Supplying `OnSelect` also disables native text selection on `Title` and `Detail` (mutually exclusive with `HandleGripOnly && OnSelect == nil` prose selection) so row clicks select cleanly instead of highlighting text.
  - Supply `Item.Body` to replace the default `Title`/`Detail` center stack with custom synchronous content while `Item.Title` continues to supply accessible handle labels and live move announcements.
- **Pre-drop policy validation (`Options.CanMove`, `GroupOptions.CanMove`)**:
  - When `CanMove` returns `false` for a candidate slot, pointer drags block landing (`State.TargetDisallowed() == true`, `CursorNotAllowed`, restrained forbidden header tint) and never commit on release; keyboard `Up`/`Down`/`Home`/`End` automatically skip disallowed slots to land on the next legal destination.
- **Host-driven reorder FLIP motion**:
  - When the host permutes the same stable `Item.ID` set programmatically while idle (for example, toggling a visibility switch in `ReorderList-05` or clicking Reverse), rows glide smoothly to their new slots via native `ui.LivePose` (snapping cleanly under `theme.WithReducedMotion` or system reduced motion).

## Bounded viewports, edge auto-scroll, and scale boundary

- Setting `Options.Height > 0` or `Options.MaxHeight > 0` wraps the stack in a
  native vertical scroll viewport with smooth Oklab top and bottom overflow
  fades (`State.Reveal(id)` scrolls a target item into view after layout
  without altering focus or order). For unbounded lists nested inside an
  enclosing scroll view, create `scroll := ui.NewScrollState()`. Use
  `ui.ScrollView().TrackScroll(scroll)` and pass the same state as
  `Options.Scroll` to link edge auto-scroll and `State.Reveal` to that viewport.
- Normal mouse-wheel and trackpad scrolling over card bodies works unimpeded.
- While `State.Dragging()` is active inside a bounded or linked scroll viewport,
  moving the pointer into the top or bottom `44`-DIP edge zone—or overshooting
  moderately past the top/bottom edge (up to `96` DIP vertically within a
  `48`-DIP horizontal margin)—scrolls smoothly within `[0, maxScroll]` at a
  `dt`-clamped velocity (`<= 420` DIP/s), and stops immediately when the pointer
  returns to the interior, wanders far away, reaches the scroll boundary, or
  ends/cancels the drag. Released pointer drags also carry clamped release
  velocity into the landing spring, and slot crossovers apply a
  small symmetric hysteresis deadband to prevent midpoint oscillation.
- **Performance and scale boundary**: `ui/reorderlist` renders all supplied items
  so neighbor cards can measure variable heights and animate continuous spring
  displacement. It is designed for short, user-curated priority lists (typically
  up to several dozen items) and does not virtualize unbounded multi-thousand-row
  datasets; use `ui/table` or `ui/list` when virtualized browsing is required.
- When `theme.WithReducedMotion` or the system reduced motion preference is active,
  slot swaps and drops snap accurately to exact geometry without spring travel,
  and all idle states settle to zero scheduled animation frames.

## Compact rows and finite groups

`Options.Compact` keeps a 40-DIP minimum row with a 32-DIP grip, a compact
borderless 15-DIP leading icon slot, hides Detail, and keeps accessories inline
even in a narrow parent. It ignores Wrap; title text remains selectable (under
`HandleGripOnly` when `OnSelect == nil`), elides and exposes the complete value through its tooltip.
Hosts should supply only a few small accessories (the gallery uses one switch or
compact selector); arbitrary wide custom slots cannot fit every parent width.

Pass a `[]reorderlist.Group` signal to `reorderlist.Groups` and set
`GroupOptions.List` to `reorderlist.Options{Compact: true}` for compact groups.
In `OnMove`, publish `groups.Set(reorderlist.ApplyGroupMove(groups.Peek(), move))`
to adopt the new membership and order. Group moves use `GroupOptions.CanMove`
and `GroupOptions.OnMove`. The nested list's `CanMove` and `OnReorder` are ignored.

Group IDs are unique and nonempty; item IDs are globally unique, nonempty and
contain no NUL (validated even inside collapsed groups). Invalid identities make
all grips inert. Headers show authoritative tabular counts, a crisp `icons.Ban`
marker when `RejectIncoming` is set, optional `Description`/`Icon`/`HeaderActions`,
and an optional `EmptyMessage` drop-zone placeholder when empty. Setting
`GroupOptions.OnToggleCollapse` makes headers interactive fold toggles whose
collapsed state remains host-owned; dragging an item onto a collapsed accepting
group header still previews dropping into that group. `GroupOptions.ShowNumbers`
enables per-group rolling two-digit ordinals (`01`..`99`), and `MoveToGroup`
provides a concise immutable helper for host-triggered transfers (such as
visibility switches appending with `toIndex: -1`).

Dragging past a group header previews membership as well as order, highlighting
the destination group header during cross-group moves and showing forbidden
feedback (`CursorNotAllowed` + blocked tint) over rejecting targets. The one
original row travels across the boundary while surrounding rows and headers
make room. Counts retain host values until adoption. No host slices are changed
by preview. A valid release emits one `GroupMove{ID, FromGroup, ToGroup, From, To}`;
`To` is the destination index **after** source removal. `ApplyGroupMove` returns
copied group and item slices and validates stale IDs, indices, disabled items
and `RejectIncoming`. `GroupOptions.CanMove` gates interactive move intents. Hosts applying moves directly must evaluate their own policy. Domain object pointers and callbacks remain shallow values.
The host can instead reject the intent by keeping its groups unchanged.

On a focused grip, Up/Down reorder one legal step at a time—crossing group
headers and automatically skipping `RejectIncoming` or `CanMove`-blocked groups.
Home/End move to the first or last legal receiving position. Empty and collapsed
accepting groups participate in this same path. Escape, Cancel, disabled
state, unmount and external ID/order/membership changes cancel without a move.
Receiver policy is checked again on release. For grouped use, State.TargetIndex
is an internal flattened slot (including headers); use GroupMove for host data.

All item rows share a parent and use the original item ID as their key.
A transfer preserves custom slot children only with an unchanged nonzero
`Item.Revision`. Zero rebuilds slots even with identical callbacks.
The grip retains focus after keyboard moves. Native input focus, selection and
child state can survive a transfer while the same keyed child remains mounted;
removing a row, changing its revision, unmounting, or switching windows
requires host-owned values and explicit focus restoration. The component does
not persist data or restore arbitrary OS popup/input-method state.

`Groups` shares the bounded viewport, cancellation and `ui.LivePose`
displacement of `List`. The original grip or row surface captures the drag. Native poses translate the mounted rows without rebuilding the view.
Reduced motion lands directly, and settled/hidden controls schedule no ongoing
drag loop. This is a finite sequence, not a virtualized board or tree editor.

## Visibility groups

`ReorderList-05` composes `reorderlist.Groups` with switches. One group
holds the models shown in a picker, and the other holds hidden models. Each row renders a host-owned `toggle.Switch` in
`Actions`. Treat group membership as authoritative and mirror it into the
switch value after every switch or drag transfer; apply one `ApplyGroupMove`
for both paths so the two affordances cannot drift apart.

A switch move appends to the target group; dragging can place the row
precisely, including across the section boundary. The switch is a host action:
it publishes the new groups without the grip drag's settle preview, while
grip moves retain the existing spring, keyboard and bounded-viewport behavior.
Empty sections keep their headers and counts, and both sections remain
reorderable. Use `Item.Disabled` to keep grip and keyboard movement inert for a
row; disable its switch in `Actions` separately when visibility membership must
also be locked.

## Public values and retained hidden panels

Use keyed literals for public configuration and data values, such as
`Options{Compact: true}` and `Item{ID: "a", Title: "Alpha"}`. `Item`, `Options`,
`Group`, and `GroupOptions` gain additive exported capabilities over time (for
example `Item.Body` and `Options.Surface`); positional literals must be updated
when fields are added. Group-only rendering and movement policy remain in
private renderer configuration, not in `Item` or `Options`. `SurfaceFlush` omits
opaque overflow fades so colored host panels bleed through cleanly, and lifted
rows on `SurfaceInset`/`SurfaceFlush` paint overlay strokes without altering
layout box width.

An item or group item with no legal destination (including when `CanMove`
rejects every target) exposes an inert grip. A single item can still move when
another accepting group exists, including an empty or collapsed group. Unnamed
items use their item position, excluding headers, in accessible labels and live
announcements. Pointer-drop announcements report the adopted host order.

`List` and `Groups` automatically cancel an active press, drag, or pending
move when a parent becomes hidden, invisible, or disabled, when the list
leaves the viewport, or when it unmounts. A canceled move emits neither
`OnReorder` nor `OnMove`. Call `State.Cancel()` to explicitly abandon a
gesture or pending move while the panel remains available.

Bind the host’s `panelVisible` boolean signal while keeping `listState` and the item source mounted.

```go
ui.Column().Hidden(func() bool { return !panelVisible.Get() }).Children(func() {
	reorderlist.List(&listState, items, options)
})
```

Removed items have their transient settle poses pruned alongside their grips
and position history, so reappearing IDs do not inherit a removed row's residual.

[Implementation](../../ui/reorderlist)
