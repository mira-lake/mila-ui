package threadpanel

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/x/session"
)

func collabMemberMeta(m CollabMember) threadcore.CollabMemberMeta {
	return threadcore.CollabMemberMeta{
		ID:           m.ID,
		ParentID:     m.ParentID,
		Title:        m.Title,
		Relation:     threadcore.CollabRelation(m.Relation),
		Subscription: threadcore.CollabSubscription(m.Subscription),
		DeliveryMode: threadcore.CollabDeliveryMode(m.DeliveryMode),
		Runtime:      threadcore.RuntimeKind(m.Runtime),
		Tone:         threadcore.SessionTone(m.Tone),
		QueuePaused:  m.QueuePaused,
		Worktree:     m.Worktree,
		Summary:      m.Summary,
		StartedAt:    m.StartedAt,
		FinishedAt:   m.FinishedAt,
		Duration:     m.Duration,
		UpdatedAt:    m.UpdatedAt,
		Completed:    m.Completed,
		CanStop:      m.CanStop,
		DefaultOpen:  m.DefaultOpen,
	}
}

func buildCollabPlan(planner *threadcore.CollabPlanner, data CollaborationData) threadcore.CollabPlan {
	return planner.Build(len(data.Members), data.CurrentID, func(i int) threadcore.CollabMemberMeta {
		return collabMemberMeta(data.Members[i])
	})
}

func collabDisplayTitle(m CollabMember) string {
	return threadcore.CollabDisplayTitle(m.Title, m.ID)
}

func ownCollabStatus(m CollabMember) threadcore.CollabStatusSummary {
	return threadcore.OwnCollabStatus(threadcore.SessionTone(m.Tone), m.QueuePaused)
}

func collabEffectiveTone(tone session.Tone) session.Tone {
	return session.Tone(threadcore.CollabEffectiveTone(threadcore.SessionTone(tone)))
}

func formatCollabElapsed(entry threadcore.CollabEntry, effectiveTone session.Tone, now time.Time) string {
	return threadcore.FormatCollabElapsed(entry.Meta.Completed, entry.Meta.StartedAt, threadcore.SessionTone(effectiveTone), now)
}

func collabHoverDuration(entry threadcore.CollabEntry, effectiveTone session.Tone, now time.Time) string {
	return threadcore.CollabHoverDuration(entry.Meta, threadcore.SessionTone(effectiveTone), now)
}

type collabChildGroupStruct struct {
	parent   collabRowStructKey
	open     *bool
	children []collabRowStructKey
}

type collabListLive struct {
	locale           string
	dir              ui.Direction
	currentID        string
	searching        bool
	searchFilterKey  string
	showCompleted    bool
	completedOpen    *bool
	fit              bool
	contextTotal     int
	contextHidden    int
	contextShowLess  bool
	childTotal       int
	childHidden      int
	childShowLess    bool
	subagentTotal    int
	subagentHidden   int
	subagentShowLess bool
	completedTotal   int
	contextRows      []collabRowStructKey
	childGroups      []collabChildGroupStruct
	subagentRows     []collabRowStructKey
	completedRows    []collabRowStructKey
	rowsByKey        map[collabRowLookupKey]collabRowLive
}

type collabListStruct struct {
	locale           string
	dir              ui.Direction
	currentID        string
	searching        bool
	searchFilterKey  string
	showCompleted    bool
	completedOpen    *bool
	fit              bool
	contextHidden    int
	contextShowLess  bool
	childHidden      int
	childShowLess    bool
	subagentHidden   int
	subagentShowLess bool
	contextRows      []collabRowStructKey
	childGroups      []collabChildGroupStruct
	subagentRows     []collabRowStructKey
	completedRows    []collabRowStructKey
}

func sameCollabListStruct(a, b *collabListStruct) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.locale != b.locale ||
		a.dir != b.dir ||
		a.currentID != b.currentID ||
		a.searching != b.searching ||
		a.searchFilterKey != b.searchFilterKey ||
		a.showCompleted != b.showCompleted ||
		a.completedOpen != b.completedOpen ||
		a.fit != b.fit ||
		a.contextHidden != b.contextHidden ||
		a.contextShowLess != b.contextShowLess ||
		a.childHidden != b.childHidden ||
		a.childShowLess != b.childShowLess ||
		a.subagentHidden != b.subagentHidden ||
		a.subagentShowLess != b.subagentShowLess ||
		!slices.Equal(a.contextRows, b.contextRows) ||
		!slices.Equal(a.subagentRows, b.subagentRows) ||
		!slices.Equal(a.completedRows, b.completedRows) ||
		len(a.childGroups) != len(b.childGroups) {
		return false
	}
	for i := range a.childGroups {
		if a.childGroups[i].parent != b.childGroups[i].parent ||
			a.childGroups[i].open != b.childGroups[i].open ||
			!slices.Equal(a.childGroups[i].children, b.childGroups[i].children) {
			return false
		}
	}
	return true
}

func makeCollabRowStructKey(entry threadcore.CollabEntry, id string, leading collabLeadingKind, o CollaborationOptions) collabRowStructKey {
	return collabRowStructKey{
		key:         entry.Key,
		id:          id,
		leadingKind: leading,
		showOpenTab: id != "" && o.OnOpenInTab != nil,
		showToggle:  canToggleCollabSubscription(entry, o),
		showStop:    canStopCollabMember(entry, o),
	}
}

func buildCollabListLive(
	c *ui.Context,
	state *CollaborationState,
	f *collabFilterSnap,
	showTags bool,
	holdActive *bool,
	o CollaborationOptions,
) *collabListLive {
	d := f.base.data
	filtered := f.filtered
	searching := f.searching
	showCompleted := f.showCompleted
	dir := c.Direction()

	hovered := !c.WindowHidden().Peek() && state.overList
	*holdActive = hovered
	held := state.orderHold.Apply(hovered, filtered.CurrentID, filtered.Dispatched)
	childSessions, subagents := state.planner.SplitDispatched(held)
	cols := threadcore.ComputeCollabColumns(filtered, childSessions, subagents, showCompleted, showTags, d.Now, collabElapsedShortW, collabElapsedLongW)

	fit := o.FitViewport && !searching
	if fit {
		applyCollabViewportFit(state, filtered.Context, childSessions, subagents, showCompleted)
	} else {
		state.autoContextLimit = 0
		state.autoChildLimit = 0
		state.autoSubagentLimit = 0
	}

	rowsByKey := make(map[collabRowLookupKey]collabRowLive, len(filtered.Context)+len(subagents)+len(filtered.Completed)+len(childSessions)*2)
	live := &collabListLive{
		locale:          f.locale,
		dir:             dir,
		currentID:       filtered.CurrentID,
		searching:       searching,
		searchFilterKey: state.filterKey,
		showCompleted:   showCompleted,
		fit:             fit,
		rowsByKey:       rowsByKey,
	}

	// Context section.
	if len(filtered.Context) > 0 {
		total := len(filtered.Context)
		shown := filtered.Context
		hidden := 0
		if fit && !state.SectionExpanded["context"] && state.autoContextLimit > 0 && state.autoContextLimit < total {
			shown = filtered.Context[:state.autoContextLimit]
			hidden = total - len(shown)
		}
		live.contextTotal = total
		live.contextHidden = hidden
		live.contextShowLess = fit && state.SectionExpanded["context"] && state.autoContextLimit > 0 && state.autoContextLimit < total
		live.contextRows = make([]collabRowStructKey, 0, len(shown))
		for _, item := range shown {
			m := d.Members[item.Index]
			isCurrent := session.CollabRelation(item.Relation) == session.CollabRelationCurrent || (filtered.CurrentID != "" && m.ID == filtered.CurrentID)
			st := ownCollabStatus(m)
			sk := makeCollabRowStructKey(item, m.ID, collabLeadingNone, o)
			live.contextRows = append(live.contextRows, sk)
			rowsByKey[collabRowLookupKey{section: collabSecContext, key: item.Key}] = collabRowLive{
				entry:          item,
				member:         m,
				section:        collabSecContext,
				ownStatus:      st,
				bubbledStatus:  st,
				selected:       isCurrent,
				emphasizeTitle: isCurrent,
				now:            d.Now,
				locale:         f.locale,
				cols:           cols,
			}
		}
	}

	// Child Sessions section.
	if len(childSessions) > 0 {
		count := 0
		visibleTotal := 0
		for _, n := range childSessions {
			count += 1 + len(n.Children)
			visibleTotal++
			if len(n.Children) > 0 {
				open := state.disclosure(n.Entry.Meta.ID, n.Entry.Meta.DefaultOpen, searching, n.MatchedChildren)
				if *open {
					visibleTotal += len(n.Children)
				}
			}
		}
		rowBudget := -1
		if fit && !state.SectionExpanded["child-sessions"] && state.autoChildLimit > 0 && state.autoChildLimit < visibleTotal {
			rowBudget = state.autoChildLimit
		}
		shownRows := 0
		live.childTotal = count
		live.childGroups = make([]collabChildGroupStruct, 0, len(childSessions))
		for _, node := range childSessions {
			if rowBudget >= 0 && shownRows >= rowBudget {
				break
			}
			m := d.Members[node.Entry.Index]
			var open *bool
			leading := collabLeadingSpacer
			if len(node.Children) > 0 {
				open = state.disclosure(m.ID, m.DefaultOpen, searching, node.MatchedChildren)
				leading = collabLeadingDisclosure
			}
			isSelected := filtered.CurrentID != "" && m.ID == filtered.CurrentID
			parentKey := makeCollabRowStructKey(node.Entry, m.ID, leading, o)
			rowsByKey[collabRowLookupKey{section: collabSecChildSession, key: node.Entry.Key}] = collabRowLive{
				entry:          node.Entry,
				member:         m,
				section:        collabSecChildSession,
				ownStatus:      node.OwnStatus,
				bubbledStatus:  node.BubbledStatus,
				selected:       isSelected,
				emphasizeTitle: isSelected,
				now:            d.Now,
				locale:         f.locale,
				cols:           cols,
			}
			shownRows++

			group := collabChildGroupStruct{parent: parentKey, open: open}
			if len(node.Children) > 0 {
				visibleKids := node.Children
				if open != nil && *open {
					if rowBudget >= 0 {
						rem := rowBudget - shownRows
						if rem <= 0 {
							visibleKids = nil
						} else if rem < len(visibleKids) {
							visibleKids = visibleKids[:rem]
						}
					}
					shownRows += len(visibleKids)
				}
				if !(len(visibleKids) == 0 && open != nil && *open) {
					mixedKids := threadcore.HasMixedLayer3Relations(node.Children)
					group.children = make([]collabRowStructKey, 0, len(visibleKids))
					for _, child := range visibleKids {
						cm := d.Members[child.Entry.Index]
						childStatus := child.OwnStatus
						if child.HiddenDescendants > 0 {
							childStatus = child.BubbledStatus
						}
						childSelected := filtered.CurrentID != "" && cm.ID == filtered.CurrentID
						ck := makeCollabRowStructKey(child.Entry, cm.ID, collabLeadingNone, o)
						group.children = append(group.children, ck)
						rowsByKey[collabRowLookupKey{section: collabSecChildLayer3, key: child.Entry.Key}] = collabRowLive{
							entry:             child.Entry,
							member:            cm,
							section:           collabSecChildLayer3,
							mixedLayer3:       mixedKids,
							ownStatus:         childStatus,
							bubbledStatus:     childStatus,
							hiddenDescendants: child.HiddenDescendants,
							selected:          childSelected,
							emphasizeTitle:    childSelected,
							now:               d.Now,
							locale:            f.locale,
							cols:              cols,
						}
					}
				}
			}
			live.childGroups = append(live.childGroups, group)
		}
		live.childHidden = max(0, visibleTotal-shownRows)
		live.childShowLess = fit && state.SectionExpanded["child-sessions"] && state.autoChildLimit > 0 && state.autoChildLimit < visibleTotal
	}

	// Subagents section.
	if len(subagents) > 0 {
		total := len(subagents)
		shown := subagents
		hidden := 0
		if fit && !state.SectionExpanded["subagents"] && state.autoSubagentLimit > 0 && state.autoSubagentLimit < total {
			shown = subagents[:state.autoSubagentLimit]
			hidden = total - len(shown)
		}
		live.subagentTotal = total
		live.subagentHidden = hidden
		live.subagentShowLess = fit && state.SectionExpanded["subagents"] && state.autoSubagentLimit > 0 && state.autoSubagentLimit < total
		live.subagentRows = make([]collabRowStructKey, 0, len(shown))
		for _, node := range shown {
			m := d.Members[node.Entry.Index]
			isSelected := filtered.CurrentID != "" && m.ID == filtered.CurrentID
			sk := makeCollabRowStructKey(node.Entry, m.ID, collabLeadingNone, o)
			live.subagentRows = append(live.subagentRows, sk)
			rowsByKey[collabRowLookupKey{section: collabSecSubagent, key: node.Entry.Key}] = collabRowLive{
				entry:          node.Entry,
				member:         m,
				section:        collabSecSubagent,
				ownStatus:      node.OwnStatus,
				bubbledStatus:  node.OwnStatus,
				selected:       isSelected,
				emphasizeTitle: isSelected,
				now:            d.Now,
				locale:         f.locale,
				cols:           cols,
			}
		}
	}

	// Completed section.
	if showCompleted {
		live.completedOpen = state.completedDisclosure(searching)
		live.completedTotal = len(filtered.Completed)
		live.completedRows = make([]collabRowStructKey, 0, len(filtered.Completed))
		for _, item := range filtered.Completed {
			m := d.Members[item.Index]
			isSelected := filtered.CurrentID != "" && m.ID == filtered.CurrentID
			st := ownCollabStatus(m)
			sk := makeCollabRowStructKey(item, m.ID, collabLeadingNone, o)
			live.completedRows = append(live.completedRows, sk)
			rowsByKey[collabRowLookupKey{section: collabSecCompleted, key: item.Key}] = collabRowLive{
				entry:         item,
				member:        m,
				section:       collabSecCompleted,
				ownStatus:     st,
				bubbledStatus: st,
				selected:      isSelected,
				muted:         true,
				now:           d.Now,
				locale:        f.locale,
				cols:          cols,
			}
		}
	}
	return live
}

func bindCollabRowLive(liveMemo *ui.Memo[*collabListLive], key collabRowLookupKey) (read func() collabRowLive, peek func() collabRowLive) {
	last := liveMemo.Peek().rowsByKey[key]
	alive := true
	ui.OnCleanup(func() { alive = false })
	rowMemo := ui.NewMemoFunc(func() *collabRowLive {
		if cur, ok := liveMemo.Get().rowsByKey[key]; ok {
			last = cur
		}
		cp := last
		return &cp
	}, sameCollabRowLive)
	return func() collabRowLive {
			if !alive {
				return last
			}
			return *rowMemo.Get()
		}, func() collabRowLive {
			if cur, ok := liveMemo.Peek().rowsByKey[key]; ok {
				return cur
			}
			return last
		}
}
