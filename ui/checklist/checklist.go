package checklist

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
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
// ShowSummary counts only explicit Done items in the supplied Items, never a
// server total or inferred percentage. OnAction receives the original item ID;
// an ActionLabel without OnAction renders a disabled native button. Optional
// *Func fields override their static counterparts reactively when non-nil.
type TaskChecklistOptions struct {
	Title            string
	TitleFunc        func() string
	Description      string
	DescriptionFunc  func() string
	Items            []TaskChecklistItem
	ItemsFunc        func() []TaskChecklistItem
	ShowSummary      bool
	ShowSummaryFunc  func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	OnAction         func(id string)
	OnActionFunc     func() func(id string)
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
func TaskChecklist(o TaskChecklistOptions) ui.Element {
	c := ui.Current()

	readTitleRaw, _ := readers.Option(o.Title, o.TitleFunc)
	readDesc, _ := readers.Option(o.Description, o.DescriptionFunc)

	readShowSummary, _ := readers.Option(o.ShowSummary, o.ShowSummaryFunc)
	readReduceOpt, _ := readers.Option(o.ReduceMotion, o.ReduceMotionFunc)
	readOnAction := readers.Live(o.OnAction, o.OnActionFunc)

	readTitle := ui.NewMemo(func() string {
		if t := readTitleRaw(); t != "" {
			return t
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "checklistLabel", nil)
	})

	snapMemo := ui.NewMemoFunc(func() *checklistSnapshot {
		items := readers.Resolve(o.Items, o.ItemsFunc)
		keys := make([]string, len(items))
		byKey := make(map[string]TaskChecklistItem, len(items))
		counts := make(map[string]int, len(items))
		done := 0
		for i, it := range items {
			keys[i] = itemKey(counts, it.ID)
			byKey[keys[i]] = it
			if it.State == statuspkg.StatusDone {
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

	hasActionCallback := ui.NewMemo(func() bool { return readOnAction() != nil })
	generation := mount.OwnerGeneration(hasActionCallback.Get)
	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceSection),
	).Role(ui.RoleGroup).Label(readTitle.Get)
	rootProbe := paintutil.ObserveHost(root)
	tokens := rootProbe.Tokens()

	root.Children(func() {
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
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Section), s.TextColor(tok.Text.Primary))
					}),
				)
				ui.Show(func() bool {
					return readShowSummary() && snapMemo.Get().total > 0
				}, func() {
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
			})
			ui.Show(func() bool { return readDesc() != "" }, func() {
				ui.Text(readDesc).Style(
					s.LineHeight(1.6),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Muted))
					}),
				)
			})
		})

		ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(theme.SpaceControl),
		).Role(ui.RoleList).Label(readTitle.Get).Children(func() {
			ui.Show(func() bool { return snapMemo.Get().total == 0 }, func() {
				ui.Text(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "checklistEmpty", nil)
				}).Style(paintutil.MutedText(tokens))
			})

			ui.For[string, string](func() []string { return snapMemo.Get().keys }, func(k string) string { return k }, func(rowKey string) {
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
								"state": it.State.TextIn(c),
							})
						}).Children(func() {
							statuspkg.TaskMarker(statuspkg.TaskMarkerOptions{
								StateFunc:        func() statuspkg.State { return readItem.Get().State },
								ReduceMotionFunc: readReduceOpt,
							}).Style(s.MarginTop(3))
							ui.Text(func() string { return readItem.Get().Title }).Style(
								s.LineHeight(1.55),
								s.MinWidth(0),
								s.Grow(1),
								s.Dynamic(func() s.Attr {
									tok := tokens.Get()
									st := readItem.Get().State
									switch st {
									case statuspkg.StatusDone:
										return s.Of(
											s.FontSize(tok.Typography.Body),
											s.FontWeight(400),
											s.TextColor(tok.Text.Muted),
											s.Strikethrough(true),
										)
									case statuspkg.StatusRunning:
										return s.Of(
											s.FontSize(tok.Typography.Body),
											s.FontWeight(500),
											s.TextColor(tok.Text.Primary),
											s.Strikethrough(false),
										)
									case statuspkg.StatusFailed:
										return s.Of(
											s.FontSize(tok.Typography.Body),
											s.FontWeight(400),
											s.TextColor(tok.Status.Danger.Text),
											s.Strikethrough(false),
										)
									default:
										return s.Of(
											s.FontSize(tok.Typography.Body),
											s.FontWeight(400),
											s.TextColor(tok.Text.Muted),
											s.Strikethrough(false),
										)
									}
								}),
							).AccessHidden(true)
						})

						ui.Show(func() bool { return readItem.Get().ActionLabel != "" }, func() {
							actionDisabled := ui.NewMemo(func() bool { return !hasActionCallback.Get() })
							btn := button.Button(
								func() string { return readItem.Get().ActionLabel },
								button.Options{
									Style: button.Style{
										Variant:          button.Quiet,
										Size:             button.Small,
										DisabledFunc:     actionDisabled.Get,
										ReduceMotionFunc: readReduceOpt,
									},
								},
							).Label(func() string {
								it := readItem.Get()
								return i18n.TextFor(i18n.ResolveLocaleIn(c), "checklistAction", map[string]any{
									"action": it.ActionLabel,
									"task":   it.Title,
								})
							})

							guard := mount.GuardPress(btn, rootProbe, generation, func() bool {
								return readItem.Peek().ActionLabel == "" || !hasActionCallback.Peek()
							})
							btn.OnClick(func() {
								if !guard.AllowClick() {
									return
								}
								var fn func(string)
								readers.Untrack(func() { fn = readOnAction() })
								if fn != nil {
									fn(readItem.Peek().ID)
								}
							})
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
	})

	return root
}
