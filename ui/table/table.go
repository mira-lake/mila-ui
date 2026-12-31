package table

import (
	"maps"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/tablecolumns"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures native table presentation. The host owns rows, ordering,
// selection, stable keys, and signal lifetimes. EmptyMessage overrides the
// localized message shown for zero rows. Reduced motion is inherited from
// theme.WithReducedMotion, motion.Adopt, and system preferences.
type Options struct {
	// HeaderCell adds custom content to each column header after its title and
	// sort indicator.
	HeaderCell func(ui.Element, int)
	// Label names the table for assistive technology.
	Label prop.Text
	// EmptyMessage overrides the localized message shown for zero rows.
	EmptyMessage prop.Text
	// SubtleSelection uses a quiet semantic row fill plus a leading selection
	// bar across appearances so inline tags and checkboxes remain legible while
	// reserving full-perimeter frames for keyboard focus.
	SubtleSelection prop.Bool
	// HideSortColumnSurface omits the sorted column's vertical background tint
	// so inline cell visuals (such as ValueBarCell bars) sit directly on the
	// table canvas while keeping the native sort indicator.
	HideSortColumnSurface prop.Bool
	// Layout optionally supplies the reactive TableLayout signal so header
	// resize-grip masking tracks live column order and widths and non-finite
	// saved widths are sanitized without mutating the caller's original map.
	// When non-nil, Table binds the sanitized layout to tbl.Columns, resolves
	// header drops from the final pointer position, and protects canceled
	// header drags. Escape cancels a move or resize. External edits to Layout
	// during resize may be overwritten on release. With nil Layout, Table leaves
	// tbl.Columns unbound so native resizing, single-step reordering, and any
	// caller-chained Columns binding run directly; hosts that need header drag
	// cancellation protection should pass Layout.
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
	// FitContent sizes the table to its rows in a scrolling page. Use it for
	// short collections without a height or Grow. Leave it off for a bounded,
	// independently scrolling viewport with a sticky header.
	FitContent bool
	// SkipEntrance suppresses the initial one-shot ValueBarCell entrance
	// animation when the table mounts so restored or background-refreshed
	// views render final bar widths and readouts immediately, while keeping
	// row reorder motion and subsequent EntranceKey transitions active.
	SkipEntrance bool
}

func tableColumnID(col *ui.TableColumn) string {
	if col.ID != "" {
		return col.ID
	}
	return col.Title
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
// available on the returned *ui.TableElement. Set a bounded Height or Grow
// unless FitContent lets the surrounding page scroll the entire table.
func Table[T any, V ui.ListValue[T]](items V, key func(T) string, columns []ui.TableColumn, cell func(item T, col int), o Options) *ui.TableElement[T, string] {
	read, live, initial := readers.InitialList[T](items)
	return buildTable(read, live, initial, key, columns, cell, o, nil)
}

func buildTable[T any](read func() []T, live bool, initial []T, key func(T) string, columns []ui.TableColumn, cell func(item T, col int), o Options, spans func(T) bool) *ui.TableElement[T, string] {
	var tbl *ui.TableElement[T, string]
	mountTable(columns, o, func(p *tablePresentation) tableView {
		render := func(item T, col int) {
			// A spanning row is rendered through column zero but belongs to no column.
			var colID string
			var widths *valueBarWidthRegistry
			if col >= 0 && col < len(p.columns) && (spans == nil || !spans(item)) {
				colID = tableColumnID(&p.columns[col])
				widths = &p.valueBarWidths
				if p.tint != nil {
					rowKey := key(item)
					p.cellSurface(colID, func() bool {
						return tbl != nil && tbl.CellSelected(rowKey, col)
					})
				}
			}
			if cell != nil {
				withActiveTableCellScope(p.context, &p.clock, widths, colID, func() { cell(item, col) })
			}
		}
		var empty func() bool
		if live {
			initial = nil // The live reader owns subsequent snapshots.
			empty = func() bool { return len(read()) == 0 }
		}
		tbl = ui.Table(read, key, p.columns, render)
		return tableView{
			table: tbl.Element, rows: tbl.Rows.Element,
			empty: empty, initiallyEmpty: len(initial) == 0,
			configure: func(o Options, p *tablePresentation, reduce func() bool) {
				if o.Sort != nil {
					tbl.Sort(o.Sort)
				}
				if o.SortBy != nil {
					tbl.SortBy(o.SortBy)
				}
				if p.layout != nil {
					tbl.Columns(p.layout)
				}
				motion.ApplyTableRowMotion(tbl, reduce)
				tbl.HeaderCell(p.headerCell(p.context, tbl.Element, o))
			},
			selection: func(v, rtl bool) { applySelectionStyle(tbl.Rows, p.tokens.Peek(), v, rtl) },
		}
	})
	return tbl
}

type tableView struct {
	table, rows    ui.Element
	empty          func() bool
	initiallyEmpty bool
	configure      func(Options, *tablePresentation, func() bool)
	selection      func(bool, bool)
}

func mountTable(columns []ui.TableColumn, o Options, build func(*tablePresentation) tableView) {
	p := prepareTable(columns, o)
	p.context = ui.Current()
	p.clock.createdAt = p.context.Now()
	p.clock.skipInitial = o.SkipEntrance
	reduced := motion.Reduced()
	p.clock.reduced = reduced
	p.tokens = theme.TokensOf()
	v := build(p)
	p.tokens = paintutil.ObserveTheme(v.table)
	p.rtl = mount.WatchRTL(p.context, v.table)
	v.configure(o, p, func() bool { return reduced.Get() })
	if p.layout != nil {
		p.syncLayout(o.Layout, v.table)
	}
	v.rows.Style(s.Background(func() s.Color { return p.tokens.Get().Surface.Canvas }))
	if o.FitContent {
		// The native list measures variable rows and invalidates its intrinsic
		// height when they change. Undo the table body's default flex growth.
		v.rows.Style(s.Grow(0), s.Basis(s.Auto), s.NoShrink(true))
		v.table.Style(s.NoShrink(true))
	}
	if !o.CellSelect {
		watchSelectionStyle(p.tokens, o.SubtleSelection, p.rtl, v.selection)
	}
	p.style(v.table, v.rows, o, v.empty, v.initiallyEmpty)
}

// tablePresentation shares column state and theme reads between headers and
// virtualized cells. Only the native table needs the row type.
type tablePresentation struct {
	context        *ui.Context
	rtl            *ui.Signal[bool]
	clock          tableEntranceClock
	valueBarWidths valueBarWidthRegistry
	columns        []ui.TableColumn
	layout         *ui.Signal[ui.TableLayout]
	table          ui.Element
	disProbe       ui.Element
	orderVersion   uint64
	dropHeader     func(version uint64, order []string)
	cancelHeader   ui.Element
	tint           func(string) bool
	tokens         ui.Reader[*theme.Tokens]
}

// Fixed and absent columns retain their saved widths. A preserved NaN
// must not turn a copy of the same layout into a new column edit.
func equalTableLayout(a, b ui.TableLayout) bool {
	return slices.Equal(a.Order, b.Order) && maps.EqualFunc(a.Widths, b.Widths, func(x, y float32) bool {
		return x == y || (math.IsNaN(float64(x)) && math.IsNaN(float64(y)))
	})
}

func prepareTable(columns []ui.TableColumn, o Options) *tablePresentation {
	columns = slices.Clone(columns)
	p := &tablePresentation{}
	if o.Layout != nil {
		initial := tablecolumns.CloneLayout(o.Layout.Peek())
		p.columns = tablecolumns.Sanitize(&initial, columns)
		p.layout = ui.NewSignalFunc(initial, equalTableLayout).OwnedWrite()
	} else {
		p.columns = tablecolumns.Sanitize(nil, columns)
	}

	sort, sortBy := o.Sort, o.SortBy
	hideSort := o.HideSortColumnSurface
	if sort != nil || sortBy != nil {
		p.tint = func(id string) bool {
			if prop.ReadBool(hideSort) || id == "" {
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
		func() s.Color {
			return themerecipe.TableRowBaseSurface(p.tokens.Get())
		},
	)
}

func (p *tablePresentation) isDisabledNow() bool {
	return p.table.Valid() && mount.DisabledSync(p.table, p.disProbe)
}

func (p *tablePresentation) syncLayout(source *ui.Signal[ui.TableLayout], table ui.Element) {
	// The private snapshot never shares mutable collections with the host.
	saved := p.layout.Peek()
	p.table = table
	p.disProbe = paintutil.DisabledProbe(table)

	var nextLayout ui.TableLayout
	readers.Watch(func() bool {
		nextLayout = source.Get()
		return false
	}, func() {
		clean := tablecolumns.CloneLayout(nextLayout)
		tablecolumns.Sanitize(&clean, p.columns)
		if !slices.Equal(clean.Order, saved.Order) {
			p.orderVersion++
		}
		saved = clean
		p.layout.Set(clean)
	})

	// Stage only the notification. Publish the order in the same input
	// batch as any width edits made by a header's pointer handler.
	var pending, changed bool
	p.dropHeader = func(version uint64, order []string) {
		next := source.Peek()
		changed = order != nil && version == p.orderVersion && slices.Equal(next.Order, saved.Order)
		pending = true
		if !changed {
			p.layout.Set(saved)
			p.layout.Notify()
			return
		}
		next.Order = order
		saved = tablecolumns.CloneLayout(next)
		tablecolumns.Sanitize(&saved, p.columns)
		p.orderVersion++
		p.layout.Notify()
		source.Set(next)
	}
	finish := func() {
		pending = false
		p.layout.Set(saved)
	}
	table.OnChange(func() {
		// A mid-flush disable can bypass the preview reset.
		// Discard the native intermediate order rather than mutating source.
		if pending {
			finish()
			return
		}
		if next := p.layout.Peek(); !equalTableLayout(next, saved) {
			saved = tablecolumns.CloneLayout(next)
			source.Set(tablecolumns.CloneLayout(next))
		}
	})
	readers.Watch(func() bool {
		_ = p.layout.Get()
		return false
	}, func() {
		if p.cancelHeader.Valid() {
			// Columns must restore the saved layout before the native grip
			// receives PointerCancel, which would otherwise commit its preview.
			h := p.cancelHeader
			p.cancelHeader = ui.Element{}
			focused := h.Focused()
			table.Disabled(true).Disabled(false)
			if focused {
				h.Focus(ui.FocusOptions{PreventScroll: true})
			}
		}
		if pending {
			finish()
			if changed {
				table.SetChanged()
			}
		}
	})
}

func watchSelectionStyle(tokens ui.Reader[*theme.Tokens], readSubtle prop.Bool, rtl ui.Reader[bool], apply func(bool, bool)) {
	// Apply initial subtle/native selection synchronously before the first
	// layout pass materializes rows, and keep it synchronized with live
	// theme, direction, or SubtleSelection changes.
	type selectionStyle struct {
		stamp       uint64
		subtle, rtl bool
	}
	current := selectionStyle{subtle: readers.PeekBool(readSubtle), rtl: rtl.Peek()}
	if current.subtle {
		current.stamp = paintutil.TokenStamp(tokens.Peek())
	}
	apply(current.subtle, current.rtl)
	if readSubtle == nil {
		return
	}
	var next selectionStyle
	readers.Watch(func() bool {
		next = selectionStyle{subtle: readSubtle(), rtl: rtl.Get()}
		tok := tokens.Get()
		if next.subtle {
			next.stamp = paintutil.TokenStamp(tok)
		}
		return next == current
	}, func() {
		if next != current {
			apply(next.subtle, next.rtl)
			current = next
		}
	})
}

func (p *tablePresentation) headerCell(c *ui.Context, table ui.Element, o Options) func(ui.Element, int) {
	hasSort := o.Sort != nil || o.SortBy != nil
	custom, cellSelect := o.HeaderCell, o.CellSelect

	// Drag placement and grip masking use the same visible order. Width
	// edits and theme changes leave the shared projection intact.
	var headers []ui.Element
	var peekOrder func() []int
	var lastColMemo *ui.Memo[int]
	var lastColSig *ui.Signal[int]
	rtlReader := p.rtl
	if len(p.columns) > 0 {
		headers = make([]ui.Element, len(p.columns))
		if p.layout != nil {
			p.bindColumnEscape(table, headers)
			firstByID := make(map[string]int, len(p.columns))
			for i := range p.columns {
				id := tableColumnID(&p.columns[i])
				if _, exists := firstByID[id]; !exists {
					firstByID[id] = i
				}
			}
			var savedOrder []string
			var hasSaved bool
			savedVer := readers.VersionMemo(func() bool {
				next := p.layout.Get().Order
				if !hasSaved || !slices.Equal(savedOrder, next) {
					savedOrder = next
					hasSaved = true
					return true
				}
				return false
			})
			var dispOrder []int
			var hasOrder bool
			orderVer := readers.VersionMemo(func() bool {
				savedVer.Get()
				next := displayedColumns(savedOrder, p.columns, firstByID)
				if !hasOrder || !slices.Equal(dispOrder, next) {
					dispOrder = next
					hasOrder = true
					return true
				}
				return false
			})
			peekOrder = func() []int {
				orderVer.Peek()
				return dispOrder
			}
			lastColMemo = ui.NewMemo(func() int {
				orderVer.Get()
				return dispOrder[len(p.columns)-1]
			})
		} else {
			// Track the actual trailing column from laid-out header bounds so
			// nil-Layout tables keep native Columns unbound while still masking
			// the real trailing separator after column reordering.
			lastColSig = ui.NewSignal(len(p.columns) - 1).OwnedWrite()
			alive := true
			ui.OnCleanup(func() { alive = false })
			syncLastCol := func() {
				rtl := rtlReader.Peek()
				best := -1
				var bestX float32
				for i := range p.columns {
					if !headers[i].Valid() {
						continue
					}
					b := headers[i].LayoutBounds()
					if !(b.W > 0) {
						continue
					}
					if best < 0 || (!rtl && b.X > bestX) || (rtl && b.X < bestX) {
						best, bestX = i, b.X
					}
				}
				if best >= 0 {
					lastColSig.Set(best)
				}
			}
			scheduleSync := func() {
				syncLastCol()
				c.Post(func() {
					if alive {
						syncLastCol()
					}
				})
			}
			table.OnChange(scheduleSync)
			readers.WatchBool(rtlReader.Get, func(_, _ bool) {
				if alive {
					scheduleSync()
				}
			})
		}
	}

	return func(el ui.Element, col int) {
		if headers != nil && col >= 0 && col < len(headers) {
			headers[col] = el
			if p.layout != nil && !p.columns[col].Fixed {
				p.bindHeaderDrop(table, headers, peekOrder, rtlReader, col)
			}
		}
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
		el.Children(func() {
			ui.Show(func() bool {
				lastCol := len(p.columns) - 1
				var layPtr *ui.TableLayout
				if lastColMemo != nil {
					lastCol = lastColMemo.Get()
				} else if lastColSig != nil {
					lastCol = lastColSig.Get()
				}
				if col != lastCol {
					return false
				}
				if p.layout != nil {
					l := p.layout.Get()
					layPtr = &l
				}
				return tablecolumns.HasResizeGrip(layPtr, p.columns, col, lastCol)
			}, func() {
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
	if o.Borderless {
		applyBorderlessStyleWithTokens(table, p.tokens, o.Label)
	} else {
		applyStyleWithTokens(table, rows, p.tokens, o.Label)
	}

	if isEmpty != nil || initiallyEmpty {
		mountEmptyState(table, p.tokens, isEmpty, o.EmptyMessage, o.FitContent)
	}
}

// ApplySelectionStyle configures row hover and selected-row styling on a native
// ListElement (such as TableElement.Rows or TreeElement.Rows). When subtle is
// true, rows use the supplied selection fill, text and leading mark. Mounted
// rows retain those colors until focus or selection changes, using palette
// colors for the opposite light or dark appearance when a color pair is
// available. When false, it restores native accent selection. A nil list
// returns subtle. Table calls it automatically unless CellSelect is set.
func ApplySelectionStyle[T any, K comparable](list *ui.ListElement[T, K], tok theme.Tokens, subtle bool) bool {
	return applySelectionStyle(list, &tok, subtle, false)
}

func applySelectionStyle[T any, K comparable](list *ui.ListElement[T, K], tok *theme.Tokens, subtle, rtl bool) bool {
	if list == nil {
		return subtle
	}
	hoverAttr := s.Hover(s.Background(s.Palette.SurfaceHover))
	if !subtle {
		motion.ApplyListSelectionColors(list, s.Color{}, s.Color{})
		list.RowStyle(s.Of(hoverAttr, s.Checked(s.Shadow(s.BoxShadow{}), s.BorderWidth(0))))
		return false
	}
	fill, ink, mark := paintutil.ListSelectionPaint(tok)
	motion.ApplyListSelectionColors(list, fill, ink)
	list.RowStyle(s.Of(
		hoverAttr,
		s.Checked(
			s.Background(fill),
			s.BorderWidth(0),
			paintutil.LeadingSelectionMarkStyle(3, mark, rtl),
		),
	))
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
	readMsg, _, _ := readers.MemoString(message)
	if showDyn || initShow {
		if !showDyn {
			readShow = nil
		}
		mountEmptyState(table, paintutil.ObserveTheme(table), readShow, readMsg, false)
	}
	return table
}

func mountEmptyState(table ui.Element, tokens ui.Reader[*theme.Tokens], show func() bool, readMsg prop.Text, inFlow bool) {
	c := ui.Current()
	build := func() {
		message := ui.Column()
		if !inFlow {
			message.Style(s.Position(s.Absolute),
				s.Top(func() float32 { return paintutil.NativeSpace(tokens.Get(), 8) }),
				s.Left(0), s.Right(0), s.Bottom(0))
		}
		message.Style(
			s.Padding(theme.SpaceControl),
			s.Align(s.Center),
			s.Justify(s.Center),
		).PassThrough(true).Children(func() {
			msgFn := func() string {
				_ = c.Locale()
				msg := prop.ReadText(readMsg)
				if msg == "" {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "tableEmpty", nil)
				}
				return msg
			}
			ui.Text(msgFn).Style(paintutil.MutedBody(tokens)).Role(ui.RoleStatus)
		})
	}
	table.Children(func() {
		if show == nil {
			build()
		} else {
			ui.Show(show, build)
		}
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
	var labelProp prop.Text
	if labelDyn {
		labelProp = readLabel
	} else if initLabel != "" {
		labelProp = prop.Str(initLabel)
	}
	return applyStyleWithTokens(table, table, paintutil.ObserveTheme(table), labelProp)
}

func applyStyleWithTokens(table, focusTarget ui.Element, tokens ui.Reader[*theme.Tokens], label prop.Text) ui.Element {
	paintutil.BindFocusRing(table, tokens, nil)
	table.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		focused := table.FocusVisible() || (focusTarget.Valid() && focusTarget.FocusVisible())
		borderColor := tok.Border.Frame
		hoverBorder := tok.Border.FrameHover
		if focused {
			borderColor = tok.Border.FrameFocus
			hoverBorder = tok.Border.FrameFocus
		}
		return s.Of(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.FontSize(tok.Typography.Body),
			s.Background(tok.Surface.Canvas),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(borderColor),
			s.Hover(s.BorderColor(hoverBorder)),
			s.Radius(tok.Radius.Card),
			s.Shadow(s.BoxShadow{}),
		)
	}))
	if label != nil {
		table.Label(label)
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
	var labelProp prop.Text
	if labelDyn {
		labelProp = readLabel
	} else if initLabel != "" {
		labelProp = prop.Str(initLabel)
	}
	return applyBorderlessStyleWithTokens(table, paintutil.ObserveTheme(table), labelProp)
}

func applyBorderlessStyleWithTokens(table ui.Element, tokens ui.Reader[*theme.Tokens], label prop.Text) ui.Element {
	paintutil.BindFocusRing(table, tokens, nil)
	table.Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.BorderWidth(0),
		s.BorderColor(s.Transparent),
		s.Radius(0),
		s.Shadow(s.BoxShadow{}),
		paintutil.BodySize(tokens),
		s.Background(func() s.Color { return tokens.Get().Surface.Canvas }),
	)
	if label != nil {
		table.Label(label)
	}
	return table
}
