package threadpanel

import (
	"fmt"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
	"github.com/mira-lake/mila-ui/x/session"
)

func renderOverviewAutomations(state *OverviewState, data OverviewData, locale string) {
	label := panelTextFor(locale, "threadPanelOverviewAutomations", nil)
	items := make([]list.Item, 0, len(data.Automations))
	for _, auto := range data.Automations {
		items = append(items, list.Item{
			ID:      auto.ID,
			Title:   auto.Title,
			Context: auto.Schedule,
			Icon:    icons.Clock(),
		})
	}
	n := len(items)
	renderOverviewSection(state, "automations", prop.Str(label), func() int { return n }, true, nil, func() {
		renderOverviewListRows(state, "automations", label, items, false, 0, false, nil)
	})
}

func buildOverviewCollabIndex(collaborators []OverviewCollaborator) threadcore.OverviewCollabIndex {
	return threadcore.BuildOverviewCollabIndex(len(collaborators), func(i int) threadcore.OverviewCollabMeta {
		c := collaborators[i]
		return threadcore.OverviewCollabMeta{ID: c.ID, ParentID: c.ParentID, Title: c.Title}
	})
}

func overviewFindCollaborator(collaborators []OverviewCollaborator, ref string) (OverviewCollaborator, bool) {
	idx := threadcore.FindOverviewCollaboratorIndex(len(collaborators), func(i int) threadcore.OverviewCollabMeta {
		c := collaborators[i]
		return threadcore.OverviewCollabMeta{ID: c.ID, ParentID: c.ParentID, Title: c.Title}
	}, ref)
	if idx < 0 {
		return OverviewCollaborator{}, false
	}
	return collaborators[idx], true
}

func renderOverviewCollaboration(state *OverviewState, peekData func() OverviewData, prepGen *ui.Signal[uint64], o OverviewOptions) {
	c := ui.Current()
	tokens := theme.TokensOf()
	reduced := motion.Reduced()
	title := i18n.Live(c, "threadPanelOverviewCollaboration")
	searchOpen := ui.NewMemo(func() bool {
		state.changes()
		return o.OnOpenCollaboration == nil && state.CollaborationSearch
	})

	mount.KeyedBool(searchOpen.Get, func(searching bool) {
		var actions func()
		revealActions := !searching
		if o.OnOpenCollaboration != nil {
			revealActions = false
			actions = func() {
				overviewDrillButton(func() string {
					return panelTextIn(c, "threadPanelOverviewOpenSection", map[string]any{"section": title()})
				}, o.OnOpenCollaboration)
			}
		} else {
			actions = func() {
				overviewSearchAction(state,
					state.Open["collaboration"],
					&state.CollaborationSearch,
					&state.CollaborationQuery,
					&state.collabQueryField,
					&state.collabSearchButton,
					i18n.Live(c, "threadPanelOverviewSearchCollaboration"),
					i18n.Live(c, "threadPanelOverviewCloseCollaborationSearch"),
				)
			}
		}

		renderOverviewSection(state, "collaboration", title, func() int {
			prepGen.Get()
			return len(peekData().Collaborators)
		}, revealActions, actions, func() {
			query := state.bindString(&state.CollaborationQuery)
			if searching {
				searchLabel := i18n.Live(c, "threadPanelOverviewSearchCollaboration")
				ed := input.SearchInput(query, input.SearchOptions{
					Label:       searchLabel,
					Placeholder: searchLabel,
					Size:        button.Small,
					HideIcon:    true,
				})
				ed.Key("collaboration-query").Ref(&state.collabQueryField)
				ui.OnCleanup(func() {
					if state.collabQueryField == ed.Element {
						state.collabQueryField = ui.Element{}
					}
				})
				flushFocus := func() {
					if state.pendingSearch == &state.collabQueryField {
						state.pendingSearch = nil
						focusWhenMounted(ed.Element)
					}
				}
				flushFocus()
				readers.WatchUint64(func() uint64 { return state.changes() }, func(_, _ uint64) {
					flushFocus()
				})
				onEmptySearchEscape(ed, query, func() {
					state.CollaborationSearch = false
					if state.collabSearchButton.Valid() {
						state.collabSearchButton.Focus()
					}
					state.Refresh()
				})
			}
			ui.DynamicOn(func() any {
				return struct {
					gen    uint64
					q      string
					locale string
				}{prepGen.Get(), query.Get(), c.Locale()}
			}, func(v any) {
				key := v.(struct {
					gen    uint64
					q      string
					locale string
				})
				data := peekData()
				idx := buildOverviewCollabIndex(data.Collaborators)
				roots := idx.Children[""]
				children := func(id string) []string { return idx.Children[id] }
				filtered := o.OnOpenCollaboration == nil && strings.TrimSpace(key.q) != ""
				if filtered {
					needle := threadcore.NormalizeQuery(key.q)
					var projection map[string][]string
					roots, projection = threadcore.ProjectOverviewCollab(idx, needle, func(id string) string {
						if pos, ok := idx.IndexByID[id]; ok {
							return data.Collaborators[pos].Title
						}
						return ""
					})
					children = func(id string) []string { return projection[id] }
					filterKey := threadcore.EncodeCompositeKey(key.locale, needle)
					if state.collabFilterKey != filterKey {
						state.collabFilterKey = filterKey
						state.CollaborationFilterOpen = make(map[string]*bool)
						for id := range projection {
							*state.collabDisclosure(id, true) = true
						}
					}
				} else {
					state.collabFilterKey = ""
				}

				if len(roots) == 0 {
					ui.Text(i18n.Live(c, "threadPanelOverviewNoCollaborators")).
						Style(paintutil.LabelSize(tokens), paintutil.MutedText(tokens), s.Padding(6, 0))
					return
				}

				openSessionLabel := panelTextFor(key.locale, "threadPanelOverviewOpenSession", nil)
				openCollab := func(id string) {
					state.CollaborationRequested = id
					if o.OnOpenSession != nil {
						o.OnOpenSession(id)
					}
				}

				treeKey := "collaboration-tree"
				if filtered {
					treeKey += "-search"
				}
				tree := ui.Column().Key(treeKey).Role(ui.RoleTree).FocusGroup(ui.Vertical)
				hoverScope := &hovercard.Scope{}
				ui.OnCleanup(func() { hoverScope.Dismiss() })
				openCollabAndCloseHover := func(id string) {
					hoverScope.Dismiss()
					openCollab(id)
				}

				tree.Label(title).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(2)).Children(func() {
					var rows sessionRows
					visiting := make(map[string]bool)
					var build func(string)
					build = func(id string) {
						if visiting[id] {
							return
						}
						visiting[id] = true
						defer delete(visiting, id)
						var item OverviewCollaborator
						if pos, ok := idx.IndexByID[id]; ok {
							item = data.Collaborators[pos]
						}
						kids := children(id)
						var open *bool
						if len(kids) > 0 {
							open = state.collabDisclosure(id, filtered)
						}
						base := rows.row(rows.reserve(1), id, len(visiting)-1, open, func() { state.Refresh() })
						isCurrent := data.CurrentCollaboratorID != "" && data.CurrentCollaboratorID == id
						effectiveTone := collabEffectiveTone(item.Tone)
						runtimeKind := effectiveCollabRuntime(item.Relation, item.Runtime)
						completedCheck := item.Completed && effectiveTone != session.Error
						statusText := ui.Untrack(func() string { return session.StatusText(effectiveTone) })
						if completedCheck {
							statusText = panelTextFor(key.locale, "threadPanelCollabStatusCompleted", nil)
						}
						leadIcon := item.ProviderIcon
						if leadIcon == nil {
							leadIcon = collabFallbackIcon(item.Relation, runtimeKind)
						}

						row := bindPanelClick(
							navrow.StyleNavigationRow(base, 0, isCurrent).
								Style(s.Height(28), s.Padding(0), s.PaddingStart(float32(len(visiting)-1)*16), s.Gap(theme.SpaceMicro), paintutil.PrimaryText(tokens), s.FontWeight(400)).
								Label(item.Title),
							func() { openCollabAndCloseHover(id) },
						)
						count := idx.Descendants[id]
						row.Description(statusText)
						if isCurrent {
							row.Style(s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Hover })))
						}
						row.OnFocus(func(on bool) {
							if on {
								state.CollaborationSelected = id
							}
						})
						hovered := hoverOf(row)
						titleInk := paintutil.PrimaryText(tokens)
						if item.Completed {
							titleInk = paintutil.SecondaryText(tokens)
						}
						row.Children(func() {
							arrow := ui.Box().Key("disclosure").Style(s.Width(14), s.Height(28), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true)
							if open != nil {
								bindPanelClick(arrow.Style(s.Cursor(s.CursorPointer)), func() {
									*open = !*open
									state.Refresh()
								})
								isOpen := *open
								arrow.Children(func() {
									ui.Icon(func() *ui.SVG {
										if isOpen {
											return icons.ChevronDown()
										}
										if c.Direction() == ui.RightToLeft {
											return icons.ChevronLeft()
										}
										return icons.ChevronRight()
									}).Style(s.Width(12), s.Height(12), paintutil.MutedText(tokens))
								})
							}
							renderCollabProviderIcon(leadIcon, hovered, isCurrent, item.Completed)

							ui.Row().Key("title-wrap").Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
								titleEl := ui.Text(item.Title).Key("title").
									Style(paintutil.LabelSize(tokens), s.FontWeight(400), titleInk, s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
								size := titleEl.Size()
								row.Tooltip(func() string {
									width := size.Get().Width
									if width <= 0 {
										return ""
									}
									_ = c.Locale()
									_ = c.Zoom()
									typography := &tokens.Get().Typography
									measured := state.collabTitleWidthCache.MeasureIn(c, textmeasure.Key{Text: item.Title, Font: typography.UIFont, Size: typography.Label, Weight: 400})
									if width < measured {
										return item.Title
									}
									return ""
								})
								if wt := strings.TrimSpace(item.Worktree); wt != "" {
									session.WorktreeBadge(wt, session.WorktreeOptions{}).Key("worktree")
								}
								if count > 0 && open != nil && !*open {
									direct := len(idx.Children[id])
									tip := panelTextFor(key.locale, "threadPanelOverviewTreeCounts", map[string]any{"direct": direct, "total": count})
									renderCollabMicroPill("descendants", fmt.Sprintf("(+%d)", count), tip, true, func(tok *theme.Tokens) theme.Tone { return tok.Status.Neutral })
								}
							})

							trailingContent := func() {
								ui.Row().Key("collab-meta").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
									if !item.Completed && item.Duration != "" {
										ui.Text(item.Duration).Key("duration").
											Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"), s.SingleLine(true), s.NoShrink(true))
									}
									ui.Box().Key("status-slot").Style(s.Width(14), s.Height(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
										if completedCheck {
											ui.Box().Key("status-completed").Style(s.Width(14), s.Height(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
												Role(ui.RoleStatus).Label(statusText).Children(func() {
												ui.Icon(icons.CircleCheck()).Style(s.Width(13), s.Height(13), paintutil.MutedText(tokens)).AccessHidden(true)
											})
											return
										}
										et := effectiveTone
										qp := item.QueuePaused
										session.StatusDot(func() session.Tone { return et }, session.StatusOptions{
											QueuePaused: prop.Flag(qp),
										}).Key("status")
									})
								})
							}
							renderOverviewTrailingSlot(trailingContent, func() {
								openButton := navrow.RowAction(row, openSessionLabel+": "+item.Title, icons.ArrowUpRight(), navrow.RowActionOptions{Hovered: hovered}).
									Key("open-session").Style(s.Width(overviewRowActionWidth), s.Height(overviewRowActionWidth))
								bindPanelClick(openButton, func() { openCollabAndCloseHover(id) })
							})
						})
						if overviewCollaboratorHasHoverMeta(key.locale, item, runtimeKind, completedCheck, effectiveTone, statusText) {
							hovercard.HoverCard(row, hovercard.Options{
								ID:        id,
								Scope:     hoverScope,
								Placement: hovercard.StartStart,
								Width:     268,
								OpenDelay: hovercard.SlowOpenDelay,
								WarmDelay: hovercard.SlowWarmDelay,
							}, func() {
								renderOverviewCollaboratorHoverCard(key.locale, item, leadIcon, effectiveTone, runtimeKind, completedCheck, statusText)
							})
						}
						if state.collabReveal == id && !filtered {
							row.AutoFocus()
							state.CollaborationSelected = id
							state.collabReveal = ""
						}
						if open == nil || !*open {
							return
						}
						ui.Column().Style(s.Gap(2), s.Dynamic(func() s.Attr {
							return panelGroupTransition(reduced.Get())
						})).Children(func() {
							for _, child := range kids {
								build(child)
							}
						})
					}
					for _, root := range roots {
						build(root)
					}
				})
			})
		})
	})
}

func overviewCollaboratorHasHoverMeta(locale string, item OverviewCollaborator, runtimeKind session.RuntimeKind, completedCheck bool, effectiveTone session.Tone, statusText string) bool {
	subtitle := collabHoverSubtitle(locale, statusText, completedCheck, item.QueuePaused)
	return collabHoverBody(locale, item.Summary, subtitle, statusText, completedCheck, effectiveTone) != "" ||
		item.Origin != CollabOriginFresh ||
		item.Subscription != "" ||
		item.DeliveryMode != "" ||
		strings.TrimSpace(item.Worktree) != "" ||
		strings.TrimSpace(item.TotalDuration) != "" ||
		strings.TrimSpace(item.UpdatedText) != "" ||
		runtimeKind != "" ||
		item.Relation != ""
}

func renderOverviewCollaboratorHoverCard(
	locale string,
	item OverviewCollaborator,
	leadIcon *ui.SVG,
	effectiveTone session.Tone,
	runtimeKind session.RuntimeKind,
	completedCheck bool,
	statusText string,
) {
	dur := strings.TrimSpace(item.TotalDuration)
	if dur == "" && !item.Completed {
		dur = strings.TrimSpace(item.Duration)
	}
	fields := buildCollabHoverFields(locale, collabHoverMetaSpec{
		relation:     item.Relation,
		subscription: formatCollabSubscriptionSummary(locale, item.Relation, item.Subscription, item.DeliveryMode, true),
		originText:   collabOriginLabel(locale, item.Origin),
		runtimeKind:  runtimeKind,
		worktree:     item.Worktree,
		duration:     dur,
	})
	renderCollabHoverCardBody(locale, collabHoverCardData{
		icon:        leadIcon,
		title:       item.Title,
		statusText:  statusText,
		completed:   completedCheck,
		tone:        effectiveTone,
		queuePaused: item.QueuePaused,
		summary:     strings.TrimSpace(item.Summary),
		fields:      fields,
		footer:      strings.TrimSpace(item.UpdatedText),
	})
}

func overviewTimestamp(ts, now time.Time) {
	c := ui.Current()
	timer.RelativeTime(
		func() time.Time { return ts },
		func() time.Time { return now },
		timer.RelativeTimeOptions{
			Label: i18n.Live(c, "threadPanelOverviewUpdated"),
		},
	)
}

func overviewTimestampWidth(state *OverviewState, locale string, ts, now time.Time) float32 {
	tok := *theme.TokensOf().Peek()
	value := timer.FormatRelativeTime(ts, now, locale)
	w := ui.Untrack(func() float32 {
		return state.timestampWidthCache.Measure(textmeasure.Key{
			Text:     value,
			Font:     tok.Typography.UIFont,
			Size:     tok.Typography.Caption,
			Weight:   500,
			Features: "tnum",
		})
	})
	return float32(math.Ceil(float64(w))) + 2*theme.SpaceInline
}

func renderOverviewGit(state *OverviewState, data OverviewData, o OverviewOptions, trailingDivider bool, locale string) {
	c := ui.Current()
	tokens := theme.TokensOf()
	gitTitle := i18n.Live(c, "threadPanelGitTitle")
	gitCol := ui.Column().Key("git").Style(s.Width(s.Fill), s.MinWidth(0)).
		Role(ui.RoleGroup).Label(gitTitle)
	if trailingDivider {
		gitCol.Style(s.BorderWidth(0, 0, 1, 0), seamBorderColor(tokens))
	}
	gitCol.Children(func() {
		ui.Text(gitTitle).Style(paintutil.MutedCaption(tokens), s.FontWeight(500), s.Padding(10, 12, 0))
		if len(data.Forks) > 0 {
			renderOverviewForks(state, data, locale)
		}
		renderOverviewCommits(state, data, o, locale)
		renderOverviewFileSection(
			state, "files",
			panelTextFor(locale, "threadPanelOverviewFilesChanged", nil),
			panelTextFor(locale, "threadPanelOverviewCommittedStats", nil),
			data.CommittedFiles, data, o, locale,
		)
		if len(data.UncommittedFiles) > 0 {
			renderOverviewFileSection(
				state, "uncommitted",
				panelTextFor(locale, "threadPanelOverviewUncommitted", nil),
				panelTextFor(locale, "threadPanelOverviewWorkingStats", nil),
				data.UncommittedFiles, data, o, locale,
			)
		}
	})
}

func renderOverviewForks(state *OverviewState, data OverviewData, locale string) {
	title := panelTextFor(locale, "threadPanelOverviewForks", nil)
	items := make([]list.Item, 0, len(data.Forks))
	var timeWidth float32
	for _, fork := range data.Forks {
		f := fork
		if !f.UpdatedAt.IsZero() && !data.Now.IsZero() {
			timeWidth = max(timeWidth, overviewTimestampWidth(state, locale, f.UpdatedAt, data.Now))
		}
		var trailing func()
		if !f.UpdatedAt.IsZero() && !data.Now.IsZero() {
			trailing = func() { overviewTimestamp(f.UpdatedAt, data.Now) }
		}
		items = append(items, list.Item{
			ID:       f.ID,
			Title:    f.Title,
			Icon:     icons.GitFork(),
			Trailing: trailing,
		})
	}
	n := len(items)
	renderOverviewSection(state, "forks", prop.Str(title), func() int { return n }, true, nil, func() {
		renderOverviewListRows(state, "forks", title, items, false, timeWidth, false, nil)
	}).Style(s.BorderWidth(0))
}

func renderOverviewCommits(state *OverviewState, data OverviewData, o OverviewOptions, locale string) {
	c := ui.Current()
	title := panelTextFor(locale, "threadPanelOverviewCommits", nil)
	copySHALabel := i18n.Live(c, "threadPanelCopySHA")
	items := make([]list.Item, 0, len(data.Commits))
	var timeWidth float32
	for _, commit := range data.Commits {
		cm := commit
		subject := cm.Subject
		if subject == "" {
			subject = shortCommitSHA(cm)
		}
		var trailing func()
		if !cm.Timestamp.IsZero() && !data.Now.IsZero() {
			timeWidth = max(timeWidth, overviewTimestampWidth(state, locale, cm.Timestamp, data.Now))
			trailing = func() { overviewTimestamp(cm.Timestamp, data.Now) }
		}
		items = append(items, list.Item{
			ID:       cm.SHA,
			Title:    subject,
			Trailing: trailing,
			Actions: func() {
				overviewCopyButton(copySHALabel, cm.SHA)
			},
		})
	}
	var actions func()
	revealActions := true
	if o.OnOpenGit != nil {
		revealActions = false
		actions = func() {
			overviewDrillButton(panelTextLive("threadPanelOverviewOpenSection", map[string]any{"section": title}), o.OnOpenGit)
		}
	}
	n := len(items)
	renderOverviewSection(state, "commits", prop.Str(title), func() int { return n }, revealActions, actions, func() {
		renderOverviewListRows(state, "commits", title, items, true, timeWidth, o.FitViewport, o.OnSelectCommit)
	}).Style(s.BorderWidth(0))
}

func overviewFileTotals(files []GitCommitFile) (added, deleted uint64) {
	return threadcore.OverviewFileTotals(len(files), func(i int) (uint64, uint64) {
		return files[i].Added, files[i].Deleted
	})
}

func overviewFileStats(added, deleted uint64, label string, interactive bool) {
	variant := diffviewer.StatsNumbers
	if interactive {
		variant = diffviewer.StatsCompact
	}
	stats := diffviewer.DiffStats(diffviewer.DiffCounts{
		Added:   added,
		Deleted: deleted,
		Status:  diffviewer.StatsComplete,
	}, diffviewer.DiffStatsOptions{
		Variant:    variant,
		Label:      prop.Str(label),
		CountWidth: 32,
	}).Style(s.Padding(0, theme.SpaceMicro), s.BorderWidth(0))
	if interactive {
		stats.Style(s.Height(overviewRowActionWidth))
	}
}

func overviewCommittedFilesUnavailable(data OverviewData) bool {
	if len(data.CommittedFiles) > 0 {
		return false
	}
	if data.Ahead > 0 || len(data.Commits) > 0 {
		return true
	}
	return data.BaseRevision == "" && len(data.BaseOptions) == 0
}

func renderOverviewFileSection(state *OverviewState, id, title, statsLabel string, files []GitCommitFile, data OverviewData, o OverviewOptions, locale string) {
	unavailable := id == "files" && overviewCommittedFilesUnavailable(data)
	added, deleted := overviewFileTotals(files)
	var drillAction func()
	if o.OnOpenChanges != nil {
		drillAction = func() {
			overviewDrillButton(panelTextLive("threadPanelOverviewOpenSection", map[string]any{"section": title}), o.OnOpenChanges)
		}
	}
	n := len(files)
	if unavailable {
		n = -1
	}
	var statsContent func()
	if len(files) > 0 {
		statsContent = func() {
			overviewFileStats(added, deleted, statsLabel, false)
		}
	}
	renderOverviewSection(state, id, prop.Str(title), func() int { return n }, false, func() {
		renderOverviewTrailingSlot(statsContent, drillAction)
	}, func() {
		renderOverviewFiles(state, id, title, unavailable, files, data, o, locale)
	}).Style(s.BorderWidth(0))
}

const (
	overviewDirIDPrefix  = "dir:"
	overviewFileIDPrefix = "file:"
)

func newOverviewFileTree(rootPath, id string, files []GitCommitFile) *overviewFileTree {
	tree := &overviewFileTree{
		rootPath: rootPath,
		state:    filetree.State{Ref: filetree.FileRef{Root: rootPath, Source: "git", Window: id}},
		files:    make(map[string]GitCommitFile, len(files)),
		counts:   make(map[string]int),
		snapshot: slices.Clone(files),
	}
	directories := make(map[string]*filetree.FileNode)
	seen := make(map[string]bool, len(files))
	var directory func(string) *filetree.FileNode
	directory = func(name string) *filetree.FileNode {
		if name == "." || name == "/" || name == "" {
			return nil
		}
		if node := directories[name]; node != nil {
			return node
		}
		parent := directory(path.Dir(name))
		node := &filetree.FileNode{
			ID:        overviewDirIDPrefix + name,
			Name:      path.Base(name),
			Path:      name,
			Directory: true,
			Loaded:    true,
			Expanded:  true,
		}
		directories[name] = node
		if parent == nil {
			tree.state.Nodes = append(tree.state.Nodes, node)
		} else {
			parent.Children = append(parent.Children, node)
		}
		return node
	}
	for _, file := range files {
		if file.Path == "" || seen[file.Path] {
			continue
		}
		seen[file.Path] = true
		dir, base := overviewGitPathParts(file.Path)
		fileID := overviewFileIDPrefix + file.Path
		tree.files[fileID] = file
		parent := directory(dir)
		node := &filetree.FileNode{
			ID:          fileID,
			Name:        base,
			Path:        file.Path,
			Icon:        icons.File(),
			StatusLabel: fmt.Sprintf("+%d −%d", file.Added, file.Deleted),
		}
		if parent == nil {
			tree.state.Nodes = append(tree.state.Nodes, node)
		} else {
			parent.Children = append(parent.Children, node)
		}
		for cur := dir; cur != "" && cur != "." && cur != "/"; cur = path.Dir(cur) {
			tree.counts[overviewDirIDPrefix+cur]++
		}
	}
	for name, node := range directories {
		node.StatusLabel = fmt.Sprint(tree.counts[overviewDirIDPrefix+name])
	}
	return tree
}

func renderOverviewFiles(state *OverviewState, id, sectionTitle string, unavailable bool, files []GitCommitFile, data OverviewData, o OverviewOptions, locale string) {
	c := ui.Current()
	tokens := theme.TokensOf()
	if len(files) == 0 {
		if state.fileTrees[id] != nil {
			delete(state.fileTrees, id)
			state.fileTreeGen++
		}
		delete(state.Selected, id)
		emptyKey := "threadPanelOverviewNoUncommittedFiles"
		if id == "files" {
			if unavailable {
				emptyKey = "threadPanelOverviewCommittedFilesUnavailable"
			} else {
				emptyKey = "threadPanelOverviewNoCommittedFiles"
			}
		}
		ui.Text(i18n.Live(c, emptyKey)).Key("empty-"+id).
			Style(paintutil.LabelSize(tokens), paintutil.MutedText(tokens), s.Padding(6, 0))
		return
	}
	shown := files
	hiddenCount := 0
	if o.FitViewport && id == "files" && state.autoFilesLimit > 0 && state.autoFilesLimit < len(files) && !state.FilesExpanded[id] {
		shown = files[:state.autoFilesLimit]
		hiddenCount = len(files) - state.autoFilesLimit
	}
	rootPath := overviewEffectiveRootPath(data)
	tree := state.fileTrees[id]
	if tree == nil || tree.rootPath != rootPath {
		if tree != nil {
			state.fileTreeGen++
		}
		tree = newOverviewFileTree(rootPath, id, shown)
		tree.gen = state.fileTreeGen
		state.fileTrees[id] = tree
		state.Selected[id] = ""
	} else if !slices.Equal(tree.snapshot, shown) {
		next := newOverviewFileTree(rootPath, id, shown)
		tree.state.Replace(next.state.Nodes)
		tree.files, tree.counts, tree.snapshot = next.files, next.counts, next.snapshot
	}
	// Extend the trailing edge by FileTree's outer row inset so host-trailing
	// shares the section right edge with list rows and header actions.
	ui.Column().Style(s.MinWidth(0), s.MarginEnd(-theme.SpaceTight)).Children(func() {
		treeKey := id
		if tree.gen > 0 {
			treeKey = id + "#" + strconv.FormatUint(tree.gen, 10)
		}
		tree.state.SetCompact(true)
		filetree.FileTree(&tree.state, filetree.Options{
			Label:      prop.Str(sectionTitle),
			RootPath:   prop.Str(rootPath),
			HideHeader: true,
			FitContent: true,
			Height:     800,
			ReadOnly:   prop.True,
			IconTint:   theme.TintPercent(0),
			OnSelection: func(items []filetree.Item) {
				if len(items) == 1 {
					state.Selected[id] = items[0].Ref.Path
					if o.OnSelectFile != nil {
						o.OnSelectFile(items[0].Ref.Path)
					}
				}
			},
			TrailingWidth: overviewFileStatsWidth + overviewRowActionGap + overviewRowActionWidth,
			Trailing: func(item filetree.Item) {
				if file, ok := tree.files[item.ID]; ok {
					renderOverviewTrailingSlot(func() {
						overviewFileStats(file.Added, file.Deleted, file.Path, true)
					}, nil)
					return
				}
				count := tree.counts[item.ID]
				renderOverviewTrailingSlot(func() {
					ui.Text(fmt.Sprint(count)).Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"), s.PaddingEnd(theme.SpaceMicro)).
						Tooltip(panelTextLive("threadPanelOverviewChangedFileCount", map[string]any{"count": count}))
				}, nil)
			},
		}).Key(treeKey).Style(s.BorderWidth(0), s.Radius(0))
	})

	if hiddenCount > 0 {
		moreLabel := panelTextLive("threadPanelMoreItems", map[string]any{"count": hiddenCount})
		bindPanelClick(button.Button(moreLabel, button.Options{
			Icon: icons.ChevronDown,
			Style: button.Style{
				Variant: button.Quiet,
				Size:    button.Compact,
			},
		}).Key("files-more-"+id).Style(s.Width(s.Fill), s.Justify(s.Start), paintutil.MutedText(tokens)), func() {
			defer state.Refresh()
			state.FilesExpanded[id] = true
			state.userToggled[id] = true
		})
	}
	// Replace can clear a removed cursor without an input-driven OnSelection.
	if file, ok := tree.files[tree.state.Selected]; ok {
		state.Selected[id] = file.Path
	} else if dirPath, ok := strings.CutPrefix(tree.state.Selected, overviewDirIDPrefix); ok {
		state.Selected[id] = dirPath
	} else {
		state.Selected[id] = ""
	}
}
