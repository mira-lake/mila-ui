package sidebar

import (
	"time"

	mygoi18n "github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type worktreeClickState struct {
	firstClickToggled bool
	toggledAt         time.Time
	suppressRelease   bool
}

// workspaceLabelTemplates resolves parameterized i18n message identities at most
// once per WorkspaceTree build so row label caches immediately reflect runtime
// i18n.Register overrides without reformatting every row on warm frames.
type workspaceLabelTemplates struct {
	locale            string
	shellCount        *mygoi18n.Message
	shellCountSet     bool
	workersActive     *mygoi18n.Message
	workersActiveSet  bool
	runningCount      *mygoi18n.Message
	runningCountSet   bool
	worktreeBranch    *mygoi18n.Message
	worktreeBranchSet bool
	withUnread        *mygoi18n.Message
	withUnreadSet     bool
	withPaused        *mygoi18n.Message
	withPausedSet     bool
}

func (t *workspaceLabelTemplates) resolve(key string, cached **mygoi18n.Message, set *bool) *mygoi18n.Message {
	if !*set {
		lang := t.locale
		if lang == "" {
			lang = "zh-Hans"
		}
		m, _, _ := i18n.Catalog.Message(lang, key)
		*cached = m
		*set = true
	}
	return *cached
}

type worktreeLabelKey struct {
	locale           string
	branch           string
	activeShells     int
	showFoldedStats  bool
	hideWorkerBadges bool
	workers          int
	running          int
	shellMsg         *mygoi18n.Message
	workersMsg       *mygoi18n.Message
	runningMsg       *mygoi18n.Message
}

type worktreeLabelCache struct {
	ready bool
	key   worktreeLabelKey
	label string
}

type sessionLabelKey struct {
	locale           string
	title            string
	branch           string
	hideWorkerBadges bool
	activeWorkers    int
	statusText       string
	unread           bool
	queuePaused      bool
	branchMsg        *mygoi18n.Message
	workersMsg       *mygoi18n.Message
	unreadMsg        *mygoi18n.Message
	pausedMsg        *mygoi18n.Message
}

type sessionLabelCache struct {
	ready bool
	key   sessionLabelKey
	label string
}

func workspaceWorktreeLabel(c *ui.Context, row ui.Element, t *workspaceLabelTemplates, branch string, activeShells int, showFoldedStats, hideWorkerBadges bool, workers, running int) string {
	key := worktreeLabelKey{
		locale:           t.locale,
		branch:           branch,
		activeShells:     activeShells,
		showFoldedStats:  showFoldedStats,
		hideWorkerBadges: hideWorkerBadges,
		workers:          workers,
		running:          running,
	}
	if activeShells > 0 {
		key.shellMsg = t.resolve("sessionShellCount", &t.shellCount, &t.shellCountSet)
	}
	if showFoldedStats {
		if !hideWorkerBadges && workers > 0 {
			key.workersMsg = t.resolve("sessionWorkersActive", &t.workersActive, &t.workersActiveSet)
		}
		if running > 0 {
			key.runningMsg = t.resolve("sessionRunningCount", &t.runningCount, &t.runningCountSet)
		}
	}
	cache := ui.Local(row, "wt-label", func() worktreeLabelCache { return worktreeLabelCache{} })
	if cache.ready && cache.key == key {
		return cache.label
	}
	label := key.branch
	if key.activeShells > 0 {
		label += " · " + i18n.Text(c, "sessionShellCount", map[string]any{"count": key.activeShells})
	}
	if key.showFoldedStats {
		if !key.hideWorkerBadges && key.workers > 0 {
			label += " · " + i18n.Text(c, "sessionWorkersActive", map[string]any{"count": key.workers})
		}
		if key.running > 0 {
			label += " · " + i18n.Text(c, "sessionRunningCount", map[string]any{"count": key.running})
		}
	}
	cache.ready = true
	cache.key = key
	cache.label = label
	return label
}

func workspaceSessionLabel(c *ui.Context, row ui.Element, t *workspaceLabelTemplates, title, branch string, hideWorkerBadges bool, activeWorkers int, tone status.SessionTone, unread, queuePaused bool) string {
	wrapUnread := unread && tone != status.SessionUnread
	key := sessionLabelKey{
		locale:           t.locale,
		title:            title,
		branch:           branch,
		hideWorkerBadges: hideWorkerBadges,
		activeWorkers:    activeWorkers,
		statusText:       status.SessionStatusText(c, tone),
		unread:           wrapUnread,
		queuePaused:      queuePaused,
	}
	if branch != "" {
		key.branchMsg = t.resolve("sessionWorktreeBranch", &t.worktreeBranch, &t.worktreeBranchSet)
	}
	if !hideWorkerBadges && activeWorkers > 0 {
		key.workersMsg = t.resolve("sessionWorkersActive", &t.workersActive, &t.workersActiveSet)
	}
	if wrapUnread {
		key.unreadMsg = t.resolve("sessionWithUnread", &t.withUnread, &t.withUnreadSet)
	}
	if queuePaused {
		key.pausedMsg = t.resolve("sessionWithQueuePaused", &t.withPaused, &t.withPausedSet)
	}
	cache := ui.Local(row, "sess-label", func() sessionLabelCache { return sessionLabelCache{} })
	if cache.ready && cache.key == key {
		return cache.label
	}
	label := key.title
	if key.branch != "" {
		label += " · " + i18n.Text(c, "sessionWorktreeBranch", map[string]any{"branch": key.branch})
	}
	if !key.hideWorkerBadges && key.activeWorkers > 0 {
		label += " · " + i18n.Text(c, "sessionWorkersActive", map[string]any{"count": key.activeWorkers})
	}
	statusText := key.statusText
	if key.unread {
		statusText = i18n.Text(c, "sessionWithUnread", map[string]any{"status": statusText})
	}
	if key.queuePaused {
		statusText = i18n.Text(c, "sessionWithQueuePaused", map[string]any{"status": statusText})
	}
	label += " · " + statusText
	cache.ready = true
	cache.key = key
	cache.label = label
	return label
}

func workspaceWorktreeContainsSelected(w *WorkspaceWorktree, selectedID string) bool {
	if selectedID == "" || w.ID == selectedID {
		return false
	}
	for i := range w.Sessions {
		if w.Sessions[i].ID == selectedID && !w.Sessions[i].Exiting {
			return true
		}
	}
	return false
}

func workspaceRowActionFocused(row ui.Element) bool {
	return row.FocusWithin() && !row.Focused()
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
	containsSelected := !selected && hasSessions && !*wtOpen && workspaceWorktreeContainsSelected(wt, o.SelectedID)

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
	wtLabel := workspaceWorktreeLabel(c, row, &spotlight.labels, wt.Branch, wt.ActiveShells, showFoldedStats, o.HideWorkerBadges, workers, running)
	row.Level(2).Disabled(wtDisabled).Selected(selected).
		FillWidth().MinWidth(0).Height(workspaceWorktreeHeight).Shrink(0).
		Padding(0, theme.SpaceTight).PaddingStart(workspaceWorktreeIndent).
		Gap(theme.SpaceMicro).AlignItems(ui.Center).Radius(tok.Radius.Control).
		Label(wtLabel)
	styleWorkspaceRowSurface(c, row, tok, black, selected, containsSelected && !wtDisabled, !wtDisabled, workspaceWorktreeIndent)
	if rowAnimate {
		row.Transition(workspaceRowTransition)
	} else {
		row.Transition(workspaceImmediateTransition)
	}
	if shouldReveal && o.RevealID == wt.ID {
		row.ScrollIntoView()
	}

	// Single click on the worktree row toggles disclosure (matching project headers);
	// double click opens the worktree workspace, undoes click #1's fold only if
	// click #1 actually toggled disclosure, and suppresses click #2's trailing
	// release so coalesced delivery and canceled presses never invert fold state.
	if !wtDisabled {
		projID, wtID := proj.ID, wt.ID
		st := ui.Local(row, "wt-dbl-guard", func() worktreeClickState { return worktreeClickState{} })
		clicked := row.Clicked()
		dblClicked := row.DoubleClicked()
		btn, held := row.PressedButton()
		primaryHeld := held && btn == 0
		if dblClicked {
			if hasSessions && st.firstClickToggled && c.Now().Sub(st.toggledAt) <= overlay.HoldConfirmDuration {
				*wtOpen = !*wtOpen
			}
			st.firstClickToggled = false
			st.suppressRelease = !clicked && primaryHeld
			if o.OnSelectWorktree != nil {
				o.OnSelectWorktree(projID, wtID)
			}
		} else if clicked {
			if st.suppressRelease {
				st.suppressRelease = false
			} else if hasSessions {
				*wtOpen = !*wtOpen
				st.firstClickToggled = true
				st.toggledAt = c.Now()
			}
		} else if !primaryHeld && !row.Hovered() {
			st.firstClickToggled = false
		}
		if !primaryHeld {
			st.suppressRelease = false
		}
	}

	hovered := row.Hovered() && !wtDisabled
	tailRevealed := hovered || row.FocusVisible() || workspaceRowActionFocused(row)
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
			if hovered || selected || containsSelected {
				chevColor = tok.Text.Secondary
			}
			if wtDisabled {
				chevColor = tok.Disabled.Icon
			}
			ui.Box(c).Size(12, 12).Shrink(0).Center().AccessHidden(true).Children(func() {
				ui.Icon(c, icons.ChevronDown()).Size(12, 12).Shrink(0).Rotate(angle).TextColor(chevColor).AccessHidden(true)
			})
		} else {
			// Empty worktree retains its 12-DIP leading gutter so branch glyphs stay aligned.
			ui.Box(c).Size(12, 12).Shrink(0).AccessHidden(true)
		}

		ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
			branchIconColor := tok.Text.Muted
			if selected || containsSelected || hovered || wtHero {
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
			} else if containsSelected || wtHero {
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
				Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).FontWeight(fontWeight).
				TextColor(textColor).SingleLine().Ellipsis("…")
		})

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
	if dotOpts.Semantics == status.SessionDotFull && o.StatusDotSemantics != status.SessionDotFull {
		dotOpts.Semantics = o.StatusDotSemantics
	}
	if dotOpts.Saturation == status.SessionDotStandard && o.StatusDotSaturation != status.SessionDotStandard {
		dotOpts.Saturation = o.StatusDotSaturation
	}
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

	branchForLabel := ""
	if !o.ShowWorktrees && wt != nil && !wt.Primary && wt.Branch != "" {
		branchForLabel = wt.Branch
	}

	c.Key("s:" + sess.ID)
	var row ui.Element
	if sessDisabled || sess.Exiting {
		row = ui.Row(c).Role(ui.RoleTreeItem).Shrink(0).IgnoreInput(true)
	} else {
		row = tree.Item(nil).Row
	}
	rowLabel := workspaceSessionLabel(c, row, &spotlight.labels, sess.Title, branchForLabel, o.HideWorkerBadges, sess.ActiveWorkers, dotOpts.Tone, unread, dotOpts.QueuePaused)
	row.Level(level).Disabled(sessDisabled).Selected(selected).
		FillWidth().MinWidth(0).Height(workspaceSessionHeight).Shrink(0).
		Padding(0, theme.SpaceTight).PaddingStart(indent).
		Gap(theme.SpaceInline).AlignItems(ui.Center).Radius(tok.Radius.Control).
		Label(rowLabel)
	if sess.Exiting {
		row.IgnoreInput(true).AccessDisabled(true)
	}
	styleWorkspaceRowSurface(c, row, tok, black, selected, false, !sessDisabled && !sess.Exiting, indent)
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
				iconColor = status.SessionUnreadInk(c.Theme(), dotOpts.Saturation)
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
			FontSize(tok.Typography.Label).FontWeight(fontWeight).
			TextColor(textColor).SingleLine().Ellipsis("…")

		// Strict 3-slot trailing alignment (left-to-right: Slot 3 runtime tag ->
		// Slot 2 purple worker badge -> Slot 1 fixed 28-DIP status/archive/keycap).
		// Runtime tags are completely independent of keyboard shortcuts and never
		// replace purple worker badges: when worker badges are enabled and slot 3
		// is shown, slot 2 reserves a fixed 28-DIP width for 0.0 DIP jitter.
		// During either spotlight shortcut, competing pill badges desaturate to
		// monochrome gray and dim without shifting layout.
		actionFocused := workspaceRowActionFocused(row)
		showRuntime := sess.Runtime != "" && (o.RuntimeTagMode == RuntimeTagAlways ||
			(o.RuntimeTagMode == RuntimeTagHover && (hovered || row.FocusVisible() || actionFocused)))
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
						Max:           workspaceBadgeCountMax,
						TintIntensity: spotlight.badgeTint,
						Monochrome:    pillMono,
					})
					if wb.Valid() {
						wb.MinWidth(workspaceWorkerSlotWidth)
						if jumpMode {
							wb.Opacity(workspaceJumpDimOpacity)
						}
					}
				}
			})
		}

		showJumpCap := jumpMode && jumpSlot > 0
		ui.Box(c).Size(workspaceTailSlotWidth, workspaceTailSlotWidth).Shrink(0).Children(func() {
			c.Key("observation")
			dotLayer := ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Center()
			dotLayer.Children(func() {
				status.SessionStatusDot(c, dotOpts)
			})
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
			tailReplacesDot := o.OnSessionTail != nil && (hovered || row.FocusVisible() || actionFocused)
			if dotLayer.Valid() && (tailActive || tailReplacesDot || showJumpCap) {
				dotLayer.Opacity(0).IgnoreInput(true)
			}
		})
	})
	if o.OnSessionRow != nil {
		o.OnSessionRow(c, *proj, wt, sess, row)
	}
}

func styleWorkspaceRowSurface(c *ui.Context, row ui.Element, tok theme.Tokens, black, selected, containedSelected, interactive bool, indent float32) {
	radius := tok.Radius.Control
	hovered := interactive && row.Hovered()
	pressed := interactive && row.Pressed()
	fill := navigationRowFill(tok, selected, hovered, pressed)
	if !selected && containedSelected && !black {
		switch {
		case pressed:
			fill = tok.Selection.SurfacePressed.Mix(tok.Surface.Base, 0.20)
		case hovered:
			fill = tok.Selection.SurfaceHover.Mix(tok.Surface.Base, 0.28)
		default:
			fill = tok.Selection.Surface.Mix(tok.Surface.Base, 0.50)
		}
	}
	row.Background(fill)
	markIndent := max(float32(0), indent-8)
	if black {
		// Place the 2-DIP pure-black selection bar in the gutter leading the row content.
		styleBlackNavigationRow(c, row, tok, radius, markIndent, interactive, selected)
		if !selected && containedSelected {
			rtl := c.Direction() == ui.RightToLeft
			row.Draw(func(p *ui.Painter, r ui.Rect) {
				x := r.X + 3 + markIndent
				if rtl {
					x = r.X + r.W - 5 - markIndent
				}
				p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-10)/2, W: 2, H: 10}, tok.Selection.Border, 0)
			})
		}
		return
	}
	if !selected && containedSelected {
		rtl := c.Direction() == ui.RightToLeft
		markInk := tok.Selection.Mark.Mix(tok.Surface.Base, 0.22)
		row.Draw(func(p *ui.Painter, r ui.Rect) {
			x := r.X
			if rtl {
				x = r.X + r.W - 2
			}
			p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-14)/2, W: 2, H: 14}, markInk, 1)
		})
	}
	if row.FocusVisible() {
		paintNavigationFocus(row, tok, radius)
	}
}
