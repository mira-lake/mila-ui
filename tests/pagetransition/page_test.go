package pagetransition_test

import (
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

	clicks int
}

func newHarness(t *testing.T, effect pagetransition.Effect, direction pagetransition.Direction) *harness {
	t.Helper()
	h := &harness{page: "a", effect: effect, direction: direction}
	h.tester = ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().MinWidth(0).MinHeight(0).Children(func() {
			pagetransition.Region(c, h.page, pagetransition.Options{
				Effect: h.effect, Direction: h.direction, ReduceMotion: h.reduced,
			}, func() {
				ui.Column(c).Fill().Background(c.Theme().Surface).Padding(24).Gap(12).Children(func() {
					ui.Text(c, "Page "+h.page).FontSize(24)
					ui.Button(c, "Action "+strings.ToUpper(h.page)).OnClick(func() { h.clicks++ })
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
	h.tester.Frame() // rebuild the current page with the reduced-motion preset
	before, _ := h.text("a")
	h.goTo("b")
	h.tester.Advance(50 * time.Millisecond)
	if h.tester.HasText("Page b") {
		t.Fatal("reduced motion did not keep the fade-through order")
	}
	h.tester.Advance(100 * time.Millisecond)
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
