package table_test

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
)

func TestPageNavRTLPointerAndKeyboardOrder(t *testing.T) {
	page, accept := 7, false
	var intents []int
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Direction(ui.RightToLeft).Children(func() {
			table.PageNav(c.Key("pager"), table.PageNavOptions{
				Page: page, PageCount: 19, ReduceMotion: true,
				OnPageChange: func(next int) {
					intents = append(intents, next)
					if accept {
						page = next
					}
				},
			})
		})
	}, 420, 100)
	tt.SetLocale("en")
	for _, label := range []string{"Previous page", "Page 5", "Page 6", "Page 7", "Page 8", "Page 9", "Next page"} {
		tt.Key(0, ui.KeyTab)
		if !tt.Focused(label) {
			t.Fatalf("Tab did not reach %q", label)
		}
	}
	tt.Key(0, ui.KeyEnter)
	current, ok := tt.AccessByRole(ui.RoleButton, "Page 7")
	if !slices.Equal(intents, []int{8}) || !ok || current.Current != ui.CurrentPage {
		t.Fatalf("rejected next page: intents=%v current=%+v", intents, current)
	}

	previous, ok := tt.Find("Previous page")
	if !ok {
		t.Fatal("missing previous button")
	}
	x, y := previous.X+previous.W/2-36, previous.Y+previous.H/2
	tt.Press(x, y)
	tt.Advance(500 * time.Millisecond)
	if len(intents) != 1 {
		t.Fatalf("held slot emitted intents: %v", intents)
	}
	accept = true
	tt.Release(x, y)
	current, ok = tt.AccessByRole(ui.RoleButton, "Page 5")
	if !slices.Equal(intents, []int{8, 5}) || !ok || current.Current != ui.CurrentPage {
		t.Fatalf("released leading slot: intents=%v current=%+v", intents, current)
	}
}

func TestPageNavHeldSlotDuringDirectionChange(t *testing.T) {
	page := 7
	var intents []int
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Center().Children(func() {
			table.PageNav(c.Key("pager"), table.PageNavOptions{
				Page: page, PageCount: 19, OnPageChange: func(p int) { intents = append(intents, p) },
			})
		})
	}, 420, 100)
	tt.SetLocale("en")
	tt.SetDirection(ui.RightToLeft)
	r, ok := tt.Find("Page 6")
	if !ok {
		t.Fatal("missing page 6")
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(x, y)
	page = 6
	tt.Frame()
	tt.Advance(time.Second / 60)
	tt.SetDirection(ui.LeftToRight)
	tt.Release(x, y)
	if len(intents) != 0 {
		t.Fatalf("release over a different page emitted %v", intents)
	}
	tt.ClickAt(x, y)
	if !slices.Equal(intents, []int{8}) {
		t.Fatalf("fresh click at the mirrored position emitted %v, want [8]", intents)
	}
}

func TestPageNavMirrorsChevronsAndCurrentMark(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Center().Children(func() {
			table.PageNav(c.Key("pager"), table.PageNavOptions{Page: 2, PageCount: 5, OnPageChange: func(int) {}})
		})
	}, 420, 100)
	tt.SetLocale("en")
	pixels := func(label string, height float32) []color.RGBA {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %q", label)
		}
		r.H = height
		return cloneRectPixels(tt.Image(), r)
	}
	prev, next := pixels("Previous page", 34), pixels("Next page", 34)
	// The top of the slot contains the current mark above the numeral.
	current, ordinary := pixels("Page 2", 7), pixels("Page 4", 7)
	if slices.Equal(prev, next) || slices.Equal(current, ordinary) {
		t.Fatal("expected distinct chevrons and a visible current mark")
	}
	tt.SetDirection(ui.RightToLeft)
	if !slices.Equal(prev, pixels("Next page", 34)) || !slices.Equal(next, pixels("Previous page", 34)) {
		t.Error("chevrons did not reverse with the layout")
	}
	if !slices.Equal(current, pixels("Page 2", 7)) || !slices.Equal(ordinary, pixels("Page 4", 7)) {
		t.Error("current mark did not follow its page")
	}
}

func TestPageNavMirrorsMovingNumerals(t *testing.T) {
	const width = 420
	page := 2
	direction := ui.LeftToRight
	pager := func(dir *ui.Direction) *ui.Tester {
		return ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Center().Direction(*dir).Children(func() {
				table.PageNav(c.Key("pager"), table.PageNavOptions{Page: page, PageCount: 19})
			})
		}, width, 100)
	}
	ltr := ui.LeftToRight
	reference, moving := pager(&ltr), pager(&direction)

	page = 5
	reference.Frame()
	moving.Frame()
	reference.Advance(50 * time.Millisecond)
	moving.Advance(50 * time.Millisecond)
	direction = ui.RightToLeft
	moving.Frame()
	// The outgoing 1 and incoming 6 cross opposite edges in this frame.
	fullInk := pageNavNumeralContrast(t, reference, "4")
	for _, numeral := range []string{"1", "6"} {
		a, b := pageNavNumeralContrast(t, reference, numeral), pageNavNumeralContrast(t, moving, numeral)
		if a <= 0 || a >= fullInk || a != b {
			t.Fatalf("fading %s: LTR contrast %d, RTL %d, full %d", numeral, a, b, fullInk)
		}
	}
	for _, target := range []int{5, 6, 4, 19, 2} {
		page = target
		reference.Frame()
		moving.Frame()
		for frame := range 5 {
			if !moving.FramePending() {
				t.Fatalf("motion stopped at page %d, frame %d", target, frame)
			}
			left, right := pageNumerals(reference.Texts()), pageNumerals(moving.Texts())
			if !slices.Equal(left, right) {
				t.Fatalf("page %d frame %d: LTR numerals %v, RTL %v", target, frame, left, right)
			}
			// Text boxes include clipped incoming buttons and outgoing decorative numerals.
			for _, label := range append(left, fmt.Sprintf("第 %d 页", page)) {
				a, aOK := reference.Find(label)
				b, bOK := moving.Find(label)
				if !aOK || !bOK || pageNavTestAbs(a.W-b.W) > .02 || a.W > 0 && pageNavTestAbs(a.X+a.W+b.X-width) > .02 {
					t.Fatalf("page %d frame %d: %q LTR=%+v RTL=%+v", target, frame, label, a, b)
				}
			}
			reference.Advance(time.Second / 60)
			moving.Advance(time.Second / 60)
		}
	}
}

func pageNavNumeralContrast(t *testing.T, tt *ui.Tester, numeral string) int {
	t.Helper()
	r, ok := tt.Find(numeral)
	if !ok {
		t.Fatalf("missing numeral %q", numeral)
	}
	img := tt.Image()
	background := img.RGBAAt(0, 0)
	peak := 0
	for _, p := range cloneRectPixels(img, r) {
		peak = max(peak, pixelRGBDiff(p, background))
	}
	return peak
}
