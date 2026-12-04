# Adaptive toolbars (`ui/toolbar`)

`Toolbar` arranges related commands, persistent toggles, immediate session switches, and dropdown submenus on a single horizontal row (`ui.RoleToolbar`) with one keyboard Tab stop and roving arrow focus. When available width is narrower than the full row, unpinned items fold deterministically from the trailing end into a trailing `More` (`⋮`) menu that appears only while at least one item overflows.

Use `ui/toolbar` for compact header strips, editor/panel action bars, and session control toolbars where wrapping onto a second line would break vertical rhythm. Keep [`button.ActionGroup`](button.md) when a short set of independent buttons should wrap across lines with separate Tab stops, and keep [`menubar.MenuBar`](menubar.md) for top-level application menu categories (`File`, `Edit`, `View`).

```go
package sessionbar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

type Host struct {
	Bar          toolbar.State
	Overview     bool
	TerminalOpen bool
	KeepAwake    bool
	PendingCount int
	LastAction   string
}

func (h *Host) View(c *ui.Context) {
	reviewBadge := badge.Options{
		Count: h.PendingCount,
		Tone:  badge.BadgeBrand,
		Label: "Pending reviews",
	}
	groups := []toolbar.Group{
		{
			ID: "view",
			Items: []toolbar.Item{
				{
					ID:      "overview",
					Label:   "Overview",
					Icon:    icons.TableProperties(),
					Variant: toolbar.VariantSubtle,
					Checked: &h.Overview,
				},
			},
		},
		{
			ID: "tools",
			Items: []toolbar.Item{
				{
					ID:      "terminal",
					Label:   "Terminal",
					Icon:    icons.Terminal(),
					Checked: &h.TerminalOpen,
				},
				{
					ID:        "reviews",
					Label:     "Reviews",
					Icon:      icons.MessageSquare(),
					ShowLabel: true,
					Badge:     &reviewBadge,
				},
				{
					ID:       "side-chat",
					Label:    "Side chat",
					Icon:     icons.MessageSquare(),
					Shortcut: &menu.MenuShortcut{Hint: "Ctrl+;", Modifiers: ui.Ctrl, Key: ui.KeySemicolon},
				},
			},
		},
		{
			ID: "session",
			Items: []toolbar.Item{
				{
					ID:          "keep-awake",
					Label:       "Keep computer awake",
					Description: "Only for this session",
					Checked:     &h.KeepAwake,
					Switch:      true,
				},
			},
		},
	}

	c.Key("session-toolbar")
	toolbar.Toolbar(c, &h.Bar, groups, toolbar.Options{
		Label:    "Session controls",
		Size:     button.Small,
		Align:    toolbar.AlignEnd,
		OnAction: func(id string) { h.LastAction = id },
	})
}
```

## Public API and ownership

- `Toolbar(c *ui.Context, state *State, groups []Group, o Options) ui.Element` builds the bar and coordinates inline submenu triggers with the trailing overflow menu so at most one popup is open per bar. Callers may pass `nil` for `state` when external `MoreOpen` inspection or programmatic `state.Close()` is not needed.
- Every `Item` carries a caller-owned stable `ID` and human-readable `Label`. Even when an item renders as an icon-only button inline (`Icon != nil` and `ShowLabel == false`), `Label` names the native accessible node, supplies the hover tooltip, and renders as the visible row title when the item moves into `More`.
- **Shared original state and single activation**: Inline buttons, persistent toggles (`Checked != nil`), and immediate switches (`Checked != nil && Switch == true`) bind directly to the same caller-owned `bool` pointer and `OnClick` / `Options.OnAction` callbacks as their overflow menu counterparts. Clicking or pressing `Enter`/`Space` inline or in the overflow menu mutates `*Checked` once and invokes callbacks once. Dynamic item insertion, removal, locale switching, or badge updates while `More` is open dispatch by `Item.ID`, never by slice index.
- **Pinned priority and cascading submenus**: Setting `Item.Pinned = true` keeps primary commands inline while earlier unpinned items fold into `More`. Only when available width cannot fit even the pinned items plus `More` do trailing pinned items fold so the bar never clips or wraps. Items with non-empty `Children` (`[]menu.MenuGroup`) open as dropdown menus inline and automatically convert into cascading submenus inside `More`.

## Badges inline and in overflow

- Text category items may use `VariantFilter` with a native `Checked` toggle. Selection draws a short inset underline inside the standard hit target. A trailing `Badge` with a count or text appears as secondary tabular text, sits at the trailing edge in More, and joins the item's accessible name. A dot retains its badge appearance.

- `Item.IconBadge` overlays a compact (`BadgeSmall`) corner indicator onto the item's glyph (`badge.BadgeBox`) both inline and inside the overflow menu.
- `Item.Badge` renders a compact trailing pill (`Count`, `Max`, `Text`, `Presence`) inline and at the trailing edge of the overflow menu row. For icon-only items (`ShowLabel == false`) carrying a pure dot/presence `Badge`, inline rendering places the dot cleanly on the icon corner so the square button footprint stays compact, then expands to a full labeled row with trailing indicator inside `More`.
- Growing counts (`3` to `99+`) widen labeled inline buttons deterministically before partitioning, preventing clipping or overlap with neighboring controls.
- **Overflow trigger summarization (`OverflowSummary`)**:
  - `OverflowSummaryDot` (default) places a single semantic dot on the `More` button using the highest-severity tone/presence among hidden enabled items with visible badges. It never displays the count of hidden toolbar items and never adds unrelated notification counts together.
  - `OverflowSummaryNone` suppresses automatic summarization on `More` while keeping every individual badge inside the popup.
  - `Options.MoreBadge` lets the host supply an explicit override badge on `More` when custom domain semantics require one.

## Keyboard, focus recovery, and layout stability

- `FocusGroup(ui.Horizontal)` makes the closed bar a single Tab stop. `ArrowLeft`, `ArrowRight`, `Home`, and `End` move across enabled inline items and `More`, skipping `Disabled` and `Busy` items.
- `Escape` closes an open cascading submenu first, then closes `More` and returns focus to its trigger. Clicking outside closes popups without invoking an action. Switches (`Switch: true`) and items with `KeepOpen: true` stay open when toggled inside `More` so session preferences can be adjusted in place.
- When narrowing moves the currently focused inline item into `More` (or an item is removed/disabled), focus recovers automatically to `More` (or the nearest surviving enabled inline item) rather than dropping out of the bar.
- Width partitioning uses exact text and control geometry with guarded window-resize settling (`0` idle frames and no threshold oscillation).
- When `Options.Width <= 0`, `Toolbar` calls `FillWidth()` on its root `ui.Row`. Inside a horizontal `ui.Row` alongside sibling controls, wrap or chain `.Grow(1).MinWidth(0)` on the toolbar slot so it takes only remaining space instead of pushing siblings out, or place the toolbar inside a fixed-width container with a positive `Options.Width`.
- With `Options.Width <= 0`, enhanced builds also observe the final committed Toolbar width after parent-only layout changes, requesting a correcting build only when it differs from the budget used for partitioning. `Chrome: true` draws a padded, bordered frame (`tok.Surface.Base` and `tok.Border.Subtle`) whose insets are subtracted once (unless a positive width budget is too narrow to fit the chrome insets, in which case padding and border are dropped and the full budget is used); fractional fit thresholds are preserved.
- Official MyGo v0.10.0 has no committed-layout callback. Window resizing still settles automatically, but when a parent panel changes width independently of the window, the host must pass its current DIP budget as positive `Options.Width`. Default width on that path can retain the previous partition until another host event.
- Ordinary `go get` keeps the official dependency without implicit patches. Automatic parent-width observation requires the existing explicit [enhanced build workflow](../architecture/sdk-enhancements.md); the application distributor builds it, with no SDK installation required for end users.

## Reuse boundary with `Tabs`

File and view tab strips (`ui/tabs`) and action toolbars (`ui/toolbar`) both benefit from folding overflowed items into a trailing menu, but they have distinct primary contracts and must not be forced into a single generic widget:

- **Capabilities reusable by future `Tabs` overflow**:
  - `ui/menu` popup styling (`menu.StyleMenuPanel`, `menu.StyleMenuItem`), `AttachEdgeMargin` viewport clamping, and trailing `AnchorBottomEnd` attachment.
  - Individual row badge rendering (`badge.BadgeBox` / `badge.Badge`) plus the `OverflowSummaryDot` rule so hidden dirty/attention tabs surface a semantic dot on the overflow trigger without confusing hidden-tab counts with unread notifications.
  - Measured-width partitioning and conditional convergence without idle frame loops, subject to the SDK support boundary above.
- **Semantics that must remain specific to `Tabs`**:
  - **Active-tab visibility**: `RoleTabList` owns a single active `SelectedID` whose tab should remain visible inline (swapping into the visible strip when chosen from the overflow menu), whereas `RoleToolbar` has stateless commands, independent toggles, and explicit `Pinned` items.
  - **Per-tab close and reorder gestures**: Tabs embed secondary close buttons (`Delete` / `OnClose`), optional `+` creation buttons, and horizontal drag / `Alt+Shift+Left/Right` reordering (`OnReorder`), which require tab-specific hit regions and drag lifecycles.
  - **Mounted panel retention**: `ui/tabs` coordinates local content switching while keeping hidden editor/scroll state alive; `ui/toolbar` emits command and toggle intents without owning content panels.

## Discovery

Four gallery forms under **Actions & Navigation → Toolbar** (`#components/module/toolbar`) cover the family:

- `Toolbar-01` (`toolbar-basic`) — Adaptive Action Toolbar: grouped icon and labeled actions with disabled and danger states across wide, medium, and tight widths.
- `Toolbar-02` (`toolbar-session-strip`) — Compact Session and Switch Toolbar: compact icon strip with subtle view toggle, active accent terminal toggle, shortcut-annotated overflow action, and two-line descriptive session switch.
- `Toolbar-03` (`toolbar-badges`) — Badged Overflow Toolbar: live count (`3` / `99+` / `0`), text (`NEW`), unread dot, and endpoint presence badges preserved across inline layout and overflow menu rows.
- `Toolbar-04` (`toolbar-pinned`) — Pinned Primary and Submenu Toolbar: `Pinned` primary action retained inline ahead of secondary actions and dropdown menus that cascade inside `More`.

Pinned labeled icons first retain their full label, then hide the inline label when only the compact icon fits beside `More`, and finally overflow if the icon cannot fit. The compact action keeps its accessible `Label` and automatic tooltip. With `Options.Width > 0`, `Chrome: true` and `AlignStart` apply `MaxWidth(o.Width)` so the framed container wraps its visible content within that budget, whereas other combinations (including `AlignEnd`) apply `Width(o.Width)` to retain the full positioning width. Child menus measure their content by default; positive `MenuWidth` overrides that measurement.

See [Selection Toolbar](selection-toolbar.md) for batch actions on the current selection; Toolbar organizes persistent commands and overflow.

[Implementation](../../ui/toolbar)
