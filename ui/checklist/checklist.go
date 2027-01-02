package checklist

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	statuspkg "github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Item is one caller-owned task fact. IDs are stable and unique
// within a checklist. Text is caller-localized; Detail and ActionLabel are optional.
type Item struct {
	// ID is the stable, unique identifier passed to OnAction.
	ID string
	// Title is the primary caller-localized task heading.
	Title string
	// Detail provides optional supporting copy associated with the task status.
	Detail string
	// ActionLabel adds an optional trailing native action button when non-empty.
	ActionLabel string
	// State is the caller-reported status displayed by the row's task marker.
	State statuspkg.State
}

// Options composes a small finite checklist, not a task executor.
// ShowSummary counts only explicit Done items in the supplied items, never a
// server total or inferred percentage. OnAction receives the original item ID;
// an ActionLabel without OnAction renders a disabled native button.
// Disable the checklist by chaining .Disabled(...) on the returned element or
// an ancestor container, and configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type Options struct {
	// Title sets the checklist heading and accessible group label.
	Title prop.Text
	// Description provides optional supporting text below Title.
	Description prop.Text
	// ShowSummary displays a live count of explicitly Done items out of the supplied list.
	ShowSummary bool
	// OnAction handles trailing row action button clicks with the item's original ID.
	OnAction func(id string)
}

type checklistSnapshot struct {
	keys       []string
	byKey      map[string]Item
	indexByKey map[string]int
	done       int
	total      int
}

// Checklist composes shared task markers, buttons and native list semantics.
// The host owns items, order, state and any work. Rendering, clicks and animation
// never mutate those facts. Every supplied item is constructed; large histories
// need a separately designed virtualized view.
func Checklist[V ui.ListValue[Item]](items V, o Options) ui.Element {
	return mountTaskChecklist(readers.SplitList[Item](items), o)
}

func mountTaskChecklist(src readers.List[Item], o Options) ui.Element {
	c := ui.Current()
	readItems := src.Getter()

	readTitle := ui.NewMemo(func() string {
		if t := prop.ReadText(o.Title); t != "" {
			return t
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "checklistLabel", nil)
	})

	snapMemo := ui.NewMemoFunc(func() *checklistSnapshot {
		items := readItems()
		keys := make([]string, len(items))
		byKey := make(map[string]Item, len(items))
		indexByKey := make(map[string]int, len(items))
		counts := make(map[string]int, len(items))
		done := 0
		for i, it := range items {
			keys[i] = keyutil.OccurrenceKey(counts, it.ID)
			byKey[keys[i]] = it
			indexByKey[keys[i]] = i
			if it.State == statuspkg.Done {
				done++
			}
		}
		return &checklistSnapshot{
			keys:       keys,
			byKey:      byKey,
			indexByKey: indexByKey,
			done:       done,
			total:      len(items),
		}
	}, nil)

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceSection),
	).Role(ui.RoleGroup).Label(readTitle.Get)
	tokens := paintutil.ObserveTheme(root)

	root.Children(func() {
		mountChecklistHeader(c, readTitle, o, snapMemo, tokens)
		mountChecklistItems(c, readTitle, o.OnAction, snapMemo, tokens)
	})

	return root
}

func mountChecklistHeader(
	c *ui.Context,
	readTitle *ui.Memo[string],
	o Options,
	snapMemo *ui.Memo[*checklistSnapshot],
	tokens ui.Reader[*theme.Tokens],
) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceMicro),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Wrap(true),
			s.Align(s.Center),
			s.Gap(theme.SpaceControl),
		).Children(func() {
			ui.Text(readTitle.Get).Style(
				s.MinWidth(0),
				s.Grow(1),
				s.FontWeight(600),
				s.FontSize(func() float32 { return tokens.Get().Typography.Section }),
				paintutil.PrimaryText(tokens),
			)
			if o.ShowSummary {
				ui.Show(func() bool { return snapMemo.Get().total > 0 }, func() {
					ui.Text(func() string {
						sn := snapMemo.Get()
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "checklistSummary", map[string]any{
							"done":  sn.done,
							"total": sn.total,
						})
					}).Style(
						s.MinWidth(0),
						s.LineHeight(1.6),
						paintutil.Caption(tokens),
					)
				})
			}
		})
		if o.Description != nil {
			hasDesc := ui.NewMemo(func() bool { return o.Description() != "" })
			ui.Show(hasDesc, func() {
				ui.Text(o.Description).Style(
					s.LineHeight(1.6),
					paintutil.MutedBody(tokens),
				)
			})
		}
	})
}

// walkNearestIndices visits indices in [0, n) starting at pos (clamped),
// radiating outward with right before left at equal distance.
func walkNearestIndices(n, pos int, visit func(idx int)) {
	if n <= 0 {
		return
	}
	start := min(max(pos, 0), n-1)
	visit(start)
	for d := 1; d < n; d++ {
		if start+d < n {
			visit(start + d)
		}
		if start-d >= 0 {
			visit(start - d)
		}
	}
}

func itemHasAction(it Item) bool {
	return it.ActionLabel != ""
}

func mountChecklistItems(
	c *ui.Context,
	readTitle *ui.Memo[string],
	onAction func(string),
	snapMemo *ui.Memo[*checklistSnapshot],
	tokens ui.Reader[*theme.Tokens],
) {
	alive := mount.Alive()
	actionEls := make(map[string]ui.Element)
	var listAnchor ui.Element
	ui.OnCleanup(func() {
		clear(actionEls)
		listAnchor = ui.Element{}
	})

	handoffCandidates := func(rowAnchor ui.Element, pos int) []ui.Element {
		if !*alive || onAction == nil {
			return nil
		}
		var out []ui.Element
		if rowAnchor.Valid() {
			out = append(out, rowAnchor)
		}
		if sn := snapMemo.Peek(); sn != nil && len(sn.keys) > 0 {
			walkNearestIndices(len(sn.keys), pos, func(idx int) {
				k := sn.keys[idx]
				if !itemHasAction(sn.byKey[k]) {
					return
				}
				if el := actionEls[k]; el.Valid() {
					out = append(out, el)
				}
			})
		}
		if listAnchor.Valid() {
			out = append(out, listAnchor)
		}
		return out
	}

	ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceControl),
	).Role(ui.RoleList).Label(readTitle.Get).Children(func() {
		listAnchor = mount.FocusAnchor(ui.Box().Style(s.Position(s.Absolute), s.Size(0)).AccessHidden(true))
		mount.IgnoreInheritedRepeat(listAnchor)

		ui.Show(func() bool { return snapMemo.Get().total == 0 }, func() {
			ui.Text(i18n.Live(c, "checklistEmpty")).Style(paintutil.MutedText(tokens))
		})

		mount.ForStrings(func() []string { return snapMemo.Get().keys }, func(rowKey string) {
			pos := 0
			readItem := ui.NewMemoFunc(func() *Item {
				sn := snapMemo.Get()
				if idx, ok := sn.indexByKey[rowKey]; ok {
					pos = idx
				}
				value := sn.byKey[rowKey]
				return &value
			}, func(a, b *Item) bool { return *a == *b })

			hasDetail := ui.NewMemo(func() bool { return readItem.Get().Detail != "" })

			ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.PaddingY(theme.SpaceMicro),
				s.Gap(theme.SpaceMicro),
			).Role(ui.RoleListItem).Children(func() {
				rowAnchor := mount.FocusAnchor(ui.Box().Style(s.Position(s.Absolute), s.Size(0)).AccessHidden(true))
				mount.IgnoreInheritedRepeat(rowAnchor)
				if onAction != nil {
					anchorHandoff := mount.HandoffOnRemoval{
						PreventScroll: true,
						Candidates: func() []ui.Element {
							return handoffCandidates(ui.Element{}, pos)
						},
					}
					anchorHandoff.Watch(rowAnchor)
				}
				var statusEl ui.Element
				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Align(s.Start),
					s.Gap(theme.SpaceControl),
				).Children(func() {
					statusEl = ui.Row().Style(
						s.Grow(1),
						s.MinWidth(0),
						s.MinHeight(button.Small.Height()),
						s.Align(s.Start),
						s.Gap(12),
						s.PaddingY(3),
					).Role(ui.RoleStatus).Label(func() string {
						it := readItem.Get()
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "indicatorAccessible", map[string]any{
							"label": it.Title,
							"state": i18n.StatusStateTextIn(c, uint8(it.State)),
						})
					}).Children(func() {
						statuspkg.TaskMarker(func() statuspkg.State { return readItem.Get().State }, statuspkg.TaskMarkerOptions{}).
							Style(s.MarginTop(3), s.NoShrink(true))
						ui.Text(func() string { return readItem.Get().Title }).Style(
							s.LineHeight(1.55),
							s.MinWidth(0),
							s.Grow(1),
							s.Dynamic(func() s.Attr {
								return paintutil.TaskTitleStyle(tokens.Get(), uint8(readItem.Get().State))
							}),
						).AccessHidden(true)
					})

					ui.Show(func() bool { return readItem.Get().ActionLabel != "" }, func() {
						btn := button.Button(
							func() string { return readItem.Get().ActionLabel },
							button.Options{
								Style: button.Style{
									Variant: button.Quiet,
									Size:    button.Small,
								},
							},
						).Label(func() string {
							it := readItem.Get()
							return i18n.TextFor(i18n.ResolveLocaleIn(c), "checklistAction", map[string]any{
								"action": it.ActionLabel,
								"task":   it.Title,
							})
						})
						if onAction == nil {
							btn.Disabled(true)
						} else {
							actionEls[rowKey] = btn
							ui.OnCleanup(func() {
								if actionEls[rowKey] == btn {
									delete(actionEls, rowKey)
								}
							})
							btn.OnKey(mount.RepeatActivation)
							mount.IgnoreInheritedRepeat(btn)
							mount.BindGuardedClick(btn, func() bool {
								return readItem.Peek().ActionLabel != ""
							}, func() {
								onAction(readItem.Peek().ID)
							})
							handoff := mount.HandoffOnRemoval{
								PreventScroll: true,
								Candidates: func() []ui.Element {
									return handoffCandidates(rowAnchor, pos)
								},
							}
							handoff.Watch(btn)
						}
					})
				})

				detailEl := ui.Text(func() string { return readItem.Get().Detail }).Style(
					s.LineHeight(1.6),
					s.PaddingStart(statuspkg.TaskMarkerSize+theme.SpaceControl),
					paintutil.Caption(tokens),
				).Hidden(func() bool { return !hasDetail.Get() })
				statusEl.DescribedBy(detailEl)
			})
		})
	})
}
