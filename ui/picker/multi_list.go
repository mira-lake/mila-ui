package picker

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/tag"
)

const (
	// multiVirtualThreshold keeps small and modest MultiSelect catalogs on the
	// eager ScrollView path so every option remains mounted in the accessibility
	// tree without virtual-list setup, switching larger catalogs to ui.List.
	multiVirtualThreshold = 128

	multiUnavailableRowKey = "u:"
	multiEmptyRowKey       = "e:"
)

const (
	popupContentStatus uint8 = iota
	popupContentEager
	popupContentVirtual
)

type virtualListHooks struct {
	newScroll   func() *popupScroll
	contentKind func(*multiPopupSession, bool, func() *popupSnapshot, string, map[string]ui.Element) uint8
	mount       func(*popupListHost, *multiPopupSession, *popupScroll, func() float32)
}

var multiListHooks = virtualListHooks{
	newScroll:   newPopupScroll,
	contentKind: multiContentKind,
	mount:       mountMultiVirtualList,
}

type popupScrollReq struct {
	seq uint64
	id  string
}

type multiScrollHandoff struct {
	id    string
	align s.Alignment
}

// popupScroll holds keyboard and filter scroll requests in the shared popup.
// Only MultiSelect creates it, and only when it registers a virtual list.
type popupScroll struct {
	req    *ui.Signal[popupScrollReq]
	active bool
}

func newPopupScroll() *popupScroll {
	return &popupScroll{
		req: ui.NewSignal(popupScrollReq{}).OwnedWrite(),
	}
}

func (m *popupScroll) request(id string) {
	if m == nil || id == "" {
		return
	}
	m.req.Set(popupScrollReq{seq: m.req.Peek().seq + 1, id: id})
}

func (m *popupScroll) reset() {
	if m == nil {
		return
	}
	m.active = false
	m.req.Set(popupScrollReq{})
}

func (m *popupScroll) scrollRow(id string, rowEls map[string]ui.Element) {
	if m != nil && m.active {
		m.request(id)
		return
	}
	if row, ok := rowEls[id]; ok && row.Valid() {
		row.ScrollIntoView(ui.ScrollIntoViewOptions{})
	}
}

// Keep the concrete list type out of the shared popup's type metadata.
type listViewport interface {
	Valid() bool
	Visible() (int, int)
}

// multiPopupSession latches virtual mode for the lifetime of an open popup once
// the catalog exceeds multiVirtualThreshold, and carries viewport position
// across eager-to-virtual and status recovery transitions.
type multiPopupSession struct {
	virtual     bool
	everMount   bool
	handoff     multiScrollHandoff
	eagerSV     ui.Element
	virtList    listViewport
	laidSnap    *popupSnapshot
	laidUnavail bool
}

func (sess *multiPopupSession) bindEager(sv ui.Element) {
	sess.eagerSV = sv
	sess.everMount = true
	ui.OnCleanup(func() {
		if sess.eagerSV == sv {
			sess.eagerSV = ui.Element{}
		}
	})
}

func (sess *multiPopupSession) contentKind(
	ro *resolvedSelectOpts,
	readSnap func() *popupSnapshot,
	activeID string,
	rowEls map[string]ui.Element,
) uint8 {
	status := ro.hasStatus()
	if ro.virtualList != nil {
		return ro.virtualList.contentKind(sess, status, readSnap, activeID, rowEls)
	}
	if status {
		return popupContentStatus
	}
	return popupContentEager
}

func multiContentKind(sess *multiPopupSession, status bool, readSnap func() *popupSnapshot, activeID string, rowEls map[string]ui.Element) uint8 {
	if status {
		if sess.virtual {
			captureVirtual(sess, activeID)
		}
		return popupContentStatus
	}
	if sess.virtual {
		return popupContentVirtual
	}
	snap := readSnap()
	if snap.uniqueCount > multiVirtualThreshold {
		if sess.everMount {
			captureEager(sess, snap, activeID, rowEls)
		}
		sess.virtual = true
		return popupContentVirtual
	}
	return popupContentEager
}

func captureEager(sess *multiPopupSession, snap *popupSnapshot, activeID string, rowEls map[string]ui.Element) {
	sess.handoff = multiScrollHandoff{}
	if !sess.eagerSV.Valid() || len(rowEls) == 0 {
		return
	}
	svBox := sess.eagerSV.Bounds()
	if svBox.Empty() {
		return
	}
	scrolled := false
	for _, el := range rowEls {
		if el.Valid() {
			if b := el.Bounds(); !b.Empty() && b.Y < svBox.Y-1 {
				scrolled = true
				break
			}
		}
	}
	if !scrolled {
		return
	}
	if activeID != "" {
		if _, ok := snap.rowIndex(activeID); ok {
			if el := rowEls[activeID]; el.Valid() && !el.Shown().Empty() {
				b := el.Bounds()
				align := s.Center
				switch {
				case b.Y <= svBox.Y+b.H:
					align = s.Start
				case b.Y+b.H >= svBox.Y+svBox.H-b.H:
					align = s.End
				}
				sess.handoff = multiScrollHandoff{id: activeID, align: align}
				return
			}
		}
	}
	bestID, fallbackID := "", ""
	var bestY, fallbackY float32
	for id, el := range rowEls {
		if !el.Valid() || el.Shown().Empty() {
			continue
		}
		if _, ok := snap.rowIndex(id); !ok {
			continue
		}
		b := el.Bounds()
		if fallbackID == "" || b.Y < fallbackY {
			fallbackID, fallbackY = id, b.Y
		}
		if b.Y >= svBox.Y-b.H/2 && (bestID == "" || b.Y < bestY) {
			bestID, bestY = id, b.Y
		}
	}
	if bestID == "" {
		bestID = fallbackID
	}
	if bestID != "" {
		sess.handoff = multiScrollHandoff{id: bestID, align: s.Start}
	}
}

func captureVirtual(sess *multiPopupSession, activeID string) {
	if sess.virtList == nil || !sess.virtList.Valid() {
		return
	}
	first, last := sess.virtList.Visible()
	if first == 0 && last == 0 {
		return
	}
	sess.handoff = multiScrollHandoff{}
	snap := sess.laidSnap
	if first <= 0 || snap == nil || len(snap.keys) == 0 {
		return
	}
	unavailOff := 0
	if sess.laidUnavail {
		unavailOff = 1
	}
	if activeID != "" {
		if idx, ok := snap.rowIndex(activeID); ok {
			row := idx + unavailOff
			if row >= first && row < last {
				align := s.Center
				switch {
				case row <= first:
					align = s.Start
				case row >= last-1:
					align = s.End
				}
				sess.handoff = multiScrollHandoff{id: activeID, align: align}
				return
			}
		}
	}
	start := max(first-unavailOff, 0)
	end := min(last-unavailOff, len(snap.keys))
	for i := start; i < end; i++ {
		if row, ok := snap.byKey[snap.keys[i]]; ok && row.id != "" {
			sess.handoff = multiScrollHandoff{id: row.id, align: s.Start}
			return
		}
	}
}

func newUnavailableSelectedMemo(multiple *ui.Signal[[]string], snapMemo *ui.Memo[*selectSnapshot]) *ui.Memo[*[]string] {
	var scratch pickercore.IndexScratch
	return ui.NewMemo(func() *[]string {
		snap := snapMemo.Get()
		ids := snap.index.UnavailableSelected(multiple.Get(), &scratch)
		return &ids
	})
}

// popupListHost holds the shared option-row and unavailable-chip wiring for
// both eager and virtualized popup bodies across inline and PopupSearch hosts.
type popupListHost struct {
	single           *ui.Signal[string]
	multiple         *ui.Signal[[]string]
	snapMemo         *ui.Memo[*selectSnapshot]
	readSnap         func() *popupSnapshot
	ro               *resolvedSelectOpts
	dis              *pickerDisabled
	visuals          optionVisuals
	activeID         *ui.Signal[string]
	bindRow          func(id string, item ui.Element)
	onHover          func(id string, in bool, readChoice func() SelectOption)
	onClick          func(id string, readChoice func() SelectOption, allowClick func() bool)
	canActUnavail    func() bool
	onUnavailRemoved func()
}

func (h *popupListHost) wireOptionRow(item ui.Element, optID string, isSelected func(string) func() bool) {
	readChoice := selectRowChoice(h.snapMemo, optID)
	readSelected := isSelected(optID)
	readHighlighted := func() bool {
		return !readChoice().Disabled && h.activeID.Get() == optID
	}

	item.Role(ui.RoleOption).KeepFocus()
	item.Checked(readSelected)
	item.AccessSelected(readSelected)
	h.bindRow(optID, item)

	allowClick := styleSelectOptionRow(
		item,
		readChoice,
		readSelected,
		h.multiple != nil,
		h.ro.variant == SelectMinimal,
		readHighlighted,
		func() bool { return h.snapMemo.Get().index.ReserveIcon },
		func() searchmatch.Query { return h.readSnap().smQuery },
		h.visuals,
		nil,
		nil,
	)

	// Popup search supplies onHover. Inline pickers bind the same slot in bindRow.
	if h.onHover != nil {
		item.OnHover(func(in bool) {
			h.onHover(optID, in, readChoice)
		})
	}
	item.OnClick(func() {
		h.onClick(optID, readChoice, allowClick)
	})
}

func (h *popupListHost) mountUnavailChipsBody(unavailMemo *ui.Memo[*[]string]) {
	c := ui.Current()
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		ui.Row().
			Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(4), s.Padding(4, 8), s.Align(s.Center)).
			Children(func() {
				mount.ForStrings(func() []string { return *unavailMemo.Get() }, func(id string) {
					readLabel := func() string {
						return selectLabel(h.snapMemo.Get(), id, h.ro.readMissing(), true).text
					}
					chip := tag.Tag(readLabel, tag.Options{
						Borderless: true,
						CloseLabel: func() string {
							return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectRemove", map[string]any{"label": readLabel()})
						},
						OnClose: func() {
							if h.canActUnavail == nil || !h.canActUnavail() {
								return
							}
							if updated, removed := pickercore.RemoveID(h.multiple.Peek(), id); removed {
								h.multiple.Set(updated)
								if h.onUnavailRemoved != nil {
									h.onUnavailRemoved()
								}
								h.ro.notifyChange()
							}
						},
					}).Disabled(func() bool { return h.dis.Get() || h.ro.hasStatus() })
					chip.Style(s.Height(treeMultiChipHeight)).Tooltip(readLabel)
					styleSelectChip(chip, h.visuals.Reader)
				})
			})
		divider.Divider(divider.Options{Hairline: true, Decorative: true}).Style(s.Margin(2, 0, 4, 0))
	})
}

func mountUnavailableChips(h *popupListHost) {
	unavailMemo := newUnavailableSelectedMemo(h.multiple, h.snapMemo)
	ui.Show(func() bool { return len(*unavailMemo.Get()) > 0 }, func() {
		h.mountUnavailChipsBody(unavailMemo)
	})
}

func (h *popupListHost) mountEagerRows() {
	c := ui.Current()
	if h.ro.mountUnavailable != nil {
		h.ro.mountUnavailable(h)
	}

	isSelected := selectionReader(h.single, h.multiple)
	forPopupRows(h.readSnap, func(r popupDisplayRow) {
		if r.heading != "" {
			mountSelectHeading(r.heading, h.visuals.Reader)
			return
		}
		h.wireOptionRow(ui.Row(), r.id, isSelected)
	})

	ui.Show(func() bool { return len(h.readSnap().keys) == 0 }, func() {
		ui.Text(i18n.Live(c, "selectEmpty")).Style(s.Padding(8, 12), paintutil.MutedText(h.visuals.Reader))
	})
}

func mountMultiVirtualList(
	h *popupListHost,
	sess *multiPopupSession,
	vscroll *popupScroll,
	maxHeight func() float32,
) {
	c := ui.Current()
	restoring := sess.everMount
	sess.everMount = true

	vscroll.active = true

	unavailMemo := newUnavailableSelectedMemo(h.multiple, h.snapMemo)
	hasUnavail := ui.NewMemo(func() bool { return len(*unavailMemo.Get()) > 0 })

	listKeys := ui.NewMemoFunc(func() []string {
		ps := h.readSnap()
		unavail := hasUnavail.Get()
		if len(ps.keys) == 0 {
			if unavail {
				return []string{multiUnavailableRowKey, multiEmptyRowKey}
			}
			return []string{multiEmptyRowKey}
		}
		if !unavail {
			return ps.keys
		}
		out := make([]string, len(ps.keys)+1)
		out[0] = multiUnavailableRowKey
		copy(out[1:], ps.keys)
		return out
	}, slices.Equal)

	rowAt := func(snap *popupSnapshot, id string, withUnavail bool) (int, bool) {
		idx, ok := snap.rowIndex(id)
		if !ok {
			return -1, false
		}
		if withUnavail {
			idx++
		}
		return idx, true
	}

	isSelected := selectionReader(nil, h.multiple)

	list := ui.List(listKeys, func(k string) string { return k }, func(rowKey string, r ui.ListRow) {
		rowEl := r.Element()
		switch rowKey {
		case multiUnavailableRowKey:
			rowEl.Role(ui.RoleNone)
			h.mountUnavailChipsBody(unavailMemo)
			return
		case multiEmptyRowKey:
			rowEl.Role(ui.RoleNone)
			ui.Text(i18n.Live(c, "selectEmpty")).Style(s.Padding(8, 12), paintutil.MutedText(h.visuals.Reader))
			return
		}

		row := ui.Untrack(h.readSnap).byKey[rowKey]
		if row.heading != "" {
			rowEl.Role(ui.RoleNone)
			mountSelectHeading(row.heading, h.visuals.Reader)
			return
		}

		h.wireOptionRow(rowEl, row.id, isSelected)
		ui.Effect(func() {
			ps := h.readSnap()
			if cur, ok := ps.byKey[rowKey]; ok && cur.optPos > 0 {
				rowEl.PositionInSet(cur.optPos, ps.optionCount)
			}
		})
	})

	list.Role(ui.RoleNone).
		RowStyle(s.Radius(0)).
		EstimatedRowHeight(selectRowMinHeight).
		KeepOffset(true).
		KeepFocus().
		Style(s.Width(s.Fill), s.MaxHeight(maxHeight))

	sess.virtList = list
	ui.OnCleanup(func() {
		if sess.virtList == list {
			sess.virtList = nil
			sess.laidSnap = nil
			vscroll.active = false
		}
	})

	// Keep the unavailable-chips header (when present) and the active option
	// mounted so Tab removal and ActiveDescendant survive scrolling away.
	// Also record each completed layout pass's snapshot/header state so
	// ScrollTo avoids stale cached row coordinates after filter expansion.
	var keepBuf [2]int
	sess.laidSnap, sess.laidUnavail = nil, false
	keepRows := func() []int {
		snap := ui.Untrack(h.readSnap)
		unavail := ui.Untrack(hasUnavail.Get)
		sess.laidSnap, sess.laidUnavail = snap, unavail
		sess.handoff = multiScrollHandoff{}
		n := 0
		if unavail {
			keepBuf[n] = 0
			n++
		}
		if id := h.activeID.Peek(); id != "" {
			if idx, ok := rowAt(snap, id, unavail); ok {
				keepBuf[n] = idx
				n++
			}
		}
		return keepBuf[:n]
	}
	list.Keep(keepRows)

	ui.Watch(h.activeID.Get, func(cur, prev string) {
		if !list.Valid() || cur == prev {
			return
		}
		first, last := list.Visible()
		snap := ui.Untrack(h.readSnap)
		unavail := ui.Untrack(hasUnavail.Get)
		for _, id := range [2]string{prev, cur} {
			if id == "" {
				continue
			}
			if row, ok := rowAt(snap, id, unavail); ok && (row < first || row >= last) {
				list.Keep(keepRows)
				return
			}
		}
	})

	var lastSeq uint64
	if restoring {
		lastSeq = vscroll.req.Peek().seq
	}
	if handoff := sess.handoff; handoff.id != "" {
		snap := ui.Untrack(h.readSnap)
		if idx, ok := rowAt(snap, handoff.id, ui.Untrack(hasUnavail.Get)); ok {
			list.ScrollTo(idx, handoff.align)
		}
	}

	ui.Effect(func() {
		req := vscroll.req.Get()
		if req.seq == 0 || req.seq == lastSeq || !list.Valid() {
			return
		}
		lastSeq = req.seq
		if req.id == "" || req.id != h.activeID.Peek() {
			return
		}
		snap := ui.Untrack(h.readSnap)
		unavail := ui.Untrack(hasUnavail.Get)
		target, ok := rowAt(snap, req.id, unavail)
		if !ok {
			return
		}
		// Pass explicit Start/End outside the previous visible range (and
		// when the target shifted index across a snapshot change) so SDK
		// align=0 does not treat a reused row's previous-frame Y as visible.
		first, last := list.Visible()
		align := s.Alignment(0)
		switch {
		case target < first:
			align = s.Start
		case target >= last:
			align = s.End
		case sess.laidSnap != nil && sess.laidSnap != snap:
			prevIdx, had := rowAt(sess.laidSnap, req.id, sess.laidUnavail)
			if !had || target > prevIdx {
				align = s.End
			} else if target < prevIdx {
				align = s.Start
			}
		}
		list.ScrollTo(target, align)
	})
}
