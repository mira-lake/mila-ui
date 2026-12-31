package sidebar_test

import (
	"fmt"
	"image/color"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestWorktreeHoverSessionCounts(t *testing.T) {
	total, running := ui.NewSignal(1), ui.NewSignal(0)
	tt := testkit.New(t, func() {
		sidebar.WorktreeHoverCardContent(sidebar.WorktreeHoverCardOptions{
			Branch: prop.Str("main"), SessionCount: total.Get, RunningCount: running.Get,
		})
	}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true)).Tester
	for _, c := range []struct {
		locale         string
		total, running int
		want           string
	}{
		{"en", 1, 0, "1 session"},
		{"en", 1, 1, "1 session (1 running)"},
		{"en", 2, 0, "2 sessions"},
		{"en", 2, 1, "2 sessions (1 running)"},
		{"zh-Hans", 2, 0, "2 个会话"},
		{"zh-Hans", 2, 1, "2 个会话（1 个运行中）"},
	} {
		tt.SetLocale(c.locale)
		total.Set(c.total)
		running.Set(c.running)
		tt.Frame()
		if !tt.HasExactText(c.want) {
			t.Fatalf("expected %q, got %v", c.want, tt.Texts())
		}
	}
}

func TestSessionHoverSubagentCounts(t *testing.T) {
	workers := make([]sidebar.SessionHoverWorker, 6)
	for i := range workers {
		workers[i].Title = fmt.Sprintf("Worker %d", i+1)
	}
	total := ui.NewSignal(1)
	tt := testkit.New(t, func() {
		sidebar.SessionHoverCardContent(sidebar.SessionHoverCardOptions{
			Title: prop.Str("Build"), ActiveWorkers: prop.IntVal(1), FamilyWorkers: total.Get,
			Workers: func() []sidebar.SessionHoverWorker { return workers[:total.Get()] },
		})
	}, testkit.WithSize(480, 420), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	for _, label := range []string{"1 active subagent", "1 total subagent"} {
		if _, ok := tt.AccessByRole(ui.RoleGroup, label); !ok {
			t.Errorf("missing badge %q", label)
		}
	}
	total.Set(len(workers))
	tt.Frame()
	if !tt.HasExactText("+2 more subagents") {
		t.Fatalf("missing overflow count: %q", tt.Texts())
	}
}

func TestMinimalSessionHoverStatus(t *testing.T) {
	st := ui.NewSignal(sidebar.SessionStatus{Tone: session.Idle, Semantics: session.DotMinimal})
	active := ui.NewSignal(0)
	var agents, idle string
	tt := testkit.New(t, func() {
		agents = session.StatusText(session.Agents)
		idle = session.StatusText(session.Idle)
		sidebar.SessionHoverCardContent(sidebar.SessionHoverCardOptions{
			Title: prop.Str("Build"), Status: st.Get, ActiveWorkers: active.Get,
		})
	}, testkit.WithSize(480, 270), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	title, ok := tt.Find("Build")
	if !ok {
		t.Fatal("missing card title")
	}
	if summary, found := tt.Find(idle); !found || summary.X != title.X {
		t.Errorf("quiet summary should align with title: %v, %v", summary, title)
	}
	for _, tone := range []session.Tone{session.Idle, session.Hibernated, session.Offline, session.Unread} {
		st.Set(sidebar.SessionStatus{Tone: tone, Semantics: session.DotMinimal})
		tt.Frame()
		if _, exists := tt.AccessByRole(ui.RoleStatus, ""); exists {
			t.Errorf("quiet %s still occupies the mark slot", tone)
		}
	}
	active.Set(1)
	tt.Frame()
	name := agents + " · Unread replies"
	mark, hasMark := tt.AccessByRole(ui.RoleStatus, name)
	summary, hasText := tt.AccessByRole(ui.RoleText, name)
	if !hasMark || !hasText || summary.Bounds.X <= mark.Bounds.X {
		t.Fatalf("missing active mark or unread status: %v, %v", mark.Bounds, summary.Bounds)
	}
	active.Set(0)
	st.Set(sidebar.SessionStatus{Tone: session.Idle, Semantics: session.DotMinimal, Label: "Complete", Unread: true})
	tt.Frame()
	if !tt.HasExactText("Complete · Unread replies") {
		t.Fatal("quiet summary lost the host label or unread state")
	}
	st.Set(sidebar.SessionStatus{Tone: session.Idle, Semantics: session.DotMinimal, QueuePaused: true})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, ""); !ok {
		t.Fatal("lost independent pause mark")
	}
}

func TestSessionHoverSummaryAndClippedValues(t *testing.T) {
	const label = "Current workspace checkout directory"
	const path = "/workspace/projects/experimental/desktop/session-navigation/packages/review"
	const title = "Check navigation and keyboard focus across sessions, documents and terminals during a workspace switch"
	const worker = "Verify the file and terminal navigation paths after a workspace switch"
	const detail = "Waiting for additional input from the session owner"
	active := ui.NewSignal(2)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(318)).Children(func() {
			sidebar.SessionHoverCardContent(sidebar.SessionHoverCardOptions{
				Title: prop.Str(title),
				Fields: func() []sidebar.SessionHoverField {
					return []sidebar.SessionHoverField{
						{Label: label, Value: path, Monospace: true},
						{Label: "Branch", Value: "main"},
					}
				},
				Workers: func() []sidebar.SessionHoverWorker {
					return []sidebar.SessionHoverWorker{{Title: worker, Detail: detail, Runtime: session.RuntimeAgent}}
				},
				ActiveWorkers: active.Get, FamilyWorkers: func() int { return 3 },
				OnOpenFamily: func() {}, OpenFamilyLabel: prop.Str("See team"),
			})
		})
	}, testkit.WithSize(600, 450), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText("Active") || !tt.HasText("Total") || !tt.HasText("See team") {
		t.Fatalf("missing count captions or custom action: %q", tt.Texts())
	}
	for _, tc := range []struct {
		value string
		count int
	}{{title, 2}, {label, 2}, {path, 2}, {worker, 2}, {detail, 2}, {"Branch", 1}, {"main", 1}} {
		tt.MoveTo(ui.Point{X: 550, Y: 400})
		tt.Advance(time.Second)
		box, ok := tt.Find(tc.value)
		if !ok || box.W <= 0 || box.X+box.W > 318 {
			t.Fatalf("invalid bounds for %q: %v", tc.value, box)
		}
		tt.MoveTo(box.Center())
		tt.Advance(time.Second)
		if got := strings.Count(strings.Join(tt.Texts(), "\n"), tc.value); got != tc.count {
			t.Errorf("visible copies of %q including tooltip: got %d, want %d", tc.value, got, tc.count)
		}
	}
	active.Set(0)
	tt.Frame()
	if tt.HasText("Active") || !tt.HasText("Total") {
		t.Fatalf("unexpected captions after completion: %q", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "3 total subagents"); !ok {
		t.Fatal("missing accessible cumulative count")
	}
}

func TestSessionHoverCardScrollToCollaboration(t *testing.T) {
	var scope hovercard.Scope
	var clicks int
	fields := make([]sidebar.SessionHoverField, 28)
	for i := range fields {
		fields[i] = sidebar.SessionHoverField{Label: fmt.Sprintf("Field %d", i), Value: "Details"}
	}
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			row := ui.ButtonBase().Style(s.Width(180), s.Height(32)).Label("Session")
			sidebar.SessionHoverCard(row, sidebar.SessionHoverCardOptions{
				ID: "session", Scope: &scope, Title: prop.Str("Session details"),
				Fields:        func() []sidebar.SessionHoverField { return fields },
				FamilyWorkers: func() int { return 1 },
				OnOpenFamily:  func() { clicks++ },
			})
		})
	}, testkit.WithSize(900, 800), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleButton, "Session")
	if !ok {
		t.Fatal("missing session row")
	}
	tt.MoveTo(row.Bounds.Center())
	tt.Advance(hovercard.SlowOpenDelay + 30*time.Millisecond)
	card, ok := tt.AccessByRole(ui.RoleDialog, "Session details")
	if !ok || card.Bounds.H != 576 {
		t.Fatalf("expected the default session card height limit, got %v", card.Bounds)
	}
	if action, found := tt.AccessByRole(ui.RoleButton, "Open collaboration panel"); found && card.Bounds.Contains(action.Bounds.Center()) {
		t.Fatal("expected the action to start below the visible portion of the card")
	}
	tt.MoveTo(card.Bounds.Center())
	tt.Scroll(card.Bounds.Center(), 0, 900)
	tt.Frame()
	action, ok := tt.AccessByRole(ui.RoleButton, "Open collaboration panel")
	if !ok || action.Offscreen || !card.Bounds.Contains(action.Bounds.Center()) {
		t.Fatalf("action unreachable after scrolling: %v", action.Bounds)
	}
	tt.ClickAt(action.Bounds.Center())
	tt.Frame()
	if clicks != 1 || scope.Open() {
		t.Fatalf("scrolled action: clicks=%d open=%v", clicks, scope.Open())
	}
}

func TestSessionAndWorktreeHoverCardsDwellInteractionAndAppearances(t *testing.T) {
	var scope hovercard.Scope
	disabled := ui.NewSignal(false)
	familyClicks := 0
	fields := []sidebar.SessionHoverField{
		{ID: "node", Label: "Node", Value: "node-west-01", Icon: icons.Server(), Monospace: true},
		{ID: "empty", Label: "Empty", Value: ""},
		{ID: "model", Label: "Model", Value: "Sol · medium", Icon: icons.Cpu()},
	}
	workers := []sidebar.SessionHoverWorker{
		{ID: "w1", Title: "Review diff", Runtime: session.RuntimeExec, Tone: session.Running, Detail: "1m 12s"},
		{ID: "w2", Title: "Run tests", Runtime: session.RuntimeExec, Tone: session.Running, Detail: "30s"},
		{ID: "w3", Title: "Check contrast", Runtime: session.RuntimeAgent, Tone: session.Waiting, Detail: "2m 05s"},
		{ID: "w4", Title: "Build wasm", Runtime: session.RuntimeExec, Tone: session.Idle, Detail: "18s"},
		{ID: "w5", Title: "Overflow worker", Runtime: session.RuntimeExec, Tone: session.Idle, Detail: "9s"},
	}

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(8)).Children(func() {

			wtRow := ui.ButtonBase().Style(s.Width(240), s.Height(30)).Label("feat/session-nav").Children(func() {
				ui.Text("feat/session-nav")
			})
			sidebar.WorktreeHoverCard(wtRow, sidebar.WorktreeHoverCardOptions{
				ID:              "wt-1",
				Scope:           &scope,
				SuppressPreview: disabled.Get,
				Branch:          prop.Str("feat/session-nav"),
				SyncSummary:     prop.Str("3 commits ahead"),
				ChangeSummary:   prop.Str("4 uncommitted files"),
				SessionCount:    func() int { return 2 },
				RunningCount:    func() int { return 1 },
				ActiveShells:    func() []string { return []string{"zsh"} },
				Node:            prop.Str("node-west-01"),
				Path:            prop.Str("/srv/worktrees/session-nav"),
			})

			sessRow := ui.ButtonBase().Style(s.Width(240), s.Height(34)).Label("Routing session").Children(func() {
				ui.Text("Routing session")
			})
			sidebar.SessionHoverCard(sessRow, sidebar.SessionHoverCardOptions{
				ID:              "sess-1",
				Scope:           &scope,
				SuppressPreview: disabled.Get,
				Program:         prop.Str("Agent"),
				Title:           prop.Str("Routing session"),
				Runtime:         func() session.RuntimeKind { return session.RuntimeAgent },
				Status: func() sidebar.SessionStatus {
					return sidebar.SessionStatus{Tone: session.Running, Unread: true, QueuePaused: true}
				},
				WorktreeBranch: prop.Str("feat/session-nav"),
				Fields:         func() []sidebar.SessionHoverField { return fields },
				Workers:        func() []sidebar.SessionHoverWorker { return workers },
				ActiveWorkers:  func() int { return 3 },
				FamilyWorkers:  func() int { return 12 },
				OnOpenFamily:   func() { familyClicks++ },
			})
		})
	}, testkit.WithoutTheme(), testkit.WithSize(760, 520), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")

	// 1. Hover Worktree row for slow dwell (380ms) and verify all 4 intelligence facts + Shell tag.
	wtBounds, ok := tt.Find("feat/session-nav")
	if !ok {
		t.Fatal("missing worktree row")
	}
	tt.MoveTo(ui.Point{X: wtBounds.X + wtBounds.W/2, Y: wtBounds.Y + wtBounds.H/2})
	tt.Advance(300 * time.Millisecond)
	if scope.Open() {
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
	tt.MoveTo(ui.Point{X: sessBounds.X + sessBounds.W/2, Y: sessBounds.Y + sessBounds.H/2})
	tt.Advance(hovercard.SlowWarmDelay + 20*time.Millisecond)
	if scope.ActiveID() != "sess-1" {
		t.Fatalf("session hover card active = %q, want sess-1", scope.ActiveID())
	}
	for _, want := range []string{"node-west-01", "Sol · medium", "Review diff", "+1 more subagent", "Open collaboration panel"} {
		if !tt.HasExactText(want) {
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
	openBtn, ok := tt.Find("Open collaboration panel")
	if !ok {
		t.Fatal("missing Open collaboration panel button")
	}
	tt.ClickAt(ui.Point{X: openBtn.X + openBtn.W/2, Y: openBtn.Y + openBtn.H/2})
	tt.Frame()
	if familyClicks != 1 || scope.Open() {
		t.Fatalf("family action click=%d open=%v, want 1 and closed", familyClicks, scope.Open())
	}

	// 4. Disabled switch blocks opening with zero pending frames.
	disabled.Set(true)
	tt.Frame()
	tt.MoveTo(ui.Point{X: sessBounds.X + sessBounds.W/2, Y: sessBounds.Y + sessBounds.H/2})
	tt.Advance(time.Second)
	if scope.Open() || tt.FrameRequested() {
		t.Fatal("disabled hover card opened or scheduled frames")
	}

	// 5. Static content helpers render cleanly across all 6 appearance modes.
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, hc), func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
				tok := app.Tokens()
				snap := testkit.New(t, func() {
					ui.Current().SetTheme(app.Theme)
					ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(12), s.Background(tok.Surface.Canvas)).Children(func() {
						ui.Box().Style(s.Width(340)).Children(func() {
							sidebar.SessionHoverCardContent(sidebar.SessionHoverCardOptions{
								Program: prop.Str("Agent"), Title: prop.Str("Session"), Runtime: func() session.RuntimeKind { return session.RuntimeAgent },
								Status: func() sidebar.SessionStatus {
									return sidebar.SessionStatus{Tone: session.Running, QueuePaused: true}
								},
								Fields: func() []sidebar.SessionHoverField { return fields }, Workers: func() []sidebar.SessionHoverWorker { return workers[:2] },
								ActiveWorkers: func() int { return 2 }, FamilyWorkers: func() int { return 8 },
								OnOpenFamily: func() {},
							})
						})
						ui.Box().Style(s.Width(320)).Children(func() {
							sidebar.WorktreeHoverCardContent(sidebar.WorktreeHoverCardOptions{
								Branch: prop.Str("main"), SyncSummary: prop.Str("Up to date"), Clean: prop.True,
								SessionCount: func() int { return 1 }, Node: prop.Str("node-1"), Path: prop.Str("/srv/app"),
							})
						})
					})
				}, testkit.WithoutTheme(), testkit.WithSize(720, 420), testkit.WithReduceMotion(true)).Tester
				snap.SetLocale("en")
				if !snap.HasText("Open collaboration panel") || !snap.HasText("Working tree clean") {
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
	roTT := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {

			row := ui.ButtonBase().Style(s.Width(200), s.Height(30)).Label("Read-only row").Children(func() {
				ui.Text("Read-only row")
			})
			sidebar.SessionHoverCard(row, sidebar.SessionHoverCardOptions{
				ID: "ro-1", Scope: &roScope,
				Program: prop.Str("Agent"), Title: prop.Str("Read-only session"), Runtime: func() session.RuntimeKind { return session.RuntimeAgent },
				Status: func() sidebar.SessionStatus { return sidebar.SessionStatus{Tone: session.Idle} },
				Fields: func() []sidebar.SessionHoverField { return fields },
			})
		})
	}, testkit.WithoutTheme(), testkit.WithSize(720, 320), testkit.WithReduceMotion(true)).Tester
	roTT.SetLocale("en")
	if b, ok := roTT.Find("Read-only row"); ok {
		roTT.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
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
			var clock *ui.Context

			tt := testkit.New(t, func() {
				clock = ui.Current()
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(8)).Children(func() {

					wtRow := ui.ButtonBase().Style(s.Width(240), s.Height(30)).Label("wt/delay").Children(func() {
						ui.Text("wt/delay")
					})
					sidebar.WorktreeHoverCard(wtRow, sidebar.WorktreeHoverCardOptions{
						ID:          "wt-delay",
						Scope:       &scope,
						OpenDelay:   tc.openDelay,
						Branch:      prop.Str("wt/delay"),
						SyncSummary: prop.Str("Up to date"),
						Clean:       prop.True,
					})

					sessRow := ui.ButtonBase().Style(s.Width(240), s.Height(34)).Label("Delayed session").Children(func() {
						ui.Text("Delayed session")
					})
					sidebar.SessionHoverCard(sessRow, sidebar.SessionHoverCardOptions{
						ID:        "sess-delay",
						Scope:     &scope,
						OpenDelay: tc.openDelay,
						Program:   prop.Str("Agent"),
						Title:     prop.Str("Delayed session"),
						Runtime:   func() session.RuntimeKind { return session.RuntimeAgent },
						Status:    func() sidebar.SessionStatus { return sidebar.SessionStatus{Tone: session.Running} },
					})
				})
			}, testkit.WithoutTheme(), testkit.WithSize(720, 420), testkit.WithReduceMotion(true)).Tester
			tt.SetLocale("en")

			wtBounds, ok := tt.Find("wt/delay")
			if !ok {
				t.Fatal("missing worktree row")
			}
			tt.MoveTo(ui.Point{X: wtBounds.X + wtBounds.W/2, Y: wtBounds.Y + wtBounds.H/2})
			if tc.openBefore > 0 {
				tt.Advance(tc.openBefore)
				if scope.Open() {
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
				entered := clock.Now()
				tt.MoveTo(ui.Point{X: sessBounds.X + sessBounds.W/2, Y: sessBounds.Y + sessBounds.H/2})
				tt.Advance(max(0, tc.warmBefore-clock.Now().Sub(entered)))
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
		var cardReader ui.Reader[ui.Element]
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {

				row := ui.ButtonBase().Style(s.Width(180), s.Height(34)).Label("Session Row").Children(func() {
					ui.Text("Session Row")
				})
				el := sidebar.SessionHoverCard(row, sidebar.SessionHoverCardOptions{
					ID:        "sess-default-placement",
					Scope:     &scope,
					Placement: placement,
					Program:   prop.Str("Agent"),
					Title:     prop.Str("Session Row"),
					Runtime:   func() session.RuntimeKind { return session.RuntimeAgent },
					Status:    func() sidebar.SessionStatus { return sidebar.SessionStatus{Tone: session.Running} },
				})
				cardReader = el
			})
		}, testkit.WithoutTheme(), testkit.WithSize(800, 420), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		row, ok := tt.AccessByRole(ui.RoleButton, "Session Row")
		if !ok {
			t.Fatal("missing Session Row button")
		}
		tt.MoveTo(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2})
		tt.Advance(hovercard.SlowOpenDelay + 20*time.Millisecond)
		tt.Frame()
		cardBounds = cardReader.Peek().Bounds()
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

func TestSessionHoverCardFamilyPressLosesFocus(t *testing.T) {
	clicks := 0
	tt := testkit.New(t, func() {
		ui.Column().Children(func() {
			sidebar.SessionHoverCardContent(sidebar.SessionHoverCardOptions{
				Title: prop.Str("Build"), FamilyWorkers: prop.IntVal(2),
				OnOpenFamily: func() { clicks++ }, OpenFamilyLabel: prop.Str("See team"),
			})
			ui.Button("Next")
		})
	}, testkit.WithSize(400, 420)).Tester
	tt.Frame()
	action, ok := tt.AccessByRole(ui.RoleButton, "See team")
	if !ok {
		t.Fatal("missing family button")
	}
	tt.Press(action.Bounds.Center(), 0)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next") {
		t.Fatal("Tab did not transfer focus")
	}
	tt.Release(action.Bounds.Center())
	if clicks != 0 {
		t.Fatal("opened family after focus moved")
	}
}

func TestWorkspaceRowPressClosesViewMenuBehindHoverCard(t *testing.T) {
	var filter sidebar.WorkspaceFilterState
	var scope hovercard.Scope
	projects := sampleFilterProjects()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(380)).Children(func() {
			sidebar.WorkspaceSectionBar(&filter, projects, sidebar.WorkspaceSectionBarOptions{})
			sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
				Filter: &filter, ShowWorktrees: true,
				OnSessionRow: func(_ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession, row ui.Element) {
					sidebar.SessionHoverCard(row, sidebar.SessionHoverCardOptions{
						ID: sess.ID, Scope: &scope, Title: prop.Str("Session details"),
					})
				},
			}).Style(s.Height(400))
		})
	}, testkit.WithSize(960, 620), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("View and filter")
	p := treeItemBoundsByPrefix(t, h.Tester, "Running task").Center()
	p.X = 48
	h.MoveTo(p)
	h.Advance(time.Second)
	if !filter.ViewMenuOpen || !scope.Open() {
		t.Fatalf("expected menu and hover card, got %v %v", filter.ViewMenuOpen, scope.Open())
	}
	h.RightClickAt(p)
	h.Frame()
	if filter.ViewMenuOpen {
		t.Fatal("view menu remained open after a row context click")
	}
}
