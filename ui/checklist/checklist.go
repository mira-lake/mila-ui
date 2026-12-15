package checklist

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	statuspkg "github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TaskChecklistItem is one caller-owned task fact. IDs are stable and unique
// within a checklist. Text is caller-localized; Detail and ActionLabel are optional.
type TaskChecklistItem struct {
	ID, Title, Detail, ActionLabel string
	State                          statuspkg.State
}

// TaskChecklistOptions composes a small finite checklist, not a task executor.
// ShowSummary counts only explicit Done items in the supplied items, never a
// server total or inferred percentage. OnAction receives the original item ID;
// an ActionLabel without OnAction renders a disabled native button.
// Disable the checklist by chaining .Disabled(...) on the returned element or
// an ancestor container, and configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type TaskChecklistOptions struct {
	Title       prop.Text
	Description prop.Text
	ShowSummary bool
	OnAction    func(id string)
}

type checklistSnapshot struct {
	keys  []string
	byKey map[string]TaskChecklistItem
	done  int
	total int
}

// TaskChecklist composes shared task markers, buttons and native list semantics.
// The host owns items, order, state and any work. Rendering, clicks and animation
// never mutate those facts. Every supplied item is constructed; large histories
// need a separately designed virtualized view.
func TaskChecklist[V ui.ListValue[TaskChecklistItem]](items V, o TaskChecklistOptions) ui.Element {
	return mountTaskChecklist(readers.SplitList[TaskChecklistItem](items), o)
}

func mountTaskChecklist(src readers.List[TaskChecklistItem], o TaskChecklistOptions) ui.Element {
	c := ui.Current()
	alive := mount.Alive()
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
		byKey := make(map[string]TaskChecklistItem, len(items))
		counts := make(map[string]int, len(items))
		done := 0
		for i, it := range items {
			keys[i] = itemKey(counts, it.ID)
			byKey[keys[i]] = it
			if it.State == statuspkg.Done {
				done++
			}
		}
		return &checklistSnapshot{
			keys:  keys,
			byKey: byKey,
			done:  done,
			total: len(items),
		}
	}, nil)

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceSection),
	).Role(ui.RoleGroup).Label(readTitle.Get)
	tokens := paintutil.ObserveTheme(root)
	rootDis := paintutil.DisabledProbe(root)

	root.Children(func() {
		mountChecklistHeader(c, readTitle, o, snapMemo, tokens)
		mountChecklistItems(c, alive, root, rootDis, readTitle, o.OnAction, snapMemo, tokens)
	})

	return root
}

func mountChecklistHeader(
	c *ui.Context,
	readTitle *ui.Memo[string],
	o TaskChecklistOptions,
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

func mountChecklistItems(
	c *ui.Context,
	alive *bool,
	root, rootDis ui.Element,
	readTitle *ui.Memo[string],
	onAction func(string),
	snapMemo *ui.Memo[*checklistSnapshot],
	tokens ui.Reader[*theme.Tokens],
) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceControl),
	).Role(ui.RoleList).Label(readTitle.Get).Children(func() {
		ui.Show(func() bool { return snapMemo.Get().total == 0 }, func() {
			ui.Text(i18n.Live(c, "checklistEmpty")).Style(paintutil.MutedText(tokens))
		})

		mount.ForStrings(func() []string { return snapMemo.Get().keys }, func(rowKey string) {
			readItem := ui.NewMemoFunc(func() *TaskChecklistItem {
				value := snapMemo.Get().byKey[rowKey]
				return &value
			}, func(a, b *TaskChecklistItem) bool { return *a == *b })

			hasDetail := ui.NewMemo(func() bool { return readItem.Get().Detail != "" })

			ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.PaddingY(theme.SpaceMicro),
				s.Gap(theme.SpaceMicro),
			).Role(ui.RoleListItem).Children(func() {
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
								return taskTitleStyle(tokens.Get(), readItem.Get().State)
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
							var primaryDown, primaryBlocked bool
							mount.BindGuardedClick(btn, func() bool {
								ui.Flush()
								if primaryBlocked {
									primaryBlocked = false
									return false
								}
								return !paintutil.DisabledNow(root, rootDis) && readItem.Peek().ActionLabel != ""
							}, func() {
								onAction(readItem.Peek().ID)
							})
							btn.OnPointer(func(ev ui.PointerEvent) {
								switch ev.Kind {
								case ui.PointerPress:
									primaryBlocked = false
									primaryDown = ev.Button == 0
								case ui.PointerCancel:
									primaryDown = false
									primaryBlocked = false
								case ui.PointerRelease:
									if ev.Button != 0 {
										return
									}
									wasPrimary := primaryDown
									primaryDown = false
									if !wasPrimary {
										primaryBlocked = true
										c.Post(func() {
											if *alive {
												primaryBlocked = false
											}
										})
									}
								}
							})
							btn.OnKey(func(ui.KeyEvent) bool {
								primaryBlocked = false
								return false
							})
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
