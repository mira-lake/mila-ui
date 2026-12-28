package pagetransition_test

import (
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/pagetransition"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func transitionScheduled(h *testkit.Harness) bool {
	return h.Animating() || h.FrameRequested() || h.Timers() > 0
}

type harness struct {
	t         *testkit.Harness
	page      *ui.Signal[string]
	direction *ui.Signal[pagetransition.Direction]
	reduced   *ui.Signal[bool]
	width     *ui.Signal[float32]
	mounted   *ui.Signal[bool]

	actionFocus ui.Element
	clicks      []string
	closed      []string
}

func newHarness(t *testing.T, effect pagetransition.Effect, direction pagetransition.Direction, opts ...testkit.Option) *harness {
	t.Helper()
	h := &harness{
		page:      ui.NewSignal("a"),
		direction: ui.NewSignal(direction),
		reduced:   ui.NewSignal(false),
		width:     ui.NewSignal(float32(480)),
		mounted:   ui.NewSignal(true),
	}
	baseOpts := append([]testkit.Option{testkit.WithSize(480, 360)}, opts...)
	h.t = testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Column().Style(
			s.Width(func() s.Length { return s.Px(h.width.Get()) }),
			s.Height(s.Fill),
			s.MinWidth(0),
			s.MinHeight(0),
		).Children(func() {
			ui.Button("Navigation")
			ui.Show(h.mounted, func() {
				theme.WithReducedMotion(h.reduced, func() {
					pagetransition.Region(h.page.Get, pagetransition.Options{
						Effect:    effect,
						Direction: h.direction.Get,
					}, func(page string) {
						ui.OnCleanup(func() {
							h.closed = append(h.closed, page)
						})
						ui.Column().Style(
							s.Width(s.Fill),
							s.Height(s.Fill),
							s.Background(func() s.Color { return tok.Get().Surface.Base }),
							s.Padding(24),
							s.Gap(12),
						).Children(func() {
							ui.Text("Page " + page).Style(s.FontSize(24))
							h.actionFocus = ui.Button("Action " + strings.ToUpper(page)).
								Style(s.Width(s.Fill)).
								OnClick(func() { h.clicks = append(h.clicks, page) })
						})
					}).Style(s.Grow(1))
				}).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Direction(s.Vertical))
			})
		})
	}, baseOpts...)
	return h
}

func (h *harness) goTo(page string) {
	h.page.Set(page)
	h.t.Frame()
}

func (h *harness) text(page string) (ui.Rect, bool) { return h.t.Find("Page " + page) }

func TestFadeFinishesTheOldPageBeforeTheNewOne(t *testing.T) {
	h := newHarness(t, pagetransition.Fade, pagetransition.Across)
	if !h.t.HasText("Page a") {
		t.Fatal("first page missing")
	}
	before, _ := h.text("a")
	h.goTo("b")
	if h.t.HasText("Page b") {
		t.Fatal("fade-through showed the new page before the old one left")
	}
	if !transitionScheduled(h.t) {
		t.Fatal("fade-through did not start the old page's exit")
	}
	h.t.Advance(50 * time.Millisecond)
	if h.t.HasText("Page b") {
		t.Fatal("new page appeared during the exit")
	}
	h.t.Advance(100 * time.Millisecond)
	if !h.t.HasText("Page b") {
		t.Fatal("new page did not enter after the exit")
	}
	after, ok := h.text("b")
	if !ok || after.X != before.X || after.Y != before.Y {
		t.Fatalf("fade moved the page: before=%+v after=%+v", before, after)
	}
	h.t.AssertBudget("fade steady frames paint-only", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.t.Advance(300 * time.Millisecond)
	})
	if transitionScheduled(h.t) {
		t.Fatal("fade did not settle")
	}
}

func TestSlideMovesInTheNavigationDirection(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	before, _ := h.text("a")
	h.goTo("b")
	h.t.AssertBudget("slide paint-only motion", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.t.Advance(40 * time.Millisecond)
	})
	incoming, ok := h.text("b")
	if !ok {
		t.Fatal("incoming page missing during a forward slide")
	}
	if incoming.X <= before.X {
		t.Fatalf("forward slide did not enter from the trailing edge: before=%v incoming=%v", before.X, incoming.X)
	}
	h.t.Advance(400 * time.Millisecond)
	settled, _ := h.text("b")
	if settled.X != before.X || h.t.HasText("Page a") {
		t.Fatalf("forward slide did not settle: before=%v settled=%v", before.X, settled.X)
	}
	if transitionScheduled(h.t) {
		t.Fatal("slide did not settle")
	}

	h = newHarness(t, pagetransition.Slide, pagetransition.Back)
	before, _ = h.text("a")
	h.goTo("b")
	h.t.Advance(40 * time.Millisecond)
	incoming, ok = h.text("b")
	if !ok || incoming.X >= before.X {
		t.Fatalf("back slide did not enter from the leading edge: before=%v incoming=%+v", before.X, incoming)
	}
}

func TestSlideKeepsPageSurfacesOpaque(t *testing.T) {
	page := ui.NewSignal(0)
	h := testkit.New(t, func() {
		pagetransition.Region(page.Get, pagetransition.Options{Effect: pagetransition.Slide}, func(p int) {
			fills := [...]s.Color{s.Hex("#ff0000"), s.Hex("#0000ff")}
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(fills[p]))
		})
	}, testkit.WithSize(240, 120))
	page.Set(1)
	h.Frame()
	h.Advance(16 * time.Millisecond)
	frame := h.Image()
	if got := frame.RGBAAt(4, 60); got != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("the exposed outgoing page dimmed: %v", got)
	}
	if got := frame.RGBAAt(120, 60); got != (color.RGBA{B: 255, A: 255}) {
		t.Errorf("incoming page blended with the outgoing page: %v", got)
	}
}

func TestRiseEntersFromBelowAfterTheExit(t *testing.T) {
	h := newHarness(t, pagetransition.Rise, pagetransition.Across)
	before, _ := h.text("a")
	h.goTo("b")
	h.t.Advance(50 * time.Millisecond)
	if h.t.HasText("Page b") {
		t.Fatal("rise showed the new page during the exit")
	}
	h.t.Advance(100 * time.Millisecond)
	incoming, ok := h.text("b")
	if !ok {
		t.Fatal("rise did not show the incoming page")
	}
	if incoming.Y <= before.Y {
		t.Fatalf("rise did not start below its place: before=%v incoming=%v", before.Y, incoming.Y)
	}
	h.t.Advance(300 * time.Millisecond)
	settled, _ := h.text("b")
	if settled.Y != before.Y || transitionScheduled(h.t) {
		t.Fatalf("rise did not settle: before=%v settled=%v", before.Y, settled.Y)
	}
}

func TestNoneReplacesImmediately(t *testing.T) {
	h := newHarness(t, pagetransition.None, pagetransition.Forward)
	h.goTo("b")
	if !h.t.HasText("Page b") || h.t.HasText("Page a") {
		t.Fatal("None did not replace the page at once")
	}
	if transitionScheduled(h.t) {
		t.Fatal("None asked for animation frames")
	}
}

func TestReducedMotionKeepsOnlyTheFade(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	h.reduced.Set(true)
	before, _ := h.text("a")
	h.goTo("b")
	h.t.Advance(50 * time.Millisecond)
	if h.t.HasText("Page b") {
		t.Fatal("reduced motion did not keep the fade-through order")
	}
	h.t.Advance(150 * time.Millisecond)
	incoming, ok := h.text("b")
	if !ok {
		t.Fatal("reduced-motion fade did not show the new page")
	}
	if incoming.X != before.X || incoming.Y != before.Y {
		t.Fatalf("reduced motion moved the page: before=%+v incoming=%+v", before, incoming)
	}
}

func TestSystemReducedMotionAlsoFades(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	h.t.SetReduceMotion(true)
	h.t.Frame()
	before, _ := h.text("a")
	h.goTo("b")
	h.t.Advance(200 * time.Millisecond)
	incoming, ok := h.text("b")
	if !ok || incoming.X != before.X {
		t.Fatalf("system reduced motion did not fade in place: before=%v incoming=%+v", before, incoming)
	}
}

func TestInvalidEffectUsesFade(t *testing.T) {
	h := newHarness(t, pagetransition.Effect(99), pagetransition.Across)
	h.goTo("b")
	if h.t.HasText("Page b") {
		t.Fatal("unknown effect did not fall back to fade-through")
	}
	h.t.Advance(150 * time.Millisecond)
	if !h.t.HasText("Page b") {
		t.Fatal("fallback fade did not reveal the new page")
	}
}

func TestNoneStaysInstantUnderReducedMotion(t *testing.T) {
	h := newHarness(t, pagetransition.None, pagetransition.Forward)
	h.reduced.Set(true)
	h.t.Frame()
	h.goTo("b")
	if !h.t.HasText("Page b") || h.t.HasText("Page a") {
		t.Fatal("instance reduced motion made a None region animate")
	}
	if transitionScheduled(h.t) {
		t.Fatal("instance reduced motion asked a None region for frames")
	}

	h = newHarness(t, pagetransition.None, pagetransition.Forward)
	h.t.SetReduceMotion(true)
	h.t.Frame()
	h.goTo("b")
	if !h.t.HasText("Page b") || h.t.HasText("Page a") {
		t.Fatal("system reduced motion made a None region animate")
	}
	if transitionScheduled(h.t) {
		t.Fatal("system reduced motion asked a None region for frames")
	}
}

func TestSamePageIdentityDoesNotAnimate(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	h.goTo("a")
	if transitionScheduled(h.t) {
		t.Fatal("setting the same page started a transition")
	}
}

func TestPaneResizeImmediatelyLaysOutThePage(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	before := h.t.MustAccessByRole(ui.RoleButton, "Action A")
	h.width.Set(360)
	h.t.Frame()
	after := h.t.MustAccessByRole(ui.RoleButton, "Action A")
	if after.Bounds.W != before.Bounds.W-120 || transitionScheduled(h.t) {
		t.Fatalf("resizing the pane animated its page: before=%+v after=%+v scheduled=%t",
			before.Bounds, after.Bounds, transitionScheduled(h.t))
	}
}

func TestInterruptedChangeKeepsTheNewestPage(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	h.goTo("b")
	h.t.Advance(50 * time.Millisecond)
	h.goTo("c")
	h.t.Advance(500 * time.Millisecond)
	if h.t.HasText("Page a") || h.t.HasText("Page b") {
		t.Fatalf("interrupted change kept an old page: %q", h.t.Texts())
	}
	if !h.t.HasText("Page c") {
		t.Fatal("interrupted change lost the newest page")
	}
	if transitionScheduled(h.t) {
		t.Fatal("interrupted change did not settle")
	}
}

func TestOnlyTheCurrentPageTakesInput(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	h.goTo("b")
	h.t.Advance(40 * time.Millisecond)
	if _, ok := h.t.AccessByRole(ui.RoleButton, "Action A"); ok {
		t.Fatal("leaving page action remained accessible")
	}
	h.t.MustAccessByRole(ui.RoleButton, "Action B")
}

func TestInstantNavigationInterruptsAnAnimatedSwap(t *testing.T) {
	page := ui.NewSignal("a")
	var closed []string
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		pagetransition.Region(page.Get, pagetransition.Options{
			Effect: pagetransition.Slide,
		}, func(p string) {
			ui.OnCleanup(func() { closed = append(closed, p) })
			ui.Text("Page " + p)
		}).Style(s.Grow(1))
	}, testkit.WithSize(480, 360))
	page.Set("b")
	h.Frame()
	h.Advance(40 * time.Millisecond)
	ctx.DisableAnimations()
	page.Set("c")
	h.Frame()
	if !h.HasText("Page c") || transitionScheduled(h) {
		t.Fatal("instant navigation did not replace the moving pages immediately")
	}
	if !slices.Contains(closed, "a") || !slices.Contains(closed, "b") || len(closed) != 2 {
		t.Fatalf("instant navigation did not release both old pages: %v", closed)
	}
}

func TestSlideUsesLogicalDirectionAndSubtreeOverride(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	h.t.SetDirection(ui.RightToLeft)
	before, _ := h.text("a")
	h.goTo("b")
	h.t.Advance(40 * time.Millisecond)
	incoming, ok := h.text("b")
	if !ok || incoming.X >= before.X {
		t.Fatalf("in RTL, Forward should enter from the left: before=%+v incoming=%+v", before, incoming)
	}
	h.t.Advance(400 * time.Millisecond)
	h.direction.Set(pagetransition.Back)
	h.goTo("a")
	h.t.Advance(40 * time.Millisecond)
	incoming, ok = h.text("a")
	if !ok || incoming.X <= before.X {
		t.Fatalf("in RTL, Back should enter from the right: before=%+v incoming=%+v", before, incoming)
	}

	// Explicit LTR subtree keeps LTR slide direction even when window is RTL.
	page := ui.NewSignal("a")
	hSub := testkit.New(t, func() {
		ui.Column().Direction(ui.LeftToRight).Style(s.Width(300), s.Height(200)).Children(func() {
			pagetransition.Region(page.Get, pagetransition.Options{
				Effect:    pagetransition.Slide,
				Direction: func() pagetransition.Direction { return pagetransition.Forward },
			}, func(p string) {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					ui.Text("Sub " + p)
				})
			})
		})
	}, testkit.WithSize(300, 200))
	hSub.SetDirection(ui.RightToLeft)
	subBefore, _ := hSub.Find("Sub a")
	page.Set("b")
	hSub.Frame()
	hSub.Advance(40 * time.Millisecond)
	subIn, ok := hSub.Find("Sub b")
	if !ok || subIn.X <= subBefore.X {
		t.Fatalf("explicit LTR subtree did not slide from right under RTL window: before=%+v in=%+v", subBefore, subIn)
	}
}

func TestFadeKeepsInputOffBothPagesDuringExit(t *testing.T) {
	h := newHarness(t, pagetransition.Fade, pagetransition.Across)
	action := h.t.MustAccessByRole(ui.RoleButton, "Action A")
	pt := ui.Point{X: action.Bounds.X + action.Bounds.W/2, Y: action.Bounds.Y + action.Bounds.H/2}
	h.t.Press(pt, 0)
	if !h.t.Focused("Action A") {
		t.Fatal("press did not focus the outgoing action")
	}
	h.goTo("b")
	h.t.Release(pt)
	for _, label := range []string{"Action A", "Action B"} {
		if _, ok := h.t.AccessByRole(ui.RoleButton, label); ok {
			t.Fatalf("%q is in the accessible tree during the exit", label)
		}
	}
	h.t.ClickAt(pt)
	h.t.Key(0, ui.KeyTab)
	if !h.t.Focused("Navigation") {
		t.Fatal("Tab did not skip both pages during the exit")
	}
	h.t.Key(0, ui.KeyEnter)
	if len(h.clicks) != 0 {
		t.Fatalf("a hidden action took input: %v", h.clicks)
	}
	h.t.Advance(120 * time.Millisecond)
	if !h.t.Focused("Navigation") {
		t.Fatal("the visible page stole focus from host navigation")
	}
	h.actionFocus.Focus()
	h.t.Frame()
	if !h.t.Focused("Action B") {
		t.Fatal("host could not focus the visible incoming action")
	}
	h.t.Key(0, ui.KeyEnter)
	if !slices.Equal(h.clicks, []string{"b"}) {
		t.Fatalf("keyboard activation went to the wrong page: %v", h.clicks)
	}
}

func TestUnmountDropsMovingPagesAndRemountsCleanly(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	h.goTo("b")
	h.t.Advance(40 * time.Millisecond)
	h.direction.Set(pagetransition.Back)
	h.goTo("a")
	h.t.Advance(30 * time.Millisecond)
	h.t.MustAccessByRole(ui.RoleButton, "Action A")
	if _, ok := h.t.AccessByRole(ui.RoleButton, "Action B"); ok {
		t.Fatal("rapid reversal left the intermediate action accessible")
	}
	h.mounted.Set(false)
	h.t.Frame()
	h.t.Advance(400 * time.Millisecond)
	if transitionScheduled(h.t) || h.t.HasText("Page a") || h.t.HasText("Page b") {
		t.Fatal("unmount did not drop the transition")
	}
	closed := slices.Clone(h.closed)
	slices.Sort(closed)
	if !slices.Equal(closed, []string{"a", "a", "b"}) {
		t.Fatalf("unmount did not release each page mount: %v", h.closed)
	}
	h.mounted.Set(true)
	h.t.Frame()
	if !h.t.HasText("Page a") || transitionScheduled(h.t) {
		t.Fatal("remount did not show a fresh, settled current page")
	}
}

func TestNilSafeAndThemeNeutrality(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			h := testkit.New(t, func() {
				theme.WithReducedMotion(ui.NewSignal(true), func() {
					pagetransition.Region[string](nil, pagetransition.Options{}, nil)
					pagetransition.Region(func() string { return "only" }, pagetransition.Options{}, nil)
				})
			}, testkit.WithSize(200, 120), testkit.WithMode(mode))
			if transitionScheduled(h) {
				t.Fatal("static/nil region scheduled frames")
			}
			h.SetMode(theme.AppearanceDark)
		})
	}
}

func TestHiddenOrOffscreenRegionSwapsImmediatelyWithoutTimers(t *testing.T) {
	// 1. Swapping pages inside a hidden parent swaps immediately with zero timers.
	hidden := ui.NewSignal(false)
	page := ui.NewSignal("a")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Height(200)).Hidden(hidden).Children(func() {
			pagetransition.Region(page.Get, pagetransition.Options{Effect: pagetransition.Fade}, func(p string) {
				ui.Text("Page " + p)
			})
		})
	}, testkit.WithSize(300, 200))

	hidden.Set(true)
	h.Frame()
	page.Set("b")
	h.Frame()
	if h.Timers() != 0 || h.Animating() || h.FrameRequested() {
		t.Fatalf("hidden region swap scheduled delay/motion: timers=%d animating=%t requested=%t",
			h.Timers(), h.Animating(), h.FrameRequested())
	}
	hidden.Set(false)
	h.Frame()
	if !h.HasText("Page b") {
		t.Fatal("hidden region did not swap to Page b immediately")
	}

	// 2. Hiding the region mid-exit cancels the pending exit timer and settles immediately.
	page.Set("c")
	h.Frame()
	if h.Timers() == 0 {
		t.Fatal("visible fade did not arm exit timer")
	}
	hidden.Set(true)
	h.Frame()
	if h.Timers() != 0 {
		t.Fatalf("hiding region mid-exit did not cancel pending timer: timers=%d", h.Timers())
	}
	h.Frame()
	if h.Timers() != 0 || h.Animating() || h.FrameRequested() {
		t.Fatalf("hidden region kept animating after settlement: timers=%d animating=%t requested=%t",
			h.Timers(), h.Animating(), h.FrameRequested())
	}
	hidden.Set(false)
	h.Frame()
	if !h.HasText("Page c") {
		t.Fatal("region hidden mid-exit did not mount pending Page c")
	}

	// 3. Repeated interrupted sequential swaps settle cleanly with zero leaked timers.
	for i := range 20 {
		page.Set(string(rune('d' + i%5)))
		h.Frame()
		page.Set(string(rune('m' + i%5)))
		h.Frame()
	}
	h.Advance(400 * time.Millisecond)
	if transitionScheduled(h) {
		t.Fatal("repeated interrupted swaps did not settle")
	}
}

func TestRegionKeepsComparableKeyIdentity(t *testing.T) {
	type route struct {
		Name string
		Tab  int
	}
	var current any
	refresh := ui.NewSignal(0)
	var mounted []any
	h := testkit.New(t, func() {
		pagetransition.Region(func() any {
			refresh.Get()
			return current
		}, pagetransition.Options{Effect: pagetransition.None}, func(key any) {
			mounted = append(mounted, key)
			ui.Text("page")
		})
	})
	first := route{Name: "files", Tab: 1}
	second := route{Name: "files", Tab: 2}
	for i, key := range []any{nil, first, first, second, (*route)(nil), nil} {
		current = key
		refresh.Set(i + 1)
		h.Frame()
	}
	want := []any{nil, first, second, (*route)(nil), nil}
	if !slices.Equal(mounted, want) {
		t.Fatalf("mounted keys = %#v, want %#v", mounted, want)
	}
}

func TestAsyncRegion(t *testing.T) {
	var src *ui.AsyncSource[string]
	h := testkit.New(t, func() {
		page, supply := ui.NewAsyncSource[string]()
		src = supply
		pagetransition.Region(page.Get, pagetransition.Options{}, func(key string) { ui.Text(key) })
	})
	src.Resolve("Details")
	h.Frame()
	h.SettleMotion(time.Second)
	if !h.HasText("Details") {
		t.Fatal("first page did not mount")
	}
}
