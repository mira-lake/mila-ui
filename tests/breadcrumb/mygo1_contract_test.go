package breadcrumb_test

import (
	"bytes"
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBreadcrumbZeroFrameKeepFocusAndSecondaryButtonCapture(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button=%d", btn), func(t *testing.T) {
			ancDis := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
					ui.Button("FocusHost")
					ui.Column().KeepFocus().Disabled(ancDis).Children(func() {
						breadcrumb.Breadcrumb([]breadcrumb.Item{
							{ID: "a", Label: "Alpha", URL: "https://example.com/alpha"},
							{ID: "b", Label: "Beta", URL: "https://example.com/beta"},
							{ID: "cur", Label: "Current"},
						}, breadcrumb.Options{})
					})
				})
			}, testkit.WithSize(360, 160))

			h.Key(0, ui.KeyTab)
			if !h.Focused("FocusHost") {
				t.Fatal("FocusHost did not take focus")
			}
			ra := h.MustAccessByRole(ui.RoleLink, "Alpha").Bounds
			rb := h.MustAccessByRole(ui.RoleLink, "Beta").Bounds
			pa := ui.Point{X: ra.X + ra.W/2, Y: ra.Y + ra.H/2}
			pb := ui.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}

			// Secondary/middle press on Beta while primary is held on Alpha must not navigate Beta.
			h.Press(pa, 0)
			h.PressButton(pb, btn, 0)
			h.Release(pb)
			h.ReleaseButton(pb, btn)
			if len(h.OpenedURLs()) != 0 {
				t.Fatalf("button=%d capture navigated sibling link: %v", btn, h.OpenedURLs())
			}
			if !h.Focused("FocusHost") {
				t.Fatalf("button=%d capture disturbed FocusHost", btn)
			}

			// Zero-frame KeepFocus ancestor disable must block navigation and preserve focus.
			h.Press(pa, 0)
			ancDis.Set(true)
			h.Release(pa)
			if len(h.OpenedURLs()) != 0 {
				t.Fatalf("zero-frame KeepFocus ancestor disable navigated: %v", h.OpenedURLs())
			}
			if !h.Focused("FocusHost") {
				t.Fatal("KeepFocus breadcrumb link stole focus")
			}
		})
	}
}

func TestBreadcrumbMenuSecondaryButtonCaptureBlocksNavigation(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button=%d", btn), func(t *testing.T) {
			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(12)).Children(func() {
					breadcrumb.Breadcrumb([]breadcrumb.Item{
						{
							ID:    "docs",
							Label: "Docs",
							Children: []breadcrumb.Item{
								{ID: "a", Label: "Alpha", URL: "https://example.com/alpha"},
								{ID: "b", Label: "Beta", URL: "https://example.com/beta"},
							},
						},
						{ID: "cur", Label: "Current"},
					}, breadcrumb.Options{})
				})
			}, testkit.WithSize(420, 260))

			if err := h.Click("Docs"); err != nil {
				t.Fatal(err)
			}
			ra := h.MustAccessByRole(ui.RoleMenuItem, "Alpha").Bounds
			rb := h.MustAccessByRole(ui.RoleMenuItem, "Beta").Bounds
			pa := ui.Point{X: ra.X + ra.W/2, Y: ra.Y + ra.H/2}
			pb := ui.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}

			h.Press(pa, 0)
			h.PressButton(pb, btn, 0)
			h.Release(pb)
			h.ReleaseButton(pb, btn)
			if len(h.OpenedURLs()) != 0 {
				t.Fatalf("button=%d capture on popup menu navigated: %v", btn, h.OpenedURLs())
			}
		})
	}
}

func TestBreadcrumbCycleDeepChainAndSharedSubtreeNavigation(t *testing.T) {
	t.Run("leading cycle and valid target", func(t *testing.T) {
		cycle := []breadcrumb.Item{
			{ID: "loop", Label: "LoopBranch", URL: "https://example.com/loop"},
			{ID: "ok", Label: "ValidLeaf", URL: "https://example.com/valid"},
		}
		cycle[0].Children = cycle // self-referencing back-edge before valid target

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				breadcrumb.Breadcrumb([]breadcrumb.Item{
					{ID: "root", Label: "Root", Children: cycle},
					{ID: "cur", Label: "Current"},
				}, breadcrumb.Options{})
			})
		}, testkit.WithSize(440, 260))

		if err := h.Click("Root"); err != nil {
			t.Fatal(err)
		}
		loopItem := h.MustAccessByRole(ui.RoleMenuItem, "LoopBranch")
		if !loopItem.Disabled {
			t.Fatal("cyclic back-edge branch must be rendered disabled rather than converted into a clickable leaf")
		}
		if err := h.Click("ValidLeaf"); err != nil {
			t.Fatal(err)
		}
		urls := h.OpenedURLs()
		if len(urls) != 1 || urls[0] != "https://example.com/valid" {
			t.Fatalf("valid leaf after cycle navigated %v, want [https://example.com/valid]", urls)
		}
	})

	t.Run("deep acyclic chain before valid target", func(t *testing.T) {
		deep := []breadcrumb.Item{{ID: "bottom", Label: "Bottom", URL: "https://example.com/bottom"}}
		for i := 0; i < 40000; i++ {
			deep = []breadcrumb.Item{{ID: fmt.Sprintf("d%d", i), Label: "Level", Children: deep}}
		}
		children := []breadcrumb.Item{
			{ID: "deep", Label: "DeepBranch", Children: deep},
			{ID: "target", Label: "TargetLeaf", URL: "https://example.com/target"},
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				breadcrumb.Breadcrumb([]breadcrumb.Item{
					{ID: "root", Label: "Root", Children: children},
					{ID: "cur", Label: "Current"},
				}, breadcrumb.Options{})
			})
		}, testkit.WithSize(440, 260))

		if err := h.Click("Root"); err != nil {
			t.Fatal(err)
		}
		if err := h.Click("TargetLeaf"); err != nil {
			t.Fatal(err)
		}
		urls := h.OpenedURLs()
		if len(urls) != 1 || urls[0] != "https://example.com/target" {
			t.Fatalf("target after deep chain navigated %v, want [https://example.com/target]", urls)
		}
	})

	t.Run("shared DAG subtree navigates from both branches", func(t *testing.T) {
		shared := []breadcrumb.Item{
			{ID: "leaf", Label: "SharedLeaf", URL: "https://example.com/shared"},
		}
		children := []breadcrumb.Item{
			{ID: "branch-a", Label: "BranchA", Children: shared},
			{ID: "branch-b", Label: "BranchB", Children: shared},
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				breadcrumb.Breadcrumb([]breadcrumb.Item{
					{ID: "root", Label: "Root", Children: children},
					{ID: "cur", Label: "Current"},
				}, breadcrumb.Options{})
			})
		}, testkit.WithSize(560, 280))

		for _, branch := range []string{"BranchA", "BranchB"} {
			before := len(h.OpenedURLs())
			if err := h.Click("Root"); err != nil {
				t.Fatal(err)
			}
			br := h.MustAccessByRole(ui.RoleMenuItem, branch).Bounds
			h.MoveTo(ui.Point{X: br.X + br.W/2, Y: br.Y + br.H/2})
			h.Advance(250 * time.Millisecond)
			if err := h.Click("SharedLeaf"); err != nil {
				t.Fatalf("%s -> SharedLeaf: %v", branch, err)
			}
			urls := h.OpenedURLs()
			if len(urls) != before+1 || urls[len(urls)-1] != "https://example.com/shared" {
				t.Fatalf("%s shared subtree navigated %v", branch, urls)
			}
		}
	})
}

func TestBreadcrumbRouterSwapAndDynamicThemedSubtree(t *testing.T) {
	rA := ui.NewRouter("/a")
	rA.Transition = ui.PageNone
	rB := ui.NewRouter("/b")
	rB.Transition = ui.PageNone
	curRouter := ui.NewSignal(rA)
	labelSig := ui.NewSignal("Path")
	subTheme := ui.NewSignal(theme.Theme(false))

	h := testkit.New(t, func() {
		ui.Themed(subTheme).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				ui.DynamicOn(curRouter.Get, func(r *ui.Router) {
					breadcrumb.Breadcrumb(func() []breadcrumb.Item {
						return []breadcrumb.Item{
							{ID: "home", Label: "Home", URL: "/target"},
							{ID: "cur", Label: "Current"},
						}
					}, breadcrumb.Options{
						Label:     labelSig.Get,
						Separator: "/",
						Router:    r,
					})
				})
			})
		})
	}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight))

	if err := h.Click("Home"); err != nil {
		t.Fatal(err)
	}
	if rA.Path() != "/target" || rB.Path() != "/b" {
		t.Fatalf("first router dispatch: rA=%q rB=%q", rA.Path(), rB.Path())
	}
	curRouter.Set(rB)
	h.Frame()
	if err := h.Click("Home"); err != nil {
		t.Fatal(err)
	}
	if rB.Path() != "/target" {
		t.Fatalf("swapped Router did not route to rB: rB=%q", rB.Path())
	}

	labelSig.Set("Updated Path")
	h.Frame()
	h.MustAccessByRole(ui.RoleNavigation, "Updated Path")

	curInfo := h.MustAccessByRole(ui.RoleGroup, "Current")
	beforeRegion := captureRectPixels(h, curInfo.Bounds)
	subTheme.Set(theme.Theme(true))
	h.Frame()
	h.Frame()
	afterRegion := captureRectPixels(h, curInfo.Bounds)
	if bytes.Equal(beforeRegion, afterRegion) {
		t.Fatal("dynamic ui.Themed switch from light to dark did not repaint Current breadcrumb pixels")
	}

	// Compare rendered text ink against a dark-mode reference breadcrumb.
	ref := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			breadcrumb.Breadcrumb([]breadcrumb.Item{
				{ID: "home", Label: "Home", URL: "/target"},
				{ID: "cur", Label: "Current"},
			}, breadcrumb.Options{Label: prop.Str("Path"), Separator: "/"})
		})
	}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceDark))
	refCur := ref.MustAccessByRole(ui.RoleGroup, "Current")
	darkPeak := peakLuminance(h, curInfo.Bounds)
	refPeak := peakLuminance(ref, refCur.Bounds)
	if absInt(darkPeak-refPeak) > 20 {
		t.Fatalf("dynamic dark-themed Current peak luminance %d diverged from dark reference %d", darkPeak, refPeak)
	}
	if h.MotionPending() {
		t.Fatal("settled breadcrumb left frames/timers pending")
	}
}

func TestBreadcrumbDisabledContract(t *testing.T) {
	var opened int
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return breadcrumb.Breadcrumb([]breadcrumb.Item{
				{ID: "home", Label: "Home", URL: "https://example.com/home"},
				{ID: "docs", Label: "Docs", Children: []breadcrumb.Item{
					{ID: "guide", Label: "Guide", URL: "https://example.com/guide"},
				}},
				{ID: "cur", Label: "Current"},
			}, breadcrumb.Options{Label: prop.Str("Path")})
		},
		Trigger: func(h *testkit.Harness) {
			before := len(h.OpenedURLs())
			_ = h.Click("Home")
			if len(h.OpenedURLs()) > before {
				opened++
			}
		},
		Fires: func() int { return opened },
	})
}

func captureRectPixels(h *testkit.Harness, r ui.Rect) []byte {
	img := h.Image()
	x0, y0 := int(r.X), int(r.Y)
	x1, y1 := int(r.X+r.W), int(r.Y+r.H)
	var out []byte
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := img.RGBAAt(x, y)
			out = append(out, c.R, c.G, c.B, c.A)
		}
	}
	return out
}

func peakLuminance(h *testkit.Harness, r ui.Rect) int {
	img := h.Image()
	best := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			c := img.RGBAAt(x, y)
			if l := luminance(c); l > best {
				best = l
			}
		}
	}
	return best
}

func luminance(c color.RGBA) int {
	return (299*int(c.R) + 587*int(c.G) + 114*int(c.B)) / 1000
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
