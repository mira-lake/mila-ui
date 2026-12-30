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
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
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

func renderOverviewAutomations(state *OverviewState, prepGen *ui.Signal[uint64], data OverviewData, locale string) {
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
	renderOverviewSection(state, prepGen, "automations", prop.Str(label), func() int { return n }, true, nil, func() {
		renderOverviewListRows(state, "automations", label, items, false, 0, false, nil)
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

type overviewCollabNodeStruct struct {
	id       string
	hasKids  bool
	isOpen   bool
	children []overviewCollabNodeStruct
}

func sameOverviewCollabNodes(a, b []overviewCollabNodeStruct) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].id != b[i].id ||
			a[i].hasKids != b[i].hasKids ||
			a[i].isOpen != b[i].isOpen ||
			!sameOverviewCollabNodes(a[i].children, b[i].children) {
			return false
		}
	}
	return true
}

type overviewCollabRowLive struct {
	item            OverviewCollaborator
	isCurrent       bool
	directCount     int
	descendantCount int
	locale          string
}

func sameOverviewCollabRowLive(a, b *overviewCollabRowLive) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.item == b.item &&
		a.isCurrent == b.isCurrent &&
		a.directCount == b.directCount &&
		a.descendantCount == b.descendantCount &&
		a.locale == b.locale
}

type overviewCollabLive struct {
	locale    string
	dir       ui.Direction
	filtered  bool
	filterKey string
	roots     []overviewCollabNodeStruct
	byID      map[string]overviewCollabRowLive
}

type overviewCollabStruct struct {
	locale    string
	dir       ui.Direction
	filtered  bool
	filterKey string
	roots     []overviewCollabNodeStruct
}

func sameOverviewCollabStruct(a, b *overviewCollabStruct) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.locale == b.locale &&
		a.dir == b.dir &&
		a.filtered == b.filtered &&
		a.filterKey == b.filterKey &&
		sameOverviewCollabNodes(a.roots, b.roots)
}

func (state *OverviewState) projectCollaborators(items []OverviewCollaborator, idx threadcore.OverviewCollabIndex, locale, needle string) ([]string, map[string][]string) {
	if needle == "" {
		state.collabFilterKey = ""
		return idx.Children[""], idx.Children
	}
	key := threadcore.EncodeCompositeKey(locale, needle)
	if state.collabFilterKey != key {
		state.collabFilterKey = key
		state.CollaborationFilterOpen = make(map[string]*bool)
	}
	return threadcore.ProjectOverviewCollab(idx, needle, func(id string) string {
		if pos, ok := idx.IndexByID[id]; ok {
			return items[pos].Title
		}
		return ""
	})
}

func renderOverviewCollaboration(state *OverviewState, peekData func() OverviewData, index func() threadcore.OverviewCollabIndex, prepGen *ui.Signal[uint64], o OverviewOptions) {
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
					"collaboration",
					&state.CollaborationSearch,
					&state.CollaborationQuery,
					&state.collabQueryField,
					&state.collabSearchButton,
					i18n.Live(c, "threadPanelOverviewSearchCollaboration"),
					i18n.Live(c, "threadPanelOverviewCloseCollaborationSearch"),
				)
			}
		}

		renderOverviewSection(state, prepGen, "collaboration", title, func() int {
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

			hoverScope := &hovercard.Scope{}
			ui.OnCleanup(func() { hoverScope.Dismiss() })

			collabLiveMemo := ui.NewMemoFunc(func() *overviewCollabLive {
				prepGen.Get()
				q := query.Get()
				locale := c.Locale()
				dir := mount.Direction(c, state.viewportHandle)
				data := peekData()
				idx := index()
				needle := ""
				if searching {
					needle = threadcore.NormalizeQuery(q)
				}
				filtered := needle != ""
				roots, children := state.projectCollaborators(data.Collaborators, idx, locale, needle)

				byID := make(map[string]overviewCollabRowLive, len(data.Collaborators))
				visiting := make(map[string]bool)
				var collect func(id string) (overviewCollabNodeStruct, bool)
				collect = func(id string) (overviewCollabNodeStruct, bool) {
					if visiting[id] {
						return overviewCollabNodeStruct{}, false
					}
					visiting[id] = true
					defer delete(visiting, id)
					var item OverviewCollaborator
					if pos, ok := idx.IndexByID[id]; ok {
						item = data.Collaborators[pos]
					}
					kids := children[id]
					isOpen := false
					if len(kids) > 0 {
						isOpen = *state.collabDisclosure(id, filtered)
					}
					byID[id] = overviewCollabRowLive{
						item:            item,
						isCurrent:       data.CurrentCollaboratorID != "" && data.CurrentCollaboratorID == id,
						directCount:     len(idx.Children[id]),
						descendantCount: idx.Descendants[id],
						locale:          locale,
					}
					node := overviewCollabNodeStruct{
						id:      id,
						hasKids: len(kids) > 0,
						isOpen:  isOpen,
					}
					if isOpen {
						node.children = make([]overviewCollabNodeStruct, 0, len(kids))
						for _, kid := range kids {
							if childNode, ok := collect(kid); ok {
								node.children = append(node.children, childNode)
							}
						}
					}
					return node, true
				}
				rootNodes := make([]overviewCollabNodeStruct, 0, len(roots))
				for _, r := range roots {
					if n, ok := collect(r); ok {
						rootNodes = append(rootNodes, n)
					}
				}
				// A reveal belongs to the next unfiltered tree, even if the
				// requested row is missing or its ancestors are unreachable.
				if !filtered && state.collabReveal != "" {
					if _, ok := byID[state.collabReveal]; !ok {
						state.collabReveal = ""
					}
				}
				return &overviewCollabLive{
					locale:    locale,
					dir:       dir,
					filtered:  filtered,
					filterKey: state.collabFilterKey,
					roots:     rootNodes,
					byID:      byID,
				}
			}, nil)

			collabStructMemo := ui.NewMemoFunc(func() *overviewCollabStruct {
				lv := collabLiveMemo.Get()
				return &overviewCollabStruct{
					locale:    lv.locale,
					dir:       lv.dir,
					filtered:  lv.filtered,
					filterKey: lv.filterKey,
					roots:     lv.roots,
				}
			}, sameOverviewCollabStruct)

			ui.DynamicOn(collabStructMemo.Get, func(st *overviewCollabStruct) {
				if len(st.roots) == 0 {
					ui.Text(i18n.Live(c, "threadPanelOverviewNoCollaborators")).
						Style(paintutil.LabelSize(tokens), paintutil.MutedText(tokens), s.Padding(6, 0))
					return
				}

				openSessionLabel := panelTextFor(st.locale, "threadPanelOverviewOpenSession", nil)
				openCollabAndCloseHover := func(id string) {
					hoverScope.Dismiss()
					state.CollaborationRequested = id
					if o.OnOpenSession != nil {
						o.OnOpenSession(id)
					}
				}

				treeKey := "collaboration-tree"
				if st.filtered {
					treeKey += "-search"
				}
				tree := ui.Column().Key(treeKey).Role(ui.RoleTree).FocusGroup(ui.Vertical)

				tree.Label(title).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(2)).Children(func() {
					var rows sessionRows
					var targets map[string]ui.Element
					if !st.filtered {
						targets = make(map[string]ui.Element)
						readers.WatchUint64(prepGen.Get, func(_, _ uint64) {
							if id := state.collabReveal; id != "" {
								if row := targets[id]; row.Valid() {
									state.CollaborationSelected = id
									state.collabReveal = ""
									row.Focus()
								}
							}
						})
					}
					var build func(node overviewCollabNodeStruct, depth int)
					build = func(node overviewCollabNodeStruct, depth int) {
						id := node.id
						var open *bool
						if node.hasKids {
							open = new(node.isOpen)
						}
						setOpen := func() {
							*state.collabDisclosure(id, st.filtered) = *open
							state.Refresh()
						}
						last := collabLiveMemo.Peek().byID[id]
						alive := true
						ui.OnCleanup(func() { alive = false })
						rowMemo := ui.NewMemoFunc(func() *overviewCollabRowLive {
							if cur, ok := collabLiveMemo.Get().byID[id]; ok {
								last = cur
							}
							cp := last
							return &cp
						}, sameOverviewCollabRowLive)
						readRow := func() overviewCollabRowLive {
							if !alive {
								return last
							}
							return *rowMemo.Get()
						}

						readTone := func() session.Tone {
							return collabEffectiveTone(readRow().item.Tone)
						}
						readCompletedCheck := func() bool {
							item := readRow().item
							return item.Completed && collabEffectiveTone(item.Tone) != session.Error
						}
						readStatusText := func() string {
							if readCompletedCheck() {
								return panelTextFor(st.locale, "threadPanelCollabStatusCompleted", nil)
							}
							tone := readTone()
							return ui.Untrack(func() string { return session.StatusText(tone) })
						}
						readLeadIcon := func() *ui.SVG {
							item := readRow().item
							if item.ProviderIcon != nil {
								return item.ProviderIcon
							}
							return collabFallbackIcon(item.Relation, effectiveCollabRuntime(item.Relation, item.Runtime))
						}
						readTitle := func() string { return readRow().item.Title }
						readCurrent := func() bool { return readRow().isCurrent }

						base := rows.row(rows.reserve(1), id, depth, open, setOpen)
						row := bindPanelClick(
							navrow.StyleNavigationRow(base, 0, readCurrent).
								Style(s.Height(28), s.Padding(0), s.PaddingStart(float32(depth)*16), s.Gap(theme.SpaceMicro), paintutil.PrimaryText(tokens), s.FontWeight(400)).
								Label(readTitle),
							func() { openCollabAndCloseHover(id) },
						)
						row.Description(readStatusText)
						row.Style(s.Dynamic(func() s.Attr {
							if readCurrent() {
								return s.Background(tokens.Get().Surface.Hover)
							}
							return s.Of()
						}))
						row.OnFocus(func(on bool) {
							if on {
								state.CollaborationSelected = id
							}
						})
						hovered := hoverOf(row)
						titleColor := theme.Color(func(tok *theme.Tokens) s.Color {
							if readRow().item.Completed {
								return tok.Text.Secondary
							}
							return tok.Text.Primary
						})
						hasWorktree := ui.NewMemo(func() bool {
							return strings.TrimSpace(readRow().item.Worktree) != ""
						})
						hasCollapsedDescendants := ui.NewMemo(func() bool {
							return open != nil && !node.isOpen && readRow().descendantCount > 0
						})
						hasDuration := ui.NewMemo(func() bool {
							item := readRow().item
							return !item.Completed && item.Duration != ""
						})
						completedMemo := ui.NewMemo(readCompletedCheck)

						hasHover := ui.NewMemo(func() bool {
							item := readRow().item
							et := collabEffectiveTone(item.Tone)
							rk := effectiveCollabRuntime(item.Relation, item.Runtime)
							cc := item.Completed && et != session.Error
							stText := readStatusText()
							return overviewCollaboratorHasHoverMeta(st.locale, item, rk, cc, et, stText)
						})

						row.Children(func() {
							arrow := ui.Box().Key("disclosure").Style(s.Width(14), s.Height(28), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true)
							if open != nil {
								bindPanelClick(arrow.Style(s.Cursor(s.CursorPointer)), func() {
									*open = !*state.collabDisclosure(id, st.filtered)
									setOpen()
								})
								isOpen := node.isOpen
								arrow.Children(func() {
									ui.Icon(func() *ui.SVG {
										if isOpen {
											return icons.ChevronDown()
										}
										if st.dir == ui.RightToLeft {
											return icons.ChevronLeft()
										}
										return icons.ChevronRight()
									}).Style(s.Width(12), s.Height(12), paintutil.MutedText(tokens))
								})
							}
							renderCollabProviderIconLive(readLeadIcon, hovered, readCurrent, func() bool { return readRow().item.Completed })

							titleWrap := ui.Row().Key("title-wrap").Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro))
							titleWrap.Children(func() {
								titleEl := ui.Text(readTitle).Key("title").
									Style(paintutil.LabelSize(tokens), s.FontWeight(400), s.TextColor(titleColor), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
								size := titleEl.Size()
								titleWrap.Tooltip(func() string {
									if hasHover.Get() {
										return ""
									}
									width := size.Get().Width
									if width <= 0 {
										return ""
									}
									_ = c.Locale()
									_ = c.Zoom()
									typography := &tokens.Get().Typography
									curTitle := readTitle()
									measured := state.collabTitleWidthCache.MeasureIn(c, textmeasure.Key{Text: curTitle, Font: typography.UIFont, Size: typography.Label, Weight: 400})
									if width < measured {
										return curTitle
									}
									return ""
								})
								ui.Show(hasWorktree.Get, func() {
									session.WorktreeBadge(func() string { return strings.TrimSpace(readRow().item.Worktree) }, session.WorktreeOptions{}).Key("worktree")
								})
								ui.Show(hasCollapsedDescendants.Get, func() {
									renderCollabMicroPillLive(
										"descendants",
										func() string { return fmt.Sprintf("(+%d)", readRow().descendantCount) },
										func() string {
											r := readRow()
											return panelTextFor(st.locale, "threadPanelOverviewTreeCounts", map[string]any{"direct": r.directCount, "total": r.descendantCount})
										},
										true,
										func(tok *theme.Tokens) theme.Tone { return tok.Status.Neutral },
									)
								})
							})

							trailingContent := func() {
								ui.Row().Key("collab-meta").Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
									ui.Show(hasDuration.Get, func() {
										ui.Text(func() string { return readRow().item.Duration }).Key("duration").
											Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"), s.SingleLine(true), s.NoShrink(true))
									})
									ui.Box().Key("status-slot").Style(s.Width(14), s.Height(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
										ui.Show(completedMemo.Get, func() {
											ui.Box().Key("status-completed").Style(s.Width(14), s.Height(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
												Role(ui.RoleStatus).Label(readStatusText).Children(func() {
												ui.Icon(icons.CircleCheck()).Style(s.Width(13), s.Height(13), paintutil.MutedText(tokens)).AccessHidden(true)
											})
										}, func() {
											session.StatusDot(readTone, session.StatusOptions{
												QueuePaused: func() bool { return readRow().item.QueuePaused },
											}).Key("status")
										})
									})
								})
							}
							renderOverviewTrailingSlot(trailingContent, func() {
								openButton := navrow.RowAction(row, func() string { return openSessionLabel + ": " + readTitle() }, icons.ArrowUpRight(), navrow.RowActionOptions{Hovered: hovered}).
									Key("open-session").Style(s.Width(overviewRowActionWidth), s.Height(overviewRowActionWidth))
								bindPanelClick(openButton, func() { openCollabAndCloseHover(id) })
							})
						})

						hovercard.HoverCard(row, hovercard.Options{
							ID:        id,
							Scope:     hoverScope,
							Placement: hovercard.StartStart,
							Width:     268,
							OpenDelay: hovercard.SlowOpenDelay,
							WarmDelay: hovercard.SlowWarmDelay,
							Disabled:  func() bool { return !hasHover.Get() },
						}, func() {
							renderOverviewCollaboratorHoverCardLive(st.locale, readRow)
						})

						if state.collabReveal == id && !st.filtered {
							row.AutoFocus()
							state.CollaborationSelected = id
							state.collabReveal = ""
						}
						if !st.filtered {
							targets[id] = row
						}
						if !node.isOpen || len(node.children) == 0 {
							return
						}
						ui.Column().Style(s.Gap(2), s.Dynamic(func() s.Attr {
							return panelGroupTransition(reduced.Get())
						})).Children(func() {
							for _, child := range node.children {
								build(child, depth+1)
							}
						})
					}
					for _, rootNode := range st.roots {
						build(rootNode, 0)
					}
				})
			})
		})
	})
}

func overviewCollaboratorHasHoverMeta(locale string, item OverviewCollaborator, runtimeKind session.RuntimeKind, completedCheck bool, effectiveTone session.Tone, statusText string) bool {
	subtitle := panelchrome.CollabHoverSubtitle(locale, statusText, completedCheck, item.QueuePaused)
	return panelchrome.CollabHoverBody(locale, item.Summary, subtitle, statusText, completedCheck, effectiveTone == session.Running) != "" ||
		item.Origin != session.CollabOriginFresh ||
		item.Subscription != "" ||
		item.DeliveryMode != "" ||
		strings.TrimSpace(item.Worktree) != "" ||
		strings.TrimSpace(item.TotalDuration) != "" ||
		strings.TrimSpace(item.UpdatedText) != "" ||
		runtimeKind != "" ||
		item.Relation != ""
}

func renderOverviewCollaboratorHoverCardLive(locale string, readRow func() overviewCollabRowLive) {
	session.CollabHoverCard(func() session.CollabHoverData {
		item := readRow().item
		effectiveTone := collabEffectiveTone(item.Tone)
		runtimeKind := effectiveCollabRuntime(item.Relation, item.Runtime)
		completedCheck := item.Completed && effectiveTone != session.Error
		statusText := ui.Untrack(func() string { return session.StatusText(effectiveTone) })
		if completedCheck {
			statusText = panelTextFor(locale, "threadPanelCollabStatusCompleted", nil)
		}
		leadIcon := item.ProviderIcon
		if leadIcon == nil {
			leadIcon = collabFallbackIcon(item.Relation, runtimeKind)
		}
		dur := strings.TrimSpace(item.TotalDuration)
		if dur == "" && !item.Completed {
			dur = strings.TrimSpace(item.Duration)
		}
		return session.CollabHoverData{
			Locale:       locale,
			Icon:         leadIcon,
			Title:        item.Title,
			StatusText:   statusText,
			Completed:    completedCheck,
			Tone:         effectiveTone,
			QueuePaused:  item.QueuePaused,
			Summary:      strings.TrimSpace(item.Summary),
			Relation:     item.Relation,
			Subscription: panelchrome.FormatCollabSubscriptionSummary(locale, threadcore.CollabRelation(item.Relation), threadcore.CollabSubscription(item.Subscription), threadcore.CollabDeliveryMode(item.DeliveryMode), true),
			Origin:       item.Origin,
			RuntimeText:  session.RuntimeText(runtimeKind, ""),
			Worktree:     item.Worktree,
			Duration:     dur,
			Footer:       strings.TrimSpace(item.UpdatedText),
		}
	})
}

func overviewTimestamp(ts time.Time, readNow func() time.Time) {
	c := ui.Current()
	timer.RelativeTime(
		func() time.Time { return ts },
		readNow,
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

func renderOverviewGit(state *OverviewState, prepGen *ui.Signal[uint64], data OverviewData, readNow func() time.Time, o OverviewOptions, trailingDivider bool, locale string, forksWidth, commitsWidth float32) {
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
			renderOverviewForks(state, prepGen, data, readNow, locale, forksWidth)
		}
		renderOverviewCommits(state, prepGen, data, readNow, o, locale, commitsWidth)
		renderOverviewFileSection(
			state, prepGen, "files",
			panelTextFor(locale, "threadPanelOverviewFilesChanged", nil),
			panelTextFor(locale, "threadPanelOverviewCommittedStats", nil),
			data.CommittedFiles, data, o, locale,
		)
		if len(data.UncommittedFiles) > 0 {
			renderOverviewFileSection(
				state, prepGen, "uncommitted",
				panelTextFor(locale, "threadPanelOverviewUncommitted", nil),
				panelTextFor(locale, "threadPanelOverviewWorkingStats", nil),
				data.UncommittedFiles, data, o, locale,
			)
		}
	})
}

func renderOverviewForks(state *OverviewState, prepGen *ui.Signal[uint64], data OverviewData, readNow func() time.Time, locale string, timeWidth float32) {
	title := panelTextFor(locale, "threadPanelOverviewForks", nil)
	items := make([]list.Item, 0, len(data.Forks))

	for _, fork := range data.Forks {
		f := fork
		var trailing func()
		if !f.UpdatedAt.IsZero() && !data.Now.IsZero() {
			trailing = func() { overviewTimestamp(f.UpdatedAt, readNow) }
		}
		items = append(items, list.Item{
			ID:       f.ID,
			Title:    f.Title,
			Icon:     icons.GitFork(),
			Trailing: trailing,
		})
	}
	n := len(items)
	renderOverviewSection(state, prepGen, "forks", prop.Str(title), func() int { return n }, true, nil, func() {
		renderOverviewListRows(state, "forks", title, items, false, timeWidth, false, nil)
	}).Style(s.BorderWidth(0))
}

func renderOverviewCommits(state *OverviewState, prepGen *ui.Signal[uint64], data OverviewData, readNow func() time.Time, o OverviewOptions, locale string, timeWidth float32) {
	c := ui.Current()
	tokens := theme.TokensOf()
	title := panelTextFor(locale, "threadPanelOverviewCommits", nil)
	copySHALabel := i18n.Live(c, "threadPanelCopySHA")
	items := make([]list.Item, 0, len(data.Commits))

	for _, commit := range data.Commits {
		cm := commit
		subject := cm.Subject
		if subject == "" {
			subject = shortCommitSHA(cm)
		}
		var trailing func()
		if !cm.Timestamp.IsZero() && !data.Now.IsZero() {
			trailing = func() { overviewTimestamp(cm.Timestamp, readNow) }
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
	unavailable := len(data.Commits) == 0 && overviewCommittedFilesUnavailable(data)
	n := len(items)
	if unavailable {
		n = -1
	}
	renderOverviewSection(state, prepGen, "commits", prop.Str(title), func() int { return n }, revealActions, actions, func() {
		if unavailable {
			ui.Text(i18n.Live(c, "threadPanelOverviewCommittedFilesUnavailable")).Key("empty-commits").
				Style(paintutil.LabelSize(tokens), paintutil.MutedText(tokens), s.Padding(6, 0))
			return
		}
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

func renderOverviewFileSection(state *OverviewState, prepGen *ui.Signal[uint64], id, title, statsLabel string, files []GitCommitFile, data OverviewData, o OverviewOptions, locale string) {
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
	renderOverviewSection(state, prepGen, id, prop.Str(title), func() int { return n }, false, func() {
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
			state.selectItem(id, "")
		}
		tree = newOverviewFileTree(rootPath, id, shown)
		tree.gen = state.fileTreeGen
		state.fileTrees[id] = tree
	} else if !slices.Equal(tree.snapshot, shown) {
		next := newOverviewFileTree(rootPath, id, shown)
		tree.state.Replace(next.state.Nodes)
		tree.files, tree.counts, tree.snapshot = next.files, next.counts, next.snapshot
	}
	tree.syncSelection(state, id)
	// A click updates the tree without changing the section snapshot.
	readers.WatchUint64(func() uint64 { return state.changes() }, func(_, _ uint64) {
		tree.syncSelection(state, id)
	})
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
					state.selectItem(id, items[0].Ref.Path)
					tree.syncedPath = items[0].Ref.Path
					if file, ok := tree.files[items[0].ID]; ok && o.OnSelectFile != nil {
						o.OnSelectFile(file.Path)
					}
				} else if len(items) == 0 {
					state.selectItem(id, "")
					tree.syncedPath = ""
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
			if state.FilesExpanded == nil {
				state.FilesExpanded = make(map[string]bool)
			}
			state.FilesExpanded[id] = true
			state.userToggled[id] = true
		})
	}
}
