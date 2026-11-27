package sidebar

import (
	"time"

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

// RuntimeTagMode controls when persistent session rows in a [WorkspaceTree]
// display their runtime kind badge (such as "Agent" or "CLI"). The zero value
// is [RuntimeTagHover], keeping resting rows calm and wide while revealing the
// runtime kind on pointer hover or keyboard focus.
type RuntimeTagMode uint8

const (
	// RuntimeTagHover reveals the runtime tag only when its row is hovered or focused.
	RuntimeTagHover RuntimeTagMode = iota
	// RuntimeTagAlways displays the runtime tag continuously on every session row.
	RuntimeTagAlways
	// RuntimeTagHidden omits the runtime tag completely.
	RuntimeTagHidden
)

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
	// RuntimeTagMode selects when session rows show their runtime tag.
	// Zero value is [RuntimeTagHover] (reveal on hover/focus).
	RuntimeTagMode RuntimeTagMode
	// HideWorkerBadges suppresses the purple active background worker count
	// badge on session and worktree rows (zero value shows badges). When true,
	// slot 2 collapses to zero footprint so runtime tags sit flush beside the
	// trailing status/archive slot.
	HideWorkerBadges bool
	// BadgeTintIntensity scales color saturation of pill badges ([• N],
	// [Agent]/[CLI], [● N]) between neutral monochrome and full accent in
	// (0, 1]. Zero uses [DefaultWorkspaceBadgeTint] (0.60). Semantic status
	// dots are unaffected.
	BadgeTintIntensity float32
	// MonochromeBadges renders pill badges in 0% neutral monochrome regardless
	// of BadgeTintIntensity. Semantic status dots keep full semantic color.
	MonochromeBadges bool
	// Jump configures the hold-modifier 1..9 session jump spotlight (default
	// ui.Alt). Pressing Modifier+1..9 jumps immediately; holding Modifier dims
	// competing badges to quiet monochrome gray while showing right-edge 1..9
	// keycaps.
	Jump WorkspaceJumpOptions
	// WorktreePeek configures the hold-modifier worktree summary perspective
	// spotlight (default ui.Alt|ui.Shift). Holding Modifier highlights every
	// worktree with its folded [>_ N][• N][● N] summary while dimming child
	// sessions into a quiet desaturated backdrop.
	WorktreePeek WorkspaceWorktreePeekOptions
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

	// OnSelectWorktree runs when the user double-clicks a worktree row (or when
	// caller-injected tail/menu actions open the worktree workspace). Single
	// clicking a non-empty worktree row toggles its disclosure directly.
	OnSelectWorktree func(projectID, worktreeID string)
	OnSelectSession  func(projectID, worktreeID, sessionID string)

	// OnProjectTail builds an optional quiet right-edge action revealed on
	// project row hover or keyboard focus (for example "+ New session").
	OnProjectTail func(c *ui.Context, project WorkspaceProject, row ui.Element)
	// OnWorktreeTail builds optional quiet right-edge actions revealed on
	// worktree row hover or keyboard focus (for example "[Open workspace] [+]"),
	// laid out in a right-aligned row so the rightmost primary action aligns
	// vertically with project and session rows.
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
	workspaceProjectHeight   float32 = 30
	workspaceWorktreeHeight  float32 = 30
	workspaceSessionHeight   float32 = 34
	workspaceTailSlotWidth   float32 = 28
	workspaceWorkerSlotWidth float32 = 34
	workspaceWorktreeIndent  float32 = 10
	workspaceSessionIndent   float32 = 28
	workspaceFlatIndent      float32 = 12
	workspaceGuideCenterX    float32 = 18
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
	holdMode      workspaceSpotlightMode
	holdSince     time.Time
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
	treeDisabled := o.Disabled || root.IsDisabled()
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
			spotlight := resolveWorkspaceSpotlight(c, motion, o, treeDisabled)
			clear(motion.nextOpen)

			tree.Root.Label(o.Label).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).Children(func() {
				for pi := range projects {
					proj := &projects[pi]
					projDisabled := treeDisabled || proj.Disabled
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
					if spotlight.mode == workspaceSpotlightWorktree {
						row.Opacity(workspaceWorktreeDimProject)
					}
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
							tailBox := ui.Box(c).Size(workspaceTailSlotWidth, workspaceTailSlotWidth).
								Absolute().Top(1).Bottom(1).Center()
							if rtl {
								tailBox.Left(theme.SpaceTight)
							} else {
								tailBox.Right(theme.SpaceTight)
							}
							tailBox.Children(func() {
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
								renderWorkspaceWorktree(c, tree, motion, &spotlight, tok, black, rtl, proj, wt, projDisabled, o, animate, childAnimate, reduced, shouldReveal)
							}
							return
						}
						// Direct 2-level sessions: when ShowWorktrees is enabled, non-Git
						// projects align sessions to the exact same vertical axis as Git
						// worktree child sessions; when flattened, all projects share flat indent.
						sessIndent := workspaceFlatIndent
						if o.ShowWorktrees {
							sessIndent = workspaceSessionIndent
						}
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
							renderWorkspaceSession(c, tree, &spotlight, tok, black, proj, entry.worktree, entry.session, projDisabled, 2, sessIndent, o, childAnimate, reduced, shouldReveal)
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

			bindWorkspaceJumpShortcuts(c, &spotlight, o, treeDisabled)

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
	spotlight *workspaceSpotlightFrame,
	tok theme.Tokens,
	black, rtl bool,
	proj *WorkspaceProject,
	wt *WorkspaceWorktree,
	parentDisabled bool,
	o WorkspaceTreeOptions,
	animate, rowAnimate, reduced, shouldReveal bool,
) {
	wtDisabled := parentDisabled || wt.Disabled
	hasSessions := len(wt.Sessions) > 0
	wtOpen := workspaceWorktreeOpen(wt)
	wtKey := "w:" + wt.ID
	wtWasOpen := motion.initialized && motion.openGroups[wtKey]
	if hasSessions && *wtOpen {
		motion.nextOpen[wtKey] = true
	}
	running, workers := workspaceWorktreeSummary(wt)
	wtHero := spotlight.mode == workspaceSpotlightWorktree
	wtDimmed := spotlight.mode == workspaceSpotlightJump
	showFoldedStats := hasSessions && (!*wtOpen || wtHero)
	selected := o.SelectedID == wt.ID
	wtLabel := wt.Branch
	if wt.ActiveShells > 0 {
		wtLabel += " · " + i18n.Text(c, "sessionShellCount", map[string]any{"count": wt.ActiveShells})
	}
	if showFoldedStats {
		if !o.HideWorkerBadges && workers > 0 {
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
		row = ui.Row(c).Role(ui.RoleTreeItem).Shrink(0).IgnoreInput(true).Expanded(hasSessions && *wtOpen)
	} else if hasSessions {
		part = tree.Item(wtOpen)
		row = part.Row
	} else {
		part = tree.Item(nil)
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

	// Single click on the worktree row toggles disclosure (matching project headers);
	// double click opens the worktree workspace and restores the fold state from
	// click #1 so double-clicking never leaves a worktree unintentionally folded.
	if !wtDisabled {
		projID, wtID := proj.ID, wt.ID
		if row.DoubleClicked() {
			if hasSessions {
				*wtOpen = !*wtOpen
			}
			if o.OnSelectWorktree != nil {
				o.OnSelectWorktree(projID, wtID)
			}
		} else if hasSessions && row.Clicked() {
			*wtOpen = !*wtOpen
		}
	}

	hovered := row.Hovered() && !wtDisabled
	tailRevealed := hovered || row.FocusVisible() || row.FocusWithin()
	row.Children(func() {
		if hasSessions {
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
			ui.Box(c).Size(16, 16).Shrink(0).Center().AccessHidden(true).Children(func() {
				ui.Icon(c, icons.ChevronDown()).Size(12, 12).Shrink(0).Rotate(angle).TextColor(chevColor).AccessHidden(true)
			})
		} else {
			// Empty worktree retains its 16-DIP leading gutter so branch glyphs stay aligned.
			ui.Box(c).Size(16, 16).Shrink(0).AccessHidden(true)
		}

		branchIconColor := tok.Text.Muted
		if selected || hovered || wtHero {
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
		} else if wtHero {
			textColor = tok.Text.Primary
			fontWeight = 500
		} else if hovered {
			textColor = tok.Text.Primary
		} else if wtDimmed {
			textColor = tok.Text.Muted
		}
		if wtDisabled {
			textColor = tok.Disabled.Text
		}
		ui.Text(c, wt.Branch).Grow(1).MinWidth(0).
			Font("monospace").FontSize(theme.FontCaption).FontWeight(fontWeight).
			TextColor(textColor).SingleLine().Ellipsis("…")

		// Information-conservation trailing badges ordered left-to-right from
		// rarest to most frequent: active shells -> purple workers -> right-anchored running.
		// During the worktree perspective spotlight, expanded worktrees surface
		// their exact folded summary; during 1..9 jump spotlight, badges dim to
		// quiet monochrome gray without layout shift.
		renderWorkspaceRollupBadges(
			c, wt.ActiveShells, workers, running,
			showFoldedStats, o.HideWorkerBadges,
			spotlight.badgeTint, spotlight.badgeMono, wtDimmed,
			o.OnWorktreeTail != nil && tailRevealed && !wtHero,
		)

		if o.OnWorktreeTail != nil {
			tailRow := ui.Row(c).Height(workspaceTailSlotWidth).Shrink(0).
				Absolute().Top(1).Bottom(1).AlignItems(ui.Center).Gap(theme.SpaceHairline)
			if rtl {
				tailRow.Left(theme.SpaceTight)
			} else {
				tailRow.Right(theme.SpaceTight)
			}
			tailRow.Children(func() {
				o.OnWorktreeTail(c, *proj, *wt, row)
			})
		}
	})
	if o.OnWorktreeRow != nil {
		o.OnWorktreeRow(c, *proj, *wt, row)
	}

	if !hasSessions {
		return
	}

	buildSessions := func() {
		sessAnimate := animate && wtWasOpen
		for si := range wt.Sessions {
			renderWorkspaceSession(c, tree, spotlight, tok, black, proj, wt, wt.Sessions[si], wtDisabled, 3, workspaceSessionIndent, o, sessAnimate, reduced, shouldReveal)
		}
	}

	var group ui.Element
	if !wtDisabled {
		group = part.Group(buildSessions)
	} else if *wtOpen {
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
	spotlight *workspaceSpotlightFrame,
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
	jumpMode := spotlight.mode == workspaceSpotlightJump
	wtMode := spotlight.mode == workspaceSpotlightWorktree
	dotOpts := sess.Status
	dotOpts.ReservePauseSlot = true
	if reduced {
		dotOpts.ReduceMotion = true
	}
	unread := status.SessionHasUnread(dotOpts.Tone, dotOpts.Unread)

	wtID := ""
	if wt != nil {
		wtID = wt.ID
	}
	jumpSlot := 0
	if !sessDisabled && !sess.Exiting {
		jumpSlot = spotlight.nextJumpSlot(proj.ID, wtID, sess.ID)
	}

	rowLabel := sess.Title
	if !o.ShowWorktrees && wt != nil && !wt.Primary && wt.Branch != "" {
		rowLabel += " · " + i18n.Text(c, "sessionWorktreeBranch", map[string]any{"branch": wt.Branch})
	}
	if !o.HideWorkerBadges && sess.ActiveWorkers > 0 {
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
	if wtMode {
		row.Opacity(workspaceWorktreeDimSession)
	}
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
			if wtMode {
				iconColor = tok.Text.Muted
			}
			if sessDisabled {
				iconColor = tok.Disabled.Icon
			}
			ui.Icon(c, sess.ProviderIcon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(iconColor).AccessHidden(true)
		}

		// Show compact icon-only worktree membership badge only in flattened
		// mode for sessions attached to a standalone (non-primary) worktree.
		if !o.ShowWorktrees && wt != nil && !wt.Primary && wt.Branch != "" {
			wtBadge := status.SessionWorktreeBadge(c, status.SessionWorktreeOptions{Branch: wt.Branch})
			if jumpMode && wtBadge.Valid() {
				wtBadge.Opacity(workspaceJumpDimOpacity)
			}
		}

		textColor := tok.Text.Primary
		fontWeight := 400
		if selected {
			textColor = tok.Selection.Text
			fontWeight = 500
		}
		if wtMode {
			textColor = tok.Text.Secondary
		}
		if sessDisabled {
			textColor = tok.Disabled.Text
		}
		ui.Text(c, sess.Title).Grow(1).MinWidth(0).
			FontSize(theme.FontLabel).FontWeight(fontWeight).
			TextColor(textColor).SingleLine().Ellipsis("…")

		// Strict 3-slot trailing alignment (left-to-right: Slot 3 runtime tag ->
		// Slot 2 purple worker badge -> Slot 1 fixed 28-DIP status/archive/keycap).
		// Runtime tags are completely independent of keyboard shortcuts and never
		// replace purple worker badges: when worker badges are enabled and slot 3
		// is shown, slot 2 reserves a fixed 34-DIP width for 0.0 DIP jitter.
		// During either spotlight shortcut, competing pill badges desaturate to
		// monochrome gray and dim without shifting layout.
		showRuntime := sess.Runtime != "" && (o.RuntimeTagMode == RuntimeTagAlways ||
			(o.RuntimeTagMode == RuntimeTagHover && (hovered || row.FocusVisible() || row.FocusWithin())))
		showWorker := !o.HideWorkerBadges && sess.ActiveWorkers > 0
		reserveWorkerSlot := !o.HideWorkerBadges && (showWorker || showRuntime)
		pillMono := spotlight.badgeMono || jumpMode || wtMode

		if showRuntime {
			c.Key("runtime-tag")
			tag := status.SessionRuntimeTag(c, status.SessionRuntimeOptions{
				Kind:          sess.Runtime,
				TintIntensity: spotlight.badgeTint,
				Monochrome:    pillMono,
			})
			if tag.Valid() {
				if jumpMode {
					tag.Opacity(workspaceJumpDimOpacity)
				} else if !reduced && o.RuntimeTagMode == RuntimeTagHover {
					tag.Transition(ui.ElementTransition{
						Duration:     overlay.ActionRevealDuration,
						ExitDuration: -1,
						Ease:         ui.EaseOut,
						Enter:        &ui.Motion{Opacity: 0},
					})
				}
			}
		}
		if reserveWorkerSlot {
			ui.Row(c).MinWidth(workspaceWorkerSlotWidth).Shrink(0).Justify(ui.End).AlignItems(ui.Center).Children(func() {
				if showWorker {
					wb := status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{
						Count:         sess.ActiveWorkers,
						Tone:          status.SessionWorkerActive,
						TintIntensity: spotlight.badgeTint,
						Monochrome:    pillMono,
					})
					if jumpMode && wb.Valid() {
						wb.Opacity(workspaceJumpDimOpacity)
					}
				}
			})
		}

		showJumpCap := jumpMode && jumpSlot > 0
		ui.Box(c).Size(workspaceTailSlotWidth, workspaceTailSlotWidth).Shrink(0).Children(func() {
			var dotLayer ui.Element
			if dotOpts.Tone != status.SessionOffline {
				c.Key("observation")
				dotLayer = ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Center()
				dotLayer.Children(func() {
					status.SessionStatusDot(c, dotOpts)
				})
			}
			tailActive := false
			if o.OnSessionTail != nil {
				c.Key("session-tail")
				tailBox := ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Center()
				tailBox.Children(func() {
					tailActive = o.OnSessionTail(c, *proj, wt, sess, row)
				})
				if showJumpCap && !tailActive {
					tailBox.Opacity(0).IgnoreInput(true)
				}
			}
			// While an active archive undo window is running, keep it visible;
			// otherwise modifier peek renders the restrained 1..9 keycap in place.
			if showJumpCap && !tailActive {
				c.Key("jump-keycap")
				capLayer := ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Center()
				capLayer.Children(func() {
					capEl := renderWorkspaceJumpKeycap(c, jumpSlot)
					if capEl.Valid() && !reduced {
						capEl.Transition(ui.ElementTransition{
							Duration:     overlay.ActionRevealDuration,
							ExitDuration: -1,
							Ease:         ui.EaseOut,
							Enter:        &ui.Motion{Opacity: 0},
						})
					}
				})
			}
			if dotLayer.Valid() && (tailActive || hovered || row.FocusVisible() || showJumpCap) {
				dotLayer.Opacity(0).IgnoreInput(true)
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
