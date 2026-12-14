package toolbar

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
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
	groupIdx   int
	itemIdx    int
	width      float32
	compact    bool
	item       Item
	inlineKind toolbarcore.InlineItemKind
}

type foldedItemSnap struct {
	key      string
	itemKey  toolbarcore.ItemKey
	flatIdx  int
	groupIdx int
	itemIdx  int
	item     Item
}

type foldedGroupSnap struct {
	key       string
	label     string
	separator bool
	leadSlot  bool
	items     []foldedItemSnap
}

type layoutSnapshot struct {
	budget           float32
	moreW            float32
	collapseChrome   bool
	hasMore          bool
	nodes            []inlineNodeSnap
	nodeKeys         []string
	nodeByKey        map[string]inlineNodeSnap
	inlineByItemKey  map[toolbarcore.ItemKey]inlineNodeSnap
	foldedGroups     []foldedGroupSnap
	foldedGroupByKey map[string]foldedGroupSnap
	foldedItemByKey  map[string]foldedItemSnap
	foldedByItemKey  map[toolbarcore.ItemKey]foldedItemSnap
}

func (m *toolbarMount) computeLayoutSnapshot() *layoutSnapshot {
	tok := m.tokens.Get()
	grps := m.readGroups()
	explicitW := toolbarcore.SanitizePositiveWidth(m.opts.Width)
	var boundsW float32
	if explicitW <= 0 {
		boundsW = m.rootSize.Get().Width
	}
	wW := m.winSize.Get().Width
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
	partitionToolbar(m.c.Value(), &m.measureTable, tok, &m.core.Layout, grps, budgetRes.Budget, budgetRes.MoreW, fs, sz)
	layout := &m.core.Layout

	focusID := m.core.FocusKey.ID
	if ik := m.activeInline.Peek(); ik.ID != "" {
		focusID = ik.ID
	}
	m.core.SlotIndex.IndexInlineSlots(layout, focusID, func(gi, ii int) string {
		return grps[gi].Items[ii].ID
	})
	defer m.core.SlotIndex.Reset()

	nodes := make([]inlineNodeSnap, 0, len(grps)*2)
	nodeKeys := make([]string, 0, len(grps)*2)
	nodeByKey := make(map[string]inlineNodeSnap, len(grps)*2)
	inlineByItemKey := make(map[toolbarcore.ItemKey]inlineNodeSnap, len(grps)*2)

	var sepTracker toolbarcore.GroupSeparatorTracker
	for gi := range layout.GroupCount() {
		span := layout.Group(gi)
		grp := &grps[gi]
		if _, sep, seq := sepTracker.Next(span.Kept() > 0); sep {
			k := toolbarcore.ScopedKey("sep", grp.ID, seq)
			sn := inlineNodeSnap{key: k, kind: inlineNodeDivider}
			nodes = append(nodes, sn)
			nodeKeys = append(nodeKeys, k)
			nodeByKey[k] = sn
		}
		for ii := range span.Count {
			flatIdx := span.Start + ii
			fit := layout.Item(flatIdx)
			if !fit.Kept {
				continue
			}
			src := grp.Items[ii]
			ik := toolbarcore.InlineItemKey(0, src.ID, src.Label, flatIdx, m.core.SlotIndex.FirstSlot(src.ID))
			if fit.Compact {
				src.ShowLabel = false
			}
			k := ik.ElementKey()
			sn := inlineNodeSnap{
				key:        k,
				kind:       inlineNodeItem,
				itemKey:    ik,
				flatIdx:    flatIdx,
				groupIdx:   gi,
				itemIdx:    ii,
				width:      fit.Width,
				compact:    fit.Compact,
				item:       src,
				inlineKind: itemMeta(src).InlineKind(),
			}
			nodes = append(nodes, sn)
			nodeKeys = append(nodeKeys, k)
			nodeByKey[k] = sn
			inlineByItemKey[ik] = sn
		}
	}

	hasMore := layout.HasOverflow()
	var foldedGroups []foldedGroupSnap
	var foldedGroupByKey map[string]foldedGroupSnap
	var foldedItemByKey map[string]foldedItemSnap
	var foldedByItemKey map[toolbarcore.ItemKey]foldedItemSnap

	if hasMore {
		m.core.OverflowGroups.Reset()
		m.core.OverflowItems.Reset()
		defer m.core.OverflowGroups.Reset()
		defer m.core.OverflowItems.Reset()

		foldedGroups = make([]foldedGroupSnap, 0, layout.GroupCount())
		foldedGroupByKey = make(map[string]foldedGroupSnap, layout.GroupCount())
		foldedItemByKey = make(map[string]foldedItemSnap, 8)
		foldedByItemKey = make(map[toolbarcore.ItemKey]foldedItemSnap, 8)

		var ovfSep toolbarcore.GroupSeparatorTracker
		for gi := range layout.GroupCount() {
			span := layout.Group(gi)
			show, sep, _ := ovfSep.Next(span.Folded > 0)
			if !show {
				continue
			}
			grp := &grps[gi]
			gKey := toolbarcore.EncodeScopedKey("ovf-grp", m.core.OverflowGroups.Next(grp.ID))
			leadSlot := toolbarcore.GroupUsesLeadingSlot(layout, gi, func(ii int) bool {
				return itemMeta(grp.Items[ii]).UsesLeadingSlot()
			})
			fItems := make([]foldedItemSnap, 0, span.Folded)
			for ii := range span.Count {
				flatIdx := span.Start + ii
				if layout.Item(flatIdx).Kept {
					continue
				}
				src := grp.Items[ii]
				ik := toolbarcore.InlineItemKey(0, src.ID, src.Label, flatIdx, m.core.SlotIndex.FirstSlot(src.ID))
				iKey := toolbarcore.EncodeScopedKey("ovf-item", m.core.OverflowItems.Next(src.ID))
				fi := foldedItemSnap{
					key:      iKey,
					itemKey:  ik,
					flatIdx:  flatIdx,
					groupIdx: gi,
					itemIdx:  ii,
					item:     src,
				}
				fItems = append(fItems, fi)
				foldedItemByKey[iKey] = fi
				foldedByItemKey[ik] = fi
			}
			fg := foldedGroupSnap{
				key:       gKey,
				label:     grp.Label,
				separator: sep,
				leadSlot:  leadSlot,
				items:     fItems,
			}
			foldedGroups = append(foldedGroups, fg)
			foldedGroupByKey[gKey] = fg
		}
	}

	return &layoutSnapshot{
		budget:           budgetRes.Budget,
		moreW:            budgetRes.MoreW,
		collapseChrome:   budgetRes.CollapseChrome,
		hasMore:          hasMore,
		nodes:            nodes,
		nodeKeys:         nodeKeys,
		nodeByKey:        nodeByKey,
		inlineByItemKey:  inlineByItemKey,
		foldedGroups:     foldedGroups,
		foldedGroupByKey: foldedGroupByKey,
		foldedItemByKey:  foldedItemByKey,
		foldedByItemKey:  foldedByItemKey,
	}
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

	m.root.Style(s.Dynamic(func() s.Attr {
		tok := m.tokens.Get()
		fs := m.readFontSize.Get()
		if !chrome {
			return s.FontSize(fs)
		}
		sn := m.layoutMemo.Get()
		attrs := []s.Attr{
			s.FontSize(fs),
			s.Radius(theme.OuterRadius(tok.Radius.Control, 2)),
			s.Background(tok.Surface.Base),
		}
		if sn.collapseChrome {
			attrs = append(attrs, s.Padding(0), s.BorderWidth(0), s.BorderColor(tok.Border.Subtle))
		} else {
			attrs = append(attrs, s.Padding(3), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Subtle))
		}
		return s.Of(attrs...)
	}))
}
