package reorderlist

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// Group is a host-owned ordered collection. IDs must be nonempty and unique;
// item IDs must be unique across all groups and must not contain NUL.
// Revision optionally versions the group's HeaderActions slot closure: when
// non-zero and unchanged across group updates, mounted HeaderActions subtrees
// are preserved without remounting; leave zero to rebuild non-nil HeaderActions
// whenever the groups snapshot changes.
// RejectIncoming prevents transfers into this group, while allowing its items
// to leave or reorder. Empty groups keep a visible receiving header and can
// display a quiet EmptyMessage placeholder. Collapsed hides this group's items
// behind its header while still allowing drops onto an accepting header.
// HeaderActions builds synchronously within the current scope.
type Group struct {
	// ID is the nonempty, unique, stable identifier for this group.
	ID string
	// Revision optionally versions HeaderActions; unchanged non-zero values preserve mounted header actions.
	Revision uint64
	// Title is the primary heading shown in the group header.
	Title string
	// Description is optional supporting text rendered alongside or below Title.
	Description string
	// Icon optionally renders a leading glyph in the group header.
	Icon *ui.SVG
	// Items lists the ordered entries belonging to this group.
	Items []Item
	// RejectIncoming blocks drops and keyboard transfers into this group while allowing outgoing moves.
	RejectIncoming bool
	// EmptyMessage displays a quiet placeholder when this group has no items.
	EmptyMessage string
	// Collapsed hides this group's items behind its header while still permitting valid header drops.
	Collapsed bool
	// HeaderActions builds custom header action controls synchronously in the current scope.
	HeaderActions func()
}

// GroupMove requests moving one original item. To is its zero-based position
// in the destination after removal from the source; group IDs identify owners.
type GroupMove struct {
	// ID is the stable Item.ID of the moved entry.
	ID string
	// FromGroup is the ID of the group currently owning the item.
	FromGroup string
	// ToGroup is the ID of the destination group receiving the item.
	ToGroup string
	// From is the item's zero-based index within FromGroup before removal.
	From int
	// To is the item's zero-based target index within ToGroup after removal from FromGroup.
	To int
}

// GroupOptions configures Groups. List options control the shared viewport,
// surface, drag handle, selection, and row presentation; List.OnReorder and
// List.CanMove are ignored in favor of OnMove and CanMove. ShowNumbers enables
// per-group two-digit 1-based ordinals. OnToggleCollapse makes group headers
// interactive fold toggles whose collapsed state remains host-owned. OnMove
// fires once on a valid drop or keyboard move.
type GroupOptions struct {
	// List configures shared viewport, surface, drag handle, selection, and row presentation.
	List Options
	// ShowNumbers enables per-group two-digit one-based item ordinals.
	ShowNumbers bool
	// CanMove optionally validates whether a candidate cross-group or intra-group move is allowed.
	CanMove func(GroupMove) bool
	// OnToggleCollapse reports user intent to collapse or expand the identified group.
	OnToggleCollapse func(groupID string, collapsed bool)
	// OnMove fires once on a valid drop or keyboard move with the requested GroupMove.
	OnMove func(GroupMove)
}

type groupHeaderMeta struct {
	id             string
	revision       uint64
	title          string
	description    string
	icon           *ui.SVG
	count          int
	rejectIncoming bool
	emptyMessage   string
	collapsed      bool
	headerActions  func()
}

type groupSlice []Group

// GroupCount returns the number of groups in the slice.
func (s groupSlice) GroupCount() int { return len(s) }

// GroupMeta returns identity and policy metadata for group gi.
func (s groupSlice) GroupMeta(gi int) reordercore.GroupMeta {
	g := &s[gi]
	return reordercore.GroupMeta{
		ID:             g.ID,
		Title:          g.Title,
		ItemCount:      len(g.Items),
		RejectIncoming: g.RejectIncoming,
		Collapsed:      g.Collapsed,
	}
}

// GroupItemMeta returns identity and lock metadata for item ii in group gi.
func (s groupSlice) GroupItemMeta(gi, ii int) reordercore.ItemMeta {
	it := &s[gi].Items[ii]
	return reordercore.ItemMeta{ID: it.ID, Disabled: it.Disabled}
}

func toCoreGroupMove(m GroupMove) reordercore.GroupMove {
	return reordercore.GroupMove{
		ID:        m.ID,
		FromGroup: m.FromGroup,
		ToGroup:   m.ToGroup,
		From:      m.From,
		To:        m.To,
	}
}

func fromCoreGroupMove(m reordercore.GroupMove) GroupMove {
	return GroupMove{
		ID:        m.ID,
		FromGroup: m.FromGroup,
		ToGroup:   m.ToGroup,
		From:      m.From,
		To:        m.To,
	}
}

// Groups renders a finite vertical group sequence through the same keyed row,
// grip, preview and live-pose machinery as List. Headers participate in flow
// displacement but cannot be dragged. Up/Down cross group boundaries one legal
// step at a time, skipping RejectIncoming groups; Home/End move to the first or
// last legal receiving position. Retain one State per mounted instance (a nil
// State normalizes safely). Local row state and focused handles follow item
// IDs across groups because all rows share one keyed parent.
func Groups[V ui.ListValue[Group]](state *State, groups V, o GroupOptions) ui.Element {
	return mountGroups(state, revisions(readers.CloneSource(groups, cloneGroups)), o)
}

func mountGroups(state *State, readGroups func() *revision[Group], o GroupOptions) ui.Element {
	opts := o.List
	opts.HideNumbers = !o.ShowNumbers
	opts.CanMove = nil
	opts.OnReorder = nil

	var coreCanMove func(reordercore.GroupMove) bool
	if o.CanMove != nil {
		coreCanMove = func(m reordercore.GroupMove) bool {
			return o.CanMove(fromCoreGroupMove(m))
		}
	}

	var (
		cachedGen           uint64
		cachedValid         bool
		cachedItems         []Item
		cachedHeaders       []*groupHeaderMeta
		cachedGroups        []Group
		cachedStructMovable []bool
		hasCache            bool
	)

	buildSource := func(st *State) listSnapshot {
		vg := readGroups()
		gs := vg.items
		layout := &st.groupLayout
		var items []Item
		var headers []*groupHeaderMeta
		var validGroupIDs bool
		if hasCache && vg.gen == cachedGen {
			items = cachedItems
			headers = cachedHeaders
			validGroupIDs = cachedValid
			gs = cachedGroups
		} else {
			layout = reordercore.BuildGroupLayout(layout, groupSlice(gs))
			items, headers = groupRenderRows(gs, layout)
			validGroupIDs = st.validGroupIDs(gs, len(layout.FullSnapshot))
			if o.OnMove != nil && validGroupIDs {
				cachedStructMovable = layout.BuildStructuralMovable(cachedStructMovable)
			} else {
				cachedStructMovable = nil
			}
			cachedGen = vg.gen
			cachedValid = validGroupIDs
			cachedItems = items
			cachedHeaders = headers
			cachedGroups = gs
			hasCache = true
		}

		cfg := listConfig{
			grouped:          true,
			layout:           layout,
			headers:          headers,
			onToggleCollapse: o.OnToggleCollapse,
			normalizeTarget: func(slots []reordercore.RowSlot, from, raw int, dragTop float32) int {
				return layout.NormalizeTarget(slots, from, raw, dragTop)
			},
			groupTitle: func(i int) string {
				return layout.GroupTitle(i)
			},
			matchSnapshot: func(snap []string) bool {
				return reordercore.GroupsMatchSnapshot(groupSlice(gs), snap)
			},
			position: func(i int, preview bool, from, to int) (int, int) {
				if preview {
					preview, from, to = st.drag.PreviewVisualOrderMatching(len(items), layout.FullSnapshot)
				}
				return layout.Position(i, preview, from, to)
			},
		}
		if o.ShowNumbers {
			cfg.ordinal = func(i int, preview bool, from, to int) int {
				if preview {
					preview, from, to = st.drag.PreviewVisualOrderMatching(len(items), layout.FullSnapshot)
				}
				return layout.Ordinal(i, preview, from, to)
			}
		}

		var onReorder func(Move)
		if onMove := o.OnMove; onMove != nil && validGroupIDs {
			cfg.movable = cachedStructMovable
			allowMove := func(fromSlot, toSlot int) bool {
				_, ok := reordercore.GroupIntentLive(layout, groupSlice(gs), fromSlot, toSlot, coreCanMove)
				return ok
			}
			cfg.allowMove = allowMove
			if o.CanMove != nil {
				cfg.canStart = func(i int) bool {
					return reordercore.HasAnyAllowedSlot(i, len(items), allowMove)
				}
			}
			onReorder = func(m Move) {
				reordercore.DeliverGroupMove(&st.drag, layout, groupSlice(gs), toCoreMove(m), coreCanMove, func(gm reordercore.GroupMove) {
					onMove(fromCoreGroupMove(gm))
				})
			}
		}
		return listSnapshot{
			items:         items,
			config:        cfg,
			onReorder:     onReorder,
			validGroupIDs: validGroupIDs,
			sourceGen:     vg.gen,
		}
	}

	return renderList(state, opts, buildSource, true, o.OnMove != nil)
}

// Reuse validation storage across snapshots. No policy result is retained.
func (s *State) validGroupIDs(groups []Group, count int) bool {
	if s.groupSeen == nil {
		s.groupSeen = make(map[string]bool, count)
	}
	return reordercore.ValidGroupIDs(groupSlice(groups), s.groupSeen)
}

func groupRenderRows(groups []Group, layout *reordercore.GroupLayout) ([]Item, []*groupHeaderMeta) {
	rows := make([]Item, len(layout.Rows))
	headers := make([]*groupHeaderMeta, len(layout.Rows))
	meta := make([]groupHeaderMeta, len(groups))
	for i, r := range layout.Rows {
		if r.IsHeader {
			g := groups[r.GroupIdx]
			rows[i] = Item{
				ID:       r.ID,
				Revision: g.Revision,
				Title:    fmt.Sprintf("%s · %d", g.Title, len(g.Items)),
				Disabled: true,
			}
			meta[r.GroupIdx] = groupHeaderMeta{
				id:             g.ID,
				revision:       g.Revision,
				title:          g.Title,
				description:    g.Description,
				icon:           g.Icon,
				count:          len(g.Items),
				rejectIncoming: g.RejectIncoming,
				emptyMessage:   g.EmptyMessage,
				collapsed:      g.Collapsed,
				headerActions:  g.HeaderActions,
			}
			headers[i] = &meta[r.GroupIdx]
			continue
		}
		rows[i] = groups[r.GroupIdx].Items[r.ItemIdx]
	}
	return rows, headers
}

// ApplyGroupMove returns a copied group/item slice with a valid move applied.
// Invalid or stale intents return unchanged copied slices. Item values and
// callback closures are shallow-copied; host-owned objects remain authoritative.
func ApplyGroupMove(groups []Group, m GroupMove) []Group {
	out := cloneGroups(groups)
	count := 0
	for i := range groups {
		count += len(groups[i].Items)
	}
	plan, ok := reordercore.ResolveGroupMove(groupSlice(groups), toCoreGroupMove(m), make(map[string]bool, max(len(groups), count)))
	if !ok {
		return out
	}
	return applyGroupMovePlan(out, plan)
}

// MoveToGroup returns a copied group/item slice with the item matching id moved
// into targetGroupID at index toIndex. Passing a negative toIndex or an index
// past the target group's end appends the item to the target group. Missing
// IDs, disabled items, or cross-group moves into a RejectIncoming destination
// return unchanged copied slices; intra-group reorders remain allowed.
func MoveToGroup(groups []Group, id, targetGroupID string, toIndex int) []Group {
	out := cloneGroups(groups)
	count := 0
	for i := range groups {
		count += len(groups[i].Items)
	}
	plan, ok := reordercore.ResolveMoveToGroup(groupSlice(groups), id, targetGroupID, toIndex, make(map[string]bool, max(len(groups), count)))
	if !ok {
		return out
	}
	return applyGroupMovePlan(out, plan)
}

func applyGroupMovePlan(out []Group, plan reordercore.GroupMovePlan) []Group {
	it := out[plan.FromGroupIdx].Items[plan.FromIdx]
	out[plan.FromGroupIdx].Items = slices.Delete(out[plan.FromGroupIdx].Items, plan.FromIdx, plan.FromIdx+1)
	out[plan.ToGroupIdx].Items = slices.Insert(out[plan.ToGroupIdx].Items, plan.ToIdx, it)
	return out
}

func cloneGroups(groups []Group) []Group {
	out := slices.Clone(groups)
	for i := range out {
		out[i].Items = slices.Clone(out[i].Items)
	}
	return out
}
