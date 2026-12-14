package threadpanel

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// EnvironmentCardLabels supplies optional caller-localized labels for
// EnvironmentCard. Empty fields fall back to concise English defaults.
type EnvironmentCardLabels struct {
	Title       prop.Text
	Environment prop.Text
	Node        prop.Text
	Branch      prop.Text
	Model       prop.Text
	Directory   prop.Text
}

// EnvironmentCardOptions configures a compact expandable execution-environment
// summary card for CompanionPane.
type EnvironmentCardOptions struct {
	Summary     prop.Text
	Environment prop.Text
	Node        prop.Text
	Branch      prop.Text
	Model       prop.Text
	Directory   prop.Text
	ExtraItems  []descriptions.DescriptionItem
	Icon        func() *ui.SVG
	LabelWidth  float32
	Labels      EnvironmentCardLabels
}

// EnvironmentCard renders a compact expandable companion card summarizing a
// session's execution environment, node, branch, active model, and working
// directory using card.ExpandableCard, descriptions.Descriptions, and
// descriptions.PathValue.
func EnvironmentCard(expanded *ui.Signal[bool], o EnvironmentCardOptions) ui.Element {
	titleText := propTextOr(o.Labels.Title, "Environment")
	envLabel := propTextOr(o.Labels.Environment, "Env")
	nodeLabel := propTextOr(o.Labels.Node, "Node")
	branchLabel := propTextOr(o.Labels.Branch, "Branch")
	modelLabel := propTextOr(o.Labels.Model, "Model")
	dirLabel := propTextOr(o.Labels.Directory, "Dir")

	labelWidth := o.LabelWidth
	if labelWidth <= 0 {
		labelWidth = 48
	}

	readSummary := func() string {
		if s := strings.TrimSpace(prop.ReadText(o.Summary)); s != "" {
			return s
		}
		summary := prop.ReadText(o.Node)
		if branch := prop.ReadText(o.Branch); branch != "" {
			if summary != "" {
				summary += " · " + branch
			} else {
				summary = branch
			}
		}
		if summary == "" {
			summary = prop.ReadText(o.Environment)
		}
		if summary == "" {
			summary = prop.ReadText(o.Model)
		}
		return summary
	}

	var summaryFn func()
	if o.Summary != nil || o.Node != nil || o.Branch != nil || o.Environment != nil || o.Model != nil {
		hasSummary := ui.NewMemo(func() bool { return readSummary() != "" })
		summaryFn = func() {
			ui.Show(hasSummary, func() {
				ui.Text(readSummary).Style(style.SingleLine(true), style.Ellipsis("…"))
			})
		}
	}

	cardOpts := card.ExpandableCardOptions{
		Title:   titleText,
		Summary: summaryFn,
	}
	if o.Icon != nil {
		iconFn := o.Icon
		tokens := theme.TokensOf()
		cardOpts.Leading = func() {
			ui.Icon(func() *ui.SVG {
				if g := iconFn(); g != nil {
					return g
				}
				return icons.Monitor()
			}).Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), paintutil.MutedText(tokens), style.NoShrink(true)).AccessHidden(true)
		}
	} else {
		cardOpts.Icon = icons.Monitor()
	}

	buildItems := func() []descriptions.DescriptionItem {
		items := make([]descriptions.DescriptionItem, 0, 5+len(o.ExtraItems))
		if prop.ReadText(o.Environment) != "" {
			items = append(items, descriptions.DescriptionItem{
				ID:         "env",
				Label:      envLabel,
				SingleLine: true,
				Value:      o.Environment,
			})
		}
		if prop.ReadText(o.Node) != "" {
			items = append(items, descriptions.DescriptionItem{
				ID:         "node",
				Label:      nodeLabel,
				SingleLine: true,
				Value:      o.Node,
			})
		}
		if prop.ReadText(o.Branch) != "" {
			items = append(items, descriptions.DescriptionItem{
				ID:         "branch",
				Label:      branchLabel,
				SingleLine: true,
				Value:      o.Branch,
			})
		}
		if prop.ReadText(o.Model) != "" {
			items = append(items, descriptions.DescriptionItem{
				ID:         "model",
				Label:      modelLabel,
				SingleLine: true,
				Value:      o.Model,
			})
		}
		if prop.ReadText(o.Directory) != "" {
			dirText := o.Directory
			items = append(items, descriptions.DescriptionItem{
				ID:         "dir",
				Label:      dirLabel,
				SingleLine: true,
				Content: func() {
					descriptions.PathValue(dirText, descriptions.PathValueOptions{
						Compact: true,
						Mono:    true,
					}).Style(style.Width(style.Fill), style.MinWidth(0))
				},
			})
		}
		items = append(items, o.ExtraItems...)
		return items
	}

	return card.ExpandableCard(expanded, cardOpts, func() {
		descriptions.Descriptions(buildItems, descriptions.Options{
			Label:      titleText,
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
	Title       prop.Text
	OpenPanel   prop.Text
	ActiveCount prop.Text
	Empty       prop.Text
	AllSettled  prop.Text
}

// CompanionCollabCardOptions configures a lightweight companion collaboration
// summary card showing workers, optional inline runtime tags, slow hover-card
// details, and an optional drill-down action. Configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type CompanionCollabCardOptions struct {
	TotalWorkers    func() int
	Icon            func() *ui.SVG
	ShowRuntimeTags bool
	HoverScope      *hovercard.Scope
	OnOpenPanel     func()
	OnClickWorker   func(id string)
	Labels          CompanionCollabCardLabels
}

type companionWorkerEntry struct {
	key    string
	worker WorkerItem
}

func dedupeCompanionWorkers(workers []WorkerItem) ([]companionWorkerEntry, int) {
	entries := make([]companionWorkerEntry, 0, len(workers))
	seenID := make(map[string]bool, len(workers))
	activeCount := 0
	for i, w := range workers {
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
	return entries, activeCount
}

// CompanionCollabCard renders a lightweight expandable companion card for
// collaboration workers. Each row places [provider/fallback icon + title] on
// the left and [optional runtime tag when ShowRuntimeTags is enabled +
// active-only elapsed duration + trailing quiet CircleCheck or SessionStatusDot]
// on the right, attaching a slow left-opening hovercard.HoverCard when secondary
// metadata is present.
func CompanionCollabCard[V ui.ListValue[WorkerItem]](expanded *ui.Signal[bool], workers V, o CompanionCollabCardOptions) ui.Element {
	readWorkers, dyn, initWorkers := readers.LiveList[WorkerItem](workers)
	return companionCollabCard(expanded, readWorkers, dyn, initWorkers, o)
}

func companionCollabCard(
	expanded *ui.Signal[bool],
	readWorkers func() []WorkerItem,
	dyn bool,
	initWorkers []WorkerItem,
	o CompanionCollabCardOptions,
) ui.Element {
	tokens := theme.TokensOf()
	captionSize := func() float32 { return tokens.Get().Typography.Caption }
	labelSize := func() float32 { return tokens.Get().Typography.Label }
	primaryInk := func() style.Color { return tokens.Get().Text.Primary }
	secondaryInk := func() style.Color { return tokens.Get().Text.Secondary }
	mutedInk := func() style.Color { return tokens.Get().Text.Muted }

	titleText := propTextOr(o.Labels.Title, "Collaboration")
	openPanelText := propTextOr(o.Labels.OpenPanel, "Open collaboration panel")
	emptyText := propTextOr(o.Labels.Empty, "No active workers")

	readTotal := func() int {
		if o.TotalWorkers != nil {
			return o.TotalWorkers()
		}
		return 0
	}

	type workerListSnap struct {
		entries     []companionWorkerEntry
		activeCount int
	}
	readSnap := func() *workerListSnap {
		list := initWorkers
		if dyn {
			list = readWorkers()
		}
		entries, activeCount := dedupeCompanionWorkers(list)
		return &workerListSnap{entries: entries, activeCount: activeCount}
	}

	var actions func()
	if o.OnOpenPanel != nil {
		onOpen := o.OnOpenPanel
		actions = func() {
			b := bindPanelClick(button.IconButton(openPanelText, icons.ArrowUpRight(), button.Style{
				Variant: button.Quiet,
				Size:    button.Compact,
			}).Key("companion-collab-open").Tooltip(openPanelText), onOpen)
			b.Style(theme.Style(func(tok *theme.Tokens) style.Attr {
				return style.Of(
					style.TextColor(tok.Text.Faint),
					style.Hover(style.TextColor(tok.Text.Primary)),
					style.FocusVisible(style.TextColor(tok.Text.Primary)),
				)
			}))
		}
	}

	cardOpts := card.ExpandableCardOptions{
		Title: titleText,
		Summary: func() {
			summaryText := func() string {
				snap := readSnap()
				if snap.activeCount > 0 {
					if custom := prop.ReadText(o.Labels.ActiveCount); custom != "" {
						return custom
					}
					return fmt.Sprintf("%d active", snap.activeCount)
				}
				if total := readTotal(); total > 0 {
					return fmt.Sprintf("%d", total)
				}
				if len(snap.entries) > 0 {
					return fmt.Sprintf("%d", len(snap.entries))
				}
				return ""
			}
			has := ui.NewMemo(func() bool { return summaryText() != "" })
			ui.Show(has, func() {
				ui.Text(summaryText).Style(style.FontFeatures("tnum"), style.SingleLine(true))
			})
		},
		Actions: actions,
	}
	if o.Icon != nil {
		iconFn := o.Icon
		cardOpts.Leading = func() {
			ui.Icon(func() *ui.SVG {
				if g := iconFn(); g != nil {
					return g
				}
				return icons.Users()
			}).Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), paintutil.MutedText(tokens), style.NoShrink(true)).AccessHidden(true)
		}
	} else {
		cardOpts.Icon = icons.Users()
	}

	return card.ExpandableCard(expanded, cardOpts, func() {
		hoverScope := o.HoverScope
		if hoverScope == nil {
			hoverScope = &hovercard.Scope{}
			ui.OnCleanup(func() { hoverScope.Close() })
		}

		renderRow := func(entry companionWorkerEntry) {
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
								Role(ui.RoleStatus).Label(panelTextLive("threadPanelCollabStatusCompleted", nil)).Children(func() {
								ui.Icon(icons.CircleCheck()).Style(style.Width(13), style.Height(13), style.TextColor(mutedInk)).AccessHidden(true)
							})
						} else {
							et := effectiveTone
							qp := worker.QueuePaused
							status.SessionStatusDot(func() status.SessionTone { return et }, status.SessionStatusOptions{
								QueuePaused: prop.Flag(qp),
							}).Key("status")
						}
					})
				},
			}).Key(threadPanelSafeKey("companion-worker-", rowKey)).Style(style.Width(style.Fill), style.Padding(0, theme.SpaceMicro))

			switch {
			case worker.OnClick != nil:
				bindPanelClick(rowBtn, worker.OnClick)
			case worker.ID != "" && o.OnClickWorker != nil:
				id := worker.ID
				bindPanelClick(rowBtn, func() { o.OnClickWorker(id) })
			case o.OnOpenPanel != nil:
				bindPanelClick(rowBtn, o.OnOpenPanel)
			}

			if companionWorkerHasHoverMeta(worker, runtimeKind, kindText) {
				hovercard.HoverCard(rowBtn, hovercard.Options{
					ID:        rowKey,
					Scope:     hoverScope,
					Placement: hovercard.StartStart,
					Width:     268,
					OpenDelay: hovercard.SlowOpenDelay,
					WarmDelay: hovercard.SlowWarmDelay,
				}, func() {
					renderCompanionWorkerHoverCard(worker, leadIcon, effectiveTone, runtimeKind, kindText, completedCheck)
				})
			}
		}

		renderEmpty := func() {
			msg := func() string {
				if total := readTotal(); total > 0 {
					if settled := prop.ReadText(o.Labels.AllSettled); settled != "" {
						return settled
					}
					return fmt.Sprintf("All settled (%d total related workers)", total)
				}
				return emptyText()
			}
			ui.Text(msg).Style(style.FontSize(captionSize), style.TextColor(mutedInk))
		}

		if !dyn {
			entries, _ := dedupeCompanionWorkers(initWorkers)
			if len(entries) == 0 {
				renderEmpty()
				return
			}
			ui.Column().Key("companion-collab-workers").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceHairline)).Children(func() {
				for _, entry := range entries {
					renderRow(entry)
				}
			})
			return
		}

		entriesMemo := ui.NewMemoFunc(func() []companionWorkerEntry {
			entries, _ := dedupeCompanionWorkers(readWorkers())
			return entries
		}, nil)
		ui.Show(func() bool { return len(entriesMemo.Get()) == 0 }, renderEmpty, func() {
			ui.Column().Key("companion-collab-workers").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceHairline)).Children(func() {
				ui.For(entriesMemo.Get, func(e companionWorkerEntry) string { return e.key }, renderRow)
			})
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
) {
	c := ui.Current()
	mount.KeyedString(func() string { return i18n.ResolveLocaleIn(c) }, func(locale string) {
		statusText := ui.Untrack(func() string { return status.SessionStatusTextIn(c, effectiveTone) })
		if completedCheck {
			statusText = panelTextFor(locale, "threadPanelCollabStatusCompleted", nil)
		}

		dur := strings.TrimSpace(w.TotalDuration)
		if dur == "" && !w.Completed {
			dur = strings.TrimSpace(w.Duration)
		}
		fields := buildCollabHoverFields(locale, collabHoverMetaSpec{
			relation:     w.Relation,
			subscription: formatCollabSubscriptionSummary(locale, w.Relation, w.Subscription, w.DeliveryMode, true),
			originText:   collabOriginLabel(locale, w.Origin),
			runtimeKind:  runtimeKind,
			kindLabel:    kindText,
			worktree:     w.Worktree,
			duration:     dur,
		})

		renderCollabHoverCardBody(locale, collabHoverCardData{
			icon:        leadIcon,
			title:       w.Title,
			statusText:  statusText,
			completed:   completedCheck,
			tone:        effectiveTone,
			queuePaused: w.QueuePaused,
			summary:     strings.TrimSpace(w.Summary),
			fields:      fields,
			footer:      strings.TrimSpace(w.UpdatedText),
		})
	})
}

func renderCompanionKindTag(text string) {
	tag.Tag(text, tag.Options{
		Tone: func() tag.Tone { return tag.TagNeutral },
		Size: tag.TagMicro,
	}).Key("kind").Style(style.MinHeight(18), style.MaxWidth(72), style.Padding(0, theme.SpaceInline)).
		Style(theme.Style(func(tok *theme.Tokens) style.Attr { return style.Radius(tok.Radius.Control) })).Role(ui.RoleGroup).Label(text)
}

// CompanionPlanCardLabels supplies optional caller-localized labels for
// CompanionPlanCard. Empty fields fall back to concise English defaults.
type CompanionPlanCardLabels struct {
	Title prop.Text
	Empty prop.Text
}

// CompanionPlanCardOptions configures CompanionPlanCard inside CompanionPane.
// Configure reduced motion via theme.WithReducedMotion or motion.Adopt.
type CompanionPlanCardOptions struct {
	Labels CompanionPlanCardLabels
}

// CompanionPlanCard renders an expandable companion card summarizing a
// session's execution plan using card.ExpandableCard, progressring.Ring, and
// checklist.TodoList.
func CompanionPlanCard[V ui.ListValue[checklist.TodoItem]](expanded *ui.Signal[bool], items V, o CompanionPlanCardOptions) ui.Element {
	readItems, dyn, initItems := readers.LiveList[checklist.TodoItem](items)
	return companionPlanCard(expanded, readItems, dyn, initItems, o)
}

func companionPlanCard(
	expanded *ui.Signal[bool],
	readItems func() []checklist.TodoItem,
	dyn bool,
	initItems []checklist.TodoItem,
	o CompanionPlanCardOptions,
) ui.Element {
	titleText := propTextOr(o.Labels.Title, "Execution plan")
	emptyText := propTextOr(o.Labels.Empty, "No active plan")

	countItems := func(list []checklist.TodoItem) (total, done, active int) {
		total = len(list)
		for _, item := range list {
			switch item.Status {
			case checklist.TodoCompleted:
				done++
			case checklist.TodoInProgress:
				active++
			}
		}
		return total, done, active
	}

	readCounts := func() (int, int, int) {
		if dyn {
			return countItems(readItems())
		}
		return countItems(initItems)
	}
	readTotal := func() int { t, _, _ := readCounts(); return t }
	readDone := func() int { _, d, _ := readCounts(); return d }
	readActive := func() int { _, _, a := readCounts(); return a }

	return card.ExpandableCard(expanded, card.ExpandableCardOptions{
		Title: titleText,
		Leading: func() {
			progressring.Ring(readTotal, readDone, progressring.Options{
				InProgress: readActive,
				Size:       progressring.Medium,
				Center:     func() string { return fmt.Sprint(readDone()) },
			})
		},
		Summary: func() {
			ui.Text(func() string {
				t, d, _ := readCounts()
				return fmt.Sprintf("%d / %d", d, t)
			}).Style(style.FontFeatures("tnum"), style.SingleLine(true))
		},
	}, func() {
		renderEmpty := func() {
			ui.Text(emptyText).Style(paintutil.MutedCaption(theme.TokensOf()))
		}
		if !dyn {
			if len(initItems) == 0 {
				renderEmpty()
				return
			}
			checklist.TodoList(initItems, checklist.TodoOptions{
				Title: titleText,
			}).Key("plan-list").Style(style.Width(style.Fill), style.MinWidth(0))
			return
		}
		ui.Show(func() bool { return readTotal() == 0 }, renderEmpty, func() {
			checklist.TodoList(readItems, checklist.TodoOptions{
				Title: titleText,
			}).Key("plan-list").Style(style.Width(style.Fill), style.MinWidth(0))
		})
	})
}
