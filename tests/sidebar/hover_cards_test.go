package sidebar_test

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSessionAndWorktreeHoverCardsDwellInteractionAndAppearances(t *testing.T) {
	var scope hovercard.Scope
	disabled := false
	familyClicks := 0
	fields := []sidebar.SessionHoverField{
		{ID: "node", Label: "Node", Value: "node-west-01", Icon: icons.Server(), Monospace: true},
		{ID: "empty", Label: "Empty", Value: ""},
		{ID: "model", Label: "Model", Value: "Sol · medium", Icon: icons.Cpu()},
	}
	workers := []sidebar.SessionHoverWorker{
		{ID: "w1", Title: "Review diff", Runtime: status.RuntimeExec, Tone: status.SessionRunning, Detail: "1m 12s"},
		{ID: "w2", Title: "Run tests", Runtime: status.RuntimeExec, Tone: status.SessionRunning, Detail: "30s"},
		{ID: "w3", Title: "Check contrast", Runtime: status.RuntimeAgent, Tone: status.SessionWaiting, Detail: "2m 05s"},
		{ID: "w4", Title: "Build wasm", Runtime: status.RuntimeExec, Tone: status.SessionIdle, Detail: "18s"},
		{ID: "w5", Title: "Overflow worker", Runtime: status.RuntimeExec, Tone: status.SessionIdle, Detail: "9s"},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Gap(8).Children(func() {
			c.Key("wt-row")
			wtRow := ui.ButtonBase(c).Width(240).Height(30).Label("feat/session-nav").Children(func() {
				ui.Text(c, "feat/session-nav")
			})
			sidebar.WorktreeHoverCard(c, wtRow, sidebar.WorktreeHoverCardOptions{
				ID:            "wt-1",
				Scope:         &scope,
				Disabled:      disabled,
				ReduceMotion:  true,
				Branch:        "feat/session-nav",
				SyncSummary:   "3 commits ahead",
				ChangeSummary: "4 uncommitted files",
				SessionCount:  2,
				RunningCount:  1,
				ActiveShells:  []string{"zsh"},
				Node:          "node-west-01",
				Path:          "/srv/worktrees/session-nav",
			})

			c.Key("sess-row")
			sessRow := ui.ButtonBase(c).Width(240).Height(34).Label("Routing session").Children(func() {
				ui.Text(c, "Routing session")
			})
			sidebar.SessionHoverCard(c, sessRow, sidebar.SessionHoverCardOptions{
				ID:             "sess-1",
				Scope:          &scope,
				Disabled:       disabled,
				ReduceMotion:   true,
				Program:        "Codex",
				Title:          "Routing session",
				Runtime:        status.RuntimeAgent,
				Status:         status.SessionStatusOptions{Tone: status.SessionRunning, Unread: true, QueuePaused: true},
				WorktreeBranch: "feat/session-nav",
				Fields:         fields,
				Workers:        workers,
				ActiveWorkers:  3,
				FamilyWorkers:  12,
				OnOpenFamily:   func() { familyClicks++ },
			})
		})
	}, 760, 520)
	tt.SetLocale("en")

	// 1. Hover Worktree row for slow dwell (380ms) and verify all 4 intelligence facts + Shell tag.
	wtBounds, ok := tt.Find("feat/session-nav")
	if !ok {
		t.Fatal("missing worktree row")
	}
	tt.Move(wtBounds.X+wtBounds.W/2, wtBounds.Y+wtBounds.H/2)
	tt.Advance(300 * time.Millisecond)
	if scope.IsOpen() {
		t.Fatal("worktree hover card opened before 380ms slow dwell")
	}
	tt.Advance(100 * time.Millisecond)
	if scope.ActiveID() != "wt-1" {
		t.Fatalf("worktree hover card active = %q, want wt-1", scope.ActiveID())
	}
	for _, want := range []string{"3 commits ahead", "4 uncommitted files", "2 sessions (1 running)", "zsh", "node-west-01", "/srv/worktrees/session-nav"} {
		if !tt.HasText(want) {
			t.Errorf("worktree hover card missing %q", want)
		}
	}
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || tip.Name == "feat/session-nav" {
		t.Fatalf("read-only WorktreeHoverCard should expose RoleTooltip without overriding description to branch-only: ok=%v name=%q", ok, tip.Name)
	}

	// 2. Glide to Session row (80ms warm handoff) and verify ordered metadata, capped worker list, and sole action button.
	sessBounds, ok := tt.Find("Routing session")
	if !ok {
		t.Fatal("missing session row")
	}
	tt.Move(sessBounds.X+sessBounds.W/2, sessBounds.Y+sessBounds.H/2)
	tt.Advance(hovercard.SlowWarmDelay + 20*time.Millisecond)
	if scope.ActiveID() != "sess-1" {
		t.Fatalf("session hover card active = %q, want sess-1", scope.ActiveID())
	}
	for _, want := range []string{"node-west-01", "Sol · medium", "Review diff", "+1 more workers", "Open related tasks panel"} {
		if !tt.HasText(want) {
			t.Errorf("session hover card missing %q", want)
		}
	}
	if tt.HasText("Empty") || tt.HasText("Overflow worker") {
		t.Fatal("session hover card rendered empty field or uncapped 5th worker")
	}
	nodeLabel, okN := tt.Find("node-west-01")
	modelLabel, okM := tt.Find("Sol · medium")
	if !okN || !okM || nodeLabel.Y >= modelLabel.Y {
		t.Fatalf("metadata field ordering broken: node=%+v model=%+v", nodeLabel, modelLabel)
	}
	// Interactive session card exposes RoleDialog with title; read-only worktree card exposes RoleTooltip without overriding full copy.
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Routing session"); !ok {
		t.Fatal("interactive SessionHoverCard did not expose RoleDialog")
	}

	// 3. Click sole interactive action button inside SessionHoverCard.
	openBtn, ok := tt.Find("Open related tasks panel")
	if !ok {
		t.Fatal("missing Open related tasks panel button")
	}
	tt.ClickAt(openBtn.X+openBtn.W/2, openBtn.Y+openBtn.H/2)
	tt.Frame()
	if familyClicks != 1 || scope.IsOpen() {
		t.Fatalf("family action click=%d open=%v, want 1 and closed", familyClicks, scope.IsOpen())
	}

	// 4. Disabled switch blocks opening with zero pending frames.
	disabled = true
	tt.Frame()
	tt.Move(sessBounds.X+sessBounds.W/2, sessBounds.Y+sessBounds.H/2)
	tt.Advance(time.Second)
	if scope.IsOpen() || tt.FramePending() {
		t.Fatal("disabled hover card opened or scheduled frames")
	}

	// 5. Static content helpers render cleanly across all 6 appearance modes.
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, hc), func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
				tok := app.Tokens()
				snap := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(app.Theme)
					ui.Row(c).Fill().Padding(12).Gap(12).Background(tok.Surface.Canvas).Children(func() {
						ui.Box(c).Width(340).Children(func() {
							sidebar.SessionHoverCardContent(c, sidebar.SessionHoverCardOptions{
								Program: "Codex", Title: "Session", Runtime: status.RuntimeAgent,
								Status: status.SessionStatusOptions{Tone: status.SessionRunning, QueuePaused: true},
								Fields: fields, Workers: workers[:2], ActiveWorkers: 2, FamilyWorkers: 8,
								ReduceMotion: true, OnOpenFamily: func() {},
							})
						})
						ui.Box(c).Width(320).Children(func() {
							sidebar.WorktreeHoverCardContent(c, sidebar.WorktreeHoverCardOptions{
								Branch: "main", SyncSummary: "Up to date", Clean: true,
								SessionCount: 1, Node: "node-1", Path: "/srv/app",
							})
						})
					})
				}, 720, 420)
				snap.SetLocale("en")
				if !snap.HasText("Open related tasks panel") || !snap.HasText("Working tree clean") {
					t.Fatal("static hover card content failed to render")
				}
				if mode == theme.AppearanceBlack {
					if px := snap.Image().RGBAAt(2, 2); px != (color.RGBA{R: 0, G: 0, B: 0, A: 255}) {
						t.Errorf("OLED canvas pixel = %v, want pure black", px)
					}
					if ratio := theme.ContrastRatio(tok.Status.Success.Border, tok.Surface.Canvas); ratio < theme.ContrastNonText {
						t.Errorf("OLED worktree clean border contrast = %.2f", ratio)
					}
				}
			})
		}
	}

	// Verify read-only SessionHoverCard (OnOpenFamily == nil) exposes RoleTooltip without overriding description.
	var roScope hovercard.Scope
	roTT := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Padding(20).Children(func() {
			c.Key("ro-sess")
			row := ui.ButtonBase(c).Width(200).Height(30).Label("Read-only row").Children(func() {
				ui.Text(c, "Read-only row")
			})
			sidebar.SessionHoverCard(c, row, sidebar.SessionHoverCardOptions{
				ID: "ro-1", Scope: &roScope, ReduceMotion: true,
				Program: "Codex", Title: "Read-only session", Runtime: status.RuntimeAgent,
				Status: status.SessionStatusOptions{Tone: status.SessionIdle},
				Fields: fields,
			})
		})
	}, 720, 320)
	roTT.SetLocale("en")
	if b, ok := roTT.Find("Read-only row"); ok {
		roTT.Move(b.X+b.W/2, b.Y+b.H/2)
		roTT.Advance(hovercard.SlowOpenDelay + 20*time.Millisecond)
	}
	if tip, ok := roTT.AccessByRole(ui.RoleTooltip, ""); !ok || tip.Name == "Read-only session" {
		t.Fatalf("read-only SessionHoverCard should expose RoleTooltip without overriding full copy: ok=%v name=%q", ok, tip.Name)
	}
}

func TestSidebarHoverCardsTooltipDelayScalingAndFloor(t *testing.T) {
	cases := []struct {
		name         string
		tooltipDelay time.Duration
		openDelay    time.Duration
		openBefore   time.Duration
		openAfter    time.Duration
		warmBefore   time.Duration
		warmAfter    time.Duration
	}{
		{
			name:         "brisk-300ms",
			tooltipDelay: 300 * time.Millisecond,
			openBefore:   160 * time.Millisecond,
			openAfter:    45 * time.Millisecond,
			warmBefore:   25 * time.Millisecond,
			warmAfter:    25 * time.Millisecond,
		},
		{
			name:         "calm-1000ms",
			tooltipDelay: 1000 * time.Millisecond,
			openBefore:   580 * time.Millisecond,
			openAfter:    80 * time.Millisecond,
			warmBefore:   105 * time.Millisecond,
			warmAfter:    45 * time.Millisecond,
		},
		{
			name:         "negative-anti-flicker-floor",
			tooltipDelay: -1,
			openBefore:   150 * time.Millisecond,
			openAfter:    45 * time.Millisecond,
			warmBefore:   25 * time.Millisecond,
			warmAfter:    25 * time.Millisecond,
		},
		{
			name:         "explicit-immediate-open",
			tooltipDelay: 1000 * time.Millisecond,
			openDelay:    -1,
			openBefore:   0,
			openAfter:    time.Millisecond,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var scope hovercard.Scope
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
			app.Theme.TooltipDelay = tc.tooltipDelay

			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(20).Gap(8).Children(func() {
					c.Key("wt-row")
					wtRow := ui.ButtonBase(c).Width(240).Height(30).Label("wt/delay").Children(func() {
						ui.Text(c, "wt/delay")
					})
					sidebar.WorktreeHoverCard(c, wtRow, sidebar.WorktreeHoverCardOptions{
						ID:           "wt-delay",
						Scope:        &scope,
						OpenDelay:    tc.openDelay,
						ReduceMotion: true,
						Branch:       "wt/delay",
						SyncSummary:  "Up to date",
						Clean:        true,
					})

					c.Key("sess-row")
					sessRow := ui.ButtonBase(c).Width(240).Height(34).Label("Delayed session").Children(func() {
						ui.Text(c, "Delayed session")
					})
					sidebar.SessionHoverCard(c, sessRow, sidebar.SessionHoverCardOptions{
						ID:           "sess-delay",
						Scope:        &scope,
						OpenDelay:    tc.openDelay,
						ReduceMotion: true,
						Program:      "Codex",
						Title:        "Delayed session",
						Runtime:      status.RuntimeAgent,
						Status:       status.SessionStatusOptions{Tone: status.SessionRunning},
					})
				})
			}, 720, 420)
			tt.SetLocale("en")

			wtBounds, ok := tt.Find("wt/delay")
			if !ok {
				t.Fatal("missing worktree row")
			}
			tt.Move(wtBounds.X+wtBounds.W/2, wtBounds.Y+wtBounds.H/2)
			if tc.openBefore > 0 {
				tt.Advance(tc.openBefore)
				if scope.IsOpen() {
					t.Fatalf("worktree card opened early at %v", tc.openBefore)
				}
			}
			tt.Advance(tc.openAfter)
			if scope.ActiveID() != "wt-delay" {
				t.Fatalf("worktree card active = %q, want wt-delay", scope.ActiveID())
			}

			if tc.warmBefore > 0 {
				sessBounds, ok := tt.Find("Delayed session")
				if !ok {
					t.Fatal("missing session row")
				}
				tt.Move(sessBounds.X+sessBounds.W/2, sessBounds.Y+sessBounds.H/2)
				tt.Advance(tc.warmBefore)
				if scope.ActiveID() == "sess-delay" {
					t.Fatalf("session card warm-switched early at %v", tc.warmBefore)
				}
				tt.Advance(tc.warmAfter)
				if scope.ActiveID() != "sess-delay" {
					t.Fatalf("session card active = %q, want sess-delay", scope.ActiveID())
				}
			}
		})
	}
}

func TestSidebarHoverCardZeroPlacementDefaultsToEndStart(t *testing.T) {
	openBounds := func(placement hovercard.Placement) ui.Rect {
		t.Helper()
		var scope hovercard.Scope
		var cardBounds ui.Rect
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(24).Children(func() {
				c.Key("sess-row")
				row := ui.ButtonBase(c).Width(180).Height(34).Label("Session Row").Children(func() {
					ui.Text(c, "Session Row")
				})
				el := sidebar.SessionHoverCard(c, row, sidebar.SessionHoverCardOptions{
					ID:           "sess-default-placement",
					Scope:        &scope,
					Placement:    placement,
					ReduceMotion: true,
					Program:      "Codex",
					Title:        "Session Row",
					Runtime:      status.RuntimeAgent,
					Status:       status.SessionStatusOptions{Tone: status.SessionRunning},
				})
				if el.Valid() {
					cardBounds = el.Bounds()
				}
			})
		}, 800, 420)
		tt.SetLocale("en")
		row, ok := tt.AccessByRole(ui.RoleButton, "Session Row")
		if !ok {
			t.Fatal("missing Session Row button")
		}
		tt.Move(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
		tt.Advance(hovercard.SlowOpenDelay + 20*time.Millisecond)
		tt.Frame()
		if cardBounds.W <= 0 || cardBounds.X < row.Bounds.X+row.Bounds.W {
			t.Fatalf("expected hover card to open to the inline-end side of row=%+v, got card=%+v", row.Bounds, cardBounds)
		}
		return cardBounds
	}

	autoBounds := openBounds(hovercard.PlacementAuto)
	endStartBounds := openBounds(hovercard.EndStart)
	invalidBounds := openBounds(hovercard.Placement(99))
	if autoBounds != endStartBounds {
		t.Fatalf("zero PlacementAuto bounds %+v != explicit EndStart bounds %+v", autoBounds, endStartBounds)
	}
	if invalidBounds != endStartBounds {
		t.Fatalf("out-of-range placement bounds %+v != explicit EndStart bounds %+v", invalidBounds, endStartBounds)
	}
}
