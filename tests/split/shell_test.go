package split_test

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestShellLayoutFloatingCardsAndIndependentWidths(t *testing.T) {
	navigation := ui.NewSignal(float32(220))
	tool := ui.NewSignal(float32(320))
	closed := ui.NewSignal(false)
	var a1, a2, b1, b2, c1, c2 ui.Element

	h := testkit.New(t, func() {
		size := ui.Current().Size()
		split.ShellLayout(split.ShellLayoutOptions{
			WidthFunc:       func() float32 { return size.Get().Width },
			NavigationWidth: navigation,
			ToolWidth:       tool,
			CardsClosedFunc: closed.Get,
		}, split.ShellLayoutSlots{
			NavigationRail: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&a1) },
			Navigation:     func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&a2) },
			Conversation:   func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&b1) },
			Cards:          func() { ui.Box().Style(s.Width(s.Fill), s.Height(180)).Ref(&b2) },
			Tool:           func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&c1) },
			ToolSwitch:     func() { ui.Box().Style(s.Width(120), s.Height(28)).Ref(&c2) },
		}).Style(s.Height(s.Fill))
	}, testkit.WithSize(1400, 720), testkit.WithMode(theme.AppearanceDark))
	h.Frame()

	bA1, bA2, bB1, bB2 := a1.Bounds(), a2.Bounds(), b1.Bounds(), b2.Bounds()
	_ = c1.Bounds()
	_ = c2.Bounds()
	if bA1.W+1 != 52 || bA1.H != 720 {
		t.Fatalf("A1 must stay fixed: %+v", bA1)
	}
	if bA2.Y != 0 || bA2.H != 720 {
		t.Fatalf("A2 must span full height to top: %+v", bA2)
	}
	if bB2.X <= bB1.X || bB2.X+bB2.W > bB1.X+bB1.W || bB2.Y < bB1.Y {
		t.Fatalf("B2 must float inside B1: B1=%+v, B2=%+v", bB1, bB2)
	}
	before := bB1
	closed.Set(true)
	h.Frame()
	if got := b1.Bounds(); got != before {
		t.Fatalf("hiding B2 changed B1: %+v -> %+v", before, got)
	}
	// Exercise both native rails by their geometric boundaries.
	for _, target := range []struct {
		x, delta float32
		first    bool
	}{
		{52 + 220, 30, true}, {1400 - 320, -40, false},
	} {
		h.Press(ui.Point{X: target.x, Y: 300}, 0)
		h.MoveTo(ui.Point{X: target.x + target.delta, Y: 300})
		h.Release(ui.Point{X: target.x + target.delta, Y: 300})
	}
	if navigation.Peek() != 250 || tool.Peek() != 360 {
		t.Fatalf("independent native widths: A2=%v C1=%v", navigation.Peek(), tool.Peek())
	}
	if a1.Bounds().W+1 != 52 {
		t.Fatal("resizing moved the fixed rail")
	}
}

func TestShellLayoutRetainsSlotsAndRecoveryControls(t *testing.T) {
	navigation := ui.NewSignal(float32(220))
	tool := ui.NewSignal(float32(320))
	pane := ui.NewSignal(split.WorkbenchAll)
	navClosed := ui.NewSignal(false)
	toolClosed := ui.NewSignal(false)
	var mounts [6]int
	var switchEl ui.Element

	h := testkit.New(t, func() {
		size := ui.Current().Size()
		slot := func(i int) func() {
			return func() {
				mounts[i]++
				ui.Box()
			}
		}
		split.ShellLayout(split.ShellLayoutOptions{
			WidthFunc:            func() float32 { return size.Get().Width },
			NavigationWidth:      navigation,
			ToolWidth:            tool,
			NavigationClosedFunc: navClosed.Get,
			ToolClosedFunc:       toolClosed.Get,
			PaneFunc:             pane.Get,
		}, split.ShellLayoutSlots{
			NavigationRail: slot(0), Navigation: slot(1), Conversation: slot(2), Cards: slot(3), Tool: slot(4),
			ToolSwitch: func() { slot(5)(); ui.Button("recover C1").Ref(&switchEl) },
		}).Style(s.Height(s.Fill))
	}, testkit.WithSize(1280, 720), testkit.WithMode(theme.AppearanceLight))

	for _, p := range []split.WorkbenchPane{split.WorkbenchTool, split.WorkbenchNavigation, split.WorkbenchConversation, split.WorkbenchAll} {
		pane.Set(p)
		navClosed.Set(true)
		toolClosed.Set(true)
		h.Resize(390, 600)
		h.Frame()
		if mounts != [6]int{1, 1, 1, 1, 1, 1} {
			t.Fatalf("presentation replaced an original slot parent: mounts=%v", mounts)
		}
		switchBounds := switchEl.Bounds()
		if _, ok := h.Find("recover C1"); !ok || switchBounds.X < 52 || switchBounds.X+switchBounds.W > 390 {
			t.Fatalf("C2 recovery must remain reachable: %+v", switchBounds)
		}
	}
	h.Resize(1280, 720)
	navClosed.Set(false)
	toolClosed.Set(false)
	h.Frame()
	if navigation.Peek() != 220 || tool.Peek() != 320 || mounts != [6]int{1, 1, 1, 1, 1, 1} {
		t.Fatal("compression or close/reopen changed saved widths or slot identities")
	}
}

func TestShellLayoutAllowsEmptySlots(t *testing.T) {
	navigation := ui.NewSignal(float32(220))
	tool := ui.NewSignal(float32(320))
	testkit.New(t, func() {
		split.ShellLayout(split.ShellLayoutOptions{
			Width:           900,
			NavigationWidth: navigation,
			ToolWidth:       tool,
		}, split.ShellLayoutSlots{}).Style(s.Height(500))
	}, testkit.WithSize(900, 500), testkit.WithMode(theme.AppearanceDark))
}

func TestShellDividersUseAppearanceHairline(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark}, {Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", options.Mode, options.HighContrast), func(t *testing.T) {
			tok := theme.ResolveOptions(options, false)
			navigation := ui.NewSignal(float32(220))
			tool := ui.NewSignal(float32(320))
			h := testkit.New(t, func() {
				split.ShellLayout(split.ShellLayoutOptions{
					Width:           900,
					NavigationWidth: navigation,
					ToolWidth:       tool,
				}, split.ShellLayoutSlots{
					TitleBar:   func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
					ToolSwitch: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
				}).Style(s.Height(200))
			}, testkit.WithSize(900, 200), testkit.WithAppearanceOptions(options))

			img := h.Image()
			seam := tok.Border.Hairline
			if tok.Mode == theme.AppearanceLight {
				seam = tok.Border.Subtle
			}
			composited := theme.Composite(seam, tok.Surface.Canvas)
			want := color.RGBA{R: composited.R, G: composited.G, B: composited.B, A: 255}
			// TitleBar bottom seam (y=33), A1 right seam (x=51, y=60), and ToolSwitch bottom seam (y=34+37=71).
			for _, pt := range [][2]int{{400, 33}, {51, 60}, {400, 71}} {
				got := img.RGBAAt(pt[0], pt[1])
				if max(absChannel(got.R, want.R), absChannel(got.G, want.G), absChannel(got.B, want.B)) > 1 || got.A != want.A {
					t.Fatalf("divider at %v = %v, want %v", pt, got, want)
				}
			}
		})
	}
}

func absChannel(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
