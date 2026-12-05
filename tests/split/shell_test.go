package split_test

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestShellLayoutFloatingCardsAndIndependentWidths(t *testing.T) {
	navigation, tool := float32(220), float32(320)
	closed := false
	var a1, a2, b1, b2, c1, c2 ui.Handle
	var bounds [6]ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		w, _ := c.Size()
		split.ShellLayout(c, split.ShellLayoutOptions{Width: w, NavigationWidth: &navigation, ToolWidth: &tool, CardsClosed: closed}, split.ShellLayoutSlots{
			NavigationRail: func() { ui.Box(c).Fill().Bind(&a1) },
			Navigation:     func() { ui.Box(c).Fill().Bind(&a2) },
			Conversation:   func() { ui.Box(c).Fill().Bind(&b1) },
			Cards:          func() { ui.Box(c).FillWidth().Height(180).Bind(&b2) },
			Tool:           func() { ui.Box(c).Fill().Bind(&c1) },
			ToolSwitch:     func() { ui.Box(c).Size(120, 28).Bind(&c2) },
		}).FillHeight()
		for i, h := range []*ui.Handle{&a1, &a2, &b1, &b2, &c1, &c2} {
			bounds[i] = h.Bounds(c)
		}
	}, 1400, 720)
	tt.Frame()
	if bounds[0].W+1 != 52 || bounds[0].H != 720 {
		t.Fatalf("A1 must stay fixed: %+v", bounds[0])
	}
	if bounds[1].Y != 0 || bounds[1].H != 720 {
		t.Fatalf("A2 must span full height to top: %+v", bounds[1])
	}
	if bounds[3].X <= bounds[2].X || bounds[3].X+bounds[3].W > bounds[2].X+bounds[2].W || bounds[3].Y < bounds[2].Y {
		t.Fatalf("B2 must float inside B1: B1=%+v, B2=%+v", bounds[2], bounds[3])
	}
	before := bounds[2]
	closed = true
	tt.Frame()
	if bounds[2] != before {
		t.Fatalf("hiding B2 changed B1: %+v -> %+v", before, bounds[2])
	}
	// Exercise both native rails by their geometric boundaries.
	for _, target := range []struct {
		x, delta float32
		first    bool
	}{
		{52 + 220, 30, true}, {1400 - 320, -40, false},
	} {
		tt.Press(target.x, 300)
		tt.Move(target.x+target.delta, 300)
		tt.Release(target.x+target.delta, 300)
	}
	if navigation != 250 || tool != 360 {
		t.Fatalf("independent native widths: A2=%v C1=%v", navigation, tool)
	}
	if bounds[0].W+1 != 52 {
		t.Fatal("resizing moved the fixed rail")
	}
}

func TestShellLayoutRetainsSlotsAndRecoveryControls(t *testing.T) {
	navigation, tool := float32(220), float32(320)
	pane, navClosed, toolClosed := split.WorkbenchAll, false, false
	var identities [6]*int
	var original [6]*int
	first := true
	var switchHandle ui.Handle
	var switchBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		w, _ := c.Size()
		slot := func(i int) func() {
			return func() { identities[i] = ui.Local(ui.Box(c), "identity", func() int { return i }) }
		}
		split.ShellLayout(c, split.ShellLayoutOptions{Width: w, NavigationWidth: &navigation, ToolWidth: &tool, NavigationClosed: navClosed, ToolClosed: toolClosed, Pane: pane}, split.ShellLayoutSlots{
			NavigationRail: slot(0), Navigation: slot(1), Conversation: slot(2), Cards: slot(3), Tool: slot(4),
			ToolSwitch: func() { slot(5)(); ui.Button(c, "recover C1").Bind(&switchHandle) },
		}).FillHeight()
		switchBounds = switchHandle.Bounds(c)
		if first {
			original, first = identities, false
		}
	}, 1280, 720)
	for _, p := range []split.WorkbenchPane{split.WorkbenchTool, split.WorkbenchNavigation, split.WorkbenchConversation, split.WorkbenchAll} {
		pane = p
		navClosed, toolClosed = true, true
		tt.SetSize(390, 600)
		tt.Frame()
		if identities != original {
			t.Fatal("presentation replaced an original slot parent")
		}
		if _, ok := tt.Find("recover C1"); !ok || switchBounds.X < 52 || switchBounds.X+switchBounds.W > 390 {
			t.Fatalf("C2 recovery must remain reachable: %+v", switchBounds)
		}
	}
	tt.SetSize(1280, 720)
	navClosed, toolClosed = false, false
	tt.Frame()
	if navigation != 220 || tool != 320 || identities != original {
		t.Fatal("compression or close/reopen changed saved widths or slot identities")
	}
}

func TestShellLayoutAllowsEmptySlots(t *testing.T) {
	navigation, tool := float32(220), float32(320)
	ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		split.ShellLayout(c, split.ShellLayoutOptions{Width: 900, NavigationWidth: &navigation, ToolWidth: &tool}, split.ShellLayoutSlots{}).Height(500)
	}, 900, 500)
}

func TestShellDividersUseAppearanceHairline(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark}, {Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", options.Mode, options.HighContrast), func(t *testing.T) {
			a := theme.NewAppearance(options)
			tok := a.Tokens()
			navigation, tool := float32(220), float32(320)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(a.Theme)
				split.ShellLayout(c, split.ShellLayoutOptions{
					Width: 900, NavigationWidth: &navigation, ToolWidth: &tool,
				}, split.ShellLayoutSlots{
					TitleBar:   func() { ui.Box(c).Fill() },
					ToolSwitch: func() { ui.Box(c).Fill() },
				}).Height(200)
			}, 900, 200)
			img := tt.Image()
			seam := tok.Border.Hairline
			if tok.Mode == theme.AppearanceLight {
				seam = tok.Border.Subtle
			}
			composited := theme.Composite(seam, tok.Surface.Canvas)
			want := color.RGBA{composited.R, composited.G, composited.B, 255}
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
