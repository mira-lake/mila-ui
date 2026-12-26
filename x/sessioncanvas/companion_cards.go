package sessioncanvas

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/todo"
)

func effectiveCollabRuntime(rel session.CollabRelation, rt session.RuntimeKind) session.RuntimeKind {
	return session.RuntimeKind(threadcore.EffectiveCollabRuntime(threadcore.CollabRelation(rel), threadcore.RuntimeKind(rt)))
}

func collabEffectiveTone(tone session.Tone) session.Tone {
	return session.Tone(threadcore.CollabEffectiveTone(threadcore.SessionTone(tone)))
}

// EnvironmentCardLabels supplies optional caller-localized labels for
// EnvironmentCard. Empty fields fall back to concise English defaults.
type EnvironmentCardLabels struct {
	// Title is the expandable card heading.
	Title prop.Text
	// Environment is the field label for the execution environment row.
	Environment prop.Text
	// Node is the field label for the host node row.
	Node prop.Text
	// Branch is the field label for the Git branch row.
	Branch prop.Text
	// Model is the field label for the active model row.
	Model prop.Text
	// Directory is the field label for the working directory path row.
	Directory prop.Text
}

// EnvironmentCardOptions configures a compact expandable execution-environment
// summary card for CompanionPane.
type EnvironmentCardOptions struct {
	// Summary is the concise header summary shown while the card is collapsed or expanded.
	Summary prop.Text
	// Environment is the execution environment value (for example local or container).
	Environment prop.Text
	// Node is the host or server identifier value.
	Node prop.Text
	// Branch is the checked-out Git branch name value.
	Branch prop.Text
	// Model is the active model identifier value.
	Model prop.Text
	// Directory is the physical working directory path value rendered with PathValue.
	Directory prop.Text
	// ExtraItems optionally appends additional description rows after the built-in fields.
	ExtraItems []descriptions.DescriptionItem
	// Icon optionally overrides the default header SVG icon.
	Icon func() *ui.SVG
	// LabelWidth sets the aligned label column width in DIP; <= 0 uses the default width.
	LabelWidth float32
	// Labels supplies optional caller-localized card heading and row labels.
	Labels EnvironmentCardLabels
}

// EnvironmentCard renders a compact expandable companion card summarizing a
// session's execution environment, node, branch, active model, and working
// directory using card.ExpandableCard, descriptions.Descriptions, and
// descriptions.PathValue.
func EnvironmentCard(expanded *ui.Signal[bool], o EnvironmentCardOptions) ui.Element {
	titleText := panelchrome.PropTextOr(o.Labels.Title, "Environment")
	envLabel := panelchrome.PropTextOr(o.Labels.Environment, "Env")
	nodeLabel := panelchrome.PropTextOr(o.Labels.Node, "Node")
	branchLabel := panelchrome.PropTextOr(o.Labels.Branch, "Branch")
	modelLabel := panelchrome.PropTextOr(o.Labels.Model, "Model")
	dirLabel := panelchrome.PropTextOr(o.Labels.Directory, "Dir")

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
	// ID uniquely identifies the worker row across updates and click callbacks.
	ID string
	// Title is the worker's display name or role title.
	Title string
	// ProviderIcon optionally renders the provider SVG glyph beside Title.
	ProviderIcon *ui.SVG
	// Runtime identifies whether the worker runs as an agent or CLI runtime.
	Runtime session.RuntimeKind
	// KindLabel is an optional short badge describing the worker kind or role.
	KindLabel string
	// Duration is the formatted current step or active duration text shown on the row.
	Duration string
	// Tone selects the worker's semantic status dot color and motion.
	Tone session.Tone
	// QueuePaused indicates whether the worker's task queue is currently paused.
	QueuePaused bool
	// Completed marks the worker as settled rather than active.
	Completed bool
	// Relation describes how the worker relates to the current session (parent, sibling, child, subagent).
	Relation session.CollabRelation
	// Subscription describes the collaboration subscription state shown in the worker hover card.
	Subscription session.CollabSubscription
	// DeliveryMode describes how updates from this worker are delivered.
	DeliveryMode session.CollabDeliveryMode
	// Origin describes how the worker was spawned or attached.
	Origin session.CollabOrigin
	// Worktree is the optional Git branch or worktree label shown in the hover card.
	Worktree string
	// Summary is an optional multi-line status summary displayed in the worker hover card.
	Summary string
	// TotalDuration is the formatted total runtime displayed in the worker hover card.
	TotalDuration string
	// UpdatedText is the formatted last-updated timestamp displayed in the worker hover card.
	UpdatedText string
	// OnClick optionally handles direct activation of this worker row before falling back to OnClickWorker.
	OnClick func()
}

// CompanionCollabCardLabels supplies optional caller-localized strings for
// CompanionCollabCard. Empty fields fall back to concise English defaults.
type CompanionCollabCardLabels struct {
	// Title is the expandable collaboration card heading.
	Title prop.Text
	// OpenPanel is the tooltip and accessible name for the drill-down action opening the full collaboration panel.
	OpenPanel prop.Text
	// ActiveCount is the badge suffix label shown alongside the active worker count.
	ActiveCount prop.Text
	// Empty is the placeholder text shown when no workers exist.
	Empty prop.Text
	// AllSettled is the quiet status notice shown when every worker has completed.
	AllSettled prop.Text
}

// CompanionCollabCardOptions configures a lightweight companion collaboration
// summary card showing workers, optional inline runtime tags, slow hover-card
// details, and an optional drill-down action. Configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type CompanionCollabCardOptions struct {
	// TotalWorkers optionally overrides the total worker count shown in the card header badge.
	TotalWorkers prop.Int
	// Icon optionally overrides the default header SVG icon.
	Icon func() *ui.SVG
	// ShowRuntimeTags renders inline Agent/CLI runtime badges on worker rows.
	ShowRuntimeTags bool
	// HoverScope coordinates slow hover-card handoff across sibling worker rows; nil keeps cards independent.
	HoverScope *hovercard.Scope
	// OnOpenPanel is invoked when the user activates the header drill-down button; nil hides the button.
	OnOpenPanel func()
	// OnClickWorker is invoked with the worker ID when a worker row without its own OnClick is activated.
	OnClickWorker func(id string)
	// Labels supplies optional caller-localized strings for the collaboration card.
	Labels CompanionCollabCardLabels
}

type companionWorkerEntry struct {
	key    string
	worker WorkerItem
}

func dedupeCompanionWorkers(workers []WorkerItem, anonGen uint64) ([]companionWorkerEntry, int) {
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
			key = fmt.Sprintf("anon:%d:%d", anonGen, i)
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
// active-only elapsed duration + trailing quiet CircleCheck or session.StatusDot]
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

	titleText := panelchrome.PropTextOr(o.Labels.Title, "Collaboration")
	openPanelText := panelchrome.PropTextOr(o.Labels.OpenPanel, "Open collaboration panel")
	emptyText := panelchrome.PropTextOr(o.Labels.Empty, "No active workers")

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
		entries, activeCount := dedupeCompanionWorkers(list, 0)
		return &workerListSnap{entries: entries, activeCount: activeCount}
	}

	var actions func()
	if o.OnOpenPanel != nil {
		onOpen := o.OnOpenPanel
		actions = func() {
			b := panelchrome.BindClick(button.IconButton(openPanelText, icons.ArrowUpRight(), button.Style{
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
			ui.OnCleanup(func() { hoverScope.Dismiss() })
		}

		renderRow := func(rowKey string, readEntry, peekEntry func() companionWorkerEntry) {
			readRuntime := func() session.RuntimeKind {
				w := readEntry().worker
				return effectiveCollabRuntime(w.Relation, w.Runtime)
			}
			readKindText := func() string {
				w := readEntry().worker
				if w.Relation == session.CollabRelationSubagent {
					return ""
				}
				return strings.TrimSpace(w.KindLabel)
			}
			readTone := func() session.Tone {
				return collabEffectiveTone(readEntry().worker.Tone)
			}
			readCompletedCheck := func() bool {
				w := readEntry().worker
				return w.Completed && collabEffectiveTone(w.Tone) != session.Error
			}
			readLeadIcon := func() *ui.SVG {
				w := readEntry().worker
				return companionWorkerIcon(w, effectiveCollabRuntime(w.Relation, w.Runtime))
			}

			rowBtn := button.Button(func() string { return readEntry().worker.Title }, button.Options{
				Style: button.Style{
					Variant: button.Quiet,
					Size:    button.Small,
				},
				Content: func() {
					ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceMicro), style.Align(style.Center)).Children(func() {
						ui.Icon(readLeadIcon).Key("provider").
							Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), style.TextColor(mutedInk), style.NoShrink(true)).AccessHidden(true)

						ui.Text(func() string { return readEntry().worker.Title }).Key("title").
							Style(
								style.FontSize(labelSize),
								style.TextColor(func() style.Color {
									if readEntry().worker.Completed {
										return secondaryInk()
									}
									return primaryInk()
								}),
								style.SingleLine(true),
								style.Ellipsis("…"),
								style.Grow(1),
								style.MinWidth(0),
							)

						if o.ShowRuntimeTags {
							tagMode := ui.NewMemo(func() int {
								if readRuntime() != "" {
									return 1
								}
								if readKindText() != "" {
									return 2
								}
								return 0
							})
							mount.KeyedInt(tagMode.Get, func(mode int) {
								switch mode {
								case 1:
									session.RuntimeTag(readRuntime, session.RuntimeOptions{}).Key("runtime")
								case 2:
									mount.KeyedString(readKindText, renderCompanionKindTag)
								}
							})
						}

						hasDuration := ui.NewMemo(func() bool {
							w := readEntry().worker
							return !w.Completed && w.Duration != ""
						})
						ui.Show(hasDuration.Get, func() {
							ui.Text(func() string { return readEntry().worker.Duration }).Key("duration").
								Style(style.FontSize(captionSize), style.FontFeatures("tnum"), style.TextColor(mutedInk), style.SingleLine(true), style.NoShrink(true))
						})

						completedMemo := ui.NewMemo(readCompletedCheck)
						ui.Show(completedMemo.Get, func() {
							ui.Box().Key("status").Style(style.Width(14), style.Height(14), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).
								Role(ui.RoleStatus).Label(panelchrome.TextLive("threadPanelCollabStatusCompleted", nil)).Children(func() {
								ui.Icon(icons.CircleCheck()).Style(style.Width(13), style.Height(13), style.TextColor(mutedInk)).AccessHidden(true)
							})
						}, func() {
							session.StatusDot(readTone, session.StatusOptions{
								QueuePaused: func() bool { return readEntry().worker.QueuePaused },
							}).Key("status")
						})
					})
				},
			}).Key(keyutil.SafeKey("companion-worker-", rowKey)).Style(style.Width(style.Fill), style.Padding(0, theme.SpaceMicro))

			panelchrome.BindClick(rowBtn, func() {
				worker := peekEntry().worker
				switch {
				case worker.OnClick != nil:
					worker.OnClick()
				case worker.ID != "" && o.OnClickWorker != nil:
					o.OnClickWorker(worker.ID)
				case o.OnOpenPanel != nil:
					o.OnOpenPanel()
				}
			})

			hasHover := ui.NewMemo(func() bool {
				w := readEntry().worker
				rk := effectiveCollabRuntime(w.Relation, w.Runtime)
				kt := ""
				if w.Relation != session.CollabRelationSubagent {
					kt = strings.TrimSpace(w.KindLabel)
				}
				return companionWorkerHasHoverMeta(w, rk, kt)
			})
			hovercard.HoverCard(rowBtn, hovercard.Options{
				ID:        rowKey,
				Scope:     hoverScope,
				Placement: hovercard.StartStart,
				Width:     268,
				OpenDelay: hovercard.SlowOpenDelay,
				WarmDelay: hovercard.SlowWarmDelay,
				Disabled:  func() bool { return !hasHover.Get() },
			}, func() {
				renderCompanionWorkerHoverCardLive(readEntry)
			})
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
			entries, _ := dedupeCompanionWorkers(initWorkers, 0)
			if len(entries) == 0 {
				renderEmpty()
				return
			}
			ui.Column().Key("companion-collab-workers").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceHairline)).Children(func() {
				for _, entry := range entries {
					fixed := entry
					readFixed := func() companionWorkerEntry { return fixed }
					renderRow(fixed.key, readFixed, readFixed)
				}
			})
			return
		}

		type companionWorkerTable struct {
			keys  []string
			byKey map[string]companionWorkerEntry
		}
		var anonGen uint64
		tableMemo := ui.NewMemoFunc(func() *companionWorkerTable {
			workers := readWorkers()
			hasAnon := false
			for _, w := range workers {
				if w.ID == "" {
					hasAnon = true
					break
				}
			}
			if hasAnon {
				anonGen++
			}
			entries, _ := dedupeCompanionWorkers(workers, anonGen)
			keys := make([]string, len(entries))
			byKey := make(map[string]companionWorkerEntry, len(entries))
			for i, e := range entries {
				keys[i] = e.key
				byKey[e.key] = e
			}
			return &companionWorkerTable{keys: keys, byKey: byKey}
		}, nil)
		keysMemo := ui.NewMemoFunc(func() []string {
			return tableMemo.Get().keys
		}, slices.Equal)
		ui.Show(func() bool { return len(keysMemo.Get()) == 0 }, renderEmpty, func() {
			ui.Column().Key("companion-collab-workers").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceHairline)).Children(func() {
				mount.ForStrings(keysMemo.Get, func(rowKey string) {
					last := tableMemo.Peek().byKey[rowKey]
					alive := true
					ui.OnCleanup(func() { alive = false })
					entryMemo := ui.NewMemoFunc(func() *companionWorkerEntry {
						if cur, ok := tableMemo.Get().byKey[rowKey]; ok {
							last = cur
						}
						cp := last
						return &cp
					}, sameCompanionWorkerEntry)
					renderRow(rowKey, func() companionWorkerEntry {
						if !alive {
							return last
						}
						return *entryMemo.Get()
					}, func() companionWorkerEntry {
						if cur, ok := tableMemo.Peek().byKey[rowKey]; ok {
							return cur
						}
						return last
					})
				})
			})
		})
	})
}

func companionWorkerIcon(w WorkerItem, runtimeKind session.RuntimeKind) *ui.SVG {
	if w.ProviderIcon != nil {
		return w.ProviderIcon
	}
	if w.Relation == session.CollabRelationSubagent {
		return icons.Bot()
	}
	switch runtimeKind {
	case session.RuntimeCLI:
		return icons.Terminal()
	case session.RuntimeExec:
		return icons.Cpu()
	}
	if w.Relation != "" {
		return icons.Sparkles()
	}
	return icons.Bot()
}

func companionWorkerHasHoverMeta(w WorkerItem, runtimeKind session.RuntimeKind, kindText string) bool {
	return strings.TrimSpace(w.Summary) != "" ||
		w.Origin != session.CollabOriginFresh ||
		w.Subscription != "" ||
		w.DeliveryMode != "" ||
		strings.TrimSpace(w.Worktree) != "" ||
		strings.TrimSpace(w.TotalDuration) != "" ||
		strings.TrimSpace(w.UpdatedText) != "" ||
		runtimeKind != "" ||
		kindText != "" ||
		w.Relation != ""
}

func sameCompanionWorkerEntry(a, b *companionWorkerEntry) bool {
	if a == nil || b == nil {
		return a == b
	}
	wa, wb := a.worker, b.worker
	return a.key == b.key &&
		wa.ID == wb.ID &&
		wa.Title == wb.Title &&
		wa.Tone == wb.Tone &&
		wa.QueuePaused == wb.QueuePaused &&
		wa.Completed == wb.Completed &&
		wa.Duration == wb.Duration &&
		wa.TotalDuration == wb.TotalDuration &&
		wa.UpdatedText == wb.UpdatedText &&
		wa.Summary == wb.Summary &&
		wa.Relation == wb.Relation &&
		wa.Origin == wb.Origin &&
		wa.Subscription == wb.Subscription &&
		wa.DeliveryMode == wb.DeliveryMode &&
		wa.Runtime == wb.Runtime &&
		wa.KindLabel == wb.KindLabel &&
		wa.Worktree == wb.Worktree &&
		wa.ProviderIcon == wb.ProviderIcon
}

func renderCompanionWorkerHoverCardLive(readEntry func() companionWorkerEntry) {
	c := ui.Current()
	session.CollabHoverCard(func() session.CollabHoverData {
		locale := i18n.ResolveLocaleIn(c)
		w := readEntry().worker
		effectiveTone := collabEffectiveTone(w.Tone)
		runtimeKind := effectiveCollabRuntime(w.Relation, w.Runtime)
		completedCheck := w.Completed && effectiveTone != session.Error
		kindText := ""
		if w.Relation != session.CollabRelationSubagent {
			kindText = strings.TrimSpace(w.KindLabel)
		}
		leadIcon := companionWorkerIcon(w, runtimeKind)
		statusText := ui.Untrack(func() string { return session.StatusText(effectiveTone) })
		if completedCheck {
			statusText = i18n.TextFor(locale, "threadPanelCollabStatusCompleted", nil)
		}
		dur := strings.TrimSpace(w.TotalDuration)
		if dur == "" && !w.Completed {
			dur = strings.TrimSpace(w.Duration)
		}
		return session.CollabHoverData{
			Locale:       locale,
			Icon:         leadIcon,
			Title:        w.Title,
			StatusText:   statusText,
			Completed:    completedCheck,
			Tone:         effectiveTone,
			QueuePaused:  w.QueuePaused,
			Summary:      strings.TrimSpace(w.Summary),
			Relation:     w.Relation,
			Subscription: panelchrome.FormatCollabSubscriptionSummary(locale, threadcore.CollabRelation(w.Relation), threadcore.CollabSubscription(w.Subscription), threadcore.CollabDeliveryMode(w.DeliveryMode), true),
			Origin:       w.Origin,
			RuntimeText:  session.RuntimeText(runtimeKind, ""),
			KindLabel:    kindText,
			Worktree:     w.Worktree,
			Duration:     dur,
			Footer:       strings.TrimSpace(w.UpdatedText),
		}
	})
}

func renderCompanionKindTag(text string) {
	tag.Tag(text, tag.Options{
		Tone: func() tag.Tone { return tag.Neutral },
		Size: tag.Micro,
	}).Key("kind").Style(style.MinHeight(18), style.MaxWidth(72), style.Padding(0, theme.SpaceInline)).
		Style(theme.Style(func(tok *theme.Tokens) style.Attr { return style.Radius(tok.Radius.Control) })).Role(ui.RoleGroup).Label(text)
}

// CompanionPlanCardLabels supplies optional caller-localized labels for
// CompanionPlanCard. Empty fields fall back to concise English defaults.
type CompanionPlanCardLabels struct {
	// Title is the expandable plan card heading.
	Title prop.Text
	// Empty is the placeholder message shown when the plan has no items.
	Empty prop.Text
}

// CompanionPlanCardOptions configures CompanionPlanCard inside CompanionPane.
// Configure reduced motion via theme.WithReducedMotion or motion.Adopt.
type CompanionPlanCardOptions struct {
	// Labels supplies optional caller-localized labels for the plan card.
	Labels CompanionPlanCardLabels
}

// CompanionPlanCard renders an expandable companion card summarizing a
// session's execution plan using card.ExpandableCard, progressring.Ring, and
// todo.List.
func CompanionPlanCard[V ui.ListValue[todo.Item]](expanded *ui.Signal[bool], items V, o CompanionPlanCardOptions) ui.Element {
	readItems, dyn, initItems := readers.LiveList[todo.Item](items)
	return companionPlanCard(expanded, readItems, dyn, initItems, o)
}

func companionPlanCard(
	expanded *ui.Signal[bool],
	readItems func() []todo.Item,
	dyn bool,
	initItems []todo.Item,
	o CompanionPlanCardOptions,
) ui.Element {
	titleText := panelchrome.PropTextOr(o.Labels.Title, "Execution plan")
	emptyText := panelchrome.PropTextOr(o.Labels.Empty, "No active plan")

	countItems := func(list []todo.Item) (total, done, active int) {
		total = len(list)
		for _, item := range list {
			switch item.Status {
			case todo.Completed:
				done++
			case todo.InProgress:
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
			todo.List(initItems, todo.Options{
				Title: titleText,
			}).Key("plan-list").Style(style.Width(style.Fill), style.MinWidth(0))
			return
		}
		ui.Show(func() bool { return readTotal() == 0 }, renderEmpty, func() {
			todo.List(readItems, todo.Options{
				Title: titleText,
			}).Key("plan-list").Style(style.Width(style.Fill), style.MinWidth(0))
		})
	})
}
