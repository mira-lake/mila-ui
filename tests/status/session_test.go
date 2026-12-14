package status_test

import (
	"bytes"
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func constTone(t status.SessionTone) func() status.SessionTone {
	return func() status.SessionTone { return t }
}

func constRuntime(k status.SessionRuntimeKind) func() status.SessionRuntimeKind {
	return func() status.SessionRuntimeKind { return k }
}

func constWorkerTone(t status.SessionWorkerBadgeTone) func() status.SessionWorkerBadgeTone {
	return func() status.SessionWorkerBadgeTone { return t }
}

func TestSessionStatusNamesGeometryAndIndependentUnread(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, locale := range []string{"zh-Hans", "en"} {
			toneSig := ui.NewSignal(status.SessionRunning)
			unreadSig := ui.NewSignal(false)
			reduced := ui.NewSignal(true)
			var label string
			tt := testkit.New(t, func() {
				c := ui.Current()
				ui.Effect(func() {
					label = status.SessionStatusTextIn(c, toneSig.Get())
				})
				theme.WithReducedMotion(reduced, func() {
					ui.Row().Style(s.Padding(12), s.Gap(12), s.Align(s.Center)).Children(func() {
						status.SessionProgramTag("Codex", unreadSig)
						status.SessionStatusDot(toneSig.Get, status.SessionStatusOptions{
							Unread: unreadSig.Get,
						})
					})
				})
			}, testkit.WithSize(240, 80), testkit.WithMode(mode))
			tt.SetLocale(locale)
			tt.Frame()

			var slot ui.Rect
			images := map[status.SessionTone][]byte{}
			allTones := []status.SessionTone{
				status.SessionRunning, status.SessionWaiting, status.SessionInterrupting,
				status.SessionAgents, status.SessionUnread, status.SessionIdle,
				status.SessionHibernated, status.SessionOffline, status.SessionError,
				status.SessionUnknown, "", "future",
			}
			for _, next := range allTones {
				toneSig.Set(next)
				tt.Frame()
				info, ok := tt.AccessByRole(ui.RoleStatus, label)
				if !ok || info.Focusable || info.Bounds.W != 12 || info.Bounds.H != 14 {
					t.Fatalf("lost readable noninteractive status %q: %+v", next, info)
				}
				if slot.W == 0 {
					slot = info.Bounds
				} else if info.Bounds != slot {
					t.Fatal("a status change moved the marker slot")
				}
				images[next] = sessionStatusPixels(tt, slot)
			}
			if bytes.Equal(images[status.SessionHibernated], images[status.SessionOffline]) ||
				bytes.Equal(images[status.SessionHibernated], images[status.SessionUnknown]) ||
				bytes.Equal(images[status.SessionUnknown], images[status.SessionOffline]) ||
				bytes.Equal(images[status.SessionWaiting], images[status.SessionInterrupting]) {
				t.Fatal("hibernated/released/unknown or waiting/interrupt-pending lost their static shape distinction")
			}
			if !bytes.Equal(images[""], images[status.SessionUnknown]) || !bytes.Equal(images["future"], images[status.SessionUnknown]) {
				t.Fatal("an absent or unsupported observation became known idle")
			}
			toneSig.Set(status.SessionRunning)
			tt.Frame()
			before := append([]byte(nil), tt.Image().Pix...)
			unreadSig.Set(true)
			tt.Frame()
			if !bytes.Equal(images[status.SessionRunning], sessionStatusPixels(tt, slot)) || bytes.Equal(before, tt.Image().Pix) {
				t.Fatal("unread replaced the running dot or failed to change the independent program tag")
			}
			if toneSig.Peek() != status.SessionRunning || !unreadSig.Peek() {
				t.Fatal("rendering altered the host observations")
			}
		}
	}
}

func sessionStatusPixels(tt *testkit.Harness, r ui.Rect) []byte {
	img := tt.Image()
	var pixels []byte
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			col := img.RGBAAt(x, y)
			pixels = append(pixels, col.R, col.G, col.B, col.A)
		}
	}
	return pixels
}

func TestSessionStatusCustomLabelPreservesUnreadAndQueuePaused(t *testing.T) {
	for _, locale := range []struct{ tag, unread, paused string }{
		{"en", "Unread replies", "Queue paused"},
		{"zh-Hans", "有未读回复", "队列已暂停"},
	} {
		for _, observation := range []struct {
			tone   status.SessionTone
			unread bool
			paused bool
		}{
			{status.SessionIdle, true, false},
			{status.SessionUnread, false, false},
			{status.SessionRunning, true, true},
			{status.SessionHibernated, true, true},
			{status.SessionUnknown, true, false},
			{status.SessionIdle, false, true},
			{status.SessionIdle, false, false},
		} {
			reduced := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				theme.WithReducedMotion(reduced, func() {
					status.SessionStatusDot(constTone(observation.tone), status.SessionStatusOptions{
						Unread:      prop.Flag(observation.unread),
						QueuePaused: prop.Flag(observation.paused),
						Label:       prop.Str("Review"),
					})
				})
			}, testkit.WithSize(60, 40))
			tt.SetLocale(locale.tag)
			tt.Frame()
			want := "Review"
			if observation.unread || observation.tone == status.SessionUnread {
				want += " · " + locale.unread
			}
			if observation.paused {
				want += " · " + locale.paused
			}
			info, ok := tt.AccessByRole(ui.RoleStatus, "")
			if !ok || info.Name != want || info.Focusable {
				t.Errorf("%s, tone %q, unread %v, paused %v: found=%v, name=%q, focusable=%v; want noninteractive %q",
					locale.tag, observation.tone, observation.unread, observation.paused, ok, info.Name, info.Focusable, want)
			}
		}
	}
}

func TestSessionStatusQueuePausedZeroShiftAndRTL(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, tone := range []status.SessionTone{
			status.SessionRunning, status.SessionAgents, status.SessionUnread,
			status.SessionIdle, status.SessionHibernated, status.SessionUnknown, status.SessionError,
		} {
			t.Run(fmt.Sprintf("dir=%v/%s", dir, tone), func(t *testing.T) {
				pausedSig := ui.NewSignal(false)
				reduced := ui.NewSignal(true)
				tt := testkit.New(t, func() {
					ui.Box().Style(s.Size(s.Fill), s.Padding(8)).Children(func() {
						theme.WithReducedMotion(reduced, func() {
							status.SessionStatusDot(constTone(tone), status.SessionStatusOptions{
								QueuePaused:      pausedSig.Get,
								ReservePauseSlot: true,
							})
						})
					})
				}, testkit.WithSize(60, 40))
				tt.SetDirection(dir)
				tt.SetLocale("en")
				tt.Frame()

				unpausedInfo, ok := tt.AccessByRole(ui.RoleStatus, "")
				if !ok || unpausedInfo.Bounds.W != 28 || unpausedInfo.Bounds.H != 14 {
					t.Fatalf("reserved slot bounds = %+v, want 28x14", unpausedInfo.Bounds)
				}
				slot := unpausedInfo.Bounds
				centerRect := ui.Rect{X: slot.X + 8, Y: slot.Y, W: 12, H: 14}
				leftStrip := ui.Rect{X: slot.X, Y: slot.Y, W: 8, H: 14}
				rightStrip := ui.Rect{X: slot.X + 20, Y: slot.Y, W: 8, H: 14}

				centerBefore := sessionStatusPixels(tt, centerRect)
				leftBefore := sessionStatusPixels(tt, leftStrip)
				rightBefore := sessionStatusPixels(tt, rightStrip)

				pausedSig.Set(true)
				tt.Frame()
				pausedInfo, ok := tt.AccessByRole(ui.RoleStatus, "")
				if !ok || pausedInfo.Bounds != slot {
					t.Fatalf("paused slot shifted: got %+v, want %+v", pausedInfo.Bounds, slot)
				}
				if !bytes.Equal(centerBefore, sessionStatusPixels(tt, centerRect)) {
					t.Fatal("toggling QueuePaused shifted or occluded the primary status mark")
				}
				leftAfter := sessionStatusPixels(tt, leftStrip)
				rightAfter := sessionStatusPixels(tt, rightStrip)
				if dir == ui.LeftToRight {
					if bytes.Equal(leftBefore, leftAfter) || !bytes.Equal(rightBefore, rightAfter) {
						t.Fatal("LTR pause bars did not paint solely in the leading strip")
					}
				} else {
					if bytes.Equal(rightBefore, rightAfter) || !bytes.Equal(leftBefore, leftAfter) {
						t.Fatal("RTL pause bars did not mirror into the trailing strip")
					}
				}
			})
		}
	}
}

func TestSessionStatusPaintOnlyMotionAndSettling(t *testing.T) {
	for _, tone := range []status.SessionTone{status.SessionRunning, status.SessionInterrupting, status.SessionUnknown} {
		t.Run(string(tone), func(t *testing.T) {
			visibleSig := ui.NewSignal(true)
			unreadSig := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				ui.Show(visibleSig, func() {
					status.SessionStatusDot(constTone(tone), status.SessionStatusOptions{
						Unread: unreadSig.Get,
					})
				})
			}, testkit.WithSize(60, 40))

			before := append([]byte(nil), tt.Image().Pix...)
			tt.AssertBudget("session dot animates paint-only", testkit.Budget{
				Made: testkit.Zero, Measured: testkit.Zero,
			}, func() {
				tt.Advance(550 * time.Millisecond)
				if bytes.Equal(before, tt.Image().Pix) {
					tt.Advance(550 * time.Millisecond)
				}
			})
			if bytes.Equal(before, tt.Image().Pix) || !unreadSig.Peek() {
				t.Fatalf("%s motion stayed static or acknowledged unread", tone)
			}

			visibleSig.Set(false)
			tt.Frame()
			tt.Advance(time.Second)
			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("a hidden %s marker kept requesting frames (req=%t timers=%d)", tone, tt.FrameRequested(), tt.Timers())
			}
		})
	}
	for _, tone := range []status.SessionTone{status.SessionHibernated, status.SessionOffline, status.SessionIdle} {
		tt := testkit.New(t, func() {
			status.SessionStatusDot(constTone(tone), status.SessionStatusOptions{})
		}, testkit.WithSize(60, 40))
		tt.Advance(time.Second)
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("static tone %s unexpectedly requested animation frames", tone)
		}
	}
	for _, tone := range []status.SessionTone{status.SessionInterrupting, status.SessionUnknown} {
		for _, system := range []bool{false, true} {
			scoped := ui.NewSignal(!system)
			tt := testkit.New(t, func() {
				theme.WithReducedMotion(scoped, func() {
					status.SessionStatusDot(constTone(tone), status.SessionStatusOptions{})
				})
			}, testkit.WithSize(60, 40), testkit.WithReduceMotion(system))
			before := append([]byte(nil), tt.Image().Pix...)
			tt.Advance(time.Second)
			if !bytes.Equal(before, tt.Image().Pix) || tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("reduced motion was ignored for %s (system=%v)", tone, system)
			}
		}
	}
	for _, tone := range []status.SessionTone{status.SessionRunning, status.SessionUnknown} {
		offscreen := testkit.New(t, func() {
			ui.ScrollView().Style(s.Size(60, 40)).Children(func() {
				ui.Box().Style(s.Height(200), s.NoShrink(true))
				status.SessionStatusDot(constTone(tone), status.SessionStatusOptions{})
			})
		}, testkit.WithSize(60, 40))
		offscreen.Advance(time.Second)
		if offscreen.FrameRequested() || offscreen.Timers() != 0 {
			t.Fatalf("an offscreen %s status marker kept requesting frames", tone)
		}
	}
}

func TestSessionStatusClippedMotionSettlesAndResumes(t *testing.T) {
	for _, tone := range []status.SessionTone{status.SessionRunning, status.SessionInterrupting, status.SessionUnknown} {
		t.Run(string(tone), func(t *testing.T) {
			spacerSig := ui.NewSignal[float32](41)
			tt := testkit.New(t, func() {
				ui.ScrollView().Style(s.Size(60, 40)).Children(func() {
					ui.Box().Style(s.NoShrink(true), s.Dynamic(func() s.Attr { return s.Height(spacerSig.Get()) }))
					status.SessionStatusDot(constTone(tone), status.SessionStatusOptions{})
				})
			}, testkit.WithSize(60, 40))
			for _, y := range []float32{41, 39, 35, 39} {
				spacerSig.Set(y)
				tt.Frame()
				tt.Advance(50 * time.Millisecond)
				tt.AssertBudget("clipped motion check", testkit.Budget{Made: testkit.Zero}, func() {
					tt.Advance(2 * time.Second)
				})
				pending := tt.FrameRequested() || tt.Timers() > 0
				if want := y == 35; pending != want {
					t.Errorf("marker slot at y=%g: pending = %v, want %v", y, pending, want)
				}
			}
		})
	}
}

func TestSessionStatusSemanticPaintAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/high-contrast=%t", mode, hc), func(t *testing.T) {
				opts := theme.AppearanceOptions{Mode: mode, HighContrast: hc}
				tok := theme.ResolveOptions(opts, false)
				cases := []struct {
					session status.SessionTone
					mark    s.Color
				}{
					{status.SessionIdle, tok.Border.Control},
					{status.SessionRunning, tok.Status.Info.Mark},
					{status.SessionWaiting, tok.Status.Warning.Mark},
					{status.SessionAgents, tok.Accent.Purple.Mark},
					{status.SessionUnread, tok.Accent.Green.Mark},
					{status.SessionError, tok.Status.Danger.Mark},
				}
				reduced := ui.NewSignal(true)
				tt := testkit.New(t, func() {
					theme.WithReducedMotion(reduced, func() {
						ui.Row().Style(s.Size(s.Fill), s.Padding(8), s.Gap(6), s.Background(tok.Surface.Canvas)).Children(func() {
							for _, tc := range cases {
								status.SessionStatusDot(constTone(tc.session), status.SessionStatusOptions{Label: prop.Str(string(tc.session))})
							}
							status.SessionProgramTag("Program", true).Label("Program tag")
							ui.Box().Style(s.Size(10, 18), s.Background(tok.TintTone(tok.Accent.Green, theme.Tint{}).Surface)).Label("Unread swatch")
						})
					}).Style(s.Size(s.Fill))
				}, testkit.WithSize(200, 48), testkit.WithAppearanceOptions(opts))
				tt.SetLocale("en")
				tt.Frame()
				img := tt.Image()
				for _, tc := range cases {
					label := string(tc.session)
					if tc.session == status.SessionUnread {
						label += " · Unread replies"
					}
					node, ok := tt.AccessByRole(ui.RoleStatus, label)
					if !ok {
						t.Fatalf("missing %s status", tc.session)
					}
					b := node.Bounds
					mark := tc.mark
					if tc.session == status.SessionIdle && mode != theme.AppearanceLight {
						mark = tok.Text.Tertiary
					}
					if got := img.RGBAAt(int(b.X+b.W/2), int(b.Y+b.H/2)); got != (color.RGBA{R: mark.R, G: mark.G, B: mark.B, A: 255}) {
						t.Errorf("%s mark = %v, want %v", tc.session, got, mark)
					}
					if ratio := theme.ContrastRatio(mark, tok.Surface.Canvas); ratio < theme.ContrastNonText {
						t.Errorf("%s mark contrast = %.2f", tc.session, ratio)
					}
				}
				tagBox, ok := tt.Find("Program tag")
				if !ok {
					t.Fatal("missing unread program tag")
				}
				got := img.RGBAAt(int(tagBox.X)+2, int(tagBox.Y+tagBox.H/2))
				swatch, ok := tt.Find("Unread swatch")
				if !ok {
					t.Fatal("missing unread swatch")
				}
				if want := img.RGBAAt(int(swatch.X)+2, int(swatch.Y+swatch.H/2)); got != want {
					t.Errorf("unread tag face = %v, want %v", got, want)
				}
				if ratio := theme.ContrastRatio(tok.TintTone(tok.Accent.Green, theme.Tint{}).Text, s.RGB(got.R, got.G, got.B)); ratio < theme.ContrastNormalText {
					t.Errorf("unread tag text contrast = %.2f", ratio)
				}
			})
		}
	}
}

func TestSessionRuntimeWorkerAndWorktreeBadges(t *testing.T) {
	if got := status.SessionRuntimeText(status.RuntimeAgent, ""); got != "Agent" {
		t.Fatalf("RuntimeAgent = %q, want Agent", got)
	}
	if got := status.SessionRuntimeText(status.RuntimeCLI, ""); got != "CLI" {
		t.Fatalf("RuntimeCLI = %q, want CLI", got)
	}
	if got := status.SessionRuntimeText(status.RuntimeExec, ""); got != "Exec" {
		t.Fatalf("RuntimeExec = %q, want Exec", got)
	}
	if got := status.SessionRuntimeText(status.RuntimeShell, " pwsh "); got != "pwsh" {
		t.Fatalf("RuntimeShell profile = %q, want pwsh", got)
	}
	if got := status.SessionRuntimeText(status.RuntimeShell, ""); got != "Shell" {
		t.Fatalf("RuntimeShell default = %q, want Shell", got)
	}
	if got := status.SessionRuntimeText("", ""); got != "" {
		t.Fatalf("empty runtime = %q, want empty", got)
	}
	if got := status.SessionRuntimeText("future", "zsh"); got != "" {
		t.Fatalf("unrecognized runtime = %q, want empty", got)
	}

	// Verify empty/unrecognized runtime kinds and non-positive worker counts
	// produce zero accessibility nodes and zero layout width or flex gap.
	hiddenTT := testkit.New(t, func() {
		ui.Row().Style(s.Padding(8), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Size(10, 10)).Role(ui.RoleRegion).Label("before")
			status.SessionRuntimeTag(nil, status.SessionRuntimeOptions{})
			status.SessionRuntimeTag(constRuntime("future"), status.SessionRuntimeOptions{Profile: prop.Str("zsh")})
			status.SessionWorkerBadge(0, status.SessionWorkerBadgeOptions{Tone: constWorkerTone(status.SessionWorkerActive)})
			status.SessionWorkerBadge(-3, status.SessionWorkerBadgeOptions{Tone: constWorkerTone(status.SessionWorkerFamily)})
			status.SessionRunningBadge(0, status.SessionRunningBadgeOptions{})
			status.SessionShellBadge(-1, status.SessionShellBadgeOptions{})
			ui.Box().Style(s.Size(10, 10)).Role(ui.RoleRegion).Label("after")
		})
	}, testkit.WithSize(200, 40))
	hiddenTT.SetLocale("en")
	hiddenTT.Frame()
	if info, ok := hiddenTT.AccessByRole(ui.RoleGroup, ""); ok {
		t.Fatalf("hidden badges unexpectedly created group node: %+v", info)
	}
	beforeBox, okB := hiddenTT.Find("before")
	afterBox, okA := hiddenTT.Find("after")
	if !okB || !okA || afterBox.X != beforeBox.X+beforeBox.W+6 {
		t.Fatalf("hidden badges added unexpected layout footprint: before=%+v after=%+v", beforeBox, afterBox)
	}

	for _, locale := range []struct {
		tag           string
		runtimePrefix string
		active120     string
		family12      string
		running2      string
		shell1        string
		wtBranch      string
		wtPlain       string
	}{
		{"zh-Hans", "运行类型：", "120 个活跃后台子任务", "累计 12 个关联子任务", "2 个运行中会话", "1 个活跃终端", "Worktree：feat/nav", "独立 Worktree 会话"},
		{"en", "Runtime: ", "120 active background workers", "12 total related workers", "2 running sessions", "1 active shells", "Worktree: feat/nav", "Standalone worktree session"},
	} {
		t.Run(locale.tag, func(t *testing.T) {
			tt := testkit.New(t, func() {
				ui.Row().Style(s.Padding(8), s.Gap(6), s.Align(s.Center)).Children(func() {
					status.SessionRuntimeTag(nil, status.SessionRuntimeOptions{})
					status.SessionRuntimeTag(constRuntime(status.RuntimeAgent), status.SessionRuntimeOptions{})
					status.SessionRuntimeTag(constRuntime(status.RuntimeCLI), status.SessionRuntimeOptions{})
					status.SessionRuntimeTag(constRuntime(status.RuntimeExec), status.SessionRuntimeOptions{})
					status.SessionRuntimeTag(constRuntime(status.RuntimeShell), status.SessionRuntimeOptions{Profile: prop.Str("zsh")})
					status.SessionWorkerBadge(0, status.SessionWorkerBadgeOptions{Tone: constWorkerTone(status.SessionWorkerActive)})
					status.SessionWorkerBadge(-3, status.SessionWorkerBadgeOptions{Tone: constWorkerTone(status.SessionWorkerFamily)})
					status.SessionWorkerBadge(120, status.SessionWorkerBadgeOptions{Tone: constWorkerTone(status.SessionWorkerActive)})
					status.SessionWorkerBadge(12, status.SessionWorkerBadgeOptions{Tone: constWorkerTone(status.SessionWorkerFamily)})
					status.SessionRunningBadge(2, status.SessionRunningBadgeOptions{})
					status.SessionShellBadge(1, status.SessionShellBadgeOptions{})
					status.SessionWorktreeBadge("feat/nav", status.SessionWorktreeOptions{})
					status.SessionWorktreeBadge("", status.SessionWorktreeOptions{})
				})
			}, testkit.WithSize(520, 48))
			tt.SetLocale(locale.tag)
			tt.Frame()

			for _, text := range []string{"Agent", "CLI", "Exec", "zsh", "99+", "12", "2", "1"} {
				if !tt.HasText(text) {
					t.Errorf("%s: missing expected universal text %q", locale.tag, text)
				}
			}
			for _, label := range []string{
				locale.runtimePrefix + "Agent",
				locale.runtimePrefix + "CLI",
				locale.runtimePrefix + "Exec",
				locale.runtimePrefix + "zsh",
				locale.active120,
				locale.family12,
				locale.running2,
				locale.shell1,
			} {
				info, ok := tt.AccessByRole(ui.RoleGroup, label)
				if !ok || info.Focusable || info.Bounds.H != 18 {
					t.Errorf("%s: badge %q found=%v focusable=%v bounds=%+v", locale.tag, label, ok, info.Focusable, info.Bounds)
				}
			}
			for _, label := range []string{locale.wtBranch, locale.wtPlain} {
				info, ok := tt.AccessByRole(ui.RoleGroup, label)
				if !ok || info.Focusable || info.Bounds.W != 18 || info.Bounds.H != 18 {
					t.Errorf("%s: worktree badge %q found=%v bounds=%+v, want 18x18", locale.tag, label, ok, info.Bounds)
				}
			}
		})
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("appearance=%s/hc=%t", mode, hc), func(t *testing.T) {
				opts := theme.AppearanceOptions{Mode: mode, HighContrast: hc}
				tok := theme.ResolveOptions(opts, false)
				tt := testkit.New(t, func() {
					ui.Row().Style(s.Size(s.Fill), s.Padding(8), s.Gap(6), s.Background(tok.Surface.Canvas), s.Align(s.Center)).Children(func() {
						status.SessionRuntimeTag(constRuntime(status.RuntimeAgent), status.SessionRuntimeOptions{})
						status.SessionRuntimeTag(constRuntime(status.RuntimeCLI), status.SessionRuntimeOptions{})
						status.SessionRuntimeTag(constRuntime(status.RuntimeExec), status.SessionRuntimeOptions{})
						status.SessionRuntimeTag(constRuntime(status.RuntimeShell), status.SessionRuntimeOptions{Profile: prop.Str("pwsh")})
						status.SessionWorkerBadge(4, status.SessionWorkerBadgeOptions{Tone: constWorkerTone(status.SessionWorkerActive)})
						status.SessionWorkerBadge(4, status.SessionWorkerBadgeOptions{Tone: constWorkerTone(status.SessionWorkerFamily)})
						status.SessionRunningBadge(2, status.SessionRunningBadgeOptions{})
						status.SessionShellBadge(1, status.SessionShellBadgeOptions{})
						status.SessionWorktreeBadge("feat/nav", status.SessionWorktreeOptions{})
					})
				}, testkit.WithSize(460, 44), testkit.WithAppearanceOptions(opts))
				tt.SetLocale("en")
				tt.Frame()
				img := tt.Image()
				for _, tc := range []struct {
					name  string
					label string
					tone  theme.Tone
				}{
					{"Agent", "Runtime: Agent", tok.Accent.Blue},
					{"CLI", "Runtime: CLI", tok.Accent.Teal},
					{"Exec", "Runtime: Exec", tok.Accent.Amber},
					{"Shell", "Runtime: pwsh", tok.Status.Neutral},
					{"ActiveWorkers", "4 active background workers", tok.Accent.Purple},
					{"RunningSessions", "2 running sessions", tok.Status.Info},
					{"ActiveShells", "1 active shells", tok.Status.Neutral},
				} {
					info, ok := tt.AccessByRole(ui.RoleGroup, tc.label)
					if !ok {
						t.Fatalf("missing %s badge (%q)", tc.name, tc.label)
					}
					px := img.RGBAAt(int(info.Bounds.X)+2, int(info.Bounds.Y)+2)
					bg := s.RGB(px.R, px.G, px.B)
					if ratio := theme.ContrastRatio(tc.tone.Text, bg); ratio < theme.ContrastNormalText {
						t.Errorf("%s text contrast on composited surface = %.2f (< %.1f)", tc.name, ratio, theme.ContrastNormalText)
					}
					if mode == theme.AppearanceBlack {
						if ratio := theme.ContrastRatio(tc.tone.Border, tok.Surface.Canvas); ratio < theme.ContrastNonText {
							t.Errorf("%s OLED border contrast = %.2f (< %.1f)", tc.name, ratio, theme.ContrastNonText)
						}
					}
				}
				activeInfo, okA := tt.AccessByRole(ui.RoleGroup, "4 active background workers")
				familyInfo, okF := tt.AccessByRole(ui.RoleGroup, "4 total related workers")
				if !okA || !okF {
					t.Fatal("missing dual-tone worker badges")
				}
				if bytes.Equal(sessionStatusPixels(tt, activeInfo.Bounds), sessionStatusPixels(tt, familyInfo.Bounds)) {
					t.Fatal("active and family worker badges rendered identically")
				}
			})
		}
	}
}

func TestSessionBadgeTintInheritance(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, global := range []theme.Tint{{}, theme.TintPercent(0), theme.TintPercent(100)} {
			for _, local := range []theme.Tint{{}, theme.TintPercent(0), theme.TintPercent(100)} {
				for _, kind := range []string{"runtime", "worker", "running", "program"} {
					render := func(global, local theme.Tint) []byte {
						tintFn := func() theme.Tint { return local }
						tt := testkit.New(t, func() {
							ui.Row().Style(s.Size(s.Fill), s.Padding(4)).Children(func() {
								switch kind {
								case "runtime":
									status.SessionRuntimeTag(constRuntime(status.RuntimeAgent), status.SessionRuntimeOptions{Tint: tintFn})
								case "worker":
									status.SessionWorkerBadge(3, status.SessionWorkerBadgeOptions{Tone: constWorkerTone(status.SessionWorkerActive), Tint: tintFn})
								case "running":
									status.SessionRunningBadge(2, status.SessionRunningBadgeOptions{Tint: tintFn})
								case "program":
									status.SessionProgramTag("CLI", true)
								}
							})
						}, testkit.WithSize(100, 32), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: mode, Tint: global}))
						return bytes.Clone(tt.Image().Pix)
					}
					effective := local.Amount(global.Amount(.4))
					if kind == "program" {
						effective = global.Amount(.4)
					}
					explicit := theme.TintAmount(effective)
					if !bytes.Equal(render(global, local), render(explicit, explicit)) {
						t.Fatalf("%s %s global %v local %v", mode, kind, global, local)
					}
					if bytes.Equal(render(theme.TintPercent(0), theme.TintPercent(0)), render(theme.TintPercent(100), theme.TintPercent(100))) {
						t.Fatalf("%s %s tint endpoints are identical", mode, kind)
					}
				}
			}
		}
	}
}

func TestSessionStatusDotSemanticsAndSaturation(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			opts := theme.AppearanceOptions{Mode: mode}
			tok := theme.ResolveOptions(opts, false)

			renderDot := func(tone status.SessionTone, o status.SessionStatusOptions) ([]byte, string) {
				reduced := ui.NewSignal(true)
				tt := testkit.New(t, func() {
					ui.Box().Style(s.Size(s.Fill), s.Padding(6), s.Background(tok.Surface.Canvas), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						theme.WithReducedMotion(reduced, func() {
							status.SessionStatusDot(constTone(tone), o)
						})
					})
				}, testkit.WithSize(48, 32), testkit.WithAppearanceOptions(opts))
				tt.SetLocale("en")
				tt.Frame()
				info, ok := tt.AccessByRole(ui.RoleStatus, "")
				if !ok {
					t.Fatalf("missing status dot for %s %+v", tone, o)
				}
				return bytes.Clone(tt.Image().Pix), info.Name
			}

			idleFull, idleFullName := renderDot(status.SessionIdle, status.SessionStatusOptions{Semantics: status.SessionDotFull})
			hibFull, hibFullName := renderDot(status.SessionHibernated, status.SessionStatusOptions{Semantics: status.SessionDotFull})
			if bytes.Equal(idleFull, hibFull) {
				t.Fatalf("%s: full semantics collapsed idle and hibernated", mode)
			}
			idleFocused, idleFocusedName := renderDot(status.SessionIdle, status.SessionStatusOptions{Semantics: status.SessionDotFocused})
			hibFocused, hibFocusedName := renderDot(status.SessionHibernated, status.SessionStatusOptions{Semantics: status.SessionDotFocused})
			if !bytes.Equal(idleFocused, hibFocused) {
				t.Fatalf("%s: focused semantics did not unify idle and hibernated resting dots", mode)
			}
			if idleFocusedName != idleFullName || hibFocusedName != hibFullName || idleFocusedName == hibFocusedName {
				t.Fatalf("%s: focused semantics lost honest accessible labels: idle=%q hib=%q", mode, idleFocusedName, hibFocusedName)
			}
			runFull, _ := renderDot(status.SessionRunning, status.SessionStatusOptions{Semantics: status.SessionDotFull})
			runFocused, _ := renderDot(status.SessionRunning, status.SessionStatusOptions{Semantics: status.SessionDotFocused})
			if !bytes.Equal(runFull, runFocused) {
				t.Fatalf("%s: focused semantics altered active running dot", mode)
			}
			errFocused, _ := renderDot(status.SessionError, status.SessionStatusOptions{Semantics: status.SessionDotFocused})
			if bytes.Equal(errFocused, idleFocused) {
				t.Fatalf("%s: focused semantics quieted urgent error dot", mode)
			}

			runStd, _ := renderDot(status.SessionRunning, status.SessionStatusOptions{QueuePaused: prop.True, Saturation: status.SessionDotStandard})
			runSoft, _ := renderDot(status.SessionRunning, status.SessionStatusOptions{QueuePaused: prop.True, Saturation: status.SessionDotSoft})
			runMono, _ := renderDot(status.SessionRunning, status.SessionStatusOptions{QueuePaused: prop.True, Saturation: status.SessionDotMonochrome})
			if bytes.Equal(runStd, runSoft) || bytes.Equal(runSoft, runMono) || bytes.Equal(runStd, runMono) {
				t.Fatalf("%s: dot saturation modes did not produce distinct visual outputs", mode)
			}
			inkStd := status.SessionUnreadInk(tok.Native, status.SessionDotStandard)
			inkSoft := status.SessionUnreadInk(tok.Native, status.SessionDotSoft)
			inkMono := status.SessionUnreadInk(tok.Native, status.SessionDotMonochrome)
			if inkStd == inkSoft || inkSoft == inkMono || inkStd == inkMono {
				t.Fatalf("%s: SessionUnreadInk did not differentiate saturation modes", mode)
			}

			legacy, _ := renderDot(status.SessionInterrupting, status.SessionStatusOptions{Saturation: status.SessionDotMonochrome})
			active, _ := renderDot(status.SessionRunning, status.SessionStatusOptions{Saturation: status.SessionDotMonochrome})
			if !bytes.Equal(legacy, active) {
				t.Fatal("interrupting must use the active visual phase")
			}

			allTones := []status.SessionTone{
				status.SessionIdle, status.SessionRunning, status.SessionWaiting,
				status.SessionAgents, status.SessionUnread,
				status.SessionHibernated, status.SessionOffline, status.SessionUnknown,
				status.SessionError,
			}
			renders := make([][]byte, len(allTones))
			for i, tone := range allTones {
				renders[i], _ = renderDot(tone, status.SessionStatusOptions{
					Saturation: status.SessionDotMonochrome,
				})
			}
			for i := 0; i < len(allTones); i++ {
				for j := i + 1; j < len(allTones); j++ {
					if bytes.Equal(renders[i], renders[j]) {
						t.Fatalf("%s: monochrome reduced-motion tones %q and %q rendered identically", mode, allTones[i], allTones[j])
					}
				}
			}
		})
	}
}

func TestSessionDotPaintAvailability(t *testing.T) {
	for _, tone := range []status.SessionTone{status.SessionRunning, status.SessionInterrupting, status.SessionUnknown} {
		for _, saturation := range []status.SessionDotSaturation{status.SessionDotStandard, status.SessionDotMonochrome} {
			t.Run(fmt.Sprintf("%s/saturation=%d", tone, saturation), func(t *testing.T) {
				pauseSig := ui.NewSignal("")
				reduceSig := ui.NewSignal(true)
				topSig := ui.NewSignal[float32](0)
				tt := testkit.New(t, func() {
					ui.ScrollView().Style(s.Size(60, 40)).Disabled(func() bool { return pauseSig.Get() == "ancestor" }).Children(func() {
						theme.WithReducedMotion(reduceSig, func() {
							status.SessionStatusDot(constTone(tone), status.SessionStatusOptions{
								Saturation: saturation,
							}).Style(
								s.Position(s.Absolute),
								s.Dynamic(func() s.Attr { return s.Top(topSig.Get()) }),
							).Disabled(func() bool { return pauseSig.Get() == "dot" })
						})
					})
				}, testkit.WithSize(60, 40))

				for _, reason := range []string{"inactive", "hidden", "dot", "ancestor", "tangent"} {
					pauseSig.Set(reason)
					tt.SetWindowActive(reason != "inactive")
					tt.SetWindowHidden(reason == "hidden")
					if reason == "tangent" {
						if tone == status.SessionUnknown {
							topSig.Set(38)
						} else {
							topSig.Set(38.5)
						}
					}
					reduceSig.Set(true)
					tt.Frame()
					tt.Advance(50 * time.Millisecond)
					still := bytes.Clone(tt.Image().Pix)
					reduceSig.Set(false)
					tt.Frame()
					if tt.FrameRequested() || tt.Timers() != 0 {
						t.Errorf("%s: paused dot scheduled a frame (req=%t timers=%d)", reason, tt.FrameRequested(), tt.Timers())
					}
					if reason != "tangent" && reason != "hidden" && !bytes.Equal(still, tt.Image().Pix) {
						t.Errorf("%s: paused glyph differs from reduced motion", reason)
					}
					pauseSig.Set("")
					topSig.Set(0)
					tt.SetWindowHidden(false)
					tt.SetWindowActive(true)
					tt.Frame()
					if !tt.FrameRequested() && tt.Timers() == 0 {
						t.Errorf("%s: visible enabled dot did not resume", reason)
					}
				}
			})
		}
	}
}

func TestSessionUnreadTokenNativeParity(t *testing.T) {
	sats := []status.SessionDotSaturation{
		status.SessionDotStandard,
		status.SessionDotSoft,
		status.SessionDotMonochrome,
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			tok := theme.ResolveOptions(theme.AppearanceOptions{Mode: mode, HighContrast: hc}, false)
			if got, want := status.SessionUnreadColorForTokens(*tok), status.SessionUnreadColor(tok.Native); got != want {
				t.Fatalf("%s hc=%t SessionUnreadColorForTokens = %v, want %v", mode, hc, got, want)
			}
			for _, sat := range sats {
				if got, want := status.SessionUnreadInkForTokens(*tok, sat), status.SessionUnreadInk(tok.Native, sat); got != want {
					t.Fatalf("%s hc=%t sat=%d SessionUnreadInkForTokens = %v, want %v", mode, hc, sat, got, want)
				}
			}
		}
	}
}

func TestSessionWorkerFamilyBadgeMaxRemountAndCountReactive(t *testing.T) {
	countSig := ui.NewSignal(15)
	maxSig := ui.NewSignal(99)
	toneSig := ui.NewSignal(status.SessionWorkerFamily)

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Padding(12), s.Gap(12)).Children(func() {
			ui.DynamicOn(maxSig.Get, func(limit int) {
				status.SessionWorkerBadge(countSig.Get, status.SessionWorkerBadgeOptions{
					Tone: constWorkerTone(status.SessionWorkerFamily),
					Max:  limit,
				})
				status.SessionWorkerBadge(countSig.Get, status.SessionWorkerBadgeOptions{
					Tone: toneSig.Get,
					Max:  limit,
				})
			})
		})
	}, testkit.WithSize(240, 80), testkit.WithMode(theme.AppearanceDark))
	tt.SetLocale("en")

	if !slices.Contains(tt.Texts(), "15") || slices.Contains(tt.Texts(), "9+") {
		t.Fatalf("initial Family badge texts = %v, want 15", tt.Texts())
	}

	// Lower Max below current count: Family badges must switch to "9+".
	maxSig.Set(9)
	tt.Frame()
	if !slices.Contains(tt.Texts(), "9+") || slices.Contains(tt.Texts(), "15") {
		t.Fatalf("after Max -> 9: texts = %v, want 9+ without 15", tt.Texts())
	}
	// Accessible summary still reports exact count.
	if _, ok := tt.AccessByRole(ui.RoleGroup, "15 total related workers"); !ok {
		t.Fatal("Family badge lost exact accessible count after Max change")
	}

	// Raise Max above current count: must return to "15".
	maxSig.Set(20)
	tt.Frame()
	if !slices.Contains(tt.Texts(), "15") || slices.Contains(tt.Texts(), "9+") {
		t.Fatalf("after Max -> 20: texts = %v, want 15", tt.Texts())
	}

	// Non-positive Max falls back to default 99.
	maxSig.Set(0)
	countSig.Set(120)
	tt.Frame()
	if !slices.Contains(tt.Texts(), "99+") {
		t.Fatalf("after Max -> 0 with count 120: texts = %v, want 99+", tt.Texts())
	}
	tt.AssertClean()
}
