package treetable

import (
	"math"
	"runtime"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/treetablecore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	tablepkg "github.com/mira-lake/mila-ui/ui/table"
	tagpkg "github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	treeIndentDIP     float32 = 20
	treeRowHeightDIP  float32 = 40
	treeCheckboxWidth float32 = 28
	treeBodyGap       float32 = 8
)

// RowExpandMode selects how pointer clicks on a branch row toggle expansion.
// Zero value is ExpandOnRowClick for compatibility.
type RowExpandMode uint8

const (
	// ExpandOnRowClick toggles branch expansion when single-clicking anywhere on
	// a branch row (in addition to the disclosure arrow, double-click, and keyboard).
	ExpandOnRowClick RowExpandMode = iota
	// ExpandOnChevronOrDoubleClick restricts branch expansion to the disclosure
	// arrow, double-click, and keyboard (Enter / Left / Right); single-clicking a
	// row selects it without toggling expansion.
	ExpandOnChevronOrDoubleClick
)

// Options supplies native presentation and host-owned operations.
// Compare sorts siblings only and is reevaluated on Sort/ReplaceRows/replies.
// OnLoad must dispatch this original request outside the UI thread; publish
// ReceiveChildren on the owning Window.Update. No host I/O occurs in rendering.
// Optional *Func fields override their static counterparts reactively when non-nil.
type Options struct {
	Label            string
	LabelFunc        func() string
	EmptyMessage     string
	EmptyMessageFunc func() string
	Selectable       bool
	SelectableFunc   func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	Disabled         bool
	DisabledFunc     func() bool
	// Borderless omits the outer table box border and frame so full-page
	// directory trees sit directly on the surrounding canvas.
	Borderless     bool
	BorderlessFunc func() bool
	// HideSortColumnSurface omits the sorted column's vertical background tint
	// while keeping the native sort indicator on the header.
	HideSortColumnSurface     bool
	HideSortColumnSurfaceFunc func() bool
	// ExpandMode controls whether single-clicking a branch row toggles expansion
	// (ExpandOnRowClick, default) or only moves selection while chevron clicks,
	// double-click, and keyboard toggle expansion (ExpandOnChevronOrDoubleClick).
	ExpandMode     RowExpandMode
	ExpandModeFunc func() RowExpandMode
	// ColumnsFunc optionally supplies reactive column definitions, overriding
	// the static columns slice passed to TreeTable when non-nil.
	ColumnsFunc func() []ui.TableColumn
	// StateFunc optionally swaps the bound *State reactively while mounted.
	StateFunc func() *State
	// RetainCells keeps mounted data cells with surviving row IDs across
	// ReplaceRows and successful ReceiveChildren calls. Enable it only when
	// cells bind changing values and retire actions whose targets change.
	// Retained controls inherit the row's disabled state.
	// Use a new State for a different source that reuses IDs. Rows leaving
	// the virtual window can still unmount. By default each snapshot reruns
	// cell builders so they can read external data directly.
	RetainCells bool
	// Layout optionally supplies an external column layout signal; when nil,
	// TreeTable binds State.LayoutSignal() so column order and widths persist.
	Layout *ui.Signal[ui.TableLayout]
	// Compare sorts siblings within each parent branch.
	Compare func(column, a, b string) int
	// OnLoad dispatches child loads for unloaded branches or retry actions.
	// OnLoadFunc overrides OnLoad reactively when non-nil.
	OnLoad            func(TreeTableRequest)
	OnLoadFunc        func() func(TreeTableRequest)
	OnSelectionChange func()
	OnActivate        func(id string)
}

type treeRowItem struct {
	key         treeTableKey
	snapshotRev uint64
}

func treeAllMod() ui.Modifiers {
	if runtime.GOOS == "darwin" {
		return ui.Alt
	}
	return ui.Shift
}

func resolveExpandMode(o Options) func() RowExpandMode {
	if o.ExpandModeFunc != nil {
		m := ui.NewMemo(o.ExpandModeFunc)
		return m.Get
	}
	mode := o.ExpandMode
	return func() RowExpandMode { return mode }
}

func resolveOnLoad(o Options) func() func(TreeTableRequest) {
	if o.OnLoadFunc != nil {
		return o.OnLoadFunc
	}
	fn := o.OnLoad
	return func() func(TreeTableRequest) { return fn }
}

func tableColumnsEqual(a, b []ui.TableColumn) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func disclosureChevronPath(r ui.Rect, progress float32, rtl bool) *ui.Path {
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	sz := min(r.W, r.H) * 0.25
	angle := float64(progress) * (math.Pi / 2)
	if rtl {
		angle = -angle
	}
	cosA := float32(math.Cos(angle))
	sinA := float32(math.Sin(angle))
	rot := func(x, y float32) (float32, float32) {
		return cx + x*cosA - y*sinA, cy + x*sinA + y*cosA
	}
	x0, y0 := -sz*0.45, -sz
	x1, y1 := sz*0.55, float32(0)
	x2, y2 := -sz*0.45, sz
	if rtl {
		x0, x1, x2 = -x0, -x1, -x2
	}
	px0, py0 := rot(x0, y0)
	px1, py1 := rot(x1, y1)
	px2, py2 := rot(x2, y2)
	var p ui.Path
	p.MoveTo(px0, py0).LineTo(px1, py1).LineTo(px2, py2)
	return &p
}

// TreeTable builds a virtualized hierarchical tree grid on top of table.Table.
// The first column is the tree: indentation and disclosure chevron precede an
// optional checkbox and host-built cell content. The host cell callback receives
// original row IDs and column indexes; internal load notices never reach it.
// Bound Height or Grow on the returned element in its host layout.
// Passing a nil state (with nil StateFunc) returns an empty element.
func TreeTable(st *State, columns []ui.TableColumn, cell func(id string, col int), o Options) ui.Element {
	if st == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	// Keep the publicly returned root free of internal Disabled bindings so a
	// caller chaining root.Disabled(true) is never cleared when internal
	// DisabledFunc or Close toggles on the inner table.
	host := ui.Column().Style(s.MinWidth(0), s.MinHeight(0)).DimDisabled(false)
	outerProbe := paintutil.ObserveHost(host)
	if o.StateFunc == nil && o.ColumnsFunc == nil && o.BorderlessFunc == nil {
		host.Children(func() {
			buildTreeTable(st, columns, cell, o, outerProbe).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		})
		return host
	}
	readBorderless, _, _ := readers.InitialBool(o.Borderless, o.BorderlessFunc)
	readState := func() *State {
		if o.StateFunc != nil {
			return o.StateFunc()
		}
		return st
	}
	var colsMemo *ui.Memo[[]ui.TableColumn]
	if o.ColumnsFunc != nil {
		colsMemo = ui.NewMemoFunc(func() []ui.TableColumn {
			return slices.Clone(o.ColumnsFunc())
		}, tableColumnsEqual)
	}
	type mountKey struct {
		state      *State
		colsVer    uint64
		borderless bool
	}
	var colsVer uint64
	if colsMemo != nil {
		first := true
		ui.WatchFunc(colsMemo.Get, func(_, _ []ui.TableColumn) {
			if first {
				first = false
				return
			}
			colsVer++
		}, nil)
	}
	host.Children(func() {
		mount.Keyed(func() mountKey {
			active := readState()
			if colsMemo != nil {
				_ = colsMemo.Get()
			}
			return mountKey{
				state:      active,
				colsVer:    colsVer,
				borderless: readBorderless(),
			}
		}, func(k mountKey) {
			if k.state == nil {
				return
			}
			cols := columns
			if colsMemo != nil {
				cols = colsMemo.Peek()
			}
			localOpts := o
			localOpts.StateFunc = nil
			localOpts.ColumnsFunc = nil
			localOpts.Borderless = k.borderless
			localOpts.BorderlessFunc = nil
			buildTreeTable(k.state, cols, cell, localOpts, outerProbe).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		})
	})
	return host
}

func buildTreeTable(st *State, columns []ui.TableColumn, cell func(id string, col int), o Options, outerProbe *paintutil.HostProbe) ui.Element {
	c := ui.Current()
	readDisabled, disabledDyn, initDisabled := readers.InitialBool(o.Disabled, o.DisabledFunc)
	readSelectable, selectableDyn, initSelectable := readers.InitialBool(o.Selectable, o.SelectableFunc)
	readReduce, reduceDyn, initReduce := readers.InitialBool(o.ReduceMotion, o.ReduceMotionFunc)
	readExpandMode := resolveExpandMode(o)
	readOnLoad := resolveOnLoad(o)
	reducedReader := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)
	activeReader := c.WindowActive()
	hiddenReader := c.WindowHidden()

	structSig := st.structSignal()
	openSig := st.openSignal()
	closedSig := st.closedSignal()
	isClosed := func() bool { return closedSig.Get() }
	isOwnDisabled := func() bool { return readDisabled() || isClosed() }

	layoutSig := o.Layout
	if layoutSig == nil {
		layoutSig = st.LayoutSignal()
	}
	sortSig := st.SortSignal()
	cursorSig := st.cursorSignal()
	revealSig := st.revealSignal()

	// Precompute initial visible items synchronously so Frame 1 mounts populated.
	initSort := sortSig.Peek()
	initItems := st.visibleItems(initSort, o.Compare, o.RetainCells)
	initStructVer := st.structSeq
	initOpenVer := st.openSeq
	itemsSig := ui.NewSignalFunc(initItems, nil).OwnedWrite()

	var tbl *ui.TableElement[treeRowItem, treeTableKey]
	var tableInView ui.Reader[bool]
	probe := outerProbe
	var tokens ui.Reader[*theme.Tokens] = theme.TokensOf()
	if probe != nil {
		tokens = probe.Tokens()
	}
	var rtlReader ui.Reader[bool]
	var pressEpoch uint64
	alive := true
	ui.OnCleanup(func() { alive = false })
	if st.hasPreparedDirty() {
		c.Post(func() {
			if alive {
				st.flushPrepared()
			}
		})
	}

	// Track mounted column-0 row containers so clicks in outer cell horizontal
	// padding strips (outside cell content boxes) still support ExpandOnRowClick
	// without intercepting child controls or double-clicking.
	mountedRows := map[treeTableKey]*mountedRowSlot{}

	isDisabledNow := func() bool {
		return st.tree.Closed() || ui.Untrack(readDisabled) || (probe != nil && probe.IsDisabledSync())
	}

	dispatchLoad := func(id string) {
		if isDisabledNow() {
			return
		}
		fn := ui.Untrack(readOnLoad)
		if fn == nil {
			return
		}
		n := st.tree.Node(id)
		if n == nil || n.Disabled {
			return
		}
		if req, ok := st.RequestChildren(id); ok {
			fn(req)
		}
	}

	expandBranch := func(key treeTableKey, open, recursive bool) {
		n := key.Row
		if isDisabledNow() || n == nil || n.ID == "" || n.Disabled || key.Notice {
			return
		}
		if !st.tree.Branch(n.ID) {
			return
		}
		if open {
			if recursive {
				var walk func(id string)
				walk = func(id string) {
					node := st.tree.Node(id)
					if node == nil || node.Disabled || !st.tree.Branch(id) {
						return
					}
					st.SetExpanded(id, true)
					if node.Status == treetablecore.LoadUnloaded {
						dispatchLoad(id)
						return
					}
					for _, childID := range node.Children {
						walk(childID)
					}
				}
				walk(n.ID)
			} else {
				st.SetExpanded(n.ID, true)
				if n.Status == treetablecore.LoadUnloaded {
					dispatchLoad(n.ID)
				}
			}
			st.markInteractiveExpand(key)
			return
		}
		st.clearRevealTarget(key)
		if recursive {
			var walk func(id string)
			walk = func(id string) {
				node := st.tree.Node(id)
				if node == nil || node.Disabled || !st.tree.Branch(id) {
					return
				}
				for _, childID := range node.Children {
					walk(childID)
				}
				st.SetExpanded(id, false)
			}
			walk(n.ID)
		} else {
			st.SetExpanded(n.ID, false)
		}
	}

	submitKey := func(key treeTableKey) {
		n := key.Row
		if isDisabledNow() || n == nil || n.ID == "" || n.Disabled {
			return
		}
		if key.Notice {
			if n.Status != treetablecore.LoadLoading {
				dispatchLoad(n.ID)
			}
			return
		}
		if st.tree.Branch(n.ID) {
			expandBranch(key, !st.isExpandedPeek(n.ID), false)
		} else if o.OnActivate != nil {
			o.OnActivate(n.ID)
		}
	}

	effectiveReduced := func() bool {
		if reducedReader.Get() || hiddenReader.Get() || !activeReader.Get() || isOwnDisabled() {
			return true
		}
		if probe != nil && probe.Get() {
			return true
		}
		if tableInView != nil && !tableInView.Get() {
			return true
		}
		return false
	}

	var colAligns []s.Alignment
	if len(columns) > 0 {
		colAligns = make([]s.Alignment, len(columns))
		for i := range columns {
			colAligns[i] = columns[i].Align
		}
	}

	renderCell := func(item treeRowItem, col int) {
		key := item.key
		n := key.Row
		if n == nil || n.ID == "" {
			return
		}
		if key.Notice {
			if col != 0 {
				return
			}
			rowID := n.ID
			depth := n.Depth + 1
			container := ui.Row().Style(
				s.MinHeight(treeCheckboxWidth),
				s.Height(s.Fill),
				s.MinWidth(0),
				s.Grow(1),
				s.Align(s.Center),
			).Level(depth + 1)
			slot := &mountedRowSlot{key: key, el: container}
			slot.place(st)
			mountedRows[key] = slot
			ui.OnCleanup(func() {
				if mountedRows[key] == slot {
					delete(mountedRows, key)
				}
			})
			attachNoticeBodyClick(container, key, &pressEpoch, st, isDisabledNow, probe, submitKey)
			container.Children(func() {
				indent := ui.Box().Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Width(float32(depth)*treeIndentDIP + paintutil.NativeSpace(tok, 4))
				})).AccessHidden(true)
				_ = indent

				body := ui.Row().Style(
					s.MinHeight(treeCheckboxWidth),
					s.Height(s.Fill),
					s.MinWidth(0),
					s.Grow(1),
					s.MarginStart(theme.SpaceInline),
					s.Gap(treeBodyGap),
					s.Align(s.Center),
				)
				attachGuides(body, key, tokens, rtlReader)
				body.Children(func() {
					if selectableDyn {
						ui.Show(readSelectable, func() {
							ui.Box().Style(s.Width(treeCheckboxWidth), s.NoShrink(true))
						})
					} else if initSelectable {
						ui.Box().Style(s.Width(treeCheckboxWidth), s.NoShrink(true))
					}
					mount.Keyed(func() treetablecore.LoadState {
						structSig.Get()
						if node := st.tree.Node(rowID); node != nil {
							return node.Status
						}
						return treetablecore.LoadReady
					}, func(status treetablecore.LoadState) {
						switch status {
						case treetablecore.LoadLoading:
							tagOpts := tagpkg.Options{
								Tone:         tagpkg.TagProcessing,
								Icon:         icons.LoaderCircle(),
								Spin:         true,
								Borderless:   true,
								ReduceMotion: initReduce,
							}
							if reduceDyn {
								tagOpts.ReduceMotionFunc = readReduce
							}
							tagpkg.Tag(func() string {
								return i18n.TextFor(i18n.ResolveLocaleIn(c), "treeTableLoading", nil)
							}, tagOpts)
						case treetablecore.LoadFailed:
							loadErrFn := func() string {
								structSig.Get()
								return st.tree.LoadError(rowID)
							}
							ui.Text(loadErrFn).Style(
								s.MinWidth(0),
								s.Grow(1),
								s.SingleLine(true),
								s.Ellipsis("…"),
								s.MaxWidth(180),
								s.Dynamic(func() s.Attr {
									tok := tokens.Get()
									return s.Of(
										s.FontSize(tok.Typography.Caption),
										s.TextColor(tok.Status.Danger.Text),
									)
								}),
							).Tooltip(loadErrFn)
							mountNoticeLoadButton(c, st, rowID, "treeTableRetry", readDisabled, initReduce, reduceDyn, readReduce, readOnLoad, probe, dispatchLoad)
						default:
							mountNoticeLoadButton(c, st, rowID, "treeTableLoad", readDisabled, initReduce, reduceDyn, readReduce, readOnLoad, probe, dispatchLoad)
						}
					})
				})
			})
			return
		}

		rowID := n.ID
		if o.RetainCells {
			// A mounted callback can outlive the snapshot backing this ID.
			rowID = strings.Clone(rowID)
		}
		bindRowDisabled := func(body ui.Element) {
			if o.RetainCells {
				body.Disabled(func() bool {
					structSig.Get()
					return n.Disabled || n.ID == ""
				})
			}
		}
		align := s.Start
		if col >= 0 && col < len(colAligns) {
			align = colAligns[col]
		}
		if col == 0 {
			container := ui.Row().Style(
				s.MinHeight(treeCheckboxWidth),
				s.Height(s.Fill),
				s.MinWidth(0),
				s.Grow(1),
				s.Align(s.Center),
			)
			slot := &mountedRowSlot{key: key, el: container}
			mountedRows[key] = slot
			ui.OnCleanup(func() {
				if mountedRows[key] == slot {
					delete(mountedRows, key)
				}
			})
			attachDataBodyClick(container, key, &pressEpoch, st, isDisabledNow, readExpandMode, probe, submitKey)
			container.Children(func() {
				slot.mountPrefix(st, o.RetainCells, func(depth int) ui.Element {
					return mountDisclosureChevron(
						c, st, key, rowID, depth, tokens, rtlReader, effectiveReduced, isDisabledNow, probe, &pressEpoch, expandBranch,
					)
				})
				body := ui.Row().Style(
					s.MinHeight(treeCheckboxWidth),
					s.Height(s.Fill),
					s.MinWidth(0),
					s.Grow(1),
					s.MarginStart(theme.SpaceInline),
					s.Gap(treeBodyGap),
					s.Justify(align),
					s.Align(s.Center),
				)
				if o.RetainCells || n.Depth > 0 {
					attachGuides(body, key, tokens, rtlReader)
				}
				bindRowDisabled(body)
				body.Children(func() {
					if selectableDyn {
						ui.Show(readSelectable, func() {
							mountRowCheckbox(c, st, rowID, readDisabled, initReduce, reduceDyn, readReduce, probe, o.OnSelectionChange)
						})
					} else if initSelectable {
						mountRowCheckbox(c, st, rowID, readDisabled, initReduce, reduceDyn, readReduce, probe, o.OnSelectionChange)
					}
					if cell != nil {
						cell(rowID, col)
					} else if o.RetainCells {
						ui.Text(func() string {
							structSig.Get()
							return n.DisplayLabel()
						}).Style(s.SingleLine(true), s.Ellipsis("…"))
					} else {
						ui.Text(n.DisplayLabel()).Style(s.SingleLine(true), s.Ellipsis("…"))
					}
				})
			})
			return
		}

		body := ui.Row().Style(
			s.MinHeight(treeCheckboxWidth),
			s.Height(s.Fill),
			s.MinWidth(0),
			s.Grow(1),
			s.Gap(treeBodyGap),
			s.Justify(align),
			s.Align(s.Center),
		)
		attachDataBodyClick(body, key, &pressEpoch, st, isDisabledNow, readExpandMode, probe, submitKey)
		bindRowDisabled(body)
		body.Children(func() {
			if cell != nil {
				cell(rowID, col)
			}
		})
	}

	tableOpts := tablepkg.Options{
		Label:                     o.Label,
		LabelFunc:                 o.LabelFunc,
		EmptyMessage:              o.EmptyMessage,
		EmptyMessageFunc:          o.EmptyMessageFunc,
		ReduceMotionFunc:          effectiveReduced,
		SubtleSelection:           true,
		HideSortColumnSurface:     o.HideSortColumnSurface,
		HideSortColumnSurfaceFunc: o.HideSortColumnSurfaceFunc,
		Layout:                    layoutSig,
		Sort:                      sortSig,
		Borderless:                o.Borderless,
		HeaderCell: func(el ui.Element, col int) {
			if col == 0 {
				el.Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					start := paintutil.NativeSpace(tok, 2.5) + paintutil.NativeSpace(tok, 4) + theme.SpaceInline
					if readSelectable() {
						start += treeCheckboxWidth + treeBodyGap
					}
					return s.PaddingStart(start)
				}))
			}
		},
	}

	tbl = tablepkg.Table(itemsSig, func(it treeRowItem) treeTableKey { return it.key }, columns, renderCell, tableOpts)
	tbl.Element.Role(ui.RoleTreeGrid)
	tbl.RowHeight(treeRowHeightDIP)
	tbl.Rows.KeepOffset(true)
	tbl.Rows.Select(cursorSig)
	tbl.RowLabel(func(it treeRowItem) string {
		key := it.key
		if key.Row == nil {
			return ""
		}
		if key.Notice {
			loc := i18n.ResolveLocaleIn(c)
			prefix := key.Row.DisplayLabel() + " · "
			switch key.Row.Status {
			case treetablecore.LoadLoading:
				return prefix + i18n.TextFor(loc, "treeTableLoading", nil)
			case treetablecore.LoadFailed:
				return prefix + key.Row.Message
			default:
				return prefix + i18n.TextFor(loc, "treeTableLoad", nil)
			}
		}
		return key.Row.DisplayLabel()
	})

	tableInView = tbl.Element.InView(ui.InViewOptions{})
	if probe == nil {
		probe = paintutil.NewHostProbe(true, isOwnDisabled, nil)
		probe.Attach(tbl.Element)
		tokens = probe.Tokens()
	}
	rtlReader = mount.WatchRTL(c, tbl.Element)

	if disabledDyn {
		tbl.Element.Disabled(func() bool { return readDisabled() || isClosed() })
	} else {
		tbl.Element.Disabled(func() bool { return initDisabled || isClosed() })
	}

	// Keep press epoch invalidated when table becomes disabled or closed so
	// stale press releases never mutate state.
	ui.Watch(func() bool {
		return isOwnDisabled() || (probe != nil && probe.Get())
	}, func(dis, prev bool) {
		if dis && !prev {
			pressEpoch++
		}
	})

	// Handle single clicks landing in the outer 10px cell horizontal padding
	// strips (outside column-0 container bounds) so the entire row width obeys
	// ExpandOnRowClick without intercepting embedded buttons or checkboxes.
	var marginPressKey treeTableKey
	var marginPressTicket uint64
	var marginPressArmed bool
	rowKeyForOuterStrip := func(winX, winY float32) (treeTableKey, bool) {
		rowsBounds := tbl.Rows.Bounds()
		if winX < rowsBounds.X || winX > rowsBounds.X+rowsBounds.W {
			return treeTableKey{}, false
		}
		for _, slot := range mountedRows {
			if !slot.el.Valid() {
				continue
			}
			b := slot.el.Bounds()
			if b.H <= 0 || winY < b.Y || winY > b.Y+b.H {
				continue
			}
			// Only handle outer horizontal padding outside col-0 container on the
			// start edge (and trailing blank strip past the last column).
			if winX < b.X {
				return slot.key, true
			}
		}
		return treeTableKey{}, false
	}
	tbl.Rows.ObserveInput(func(ev ui.InputEvent) {
		if !alive {
			return
		}
		switch ev.Kind {
		case ui.InputKeyDown:
			marginPressArmed = false
		case ui.InputPointerDown:
			if ev.Button != 0 || ev.Clicks != 1 || ev.Mods != 0 || isDisabledNow() {
				marginPressArmed = false
				return
			}
			wx, wy := tbl.Rows.LocalToWindow(ev.X, ev.Y)
			if key, ok := rowKeyForOuterStrip(wx, wy); ok {
				marginPressKey = key
				marginPressTicket = pressEpoch
				marginPressArmed = true
			} else {
				marginPressArmed = false
			}
		case ui.InputPointerUp:
			if ev.Button != 0 {
				marginPressArmed = false
				return
			}
			armed := marginPressArmed
			key := marginPressKey
			ticket := marginPressTicket
			marginPressArmed = false
			if !armed || ev.Canceled || ticket != pressEpoch || isDisabledNow() || key.Row == nil || key.Row.Disabled {
				return
			}
			wx, wy := tbl.Rows.LocalToWindow(ev.X, ev.Y)
			upKey, ok := rowKeyForOuterStrip(wx, wy)
			if !ok || upKey != key {
				return
			}
			if key.Notice || ui.Untrack(readExpandMode) == ExpandOnRowClick {
				submitKey(key)
			}
		}
	})

	// Synchronize flattened visible rows reactively whenever structure, sort, or
	// open disclosures change. Reentrant Compare->ReplaceRows is bounded inside
	// State.prepareOrder; accumulated subscriber changes flush in one batch once
	// the outermost sort finishes without re-triggering a sort storm.
	type visibleInputs struct {
		structVer uint64
		openVer   uint64
		sort      ui.SortOrder
	}
	lastRendered := visibleInputs{
		structVer: initStructVer,
		openVer:   initOpenVer,
		sort:      initSort,
	}
	firstSync := true
	readers.WatchSnapshot(func() visibleInputs {
		return visibleInputs{
			structVer: structSig.Get(),
			openVer:   openSig.Get(),
			sort:      sortSig.Get(),
		}
	}, func(next, _ visibleInputs) {
		if !alive {
			return
		}
		if firstSync {
			firstSync = false
			return
		}
		if next == lastRendered {
			return
		}
		pressEpoch++
		generation := st.tree.Generation()
		items := st.visibleItems(next.sort, o.Compare, o.RetainCells)
		// PositionInSet takes concrete values. A sort or an insertion can
		// move a surviving row without running its cell builder again.
		if generation != st.tree.Generation() && (o.RetainCells || next.sort != lastRendered.sort) {
			for _, slot := range mountedRows {
				slot.place(st)
			}
		}
		lastRendered = visibleInputs{
			structVer: st.structSeq,
			openVer:   st.openSeq,
			sort:      next.sort,
		}
		itemsSig.Set(items)
		st.flushPrepared()
	})

	// Reveal the first child of an interactively expanded branch without
	// disturbing scroll position on programmatic expansion.
	ui.Watch(revealSig.Get, func(seq, prev uint64) {
		if !alive || seq == prev {
			return
		}
		key := st.revealChildOf
		if key.Row == nil || isDisabledNow() {
			st.revealChildOf = treeTableKey{}
			return
		}
		st.revealChildOf = treeTableKey{}
		if !st.open.Has(key) {
			return
		}
		if parentIdx := st.tree.VisibleIndex(key, &st.open); parentIdx >= 0 && len(st.tree.ChildrenOrder(key)) > 0 {
			tbl.Rows.Reveal(parentIdx+1, 0, treeRowHeightDIP)
		}
	})

	// Handle double-click activation on bare row padding (outside body).
	// Ignore bubbled Enter from focused embedded controls inside a cell.
	tbl.Rows.OnActivate(func(it treeRowItem) {
		if !ui.Untrack(tbl.Rows.Focused) {
			return
		}
		submitKey(it.key)
	})

	// Handle tree keyboard navigation and checkbox shortcuts when focus sits
	// directly on the list element, leaving embedded controls undisturbed.
	tbl.Rows.OnKey(func(ev ui.KeyEvent) bool {
		if !ui.Untrack(tbl.Rows.Focused) {
			return false
		}
		if isDisabledNow() {
			return false
		}
		cur := st.currentKeyPeek()
		switch ev.Key {
		case ui.KeyEnter:
			if ev.Mods == 0 && cur.Row != nil && cur.Row.ID != "" {
				submitKey(cur)
				return true
			}
		case ui.KeySpace:
			if ev.Mods == 0 && ui.Untrack(readSelectable) {
				if id := ui.Untrack(st.CurrentID); id != "" && st.CanSelect(id) {
					st.SetChecked(id, st.CheckState(id) != ui.CheckOn)
					if o.OnSelectionChange != nil {
						o.OnSelectionChange()
					}
					return true
				}
			}
		case ui.KeyA:
			if ev.Mods == ui.Cmd && ui.Untrack(readSelectable) && st.HasSelectableRows() {
				st.SetAllChecked(st.AllCheckState() != ui.CheckOn)
				if o.OnSelectionChange != nil {
					o.OnSelectionChange()
				}
				return true
			}
		case ui.KeyRight, ui.KeyLeft:
			if ev.Mods != 0 && ev.Mods != treeAllMod() {
				return false
			}
			if cur.Row == nil || cur.Row.ID == "" {
				return false
			}
			rtl := rtlReader.Peek()
			isExpandKey := (ev.Key == ui.KeyRight && !rtl) || (ev.Key == ui.KeyLeft && rtl)
			recursive := ev.Mods == treeAllMod()
			if isExpandKey {
				if cur.Notice || cur.Row.Disabled || !st.tree.Branch(cur.Row.ID) {
					return false
				}
				if !st.isExpandedPeek(cur.Row.ID) || recursive {
					expandBranch(cur, true, recursive)
					return true
				}
				if kids := st.tree.ChildrenOrder(cur); len(kids) > 0 {
					st.setCursor(kids[0])
					if idx := st.tree.VisibleIndex(kids[0], &st.open); idx >= 0 {
						tbl.Rows.ScrollTo(idx, 0)
					}
					return true
				}
				return false
			}
			// Collapse key.
			if !cur.Notice && st.tree.Branch(cur.Row.ID) && st.isExpandedPeek(cur.Row.ID) {
				if !cur.Row.Disabled {
					expandBranch(cur, false, recursive)
				}
				return true
			}
			var parentKey treeTableKey
			if cur.Notice {
				parentKey = treeTableKey{Row: cur.Row}
			} else if cur.Row.Parent != "" {
				if pn := st.tree.Node(cur.Row.Parent); pn != nil {
					parentKey = treeTableKey{Row: pn}
				}
			}
			if parentKey.Row != nil {
				st.setCursor(parentKey)
				if idx := st.tree.VisibleIndex(parentKey, &st.open); idx >= 0 {
					tbl.Rows.ScrollTo(idx, 0)
				}
				return true
			}
		}
		return false
	})

	return tbl.Element
}

func attachGuides(body ui.Element, key treeTableKey, tokens ui.Reader[*theme.Tokens], rtlReader ui.Reader[bool]) {
	if !body.Valid() {
		return
	}
	body.Draw(func(p *ui.Painter, r ui.Rect) {
		depth := key.Row.Depth
		if key.Notice {
			depth++
		}
		if depth == 0 {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		color := paintutil.Color(p.Theme(), tok.Border.Hairline)
		arrowW := paintutil.NativeSpace(tok, 4)
		rtl := rtlReader != nil && rtlReader.Peek()
		left := r.X - theme.SpaceInline - arrowW/2 - float32(depth)*treeIndentDIP
		for level := range depth {
			x := left + float32(level)*treeIndentDIP
			if rtl {
				x = r.X + r.W + theme.SpaceInline + arrowW/2 + float32(depth-level)*treeIndentDIP
			}
			p.Line(x, r.Y, x, r.Y+r.H, 1, color)
		}
	})
}

func mountDisclosureChevron(
	c *ui.Context,
	st *State,
	key treeTableKey,
	rowID string,
	depth int,
	tokens ui.Reader[*theme.Tokens],
	rtlReader ui.Reader[bool],
	effectiveReduced func() bool,
	isDisabledNow func() bool,
	probe *paintutil.HostProbe,
	pressEpoch *uint64,
	expandBranch func(key treeTableKey, open, recursive bool),
) ui.Element {
	n := key.Row
	arrow := ui.Box().Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
		aw := paintutil.NativeSpace(tokens.Get(), 4)
		return s.Size(s.Px(aw), s.Px(aw))
	}))

	if !st.tree.Branch(rowID) {
		arrow.AccessHidden(true)
		return ui.Element{}
	}

	structSig := st.structSignal()
	openSig := st.openSignal()
	cursorSig := st.cursorSignal()
	arrow.Role(ui.RoleDisclosure).
		Level(depth + 1).
		Expanded(func() bool {
			openSig.Get()
			return st.isExpandedPeek(rowID)
		}).
		Label(func() string {
			structSig.Get()
			openSig.Get()
			loc := i18n.ResolveLocaleIn(c)
			verbKey := "settingsExpand"
			if st.isExpandedPeek(rowID) {
				verbKey = "settingsCollapse"
			}
			return i18n.TextFor(loc, verbKey, nil) + " " + st.tree.Label(rowID)
		})
	if n.Disabled {
		arrow.Disabled(true)
	}

	initOpen := float32(0)
	if st.isExpandedPeek(rowID) {
		initOpen = 1
	}
	turn := ui.NewAnimated(initOpen, motion.DisclosureTurn())
	arrowInView := arrow.InView(ui.InViewOptions{})
	alive := true
	ui.OnCleanup(func() { alive = false })

	type chevronState struct {
		open     bool
		reduced  bool
		selected bool
		rtl      bool
	}
	first := true
	readers.WatchSnapshot(func() chevronState {
		openSig.Get()
		return chevronState{
			open:     st.isExpandedPeek(rowID),
			reduced:  effectiveReduced() || n.Disabled || !arrowInView.Get(),
			selected: cursorSig.Get() == key,
			rtl:      rtlReader != nil && rtlReader.Get(),
		}
	}, func(next, prev chevronState) {
		if !alive {
			return
		}
		target := float32(0)
		if next.open {
			target = 1
		}
		if first {
			first = false
			turn.Jump(target)
			return
		}
		if (next.selected != prev.selected || next.rtl != prev.rtl) && arrow.Valid() {
			arrow.Repaint()
		}
		if next.reduced {
			turn.Jump(target)
			return
		}
		if next.open != prev.open {
			turn.Set(target)
		}
	})
	ui.Watch(turn.Get, func(_, _ float32) {
		if alive && arrow.Valid() {
			arrow.Repaint()
		}
	})

	arrow.Draw(func(p *ui.Painter, r ui.Rect) {
		if !st.tree.Branch(rowID) {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		ink := tok.Text.Muted
		if st.currentKeyPeek() == key {
			ink = tok.Selection.Text
		}
		if n.Disabled || p.Disabled() {
			ink = tok.Disabled.Icon
		}
		ink = paintutil.Color(p.Theme(), ink)
		rtl := rtlReader != nil && rtlReader.Peek()
		p.StrokePath(disclosureChevronPath(r, turn.Peek(), rtl), 1.5, ink)
	})

	releaseBlocked := mount.GuardSelfRelease(arrow, probe)
	var pressTicket uint64
	var pressMods ui.Modifiers
	var pressValid bool
	var clearSeq uint64

	arrow.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			clearSeq++
			if ev.Button != 0 {
				pressValid = false
				return
			}
			if isDisabledNow() || n.Disabled {
				pressValid = false
				return
			}
			pressTicket = *pressEpoch
			pressMods = ev.Mods
			pressValid = true
		case ui.PointerRelease:
			if ev.Button != 0 {
				pressValid = false
				return
			}
			clearSeq++
			seq := clearSeq
			c.Post(func() {
				if alive && clearSeq == seq {
					pressValid = false
				}
			})
		case ui.PointerCancel:
			clearSeq++
			pressValid = false
		}
	})

	arrow.OnClick(func() {
		hasPress := pressValid
		ticket := pressTicket
		mods := pressMods
		pressValid = false
		clearSeq++
		if releaseBlocked() || isDisabledNow() || n.Disabled {
			return
		}
		if hasPress && ticket != *pressEpoch {
			return
		}
		expandBranch(key, !st.isExpandedPeek(rowID), hasPress && mods&treeAllMod() != 0)
	})
	return arrow
}

func attachDataBodyClick(
	body ui.Element,
	key treeTableKey,
	pressEpoch *uint64,
	st *State,
	isDisabledNow func() bool,
	readExpandMode func() RowExpandMode,
	probe *paintutil.HostProbe,
	submitKey func(treeTableKey),
) {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	releaseBlocked := mount.GuardSelfRelease(body, probe)
	var pressTicket uint64
	var pressClicks int
	var pressValid bool
	var clearSeq uint64

	body.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			clearSeq++
			if ev.Button != 0 {
				pressValid = false
				return
			}
			if isDisabledNow() {
				pressValid = false
				return
			}
			st.setCursor(key)
			pressTicket = *pressEpoch
			pressClicks = ev.Clicks
			pressValid = true
		case ui.PointerRelease:
			if ev.Button != 0 {
				pressValid = false
				return
			}
			clearSeq++
			seq := clearSeq
			c.Post(func() {
				if alive && clearSeq == seq {
					pressValid = false
				}
			})
		case ui.PointerCancel:
			clearSeq++
			pressValid = false
		}
	})

	body.OnClick(func() {
		valid := pressValid && pressTicket == *pressEpoch
		clicks := pressClicks
		pressValid = false
		clearSeq++
		if !valid || releaseBlocked() || isDisabledNow() || key.Row == nil || key.Row.Disabled {
			return
		}
		if ui.Untrack(readExpandMode) == ExpandOnRowClick || clicks >= 2 {
			submitKey(key)
		}
	})
}

func attachNoticeBodyClick(
	body ui.Element,
	key treeTableKey,
	pressEpoch *uint64,
	st *State,
	isDisabledNow func() bool,
	probe *paintutil.HostProbe,
	submitKey func(treeTableKey),
) {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	releaseBlocked := mount.GuardSelfRelease(body, probe)
	var pressTicket uint64
	var pressValid bool
	var clearSeq uint64

	body.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			clearSeq++
			if ev.Button != 0 {
				pressValid = false
				return
			}
			if isDisabledNow() {
				pressValid = false
				return
			}
			st.setCursor(key)
			pressTicket = *pressEpoch
			pressValid = true
		case ui.PointerRelease:
			if ev.Button != 0 {
				pressValid = false
				return
			}
			clearSeq++
			seq := clearSeq
			c.Post(func() {
				if alive && clearSeq == seq {
					pressValid = false
				}
			})
		case ui.PointerCancel:
			clearSeq++
			pressValid = false
		}
	})

	body.OnClick(func() {
		valid := pressValid && pressTicket == *pressEpoch
		pressValid = false
		clearSeq++
		if !valid || releaseBlocked() || isDisabledNow() || key.Row == nil || key.Row.Disabled {
			return
		}
		submitKey(key)
	})
}

func mountNoticeLoadButton(
	c *ui.Context,
	st *State,
	rowID string,
	i18nKey string,
	readDisabled func() bool,
	initReduce bool,
	reduceDyn bool,
	readReduce func() bool,
	readOnLoad func() func(TreeTableRequest),
	probe *paintutil.HostProbe,
	dispatchLoad func(string),
) {
	structSig := st.structSignal()
	closedSig := st.closedSignal()
	isBtnDisabled := func() bool {
		if readDisabled() || closedSig.Get() || readOnLoad() == nil {
			return true
		}
		structSig.Get()
		n := st.tree.Node(rowID)
		return n == nil || n.Disabled
	}
	btnStyle := button.Style{
		Size:         button.Small,
		DisabledFunc: isBtnDisabled,
		ReduceMotion: initReduce,
	}
	if reduceDyn {
		btnStyle.ReduceMotionFunc = readReduce
	}
	btn := button.Button(func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), i18nKey, nil)
	}, button.Options{
		Style: btnStyle,
	}).Style(s.NoShrink(true))

	releaseBlocked := mount.GuardSelfRelease(btn, probe)
	run := func() {
		if releaseBlocked() || ui.Untrack(isBtnDisabled) || (probe != nil && probe.IsDisabledSync()) {
			return
		}
		dispatchLoad(rowID)
	}
	btn.OnClick(run)
	btn.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods == 0 && ev.Key == ui.KeyEnter && ui.Untrack(btn.Focused) {
			if !ui.Untrack(isBtnDisabled) && (probe == nil || !probe.IsDisabledSync()) {
				dispatchLoad(rowID)
			}
			return true
		}
		return false
	})
}

func mountRowCheckbox(
	c *ui.Context,
	st *State,
	rowID string,
	readDisabled func() bool,
	initReduce bool,
	reduceDyn bool,
	readReduce func() bool,
	probe *paintutil.HostProbe,
	onSelectionChange func(),
) {
	structSig := st.structSignal()
	checkSig := st.checkSignal()
	stateMemo := ui.NewMemo(func() ui.CheckState {
		checkSig.Get()
		return toUICheck(st.tree.CheckState(rowID))
	})
	canSelectMemo := ui.NewMemo(func() bool {
		checkSig.Get()
		return !readDisabled() && st.tree.CanSelect(rowID)
	})
	cbOpts := checkbox.Options{
		LabelFunc: func() string {
			structSig.Get()
			name := st.tree.Label(rowID)
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "treeTableSelectRow", map[string]any{"name": name})
		},
		HideLabel: true,
		DisabledFunc: func() bool {
			return !canSelectMemo.Get()
		},
		ReduceMotion: initReduce,
	}
	if reduceDyn {
		cbOpts.ReduceMotionFunc = readReduce
	}
	cb := checkbox.CheckboxState(stateMemo, cbOpts)
	releaseBlocked := mount.GuardSelfRelease(cb, probe)
	cb.OnClick(func() {
		if releaseBlocked() || !ui.Untrack(canSelectMemo.Get) || (probe != nil && probe.IsDisabledSync()) {
			return
		}
		next := ui.Untrack(stateMemo.Get) != ui.CheckOn
		st.SetChecked(rowID, next)
		if onSelectionChange != nil {
			onSelectionChange()
		}
	})
}
