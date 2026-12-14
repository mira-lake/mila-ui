package threadpanel

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// EnvironmentCardLabels supplies optional caller-localized labels for
// EnvironmentCard. Empty fields fall back to concise English defaults.
type EnvironmentCardLabels struct {
	Title       string
	Environment string
	Node        string
	Branch      string
	Model       string
	Directory   string
}

func (l EnvironmentCardLabels) resolved() EnvironmentCardLabels {
	if l.Title == "" {
		l.Title = "Environment"
	}
	if l.Environment == "" {
		l.Environment = "Env"
	}
	if l.Node == "" {
		l.Node = "Node"
	}
	if l.Branch == "" {
		l.Branch = "Branch"
	}
	if l.Model == "" {
		l.Model = "Model"
	}
	if l.Directory == "" {
		l.Directory = "Dir"
	}
	return l
}

// EnvironmentCardOptions configures a compact expandable execution-environment
// summary card for CompanionPane.
type EnvironmentCardOptions struct {
	Summary     string
	Environment string
	Node        string
	Branch      string
	Model       string
	Directory   string
	ExtraItems  []descriptions.DescriptionItem
	Icon        *ui.SVG
	LabelWidth  float32
	Labels      EnvironmentCardLabels
}

// EnvironmentCard renders a compact expandable companion card summarizing a
// session's execution environment, node, branch, active model, and working
// directory using card.ExpandableCard, descriptions.Descriptions, and
// descriptions.PathValue.
func EnvironmentCard(expanded *bool, o EnvironmentCardOptions) ui.Element {
	labels := o.Labels.resolved()

	icon := o.Icon
	if icon == nil {
		icon = icons.Monitor()
	}
	labelWidth := o.LabelWidth
	if labelWidth <= 0 {
		labelWidth = 48
	}

	summary := strings.TrimSpace(o.Summary)
	if summary == "" {
		summary = o.Node
		if o.Branch != "" {
			if summary != "" {
				summary += " · " + o.Branch
			} else {
				summary = o.Branch
			}
		}
		if summary == "" {
			summary = o.Environment
		}
		if summary == "" {
			summary = o.Model
		}
	}

	var summaryFn func()
	if summary != "" {
		summaryFn = func() {
			ui.Text(summary).Style(style.SingleLine(true), style.Ellipsis("…"))
		}
	}

	return card.ExpandableCard(fieldSignal(expanded), card.ExpandableCardOptions{
		Title:   prop.Str(labels.Title),
		Icon:    icon,
		Summary: summaryFn,
	}, func() {
		items := make([]descriptions.DescriptionItem, 0, 5+len(o.ExtraItems))
		if o.Environment != "" {
			items = append(items, descriptions.DescriptionItem{
				ID:         "env",
				Label:      prop.Str(labels.Environment),
				SingleLine: true,
				Value:      prop.Str(o.Environment),
			})
		}
		if o.Node != "" {
			items = append(items, descriptions.DescriptionItem{
				ID:         "node",
				Label:      prop.Str(labels.Node),
				SingleLine: true,
				Value:      prop.Str(o.Node),
			})
		}
		if o.Branch != "" {
			items = append(items, descriptions.DescriptionItem{
				ID:         "branch",
				Label:      prop.Str(labels.Branch),
				SingleLine: true,
				Value:      prop.Str(o.Branch),
			})
		}
		if o.Model != "" {
			items = append(items, descriptions.DescriptionItem{
				ID:         "model",
				Label:      prop.Str(labels.Model),
				SingleLine: true,
				Value:      prop.Str(o.Model),
			})
		}
		if o.Directory != "" {
			dir := o.Directory
			items = append(items, descriptions.DescriptionItem{
				ID:         "dir",
				Label:      prop.Str(labels.Directory),
				SingleLine: true,
				Content: func() {
					descriptions.PathValue(dir, descriptions.PathValueOptions{
						Compact: true,
						Mono:    true,
					}).Style(style.Width(style.Fill)).Style(style.MinWidth(0))
				},
			})
		}
		items = append(items, o.ExtraItems...)

		descriptions.Descriptions(items, descriptions.Options{
			Label:      prop.Str(labels.Title),
			Compact:    true,
			LabelWidth: labelWidth,
		})
	})
}

// WorkerItem describes one active, attention-needing, or settled worker row
// rendered inside CompanionCollabCard.
type WorkerItem struct {
	ID            string
	Title         string
	ProviderIcon  *ui.SVG
	Runtime       status.SessionRuntimeKind
	KindLabel     string
	Duration      string
	Tone          status.SessionTone
	QueuePaused   bool
	Completed     bool
	Relation      CollabRelation
	Subscription  CollabSubscription
	DeliveryMode  CollabDeliveryMode
	Origin        CollabOrigin
	Worktree      string
	Summary       string
	TotalDuration string
	UpdatedText   string
	OnClick       func()
}

// CompanionCollabCardLabels supplies optional caller-localized strings for
// CompanionCollabCard. Empty fields fall back to concise English defaults.
type CompanionCollabCardLabels struct {
	Title       string
	OpenPanel   string
	ActiveCount string
	Empty       string
	AllSettled  string
}

func (l CompanionCollabCardLabels) resolved() CompanionCollabCardLabels {
	if l.Title == "" {
		l.Title = "Collaboration"
	}
	if l.OpenPanel == "" {
		l.OpenPanel = "Open collaboration panel"
	}
	if l.Empty == "" {
		l.Empty = "No active workers"
	}
	return l
}

// CompanionCollabCardOptions configures a lightweight companion collaboration
// summary card showing workers, optional inline runtime tags, slow hover-card
// details, and an optional drill-down action.
type CompanionCollabCardOptions struct {
	Workers         []WorkerItem
	TotalWorkers    int
	Icon            *ui.SVG
	ShowRuntimeTags bool
	HoverScope      *hovercard.Scope
	OnOpenPanel     func()
	OnClickWorker   func(id string)
	Labels          CompanionCollabCardLabels
	ReduceMotion    bool
}

type companionLocalHoverScope struct {
	scope hovercard.Scope
}

// Close dismisses any active hover card owned by the card-local scope.
func (s *companionLocalHoverScope) Close() error {
	s.scope.Close()
	return nil
}

// CompanionCollabCard renders a lightweight expandable companion card for
// collaboration workers. Each row places [provider/fallback icon + title] on
// the left and [optional runtime tag when ShowRuntimeTags is enabled +
// active-only elapsed duration + trailing quiet CircleCheck or SessionStatusDot]
// on the right, attaching a slow left-opening hovercard.HoverCard when secondary
// metadata is present.
func CompanionCollabCard(expanded *bool, o CompanionCollabCardOptions) ui.Element {
	tokens := theme.TokensOf()
	reduced := motion.Reduced(o.ReduceMotion).Peek()
	captionSize := func() float32 { return tokens.Get().Typography.Caption }
	labelSize := func() float32 { return tokens.Get().Typography.Label }
	primaryInk := func() style.Color { return tokens.Get().Text.Primary }
	secondaryInk := func() style.Color { return tokens.Get().Text.Secondary }
	mutedInk := func() style.Color { return tokens.Get().Text.Muted }
	labels := o.Labels.resolved()

	icon := o.Icon
	if icon == nil {
		icon = icons.Users()
	}

	type companionWorkerEntry struct {
		key    string
		worker WorkerItem
	}
	entries := make([]companionWorkerEntry, 0, len(o.Workers))
	seenID := make(map[string]bool, len(o.Workers))
	activeCount := 0
	for i, w := range o.Workers {
		var key string
		if w.ID != "" {
			if seenID[w.ID] {
				continue
			}
			seenID[w.ID] = true
			key = "id:" + w.ID
		} else {
			key = fmt.Sprintf("anon:%d", i)
		}
		if !w.Completed {
			activeCount++
		}
		entries = append(entries, companionWorkerEntry{key: key, worker: w})
	}
	var actions func()
	if o.OnOpenPanel != nil {
		openLabel := labels.OpenPanel
		actions = func() {
			b := onPanelClick(button.IconButton(openLabel, icons.ArrowUpRight(), button.Style{
				Variant: button.Quiet,
				Size:    button.Compact,
			}).Key("companion-collab-open").Tooltip(openLabel), o.OnOpenPanel)
			b.Style(theme.Style(func(tok *theme.Tokens) style.Attr {
				return style.Of(style.TextColor(tok.Text.Faint), style.Hover(style.TextColor(tok.Text.Primary)), style.FocusVisible(style.TextColor(tok.Text.Primary)))
			}))
		}
	}

	return card.ExpandableCard(fieldSignal(expanded), card.ExpandableCardOptions{
		Title: prop.Str(labels.Title),
		Icon:  icon,
		Summary: func() {
			if activeCount > 0 {
				text := labels.ActiveCount
				if text == "" {
					text = fmt.Sprintf("%d active", activeCount)
				}
				ui.Text(text).Style(style.FontFeatures("tnum"), style.SingleLine(true))
			} else if o.TotalWorkers > 0 {
				ui.Textf("%d", o.TotalWorkers).Style(style.FontFeatures("tnum"), style.SingleLine(true))
			} else if len(entries) > 0 {
				ui.Textf("%d", len(entries)).Style(style.FontFeatures("tnum"), style.SingleLine(true))
			}
		},
		Actions: actions,
	}, func() {
		if len(entries) == 0 {
			msg := labels.Empty
			if o.TotalWorkers > 0 {
				if labels.AllSettled != "" {
					msg = labels.AllSettled
				} else {
					msg = fmt.Sprintf("All settled (%d total related workers)", o.TotalWorkers)
				}
			}
			ui.Text(msg).Style(style.FontSize(captionSize), style.TextColor(mutedInk))
			return
		}

		listCol := ui.Column().Key("companion-collab-workers").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceHairline))
		hoverScope := o.HoverScope
		if hoverScope == nil {
			hoverScope = &hovercard.Scope{}
			ui.OnCleanup(hoverScope.Close)
		}

		listCol.Children(func() {
			for _, entry := range entries {
				worker := entry.worker
				rowKey := entry.key
				effectiveTone := collabEffectiveTone(worker.Tone)
				runtimeKind := effectiveCollabRuntime(worker.Relation, worker.Runtime)
				completedCheck := worker.Completed && effectiveTone != status.SessionError
				kindText := ""
				if worker.Relation != CollabRelationSubagent {
					kindText = strings.TrimSpace(worker.KindLabel)
				}
				leadIcon := companionWorkerIcon(worker, runtimeKind)
				titleInk := primaryInk
				if worker.Completed {
					titleInk = secondaryInk
				}
				completedLabel := ""
				if completedCheck {
					completedLabel = panelText("threadPanelCollabStatusCompleted", nil)
				}

				rowBtn := button.Button(worker.Title, button.Options{
					Style: button.Style{
						Variant: button.Quiet,
						Size:    button.Small,
					},
					Content: func() {
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceMicro), style.Align(style.Center)).Children(func() {
							ui.Icon(leadIcon).Key("provider").
								Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), style.TextColor(mutedInk), style.NoShrink(true)).AccessHidden(true)

							ui.Text(worker.Title).Key("title").
								Style(style.FontSize(labelSize), style.TextColor(titleInk), style.SingleLine(true), style.Ellipsis("…"), style.Grow(1), style.MinWidth(0))

							if o.ShowRuntimeTags {
								if runtimeKind != "" {
									rk := runtimeKind
									status.SessionRuntimeTag(func() status.SessionRuntimeKind { return rk }, status.SessionRuntimeOptions{}).Key("runtime")
								} else if kindText != "" {
									renderCompanionKindTag(kindText)
								}
							}

							if !worker.Completed && worker.Duration != "" {
								ui.Text(worker.Duration).Key("duration").
									Style(style.FontSize(captionSize), style.FontFeatures("tnum"), style.TextColor(mutedInk), style.SingleLine(true), style.NoShrink(true))
							}

							if completedCheck {
								ui.Box().Key("status").Style(style.Width(14), style.Height(14), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).
									Role(ui.RoleStatus).Label(completedLabel).Children(func() {
									ui.Icon(icons.CircleCheck()).Style(style.Width(13), style.Height(13), style.TextColor(mutedInk)).AccessHidden(true)
								})
							} else {
								et := effectiveTone
								qp := worker.QueuePaused
								withPanelReduced(reduced, func() {
									status.SessionStatusDot(func() status.SessionTone { return et }, status.SessionStatusOptions{
										QueuePaused: prop.Flag(qp),
									}).Key("status")
								})
							}
						})
					},
				}).Key(threadPanelSafeKey("companion-worker-", rowKey)).Style(style.Width(style.Fill)).Style(style.Padding(0, theme.SpaceMicro))

				switch {
				case worker.OnClick != nil:
					onPanelClick(rowBtn, worker.OnClick)
				case worker.ID != "" && o.OnClickWorker != nil:
					id := worker.ID
					onPanelClick(rowBtn, func() { o.OnClickWorker(id) })
				case o.OnOpenPanel != nil:
					onPanelClick(rowBtn, o.OnOpenPanel)
				}

				if companionWorkerHasHoverMeta(worker, runtimeKind, kindText) {
					withPanelOverlayReduced(reduced, func() {
						hovercard.HoverCard(rowBtn, hovercard.Options{
							ID:        rowKey,
							Scope:     hoverScope,
							Placement: hovercard.StartStart,
							Width:     268,
							OpenDelay: hovercard.SlowOpenDelay,
							WarmDelay: hovercard.SlowWarmDelay,
						}, func() {
							// The shared preview resolves its metadata styles when mounted.
							ui.DynamicOn(tokens.Get, func(*theme.Tokens) {
								renderCompanionWorkerHoverCard(worker, leadIcon, effectiveTone, runtimeKind, kindText, completedCheck, reduced)
							})
						})
					})
				}
			}
		})
	})
}

func companionWorkerIcon(w WorkerItem, runtimeKind status.SessionRuntimeKind) *ui.SVG {
	if w.ProviderIcon != nil {
		return w.ProviderIcon
	}
	if w.Relation == CollabRelationSubagent {
		return icons.Bot()
	}
	switch runtimeKind {
	case status.RuntimeCLI:
		return icons.Terminal()
	case status.RuntimeExec:
		return icons.Cpu()
	}
	if w.Relation != "" {
		return icons.Sparkles()
	}
	return icons.Bot()
}

func companionWorkerHasHoverMeta(w WorkerItem, runtimeKind status.SessionRuntimeKind, kindText string) bool {
	return strings.TrimSpace(w.Summary) != "" ||
		w.Origin != CollabOriginFresh ||
		w.Subscription != "" ||
		w.DeliveryMode != "" ||
		strings.TrimSpace(w.Worktree) != "" ||
		strings.TrimSpace(w.TotalDuration) != "" ||
		strings.TrimSpace(w.UpdatedText) != "" ||
		runtimeKind != "" ||
		kindText != "" ||
		w.Relation != ""
}

func renderCompanionWorkerHoverCard(
	w WorkerItem,
	leadIcon *ui.SVG,
	effectiveTone status.SessionTone,
	runtimeKind status.SessionRuntimeKind,
	kindText string,
	completedCheck bool,
	reduced bool,
) {
	statusText := status.SessionStatusText(effectiveTone)
	if completedCheck {
		statusText = panelText("threadPanelCollabStatusCompleted", nil)
	}

	dur := strings.TrimSpace(w.TotalDuration)
	if dur == "" && !w.Completed {
		dur = strings.TrimSpace(w.Duration)
	}
	fields := buildCollabHoverFields(collabHoverMetaSpec{
		relation:     w.Relation,
		subscription: formatCollabSubscriptionSummary(w.Relation, w.Subscription, w.DeliveryMode, true),
		originText:   collabOriginLabel(w.Origin),
		runtimeKind:  runtimeKind,
		kindLabel:    kindText,
		worktree:     w.Worktree,
		duration:     dur,
	})

	renderCollabHoverCardBody(collabHoverCardData{
		icon:        leadIcon,
		title:       w.Title,
		statusText:  statusText,
		completed:   completedCheck,
		tone:        effectiveTone,
		queuePaused: w.QueuePaused,
		summary:     strings.TrimSpace(w.Summary),
		fields:      fields,
		footer:      strings.TrimSpace(w.UpdatedText),
		reduced:     reduced,
	})
}

func renderCompanionKindTag(text string) {
	tag.Tag(text, tag.Options{
		Tone: func() tag.Tone { return tag.TagNeutral },
		Size: tag.TagMicro,
	}).Key("kind").Style(style.MinHeight(18)).Style(style.MaxWidth(72)).Style(style.Padding(0, theme.SpaceInline)).
		Style(theme.Style(func(tok *theme.Tokens) style.Attr { return style.Radius(tok.Radius.Control) })).Role(ui.RoleGroup).Label(text)
}

// CompanionPlanCardLabels supplies optional caller-localized labels for
// CompanionPlanCard. Empty fields fall back to concise English defaults.
type CompanionPlanCardLabels struct {
	Title string
	Empty string
}

func (l CompanionPlanCardLabels) resolved() CompanionPlanCardLabels {
	if l.Title == "" {
		l.Title = "Execution plan"
	}
	if l.Empty == "" {
		l.Empty = "No active plan"
	}
	return l
}

// CompanionPlanCardOptions configures CompanionPlanCard inside CompanionPane.
type CompanionPlanCardOptions struct {
	Labels       CompanionPlanCardLabels
	ReduceMotion bool
}

// CompanionPlanCard renders an expandable companion card summarizing a
// session's execution plan using card.ExpandableCard, progressring.Ring, and
// checklist.TodoList.
func CompanionPlanCard(expanded *bool, items []checklist.TodoItem, o CompanionPlanCardOptions) ui.Element {
	labels := o.Labels.resolved()
	done, active := 0, 0
	for _, item := range items {
		switch item.Status {
		case checklist.TodoCompleted:
			done++
		case checklist.TodoInProgress:
			active++
		}
	}
	total := len(items)
	return card.ExpandableCard(fieldSignal(expanded), card.ExpandableCardOptions{
		Title: prop.Str(labels.Title),
		Leading: func() {
			withPanelReduced(o.ReduceMotion, func() {
				progressring.Ring(total, done, progressring.Options{
					InProgress: func() int { return active },
					Size:       progressring.Medium,
					Center:     prop.Str(fmt.Sprint(done)),
				})
			})
		},
		Summary: func() {
			ui.Textf("%d / %d", done, total).
				Style(style.FontFeatures("tnum"), style.SingleLine(true))
		},
	}, func() {
		if total == 0 {
			ui.Text(labels.Empty).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
				return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Muted))
			}))
			return
		}
		withPanelReduced(o.ReduceMotion, func() {
			checklist.TodoList(items, checklist.TodoOptions{
				Title: prop.Str(labels.Title),
			}).Key("plan-list")
		}, style.Width(style.Fill), style.MinWidth(0))
	})
}
