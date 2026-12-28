package reorderlist

import (
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// GridItem describes one tile. ID must be unique, stable and nonempty.
// Label names the tile even when a custom cell draws its contents.
type GridItem struct {
	// ID identifies the tile across reorders.
	ID string
	// Label names the tile and its native list item.
	Label string
	// Detail is a secondary reading in the default tile.
	Detail string
	// Icon is an optional decorative glyph.
	Icon *ui.SVG
}

// GridOptions configures a responsive, single-selection grid.
type GridOptions struct {
	// Label names the collection for assistive technology.
	Label prop.Text
	// MinWidth sets the minimum tile width in DIP, default 156.
	MinWidth float32
	// Height sets the fixed tile height in DIP, default 72.
	Height float32
	// SelectedID retains the current keyboard target. Nil uses local selection.
	SelectedID *ui.Signal[string]
	// Content replaces the default icon and text. Keep it presentational so the
	// tile owns the pointer. Read changing host data through reactive bindings.
	Content func(GridItem)
	// OnActivate opens a tile on click, Enter or Space.
	OnActivate func(id string)
	// CanMove optionally vetoes a move during drag preview, keyboard
	// navigation, and final delivery. Keep it lightweight and side-effect free.
	CanMove func(Move) bool
	// OnReorder receives final indexes suitable for MoveSlice. Nil disables moves.
	OnReorder func(Move)
}

// Grid lays out equal-sized tiles in a bounded, virtualized viewport. Set a
// height or grow on the returned element. Drag across rows or press Alt with
// any arrow to move the chosen tile one slot in reading order. The host owns
// order and persistence. Changing the key sequence invalidates a pending drop.
// Under transformed clipped ancestors, drop-area bounds follow the
// untransformed clip rectangle reported by the UI framework.
func Grid[V ui.ListValue[GridItem]](items V, o GridOptions) ui.Element {
	return mountGrid(readers.SplitList[GridItem](items).Getter(), o)
}

func mountGrid(read func() []GridItem, o GridOptions) ui.Element {
	selected := o.SelectedID
	if selected == nil {
		selected = ui.NewSignal("")
	}
	if !(o.MinWidth > 0) || math.IsInf(float64(o.MinWidth), 0) {
		o.MinWidth = 156
	}
	if !(o.Height > 0) || math.IsInf(float64(o.Height), 0) {
		o.Height = 72
	}
	key := func(item GridItem) string { return item.ID }
	// Observe every order used for layout. A temporary reorder between the
	// press and drag threshold invalidates the gesture even when the original
	// order is restored before release. Reading changes do not.
	c := ui.Current()
	var previous []GridItem
	var positions map[string]int
	var drag *gridDragState
	source := readers.MemoFunc(func() []GridItem {
		items := slices.Clone(read())
		if !slices.EqualFunc(previous, items, func(a, b GridItem) bool { return a.ID == b.ID }) {
			positions = gridPositions(positions, items)
			if drag != nil {
				drag.onOrderChanged()
			}
		} else if drag != nil && drag.lifted {
			drag.syncFloatItem(items, positions)
		}
		previous = items
		return items
	}, nil)
	activate := func(id string) bool {
		source.Peek()
		if _, ok := positions[id]; !ok || o.OnActivate == nil {
			return false
		}
		selected.Set(id)
		o.OnActivate(id)
		return true
	}
	var dragging *ui.Signal[bool]
	gridItems := source.Get
	if o.OnReorder != nil {
		drag = newGridDragState(c, o, source.Peek, func() map[string]int {
			source.Peek()
			return positions
		})
		dragging = drag.draggingSig
		gridItems = drag.viewItems(source.Get)
	}
	grid := ui.GridView(gridItems, key, func(item GridItem, row ui.ListRow) {
		el := row.Element()
		if drag != nil {
			drag.registerCell(item, el)
		}
		if o.OnActivate != nil {
			el.OnClick(func() {
				if drag != nil && drag.consumeSuppressedClick(item.ID) {
					return
				}
				activate(item.ID)
			})
		}
		if o.Content != nil {
			o.Content(item)
		} else {
			defaultTile(item, row, dragging)
		}
	}).CellSize(o.MinWidth, o.Height).Select(selected).ItemLabel(func(item GridItem) string { return item.Label }).
		Style(s.Gap(theme.SpaceInline), s.MinWidth(0))
	if o.Label != nil {
		grid.Label(o.Label)
	}
	grid.OnKey(func(ev ui.KeyEvent) bool {
		if drag != nil && (drag.pressing || drag.lifted) {
			if ev.Mods == 0 && ev.Key == ui.KeyEscape {
				drag.cancel(true)
				return true
			}
			if (ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace)) ||
				(ev.Mods == ui.Alt && (ev.Key == ui.KeyUp || ev.Key == ui.KeyDown || ev.Key == ui.KeyLeft || ev.Key == ui.KeyRight)) {
				return true
			}
			return false
		}
		if drag != nil && !drag.checkAvailableSync() {
			return false
		}
		if ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
			if ev.Repeat {
				return true
			}
			return activate(selected.Peek())
		}
		if ev.Mods != ui.Alt || o.OnReorder == nil {
			return false
		}
		rtlNow := ui.Untrack(func() ui.Direction { return mount.Direction(c, grid.Element) }) == ui.RightToLeft
		step := 1
		switch ev.Key {
		case ui.KeyUp:
			step = -1
		case ui.KeyDown:
			step = 1
		case ui.KeyLeft:
			if !rtlNow {
				step = -1
			}
		case ui.KeyRight:
			if rtlNow {
				step = -1
			}
		default:
			return false
		}
		items := source.Peek()
		from, ok := positions[selected.Peek()]
		if !ok {
			return false
		}
		to := from + step
		if commitGridMove(items, from, to, o) && grid.Valid() {
			grid.ScrollTo(to, s.Center)
		}
		return true
	})
	if drag != nil {
		scroll := ui.NewScrollState()
		grid.Element.TrackScroll(scroll)
		tokens := paintutil.ObserveTheme(grid.Element)
		disabled := paintutil.EffectiveDisabled(grid.Element)
		disProbe := paintutil.DisabledProbe(grid.Element)
		drag.bindGrid(grid, scroll, tokens, disabled, disProbe)
		drag.mountOverlay()
	}
	return grid.Element
}

// An invalid source has no actionable positions. Reuse the index for
// ordinary reorders, but release a large index when the collection shrinks.
func gridPositions(index map[string]int, items []GridItem) map[string]int {
	if index == nil || len(index) > 2*len(items) {
		index = make(map[string]int, len(items))
	} else {
		clear(index)
	}
	for i, item := range items {
		if _, duplicate := index[item.ID]; duplicate || item.ID == "" {
			return nil
		}
		index[item.ID] = i
	}
	return index
}

func commitGridMove(items []GridItem, from, to int, o GridOptions) bool {
	if from < 0 || from >= len(items) || to < 0 || to >= len(items) || from == to {
		return false
	}
	m := Move{ID: items[from].ID, From: from, To: to}
	if o.CanMove != nil && !o.CanMove(m) {
		return false
	}
	o.OnReorder(m)
	return true
}

func defaultTile(item GridItem, row ui.ListRow, dragging *ui.Signal[bool]) {
	t := theme.TokensOf()
	body := ui.Row()
	if dragging != nil {
		// Suppress tile hover and tooltips while a grid drag is active.
		body.IgnoreInput(dragging.Get)
	}
	body.Style(s.Size(s.Fill), s.Align(s.Center), s.Padding(theme.SpaceControl), s.Gap(theme.SpaceControl),
		paintutil.ControlRadius(t), s.BorderWidth(theme.BorderWidthBase), s.Dynamic(func() s.Attr {
			if row.Selected() {
				return s.BorderColor(s.Transparent)
			}
			tok := t.Get()
			if dragging != nil && dragging.Get() {
				return s.BorderColor(tok.Border.Hairline)
			}
			return s.Of(s.BorderColor(tok.Border.Hairline), s.Hover(s.Background(tok.Surface.Hover)))
		})).Children(func() {
		if item.Icon != nil {
			ui.Icon(item.Icon).Style(s.Size(theme.IconDefault), s.NoShrink(true)).AccessHidden(true)
		}
		ui.Column().Style(s.MinWidth(0), s.Grow(1), s.Gap(theme.SpaceMicro)).Children(func() {
			ui.Text(item.Label).Style(s.SingleLine(true), s.FontWeight(s.Medium), paintutil.BodySize(t)).Tooltip(item.Label)
			if item.Detail != "" {
				ui.Text(item.Detail).Style(s.SingleLine(true), s.FontFeatures("tnum"), paintutil.CaptionSize(t), s.Dynamic(func() s.Attr {
					if row.Selected() {
						return s.Of()
					}
					return s.TextColor(t.Get().Text.Secondary)
				})).Tooltip(item.Detail)
			}
		})
	})
}
