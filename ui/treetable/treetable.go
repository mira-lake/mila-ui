package treetable

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/treetablecore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	tablepkg "github.com/mira-lake/mila-ui/ui/table"
	tagpkg "github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	treeIndentDIP       float32 = 20
	treeRowHeightDIP    float32 = 40
	treeCheckboxWidth   float32 = 28
	treeBodyGap         float32 = 8
	treeCellPadXDIP     float32 = 10
	treeMinContentWidth float32 = 60
)

var (
	treeRowContainerStyle = s.Of(
		s.MinHeight(treeCheckboxWidth),
		s.Height(s.Fill),
		s.MinWidth(0),
		s.Grow(1),
		s.Align(s.Center),
		s.HitSlopStart(treeCellPadXDIP),
		s.HitSlopEnd(treeCellPadXDIP),
	)
	treeCol0BodyStyle = s.Of(
		s.MinHeight(treeCheckboxWidth),
		s.Height(s.Fill),
		s.MinWidth(0),
		s.Grow(1),
		s.MarginStart(theme.SpaceInline),
		s.Gap(treeBodyGap),
		s.Align(s.Center),
	)
	treeColBodyStyle = s.Of(
		s.MinHeight(treeCheckboxWidth),
		s.Height(s.Fill),
		s.MinWidth(0),
		s.Grow(1),
		s.Gap(treeBodyGap),
		s.Align(s.Center),
		s.HitSlopStart(treeCellPadXDIP),
		s.HitSlopEnd(treeCellPadXDIP),
	)
)

func maxTreeDepthForInnerWidth(innerW, arrowW float32, selectable bool) int {
	if innerW <= 0 {
		return 0
	}
	reserved := arrowW + theme.SpaceInline + treeMinContentWidth
	if selectable {
		reserved += treeCheckboxWidth + treeBodyGap
	}
	avail := innerW - reserved
	if avail < treeIndentDIP {
		return 0
	}
	return int(avail / treeIndentDIP)
}

func clampTreeDepth(depth, maxDepth int) int {
	if depth <= 0 {
		return 0
	}
	if maxDepth >= 0 && depth > maxDepth {
		return maxDepth
	}
	return depth
}

// RowExpandMode selects how pointer single-clicks and double-clicks on a row
// toggle branches and activate leaves. Zero value is ExpandOnRowClick for
// compatibility.
type RowExpandMode uint8

const (
	// ExpandOnRowClick activates on the first click of a row (expanding or
	// collapsing a branch, or calling Options.OnActivate on a leaf) and ignores
	// follow-up clicks (clicks >= 2) within the same double-click gesture so a
	// double-click does not toggle a branch back closed or fire OnActivate twice.
	// Disclosure chevrons and keyboard (Enter / Left / Right) also toggle branches.
	ExpandOnRowClick RowExpandMode = iota
	// ExpandOnChevronOrDoubleClick moves row selection on single-click without
	// toggling branches or invoking Options.OnActivate; double-clicking a row
	// toggles a branch or calls Options.OnActivate once on a leaf. Disclosure
	// chevrons and keyboard (Enter / Left / Right) also toggle branches.
	ExpandOnChevronOrDoubleClick
)

// Options supplies native presentation and host-owned operations.
// Compare sorts siblings only and is reevaluated on Sort/ReplaceRows/replies.
// OnLoad must dispatch this original request outside the UI thread; publish
// ReceiveChildren on the owning Window.Update. No host I/O occurs in rendering.
// Disable the tree with native Element.Disabled(...) on the returned element;
// reduced motion is inherited from theme.WithReducedMotion, motion.Adopt, and
// system preferences.
type Options struct {
	// Label names the tree table for assistive technology.
	Label prop.Text
	// EmptyMessage overrides the localized message shown for zero rows.
	EmptyMessage prop.Text
	// Selectable enables cascading three-state row checkboxes.
	Selectable prop.Bool
	// Borderless omits the outer table box border and frame so full-page
	// directory trees sit directly on the surrounding canvas.
	Borderless bool
	// HideSortColumnSurface omits the sorted column's vertical background tint
	// while keeping the native sort indicator on the header.
	HideSortColumnSurface bool
	// ExpandMode controls row pointer click and double-click behavior:
	// ExpandOnRowClick (default) activates immediately on single-click and
	// ignores follow-up clicks within the same double-click gesture;
	// ExpandOnChevronOrDoubleClick selects on single-click and activates on
	// double-click, disclosure chevron click, or keyboard.
	ExpandMode RowExpandMode
	// RetainCells keeps mounted data cells with surviving row IDs across
	// ReplaceRows and successful ReceiveChildren calls. Enable it only when
	// cells bind changing values and retire actions whose targets change.
	// Controls inside disabled rows inherit the row's disabled state in both modes.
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
	OnLoad func(Request)
	// OnSelectionChange runs after checkbox selection changes via user input.
	OnSelectionChange func()
	// OnActivate runs when a leaf row is activated via pointer (single-click in
	// ExpandOnRowClick, double-click in ExpandOnChevronOrDoubleClick) or Enter.
	OnActivate func(id string)
}

func treeAllMod() ui.Modifiers {
	if runtime.GOOS == "darwin" {
		return ui.Alt
	}
	return ui.Shift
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

// columnSource borrows static columns. For a live list the revision memo
// takes the snapshot and compares it in one pass through the reactive graph.
type columnSource struct {
	columns  []ui.TableColumn
	revision *ui.Memo[uint64]
}

func treeColumns(source readers.List[ui.TableColumn]) *columnSource {
	cols := &columnSource{columns: source.Static}
	if source.Live != nil {
		cols.revision = readers.VersionMemo(func() bool {
			next := source.Live()
			if tableColumnsEqual(cols.columns, next) {
				return false
			}
			cols.columns = append(cols.columns[:0], next...)
			return true
		})
		// Sample once at mount without suspending on a pending source.
		cols.revision.Peek()
	}
	return cols
}

// TreeTable builds a virtualized hierarchical tree grid on top of table.Table.
// The first column is the tree: indentation and disclosure chevron precede an
// optional checkbox and host-built cell content. The host cell callback receives
// original row IDs and column indexes; internal load notices never reach it.
// Bound Height or Grow on the returned element in its host layout.
// Passing a nil state or closed state returns an empty element.
func TreeTable[V ui.ListValue[ui.TableColumn]](st *State, columns V, cell func(id string, col int), o Options) ui.Element {
	if st == nil || st.tree.Closed() {
		return ui.Element{}
	}
	cols := treeColumns(readers.SplitList[ui.TableColumn](columns))
	return mountTreeTable(st, cols, cell, o, nil)
}

func mountTreeTable(
	st *State,
	source *columnSource,
	cell func(id string, col int),
	o Options,
	focusTarget *ui.Element,
) ui.Element {
	if st == nil || st.tree.Closed() {
		if focusTarget != nil {
			*focusTarget = ui.Element{}
		}
		return ui.Element{}
	}
	// Keep the publicly returned root free of internal Disabled bindings so a
	// caller chaining root.Disabled(...) is never overwritten when st.Close()
	// disables the inner table.
	host := ui.Column().Style(s.MinWidth(0), s.MinHeight(0)).DimDisabled(false)
	effDis := paintutil.EffectiveDisabled(host)
	disProbe := paintutil.DisabledProbe(host)
	tokens := paintutil.ObserveTheme(host)
	reduced := motion.Reduced()

	host.Children(func() {
		build := func(cols []ui.TableColumn) {
			buildTreeTable(st, cols, cell, o, host, disProbe, effDis, tokens, reduced, focusTarget).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		}
		if source.revision == nil {
			build(source.columns)
			return
		}
		mount.KeyedUint64(source.revision.Get, func(uint64) {
			// The mounted table keeps its own copy across source updates.
			build(append([]ui.TableColumn(nil), source.columns...))
		})
	})
	return host
}

func buildTreeTable(
	st *State,
	columns []ui.TableColumn,
	cell func(id string, col int),
	o Options,
	host ui.Element,
	disProbe ui.Element,
	effDis ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
	reducedReader ui.Reader[bool],
	focusTarget *ui.Element,
) ui.Element {
	c := ui.Current()
	showSelectable := func(build func()) {
		if o.Selectable != nil {
			ui.Show(o.Selectable, build)
		}
	}
	activeReader := c.WindowActive()
	hiddenReader := c.WindowHidden()

	structSig := st.structSignal()
	openSig := st.openSignal()
	closedSig := st.closedSignal()

	layoutSig := o.Layout
	if layoutSig == nil {
		layoutSig = st.LayoutSignal()
	}
	sortSig := st.SortSignal()
	cursorSig := st.cursorSignal()
	revealSig := st.revealSignal()

	// Precompute initial visible row keys synchronously so Frame 1 mounts populated.
	initSort := sortSig.Peek()
	if initSort.Column != "" {
		st.tree.InvalidateOrder()
		st.markVisFullRebuild()
	}
	initKeys, _ := st.visibleKeys(initSort, o.Compare)
	initStructVer := st.structSeq
	initOpenVer := st.openSeq
	lastSnapSeq := st.snapshotSeq
	itemsSig := ui.NewSignalFunc(initKeys, nil).OwnedWrite()

	var tbl *ui.TableElement[string, string]
	var tableInView ui.Reader[bool]
	var rtlReader ui.Reader[bool]
	var syncRev uint64
	lastRevSort := initSort
	currentSyncRev := func() uint64 {
		if curSort := sortSig.Peek(); curSort != lastRevSort {
			lastRevSort = curSort
			syncRev++
		}
		return st.structSeq + st.openSeq + syncRev
	}
	alive := true
	ui.OnCleanup(func() { alive = false })
	if st.hasPreparedDirty() {
		c.Post(func() {
			if alive {
				st.flushPrepared()
			}
		})
	}

	// Track mounted column-0 row slots for sibling accessibility position
	// updates, mounted-row snapshot invalidation, and trailing bare-row hit mapping.
	mountedRows := map[string]*mountedRowSlot{}
	headers := make([]ui.Element, len(columns))
	var col0Size ui.Reader[ui.Size]
	var maxIndentDepth *ui.Memo[int]
	readMaxDepth := func() int {
		if maxIndentDepth == nil {
			return -1
		}
		return maxIndentDepth.Get()
	}
	peekMaxDepth := func() int {
		if maxIndentDepth == nil {
			return -1
		}
		return maxIndentDepth.Peek()
	}

	isDisabledNow := func() bool {
		return st.tree.Closed() || effDis.Peek() || paintutil.DisabledNow(host, disProbe)
	}

	dispatchLoad := func(id string) {
		if isDisabledNow() || o.OnLoad == nil {
			return
		}
		n := st.tree.Node(id)
		if n == nil || n.Disabled {
			return
		}
		if req, ok := st.RequestChildren(id); ok {
			o.OnLoad(req)
		}
	}

	walkEnabledBranches := func(rootID string, preorder, postorder func(id string, node *treetablecore.Node) bool) {
		snapshot := st.snapshotSeq
		var walk func(id string)
		walk = func(id string) {
			// A synchronous load can move the remaining children to a new tree.
			node := st.tree.Node(id)
			if !alive || st.tree.Closed() || st.snapshotSeq != snapshot || node == nil || node.Disabled || !st.tree.Branch(id) {
				return
			}
			if preorder != nil && !preorder(id, node) {
				return
			}
			for _, childID := range node.Children {
				walk(childID)
			}
			if postorder != nil {
				postorder(id, node)
			}
		}
		walk(rootID)
	}

	expandBranch := func(key string, open, recursive bool) {
		if isDisabledNow() || key == "" || treetablecore.IsNoticeKey(key) {
			return
		}
		rowID := treetablecore.KeyRowID(key)
		n := st.tree.Node(rowID)
		if n == nil || n.Disabled || !st.tree.Branch(rowID) {
			return
		}
		if open {
			if recursive {
				walkEnabledBranches(rowID, func(id string, node *treetablecore.Node) bool {
					st.SetExpanded(id, true)
					if node.Status == treetablecore.LoadUnloaded {
						dispatchLoad(id)
						return false
					}
					return true
				}, nil)
			} else {
				st.SetExpanded(rowID, true)
				if n.Status == treetablecore.LoadUnloaded {
					dispatchLoad(rowID)
				}
			}
			st.markInteractiveExpand(key)
			return
		}
		st.clearRevealTarget(key)
		if recursive {
			walkEnabledBranches(rowID, nil, func(id string, _ *treetablecore.Node) bool {
				st.SetExpanded(id, false)
				return true
			})
		} else {
			st.SetExpanded(rowID, false)
		}
	}

	submitKey := func(key string) {
		if isDisabledNow() || key == "" {
			return
		}
		rowID := treetablecore.KeyRowID(key)
		n := st.tree.Node(rowID)
		if n == nil || n.Disabled {
			return
		}
		if treetablecore.IsNoticeKey(key) {
			if n.Status != treetablecore.LoadLoading {
				dispatchLoad(rowID)
			}
			return
		}
		if st.tree.Branch(rowID) {
			expandBranch(key, !st.isExpandedPeek(rowID), false)
		} else if o.OnActivate != nil {
			o.OnActivate(rowID)
		}
	}

	effectiveReduced := func() bool {
		if reducedReader.Get() || hiddenReader.Get() || !activeReader.Get() || closedSig.Get() || effDis.Get() {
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

	renderCell := func(tok string, col int) {
		key := treetablecore.StripTokenPrefix(tok)
		rowID := treetablecore.KeyRowID(key)
		n := st.tree.Node(rowID)
		if n == nil {
			return
		}
		if treetablecore.IsNoticeKey(key) {
			if col != 0 {
				return
			}
			depth := n.Depth + 1
			container := ui.Row().Style(treeRowContainerStyle).Level(depth + 1)
			slot := &mountedRowSlot{key: key, el: container, depth: depth}
			slot.place(st)
			mountedRows[key] = slot
			ui.OnCleanup(func() {
				if mountedRows[key] == slot {
					delete(mountedRows, key)
				}
			})
			attachGuides(container, st, key, tokens, rtlReader, peekMaxDepth, o.Selectable)
			attachRowClick(container, key, currentSyncRev, st, isDisabledNow, o.ExpandMode, submitKey)
			container.Children(func() {
				ui.Box().Style(
					s.NoShrink(true),
					s.Width(func() float32 {
						maxD := readMaxDepth()
						visDepth := clampTreeDepth(depth, maxD)
						w := float32(visDepth) * treeIndentDIP
						if maxD < 0 || depth <= maxD {
							w += paintutil.NativeSpace(tokens.Get(), 4)
						}
						return w
					}),
				).AccessHidden(true)

				body := ui.Row().Style(
					s.MinHeight(treeCheckboxWidth),
					s.Height(s.Fill),
					s.MinWidth(0),
					s.Grow(1),
					s.MarginStart(theme.SpaceInline),
					s.Gap(treeBodyGap),
					s.Align(s.Center),
				)
				body.Children(func() {
					showSelectable(func() {
						ui.Show(func() bool {
							maxD := readMaxDepth()
							return maxD < 0 || depth <= maxD
						}, func() {
							ui.Box().Style(s.Width(treeCheckboxWidth), s.NoShrink(true))
						})
					})
					mount.KeyedInt(func() int {
						structSig.Get()
						if node := st.tree.Node(rowID); node != nil {
							return int(node.Status)
						}
						return int(treetablecore.LoadReady)
					}, func(raw int) {
						switch treetablecore.LoadState(raw) {
						case treetablecore.LoadLoading:
							loaderIcon := icons.LoaderCircle()
							tagpkg.Tag(i18n.Live(c, "treeTableLoading"), tagpkg.Options{
								Tone:       func() tagpkg.Tone { return tagpkg.Processing },
								Icon:       func() *ui.SVG { return loaderIcon },
								Spin:       prop.True,
								Borderless: true,
							})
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
								paintutil.DangerCaption(tokens),
							).Tooltip(loadErrFn)
							mountNoticeLoadButton(c, st, rowID, "treeTableRetry", o.OnLoad != nil, dispatchLoad)
						default:
							mountNoticeLoadButton(c, st, rowID, "treeTableLoad", o.OnLoad != nil, dispatchLoad)
						}
					})
				})
			})
			return
		}

		align := s.Start
		if col >= 0 && col < len(colAligns) {
			align = colAligns[col]
		}
		bindRowDisabled := func(body ui.Element) {
			if o.RetainCells {
				body.Disabled(func() bool {
					structSig.Get()
					cur := st.tree.Node(rowID)
					return cur == nil || cur.Disabled
				})
				return
			}
			if n.Disabled {
				body.Disabled(true)
			}
		}
		if col == 0 {
			container := ui.Row().Style(treeRowContainerStyle)
			slot := &mountedRowSlot{key: key, el: container}
			mountedRows[key] = slot
			ui.OnCleanup(func() {
				if mountedRows[key] == slot {
					delete(mountedRows, key)
				}
			})
			if o.RetainCells || n.Depth > 0 {
				attachGuides(container, st, key, tokens, rtlReader, peekMaxDepth, o.Selectable)
			}
			attachRowClick(container, key, currentSyncRev, st, isDisabledNow, o.ExpandMode, submitKey)
			container.Children(func() {
				slot.mountPrefix(st, o.RetainCells, readMaxDepth, peekMaxDepth, func(depth int) ui.Element {
					return mountDisclosureChevron(
						c, st, key, rowID, depth, tokens, rtlReader, effectiveReduced, isDisabledNow, currentSyncRev, expandBranch,
					)
				})
				body := ui.Row().Style(treeCol0BodyStyle, s.Justify(align))
				bindRowDisabled(body)
				body.Children(func() {
					showSelectable(func() {
						mountRowCheckbox(c, st, rowID, o.OnSelectionChange)
					})
					if cell != nil && !st.tree.Closed() {
						cell(rowID, col)
					} else if o.RetainCells {
						ui.Text(func() string {
							structSig.Get()
							return st.tree.Node(rowID).DisplayLabel()
						}).Style(s.SingleLine(true), s.Ellipsis("…"))
					} else {
						ui.Text(n.DisplayLabel()).Style(s.SingleLine(true), s.Ellipsis("…"))
					}
				})
			})
			return
		}

		body := ui.Row().Style(treeColBodyStyle, s.Justify(align))
		attachRowClick(body, key, currentSyncRev, st, isDisabledNow, o.ExpandMode, submitKey)
		bindRowDisabled(body)
		body.Children(func() {
			if cell != nil && !st.tree.Closed() {
				cell(rowID, col)
			}
		})
	}

	tableOpts := tablepkg.Options{
		Label:                 o.Label,
		EmptyMessage:          o.EmptyMessage,
		SubtleSelection:       prop.True,
		HideSortColumnSurface: prop.Flag(o.HideSortColumnSurface),
		Layout:                layoutSig,
		Sort:                  sortSig,
		Borderless:            o.Borderless,
		HeaderCell: func(el ui.Element, col int) {
			if col >= 0 && col < len(headers) {
				headers[col] = el
			}
			if col == 0 {
				col0Size = el.Size()
				el.Style(s.PaddingStart(func() float32 {
					tok := tokens.Get()
					start := paintutil.NativeSpace(tok, 2.5) + paintutil.NativeSpace(tok, 4) + theme.SpaceInline
					if prop.ReadBool(o.Selectable) {
						start += treeCheckboxWidth + treeBodyGap
					}
					return start
				}))
			}
		},
	}

	tbl = tablepkg.Table(itemsSig, treetablecore.StripTokenPrefix, columns, renderCell, tableOpts)
	if len(columns) > 0 {
		col0Spec := columns[0]
		col0ID := col0Spec.ID
		if col0ID == "" {
			col0ID = col0Spec.Title
		}
		maxIndentDepth = ui.NewMemo(func() int {
			colW := float32(0)
			if col0Size != nil {
				colW = col0Size.Get().Width
			}
			if colW <= 0 {
				if layoutSig != nil && !col0Spec.Fixed {
					if saved, ok := layoutSig.Get().Widths[col0ID]; ok && saved > 0 {
						colW = saved
					}
				}
				if colW <= 0 && col0Spec.Width > 0 {
					colW = col0Spec.Width
				}
			}
			if colW <= 0 {
				return -1
			}
			tok := tokens.Get()
			arrowW := paintutil.NativeSpace(tok, 4)
			return maxTreeDepthForInnerWidth(colW-2*treeCellPadXDIP, arrowW, prop.ReadBool(o.Selectable))
		})
	}
	if focusTarget != nil {
		rowsEl := tbl.Rows.Element
		*focusTarget = rowsEl
		ui.OnCleanup(func() {
			if *focusTarget == rowsEl {
				*focusTarget = ui.Element{}
			}
		})
	}
	tbl.Element.Role(ui.RoleTreeGrid)
	tbl.RowHeight(treeRowHeightDIP)
	tbl.Rows.KeepOffset(true)
	tbl.KeepScrollbars(true)
	tbl.Rows.Select(cursorSig)
	tbl.RowLabel(func(tok string) string {
		key := treetablecore.StripTokenPrefix(tok)
		n := st.tree.Node(treetablecore.KeyRowID(key))
		if n == nil {
			return ""
		}
		if treetablecore.IsNoticeKey(key) {
			loc := i18n.ResolveLocaleIn(c)
			prefix := n.DisplayLabel() + " · "
			switch n.Status {
			case treetablecore.LoadLoading:
				return prefix + i18n.TextFor(loc, "treeTableLoading", nil)
			case treetablecore.LoadFailed:
				return prefix + n.Message
			default:
				return prefix + i18n.TextFor(loc, "treeTableLoad", nil)
			}
		}
		return n.DisplayLabel()
	})

	tableInView = tbl.Element.InView(ui.InViewOptions{})
	rtlReader = mount.WatchRTL(c, tbl.Element)
	tbl.Element.Disabled(closedSig.Get)

	// Invalidate in-flight pointer activations when table closes or becomes disabled.
	readers.WatchBool(func() bool {
		return closedSig.Get() || effDis.Get()
	}, func(dis, prev bool) {
		if dis && !prev {
			syncRev++
		}
	})

	// Synchronize flattened visible rows reactively whenever structure, sort, or
	// open disclosures change.
	type syncSnap struct {
		sv uint64
		ov uint64
		so ui.SortOrder
	}
	initSnap := syncSnap{sv: initStructVer, ov: initOpenVer, so: initSort}
	readers.WatchAny(func() any {
		return syncSnap{
			sv: structSig.Get(),
			ov: openSig.Get(),
			so: sortSig.Get(),
		}
	}, func(nextRaw, prevRaw any) {
		// A final replacement can still be waiting for publication at Close.
		if !alive || (st.tree.Closed() && st.snapshotSeq == lastSnapSeq) {
			return
		}
		next := nextRaw.(syncSnap)
		if prevRaw == nil && next == initSnap {
			return
		}
		generation := st.tree.Generation()
		nextSort := sortSig.Peek()
		items, changed := st.visibleKeys(nextSort, o.Compare)
		if st.snapshotSeq != lastSnapSeq && len(mountedRows) > 0 {
			stampedItems, stamped := st.stampVisibleKeys(st.snapshotPrefix(), func(yield func(treetablecore.Key) bool) {
				for k := range mountedRows {
					if o.RetainCells && !treetablecore.IsNoticeKey(k) {
						continue
					}
					if !yield(k) {
						return
					}
				}
			}, !changed)
			if stamped {
				items = stampedItems
				changed = true
			}
		}
		lastSnapSeq = st.snapshotSeq
		if changed {
			itemsSig.Set(items)
		}
		// PositionInSet takes concrete values. Any published sibling order or
		// notice change updates surviving mounted rows regardless of RetainCells.
		if generation != st.tree.Generation() {
			for _, slot := range mountedRows {
				slot.place(st)
			}
		}
		st.flushPrepared()
	})

	// Reveal the first child of an interactively expanded branch without
	// disturbing scroll position on programmatic expansion.
	readers.WatchUint64(revealSig.Get, func(seq, prev uint64) {
		if !alive || seq == prev {
			return
		}
		key := st.revealChildOf
		st.revealChildOf = ""
		if key == "" || isDisabledNow() || !st.open.Has(key) {
			return
		}
		if parentIdx := st.visibleIndex(key); parentIdx >= 0 && len(st.tree.ChildrenOrder(key)) > 0 {
			tbl.Rows.Reveal(parentIdx+1, 0, treeRowHeightDIP)
		}
	})

	if maxIndentDepth != nil {
		readers.WatchInt(maxIndentDepth.Get, func(next, prev int) {
			if !alive || next == prev {
				return
			}
			var restamp []string
			for k, slot := range mountedRows {
				if slot.depth <= 0 {
					continue
				}
				if clampTreeDepth(slot.depth, next) != clampTreeDepth(slot.depth, prev) {
					if slot.el.Valid() {
						slot.el.Repaint()
					}
					if slot.staticIndent {
						restamp = append(restamp, k)
					}
				}
			}
			if len(restamp) > 0 {
				prefix := st.nextIndentPrefix()
				if items, changed := st.stampVisibleKeys(prefix, func(yield func(treetablecore.Key) bool) {
					for _, k := range restamp {
						if !yield(k) {
							return
						}
					}
				}, true); changed {
					itemsSig.Set(items)
				}
			}
		})
	}

	// Handle double-click activation on bare row padding (outside body) in
	// ExpandOnChevronOrDoubleClick mode. ExpandOnRowClick and notice rows
	// already activate on click 1; Enter is handled directly in tbl.Rows.OnKey.
	tbl.Rows.OnActivate(func(tok string) {
		if !ui.Untrack(tbl.Rows.Focused) {
			return
		}
		key := treetablecore.StripTokenPrefix(tok)
		if o.ExpandMode == ExpandOnRowClick || treetablecore.IsNoticeKey(key) {
			return
		}
		submitKey(key)
	})

	// Handle single-clicks on trailing bare row space past the last column
	// without intercepting in-column controls, cell clicks, scrollbars, or
	// header divider drags.
	trailingRowAt := func(rowsX, rowsY float32) string {
		rowsRect := tbl.Rows.Element.Bounds()
		if rowsRect.W <= 0 || rowsRect.H <= 0 {
			return ""
		}
		if tbl.Rows.ContentHeight() > rowsRect.H {
			barW := paintutil.NativeSpace(tokens.Peek(), 3.5)
			if rtlReader != nil && rtlReader.Peek() {
				if rowsX < barW {
					return ""
				}
			} else if rowsX > rowsRect.W-barW {
				return ""
			}
		}
		winX, winY := rowsRect.X+rowsX, rowsRect.Y+rowsY
		for _, hdr := range headers {
			if !hdr.Valid() {
				continue
			}
			hb := hdr.Bounds()
			if hb.W > 0 && winX >= hb.X && winX <= hb.X+hb.W {
				return ""
			}
		}
		for k, slot := range mountedRows {
			if !slot.el.Valid() {
				continue
			}
			rb := slot.el.Bounds()
			if rb.H > 0 && winY >= rb.Y && winY < rb.Y+rb.H {
				return k
			}
		}
		return ""
	}
	var (
		bareKey    string
		bareClicks int
		bareSync   uint64
	)
	mount.ObserveInput(tbl.Rows.Element, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			bareKey = ""
			if ev.Button != 0 || isDisabledNow() {
				return
			}
			if k := trailingRowAt(ev.X, ev.Y); k != "" {
				bareKey = k
				bareClicks = ev.Clicks
				bareSync = currentSyncRev()
			}
		case ui.InputPointerUp:
			k, clicks, sync := bareKey, bareClicks, bareSync
			bareKey = ""
			if k == "" || ev.Button != 0 || ev.Canceled || isDisabledNow() || sync != currentSyncRev() {
				return
			}
			if trailingRowAt(ev.X, ev.Y) != k {
				return
			}
			if clicks < 2 && (o.ExpandMode == ExpandOnRowClick || treetablecore.IsNoticeKey(k)) {
				submitKey(k)
			}
		}
	})

	// Handle tree keyboard navigation and checkbox shortcuts when focus sits
	// directly on the list element, leaving embedded controls undisturbed.
	tbl.Rows.OnKey(func(ev ui.KeyEvent) bool {
		if !ui.Untrack(tbl.Rows.Focused) || st.tree.Closed() {
			return false
		}
		cur := st.currentKeyPeek()
		if cur != "" && st.visibleKeyFor(cur) != cur {
			st.reconcileCursor()
			cur = st.currentKeyPeek()
		}
		switch ev.Key {
		case ui.KeyEnter:
			if ev.Mods == 0 && cur != "" {
				submitKey(cur)
				return true
			}
		case ui.KeySpace:
			if ev.Mods == 0 && readers.PeekBool(o.Selectable) {
				if id := st.currentIDPeek(); id != "" && st.CanSelect(id) {
					st.SetChecked(id, st.CheckState(id) != ui.CheckOn)
					if o.OnSelectionChange != nil {
						o.OnSelectionChange()
					}
					return true
				}
			}
		case ui.KeyA:
			if ev.Mods == ui.Cmd && readers.PeekBool(o.Selectable) && st.HasSelectableRows() {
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
			if cur == "" {
				return false
			}
			curID := treetablecore.KeyRowID(cur)
			curNode := st.tree.Node(curID)
			if curNode == nil {
				return false
			}
			isNotice := treetablecore.IsNoticeKey(cur)
			rtl := rtlReader.Peek()
			isExpandKey := (ev.Key == ui.KeyRight && !rtl) || (ev.Key == ui.KeyLeft && rtl)
			recursive := ev.Mods == treeAllMod()
			if isExpandKey {
				if isNotice || curNode.Disabled || !st.tree.Branch(curID) {
					return false
				}
				if !st.isExpandedPeek(curID) || recursive {
					expandBranch(cur, true, recursive)
					return true
				}
				if kids := st.tree.ChildrenOrder(cur); len(kids) > 0 {
					st.setCursor(kids[0])
					if idx := st.visibleIndex(kids[0]); idx >= 0 {
						tbl.Rows.ScrollTo(idx, 0)
					}
					return true
				}
				return false
			}
			// Collapse key.
			if !isNotice && !curNode.Disabled && st.tree.Branch(curID) && st.isExpandedPeek(curID) {
				expandBranch(cur, false, recursive)
				return true
			}
			var parentKey string
			if isNotice {
				parentKey = treetablecore.RowKey(curID)
			} else if curNode.Parent != "" && st.tree.Node(curNode.Parent) != nil {
				parentKey = treetablecore.RowKey(curNode.Parent)
			}
			if parentKey != "" {
				st.setCursor(parentKey)
				if idx := st.visibleIndex(parentKey); idx >= 0 {
					tbl.Rows.ScrollTo(idx, 0)
				}
				return true
			}
		}
		return false
	})

	return tbl.Element
}
