package toolbar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type inlineNodeKind uint8

const (
	inlineNodeDivider inlineNodeKind = iota
	inlineNodeItem
)

type inlineNodeSnap struct {
	key        string
	kind       inlineNodeKind
	itemKey    toolbarcore.ItemKey
	flatIdx    int
	width      float32
	item       Item
	inlineKind toolbarcore.InlineItemKind
}

type foldedItemSnap struct {
	key     string
	itemKey toolbarcore.ItemKey
	item    Item
}

type foldedGroupSnap struct {
	key       string
	label     string
	separator bool
	leadSlot  bool
	items     []foldedItemSnap
}

type layoutSnapshot struct {
	moreW          float32
	collapseChrome bool
	hasMore        bool
	nodes          []inlineNodeSnap
	nodeKeys       []string
	nodeByKey      map[string]*inlineNodeSnap

	foldedGroups     []foldedGroupSnap
	foldedGroupByKey map[string]foldedGroupSnap
	foldedItemByKey  map[string]*foldedItemSnap
}

// Size reports the last frame. If the parent hides or collapses an empty
// toolbar, mount new items before its first expanded layout. Retire the
// estimate even when the measured width stays zero and Size never changes.
func (m *toolbarMount) bindFirstContentFrame() {
	populated := ui.NewMemo(func() bool {
		for _, group := range m.readGroups() {
			if len(group.Items) != 0 {
				return true
			}
		}
		return false
	})
	measured := ui.NewSignal(false).OwnedWrite()
	// More can be requested in the same batch, before a watcher sees the items.
	m.firstContent = ui.NewMemo(func() bool {
		return populated.Get() && !measured.Get()
	})
	ui.Watch(populated.Get, func(hasItems, _ bool) {
		if !hasItems {
			measured.Set(false)
			return
		}
		ui.AfterFrame(func() { measured.Set(populated.Peek()) })
	})
}

func (m *toolbarMount) computeLayoutSnapshot() *layoutSnapshot {
	tok := m.tokens.Get()
	grps := m.readGroups()
	explicitW := toolbarcore.SanitizePositiveWidth(m.opts.Width)
	var boundsW, wW float32
	if explicitW <= 0 {
		boundsW = m.rootSize.Get().Width
		if boundsW <= 0 && (readers.Flag(m.firstContent) || m.availability.Get().BeforeLayout) {
			wW = m.winSize.Get().Width
		}
	}
	sz := m.opts.Size
	chrome := m.opts.Chrome
	fs := m.readFontSize.Get()

	budgetRes := m.core.ResolveBudget(toolbarcore.BudgetInput{
		ExplicitWidth: explicitW,
		BoundsW:       boundsW,
		WindowW:       wW,
		ControlHeight: sz.Height(),
		Chrome:        chrome,
	})
	if budgetRes.Budget <= 0 {
		return &layoutSnapshot{collapseChrome: true}
	}
	partitionToolbar(m.c.Value(), &m.measureTable, tok, &m.core, grps, budgetRes.Budget, budgetRes.MoreW, fs, sz)
	layout := &m.core.Layout
	defer m.core.SlotIndex.Reset()
	kept, folded := 0, 0
	for gi := range layout.GroupCount() {
		span := layout.Group(gi)
		kept += span.Kept()
		folded += span.Folded
	}
	out := &layoutSnapshot{
		moreW: budgetRes.MoreW, collapseChrome: budgetRes.CollapseChrome, hasMore: layout.HasOverflow(),
		nodes:     make([]inlineNodeSnap, 0, kept+len(grps)),
		nodeKeys:  make([]string, 0, kept+len(grps)),
		nodeByKey: make(map[string]*inlineNodeSnap, kept+len(grps)),
	}
	if folded > 0 {
		out.foldedGroups = make([]foldedGroupSnap, 0, len(grps))
		out.foldedGroupByKey = make(map[string]foldedGroupSnap, len(grps))
		out.foldedItemByKey = make(map[string]*foldedItemSnap, folded)
	}
	add := func(node inlineNodeSnap) {
		out.nodes = append(out.nodes, node)
		out.nodeKeys = append(out.nodeKeys, node.key)
		out.nodeByKey[node.key] = &out.nodes[len(out.nodes)-1]
	}
	defer m.core.OverflowGroups.Reset()
	var sepTracker toolbarcore.GroupSeparatorTracker
	for gi := range layout.GroupCount() {
		span := layout.Group(gi)
		grp := &grps[gi]
		if _, sep, seq := sepTracker.Next(span.Kept() > 0); sep {
			add(inlineNodeSnap{key: toolbarcore.ScopedKey("sep", grp.ID, seq), kind: inlineNodeDivider})
		}
		groupKey := m.core.OverflowGroups.Next(grp.ID)
		var fg foldedGroupSnap
		if span.Folded > 0 {
			fg = foldedGroupSnap{
				key:       toolbarcore.EncodeScopedKey("ovf-grp", groupKey),
				label:     grp.Label,
				separator: len(out.foldedGroups) > 0,
				items:     make([]foldedItemSnap, 0, span.Folded),
				leadSlot:  toolbarcore.GroupUsesLeadingSlot(layout, gi, func(ii int) bool { return itemMeta(grp.Items[ii]).UsesLeadingSlot() }),
			}
		}
		for ii, src := range grp.Items {
			idx := span.Start + ii
			ik := toolbarcore.InlineItemKey(0, src.ID, src.Label, idx, m.core.SlotIndex.FirstSlot(src.ID))
			k := ik.ElementKey()
			fit := layout.Item(idx)
			if !fit.Kept {
				fg.items = append(fg.items, foldedItemSnap{key: k, itemKey: ik, item: src})
				out.foldedItemByKey[k] = &fg.items[len(fg.items)-1]
				continue
			}
			if fit.Compact {
				src.ShowLabel = false
			}
			add(inlineNodeSnap{
				key: k, kind: inlineNodeItem, itemKey: ik, flatIdx: idx,
				width: fit.Width, item: src, inlineKind: itemMeta(src).InlineKind(),
			})
		}
		if len(fg.items) > 0 {
			out.foldedGroups = append(out.foldedGroups, fg)
			out.foldedGroupByKey[fg.key] = fg
		}
	}
	return out
}

func (s *layoutSnapshot) node(key string) inlineNodeSnap {
	if n := s.nodeByKey[key]; n != nil {
		return *n
	}
	return inlineNodeSnap{}
}

func (m *toolbarMount) applyRootStyle() {
	explicitW := toolbarcore.SanitizePositiveWidth(m.opts.Width)
	align := m.opts.Align
	chrome := m.opts.Chrome

	var staticAttrs []s.Attr
	if explicitW > 0 {
		if chrome && align == AlignStart {
			staticAttrs = append(staticAttrs, s.MaxWidth(explicitW), s.AlignSelf(s.Start), s.NoShrink(true))
		} else {
			staticAttrs = append(staticAttrs, s.Width(explicitW), s.NoShrink(true))
		}
	} else {
		staticAttrs = append(staticAttrs, s.Width(s.Fill))
	}
	if align == AlignEnd {
		staticAttrs = append(staticAttrs, s.Justify(s.End))
	}
	if len(staticAttrs) > 0 {
		m.root.Style(staticAttrs...)
	}

	var collapseChrome *ui.Memo[bool]
	if chrome {
		collapseChrome = ui.NewMemo(func() bool {
			return m.layoutMemo.Get().collapseChrome
		})
	}
	m.root.Style(s.Dynamic(func() s.Attr {
		tok := m.tokens.Get()
		fs := m.readFontSize.Get()
		if !chrome {
			return s.FontSize(fs)
		}
		attrs := []s.Attr{
			s.FontSize(fs),
			s.Radius(theme.OuterRadius(tok.Radius.Control, 2)),
			s.Background(tok.Surface.Base),
		}
		if collapseChrome.Get() {
			attrs = append(attrs, s.Padding(0), s.BorderWidth(0), s.BorderColor(tok.Border.Subtle))
		} else {
			attrs = append(attrs, s.Padding(3), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Subtle))
		}
		return s.Of(attrs...)
	}))
}
