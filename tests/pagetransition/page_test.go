package pagetransition_test

import (
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pagetransition"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// harness owns the host-side page state used by the test view.
type harness struct {
	tester    *ui.Tester
	page      string
	effect    pagetransition.Effect
	direction pagetransition.Direction
	reduced   bool
	width     float32

	unmounted   bool
	actionFocus ui.Handle
	clicks      []string
	closed      []string
}

type pageResource struct{ onClose func() }

func (r pageResource) Close() error {
	r.onClose()
	return nil
}

func newHarness(t *testing.T, effect pagetransition.Effect, direction pagetransition.Direction) *harness {
	t.Helper()
	h := &harness{page: "a", effect: effect, direction: direction, width: 480}
	h.tester = ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(h.width).FillHeight().MinWidth(0).MinHeight(0).Children(func() {
			ui.Button(c, "Navigation")
			if h.unmounted {
				return
			}
			page := h.page
			pagetransition.Region(c, h.page, pagetransition.Options{
				Effect: h.effect, Direction: h.direction, ReduceMotion: h.reduced,
			}, func() {
				body := ui.Column(c).Fill().Background(c.Theme().Surface).Padding(24).Gap(12)
				ui.Local(body, "resource", func() pageResource {
					return pageResource{onClose: func() { h.closed = append(h.closed, page) }}
				})
				body.Children(func() {
					ui.Text(c, "Page "+page).FontSize(24)
					ui.Button(c, "Action "+strings.ToUpper(page)).FillWidth().Bind(&h.actionFocus).
						OnClick(func() { h.clicks = append(h.clicks, page) })
				})
			}).Grow(1)
		})
	}, 480, 360)
	return h
}

func (h *harness) goTo(page string) {
	h.page = page
	h.tester.Frame()
}

func (h *harness) text(page string) (ui.Rect, bool) { return h.tester.Find("Page " + page) }

func TestFadeFinishesTheOldPageBeforeTheNewOne(t *testing.T) {
	h := newHarness(t, pagetransition.Fade, pagetransition.Across)
	if !h.tester.HasText("Page a") {
		t.Fatal("first page missing")
	}
	before, _ := h.text("a")
	h.goTo("b")
	if h.tester.HasText("Page b") {
		t.Fatal("fade-through showed the new page before the old one left")
	}
	if !h.tester.FramePending() {
		t.Fatal("fade-through did not start the old page's exit")
	}
	h.tester.Advance(50 * time.Millisecond)
	if h.tester.HasText("Page b") {
		t.Fatal("new page appeared during the exit")
	}
	h.tester.Advance(100 * time.Millisecond)
	if !h.tester.HasText("Page b") {
		t.Fatal("new page did not enter after the exit")
	}
	after, ok := h.text("b")
	if !ok || after.X != before.X || after.Y != before.Y {
		t.Fatalf("fade moved the page: before=%+v after=%+v", before, after)
	}
	h.tester.Advance(300 * time.Millisecond)
	if h.tester.FramePending() {
		t.Fatal("fade did not settle")
	}
}

func TestSlideMovesInTheNavigationDirection(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	before, _ := h.text("a")
	h.goTo("b")
	h.tester.Advance(40 * time.Millisecond)
	incoming, ok := h.text("b")
	if !ok {
		t.Fatal("incoming page missing during a forward slide")
	}
	if incoming.X <= before.X {
		t.Fatalf("forward slide did not enter from the trailing edge: before=%v incoming=%v", before.X, incoming.X)
	}
	h.tester.Advance(400 * time.Millisecond)
	settled, _ := h.text("b")
	if settled.X != before.X || h.tester.HasText("Page a") {
		t.Fatalf("forward slide did not settle: before=%v settled=%v", before.X, settled.X)
	}
	if h.tester.FramePending() {
		t.Fatal("slide did not settle")
	}

	h = newHarness(t, pagetransition.Slide, pagetransition.Back)
	before, _ = h.text("a")
	h.goTo("b")
	h.tester.Advance(40 * time.Millisecond)
	incoming, ok = h.text("b")
	if !ok || incoming.X >= before.X {
		t.Fatalf("back slide did not enter from the leading edge: before=%v incoming=%+v", before.X, incoming)
	}
}

func TestSlideKeepsPageSurfacesOpaque(t *testing.T) {
	page := 0
	tester := ui.NewTester(func(c *ui.Context) {
		pagetransition.Region(c, page, pagetransition.Options{Effect: pagetransition.Slide}, func() {
			fills := [...]ui.Color{ui.Hex("#ff0000"), ui.Hex("#0000ff")}
			ui.Box(c).Fill().Background(fills[page])
		})
	}, 240, 120)
	page = 1
	tester.Frame()
	tester.Advance(16 * time.Millisecond)
	frame := tester.Image()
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
	h.tester.Advance(50 * time.Millisecond)
	if h.tester.HasText("Page b") {
		t.Fatal("rise showed the new page during the exit")
	}
	h.tester.Advance(100 * time.Millisecond)
	incoming, ok := h.text("b")
	if !ok {
		t.Fatal("rise did not show the incoming page")
	}
	if incoming.Y <= before.Y {
		t.Fatalf("rise did not start below its place: before=%v incoming=%v", before.Y, incoming.Y)
	}
	h.tester.Advance(300 * time.Millisecond)
	settled, _ := h.text("b")
	if settled.Y != before.Y || h.tester.FramePending() {
		t.Fatalf("rise did not settle: before=%v settled=%v", before.Y, settled.Y)
	}
}

func TestNoneReplacesImmediately(t *testing.T) {
	h := newHarness(t, pagetransition.None, pagetransition.Forward)
	h.goTo("b")
	if !h.tester.HasText("Page b") || h.tester.HasText("Page a") {
		t.Fatal("None did not replace the page at once")
	}
	if h.tester.FramePending() {
		t.Fatal("None asked for animation frames")
	}
}

func TestReducedMotionKeepsOnlyTheFade(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	h.reduced = true
	before, _ := h.text("a")
	h.goTo("b")
	h.tester.Advance(50 * time.Millisecond)
	if h.tester.HasText("Page b") {
		t.Fatal("reduced motion did not keep the fade-through order")
	}
	// The outgoing page still has its previous Slide exit duration.
	h.tester.Advance(150 * time.Millisecond)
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
	h.tester.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	h.tester.Frame() // rebuild the current page with the reduced-motion preset
	before, _ := h.text("a")
	h.goTo("b")
	h.tester.Advance(150 * time.Millisecond)
	incoming, ok := h.text("b")
	if !ok || incoming.X != before.X {
		t.Fatalf("system reduced motion did not fade in place: before=%v incoming=%+v", before, incoming)
	}
}

func TestInvalidEffectUsesFade(t *testing.T) {
	h := newHarness(t, pagetransition.Effect(99), pagetransition.Across)
	h.goTo("b")
	if h.tester.HasText("Page b") {
		t.Fatal("unknown effect did not fall back to fade-through")
	}
	h.tester.Advance(150 * time.Millisecond)
	if !h.tester.HasText("Page b") {
		t.Fatal("fallback fade did not reveal the new page")
	}
}

func TestNoneStaysInstantUnderReducedMotion(t *testing.T) {
	h := newHarness(t, pagetransition.None, pagetransition.Forward)
	h.reduced = true
	h.tester.Frame() // rebuild the current page with the reduced-motion preset
	h.goTo("b")
	if !h.tester.HasText("Page b") || h.tester.HasText("Page a") {
		t.Fatal("instance reduced motion made a None region animate")
	}
	if h.tester.FramePending() {
		t.Fatal("instance reduced motion asked a None region for frames")
	}

	h = newHarness(t, pagetransition.None, pagetransition.Forward)
	h.tester.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	h.tester.Frame() // rebuild the current page with the reduced-motion preset
	h.goTo("b")
	if !h.tester.HasText("Page b") || h.tester.HasText("Page a") {
		t.Fatal("system reduced motion made a None region animate")
	}
	if h.tester.FramePending() {
		t.Fatal("system reduced motion asked a None region for frames")
	}
}

func TestSamePageIdentityDoesNotAnimate(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	h.goTo("a")
	if h.tester.FramePending() {
		t.Fatal("rebuilding the same page started a transition")
	}
}

func TestPaneResizeImmediatelyLaysOutThePage(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	before, ok := h.tester.AccessByRole(ui.RoleButton, "Action A")
	if !ok {
		t.Fatal("initial action missing")
	}
	h.width -= 120
	h.tester.Frame()
	after, ok := h.tester.AccessByRole(ui.RoleButton, "Action A")
	if !ok || after.Bounds.W != before.Bounds.W-120 || h.tester.FramePending() {
		t.Fatalf("resizing the pane animated its page: before=%+v after=%+v pending=%t",
			before.Bounds, after.Bounds, h.tester.FramePending())
	}
}

func TestInterruptedChangeKeepsTheNewestPage(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	h.goTo("b")
	h.tester.Advance(50 * time.Millisecond)
	h.goTo("c")
	h.tester.Advance(500 * time.Millisecond)
	if h.tester.HasText("Page a") || h.tester.HasText("Page b") {
		t.Fatalf("interrupted change kept an old page: %q", h.tester.Texts())
	}
	if !h.tester.HasText("Page c") {
		t.Fatal("interrupted change lost the newest page")
	}
	if h.tester.FramePending() {
		t.Fatal("interrupted change did not settle")
	}
}

func TestOnlyTheCurrentPageTakesInput(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	h.goTo("b")
	h.tester.Advance(40 * time.Millisecond)
	// The outgoing page is a ghost under the incoming page: its action is not
	// part of the interactive tree and cannot receive a click.
	if _, ok := h.tester.AccessByRole(ui.RoleButton, "Action A"); ok {
		t.Fatal("leaving page action remained accessible")
	}
	if _, ok := h.tester.AccessByRole(ui.RoleButton, "Action B"); !ok {
		t.Fatal("incoming page action is not accessible")
	}
}

func TestNoneInterruptsAnAnimatedSwap(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	h.goTo("b")
	h.tester.Advance(40 * time.Millisecond)
	h.effect = pagetransition.None
	h.goTo("c")
	if !h.tester.HasText("Page c") || h.tester.FramePending() {
		t.Fatal("None did not replace the moving pages immediately")
	}
	if !slices.Contains(h.closed, "a") || !slices.Contains(h.closed, "b") || len(h.closed) != 2 {
		t.Fatalf("None did not release both old pages: %v", h.closed)
	}
	h.effect = pagetransition.Slide
	h.tester.Frame()
	if h.tester.FramePending() || len(h.closed) != 2 {
		t.Fatal("changing the effect remounted the current page")
	}
	h.goTo("d")
	if !h.tester.FramePending() {
		t.Fatal("subsequent changes did not resume animation")
	}
}

func TestSlideUsesLogicalDirection(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	h.tester.SetDirection(ui.RightToLeft)
	before, _ := h.text("a")
	h.goTo("b")
	h.tester.Advance(40 * time.Millisecond)
	incoming, ok := h.text("b")
	if !ok || incoming.X >= before.X {
		t.Fatalf("in RTL, Forward should enter from the left: before=%+v incoming=%+v", before, incoming)
	}
	h.tester.Advance(400 * time.Millisecond)
	h.direction = pagetransition.Back
	h.goTo("a")
	h.tester.Advance(40 * time.Millisecond)
	incoming, ok = h.text("a")
	if !ok || incoming.X <= before.X {
		t.Fatalf("in RTL, Back should enter from the right: before=%+v incoming=%+v", before, incoming)
	}
}

func TestFadeKeepsInputOffBothPagesDuringExit(t *testing.T) {
	h := newHarness(t, pagetransition.Fade, pagetransition.Across)
	action, ok := h.tester.AccessByRole(ui.RoleButton, "Action A")
	if !ok {
		t.Fatal("initial action missing")
	}
	x, y := action.Bounds.X+action.Bounds.W/2, action.Bounds.Y+action.Bounds.H/2
	h.tester.Press(x, y)
	if !h.tester.Focused("Action A") {
		t.Fatal("press did not focus the outgoing action")
	}
	h.goTo("b")
	h.tester.Release(x, y)
	for _, label := range []string{"Action A", "Action B"} {
		if _, ok := h.tester.AccessByRole(ui.RoleButton, label); ok {
			t.Fatalf("%q is in the accessible tree during the exit", label)
		}
	}
	h.tester.ClickAt(x, y)
	h.tester.Key(0, ui.KeyTab)
	if !h.tester.Focused("Navigation") {
		t.Fatal("Tab did not skip both pages during the exit")
	}
	h.tester.Key(0, ui.KeyEnter)
	if len(h.clicks) != 0 {
		t.Fatalf("a hidden action took input: %v", h.clicks)
	}
	h.tester.Advance(120 * time.Millisecond)
	if !h.tester.Focused("Navigation") {
		t.Fatal("the visible page stole focus from host navigation")
	}
	h.actionFocus.Focus()
	h.tester.Frame()
	if !h.tester.Focused("Action B") {
		t.Fatal("host could not focus the visible incoming action")
	}
	h.tester.Key(0, ui.KeyEnter)
	if !slices.Equal(h.clicks, []string{"b"}) {
		t.Fatalf("keyboard activation went to the wrong page: %v", h.clicks)
	}
}

func TestUnmountDropsMovingPagesAndRemountsCleanly(t *testing.T) {
	h := newHarness(t, pagetransition.Slide, pagetransition.Forward)
	h.goTo("b")
	h.tester.Advance(40 * time.Millisecond)
	h.direction = pagetransition.Back
	h.goTo("a")
	h.tester.Advance(30 * time.Millisecond)
	if _, ok := h.tester.AccessByRole(ui.RoleButton, "Action A"); !ok {
		t.Fatal("rapid reversal did not restore the current page's action")
	}
	if _, ok := h.tester.AccessByRole(ui.RoleButton, "Action B"); ok {
		t.Fatal("rapid reversal left the intermediate action accessible")
	}
	h.unmounted = true
	h.tester.Frame()
	h.tester.Advance(400 * time.Millisecond)
	if h.tester.FramePending() || h.tester.HasText("Page a") || h.tester.HasText("Page b") {
		t.Fatal("unmount did not drop the transition")
	}
	closed := slices.Clone(h.closed)
	slices.Sort(closed)
	if !slices.Equal(closed, []string{"a", "a", "b"}) {
		t.Fatalf("unmount did not release each page mount: %v", h.closed)
	}
	h.unmounted = false
	h.tester.Frame()
	if !h.tester.HasText("Page a") || h.tester.FramePending() {
		t.Fatal("remount did not show a fresh, settled current page")
	}
}
