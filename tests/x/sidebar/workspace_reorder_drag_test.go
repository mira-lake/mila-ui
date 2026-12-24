package sidebar_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestWorkspaceTreeTactileLiftNeighborShiftAndGroupTranslation(t *testing.T) {
	projects := reorderSampleProjects()
	tt := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
			Label:             prop.Str("Workspace"),
			ShowWorktrees:     true,
			OnReorderProject:  func(string, int) {},
			OnReorderWorktree: func(string, string, int) {},
			OnReorderSession:  func(string, string, string, int) {},
		}).Style(s.Width(280)).Style(s.Height(720))
	}, testkit.WithoutTheme(), testkit.WithSize(320, 760), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	// 1. Session drag: dragged row translates, crossed siblings shift up, non-siblings stay fixed.
	s1Rest := treeItemBoundsByPrefix(t, tt, "Alpha One")
	s2Rest := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	s3Rest := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	f1Rest := treeItemBoundsByPrefix(t, tt, "Feat One")
	betaRest := treeItemBoundsByPrefix(t, tt, "Beta")
	n1Rest := treeItemBoundsByPrefix(t, tt, "Note One")

	tt.Press(ui.Point{X: s1Rest.X + 40, Y: s1Rest.Y + s1Rest.H/2}, 0)
	tt.MoveTo(ui.Point{X: s1Rest.X + 40, Y: s3Rest.Y + s3Rest.H/2})
	tt.Frame()

	s1Drag := treeItemBoundsByPrefix(t, tt, "Alpha One")
	s2Drag := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	s3Drag := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	f1Drag := treeItemBoundsByPrefix(t, tt, "Feat One")
	betaDrag := treeItemBoundsByPrefix(t, tt, "Beta")
	n1Drag := treeItemBoundsByPrefix(t, tt, "Note One")

	if absFloat32(s1Drag.Y-s3Rest.Y) > 1.5 {
		t.Fatalf("dragged session Y=%.1f, want near %.1f", s1Drag.Y, s3Rest.Y)
	}
	if absFloat32(s2Drag.Y-s1Rest.Y) > 1.5 || absFloat32(s3Drag.Y-s2Rest.Y) > 1.5 {
		t.Fatalf("crossed sibling sessions Y=(%.1f, %.1f), want (%.1f, %.1f)", s2Drag.Y, s3Drag.Y, s1Rest.Y, s2Rest.Y)
	}
	if absFloat32(f1Drag.Y-f1Rest.Y) > 0.5 || absFloat32(betaDrag.Y-betaRest.Y) > 0.5 || absFloat32(n1Drag.Y-n1Rest.Y) > 0.5 {
		t.Fatalf("non-sibling rows shifted during session drag: feat=%.1f(want %.1f) beta=%.1f(want %.1f) note=%.1f(want %.1f)",
			f1Drag.Y, f1Rest.Y, betaDrag.Y, betaRest.Y, n1Drag.Y, n1Rest.Y)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: s1Rest.X + 40, Y: s3Rest.Y + s3Rest.H/2})
	tt.Frame()

	// 2. Worktree drag: entire worktree block (header + child sessions) translates together and clamps within project.
	wtMainRest := treeItemBoundsByPrefix(t, tt, "main")
	wtFeatRest := treeItemBoundsByPrefix(t, tt, "feat/drag")
	f2Rest := treeItemBoundsByPrefix(t, tt, "Feat Two")
	betaOneRest := treeItemBoundsByPrefix(t, tt, "Beta One")

	tt.Press(ui.Point{X: wtMainRest.X + 40, Y: wtMainRest.Y + wtMainRest.H/2}, 0)
	tt.MoveTo(ui.Point{X: wtMainRest.X + 40, Y: betaRest.Y + betaRest.H/2})
	tt.Frame()

	wtMainDrag := treeItemBoundsByPrefix(t, tt, "main")
	s1WithWT := treeItemBoundsByPrefix(t, tt, "Alpha One")
	s3WithWT := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	wtFeatDrag := treeItemBoundsByPrefix(t, tt, "feat/drag")
	f1WithWT := treeItemBoundsByPrefix(t, tt, "Feat One")
	betaWithWT := treeItemBoundsByPrefix(t, tt, "Beta")
	betaOneWithWT := treeItemBoundsByPrefix(t, tt, "Beta One")

	wtDelta := wtMainDrag.Y - wtMainRest.Y
	if wtDelta < 80 {
		t.Fatalf("expected worktree block to translate downward, delta=%.1f", wtDelta)
	}
	if absFloat32((s1WithWT.Y-s1Rest.Y)-wtDelta) > 1.0 || absFloat32((s3WithWT.Y-s3Rest.Y)-wtDelta) > 1.0 {
		t.Fatalf("worktree children did not translate with header: headerDelta=%.1f s1Delta=%.1f s3Delta=%.1f",
			wtDelta, s1WithWT.Y-s1Rest.Y, s3WithWT.Y-s3Rest.Y)
	}
	// Clamped to parent project span (+4 DIP rubber overshoot max).
	if s3WithWT.Y+s3WithWT.H > f2Rest.Y+f2Rest.H+6 {
		t.Fatalf("dragged worktree bottom %.1f escaped parent project bottom %.1f", s3WithWT.Y+s3WithWT.H, f2Rest.Y+f2Rest.H)
	}
	if absFloat32(wtFeatDrag.Y-wtMainRest.Y) > 1.5 {
		t.Fatalf("displaced sibling worktree Y=%.1f, want %.1f", wtFeatDrag.Y, wtMainRest.Y)
	}
	featDelta := wtFeatDrag.Y - wtFeatRest.Y
	if absFloat32((f1WithWT.Y-f1Rest.Y)-featDelta) > 1.0 {
		t.Fatalf("displaced sibling worktree child did not move with header: wtDelta=%.1f childDelta=%.1f", featDelta, f1WithWT.Y-f1Rest.Y)
	}
	if absFloat32(betaWithWT.Y-betaRest.Y) > 0.5 || absFloat32(betaOneWithWT.Y-betaOneRest.Y) > 0.5 {
		t.Fatalf("other project moved during worktree drag: beta=%.1f(want %.1f) betaOne=%.1f(want %.1f)",
			betaWithWT.Y, betaRest.Y, betaOneWithWT.Y, betaOneRest.Y)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: wtMainRest.X + 40, Y: betaRest.Y + betaRest.H/2})
	tt.Frame()

	// 3. Project drag: entire variable-height project block translates together and displaces Beta & Notes.
	alphaRest := treeItemBoundsByPrefix(t, tt, "Alpha")
	notesRest := treeItemBoundsByPrefix(t, tt, "Notes")

	tt.Press(ui.Point{X: alphaRest.X + 40, Y: alphaRest.Y + alphaRest.H/2}, 0)
	tt.MoveTo(ui.Point{X: alphaRest.X + 40, Y: notesRest.Y + notesRest.H - 4})
	tt.Frame()

	alphaDrag := treeItemBoundsByPrefix(t, tt, "Alpha")
	wtMainWithProj := treeItemBoundsByPrefix(t, tt, "main")
	s1WithProj := treeItemBoundsByPrefix(t, tt, "Alpha One")
	betaWithProj := treeItemBoundsByPrefix(t, tt, "Beta")
	betaOneWithProj := treeItemBoundsByPrefix(t, tt, "Beta One")
	notesWithProj := treeItemBoundsByPrefix(t, tt, "Notes")

	projDelta := alphaDrag.Y - alphaRest.Y
	if projDelta < 200 {
		t.Fatalf("expected expanded project block to translate downward, delta=%.1f", projDelta)
	}
	if absFloat32((wtMainWithProj.Y-wtMainRest.Y)-projDelta) > 1.0 || absFloat32((s1WithProj.Y-s1Rest.Y)-projDelta) > 1.0 {
		t.Fatalf("project descendants did not translate with project header: projDelta=%.1f wtDelta=%.1f s1Delta=%.1f",
			projDelta, wtMainWithProj.Y-wtMainRest.Y, s1WithProj.Y-s1Rest.Y)
	}
	if absFloat32(betaWithProj.Y-alphaRest.Y) > 1.5 {
		t.Fatalf("Beta did not displace to top slot during Alpha drag: got %.1f, want %.1f", betaWithProj.Y, alphaRest.Y)
	}
	betaShift := betaWithProj.Y - betaRest.Y
	if absFloat32((betaOneWithProj.Y-betaOneRest.Y)-betaShift) > 1.0 {
		t.Fatalf("Beta child did not displace with Beta header: betaShift=%.1f childShift=%.1f", betaShift, betaOneWithProj.Y-betaOneRest.Y)
	}
	if notesWithProj.Y >= notesRest.Y-100 {
		t.Fatalf("Notes did not displace upward during Alpha drag: got %.1f, rest %.1f", notesWithProj.Y, notesRest.Y)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: alphaRest.X + 40, Y: notesRest.Y + notesRest.H - 4})
	tt.Frame()
}

func TestWorkspaceTreeSpringSettleDropGlowDeclineAndPreLift(t *testing.T) {
	projects := reorderSampleProjects()
	acceptMove := true
	disabled := false
	mounted := true
	var selected []string
	var reorderEvents []string
	var capturedTok theme.Tokens

	var data hostChanges
	tt := testkit.New(t, func() {
		// A wider focus ring distinguishes it from the two-pixel drop glow
		// even when both have the same accent color.
		native := *theme.Theme(true)
		native.FocusRingWidth = 4
		capturedTok = theme.TokensFor(&native)
		theme.AdoptTokens(ui.NewSignal(&capturedTok))
		ui.DynamicOn(func() bool { data.track(); return mounted }, func(mounted bool) {
			if !mounted {
				ui.Box().Style(s.Width(280), s.Height(520))
				return
			}
			sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
				data.track()
				return projects
			}, sidebar.WorkspaceTreeOptions{
				Label:           prop.Str("Animated Workspace"),
				ShowWorktrees:   true,
				AnimateChanges:  true,
				OnSelectSession: func(_, _, sessID string) { defer data.refresh(); selected = append(selected, sessID) },
				OnReorderProject: func(projID string, to int) {
					reorderEvents = append(reorderEvents, fmt.Sprintf("P:%s->%d", projID, to))
					if !acceptMove {
						return
					}
					for i := range projects {
						if projects[i].ID == projID {
							projects = moveSliceAt(projects, i, to)
							return
						}
					}
				},
				OnReorderWorktree: func(projID, wtID string, to int) {
					reorderEvents = append(reorderEvents, fmt.Sprintf("W:%s->%d", wtID, to))
					if !acceptMove {
						return
					}
					for pi := range projects {
						if projects[pi].ID != projID {
							continue
						}
						for wi := range projects[pi].Worktrees {
							if projects[pi].Worktrees[wi].ID == wtID {
								projects[pi].Worktrees = moveSliceAt(projects[pi].Worktrees, wi, to)
								return
							}
						}
					}
				},
				OnReorderSession: func(projID, wtID, sessID string, to int) {
					reorderEvents = append(reorderEvents, fmt.Sprintf("%s->%d", sessID, to))
					if !acceptMove {
						return
					}
					for pi := range projects {
						if projects[pi].ID != projID {
							continue
						}
						for wi := range projects[pi].Worktrees {
							if projects[pi].Worktrees[wi].ID != wtID {
								continue
							}
							for si := range projects[pi].Worktrees[wi].Sessions {
								if projects[pi].Worktrees[wi].Sessions[si].ID == sessID {
									projects[pi].Worktrees[wi].Sessions = moveSliceAt(projects[pi].Worktrees[wi].Sessions, si, to)
									return
								}
							}
						}
					}
				},
			}).Disabled(func() bool { data.track(); return disabled }).Style(s.Width(280)).Style(s.Height(520))
		})
	}, testkit.WithoutTheme(), testkit.WithSize(320, 560)).Tester
	tt.Frame()

	// 1. Pre-lift brief hold: immediate press stays non-grabbing, holding >= 120ms elevates to grabbing,
	//    and releasing without dragging still performs a normal click with 0 reorders.
	s1Rest := treeItemBoundsByPrefix(t, tt, "Alpha One")
	tt.Press(ui.Point{X: s1Rest.X + 40, Y: s1Rest.Y + s1Rest.H/2}, 0)
	if tt.Cursor() == s.CursorGrabbing {
		t.Fatal("immediate press without movement must not jump to grabbing cursor before brief hold")
	}
	tt.Advance(140 * time.Millisecond)
	if tt.Cursor() != s.CursorGrabbing {
		t.Fatalf("expected pre-lift grabbing cursor after brief hold, got %v", tt.Cursor())
	}
	tt.Release(ui.Point{X: s1Rest.X + 40, Y: s1Rest.Y + s1Rest.H/2})
	tt.Frame()
	if len(selected) != 1 || selected[0] != "s-a1" || len(reorderEvents) != 0 {
		t.Fatalf("pre-lift click release: selected=%v reorders=%v, want [s-a1] / []", selected, reorderEvents)
	}

	// 2. Smooth spring neighbor displacement + residual settle on accepted drop.
	s2Rest := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	s3Rest := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	tt.Press(ui.Point{X: s1Rest.X + 40, Y: s1Rest.Y + s1Rest.H/2}, 0)
	tt.MoveTo(ui.Point{X: s1Rest.X + 40, Y: s3Rest.Y + s3Rest.H - 4})
	tt.Advance(45 * time.Millisecond)
	s2Mid := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	if !(s2Mid.Y < s2Rest.Y-1 && s2Mid.Y > s1Rest.Y+1) {
		t.Fatalf("expected Alpha Two mid-spring between %.1f and %.1f, got %.1f", s1Rest.Y, s2Rest.Y, s2Mid.Y)
	}
	tt.Advance(260 * time.Millisecond)
	s2Displaced := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	if absFloat32(s2Displaced.Y-s1Rest.Y) > 1.5 {
		t.Fatalf("expected Alpha Two settled at %.1f after neighborSpring, got %.1f", s1Rest.Y, s2Displaced.Y)
	}

	// Release at +4 DIP overshoot; Alpha One should commit and settle smoothly to s3Rest.Y.
	tt.Release(ui.Point{X: s1Rest.X + 40, Y: s3Rest.Y + s3Rest.H - 4})
	tt.Frame()
	if len(reorderEvents) != 1 || reorderEvents[0] != "s-a1->2" {
		t.Fatalf("reorderEvents = %v, want [s-a1->2]", reorderEvents)
	}
	s1AtRelease := treeItemBoundsByPrefix(t, tt, "Alpha One")
	if s1AtRelease.Y <= s3Rest.Y+0.5 {
		t.Fatalf("expected smooth residual hold at release Y > %.1f, got %.1f", s3Rest.Y, s1AtRelease.Y)
	}
	// Drop glow highlights the settled row perimeter briefly (~150ms) and expires cleanly.
	glowImg := tt.Image()
	glowHits := 0
	for y := int(s1AtRelease.Y) - 1; y <= int(s1AtRelease.Y)+1; y++ {
		for x := int(s1AtRelease.X) + 16; x < int(s1AtRelease.X+s1AtRelease.W)-16; x++ {
			if colorCloseRGBA(glowImg.RGBAAt(x, y), capturedTok.Selection.Mark, 48) {
				glowHits++
			}
		}
	}
	if glowHits == 0 {
		t.Fatalf("expected brief drop glow Selection.Mark border on released row at Y=%.1f", s1AtRelease.Y)
	}
	// Keyboard focus must remain visible even during the brief drop glow.
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	focused := treeItemBoundsByPrefix(t, tt, "Alpha One")
	focusImg := tt.Image()
	focusHits := 0
	y := int(focused.Y) + 3
	for x := int(focused.X) + 16; x < int(focused.X+focused.W)-16; x++ {
		if colorCloseRGBA(focusImg.RGBAAt(x, y), capturedTok.Focus.Ring, 16) {
			focusHits++
		}
	}
	if focusHits < int(focused.W)/2 {
		t.Fatalf("focus ring after keyboard return has %d pixels at %v, want %v over %v", focusHits, focused, capturedTok.Focus.Ring, capturedTok.Selection.Mark)
	}
	tt.Key(0, ui.KeyUp)
	tt.Advance(320 * time.Millisecond)
	s1Final := treeItemBoundsByPrefix(t, tt, "Alpha One")
	s2Final := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	s3Final := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	if absFloat32(s2Final.Y-s1Rest.Y) > 0.5 || absFloat32(s3Final.Y-s2Rest.Y) > 0.5 || absFloat32(s1Final.Y-s3Rest.Y) > 0.5 {
		t.Fatalf("post-settle Ys = (%.1f, %.1f, %.1f), want (%.1f, %.1f, %.1f)",
			s2Final.Y, s3Final.Y, s1Final.Y, s1Rest.Y, s2Rest.Y, s3Rest.Y)
	}
	settledImg := tt.Image()
	staleGlowHits := 0
	for y := int(s1Final.Y) - 1; y <= int(s1Final.Y)+1; y++ {
		for x := int(s1Final.X) + 16; x < int(s1Final.X+s1Final.W)-16; x++ {
			if colorCloseRGBA(settledImg.RGBAAt(x, y), capturedTok.Selection.Mark, 24) {
				staleGlowHits++
			}
		}
	}
	if staleGlowHits != 0 {
		t.Fatalf("expected drop glow to expire after 320ms, still saw %d mark pixels", staleGlowHits)
	}

	// 2b. Animated worktree & project reorder settle cleanly with AnimateChanges=true.
	reorderEvents = nil
	wtMain0 := treeItemBoundsByPrefix(t, tt, "main")
	beta0 := treeItemBoundsByPrefix(t, tt, "Beta")
	tt.Press(ui.Point{X: wtMain0.X + 40, Y: wtMain0.Y + wtMain0.H/2}, 0)
	tt.MoveTo(ui.Point{X: wtMain0.X + 40, Y: beta0.Y + beta0.H/2})
	tt.Advance(240 * time.Millisecond)
	tt.Release(ui.Point{X: wtMain0.X + 40, Y: beta0.Y + beta0.H/2})
	tt.Advance(320 * time.Millisecond)
	if len(reorderEvents) != 1 || reorderEvents[0] != "W:wt-main->1" {
		t.Fatalf("animated worktree reorder events = %v, want [W:wt-main->1]", reorderEvents)
	}
	if wtFeatNow := treeItemBoundsByPrefix(t, tt, "feat/drag"); absFloat32(wtFeatNow.Y-wtMain0.Y) > 0.5 {
		t.Fatalf("animated worktree settle: feat/drag Y=%.1f, want %.1f", wtFeatNow.Y, wtMain0.Y)
	}

	reorderEvents = nil
	alpha0 := treeItemBoundsByPrefix(t, tt, "Alpha")
	notes0 := treeItemBoundsByPrefix(t, tt, "Notes")
	tt.Press(ui.Point{X: alpha0.X + 40, Y: alpha0.Y + alpha0.H/2}, 0)
	tt.MoveTo(ui.Point{X: alpha0.X + 40, Y: notes0.Y + notes0.H - 4})
	tt.Advance(240 * time.Millisecond)
	tt.Release(ui.Point{X: alpha0.X + 40, Y: notes0.Y + notes0.H - 4})
	tt.Advance(320 * time.Millisecond)
	if len(reorderEvents) != 1 || reorderEvents[0] != "P:p-alpha->2" {
		t.Fatalf("animated project reorder events = %v, want [P:p-alpha->2]", reorderEvents)
	}
	if betaNow := treeItemBoundsByPrefix(t, tt, "Beta"); absFloat32(betaNow.Y-alpha0.Y) > 0.5 {
		t.Fatalf("animated project settle: Beta Y=%.1f, want %.1f", betaNow.Y, alpha0.Y)
	}
	// Restore Alpha to top so subsequent session checks remain inside the 520-DIP viewport.
	projects = moveSliceAt(projects, 2, 0)
	projects[0].Worktrees = moveSliceAt(projects[0].Worktrees, 1, 0)
	data.publish()
	tt.Frame()
	tt.Advance(350 * time.Millisecond)

	// 3. Host-declined drop springs smoothly back to original slot via declineSpring.
	acceptMove = false
	reorderEvents = nil
	s2Before := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	s1Before := treeItemBoundsByPrefix(t, tt, "Alpha One")
	tt.Press(ui.Point{X: s2Before.X + 40, Y: s2Before.Y + s2Before.H/2}, 0)
	tt.MoveTo(ui.Point{X: s2Before.X + 40, Y: s1Before.Y + s1Before.H/2})
	tt.Advance(240 * time.Millisecond)
	tt.Release(ui.Point{X: s2Before.X + 40, Y: s1Before.Y + s1Before.H/2})
	tt.Advance(45 * time.Millisecond)
	s2Returning := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	if s2Returning.Y <= s2Before.Y+1 {
		t.Fatalf("expected declined drop to animate smoothly back from %.1f, got %.1f", s1Before.Y, s2Returning.Y)
	}
	tt.Advance(350 * time.Millisecond)
	s2DeclinedDone := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	if absFloat32(s2DeclinedDone.Y-s2Before.Y) > 0.5 {
		t.Fatalf("declined row did not return to %.1f, got %.1f", s2Before.Y, s2DeclinedDone.Y)
	}

	// 4. Esc cancels an active animated drag and springs back cleanly to original positions.
	acceptMove = true
	reorderEvents = nil
	tt.Press(ui.Point{X: s2Before.X + 40, Y: s2Before.Y + s2Before.H/2}, 0)
	tt.MoveTo(ui.Point{X: s2Before.X + 40, Y: s1Before.Y + s1Before.H/2})
	tt.Advance(240 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: s2Before.X + 40, Y: s1Before.Y + s1Before.H/2})
	tt.Advance(350 * time.Millisecond)
	if len(reorderEvents) != 0 {
		t.Fatalf("Esc cancel emitted reorder: %v", reorderEvents)
	}
	s2AfterEsc := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	s1AfterEsc := treeItemBoundsByPrefix(t, tt, "Alpha One")
	if absFloat32(s2AfterEsc.Y-s2Before.Y) > 0.5 || absFloat32(s1AfterEsc.Y-s1Before.Y) > 0.5 {
		t.Fatalf("Esc cancel did not restore resting Ys: got (%.1f, %.1f), want (%.1f, %.1f)",
			s2AfterEsc.Y, s1AfterEsc.Y, s2Before.Y, s1Before.Y)
	}

	// 5. Mid-settle disable and unmount/remount reset cleanly with no residual offset.
	tt.Press(ui.Point{X: s2Before.X + 40, Y: s2Before.Y + s2Before.H/2}, 0)
	tt.MoveTo(ui.Point{X: s2Before.X + 40, Y: s1Before.Y + s1Before.H/2})
	tt.Release(ui.Point{X: s2Before.X + 40, Y: s1Before.Y + s1Before.H/2})
	disabled = true
	data.publish()
	tt.Frame()
	mounted = false
	data.publish()
	tt.Frame()
	disabled = false
	mounted = true
	data.publish()
	tt.Frame()
	s3Top := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	if absFloat32(s3Top.Y-s1Rest.Y) > 0.5 {
		t.Fatalf("remounted top session Y=%.1f, want %.1f", s3Top.Y, s1Rest.Y)
	}
}

func TestWorkspaceRowRemovedDuringDropGlow(t *testing.T) {
	projects := ui.NewSignalFunc([]sidebar.WorkspaceProject{{
		ID: "p", Label: "Project", Expanded: true,
		Sessions: []sidebar.WorkspaceSession{{ID: "a", Title: "First"}, {ID: "b", Title: "Last"}},
	}}, nil)
	selected := ui.NewSignal("a")
	var first ui.Element
	cleaned := false
	h := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
			SelectedID: selected.Get,
			OnSessionRow: func(_ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession, row ui.Element) {
				if sess.ID == "a" {
					first = row
					ui.OnCleanup(func() { cleaned = true })
				}
			},
			OnReorderSession: func(_, _, _ string, to int) {
				p := projects.Peek()[0]
				p.Sessions = moveSliceAt(p.Sessions, 0, to)
				projects.Set([]sidebar.WorkspaceProject{p})
			},
		}).Style(s.Width(280), s.Height(300))
	}, testkit.WithSize(320, 360))
	from := treeItemBoundsByPrefix(t, h.Tester, "First").Center()
	to := treeItemBoundsByPrefix(t, h.Tester, "Last").Center()
	h.Press(from, 0)
	h.MoveTo(to)
	h.Release(to)
	h.Frame()
	if projects.Peek()[0].Sessions[1].ID != "a" || !first.Valid() || h.Timers() == 0 {
		t.Fatal("expected an accepted drop with a pending glow")
	}

	// Remove the rows while leaving the tree and its glow timer mounted.
	projects.Set(nil)
	h.SettleFrames(4)
	if !cleaned || first.Valid() || h.Timers() == 0 {
		t.Fatal("row did not retire before the drop glow expired")
	}
	before := h.Stats()
	selected.Set("b")
	h.Advance(time.Second)
	if painted := h.Stats().Painted - before.Painted; painted != 0 {
		t.Fatalf("selection change or glow expiry repainted %d nodes after row removal", painted)
	}
	h.AssertIdle()
	h.AssertClean()
}

func TestWorkspaceTreeVirtualizedDragSafety(t *testing.T) {
	sessions := make([]sidebar.WorkspaceSession, 60)
	for i := range sessions {
		sessions[i] = sidebar.WorkspaceSession{
			ID:     fmt.Sprintf("vs-%02d", i),
			Title:  fmt.Sprintf("Virtual Session %02d", i),
			Status: sidebar.SessionStatus{Tone: session.Idle},
		}
	}
	projects := []sidebar.WorkspaceProject{
		{ID: "vp-1", Label: "Large Repo", Expanded: true, Sessions: sessions},
		{ID: "vp-2", Label: "Second Repo", Expanded: false},
	}
	scroll := ui.NewScrollState()
	var movedID string
	var movedTo int
	var data hostChanges
	tt := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
			data.track()
			return projects
		}, sidebar.WorkspaceTreeOptions{
			Label:  prop.Str("Virtual Workspace"),
			Scroll: scroll,
			OnReorderProject: func(projID string, to int) {
				movedID, movedTo = projID, to
				for i := range projects {
					if projects[i].ID == projID {
						projects = moveSliceAt(projects, i, to)
						break
					}
				}
			},
			OnReorderSession: func(projID, wtID, sessID string, to int) {
				if projID == "vp-1" && wtID == "" {
					movedID, movedTo = sessID, to
					for i := range projects[0].Sessions {
						if projects[0].Sessions[i].ID == sessID {
							projects[0].Sessions = moveSliceAt(projects[0].Sessions, i, to)
							break
						}
					}
				}
			},
		}).Style(s.Width(260)).Style(s.Height(360))
	}, testkit.WithoutTheme(), testkit.WithSize(280, 380), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	s0 := treeItemBoundsByPrefix(t, tt, "Virtual Session 00")
	s1Rest := treeItemBoundsByPrefix(t, tt, "Virtual Session 01")
	s3 := treeItemBoundsByPrefix(t, tt, "Virtual Session 03")
	s4Rest := treeItemBoundsByPrefix(t, tt, "Virtual Session 04")
	tt.Press(ui.Point{X: s0.X + 40, Y: s0.Y + s0.H/2}, 0)
	tt.MoveTo(ui.Point{X: s0.X + 40, Y: s3.Y + s3.H - 4})
	tt.Frame()

	// Verify tactile translation + NeighborShift in virtualized mode while uncrossed siblings stay fixed.
	s0Drag := treeItemBoundsByPrefix(t, tt, "Virtual Session 00")
	s1Drag := treeItemBoundsByPrefix(t, tt, "Virtual Session 01")
	s4Drag := treeItemBoundsByPrefix(t, tt, "Virtual Session 04")
	if s0Drag.Y < s3.Y-2 {
		t.Fatalf("virtualized dragged row did not translate with pointer: got %.1f, want near %.1f", s0Drag.Y, s3.Y)
	}
	if absFloat32(s1Drag.Y-s0.Y) > 1.5 {
		t.Fatalf("virtualized crossed neighbor Y=%.1f, want %.1f", s1Drag.Y, s0.Y)
	}
	if absFloat32(s4Drag.Y-s4Rest.Y) > 0.5 {
		t.Fatalf("virtualized uncrossed sibling shifted: got %.1f, want %.1f", s4Drag.Y, s4Rest.Y)
	}

	tt.Release(ui.Point{X: s0.X + 40, Y: s3.Y + s3.H - 4})
	tt.Frame()

	if movedID != "vs-00" || movedTo != 3 {
		t.Fatalf("virtualized session drag = (%q, %d), want (vs-00, 3)", movedID, movedTo)
	}
	if projects[0].Sessions[3].ID != "vs-00" {
		t.Fatalf("virtualized session order[3] = %q, want vs-00", projects[0].Sessions[3].ID)
	}

	// Animated virtualized drag + Escape cancel restores resting positions cleanly.
	tt.SetPreferences(ui.Preferences{ReduceMotion: false})
	tt.Frame()
	movedID, movedTo = "", -1
	s1 := treeItemBoundsByPrefix(t, tt, "Virtual Session 01")
	s4 := treeItemBoundsByPrefix(t, tt, "Virtual Session 04")
	if absFloat32(s1.Y-s0.Y) > 0.5 {
		t.Fatalf("expected Virtual Session 01 at top slot %.1f, got %.1f", s0.Y, s1.Y)
	}
	tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
	tt.MoveTo(ui.Point{X: s1.X + 40, Y: s4.Y + s4.H - 4})
	tt.Advance(240 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: s1.X + 40, Y: s4.Y + s4.H - 4})
	tt.Advance(350 * time.Millisecond)
	if movedID != "" || movedTo != -1 {
		t.Fatalf("virtualized Escape cancel still emitted reorder (%q, %d)", movedID, movedTo)
	}
	s1After := treeItemBoundsByPrefix(t, tt, "Virtual Session 01")
	if absFloat32(s1After.Y-s1.Y) > 0.5 {
		t.Fatalf("virtualized Escape cancel did not settle back to %.1f, got %.1f", s1.Y, s1After.Y)
	}

	// Virtualized expanded project drag moves the header and mounted child sessions together.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	p1Rest := treeItemBoundsByPrefix(t, tt, "Large Repo")
	vs1Rest := treeItemBoundsByPrefix(t, tt, "Virtual Session 01")
	tt.Press(ui.Point{X: p1Rest.X + 40, Y: p1Rest.Y + p1Rest.H/2}, 0)
	tt.MoveTo(ui.Point{X: p1Rest.X + 40, Y: p1Rest.Y + p1Rest.H/2 + 24})
	tt.Frame()
	p1Drag := treeItemBoundsByPrefix(t, tt, "Large Repo")
	vs1Drag := treeItemBoundsByPrefix(t, tt, "Virtual Session 01")
	if p1Drag.Y <= p1Rest.Y+18 {
		t.Fatalf("virtualized project did not translate downward: got %.1f, rest %.1f", p1Drag.Y, p1Rest.Y)
	}
	if absFloat32((vs1Drag.Y-vs1Rest.Y)-(p1Drag.Y-p1Rest.Y)) > 1.0 {
		t.Fatalf("virtualized project child did not translate with header: headerDelta=%.1f childDelta=%.1f",
			p1Drag.Y-p1Rest.Y, vs1Drag.Y-vs1Rest.Y)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: p1Rest.X + 40, Y: p1Rest.Y + p1Rest.H/2 + 24})
	tt.Frame()
	_ = s1Rest
}

func TestWorkspaceTreeDragAnimatedAndRTL(t *testing.T) {
	projects := reorderSampleProjects()
	moves := 0
	tt := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
			Label:            prop.Str("RTL Workspace"),
			ShowWorktrees:    true,
			AnimateChanges:   true,
			OnReorderSession: func(string, string, string, int) { moves++ },
		}).Style(s.Width(280)).Style(s.Height(520))
	}, testkit.WithoutTheme(), testkit.WithSize(320, 560)).Tester
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()

	s1 := treeItemBoundsByPrefix(t, tt, "Alpha One")
	s2 := treeItemBoundsByPrefix(t, tt, "Alpha Two")
	s3 := treeItemBoundsByPrefix(t, tt, "Alpha Three")
	tt.Press(ui.Point{X: s1.X + 40, Y: s1.Y + s1.H/2}, 0)
	tt.MoveTo(ui.Point{X: s1.X + 40, Y: s2.Y + s2.H - 2})
	tt.Advance(40 * time.Millisecond)
	tt.MoveTo(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 2})
	tt.Advance(160 * time.Millisecond)
	tt.Release(ui.Point{X: s1.X + 40, Y: s3.Y + s3.H - 2})
	tt.Advance(160 * time.Millisecond)
	if moves != 1 {
		t.Fatalf("RTL animated drag moves = %d, want 1", moves)
	}
}

func TestWorkspaceFilterManualSortHelper(t *testing.T) {
	projects := []sidebar.WorkspaceProject{{
		ID: "p-1", Label: "Repo", Expanded: true,
		Sessions: []sidebar.WorkspaceSession{
			{ID: "s-z", Title: "Zeta", Status: sidebar.SessionStatus{Tone: session.Idle}},
			{ID: "s-a", Title: "Alpha", Status: sidebar.SessionStatus{Tone: session.Error}},
		},
	}}

	var st sidebar.WorkspaceFilterState
	prefs := sidebar.WorkspacePrefs{
		Sort:          sidebar.WorkspaceSortName,
		HideWorktrees: true,
	}
	vis, filtering := st.FilterProjects(projects, prefs)
	if filtering || vis[0].Sessions[0].ID != "s-a" {
		t.Fatalf("name sort failed: filtering=%v first=%q", filtering, vis[0].Sessions[0].ID)
	}

	if !prefs.SwitchToManualSort() {
		t.Fatal("SwitchToManualSort from WorkspaceSortName returned false, want true")
	}
	if prefs.Sort != sidebar.WorkspaceSortManual {
		t.Fatalf("Sort = %q, want %q", prefs.Sort, sidebar.WorkspaceSortManual)
	}
	if prefs.SwitchToManualSort() {
		t.Fatal("second SwitchToManualSort returned true, want false")
	}

	vis, filtering = st.FilterProjects(projects, prefs)
	if filtering || vis[0].Sessions[0].ID != "s-z" {
		t.Fatalf("WorkspaceSortManual did not preserve caller order: filtering=%v first=%q", filtering, vis[0].Sessions[0].ID)
	}

	// AttentionOnly still orders urgent sessions first when Sort is manual.
	prefs.AttentionOnly = true
	vis, filtering = st.FilterProjects(projects, prefs)
	if !filtering || len(vis[0].Sessions) != 1 || vis[0].Sessions[0].ID != "s-a" {
		t.Fatalf("AttentionOnly under WorkspaceSortManual = %+v", vis)
	}
}
