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
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func renderOverviewAutomations(state *OverviewState, data OverviewData, reduced bool) {
	label := panelText("threadPanelOverviewAutomations", nil)
	items := make([]list.Item, 0, len(data.Automations))
	for _, auto := range data.Automations {
		items = append(items, list.Item{
			ID:      auto.ID,
			Title:   auto.Title,
			Context: auto.Schedule,
			Icon:    icons.Clock(),
		})
	}
	renderOverviewSection(state, "automations", label, len(items), true, nil, func() {
		renderOverviewListRows(state, "automations", label, items, false, 0, false, nil)
	}, reduced)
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

func renderOverviewCollaboration(state *OverviewState, data OverviewData, o OverviewOptions, reduced bool, getCollabIdx func() threadcore.OverviewCollabIndex) {
	c := ui.Current()
	tokens := theme.TokensOf()
	title := panelText("threadPanelOverviewCollaboration", nil)
	openSessionLabel := panelText("threadPanelOverviewOpenSession", nil)

	var actions func()
	revealActions := !state.CollaborationSearch
	if o.OnOpenCollaboration != nil {
		revealActions = false
		actions = func() {
			overviewDrillButton(panelText("threadPanelOverviewOpenSection", map[string]any{"section": title}), o.OnOpenCollaboration, reduced)
		}
	} else {
		actions = func() {
			overviewSearchAction(state,

				state.Open["collaboration"],
				&state.CollaborationSearch,
				&state.CollaborationQuery,
				&state.collabQueryField,
				&state.collabSearchButton,
				panelText("threadPanelOverviewSearchCollaboration", nil),
				panelText("threadPanelOverviewCloseCollaborationSearch", nil),
				reduced,
			)
		}
	}

	renderOverviewSection(state, "collaboration", title, len(data.Collaborators), revealActions, actions, func() {
		query := fieldSignal(&state.CollaborationQuery)
		if o.OnOpenCollaboration == nil && state.CollaborationSearch {
			searchLabel := panelText("threadPanelOverviewSearchCollaboration", nil)
			ed := input.SearchInput(query, input.SearchOptions{
				Label:       prop.Str(searchLabel),
				Placeholder: prop.Str(searchLabel),
				Size:        button.Small,
				HideIcon:    true,
			})
			ed.Key("collaboration-query").Ref(&state.collabQueryField)
			if state.pendingSearch == &state.collabQueryField {
				state.pendingSearch = nil
				focusWhenMounted(ed.Element)
			}
			onEmptySearchEscape(ed, query, func() {
				state.CollaborationSearch = false
				state.collabSearchButton.Focus()
				state.Refresh()
			})
		}
		ui.DynamicOn(query.Get, func(q string) {
			tok := *tokens.Peek()
			idx := getCollabIdx()
			roots := idx.Children[""]
			children := func(id string) []string { return idx.Children[id] }
			filtered := o.OnOpenCollaboration == nil && strings.TrimSpace(q) != ""
			if filtered {
				needle := threadcore.NormalizeQuery(q)
				var projection map[string][]string
				roots, projection = threadcore.ProjectOverviewCollab(idx, needle, func(id string) string {
					if pos, ok := idx.IndexByID[id]; ok {
						return data.Collaborators[pos].Title
					}
					return ""
				})
				children = func(id string) []string { return projection[id] }
				key := threadcore.EncodeCompositeKey(c.Locale(), needle)
				if state.collabFilterKey != key {
					state.collabFilterKey = key
					state.CollaborationFilterOpen = make(map[string]*bool)
					for id := range projection {
						*state.collabDisclosure(id, true) = true
					}
				}
			} else {
				state.collabFilterKey = ""
			}

			if len(roots) == 0 {
				ui.Text(panelText("threadPanelOverviewNoCollaborators", nil)).
					Style(s.FontSize(tok.Typography.Label), s.TextColor(tok.Text.Muted), s.Padding(6, 0))
				return
			}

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
			var hoverScope *hovercard.Scope
			hoverScope = &hovercard.Scope{}
			ui.OnCleanup(hoverScope.Close)
			openCollabAndCloseHover := func(id string) {
				if hoverScope != nil {
					hoverScope.Close()
				}
				openCollab(id)
			}

			tree.Label(title).Style(s.Width(s.Fill)).Style(s.MinWidth(0)).Style(s.Gap(2)).Children(func() {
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
					base := rows.row(rows.reserve(1), id, len(visiting)-1, open, state.Refresh)
					isCurrent := data.CurrentCollaboratorID != "" && data.CurrentCollaboratorID == id
					effectiveTone := collabEffectiveTone(item.Tone)
					runtimeKind := effectiveCollabRuntime(item.Relation, item.Runtime)
					completedCheck := item.Completed && effectiveTone != status.SessionError
					statusText := status.SessionStatusText(effectiveTone)
					if completedCheck {
						statusText = panelText("threadPanelCollabStatusCompleted", nil)
					}
					leadIcon := item.ProviderIcon
					if leadIcon == nil {
						leadIcon = collabFallbackIcon(item.Relation, runtimeKind)
					}

					row := onPanelClick(navrow.StyleNavigationRow(base, 0, isCurrent).Style(s.Height(28)).Style(s.Padding(0)).Style(s.PaddingStart(float32(len(visiting)-1)*16)).Style(s.Gap(theme.SpaceMicro)).Label(item.Title).Style(s.TextColor(tok.Text.Primary)).Style(s.FontWeight(400)), func() { openCollabAndCloseHover(id) })
					count := idx.Descendants[id]
					row.Description(statusText)
					if isCurrent {
						row.Style(s.Background(tok.Surface.Hover))
					}
					row.OnFocus(func(on bool) {
						if on {
							state.CollaborationSelected = id
						}
					})
					hovered := hoverOf(row)
					titleColor := tok.Text.Primary
					if item.Completed {
						titleColor = tok.Text.Secondary
					}
					row.Children(func() {
						arrow := ui.Box().Key("disclosure").Style(s.Width(14), s.Height(28), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true)
						if open != nil {
							onPanelClick(arrow.Style(s.Cursor(s.CursorPointer)), func() {
								*open = !*open
								state.Refresh()
							})
							glyph := icons.ChevronRight()
							if panelRTL(c) {
								glyph = icons.ChevronLeft()
							}
							if *open {
								glyph = icons.ChevronDown()
							}
							arrow.Children(func() {
								ui.Icon(glyph).Style(s.Width(12), s.Height(12), s.TextColor(tok.Text.Muted))
							})
						}
						renderCollabProviderIcon(leadIcon, hovered, isCurrent, item.Completed)

						ui.Row().Key("title-wrap").Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
							titleEl := ui.Text(item.Title).Key("title").
								Style(s.FontSize(tok.Typography.Label), s.FontWeight(400), s.TextColor(titleColor), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
							size := titleEl.Size()
							row.Tooltip(func() string {
								width := size.Get().Width
								if width <= 0 {
									return ""
								}
								typography := &tokens.Get().Typography
								measured := state.collabTitleWidthCache.Measure(textmeasure.Key{Text: item.Title, Font: typography.UIFont, Size: typography.Label, Weight: 400})
								if width < measured {
									return item.Title
								}
								return ""
							})
							if wt := strings.TrimSpace(item.Worktree); wt != "" {
								status.SessionWorktreeBadge(wt, status.SessionWorktreeOptions{}).Key("worktree")
							}
							if count > 0 && open != nil && !*open {
								direct := len(idx.Children[id])
								tip := panelText("threadPanelOverviewTreeCounts", map[string]any{"direct": direct, "total": count})
								renderCollabMicroPill("descendants", fmt.Sprintf("(+%d)", count), tip, true, tok.Status.Neutral, tok)
							}
						})

						trailingContent := func() {
							ui.Row().Key("collab-meta").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
								if !item.Completed && item.Duration != "" {
									ui.Text(item.Duration).Key("duration").
										Style(s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.NoShrink(true))
								}
								ui.Box().Key("status-slot").Style(s.Width(14), s.Height(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
									if completedCheck {
										ui.Box().Key("status-completed").Style(s.Width(14), s.Height(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
											Role(ui.RoleStatus).Label(statusText).Children(func() {
											ui.Icon(icons.CircleCheck()).Style(s.Width(13), s.Height(13), s.TextColor(tok.Text.Muted)).AccessHidden(true)
										})
										return
									}
									et := effectiveTone
									qp := item.QueuePaused
									withPanelReduced(reduced, func() {
										status.SessionStatusDot(func() status.SessionTone { return et }, status.SessionStatusOptions{
											QueuePaused: prop.Flag(qp),
										}).Key("status")
									})
								})
							})
						}
						renderOverviewTrailingSlot(trailingContent, func() {
							onPanelClick(navrow.RowAction(row, openSessionLabel+": "+item.Title, icons.ArrowUpRight()).Key("open-session").Style(s.Width(overviewRowActionWidth), s.Height(overviewRowActionWidth)), func() { openCollabAndCloseHover(id) })
						})
					})
					if overviewCollaboratorHasHoverMeta(item, runtimeKind) {
						withPanelOverlayReduced(reduced, func() {
							hovercard.HoverCard(row, hovercard.Options{
								ID:        id,
								Scope:     hoverScope,
								Placement: hovercard.StartStart,
								Width:     268,
								OpenDelay: hovercard.SlowOpenDelay,
								WarmDelay: hovercard.SlowWarmDelay,
							}, func() {
								renderOverviewCollaboratorHoverCard(item, leadIcon, effectiveTone, runtimeKind, completedCheck, statusText, reduced)
							})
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
					ui.Column().Style(panelGroupTransition(reduced)).Children(func() {
						for _, child := range kids {
							build(child)
						}
					}).Style(s.Gap(2))
				}
				for _, root := range roots {
					build(root)
				}
			})
		})
	}, reduced)
}

func overviewCollaboratorHasHoverMeta(item OverviewCollaborator, runtimeKind status.SessionRuntimeKind) bool {
	return strings.TrimSpace(item.Summary) != "" ||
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
	item OverviewCollaborator,
	leadIcon *ui.SVG,
	effectiveTone status.SessionTone,
	runtimeKind status.SessionRuntimeKind,
	completedCheck bool,
	statusText string,
	reduced bool,
) {
	dur := strings.TrimSpace(item.TotalDuration)
	if dur == "" && !item.Completed {
		dur = strings.TrimSpace(item.Duration)
	}
	fields := buildCollabHoverFields(collabHoverMetaSpec{
		relation:     item.Relation,
		subscription: formatCollabSubscriptionSummary(item.Relation, item.Subscription, item.DeliveryMode, true),
		originText:   collabOriginLabel(item.Origin),
		runtimeKind:  runtimeKind,
		worktree:     item.Worktree,
		duration:     dur,
	})
	renderCollabHoverCardBody(collabHoverCardData{
		icon:        leadIcon,
		title:       item.Title,
		statusText:  statusText,
		completed:   completedCheck,
		tone:        effectiveTone,
		queuePaused: item.QueuePaused,
		summary:     strings.TrimSpace(item.Summary),
		fields:      fields,
		footer:      strings.TrimSpace(item.UpdatedText),
		reduced:     reduced,
	})
}

func overviewTimestamp(ts, now time.Time) {
	timer.RelativeTime(
		func() time.Time { return ts },
		func() time.Time { return now },
		timer.RelativeTimeOptions{
			Label: prop.Str(panelText("threadPanelOverviewUpdated", nil)),
		},
	)
}

func overviewTimestampWidth(state *OverviewState, ts, now time.Time) float32 {
	c := ui.Current()
	tok := *theme.TokensOf().Peek()
	value := timer.FormatRelativeTime(ts, now, c.Locale())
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

func renderOverviewGit(state *OverviewState, data OverviewData, o OverviewOptions, reduced, trailingDivider bool) {
	tok := *theme.TokensOf().Peek()
	gitTitle := panelText("threadPanelGitTitle", nil)
	gitCol := ui.Column().Key("git").Style(s.Width(s.Fill), s.MinWidth(0)).
		Role(ui.RoleGroup).Label(gitTitle)
	if trailingDivider {
		gitCol.Style(s.BorderWidth(0, 0, 1, 0)).Style(s.BorderColor(seamColor(tok)))
	}
	gitCol.Children(func() {
		ui.Text(gitTitle).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(tok.Text.Muted)).Style(s.Padding(10, 12, 0))
		if len(data.Forks) > 0 {
			renderOverviewForks(state, data, reduced)
		}
		renderOverviewCommits(state, data, o, reduced)
		renderOverviewFileSection(
			state, "files",
			panelText("threadPanelOverviewFilesChanged", nil),
			panelText("threadPanelOverviewCommittedStats", nil),
			data.CommittedFiles, data, o, reduced,
		)
		if len(data.UncommittedFiles) > 0 {
			renderOverviewFileSection(
				state, "uncommitted",
				panelText("threadPanelOverviewUncommitted", nil),
				panelText("threadPanelOverviewWorkingStats", nil),
				data.UncommittedFiles, data, o, reduced,
			)
		}
	})
}

func renderOverviewForks(state *OverviewState, data OverviewData, reduced bool) {
	title := panelText("threadPanelOverviewForks", nil)
	items := make([]list.Item, 0, len(data.Forks))
	var timeWidth float32
	for _, fork := range data.Forks {
		f := fork
		if !f.UpdatedAt.IsZero() && !data.Now.IsZero() {
			timeWidth = max(timeWidth, overviewTimestampWidth(state, f.UpdatedAt, data.Now))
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
	renderOverviewSection(state, "forks", title, len(items), true, nil, func() {
		renderOverviewListRows(state, "forks", title, items, false, timeWidth, false, nil)
	}, reduced).Style(s.BorderWidth(0))
}

func renderOverviewCommits(state *OverviewState, data OverviewData, o OverviewOptions, reduced bool) {
	title := panelText("threadPanelOverviewCommits", nil)
	copySHALabel := panelText("threadPanelCopySHA", nil)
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
			timeWidth = max(timeWidth, overviewTimestampWidth(state, cm.Timestamp, data.Now))
			trailing = func() { overviewTimestamp(cm.Timestamp, data.Now) }
		}
		items = append(items, list.Item{
			ID:       cm.SHA,
			Title:    subject,
			Trailing: trailing,
			Actions: func() {
				overviewCopyButton(copySHALabel, cm.SHA, reduced)
			},
		})
	}
	var actions func()
	revealActions := true
	if o.OnOpenGit != nil {
		revealActions = false
		actions = func() {
			overviewDrillButton(panelText("threadPanelOverviewOpenSection", map[string]any{"section": title}), o.OnOpenGit, reduced)
		}
	}
	renderOverviewSection(state, "commits", title, len(items), revealActions, actions, func() {
		renderOverviewListRows(state, "commits", title, items, true, timeWidth, o.FitViewport, o.OnSelectCommit)
	}, reduced).Style(s.BorderWidth(0))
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
	}).Style(s.Padding(0, theme.SpaceMicro)).Style(s.BorderWidth(0))
	if interactive {
		stats.Style(s.Height(overviewRowActionWidth))
	}
}

func renderOverviewFileSection(state *OverviewState, id, title, statsLabel string, files []GitCommitFile, data OverviewData, o OverviewOptions, reduced bool) {
	added, deleted := overviewFileTotals(files)
	var drillAction func()
	if o.OnOpenChanges != nil {
		drillAction = func() {
			overviewDrillButton(panelText("threadPanelOverviewOpenSection", map[string]any{"section": title}), o.OnOpenChanges, reduced)
		}
	}
	renderOverviewSection(state, id, title, len(files), false, func() {
		renderOverviewTrailingSlot(func() {
			overviewFileStats(added, deleted, statsLabel, false)
		}, drillAction)
	}, func() {
		renderOverviewFiles(state, id, files, data, o, reduced)
	}, reduced).Style(s.BorderWidth(0))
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

func renderOverviewFiles(state *OverviewState, id string, files []GitCommitFile, data OverviewData, o OverviewOptions, reduced bool) {
	tok := *theme.TokensOf().Peek()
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
	captionSize := tok.Typography.Caption
	mutedInk := tok.Text.Muted
	// Extend the trailing edge by FileTree's outer row inset so host-trailing
	// shares the section right edge with list rows and header actions.
	ui.Column().Style(s.MinWidth(0), s.MarginEnd(-theme.SpaceTight)).Children(func() {
		treeKey := id
		if tree.gen > 0 {
			treeKey = id + "#" + strconv.FormatUint(tree.gen, 10)
		}
		tree.state.SetCompact(true)
		filetree.FileTree(&tree.state, filetree.Options{
			Label:      func() string { return panelText("threadPanelOverviewFilesChanged", nil) },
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
					ui.Text(fmt.Sprint(count)).Style(s.FontSize(captionSize), s.FontFeatures("tnum"), s.TextColor(mutedInk), s.PaddingEnd(theme.SpaceMicro)).
						Tooltip(panelText("threadPanelOverviewChangedFileCount", map[string]any{"count": count}))
				}, nil)
			},
		}).Key(treeKey).Style(s.BorderWidth(0)).Style(s.Radius(0))
	})

	if hiddenCount > 0 {
		moreLabel := panelText("threadPanelMoreItems", map[string]any{"count": hiddenCount})
		onPanelClick(button.Button(moreLabel, button.Options{
			Icon: icons.ChevronDown,
			Style: button.Style{
				Variant: button.Quiet,
				Size:    button.Compact,
			},
		}).Key("files-more-"+id).Style(s.Width(s.Fill)).Style(s.Justify(s.Start)).Style(s.TextColor(mutedInk)), func() {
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
