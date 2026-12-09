package threadpanel

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/status"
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
func EnvironmentCard(c *ui.Context, expanded *bool, o EnvironmentCardOptions) ui.Element {
	tok := theme.TokensOf(c)
	captionSize := tok.Typography.Caption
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
			ui.Text(c, summary).FontSize(captionSize).SingleLine().Ellipsis("…")
		}
	}

	return card.ExpandableCard(c, expanded, card.ExpandableCardOptions{
		Title:   labels.Title,
		Icon:    icon,
		Summary: summaryFn,
	}, func() {
		items := make([]descriptions.DescriptionItem, 0, 5+len(o.ExtraItems))
		if o.Environment != "" {
			items = append(items, descriptions.DescriptionItem{
				ID:         "env",
				Label:      labels.Environment,
				SingleLine: true,
				Value:      o.Environment,
			})
		}
		if o.Node != "" {
			items = append(items, descriptions.DescriptionItem{
				ID:         "node",
				Label:      labels.Node,
				SingleLine: true,
				Value:      o.Node,
			})
		}
		if o.Branch != "" {
			items = append(items, descriptions.DescriptionItem{
				ID:         "branch",
				Label:      labels.Branch,
				SingleLine: true,
				Value:      o.Branch,
			})
		}
		if o.Model != "" {
			items = append(items, descriptions.DescriptionItem{
				ID:         "model",
				Label:      labels.Model,
				SingleLine: true,
				Value:      o.Model,
			})
		}
		if o.Directory != "" {
			dir := o.Directory
			items = append(items, descriptions.DescriptionItem{
				ID:         "dir",
				Label:      labels.Directory,
				SingleLine: true,
				Content: func() {
					descriptions.PathValue(c, dir, descriptions.PathValueOptions{
						Compact: true,
						Mono:    true,
					}).FillWidth().MinWidth(0)
				},
			})
		}
		items = append(items, o.ExtraItems...)

		descriptions.Descriptions(c, descriptions.Options{
			Label:      labels.Title,
			Compact:    true,
			LabelWidth: labelWidth,
			Items:      items,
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
func CompanionCollabCard(c *ui.Context, expanded *bool, o CompanionCollabCardOptions) ui.Element {
	tok := theme.TokensOf(c)
	reduced := motion.Reduced(c, o.ReduceMotion)
	captionSize := tok.Typography.Caption
	labelSize := tok.Typography.Label
	primaryInk := tok.Text.Primary
	secondaryInk := tok.Text.Secondary
	mutedInk := tok.Text.Muted
	faintInk := tok.Text.Faint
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
			b := button.IconButton(c.Key("companion-collab-open"), openLabel, icons.ArrowUpRight(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				ReduceMotion: reduced,
			}).Tooltip(openLabel).OnClick(o.OnOpenPanel)
			if !b.Hovered() && !b.Pressed() && !b.Focused() && !b.FocusVisible() {
				b.TextColor(faintInk)
			} else {
				b.TextColor(primaryInk)
			}
		}
	}

	return card.ExpandableCard(c, expanded, card.ExpandableCardOptions{
		Title: labels.Title,
		Icon:  icon,
		Summary: func() {
			if activeCount > 0 {
				text := labels.ActiveCount
				if text == "" {
					text = fmt.Sprintf("%d active", activeCount)
				}
				ui.Text(c, text).FontSize(captionSize).FontFeatures("tnum").SingleLine()
			} else if o.TotalWorkers > 0 {
				ui.Text(c, fmt.Sprintf("%d", o.TotalWorkers)).FontSize(captionSize).FontFeatures("tnum").SingleLine()
			} else if len(entries) > 0 {
				ui.Text(c, fmt.Sprintf("%d", len(entries))).FontSize(captionSize).FontFeatures("tnum").SingleLine()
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
			ui.Text(c, msg).FontSize(captionSize).TextColor(mutedInk)
			return
		}

		listCol := ui.Column(c.Key("companion-collab-workers")).FillWidth().MinWidth(0).Gap(theme.SpaceHairline)
		hoverScope := o.HoverScope
		if hoverScope == nil {
			if local := ui.Local(listCol, "companion-collab-hover-scope", func() companionLocalHoverScope {
				return companionLocalHoverScope{}
			}); local != nil {
				hoverScope = &local.scope
			}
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
					completedLabel = panelText(c, "threadPanelCollabStatusCompleted", nil)
				}

				c.Key(threadPanelSafeKey("companion-worker-", rowKey))
				rowBtn := button.Button(c, worker.Title, button.Options{
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Small,
						ReduceMotion: reduced,
					},
					Content: func() {
						ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
							ui.Icon(c.Key("provider"), leadIcon).
								Size(theme.IconSmall, theme.IconSmall).
								TextColor(mutedInk).Shrink(0).AccessHidden(true)

							ui.Text(c.Key("title"), worker.Title).
								FontSize(labelSize).TextColor(titleInk).
								SingleLine().Ellipsis("…").Grow(1).MinWidth(0)

							if o.ShowRuntimeTags {
								if runtimeKind != "" {
									c.Key("runtime")
									status.SessionRuntimeTag(c, status.SessionRuntimeOptions{
										Kind: runtimeKind,
									})
								} else if kindText != "" {
									renderCompanionKindTag(c, kindText, tok)
								}
							}

							if !worker.Completed && worker.Duration != "" {
								ui.Text(c.Key("duration"), worker.Duration).
									FontSize(captionSize).FontFeatures("tnum").
									TextColor(mutedInk).SingleLine().Shrink(0)
							}

							if completedCheck {
								ui.Box(c.Key("status")).Size(14, 14).Shrink(0).Center().
									Role(ui.RoleStatus).Label(completedLabel).Children(func() {
									ui.Icon(c, icons.CircleCheck()).Size(13, 13).TextColor(mutedInk).AccessHidden(true)
								})
							} else {
								c.Key("status")
								status.SessionStatusDot(c, status.SessionStatusOptions{
									Tone:         effectiveTone,
									Unread:       false,
									QueuePaused:  worker.QueuePaused,
									ReduceMotion: reduced,
								})
							}
						})
					},
				}).FillWidth().Padding(0, theme.SpaceMicro)

				switch {
				case worker.OnClick != nil:
					rowBtn.OnClick(worker.OnClick)
				case worker.ID != "" && o.OnClickWorker != nil:
					id := worker.ID
					rowBtn.OnClick(func() { o.OnClickWorker(id) })
				case o.OnOpenPanel != nil:
					rowBtn.OnClick(o.OnOpenPanel)
				}

				if companionWorkerHasHoverMeta(worker, runtimeKind, kindText) {
					hovercard.HoverCard(c, rowBtn, hovercard.Options{
						ID:           rowKey,
						Scope:        hoverScope,
						Placement:    hovercard.StartStart,
						Width:        268,
						OpenDelay:    hovercard.SlowOpenDelay,
						WarmDelay:    hovercard.SlowWarmDelay,
						ReduceMotion: reduced,
					}, func() {
						renderCompanionWorkerHoverCard(c, worker, leadIcon, effectiveTone, runtimeKind, kindText, completedCheck, reduced)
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
	c *ui.Context,
	w WorkerItem,
	leadIcon *ui.SVG,
	effectiveTone status.SessionTone,
	runtimeKind status.SessionRuntimeKind,
	kindText string,
	completedCheck bool,
	reduced bool,
) {
	statusText := status.SessionStatusText(c, effectiveTone)
	if completedCheck {
		statusText = panelText(c, "threadPanelCollabStatusCompleted", nil)
	}

	dur := strings.TrimSpace(w.TotalDuration)
	if dur == "" && !w.Completed {
		dur = strings.TrimSpace(w.Duration)
	}
	fields := buildCollabHoverFields(c, collabHoverMetaSpec{
		relation:     w.Relation,
		subscription: formatCollabSubscriptionSummary(c, w.Relation, w.Subscription, w.DeliveryMode, true),
		originText:   collabOriginLabel(c, w.Origin),
		runtimeKind:  runtimeKind,
		kindLabel:    kindText,
		worktree:     w.Worktree,
		duration:     dur,
	})

	renderCollabHoverCardBody(c, collabHoverCardData{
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

func renderCompanionKindTag(c *ui.Context, text string, tok theme.Tokens) {
	tone := tok.Status.Neutral
	ui.Row(c.Key("kind")).
		MinHeight(18).Shrink(0).MinWidth(0).MaxWidth(72).
		Padding(0, theme.SpaceInline).AlignItems(ui.Center).Justify(ui.Center).
		Radius(tok.Radius.Control).Background(tone.Surface).Border(theme.BorderWidthBase, tone.Border).
		Role(ui.RoleGroup).Label(text).
		Children(func() {
			ui.Text(c, text).
				FontSize(tok.Typography.Micro).FontWeight(500).
				TextColor(tone.Text).SingleLine().Ellipsis("…").AccessHidden(true)
		})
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
func CompanionPlanCard(c *ui.Context, expanded *bool, items []checklist.TodoItem, o CompanionPlanCardOptions) ui.Element {
	tok := theme.TokensOf(c)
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
	return card.ExpandableCard(c, expanded, card.ExpandableCardOptions{
		Title: labels.Title,
		Leading: func() {
			progressring.Ring(c, progressring.Options{
				Total:      total,
				Completed:  done,
				InProgress: active,
				Size:       progressring.Medium,
				Center:     fmt.Sprint(done),
			})
		},
		Summary: func() {
			ui.Text(c, fmt.Sprintf("%d / %d", done, total)).
				FontSize(tok.Typography.Caption).FontFeatures("tnum").SingleLine()
		},
	}, func() {
		if total == 0 {
			ui.Text(c, labels.Empty).
				FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
			return
		}
		c.Key("plan-list")
		checklist.TodoList(c, checklist.TodoOptions{
			Title:        labels.Title,
			Items:        items,
			ReduceMotion: o.ReduceMotion,
		})
	})
}
