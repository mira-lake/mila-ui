package session_test

import (
	"bytes"
	"fmt"
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
)

func constTone(t session.Tone) func() session.Tone {
	return func() session.Tone { return t }
}

func constRuntime(k session.RuntimeKind) func() session.RuntimeKind {
	return func() session.RuntimeKind { return k }
}

func constWorkerTone(t session.WorkerBadgeTone) func() session.WorkerBadgeTone {
	return func() session.WorkerBadgeTone { return t }
}

func TestSessionStatusNamesGeometryAndIndependentUnread(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, locale := range []string{"zh-Hans", "en"} {
			toneSig := ui.NewSignal(session.Running)
			unreadSig := ui.NewSignal(false)
			reduced := ui.NewSignal(true)
			var label string
			tt := testkit.New(t, func() {
				ui.Effect(func() {
					label = session.StatusText(toneSig.Get())
				})
				theme.WithReducedMotion(reduced, func() {
					ui.Row().Style(s.Padding(12), s.Gap(12), s.Align(s.Center)).Children(func() {
						session.ProgramTag("Codex", unreadSig)
						session.StatusDot(toneSig.Get, session.StatusOptions{
							Unread: unreadSig.Get,
						})
					})
				})
			}, testkit.WithSize(240, 80), testkit.WithMode(mode))
			tt.SetLocale(locale)
			tt.Frame()

			var slot ui.Rect
			images := map[session.Tone][]byte{}
			allTones := []session.Tone{
				session.Running, session.Waiting, session.Interrupting,
				session.Agents, session.Unread, session.Idle,
				session.Hibernated, session.Offline, session.Error,
				session.Unknown, "", "future",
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
			if bytes.Equal(images[session.Hibernated], images[session.Offline]) ||
				bytes.Equal(images[session.Hibernated], images[session.Unknown]) ||
				bytes.Equal(images[session.Unknown], images[session.Offline]) ||
				bytes.Equal(images[session.Waiting], images[session.Interrupting]) {
				t.Fatal("hibernated/released/unknown or waiting/interrupt-pending lost their static shape distinction")
			}
			if !bytes.Equal(images[""], images[session.Unknown]) || !bytes.Equal(images["future"], images[session.Unknown]) {
				t.Fatal("an absent or unsupported observation became known idle")
			}
			toneSig.Set(session.Running)
			tt.Frame()
			before := append([]byte(nil), tt.Image().Pix...)
			unreadSig.Set(true)
			tt.Frame()
			if !bytes.Equal(images[session.Running], sessionStatusPixels(tt, slot)) || bytes.Equal(before, tt.Image().Pix) {
				t.Fatal("unread replaced the running dot or failed to change the independent program tag")
			}
			if toneSig.Peek() != session.Running || !unreadSig.Peek() {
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
			tone   session.Tone
			unread bool
			paused bool
		}{
			{session.Idle, true, false},
			{session.Unread, false, false},
			{session.Running, true, true},
			{session.Hibernated, true, true},
			{session.Unknown, true, false},
			{session.Idle, false, true},
			{session.Idle, false, false},
		} {
			reduced := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				theme.WithReducedMotion(reduced, func() {
					session.StatusDot(constTone(observation.tone), session.StatusOptions{
						Unread:      prop.Flag(observation.unread),
						QueuePaused: prop.Flag(observation.paused),
						Label:       prop.Str("Review"),
					})
				})
			}, testkit.WithSize(60, 40))
			tt.SetLocale(locale.tag)
			tt.Frame()
			want := "Review"
			if observation.unread || observation.tone == session.Unread {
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
		for _, tone := range []session.Tone{
			session.Running, session.Agents, session.Unread,
			session.Idle, session.Hibernated, session.Unknown, session.Error,
		} {
			t.Run(fmt.Sprintf("dir=%v/%s", dir, tone), func(t *testing.T) {
				pausedSig := ui.NewSignal(false)
				reduced := ui.NewSignal(true)
				tt := testkit.New(t, func() {
					ui.Box().Style(s.Size(s.Fill), s.Padding(8)).Children(func() {
						theme.WithReducedMotion(reduced, func() {
							session.StatusDot(constTone(tone), session.StatusOptions{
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
	for _, tone := range []session.Tone{session.Running, session.Interrupting, session.Unknown} {
		t.Run(string(tone), func(t *testing.T) {
			visibleSig := ui.NewSignal(true)
			unreadSig := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				ui.Show(visibleSig, func() {
					session.StatusDot(constTone(tone), session.StatusOptions{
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
	for _, tone := range []session.Tone{session.Hibernated, session.Offline, session.Idle} {
		tt := testkit.New(t, func() {
			session.StatusDot(constTone(tone), session.StatusOptions{})
		}, testkit.WithSize(60, 40))
		tt.Advance(time.Second)
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("static tone %s unexpectedly requested animation frames", tone)
		}
	}
	for _, tone := range []session.Tone{session.Interrupting, session.Unknown} {
		for _, system := range []bool{false, true} {
			scoped := ui.NewSignal(!system)
			tt := testkit.New(t, func() {
				theme.WithReducedMotion(scoped, func() {
					session.StatusDot(constTone(tone), session.StatusOptions{})
				})
			}, testkit.WithSize(60, 40), testkit.WithReduceMotion(system))
			before := append([]byte(nil), tt.Image().Pix...)
			tt.Advance(time.Second)
			if !bytes.Equal(before, tt.Image().Pix) || tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("reduced motion was ignored for %s (system=%v)", tone, system)
			}
		}
	}
	for _, tone := range []session.Tone{session.Running, session.Unknown} {
		offscreen := testkit.New(t, func() {
			ui.ScrollView().Style(s.Size(60, 40)).Children(func() {
				ui.Box().Style(s.Height(200), s.NoShrink(true))
				session.StatusDot(constTone(tone), session.StatusOptions{})
			})
		}, testkit.WithSize(60, 40))
		offscreen.Advance(time.Second)
		if offscreen.FrameRequested() || offscreen.Timers() != 0 {
			t.Fatalf("an offscreen %s status marker kept requesting frames", tone)
		}
	}
}

func TestSessionStatusMinimalWorkerPulseSettles(t *testing.T) {
	tone := ui.NewSignal(session.Agents)
	tt := testkit.New(t, func() {
		session.StatusDot(tone.Get, session.StatusOptions{Semantics: session.DotMinimal})
	}, testkit.WithSize(60, 40))
	before := bytes.Clone(tt.Image().Pix)
	tt.Advance(550 * time.Millisecond)
	if bytes.Equal(before, tt.Image().Pix) {
		tt.Advance(550 * time.Millisecond)
	}
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("missing minimal worker pulse")
	}
	tone.Set(session.Idle)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("resting row kept the worker animation alive")
	}
}

func TestSessionStatusClippedMotionSettlesAndResumes(t *testing.T) {
	for _, tone := range []session.Tone{session.Running, session.Interrupting, session.Unknown} {
		t.Run(string(tone), func(t *testing.T) {
			spacerSig := ui.NewSignal[float32](41)
			tt := testkit.New(t, func() {
				ui.ScrollView().Style(s.Size(60, 40)).Children(func() {
					ui.Box().Style(s.NoShrink(true), s.Dynamic(func() s.Attr { return s.Height(spacerSig.Get()) }))
					session.StatusDot(constTone(tone), session.StatusOptions{})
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
					session session.Tone
					mark    s.Color
				}{
					{session.Idle, tok.Border.Control},
					{session.Running, tok.Status.Info.Mark},
					{session.Waiting, tok.Status.Warning.Mark},
					{session.Agents, tok.Accent.Purple.Mark},
					{session.Unread, tok.Accent.Green.Mark},
					{session.Error, tok.Status.Danger.Mark},
				}
				reduced := ui.NewSignal(true)
				tt := testkit.New(t, func() {
					theme.WithReducedMotion(reduced, func() {
						ui.Row().Style(s.Size(s.Fill), s.Padding(8), s.Gap(6), s.Background(tok.Surface.Canvas)).Children(func() {
							for _, tc := range cases {
								session.StatusDot(constTone(tc.session), session.StatusOptions{Label: prop.Str(string(tc.session))})
							}
							session.ProgramTag("Program", true).Label("Program tag")
							ui.Box().Style(s.Size(10, 18), s.Background(tok.TintTone(tok.Accent.Green, theme.Tint{}).Surface)).Label("Unread swatch")
						})
					}).Style(s.Size(s.Fill))
				}, testkit.WithSize(200, 48), testkit.WithAppearanceOptions(opts))
				tt.SetLocale("en")
				tt.Frame()
				img := tt.Image()
				for _, tc := range cases {
					label := string(tc.session)
					if tc.session == session.Unread {
						label += " · Unread replies"
					}
					node, ok := tt.AccessByRole(ui.RoleStatus, label)
					if !ok {
						t.Fatalf("missing %s status", tc.session)
					}
					b := node.Bounds
					mark := tc.mark
					if tc.session == session.Idle && mode != theme.AppearanceLight {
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

func TestSessionIconBadgesHaveOneSurface(t *testing.T) {
	for _, tc := range []struct {
		name  string
		icon  *ui.SVG
		build func() ui.Element
	}{
		{"shell", icons.Terminal(), func() ui.Element { return session.ShellBadge(1, session.ShellBadgeOptions{}) }},
		{"family", icons.Network(), func() ui.Element {
			return session.WorkerBadge(1, session.WorkerBadgeOptions{Tone: constWorkerTone(session.WorkerFamily)})
		}},
		{"worktree", icons.GitBranch(), func() ui.Element { return session.WorktreeBadge("main", session.WorktreeOptions{}) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got, want ui.Element
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Align(s.Start), s.Gap(4)).Children(func() {
					got = tc.build()
					o := badge.Options{Icon: func() *ui.SVG { return tc.icon }, Subtle: true, Tone: func() badge.Tone { return badge.Neutral }}
					if tc.name == "worktree" {
						want = badge.Badge(o)
					} else {
						want = badge.Count(1, o)
					}
				})
			}, testkit.WithSize(100, 60), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			tt.Frame()
			if got.Bounds().H != 18 || !bytes.Equal(sessionStatusPixels(tt, got.Bounds()), sessionStatusPixels(tt, want.Bounds())) {
				t.Errorf("session badge should preserve the single neutral badge surface: got %v, want %v", got.Bounds(), want.Bounds())
			}
		})
	}
}

func TestSessionRuntimeWorkerAndWorktreeBadges(t *testing.T) {
	if got := session.RuntimeText(session.RuntimeAgent, ""); got != "Agent" {
		t.Fatalf("RuntimeAgent = %q, want Agent", got)
	}
	if got := session.RuntimeText(session.RuntimeCLI, ""); got != "CLI" {
		t.Fatalf("RuntimeCLI = %q, want CLI", got)
	}
	if got := session.RuntimeText(session.RuntimeExec, ""); got != "Exec" {
		t.Fatalf("RuntimeExec = %q, want Exec", got)
	}
	if got := session.RuntimeText(session.RuntimeShell, " pwsh "); got != "pwsh" {
		t.Fatalf("RuntimeShell profile = %q, want pwsh", got)
	}
	if got := session.RuntimeText(session.RuntimeShell, ""); got != "Shell" {
		t.Fatalf("RuntimeShell default = %q, want Shell", got)
	}
	if got := session.RuntimeText("", ""); got != "" {
		t.Fatalf("empty runtime = %q, want empty", got)
	}
	if got := session.RuntimeText("future", "zsh"); got != "" {
		t.Fatalf("unrecognized runtime = %q, want empty", got)
	}

	// Verify empty/unrecognized runtime kinds and non-positive worker counts
	// produce zero accessibility nodes and zero layout width or flex gap.
	hiddenTT := testkit.New(t, func() {
		ui.Row().Style(s.Padding(8), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Size(10, 10)).Role(ui.RoleRegion).Label("before")
			session.RuntimeTag(nil, session.RuntimeOptions{})
			session.RuntimeTag(constRuntime("future"), session.RuntimeOptions{Profile: prop.Str("zsh")})
			session.WorkerBadge(0, session.WorkerBadgeOptions{Tone: constWorkerTone(session.WorkerActive)})
			session.WorkerBadge(-3, session.WorkerBadgeOptions{Tone: constWorkerTone(session.WorkerFamily)})
			session.RunningBadge(0, session.RunningBadgeOptions{})
			session.ShellBadge(-1, session.ShellBadgeOptions{})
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
		{"zh-Hans", "运行类型：", "120 个活跃子助手", "累计 12 个子助手", "2 个运行中会话", "1 个活跃终端", "Worktree：feat/nav", "独立 Worktree 会话"},
		{"en", "Runtime: ", "120 active subagents", "12 total subagents", "2 running sessions", "1 active shell", "Worktree: feat/nav", "Standalone worktree session"},
	} {
		t.Run(locale.tag, func(t *testing.T) {
			tt := testkit.New(t, func() {
				ui.Row().Style(s.Padding(8), s.Gap(6), s.Align(s.Center)).Children(func() {
					session.RuntimeTag(nil, session.RuntimeOptions{})
					session.RuntimeTag(constRuntime(session.RuntimeAgent), session.RuntimeOptions{})
					session.RuntimeTag(constRuntime(session.RuntimeCLI), session.RuntimeOptions{})
					session.RuntimeTag(constRuntime(session.RuntimeExec), session.RuntimeOptions{})
					session.RuntimeTag(constRuntime(session.RuntimeShell), session.RuntimeOptions{Profile: prop.Str("zsh")})
					session.WorkerBadge(0, session.WorkerBadgeOptions{Tone: constWorkerTone(session.WorkerActive)})
					session.WorkerBadge(-3, session.WorkerBadgeOptions{Tone: constWorkerTone(session.WorkerFamily)})
					session.WorkerBadge(120, session.WorkerBadgeOptions{Tone: constWorkerTone(session.WorkerActive)})
					session.WorkerBadge(12, session.WorkerBadgeOptions{Tone: constWorkerTone(session.WorkerFamily)})
					session.RunningBadge(2, session.RunningBadgeOptions{})
					session.ShellBadge(1, session.ShellBadgeOptions{})
					session.WorktreeBadge("feat/nav", session.WorktreeOptions{})
					session.WorktreeBadge("", session.WorktreeOptions{})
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
						session.RuntimeTag(constRuntime(session.RuntimeAgent), session.RuntimeOptions{})
						session.RuntimeTag(constRuntime(session.RuntimeCLI), session.RuntimeOptions{})
						session.RuntimeTag(constRuntime(session.RuntimeExec), session.RuntimeOptions{})
						session.RuntimeTag(constRuntime(session.RuntimeShell), session.RuntimeOptions{Profile: prop.Str("pwsh")})
						session.WorkerBadge(4, session.WorkerBadgeOptions{Tone: constWorkerTone(session.WorkerActive)})
						session.WorkerBadge(4, session.WorkerBadgeOptions{Tone: constWorkerTone(session.WorkerFamily)})
						session.RunningBadge(2, session.RunningBadgeOptions{})
						session.ShellBadge(1, session.ShellBadgeOptions{})
						session.WorktreeBadge("feat/nav", session.WorktreeOptions{})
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
					{"ActiveWorkers", "4 active subagents", tok.Accent.Purple},
					{"RunningSessions", "2 running sessions", tok.Status.Info},
					{"ActiveShells", "1 active shell", tok.Status.Neutral},
				} {
					info, ok := tt.AccessByRole(ui.RoleGroup, tc.label)
					if !ok {
						t.Fatalf("missing %s badge (%q)", tc.name, tc.label)
					}
					// Sample the flat fill above the label, clear of the rounded border.
					px := img.RGBAAt(int(info.Bounds.Center().X), int(info.Bounds.Y)+2)
					bg := s.RGB(px.R, px.G, px.B)
					tone := tok.TintTone(tc.tone, theme.Tint{})
					if ratio := theme.ContrastRatio(tone.Text, bg); ratio < theme.ContrastNormalText {
						t.Errorf("%s text contrast on composited surface = %.2f (< %.1f)", tc.name, ratio, theme.ContrastNormalText)
					}
					if mode == theme.AppearanceBlack {
						if ratio := theme.ContrastRatio(tone.Border, tok.Surface.Canvas); ratio < theme.ContrastNonText {
							t.Errorf("%s OLED border contrast = %.2f (< %.1f)", tc.name, ratio, theme.ContrastNonText)
						}
					}
				}
				activeInfo, okA := tt.AccessByRole(ui.RoleGroup, "4 active subagents")
				familyInfo, okF := tt.AccessByRole(ui.RoleGroup, "4 total subagents")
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

func TestRuntimeTagUsesTintedTextOnTintedSurface(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		opts := theme.AppearanceOptions{Mode: mode}
		tok := theme.ResolveOptions(opts, false)
		tone := tok.TintTone(tok.Accent.Teal, theme.Tint{})
		useReference := ui.NewSignal(false)
		h := testkit.New(t, func() {
			session.RuntimeTag(constRuntime(session.RuntimeCLI), session.RuntimeOptions{}).
				Style(s.When(useReference, s.TextColor(tone.Text)))
		}, testkit.WithAppearanceOptions(opts), testkit.WithSize(100, 32))
		before := h.Image()
		useReference.Set(true)
		h.Frame()
		if !testkit.ImagesEqual(before, h.Image()) {
			t.Errorf("%s: runtime tag did not use the text role paired with its tinted surface", mode)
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
									session.RuntimeTag(constRuntime(session.RuntimeAgent), session.RuntimeOptions{Tint: tintFn})
								case "worker":
									session.WorkerBadge(3, session.WorkerBadgeOptions{Tone: constWorkerTone(session.WorkerActive), Tint: tintFn})
								case "running":
									session.RunningBadge(2, session.RunningBadgeOptions{Tint: tintFn})
								case "program":
									session.ProgramTag("CLI", true)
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

			renderDot := func(tone session.Tone, o session.StatusOptions) ([]byte, string) {
				reduced := ui.NewSignal(true)
				tt := testkit.New(t, func() {
					ui.Box().Style(s.Size(s.Fill), s.Padding(6), s.Background(tok.Surface.Canvas), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						theme.WithReducedMotion(reduced, func() {
							session.StatusDot(constTone(tone), o)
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

			idleFull, idleFullName := renderDot(session.Idle, session.StatusOptions{Semantics: session.DotFull})
			hibFull, hibFullName := renderDot(session.Hibernated, session.StatusOptions{Semantics: session.DotFull})
			if bytes.Equal(idleFull, hibFull) {
				t.Fatalf("%s: full semantics collapsed idle and hibernated", mode)
			}
			if idleFullName == hibFullName {
				t.Fatal("idle and hibernated labels must remain distinct")
			}
			minimal := session.StatusOptions{Semantics: session.DotMinimal, ReservePauseSlot: true}
			blank, name := renderDot(session.Idle, minimal)
			if name != idleFullName || bytes.Equal(blank, idleFull) {
				t.Fatal("minimal mode must clear the resting mark but keep its name")
			}
			for i := 4; i < len(blank); i += 4 {
				if !bytes.Equal(blank[i:i+4], blank[:4]) {
					t.Fatal("resting mark painted in minimal mode")
				}
			}
			for _, tone := range []session.Tone{session.Hibernated, session.Offline, session.Unread} {
				quiet, label := renderDot(tone, minimal)
				_, full := renderDot(tone, session.StatusOptions{})
				if !bytes.Equal(quiet, blank) || label != full {
					t.Fatalf("minimal %s: pixels or label changed, got %q, want %q", tone, label, full)
				}
			}
			neutral, _ := renderDot(session.Running, minimal)
			colored, _ := renderDot(session.Running, session.StatusOptions{ReservePauseSlot: true})
			if bytes.Equal(neutral, colored) {
				t.Fatal("minimal activity still uses the full color mark")
			}
			for _, sat := range []session.DotSaturation{session.DotStandard, session.DotSoft, session.DotMonochrome} {
				minimal.Saturation = sat
				run, runLabel := renderDot(session.Running, minimal)
				background, agentLabel := renderDot(session.Agents, minimal)
				if !bytes.Equal(run, neutral) || !bytes.Equal(run, background) || runLabel == agentLabel {
					t.Fatal("active marks should match without conflating labels")
				}
				marks := [][]byte{blank}
				for _, tone := range []session.Tone{session.Running, session.Waiting, session.Error, session.Unknown} {
					pixels, _ := renderDot(tone, minimal)
					for _, prior := range marks {
						if bytes.Equal(pixels, prior) {
							t.Fatalf("indistinct minimal %s at saturation %d", tone, sat)
						}
					}
					marks = append(marks, pixels)
				}
			}
			minimal.Saturation = session.DotStandard
			minimal.QueuePaused, minimal.Unread = prop.True, prop.True
			paused, label := renderDot(session.Idle, minimal)
			if bytes.Equal(paused, blank) || !strings.Contains(strings.ToLower(label), "paused") || !strings.Contains(strings.ToLower(label), "unread") {
				t.Fatalf("lost pause or unread in minimal mode: %q", label)
			}

			runStd, _ := renderDot(session.Running, session.StatusOptions{QueuePaused: prop.True, Saturation: session.DotStandard})
			runSoft, _ := renderDot(session.Running, session.StatusOptions{QueuePaused: prop.True, Saturation: session.DotSoft})
			runMono, _ := renderDot(session.Running, session.StatusOptions{QueuePaused: prop.True, Saturation: session.DotMonochrome})
			if bytes.Equal(runStd, runSoft) || bytes.Equal(runSoft, runMono) || bytes.Equal(runStd, runMono) {
				t.Fatalf("%s: dot saturation modes did not produce distinct visual outputs", mode)
			}
			inkStd := session.UnreadInk(tok, session.DotStandard)
			inkSoft := session.UnreadInk(tok, session.DotSoft)
			inkMono := session.UnreadInk(tok, session.DotMonochrome)
			if inkStd == inkSoft || inkSoft == inkMono || inkStd == inkMono {
				t.Fatalf("%s: UnreadInk did not differentiate saturation modes", mode)
			}

			legacy, _ := renderDot(session.Interrupting, session.StatusOptions{Saturation: session.DotMonochrome})
			active, _ := renderDot(session.Running, session.StatusOptions{Saturation: session.DotMonochrome})
			if !bytes.Equal(legacy, active) {
				t.Fatal("interrupting must use the active visual phase")
			}

			allTones := []session.Tone{
				session.Idle, session.Running, session.Waiting,
				session.Agents, session.Unread,
				session.Hibernated, session.Offline, session.Unknown,
				session.Error,
			}
			renders := make([][]byte, len(allTones))
			for i, tone := range allTones {
				renders[i], _ = renderDot(tone, session.StatusOptions{
					Saturation: session.DotMonochrome,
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
	for _, tone := range []session.Tone{session.Running, session.Interrupting, session.Unknown} {
		for _, saturation := range []session.DotSaturation{session.DotStandard, session.DotMonochrome} {
			t.Run(fmt.Sprintf("%s/saturation=%d", tone, saturation), func(t *testing.T) {
				pauseSig := ui.NewSignal("")
				reduceSig := ui.NewSignal(true)
				topSig := ui.NewSignal[float32](0)
				tt := testkit.New(t, func() {
					ui.ScrollView().Style(s.Size(60, 40)).Disabled(func() bool { return pauseSig.Get() == "ancestor" }).Children(func() {
						theme.WithReducedMotion(reduceSig, func() {
							session.StatusDot(constTone(tone), session.StatusOptions{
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
						if tone == session.Unknown {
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
	sats := []session.DotSaturation{
		session.DotStandard,
		session.DotSoft,
		session.DotMonochrome,
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			tok := theme.ResolveOptions(theme.AppearanceOptions{Mode: mode, HighContrast: hc}, false)
			if got, want := session.UnreadColor(tok), session.UnreadColor(theme.TokensPtrFor(tok.Native)); got != want {
				t.Fatalf("%s hc=%t UnreadColor = %v, want %v", mode, hc, got, want)
			}
			for _, sat := range sats {
				if got, want := session.UnreadInk(tok, sat), session.UnreadInk(theme.TokensPtrFor(tok.Native), sat); got != want {
					t.Fatalf("%s hc=%t sat=%d UnreadInk = %v, want %v", mode, hc, sat, got, want)
				}
			}
		}
	}
}

func TestSessionWorkerFamilyBadgeMaxRemountAndCountReactive(t *testing.T) {
	countSig := ui.NewSignal(15)
	maxSig := ui.NewSignal(99)
	toneSig := ui.NewSignal(session.WorkerFamily)

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Padding(12), s.Gap(12)).Children(func() {
			ui.DynamicOn(maxSig.Get, func(limit int) {
				session.WorkerBadge(countSig.Get, session.WorkerBadgeOptions{
					Tone: constWorkerTone(session.WorkerFamily),
					Max:  limit,
				})
				session.WorkerBadge(countSig.Get, session.WorkerBadgeOptions{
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
	if _, ok := tt.AccessByRole(ui.RoleGroup, "15 total subagents"); !ok {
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

func TestRunningBadgeSharesTint(t *testing.T) {
	tint := ui.NewSignal(theme.TintPercent(30))
	reads := 0
	h := testkit.New(t, func() {
		session.RunningBadge(3, session.RunningBadgeOptions{Tint: func() theme.Tint { reads++; return tint.Get() }})
	}, testkit.WithMode(theme.AppearanceLight))
	for i := 1; i <= 10; i++ {
		reads = 0
		tint.Set(theme.TintPercent(float32(i)))
		h.Frame()
		if reads != 1 {
			t.Fatalf("tint reads per change = %d", reads)
		}
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack, theme.AppearanceLight} {
		reads = 0
		h.SetMode(mode)
		h.Frame()
		if reads != 1 {
			t.Fatalf("tint reads after mode %v = %d", mode, reads)
		}
	}
}

func BenchmarkRunningBadgeTint(b *testing.B) {
	tint := ui.NewSignal(theme.TintPercent(30))
	reads := 0
	h := testkit.New(b, func() {
		session.RunningBadge(3, session.RunningBadgeOptions{Tint: func() theme.Tint { reads++; return tint.Get() }})
	}, testkit.WithSize(100, 50))
	reads = 0
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tint.Set(theme.TintPercent(float32(i%90 + 1)))
		h.Frame()
	}
	b.ReportMetric(float64(reads)/float64(b.N), "reads/op")
}

func TestAsyncStatusDot(t *testing.T) {
	var src *ui.AsyncSource[session.Tone]
	h := testkit.New(t, func() {
		input, supply := ui.NewAsyncSource[session.Tone]()
		src = supply
		session.StatusDot(input.Get, session.StatusOptions{})
	}, testkit.WithReduceMotion(true))
	h.Frame()
	before := bytes.Clone(h.Image().Pix)
	src.Resolve(session.Error)
	h.Frame()
	if bytes.Equal(before, h.Image().Pix) {
		t.Fatal("first resolved input did not repaint")
	}
}

func TestAsyncCountDot(t *testing.T) {
	var src *ui.AsyncSource[theme.Tint]
	h := testkit.New(t, func() {
		input, supply := ui.NewAsyncSource[theme.Tint]()
		src = supply
		session.RunningBadge(3, session.RunningBadgeOptions{Tint: input.Get})
	}, testkit.WithSize(100, 50))
	h.Frame()
	src.Resolve(theme.TintPercent(30))
	h.Frame()
	first := bytes.Clone(h.Image().Pix)
	src.Resolve(theme.TintPercent(80))
	h.Frame()
	src.Resolve(theme.TintPercent(30))
	h.Frame()
	if !bytes.Equal(first, h.Image().Pix) {
		t.Fatal("first badge tint differs")
	}
}
