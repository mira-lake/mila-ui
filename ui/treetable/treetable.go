package treetable

import (
	"runtime"
	"strings"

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
	// ExpandMode controls whether single-clicking a branch row toggles expansion
	// (ExpandOnRowClick, default) or only moves selection while chevron clicks,
	// double-click, and keyboard toggle expansion (ExpandOnChevronOrDoubleClick).
	ExpandMode RowExpandMode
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
	OnLoad func(TreeTableRequest)
	// OnSelectionChange runs after checkbox selection changes via user input.
	OnSelectionChange func()
	// OnActivate runs when a leaf row is activated via pointer or keyboard.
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

// TreeTable builds a virtualized hierarchical tree grid on top of table.Table.
// The first column is the tree: indentation and disclosure chevron precede an
// optional checkbox and host-built cell content. The host cell callback receives
// original row IDs and column indexes; internal load notices never reach it.
// Bound Height or Grow on the returned element in its host layout.
// Passing a nil state returns an empty element.
func TreeTable[V ui.ListValue[ui.TableColumn]](st *State, columns V, cell func(id string, col int), o Options) ui.Element {
	readCols, liveCols, initCols := readers.InitialList[ui.TableColumn](columns)
	return mountTreeTable(st, readCols, liveCols, initCols, cell, o)
}

func mountTreeTable(
	st *State,
	readCols func() []ui.TableColumn,
	liveCols bool,
	initCols []ui.TableColumn,
	cell func(id string, col int),
	o Options,
) ui.Element {
	if st == nil {
		return ui.Element{}
	}
	// Keep the publicly returned root free of internal Disabled bindings so a
	// caller chaining root.Disabled(...) is never overwritten when st.Close()
	// disables the inner table.
	host := ui.Column().Style(s.MinWidth(0), s.MinHeight(0)).DimDisabled(false)
	effDis := paintutil.EffectiveDisabled(host)
	disProbe := paintutil.DisabledProbe(host)
	tokens := paintutil.ObserveTheme(host)
	reduced := motion.Reduced(false)

	if !liveCols {
		host.Children(func() {
			buildTreeTable(st, initCols, cell, o, host, disProbe, effDis, tokens, reduced).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		})
		return host
	}

	var (
		colRev  uint64
		curCols []ui.TableColumn
		hasCols bool
	)
	host.Children(func() {
		mount.KeyedUint64(func() uint64 {
			next := readCols()
			if !hasCols || !tableColumnsEqual(curCols, next) {
				hasCols = true
				curCols = append(curCols[:0], next...)
				colRev++
			}
			return colRev
		}, func(uint64) {
			cols := append([]ui.TableColumn(nil), curCols...)
			buildTreeTable(st, cols, cell, o, host, disProbe, effDis, tokens, reduced).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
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

	// Precompute initial visible row tokens synchronously so Frame 1 mounts populated.
	initSort := sortSig.Peek()
	initTokens := st.visibleTokens(initSort, o.Compare, o.RetainCells)
	initStructVer := st.structSeq
	initOpenVer := st.openSeq
	itemsSig := ui.NewSignalFunc(initTokens, nil).OwnedWrite()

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

	// Track mounted column-0 row containers so clicks in outer cell horizontal
	// padding strips (outside cell content boxes) still support ExpandOnRowClick
	// without intercepting child controls or double-clicking.
	mountedRows := map[string]*mountedRowSlot{}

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
				walk(rowID)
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
			walk(rowID)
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
		key := rowKeyFromToken(tok)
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
			attachGuides(container, st, key, tokens, rtlReader)
			attachRowClick(container, key, currentSyncRev, st, isDisabledNow, o.ExpandMode, submitKey)
			container.Children(func() {
				ui.Box().Style(
					s.NoShrink(true),
					s.Width(func() float32 {
						return float32(depth)*treeIndentDIP + paintutil.NativeSpace(tokens.Get(), 4)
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
						ui.Box().Style(s.Width(treeCheckboxWidth), s.NoShrink(true))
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
								Tone:       func() tagpkg.Tone { return tagpkg.TagProcessing },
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
							mountNoticeLoadButton(c, st, rowID, "treeTableRetry", o.OnLoad != nil, isDisabledNow, dispatchLoad)
						default:
							mountNoticeLoadButton(c, st, rowID, "treeTableLoad", o.OnLoad != nil, isDisabledNow, dispatchLoad)
						}
					})
				})
			})
			return
		}

		if o.RetainCells {
			// A mounted callback can outlive the snapshot backing this ID.
			rowID = strings.Clone(rowID)
		}
		bindRowDisabled := func(body ui.Element) {
			if o.RetainCells {
				body.Disabled(func() bool {
					structSig.Get()
					cur := st.tree.Node(rowID)
					return cur == nil || cur.Disabled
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
			if o.RetainCells || n.Depth > 0 {
				attachGuides(container, st, key, tokens, rtlReader)
			}
			attachRowClick(container, key, currentSyncRev, st, isDisabledNow, o.ExpandMode, submitKey)
			container.Children(func() {
				slot.mountPrefix(st, o.RetainCells, func(depth int) ui.Element {
					return mountDisclosureChevron(
						c, st, key, rowID, depth, tokens, rtlReader, effectiveReduced, isDisabledNow, currentSyncRev, expandBranch,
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
				bindRowDisabled(body)
				body.Children(func() {
					showSelectable(func() {
						mountRowCheckbox(c, st, rowID, isDisabledNow, o.OnSelectionChange)
					})
					if cell != nil {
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

		body := ui.Row().Style(
			s.MinHeight(treeCheckboxWidth),
			s.Height(s.Fill),
			s.MinWidth(0),
			s.Grow(1),
			s.Gap(treeBodyGap),
			s.Justify(align),
			s.Align(s.Center),
		)
		attachRowClick(body, key, currentSyncRev, st, isDisabledNow, o.ExpandMode, submitKey)
		bindRowDisabled(body)
		body.Children(func() {
			if cell != nil {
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
			if col == 0 {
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

	tbl = tablepkg.Table(itemsSig, rowKeyFromToken, columns, renderCell, tableOpts)
	tbl.Element.Role(ui.RoleTreeGrid)
	tbl.RowHeight(treeRowHeightDIP)
	tbl.Rows.KeepOffset(true)
	tbl.Rows.Select(cursorSig)
	tbl.RowLabel(func(tok string) string {
		key := rowKeyFromToken(tok)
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
	tbl.Element.Disabled(closedSig)

	// Invalidate in-flight pointer activations when table closes or becomes disabled.
	readers.WatchBool(func() bool {
		return closedSig.Get() || effDis.Get()
	}, func(dis, prev bool) {
		if dis && !prev {
			syncRev++
		}
	})

	// Handle single clicks landing in the outer 10px cell horizontal padding
	// strips (outside column-0 container bounds) so the entire row width obeys
	// ExpandOnRowClick without intercepting embedded buttons or checkboxes.
	var (
		marginPressKey   string
		marginPressSync  uint64
		marginPressArmed bool
	)
	rowKeyForOuterStrip := func(winX, winY float32) (string, bool) {
		rowsBounds := tbl.Rows.Bounds()
		if winX < rowsBounds.X || winX > rowsBounds.X+rowsBounds.W {
			return "", false
		}
		for _, slot := range mountedRows {
			if !slot.el.Valid() {
				continue
			}
			b := slot.el.Bounds()
			if b.H <= 0 || winY < b.Y || winY > b.Y+b.H {
				continue
			}
			if winX < b.X {
				return slot.key, true
			}
		}
		return "", false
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
				marginPressSync = currentSyncRev()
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
			ticket := marginPressSync
			marginPressArmed = false
			if !armed || ev.Canceled || ticket != currentSyncRev() || isDisabledNow() || key == "" {
				return
			}
			n := st.tree.Node(treetablecore.KeyRowID(key))
			if n == nil || n.Disabled {
				return
			}
			wx, wy := tbl.Rows.LocalToWindow(ev.X, ev.Y)
			upKey, ok := rowKeyForOuterStrip(wx, wy)
			if !ok || upKey != key {
				return
			}
			if treetablecore.IsNoticeKey(key) || o.ExpandMode == ExpandOnRowClick {
				submitKey(key)
			}
		}
	})

	// Synchronize flattened visible rows reactively whenever structure, sort, or
	// open disclosures change.
	var (
		seenStruct    = initStructVer
		seenOpen      = initOpenVer
		seenSort      = initSort
		renderedSort  = initSort
		renderedRev   uint64
		watchInputRev uint64
	)
	readers.WatchUint64(func() uint64 {
		sv := structSig.Get()
		ov := openSig.Get()
		so := sortSig.Get()
		if sv != seenStruct || ov != seenOpen || so != seenSort {
			seenStruct, seenOpen, seenSort = sv, ov, so
			watchInputRev++
		}
		return watchInputRev
	}, func(rev, prev uint64) {
		if !alive || rev == prev || rev == renderedRev {
			return
		}
		generation := st.tree.Generation()
		nextSort := sortSig.Peek()
		items := st.visibleTokens(nextSort, o.Compare, o.RetainCells)
		// PositionInSet takes concrete values. A sort or an insertion can
		// move a surviving row without running its cell builder again.
		if generation != st.tree.Generation() && (o.RetainCells || nextSort != renderedSort) {
			for _, slot := range mountedRows {
				slot.place(st)
			}
		}
		seenStruct = st.structSeq
		seenOpen = st.openSeq
		seenSort = nextSort
		renderedSort = nextSort
		renderedRev = watchInputRev
		itemsSig.Set(items)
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
		if parentIdx := st.tree.VisibleIndex(key, &st.open); parentIdx >= 0 && len(st.tree.ChildrenOrder(key)) > 0 {
			tbl.Rows.Reveal(parentIdx+1, 0, treeRowHeightDIP)
		}
	})

	// Handle double-click activation on bare row padding (outside body).
	// Ignore bubbled Enter from focused embedded controls inside a cell.
	tbl.Rows.OnActivate(func(tok string) {
		if !ui.Untrack(tbl.Rows.Focused) {
			return
		}
		submitKey(rowKeyFromToken(tok))
	})

	// Handle tree keyboard navigation and checkbox shortcuts when focus sits
	// directly on the list element, leaving embedded controls undisturbed.
	tbl.Rows.OnKey(func(ev ui.KeyEvent) bool {
		if !ui.Untrack(tbl.Rows.Focused) || isDisabledNow() {
			return false
		}
		cur := st.currentKeyPeek()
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
					if idx := st.tree.VisibleIndex(kids[0], &st.open); idx >= 0 {
						tbl.Rows.ScrollTo(idx, 0)
					}
					return true
				}
				return false
			}
			// Collapse key.
			if !isNotice && st.tree.Branch(curID) && st.isExpandedPeek(curID) {
				if !curNode.Disabled {
					expandBranch(cur, false, recursive)
				}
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
