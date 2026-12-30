# Adaptive toolbars (`ui/toolbar`)

`Toolbar` arranges related commands, persistent toggles, immediate session switches, and dropdown submenus on a single horizontal row (`ui.RoleToolbar`) with one keyboard Tab stop and roving arrow focus. When available width is narrower than the full row, unpinned items fold deterministically from the trailing end into a trailing `More` (`⋮`) menu that appears only while at least one item overflows. The default English trigger label is `More actions`.

Use `ui/toolbar` for compact header strips, editor/panel action bars, and session control toolbars where wrapping onto a second line would break vertical rhythm. Keep [`button.ActionGroup`](button.md) when a short set of independent buttons should wrap across lines with separate Tab stops, and keep [`menubar.MenuBar`](menubar.md) for top-level application menu categories (`File`, `Edit`, `View`).

```go
package sessionbar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

type Host struct {
	Bar                               toolbar.State
	Overview, TerminalOpen, KeepAwake *ui.Signal[bool]
	PendingCount                      *ui.Signal[int]
	LastAction                        *ui.Signal[string]
}

func NewHost() *Host {
	return &Host{
		Overview:     ui.NewSignal(false),
		TerminalOpen: ui.NewSignal(false),
		KeepAwake:    ui.NewSignal(false),
		PendingCount: ui.NewSignal(0),
		LastAction:   ui.NewSignal(""),
	}
}

func (h *Host) groups() []toolbar.Group {
	reviewBadge := badge.Item{
		Count: h.PendingCount.Get(),
		Tone:  badge.Brand,
		Label: "Pending reviews",
	}
	return []toolbar.Group{
		{
			ID: "view",
			Items: []toolbar.Item{
				{
					ID:      "overview",
					Label:   "Overview",
					Icon:    icons.TableProperties(),
					Variant: toolbar.VariantSubtle,
					Checked: h.Overview,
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
					Checked: h.TerminalOpen,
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
					Checked:     h.KeepAwake,
					Switch:      true,
				},
			},
		},
	}
}

func (h *Host) View() {
	bar := toolbar.Toolbar(&h.Bar, h.groups, toolbar.Options{
		Label:    prop.Str("Session controls"),
		Size:     button.Small,
		Align:    toolbar.AlignEnd,
		OnAction: h.LastAction.Set,
	})
	bar.OnShortcut(ui.Ctrl, ui.KeySemicolon, func() {
		h.LastAction.Set("side-chat")
	})
}
```

## Public API and ownership

- `Toolbar[V ui.ListValue[Group]](state *State, groups V, o Options) ui.Element` builds the bar and coordinates inline submenu triggers with the trailing overflow menu so at most one popup is open per bar. Callers may pass `nil` for `state` when they do not need to inspect `state.IsMoreOpen()` or dismiss menus with `state.Dismiss()`.
- Mount `NewHost().View` once. Pass a slice for fixed groups or a signal or function for changing groups. Here `h.groups` reads `PendingCount` so a new count updates the badge and the space it needs. The toggle signals survive those updates.
- Every `Item` carries a caller-owned stable `ID` and human-readable `Label`. Even when an item renders as an icon-only button inline (`Icon != nil` and `ShowLabel == false`), `Label` names the native accessible node, supplies the hover tooltip, and renders as the visible row title when the item moves into `More`.
- **Leaf actions** share the same signal and callbacks inline and in `More`.
  Set `Checked` to a writable `*ui.Signal[bool]` for a toggle. Add `Switch: true`
  for an immediate switch. A read-only `ui.Reader[bool]` shows a disabled control
  that tracks its value. Each activation updates the writable signal, then calls
  `OnClick` and `Options.OnAction` when supplied. Anonymous items dispatch
  `OnAction("")`. Holding Enter on a stable leaf can repeat the action.
  Use `Busy` to block repeat submissions while work is pending. If the
  item loses focus or its `Checked` binding changes during a press, release
  the pointer or key and press again to activate the new target. Commands
  in an open `More` menu follow `Item.ID` across list, locale and badge changes.
- **Pinned commands** stay inline while unpinned items fold into `More`. If the
  pinned items and `More` still need more width, trailing pinned items fold too.
- **Parent commands** with nonempty `Children` (`[]menu.MenuGroup`) open a
  dropdown inline or a submenu in `More`, even when `Checked` is read-only.
  Set `Disabled` or `Busy` on the parent to block access. In `More` this also
  closes its submenu and prevents a pending child action from firing.

## Badges inline and in overflow

- Text category items may use `VariantFilter` with a native `Checked` toggle. Selection draws a short inset underline inside the standard hit target. A trailing `Badge` with a count or text appears as secondary tabular text, sits at the trailing edge in More, and joins the item's accessible name. A dot retains its badge appearance.

- `Item.IconBadge` overlays a compact (`badge.Small`) corner indicator onto the item's glyph (`badge.Box`) both inline and inside the overflow menu.
- `Item.Badge` renders a compact trailing pill (`Count`, `Max`, `Text`, `Presence`) inline and at the trailing edge of the overflow menu row. For icon-only items (`ShowLabel == false`) carrying a pure dot/presence `Badge`, inline rendering places the dot cleanly on the icon corner so the square button footprint stays compact, then expands to a full labeled row with trailing indicator inside `More`.
- Growing counts (`3` to `99+`) widen labeled inline buttons deterministically before partitioning, preventing clipping or overlap with neighboring controls.
- **Overflow trigger summarization (`OverflowSummary`)**:
  - `OverflowSummaryDot` (default) places a single semantic dot on the `More` button using the highest-severity tone/presence among hidden enabled items with visible badges. It never displays the count of hidden toolbar items and never adds unrelated notification counts together.
  - `OverflowSummaryNone` suppresses automatic summarization on `More` while keeping every individual badge inside the popup.
  - `Options.MoreBadge` lets the host supply an explicit override badge on `More` when custom domain semantics require one.

## Keyboard, focus recovery, and layout stability

- `FocusGroup(ui.Horizontal)` makes the closed bar a single Tab stop. `ArrowLeft`, `ArrowRight`, `Home`, and `End` move across enabled inline items and `More`, skipping `Disabled` and `Busy` items.
- `Escape` closes an open cascading submenu first, then closes `More` and returns focus to its trigger. Clicking outside closes popups without invoking an action. Switches (`Switch: true`) and items with `KeepOpen: true` stay open when toggled inside `More` so session preferences can be adjusted in place.
- When narrowing moves the currently focused inline item into `More` (or an item is removed/disabled), focus recovers automatically to `More` or the nearest surviving enabled inline item.
- With `Options.Width <= 0`, the toolbar fills its parent and measures its layout width before transforms. Changes to the parent alone can repartition the commands. In a horizontal `ui.Row` with siblings, put the toolbar in a slot styled with `s.Grow(1)` and `s.MinWidth(0)`. For a fixed budget set a positive `Width`, or wrap in `ui.DynamicOn` for a changing explicit budget.
- `Chrome: true` adds a padded, bordered frame. The toolbar subtracts the insets once when computing the available width. If a positive budget cannot fit the frame, it drops padding and border and uses the full budget. Fractional fit thresholds are preserved. A settled toolbar requests no further frames.

## Reuse boundary with `Tabs`

Toolbar menus use `menu.StyleMenuPanel` and `menu.StyleMenuItem` for the
popup and rows, with `badge.Box` and `badge.Badge` for individual
indicators. These primitives can also serve other command menus.

Toolbars group commands and independent toggles. Their overflow menu preserves
item identity, badges and optional pinned priority. Use [Tabs](tabs.md) to
select one content panel. Tabs manage active-tab visibility, close and add
controls, horizontal drag and keyboard reordering, and the lifetime of hidden
panels. The tab strip can scroll or compress and can offer a search popover.
Toolbar commands leave panel ownership with the host.

## Discovery

Four gallery forms under **Actions & Navigation → Toolbar** (`#components/module/toolbar`) cover the family:

- `Toolbar-01` — Adaptive Action Toolbar: grouped icon and labeled actions with disabled and danger states across wide, medium, and tight widths.
- `Toolbar-02` — Compact Session Toolbar: compact icon strip with subtle view toggle, active accent terminal toggle, shortcut-annotated overflow action, and two-line descriptive session switch.
- `Toolbar-03` — Badged Overflow Toolbar: live count (`3` / `99+` / `0`), text (`NEW`), unread dot, and endpoint presence badges preserved across inline layout and overflow menu rows.
- `Toolbar-04` — Pinned Submenu Toolbar: `Pinned` primary action retained inline ahead of secondary actions and dropdown menus that cascade inside `More`.

Pinned labeled icons first retain their full label, then hide the inline label when only the compact icon fits beside `More`, and finally overflow if the icon cannot fit. The compact action keeps its accessible `Label` and automatic tooltip. With `Options.Width > 0`, `Chrome: true` and `AlignStart` apply `s.MaxWidth(o.Width)` so the framed container wraps its visible content within that budget. Other combinations (including `AlignEnd`) apply `s.Width(o.Width)` to retain the full positioning width. Child menus measure their content by default; positive `MenuWidth` overrides that measurement.

See [Selection Toolbar](selection-toolbar.md) for batch actions on the current selection; Toolbar organizes persistent commands and overflow.

[Implementation](../../ui/toolbar)
