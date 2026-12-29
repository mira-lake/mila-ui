package shell_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/shell"
)

func TestShellSinglePanePaintAndInput(t *testing.T) {
	for _, initial := range []shell.Pane{shell.PaneNavigation, shell.PaneTool} {
		t.Run(map[shell.Pane]string{shell.PaneNavigation: "navigation", shell.PaneTool: "tool"}[initial], func(t *testing.T) {
			pane := ui.NewSignal(initial)
			saved := shell.Prefs{NavigationClosed: true, ToolClosed: true}
			prefs := ui.NewSignal(saved)
			var mounts [2]int
			var host ui.Element
			var clicked string
			slot := func(i int, label string, bg s.Color) func() {
				return func() {
					mounts[i]++
					ui.Box().Style(s.Size(s.Fill), s.Background(bg)).Focusable().Label(label).OnClick(func() { clicked = label })
				}
			}
			h := testkit.New(t, func() {
				shell.Layout(shell.Options{Width: 960, Pane: pane.Get, Prefs: prefs}, shell.Slots{
					NavigationRail: func() { ui.Box().Style(s.Size(s.Fill)).Focusable().Label("Rail") },
					Conversation:   func() { ui.Box().Style(s.Size(s.Fill)).Focusable().Label("Conversation") },
					Navigation:     slot(0, "Navigation", s.RGB(230, 20, 30)),
					Tool:           slot(1, "Tool", s.RGB(30, 20, 230)),
				}).Style(s.Height(400)).Ref(&host)
			}, testkit.WithSize(960, 400), testkit.WithReduceMotion(true))
			for _, p := range []shell.Pane{initial, shell.PaneAll, shell.PaneNavigation, shell.PaneTool, shell.PaneConversation, shell.PaneAll} {
				pane.Set(p)
				h.Frame()
				h.Frame()
				var want string
				var pixel color.RGBA
				switch p {
				case shell.PaneNavigation:
					want = "Navigation"
					pixel = color.RGBA{230, 20, 30, 255}
				case shell.PaneTool:
					want = "Tool"
					pixel = color.RGBA{30, 20, 230, 255}
				}
				if got := h.Image().RGBAAt(200, 200); want != "" && got != pixel {
					t.Errorf("pane %d pixel %v, want %v", p, got, pixel)
				}
				clicked = ""
				h.ClickAt(host.Bounds().Center())
				if clicked != want {
					t.Fatalf("pane %d clicked %q, want %q", p, clicked, want)
				}
				// Only the rail and the visible pane take focus. Walk back to
				// the rail so an extra stop on either side of the pane fails.
				h.MustFocus("Rail")
				visible := want
				if visible == "" {
					visible = "Conversation"
				}
				for _, target := range []string{visible, "Rail"} {
					h.Key(0, ui.KeyTab)
					if !h.Focused(target) {
						t.Fatalf("pane %d: expected Tab to focus %q", p, target)
					}
				}
				if prefs.Peek() != saved || mounts != [2]int{1, 1} {
					t.Fatalf("pane %d prefs=%+v mounts=%v", p, prefs.Peek(), mounts)
				}
			}
		})
	}
}

func TestShellCardsClipOverflow(t *testing.T) {
	var clicked string
	h := testkit.New(t, func() {
		shell.Layout(shell.Options{Width: 960, Pane: func() shell.Pane { return shell.PaneConversation }}, shell.Slots{
			Conversation: func() { ui.Box().Style(s.Size(s.Fill)).OnClick(func() { clicked = "conversation" }) },
			Cards: func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(800), s.Background(s.RGB(230, 20, 30))).OnClick(func() { clicked = "card" })
			},
		}).Style(s.Height(400))
	}, testkit.WithSize(960, 400), testkit.WithReduceMotion(true))
	img := h.Image()
	for _, pt := range []struct {
		y    int
		want string
	}{{335, "card"}, {336, "conversation"}, {380, "conversation"}} {
		if got := img.RGBAAt(800, pt.y); (got == color.RGBA{230, 20, 30, 255}) != (pt.want == "card") {
			t.Errorf("y=%d pixel=%v want %s", pt.y, got, pt.want)
		}
		clicked = ""
		h.ClickAt(ui.Point{X: 800, Y: float32(pt.y)})
		if clicked != pt.want {
			t.Errorf("y=%d clicked %q want %q", pt.y, clicked, pt.want)
		}
	}
}

func TestShellDragCollapseWhileHeld(t *testing.T) {
	for _, tc := range []struct {
		label       string
		end, sample int
		want        shell.Prefs
	}{
		{"Navigation divider", 80, 140, shell.Prefs{NavigationWidth: 220, ToolWidth: 340}},
		{"Tool divider", 940, 870, shell.Prefs{NavigationWidth: 280, ToolWidth: 220}},
	} {
		t.Run(tc.label, func(t *testing.T) {
			enabled := ui.NewSignal(true)
			prefs := ui.NewSignal(shell.Prefs{NavigationWidth: 280, ToolWidth: 340})
			var commits []shell.Prefs
			h := testkit.New(t, func() {
				shell.Layout(shell.Options{Width: 960, Prefs: prefs, NavigationMin: 220, ToolMin: 220, DragCollapse: enabled.Get, OnPrefsChange: func(p shell.Prefs) { commits = append(commits, p) }}, shell.Slots{}).Style(s.Height(400))
			}, testkit.WithSize(960, 400), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			r, ok := h.Find(tc.label)
			if !ok {
				t.Fatal("missing divider")
			}
			sample := func() color.RGBA { return h.Image().RGBAAt(tc.sample, 200) }
			plain := sample()
			end := ui.Point{X: float32(tc.end), Y: 200}
			h.Press(testkit.RectCenter(r), 0)
			h.MoveTo(end)
			warning := sample()
			if warning == plain {
				t.Fatal("missing warning")
			}
			for _, on := range []bool{false, true, false} {
				enabled.Set(on)
				h.Frame()
				want := plain
				if on {
					want = warning
				}
				if got := sample(); got != want {
					t.Errorf("enabled=%v tint %v want %v", on, got, want)
				}
			}
			h.Release(end)
			if len(commits) != 1 || commits[0] != tc.want || prefs.Peek() != tc.want {
				t.Fatalf("commits=%+v prefs=%+v want %+v", commits, prefs.Peek(), tc.want)
			}
		})
	}
}

func BenchmarkShellRefresh(b *testing.B) {
	for _, mode := range []string{"drag", "reveal"} {
		b.Run(mode, func(b *testing.B) {
			prefs := ui.NewSignal(shell.Prefs{NavigationWidth: 280, ToolWidth: 340})
			h := testkit.New(b, func() {
				shell.Layout(shell.Options{Width: 960, Prefs: prefs}, shell.Slots{}).Style(s.Height(400))
			}, testkit.WithSize(960, 400), testkit.WithReduceMotion(false))
			h.Frame()
			if mode == "drag" {
				h.Press(ui.Point{X: 332, Y: 200}, 0)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if mode == "drag" {
					h.MoveTo(ui.Point{X: float32(333 + i%32), Y: 200})
				} else {
					if i%8 == 0 {
						p := prefs.Peek()
						p.NavigationClosed = !p.NavigationClosed
						prefs.Set(p)
					}
					h.Frame()
				}
			}
			b.StopTimer()
			if mode == "drag" {
				h.Release(ui.Point{X: 332, Y: 200})
			}
		})
	}
}

func TestShellOpeningDividerPaint(t *testing.T) {
	prefs := ui.NewSignal(shell.Prefs{NavigationClosed: true, ToolClosed: true})
	h := testkit.New(t, func() {
		shell.Layout(shell.Options{Width: 960, Prefs: prefs}, shell.Slots{
			Navigation: func() { ui.Box().Style(s.Size(s.Fill)).Focusable().Label("Nav body") },
		}).Style(s.Height(400))
	}, testkit.WithSize(960, 400), testkit.WithReduceMotion(false))
	h.SetLocale("en")
	prefs.Set(shell.Prefs{ToolClosed: true})
	h.Frame()
	// During a reveal the gap paints the seam in place of the handle.
	divider := h.MustAccessNamed("Navigation divider")
	img := h.Image()
	x := int(divider.Bounds.Center().X)
	painted := false
	for dx := -2; dx <= 2; dx++ {
		if img.RGBAAt(x+dx, 200) != img.RGBAAt(400, 200) {
			painted = true
		}
	}
	if !painted {
		t.Errorf("divider at x=%d exposed before the seam was visible", x)
	}
	h.SettleFrames(20)
	h.MustAccessNamed("Navigation divider")
}

func TestShellDividerLocale(t *testing.T) {
	h := testkit.New(t, func() {
		shell.Layout(shell.Options{Width: 960, Prefs: ui.NewSignal(shell.Prefs{})}, shell.Slots{}).Style(s.Height(400))
	}, testkit.WithSize(960, 400))
	h.SetLocale("en")
	h.MustAccessNamed("Navigation divider")
	h.MustAccessNamed("Tool divider")
	h.SetLocale("zh-Hans")
	h.MustAccessNamed("导航分隔条")
	h.MustAccessNamed("工具分隔条")
}

func TestShellCardsShadow(t *testing.T) {
	h := testkit.New(t, func() {
		shell.Layout(shell.Options{Width: 960, Pane: func() shell.Pane { return shell.PaneConversation }}, shell.Slots{
			Cards: func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(100), s.Background(s.RGB(230, 20, 30)), s.Shadow(s.BoxShadow{Blur: 8, Color: s.RGB(0, 0, 0)}))
			},
		}).Style(s.Height(400))
	}, testkit.WithSize(960, 400))
	img := h.Image()
	for _, pt := range [][2]int{{800, 15}, {663, 80}, {800, 117}} {
		if img.RGBAAt(pt[0], pt[1]) == img.RGBAAt(200, 200) {
			t.Errorf("missing card shadow at %v", pt)
		}
	}
}

func TestPaneReleaseAfterReopen(t *testing.T) {
	for _, slot := range []string{"navigation", "tool", "conversation", "cards"} {
		t.Run(slot, func(t *testing.T) {
			closed := ui.NewSignal(false)
			calls := 0
			run := func() { ui.Button("Run").OnClick(func() { calls++ }) }
			var slots shell.Slots
			opts := shell.Options{Width: 960}
			switch slot {
			case "navigation":
				slots.Navigation = run
				opts.NavigationClosed = closed.Get
			case "tool":
				slots.Tool = run
				opts.ToolClosed = closed.Get
			case "conversation":
				slots.Conversation = run
				opts.Pane = func() shell.Pane {
					if closed.Get() {
						return shell.PaneNavigation
					}
					return shell.PaneConversation
				}
			case "cards":
				slots.Cards = run
				opts.CardsClosed = closed.Get
			}
			h := testkit.New(t, func() { shell.Layout(opts, slots).Style(s.Height(400)) }, testkit.WithSize(960, 400), testkit.WithReduceMotion(true))
			p := h.MustAccessByRole(ui.RoleButton, "Run").Bounds.Center()
			h.Press(p, 0)
			closed.Set(true)
			h.Frame()
			closed.Set(false)
			h.Frame()
			h.Release(p)
			if calls != 0 {
				t.Fatal("reopened pane received stale click")
			}
			h.ClickAt(p)
			if calls != 1 {
				t.Fatal("fresh click did not reach reopened pane")
			}
		})
	}
}

func TestClosingPaneRetainsButtonTint(t *testing.T) {
	closed := ui.NewSignal(false)
	var run ui.Element
	h := testkit.New(t, func() {
		shell.Layout(shell.Options{Width: 960, NavigationClosed: closed.Get}, shell.Slots{Navigation: func() {
			run = button.Button("Run", button.Options{Style: button.Style{Variant: button.Primary}}).Style(s.Size(120, 32))
		}}).Style(s.Height(400))
	}, testkit.WithMode(theme.AppearanceLight), testkit.WithSize(960, 400), testkit.WithReduceMotion(false))
	h.SettleFrames(20)
	r := run.Bounds()
	closed.Set(true)
	h.Frame()
	img := h.Image()
	tint := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			pixel := img.RGBAAt(x, y)
			tint += int(pixel.B) - int(pixel.R)
		}
	}
	if tint <= 0 {
		t.Errorf("closing pane lost primary tint: %d in %v, now %v", tint, r, run.Bounds())
	}
}
