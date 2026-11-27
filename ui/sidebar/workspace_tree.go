package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// WorkspaceProject describes one top-level collapsible project header in a
// [WorkspaceTree]. Git projects populate Worktrees (placing their primary
// branch first); non-Git projects leave Worktrees empty and populate Sessions
// directly. Callers retain the slice and disclosure flags across frames.
type WorkspaceProject struct {
	ID        string
	Label     string
	Icon      *ui.SVG
	Expanded  bool
	Open      *bool
	Disabled  bool
	Worktrees []WorkspaceWorktree
	Sessions  []WorkspaceSession
}

// WorkspaceWorktree describes one Git worktree container row under a project
// (such as the primary checkout or a standalone feature worktree).
type WorkspaceWorktree struct {
	ID           string
	Branch       string
	Primary      bool
	Expanded     bool
	Open         *bool
	Disabled     bool
	ActiveShells int
	Sessions     []WorkspaceSession
}

// WorkspaceSession describes one persistent single-line session row
// (such as RuntimeAgent or resumable RuntimeCLI) in a [WorkspaceTree].
type WorkspaceSession struct {
	ID            string
	Title         string
	ProviderIcon  *ui.SVG
	Runtime       status.SessionRuntimeKind
	Status        status.SessionStatusOptions
	ActiveWorkers int
	Disabled      bool
	// Exiting marks an accepted-archive row still showing its brief check
	// phase; it renders inert so pointer and keyboard input skip it.
	Exiting bool
}

// WorkspaceTreeOptions configures [WorkspaceTree] presentation, disclosure,
// dynamic change animations, and row-level callbacks. Callers retain project
// slices, Scroll state, selection, and per-row action state.
type WorkspaceTreeOptions struct {
	Label      string
	SelectedID string
	// ShowWorktrees switches between the default 3-level Git worktree tree
	// (Project -> Worktree -> Session) and flattened 2-level sessions
	// (Project -> Session, attaching a compact worktree icon badge to
	// standalone worktree sessions). Non-Git projects always render 2 levels.
	ShowWorktrees bool
	// HideWorktreeGuides omits the subtle vertical hairline connecting an
	// expanded worktree to its child sessions.
	HideWorktreeGuides bool
	AnimateChanges     bool
	ReduceMotion       bool
	Disabled           bool
	ContentPadding     [4]float32
	Scroll             *ui.ScrollState
	// RevealID and RevealSeq optionally scroll a newly inserted or targeted
	// worktree or session row into view once whenever RevealSeq advances.
	RevealID  string
	RevealSeq uint64
	Header    func(*ui.Context)
	Footer    func(*ui.Context)

	OnSelectWorktree func(projectID, worktreeID string)
	OnSelectSession  func(projectID, worktreeID, sessionID string)

	// OnProjectTail builds an optional quiet right-edge action revealed on
	// project row hover or keyboard focus (for example "+ New session").
	OnProjectTail func(c *ui.Context, project WorkspaceProject, row ui.Element)
	// OnWorktreeTail builds an optional quiet right-edge action revealed on
	// worktree row hover or keyboard focus (for example "+ New session").
	OnWorktreeTail func(c *ui.Context, project WorkspaceProject, wt WorkspaceWorktree, row ui.Element)
	// OnSessionTail builds an optional primary tail action (such as an archive
	// UndoButton) that replaces the resting 28-DIP status slot on hover, focus,
	// or while active is true.
	OnSessionTail func(c *ui.Context, project WorkspaceProject, wt *WorkspaceWorktree, sess WorkspaceSession, row ui.Element) (active bool)

	// OnProjectRow, OnWorktreeRow, and OnSessionRow attach caller overlays
	// (such as context menus or slow hover cards) to the current-build row.
	OnProjectRow  func(c *ui.Context, project WorkspaceProject, row ui.Element)
	OnWorktreeRow func(c *ui.Context, project WorkspaceProject, wt WorkspaceWorktree, row ui.Element)
	OnSessionRow  func(c *ui.Context, project WorkspaceProject, wt *WorkspaceWorktree, sess WorkspaceSession, row ui.Element)
}

const (
	workspaceProjectHeight  float32 = 30
	workspaceWorktreeHeight float32 = 30
	workspaceSessionHeight  float32 = 34
	workspaceTailSlotWidth  float32 = 28
	workspaceWorktreeIndent float32 = 10
	workspaceSessionIndent  float32 = 28
	workspaceFlatIndent     float32 = 12
	workspaceGuideCenterX   float32 = 18
)

var (
	workspaceGroupTransition = ui.ElementTransition{
		Duration:     theme.DurationNormal,
		ExitDuration: theme.DurationFast,
		Ease:         overlay.EnterEase,
		ExitEase:     ui.EaseIn,
		Enter:        &ui.Motion{Collapse: true, Opacity: 1},
		Exit:         &ui.Motion{Collapse: true, Opacity: 0},
	}
	workspaceRowTransition = ui.ElementTransition{
		Duration:     theme.DurationNormal,
		ExitDuration: theme.DurationFast,
		Position:     true,
		Colors:       true,
		Ease:         overlay.EnterEase,
		ExitEase:     ui.EaseIn,
		Enter:        &ui.Motion{Collapse: true, Opacity: 0},
		Exit:         &ui.Motion{Collapse: true, Opacity: 0},
	}
	workspaceImmediateTransition = ui.ElementTransition{
		Duration:     -1,
		ExitDuration: -1,
	}
)

type workspaceMotionState struct {
	initialized   bool
	showWorktrees bool
	lastRevealSeq uint64
	openGroups    map[string]bool
	nextOpen      map[string]bool
}

type workspaceFlatEntry struct {
	worktree *WorkspaceWorktree
	session  WorkspaceSession
}

func workspaceProjectOpen(p *WorkspaceProject) *bool {
	if p.Open != nil {
		return p.Open
	}
	return &p.Expanded
}

func workspaceWorktreeOpen(w *WorkspaceWorktree) *bool {
	if w.Open != nil {
		return w.Open
	}
	return &w.Expanded
}

func workspaceWorktreeSummary(w *WorkspaceWorktree) (running, workers int) {
	for i := range w.Sessions {
		s := &w.Sessions[i]
		if s.Exiting {
			continue
		}
		if s.Status.Tone == status.SessionRunning || s.Status.Tone == status.SessionInterrupting {
			running++
		}
		if s.ActiveWorkers > 0 {
			workers += s.ActiveWorkers
		}
	}
	return running, workers
}

// WorkspaceTree renders a compact, keyboard-accessible project, worktree, and
// persistent session navigation tree inside a bounded clipped scroll pane.
//
// Top-level projects render as flush 0-DIP collapsible headers without outer
// tree guides. When ShowWorktrees is true, Git projects display their stable
// worktrees (with leading chevron disclosure separate from title selection and
// collapsed/expanded count conservation) above compactly indented session rows;
// when ShowWorktrees is false, all sessions flatten cleanly under their project
// with a compact worktree badge on standalone worktree sessions.
func WorkspaceTree(c *ui.Context, projects []WorkspaceProject, o WorkspaceTreeOptions) ui.Element {
	tok := theme.TokensFor(c.Theme())
	black := tok.Mode == theme.AppearanceBlack
	rtl := c.Direction() == ui.RightToLeft

	pad := o.ContentPadding
	if pad == ([4]float32{}) {
		pad = [4]float32{theme.SpaceTight, theme.SpaceTight, theme.SpaceTight, theme.SpaceTight}
	}

	root := ui.Column(c).FillWidth().MinWidth(0).Clip().Disabled(o.Disabled)
	root.Children(func() {
		if o.Header != nil {
			c.Key("header")
			ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Children(func() { o.Header(c) })
		}
		c.Key("scroll")
		scroller := ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).
			Padding(pad[0], pad[1], pad[2], pad[3]).
			ScrollbarInsets(4, 0, 4, 0)
		if o.Scroll != nil {
			scroller.TrackScroll(o.Scroll)
		}
		scroller.Children(func() {
			tree := ui.TreeBase(c)
			motion := ui.Local(tree.Root, "workspace-tree-motion", func() workspaceMotionState {
				return workspaceMotionState{
					openGroups: make(map[string]bool),
					nextOpen:   make(map[string]bool),
				}
			})
			modeSwitched := motion.initialized && motion.showWorktrees != o.ShowWorktrees
			reduced := o.ReduceMotion || c.Preferences().ReduceMotion
			animate := o.AnimateChanges && !reduced && !modeSwitched
			shouldReveal := o.RevealID != "" && o.RevealSeq != 0 && o.RevealSeq != motion.lastRevealSeq
			if shouldReveal {
				motion.lastRevealSeq = o.RevealSeq
			}
			clear(motion.nextOpen)

			tree.Root.Label(o.Label).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).Children(func() {
				for pi := range projects {
					proj := &projects[pi]
					projDisabled := o.Disabled || proj.Disabled
					projOpen := workspaceProjectOpen(proj)
					projKey := "p:" + proj.ID
					projWasOpen := motion.initialized && motion.openGroups[projKey]
					if *projOpen {
						motion.nextOpen[projKey] = true
					}

					c.Key(projKey)
					var part ui.TreeItemParts
					var row ui.Element
					if projDisabled {
						row = ui.Row(c).Role(ui.RoleTreeItem).Shrink(0).IgnoreInput(true).Expanded(*projOpen)
					} else {
						part = tree.Item(projOpen)
						row = part.Row
					}
					row.Level(1).Disabled(projDisabled).FillWidth().MinWidth(0).
						Height(workspaceProjectHeight).Shrink(0).
						Padding(0, theme.SpaceTight).Gap(theme.SpaceInline).
						AlignItems(ui.Center).Radius(theme.RadiusControl).Label(proj.Label)
					if pi > 0 {
						row.Margin(theme.SpaceTight, 0, 0, 0)
					}
					styleWorkspaceRowSurface(c, row, tok, black, false, !projDisabled, 0)
					if !projDisabled {
						row.OnClick(func() { *projOpen = !*projOpen })
					}
					if animate && motion.initialized {
						row.Transition(workspaceRowTransition)
					} else {
						row.Transition(workspaceImmediateTransition)
					}

					hovered := row.Hovered() && !projDisabled
					projIcon := proj.Icon
					if projIcon == nil {
						if *projOpen {
							projIcon = icons.FolderOpen()
						} else {
							projIcon = icons.Folder()
						}
					}
					row.Children(func() {
						iconColor := tok.Text.Secondary
						if hovered {
							iconColor = tok.Text.Primary
						}
						if projDisabled {
							iconColor = tok.Disabled.Icon
						}
						ui.Icon(c, projIcon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(iconColor).AccessHidden(true)

						textColor := tok.Text.Primary
						if projDisabled {
							textColor = tok.Disabled.Text
						}
						ui.Text(c, proj.Label).Grow(1).MinWidth(0).
							FontSize(theme.FontLabel).FontWeight(600).
							TextColor(textColor).SingleLine().Ellipsis("…")

						if o.OnProjectTail != nil {
							ui.Box(c).Size(workspaceTailSlotWidth, workspaceTailSlotWidth).Shrink(0).Center().Children(func() {
								o.OnProjectTail(c, *proj, row)
							})
						}
					})
					if o.OnProjectRow != nil {
						o.OnProjectRow(c, *proj, row)
					}

					buildProjectChildren := func() {
						childAnimate := animate && projWasOpen
						if o.ShowWorktrees && len(proj.Worktrees) > 0 {
							for wi := range proj.Worktrees {
								wt := &proj.Worktrees[wi]
								renderWorkspaceWorktree(c, tree, motion, tok, black, rtl, proj, wt, projDisabled, o, animate, childAnimate, reduced, shouldReveal)
							}
							return
						}
						// Flattened 2-level projection (either ShowWorktrees is false or non-Git project).
						var flat []workspaceFlatEntry
						if len(proj.Worktrees) > 0 {
							for wi := range proj.Worktrees {
								wt := &proj.Worktrees[wi]
								for si := range wt.Sessions {
									flat = append(flat, workspaceFlatEntry{worktree: wt, session: wt.Sessions[si]})
								}
							}
						} else {
							for si := range proj.Sessions {
								flat = append(flat, workspaceFlatEntry{session: proj.Sessions[si]})
							}
						}
						for fi := range flat {
							entry := flat[fi]
							renderWorkspaceSession(c, tree, tok, black, proj, entry.worktree, entry.session, projDisabled, 2, workspaceFlatIndent, o, childAnimate, reduced, shouldReveal)
						}
					}

					var group ui.Element
					if !projDisabled {
						group = part.Group(buildProjectChildren)
					} else if *projOpen {
						c.Key(row.ID())
						group = ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Disabled(true)
						group.Children(buildProjectChildren)
					}
					if group.Valid() {
						group.FillWidth().MinWidth(0).Gap(theme.SpaceHairline)
						if animate {
							group.Transition(workspaceGroupTransition)
						} else {
							group.Transition(workspaceImmediateTransition)
						}
					}
				}
			})

			motion.openGroups, motion.nextOpen = motion.nextOpen, motion.openGroups
			motion.showWorktrees = o.ShowWorktrees
			motion.initialized = true
		})
		if o.Footer != nil {
			c.Key("footer")
			ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Children(func() { o.Footer(c) })
		}
	})
	return root
}

func renderWorkspaceWorktree(
	c *ui.Context,
	tree ui.TreeParts,
	motion *workspaceMotionState,
	tok theme.Tokens,
	black, rtl bool,
	proj *WorkspaceProject,
	wt *WorkspaceWorktree,
	parentDisabled bool,
	o WorkspaceTreeOptions,
	animate, rowAnimate, reduced, shouldReveal bool,
) {
	wtDisabled := parentDisabled || wt.Disabled
	wtOpen := workspaceWorktreeOpen(wt)
	wtKey := "w:" + wt.ID
	wtWasOpen := motion.initialized && motion.openGroups[wtKey]
	if *wtOpen {
		motion.nextOpen[wtKey] = true
	}
	running, workers := workspaceWorktreeSummary(wt)
	selected := o.SelectedID == wt.ID
	wtLabel := wt.Branch
	if wt.ActiveShells > 0 {
		wtLabel += " · " + i18n.Text(c, "sessionShellCount", map[string]any{"count": wt.ActiveShells})
	}
	if !*wtOpen {
		if workers > 0 {
			wtLabel += " · " + i18n.Text(c, "sessionWorkersActive", map[string]any{"count": workers})
		}
		if running > 0 {
			wtLabel += " · " + i18n.Text(c, "sessionRunningCount", map[string]any{"count": running})
		}
	}

	c.Key(wtKey)
	var part ui.TreeItemParts
	var row ui.Element
	if wtDisabled {
		row = ui.Row(c).Role(ui.RoleTreeItem).Shrink(0).IgnoreInput(true).Expanded(*wtOpen)
	} else {
		part = tree.Item(wtOpen)
		row = part.Row
	}
	row.Level(2).Disabled(wtDisabled).Selected(selected).
		FillWidth().MinWidth(0).Height(workspaceWorktreeHeight).Shrink(0).
		Padding(0, theme.SpaceTight).PaddingStart(workspaceWorktreeIndent).
		Gap(theme.SpaceMicro).AlignItems(ui.Center).Radius(theme.RadiusControl).
		Label(wtLabel)
	styleWorkspaceRowSurface(c, row, tok, black, selected, !wtDisabled, workspaceWorktreeIndent)
	if rowAnimate {
		row.Transition(workspaceRowTransition)
	} else {
		row.Transition(workspaceImmediateTransition)
	}
	if shouldReveal && o.RevealID == wt.ID {
		row.ScrollIntoView()
	}

	chevronToggled := false
	if !wtDisabled {
		projID, wtID := proj.ID, wt.ID
		row.OnClick(func() {
			if chevronToggled {
				return
			}
			if o.OnSelectWorktree != nil {
				o.OnSelectWorktree(projID, wtID)
			}
		})
	}

	hovered := row.Hovered() && !wtDisabled
	tailRevealed := hovered || row.FocusVisible()
	row.Children(func() {
		progress := float32(0)
		if *wtOpen {
			progress = 1
		}
		if !reduced {
			progress = row.AnimateTo("wt-disclosure", progress, ui.Smooth)
		} else {
			row.Jump("wt-disclosure", progress)
		}
		angle := -90 * (1 - progress)
		if rtl {
			angle = -angle
		}
		chevColor := tok.Text.Muted
		if hovered || selected {
			chevColor = tok.Text.Secondary
		}
		if wtDisabled {
			chevColor = tok.Disabled.Icon
		}
		c.Key("disclosure")
		chevBtn := ui.Box(c).Size(16, 16).Shrink(0).Center().Radius(theme.RadiusSmall).AccessHidden(true)
		if !wtDisabled {
			chevBtn.OnClick(func() {
				chevronToggled = true
				*wtOpen = !*wtOpen
			})
		}
		chevBtn.Children(func() {
			ui.Icon(c, icons.ChevronDown()).Size(12, 12).Shrink(0).Rotate(angle).TextColor(chevColor).AccessHidden(true)
		})

		branchIconColor := tok.Text.Muted
		if selected || hovered {
			branchIconColor = tok.Text.Primary
		}
		if wtDisabled {
			branchIconColor = tok.Disabled.Icon
		}
		ui.Icon(c, icons.GitBranch()).Size(13, 13).Shrink(0).TextColor(branchIconColor).AccessHidden(true)

		textColor := tok.Text.Secondary
		fontWeight := 400
		if selected {
			textColor = tok.Selection.Text
			fontWeight = 500
		} else if hovered {
			textColor = tok.Text.Primary
		}
		if wtDisabled {
			textColor = tok.Disabled.Text
		}
		ui.Text(c, wt.Branch).Grow(1).MinWidth(0).
			Font("monospace").FontSize(theme.FontCaption).FontWeight(fontWeight).
			TextColor(textColor).SingleLine().Ellipsis("…")

		// Information-conservation trailing badges ordered left-to-right from
		// rarest to most frequent: active shells -> purple workers -> right-anchored running.
		hasBadges := wt.ActiveShells > 0 || (!*wtOpen && (workers > 0 || running > 0))
		if hasBadges {
			badges := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceInline)
			if o.OnWorktreeTail != nil && tailRevealed {
				badges.Opacity(0).IgnoreInput(true)
			}
			badges.Children(func() {
				if wt.ActiveShells > 0 {
					status.SessionShellBadge(c, status.SessionShellBadgeOptions{Count: wt.ActiveShells})
				}
				if !*wtOpen {
					if workers > 0 {
						status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{
							Count: workers,
							Tone:  status.SessionWorkerActive,
						})
					}
					if running > 0 {
						ui.Row(c).MinWidth(workspaceTailSlotWidth).Shrink(0).Justify(ui.End).AlignItems(ui.Center).Children(func() {
							status.SessionRunningBadge(c, status.SessionRunningBadgeOptions{Count: running})
						})
					}
				}
			})
		}

		if o.OnWorktreeTail != nil {
			tailBox := ui.Box(c).Size(workspaceTailSlotWidth, workspaceTailSlotWidth).
				Absolute().Top(1).Bottom(1).Center()
			if rtl {
				tailBox.Left(theme.SpaceTight)
			} else {
				tailBox.Right(theme.SpaceTight)
			}
			tailBox.Children(func() {
				o.OnWorktreeTail(c, *proj, *wt, row)
			})
		}
	})
	if o.OnWorktreeRow != nil {
		o.OnWorktreeRow(c, *proj, *wt, row)
	}

	buildSessions := func() {
		sessAnimate := animate && wtWasOpen
		for si := range wt.Sessions {
			renderWorkspaceSession(c, tree, tok, black, proj, wt, wt.Sessions[si], wtDisabled, 3, workspaceSessionIndent, o, sessAnimate, reduced, shouldReveal)
		}
	}

	var group ui.Element
	if !wtDisabled {
		group = part.Group(buildSessions)
	} else if *wtOpen && len(wt.Sessions) > 0 {
		c.Key(row.ID())
		group = ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Disabled(true)
		group.Children(buildSessions)
	}
	if group.Valid() {
		group.FillWidth().MinWidth(0).Gap(theme.SpaceHairline)
		if !o.HideWorktreeGuides && len(wt.Sessions) > 0 {
			guideInk := tok.Border.Subtle
			group.Draw(func(p *ui.Painter, r ui.Rect) {
				if r.H <= 8 {
					return
				}
				x := r.X + workspaceGuideCenterX
				if rtl {
					x = r.X + r.W - workspaceGuideCenterX - 1
				}
				p.Fill(ui.Rect{X: x, Y: r.Y + 4, W: 1, H: r.H - 8}, guideInk, 0)
			})
		}
		if animate {
			group.Transition(workspaceGroupTransition)
		} else {
			group.Transition(workspaceImmediateTransition)
		}
	}
}

func renderWorkspaceSession(
	c *ui.Context,
	tree ui.TreeParts,
	tok theme.Tokens,
	black bool,
	proj *WorkspaceProject,
	wt *WorkspaceWorktree,
	sess WorkspaceSession,
	parentDisabled bool,
	level int,
	indent float32,
	o WorkspaceTreeOptions,
	rowAnimate, reduced, shouldReveal bool,
) {
	sessDisabled := parentDisabled || sess.Disabled
	selected := o.SelectedID == sess.ID && !sess.Exiting
	dotOpts := sess.Status
	dotOpts.ReservePauseSlot = true
	if reduced {
		dotOpts.ReduceMotion = true
	}
	unread := status.SessionHasUnread(dotOpts.Tone, dotOpts.Unread)

	rowLabel := sess.Title
	if !o.ShowWorktrees && wt != nil && !wt.Primary && wt.Branch != "" {
		rowLabel += " · " + i18n.Text(c, "sessionWorktreeBranch", map[string]any{"branch": wt.Branch})
	}
	if sess.ActiveWorkers > 0 {
		rowLabel += " · " + i18n.Text(c, "sessionWorkersActive", map[string]any{"count": sess.ActiveWorkers})
	}
	rowLabel += " · " + status.SessionStatusText(c, dotOpts.Tone)
	if unread {
		rowLabel += " · " + i18n.Text(c, "sessionStatusUnreadSuffix", nil)
	}

	c.Key("s:" + sess.ID)
	var row ui.Element
	if sessDisabled || sess.Exiting {
		row = ui.Row(c).Role(ui.RoleTreeItem).Shrink(0).IgnoreInput(true)
	} else {
		row = tree.Item(nil).Row
	}
	row.Level(level).Disabled(sessDisabled).Selected(selected).
		FillWidth().MinWidth(0).Height(workspaceSessionHeight).Shrink(0).
		Padding(0, theme.SpaceTight).PaddingStart(indent).
		Gap(theme.SpaceInline).AlignItems(ui.Center).Radius(theme.RadiusControl).
		Label(rowLabel)
	if sess.Exiting {
		row.IgnoreInput(true).AccessDisabled(true)
	}
	styleWorkspaceRowSurface(c, row, tok, black, selected, !sessDisabled && !sess.Exiting, indent)
	if rowAnimate {
		row.Transition(workspaceRowTransition)
	} else {
		row.Transition(workspaceImmediateTransition)
	}
	if shouldReveal && o.RevealID == sess.ID {
		row.ScrollIntoView()
	}

	if !sessDisabled && !sess.Exiting && o.OnSelectSession != nil {
		projID, sessID := proj.ID, sess.ID
		wtID := ""
		if wt != nil {
			wtID = wt.ID
		}
		row.OnClick(func() {
			o.OnSelectSession(projID, wtID, sessID)
		})
	}

	hovered := row.Hovered() && !sessDisabled && !sess.Exiting
	row.Children(func() {
		if sess.ProviderIcon != nil {
			iconColor := tok.Text.Secondary
			if selected || hovered {
				iconColor = tok.Text.Primary
			}
			if unread {
				iconColor = status.SessionUnreadColor(c.Theme())
			}
			if sessDisabled {
				iconColor = tok.Disabled.Icon
			}
			ui.Icon(c, sess.ProviderIcon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(iconColor).AccessHidden(true)
		}

		// Show compact icon-only worktree membership badge only in flattened
		// mode for sessions attached to a standalone (non-primary) worktree.
		if !o.ShowWorktrees && wt != nil && !wt.Primary && wt.Branch != "" {
			status.SessionWorktreeBadge(c, status.SessionWorktreeOptions{Branch: wt.Branch})
		}

		textColor := tok.Text.Primary
		fontWeight := 400
		if selected {
			textColor = tok.Selection.Text
			fontWeight = 500
		}
		if sessDisabled {
			textColor = tok.Disabled.Text
		}
		ui.Text(c, sess.Title).Grow(1).MinWidth(0).
			FontSize(theme.FontLabel).FontWeight(fontWeight).
			TextColor(textColor).SingleLine().Ellipsis("…")

		if sess.Runtime != "" {
			status.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: sess.Runtime})
		}
		if sess.ActiveWorkers > 0 {
			status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{
				Count: sess.ActiveWorkers,
				Tone:  status.SessionWorkerActive,
			})
		}

		ui.Box(c).Size(workspaceTailSlotWidth, workspaceTailSlotWidth).Shrink(0).Center().Children(func() {
			var dotEl ui.Element
			if dotOpts.Tone != status.SessionOffline {
				c.Key("observation")
				dotEl = status.SessionStatusDot(c, dotOpts)
			}
			if o.OnSessionTail != nil {
				c.Key("session-tail")
				active := o.OnSessionTail(c, *proj, wt, sess, row)
				if dotEl.Valid() && (active || hovered || row.FocusVisible()) {
					dotEl.Opacity(0).IgnoreInput(true)
				}
			}
		})
	})
	if o.OnSessionRow != nil {
		o.OnSessionRow(c, *proj, wt, sess, row)
	}
}

func styleWorkspaceRowSurface(c *ui.Context, row ui.Element, tok theme.Tokens, black, selected, interactive bool, indent float32) {
	radius := theme.RadiusControl
	fill := navigationRowFill(tok, selected, interactive && row.Hovered(), interactive && row.Pressed())
	row.Background(fill)
	if black {
		// Place the 2-DIP pure-black selection bar in the gutter leading the row content.
		markIndent := max(float32(0), indent-8)
		styleBlackNavigationRow(c, row, tok, radius, markIndent, interactive, selected)
	} else if row.FocusVisible() {
		paintNavigationFocus(row, tok, radius)
	}
}
