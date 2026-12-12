package table

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/tablecolumns"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures native table presentation. The host owns rows, ordering,
// selection, stable keys, and signal lifetimes. ReduceMotion disables row
// position animation; ValueBarCell uses its own option. EmptyMessage overrides
// the localized message shown for zero rows.
type Options struct {
	// HeaderCell adds custom content to each column header after its title and
	// sort indicator.
	HeaderCell func(ui.Element, int)
	// Label names the table for assistive technology. LabelFunc overrides Label.
	Label     string
	LabelFunc func() string
	// ReduceMotion disables row position animation. ReduceMotionFunc overrides
	// ReduceMotion before combining with window policy and system ReduceMotion.
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	// EmptyMessage overrides the localized message shown for zero rows.
	// EmptyMessageFunc overrides EmptyMessage.
	EmptyMessage     string
	EmptyMessageFunc func() string
	// SubtleSelection uses a quiet semantic row fill across appearances so
	// inline tags and checkboxes remain legible, plus a 1px inset outline in
	// pure-black OLED mode. SubtleSelectionFunc overrides SubtleSelection.
	SubtleSelection     bool
	SubtleSelectionFunc func() bool
	// HideSortColumnSurface omits the sorted column's vertical background tint
	// so inline cell visuals (such as ValueBarCell bars) sit directly on the
	// table canvas while keeping the native sort indicator.
	// HideSortColumnSurfaceFunc overrides HideSortColumnSurface.
	HideSortColumnSurface     bool
	HideSortColumnSurfaceFunc func() bool
	// Layout optionally supplies the reactive TableLayout signal so header
	// resize-grip masking tracks live column order and widths and non-finite
	// saved widths are sanitized without mutating the caller's original map.
	// When non-nil, Table binds the sanitized layout to tbl.Columns automatically.
	Layout *ui.Signal[ui.TableLayout]
	// Sort optionally binds single-column sorting to tbl.Sort and enables
	// sorted-column surface tinting unless HideSortColumnSurface is true.
	Sort *ui.Signal[ui.SortOrder]
	// SortBy optionally binds multi-column sorting to tbl.SortBy and enables
	// sorted-column surface tinting unless HideSortColumnSurface is true.
	SortBy *ui.Signal[[]ui.SortOrder]
	// CellSelect disables row-wide subtle selection fill so native CellSelect
	// block styling remains intact.
	CellSelect bool
	// Borderless omits the outer card border or OLED frame so full-page
	// collection tables sit directly on the surrounding canvas.
	Borderless bool
}

func tableColumnID(col *ui.TableColumn) string {
	if col.ID != "" {
		return col.ID
	}
	return col.Title
}

// lastDisplayedColumn computes the original column index rendered last under
// MyGo's native TableLayout ordering in O(len(columns) + len(order)), matching
// tablecolumns.LastDisplayedColumn semantics.
func lastDisplayedColumn(order []string, columns []ui.TableColumn, firstByID map[string]int) int {
	if len(columns) == 0 {
		return -1
	}
	lastSlot := len(columns) - 1
	if columns[lastSlot].Fixed || len(order) == 0 {
		return lastSlot
	}
	orderPos := make(map[string]int, len(order))
	for i, id := range order {
		if _, exists := orderPos[id]; !exists {
			orderPos[id] = i
		}
	}
	bestCol := lastSlot
	bestPos := -1
	for j := lastSlot; j >= 0; j-- {
		if columns[j].Fixed {
			continue
		}
		id := tableColumnID(&columns[j])
		if firstByID[id] != j {
			return j
		}
		pos, ok := orderPos[id]
		if !ok {
			return j
		}
		if pos > bestPos {
			bestPos = pos
			bestCol = j
		}
	}
	return bestCol
}

func pointInHeaderGrip(localX, width, grip float32, rtl bool) bool {
	if !(width > 0) || !(grip > 0) {
		return false
	}
	if rtl {
		return localX >= 0 && localX <= grip
	}
	return localX >= width-grip && localX <= width
}

func tableHeaderHoverable(hasSort, cellSelect bool, col *ui.TableColumn) bool {
	if col == nil {
		return false
	}
	sorts := hasSort && col.Sortable && !col.RowHeader
	choosesAll := col.RowHeader && cellSelect
	return sorts || choosesAll
}

// Table styles a native virtualized MyGo table and wires reactive row motion,
// table surfaces, header resize-grip masking, subtle selection styling, shared
// ValueBarCell entrance timing, and zero-row empty states. Sort/SortBy report
// the desired order; the host supplies items in that order. All native column
// resizing, horizontal scrolling, selection, and keyboard behavior remain
// available on the returned *ui.TableElement. Set a bounded Height or Grow on
// the returned table in its host layout.
func Table[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, columns []ui.TableColumn, cell func(item T, col int), o Options) *ui.TableElement[T, K] {
	c := ui.Current()
	readItems, itemsDyn, initItems := readers.InitialList[T](items)
	p := prepareTable(columns, o)
	readSubtle, _, initSubtle := readers.InitialBool(o.SubtleSelection, o.SubtleSelectionFunc)
	readReduce, _, _ := readers.InitialBool(o.ReduceMotion, o.ReduceMotionFunc)

	// Per-table shared entrance clock for ValueBarCell and ValueBarEntranceProgress.
	tableClock := &tableEntranceClock{createdAt: c.Now()}

	var tbl *ui.TableElement[T, K]
	p.tokens = theme.TokensOf()

	wrappedCell := func(item T, col int) {
		if p.tint != nil && col >= 0 && col < len(p.columns) {
			id := tableColumnID(&p.columns[col])
			rowKey := key(item)
			p.cellSurface(id, func() bool {
				return tbl != nil && tbl.CellSelected(rowKey, col)
			})
		}
		if cell == nil {
			return
		}
		withActiveTableEntranceClock(c, tableClock, func() {
			cell(item, col)
		})
	}

	if itemsDyn {
		tbl = ui.Table(readItems, key, p.columns, wrappedCell)
	} else {
		tbl = ui.Table(initItems, key, p.columns, wrappedCell)
	}

	p.tokens = paintutil.ObserveTheme(tbl.Element)

	if o.Sort != nil {
		tbl.Sort(o.Sort)
	}
	if o.SortBy != nil {
		tbl.SortBy(o.SortBy)
	}
	if p.layout != nil {
		tbl.Columns(p.layout)
		p.syncLayout(o.Layout)
	}

	if o.ReduceMotionFunc == nil {
		motion.ApplyTableRowMotion(tbl, o.ReduceMotion)
	} else {
		sysReduced := motion.Reduced(false)
		motion.ApplyTableRowMotion(tbl, func() bool {
			// Read system preference first so constant ReduceMotionFunc
			// closures never register a static watch inside ApplyRowMotion.
			sys := sysReduced.Get()
			return readReduce() || sys
		})
	}
	motion.ApplyTableRowSurface(tbl, func() s.Color { return p.tokens.Get().Surface.Canvas })

	if !o.CellSelect {
		watchSelectionStyle(p.tokens, readSubtle, initSubtle, func(subtle bool) {
			ApplySelectionStyle(tbl.Rows, *p.tokens.Peek(), subtle)
		})
	}
	tbl.HeaderCell(p.headerCell(c, tbl.Element, o))
	var isEmpty func() bool
	if itemsDyn {
		isEmpty = func() bool { return len(readItems()) == 0 }
	}
	p.style(tbl.Element, tbl.Rows.Element, o, isEmpty, len(initItems) == 0)
	return tbl
}

// tablePresentation shares column state and theme reads between headers and
// virtualized cells. Only the native table needs the row and key types.
type tablePresentation struct {
	columns []ui.TableColumn
	layout  *ui.Signal[ui.TableLayout]
	tint    func(string) bool
	tokens  ui.Reader[*theme.Tokens]
}

func prepareTable(columns []ui.TableColumn, o Options) *tablePresentation {
	p := &tablePresentation{}
	if o.Layout != nil {
		initial := tablecolumns.CloneLayout(o.Layout.Peek())
		p.columns = tablecolumns.Sanitize(&initial, columns)
		p.layout = ui.NewSignalFunc(initial, ui.TableLayout.Equal).OwnedWrite()
	} else {
		p.columns = tablecolumns.Sanitize(nil, columns)
	}

	readHideSort, dynamic, hidden := readers.InitialBool(o.HideSortColumnSurface, o.HideSortColumnSurfaceFunc)
	sort, sortBy := o.Sort, o.SortBy
	if (sort != nil || sortBy != nil) && (dynamic || !hidden) {
		p.tint = func(id string) bool {
			if readHideSort() || id == "" {
				return false
			}
			if sortBy != nil {
				orders := sortBy.Get()
				return len(orders) > 0 && orders[0].Column == id
			}
			return sort.Get().Column == id
		}
	}
	return p
}

func (p *tablePresentation) cellSurface(id string, selected func() bool) {
	motion.TableCellSurface(
		func() bool { return p.tint(id) },
		selected,
		func() s.Color { return p.tokens.Get().Surface.Base },
	)
}

func (p *tablePresentation) syncLayout(source *ui.Signal[ui.TableLayout]) {
	lastSanitized := tablecolumns.CloneLayout(p.layout.Peek())
	// Keep independent snapshots so edits to Widths or Order followed by
	// Notify are visible even when the caller reuses the map or slice.
	syncing := false
	ui.WatchFunc(source.Get, func(next, _ ui.TableLayout) {
		if syncing {
			return
		}
		clean := tablecolumns.CloneLayout(next)
		tablecolumns.Sanitize(&clean, p.columns)
		if !lastSanitized.Equal(clean) {
			lastSanitized = tablecolumns.CloneLayout(clean)
			syncing = true
			p.layout.Set(clean)
			syncing = false
		}
	}, nil)
	ui.WatchFunc(p.layout.Get, func(next, _ ui.TableLayout) {
		if syncing || next.Equal(lastSanitized) {
			return
		}
		clean := tablecolumns.CloneLayout(next)
		lastSanitized = tablecolumns.CloneLayout(clean)
		syncing = true
		source.Set(clean)
		syncing = false
	}, nil)
}

func watchSelectionStyle(tokens ui.Reader[*theme.Tokens], readSubtle func() bool, initSubtle bool, apply func(bool)) {
	// Apply initial subtle/native selection synchronously before the first
	// layout pass materializes rows, and keep it synchronized with live
	// theme or SubtleSelectionFunc changes.
	apply(initSubtle)
	type selKey struct {
		subtle  bool
		mode    theme.AppearanceMode
		hc      bool
		surface s.Color
		text    s.Color
		border  s.Color
	}
	first := true
	readers.WatchSnapshot(func() selKey {
		tok := tokens.Get()
		sub := readSubtle()
		if !sub {
			return selKey{subtle: false}
		}
		return selKey{
			subtle:  true,
			mode:    tok.Mode,
			hc:      tok.HighContrast,
			surface: tok.Selection.Surface,
			text:    tok.Selection.Text,
			border:  tok.Selection.Border,
		}
	}, func(next, _ selKey) {
		if first {
			first = false
			return
		}
		apply(next.subtle)
	})
}

func (p *tablePresentation) headerCell(c *ui.Context, table ui.Element, o Options) func(ui.Element, int) {
	hasSort := o.Sort != nil || o.SortBy != nil
	custom, cellSelect := o.HeaderCell, o.CellSelect

	// Share one last-displayed-column calculation and one RTL direction watcher
	// across all header cells so theme switches and single-column width edits
	// stay O(1) per cell and never recompute column order per header.
	firstByID := make(map[string]int, len(p.columns))
	for i := range p.columns {
		id := tableColumnID(&p.columns[i])
		if _, exists := firstByID[id]; !exists {
			firstByID[id] = i
		}
	}
	staticLastCol := lastDisplayedColumn(nil, p.columns, firstByID)
	var lastColMemo *ui.Memo[int]
	if p.layout != nil {
		orderMemo := ui.NewMemoFunc(func() []string {
			return p.layout.Get().Order
		}, slices.Equal)
		lastColMemo = ui.NewMemo(func() int {
			return lastDisplayedColumn(orderMemo.Get(), p.columns, firstByID)
		})
	}
	rtlReader := mount.WatchRTL(c, table)

	return func(el ui.Element, col int) {
		if custom != nil {
			custom(el, col)
		}
		if col < 0 || col >= len(p.columns) {
			return
		}
		colSpec := &p.columns[col]
		colID := tableColumnID(colSpec)
		hoverable := tableHeaderHoverable(hasSort, cellSelect, colSpec)

		if p.tint != nil {
			el.Style(s.Dynamic(func() s.Attr {
				tok := p.tokens.Get()
				if !p.tint(colID) {
					return s.Attr{}
				}
				if hoverable {
					return s.Of(s.Background(tok.Surface.Base), s.Hover(s.Background(s.Palette.SurfaceHover)))
				}
				return s.Background(tok.Surface.Base)
			}))
		}

		if colSpec.Fixed {
			return
		}

		// Host trailing resize-grip masking on dedicated passive child elements
		// inside el so caller HeaderCell ObserveInput, OnPointerMove, OnHover,
		// Draw, and DrawOver hooks on el remain untouched.
		el.Group()
		maskTrailing := ui.NewMemo(func() bool {
			lastCol := staticLastCol
			var layPtr *ui.TableLayout
			if lastColMemo != nil {
				lastCol = lastColMemo.Get()
			}
			if col != lastCol {
				return false
			}
			if p.layout != nil {
				l := p.layout.Get()
				layPtr = &l
			}
			return tablecolumns.HasResizeGrip(layPtr, p.columns, col, lastCol)
		})

		el.Children(func() {
			ui.Show(maskTrailing, func() {
				overGripSig := ui.NewSignal(false).OwnedWrite()
				overGrip := false
				overPosted := false
				maskAlive := true
				ui.OnCleanup(func() { maskAlive = false })

				// Transparent full-header hit-test sensor observes whether the
				// pointer sits inside the trailing resize grip while always
				// returning false so native edge resizing and caller hooks run.
				ui.Box().
					Style(
						s.Position(s.Absolute),
						s.Insets(0),
						s.Hover(s.Background(s.Transparent)),
					).
					AccessHidden(true).
					DimDisabled(false).
					HitTest(func(x, _ float32, r ui.Rect) bool {
						if !maskAlive {
							return false
						}
						nextOver := pointInHeaderGrip(x-r.X, r.W, paintutil.NativeSpace(p.tokens.Peek(), 2), rtlReader.Peek())
						if nextOver != overGrip {
							overGrip = nextOver
							if !overPosted {
								overPosted = true
								c.Post(func() {
									overPosted = false
									if maskAlive {
										overGripSig.Set(overGrip)
									}
								})
							}
						}
						return false
					})

				// Passive trailing mask covers the native 1px resting separator
				// on the last displayed column and clears via GroupHover /
				// GroupPressed whenever the pointer activates the resize grip.
				ui.Box().
					Style(
						s.Position(s.Absolute),
						s.InsetEnd(0),
						s.Top(s.Percent(20)),
						s.Bottom(s.Percent(20)),
						s.Width(1.5),
						s.Dynamic(func() s.Attr {
							tok := p.tokens.Get()
							over := overGripSig.Get()
							restFill := tok.Surface.Canvas
							if p.tint != nil && p.tint(colID) {
								restFill = tok.Surface.Base
							}
							hoverFill := theme.Composite(tok.Surface.Hover, tok.Surface.Canvas)
							if tok.Native != nil {
								hoverFill = theme.Composite(tok.Native.SurfaceHover, tok.Surface.Canvas)
							}
							activeFill := restFill
							if hoverable {
								activeFill = hoverFill
							}
							if over {
								activeFill = s.Transparent
							}
							return s.Of(
								s.Background(restFill),
								s.GroupHover(s.Background(activeFill)),
								s.GroupPressed(s.Background(activeFill)),
								s.Disabled(s.Background(restFill)),
							)
						}),
					).
					PassThrough(true).
					IgnoreInput(true).
					AccessHidden(true).
					DimDisabled(false)
			})
		})
	}
}

func (p *tablePresentation) style(table, rows ui.Element, o Options, isEmpty func() bool, initiallyEmpty bool) {
	readLabel, labelDyn, initLabel := readers.InitialString(o.Label, o.LabelFunc)
	if o.Borderless {
		applyBorderlessStyleWithTokens(table, p.tokens, readLabel, labelDyn, initLabel)
	} else {
		applyStyleWithTokens(table, rows, p.tokens, readLabel, labelDyn, initLabel)
	}

	readEmpty, emptyDyn, initEmpty := readers.InitialString(o.EmptyMessage, o.EmptyMessageFunc)
	if isEmpty != nil {
		emptyStateWithTokens(table, p.tokens, ui.NewMemo(isEmpty), readEmpty, emptyDyn, initEmpty)
	} else if initiallyEmpty {
		emptyStateWithTokens(table, p.tokens, true, readEmpty, emptyDyn, initEmpty)
	}
}

// ApplySelectionStyle configures selected-row colors and OLED inset borders on
// a native ListElement (such as TableElement.Rows or TreeElement.Rows). When
// subtle is true, it applies tok.Selection.Surface and tok.Selection.Text plus
// a 1px tok.Selection.Border inset outline in pure-black OLED mode; when false,
// it restores native accent selection styling. Passing a nil list is safe and
// returns subtle. Table calls it automatically unless CellSelect is set.
func ApplySelectionStyle[T any, K comparable](list *ui.ListElement[T, K], tok theme.Tokens, subtle bool) bool {
	if list == nil {
		return subtle
	}
	if !subtle {
		motion.ApplyListSelectionColors(list, s.Color{}, s.Color{})
		return false
	}
	traits := tok.Traits
	if tok.Mode != "" {
		traits = theme.TraitsFor(tok.Mode, tok.HighContrast)
	}
	motion.ApplyListSelectionColors(list, tok.Selection.Surface, tok.Selection.Text)
	if traits.StrokeElevation && tok.Selection.Border.A > 0 {
		list.RowStyle(s.Checked(theme.InsideStrokeStyle(1, tok.Selection.Border)))
	}
	return true
}

// EmptyState mounts a centered status overlay inside table whenever show is
// true. An empty message falls back to the localized default. Table calls it
// automatically when items is empty.
func EmptyState[B ui.BoolValue, S ui.StringValue](table ui.Element, show B, message S) ui.Element {
	if !table.Valid() {
		return ui.Element{}
	}
	readShow, showDyn, initShow := readers.MemoBool(show)
	readMsg, msgDyn, initMsg := readers.MemoString(message)
	tokens := paintutil.ObserveTheme(table)
	if showDyn {
		emptyStateWithTokens(table, tokens, readShow, readMsg, msgDyn, initMsg)
	} else if initShow {
		emptyStateWithTokens(table, tokens, true, readMsg, msgDyn, initMsg)
	}
	return table
}

func emptyStateWithTokens[B ui.BoolValue](table ui.Element, tokens ui.Reader[*theme.Tokens], show B, readMsg func() string, msgDyn bool, initMsg string) {
	c := ui.Current()
	table.Children(func() {
		ui.Show(show, func() {
			ui.Column().Style(
				s.Position(s.Absolute),
				s.Top(func() float32 { return paintutil.NativeSpace(tokens.Get(), 8) }),
				s.Left(0), s.Right(0), s.Bottom(0),
				s.Padding(theme.SpaceControl),
				s.Align(s.Center),
				s.Justify(s.Center),
			).PassThrough(true).Children(func() {
				msgFn := func() string {
					_ = c.Locale()
					msg := initMsg
					if msgDyn {
						msg = readMsg()
					}
					if msg == "" {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "tableEmpty", nil)
					}
					return msg
				}
				ui.Text(msgFn).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Muted))
				})).Role(ui.RoleStatus)
			})
		})
	})
}

// ApplyStyle applies shared table width, typography, canvas surface, border or
// OLED frame, focus ring, and optional accessible label to table without
// changing its rows, selection, or ordering.
func ApplyStyle[S ui.StringValue](table ui.Element, label S) ui.Element {
	if !table.Valid() {
		return table
	}
	readLabel, labelDyn, initLabel := readers.MemoString(label)
	tokens := paintutil.ObserveTheme(table)
	return applyStyleWithTokens(table, table, tokens, readLabel, labelDyn, initLabel)
}

func applyStyleWithTokens(table, focusTarget ui.Element, tokens ui.Reader[*theme.Tokens], readLabel func() string, labelDyn bool, initLabel string) ui.Element {
	ui.Watch(func() s.Color { return tokens.Get().Focus.Ring }, func(ring, _ s.Color) {
		if table.Valid() {
			table.FocusRingColor(ring)
		}
	})
	table.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		base := s.Of(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.FontSize(tok.Typography.Body),
		)
		if tok.Traits.StrokeElevation {
			frameState := theme.OLEDFrameRest
			if table.FocusVisible() || (focusTarget.Valid() && focusTarget.FocusVisible()) {
				frameState = theme.OLEDFrameFocus
			}
			return s.Of(base, tok.OLEDFrameStyle(tok.Radius.Card, frameState))
		}
		return s.Of(
			base,
			s.Background(tok.Surface.Canvas),
			s.BorderWidth(1),
			s.BorderColor(tok.Border.Base),
			s.Radius(tok.Radius.Card),
			s.Shadow(s.BoxShadow{}),
		)
	}))
	if labelDyn {
		table.Label(readLabel)
	} else if initLabel != "" {
		table.Label(initLabel)
	}
	return table
}

// ApplyBorderlessStyle applies shared table width, typography, canvas surface,
// focus ring, and optional accessible label without an outer box border or
// frame, so full-page collection tables sit directly on the surrounding canvas.
func ApplyBorderlessStyle[S ui.StringValue](table ui.Element, label S) ui.Element {
	if !table.Valid() {
		return table
	}
	readLabel, labelDyn, initLabel := readers.MemoString(label)
	tokens := paintutil.ObserveTheme(table)
	return applyBorderlessStyleWithTokens(table, tokens, readLabel, labelDyn, initLabel)
}

func applyBorderlessStyleWithTokens(table ui.Element, tokens ui.Reader[*theme.Tokens], readLabel func() string, labelDyn bool, initLabel string) ui.Element {
	ui.Watch(func() s.Color { return tokens.Get().Focus.Ring }, func(ring, _ s.Color) {
		if table.Valid() {
			table.FocusRingColor(ring)
		}
	})
	table.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		return s.Of(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.FontSize(tok.Typography.Body),
			s.Background(tok.Surface.Canvas),
			s.BorderWidth(0),
			s.BorderColor(s.Transparent),
			s.Radius(0),
			s.Shadow(s.BoxShadow{}),
		)
	}))
	if labelDyn {
		table.Label(readLabel)
	} else if initLabel != "" {
		table.Label(initLabel)
	}
	return table
}
