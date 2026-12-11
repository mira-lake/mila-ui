package table_test

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPageNavRTLPointerAndKeyboardOrder(t *testing.T) {
	page := ui.NewSignal(7)
	accept := false
	var intents []int

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(12)).Direction(ui.RightToLeft).Children(func() {
			table.PageNav(func() table.PageNavOptions {
				return table.PageNavOptions{
					Page: page.Get(), PageCount: 19, ReduceMotion: true,
					OnPageChange: func(next int) {
						intents = append(intents, next)
						if accept {
							page.Set(next)
						}
					},
				}
			})
		})
	}, testkit.WithSize(420, 100), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")
	h.Frame()

	for _, label := range []string{"Previous page", "Page 5", "Page 6", "Page 7", "Page 8", "Page 9", "Next page"} {
		h.Key(0, ui.KeyTab)
		if !h.Focused(label) {
			t.Fatalf("Tab did not reach %q", label)
		}
	}
	h.Key(0, ui.KeyEnter)
	current := h.MustAccessByRole(ui.RoleButton, "Page 7")
	if !slices.Equal(intents, []int{8}) || current.Current != ui.CurrentPage {
		t.Fatalf("rejected next page: intents=%v current=%+v", intents, current)
	}

	previous := h.MustFind("Previous page")
	p := pt(previous.X+previous.W/2-36, previous.Y+previous.H/2)
	h.Press(p, 0)
	h.Advance(500 * time.Millisecond)
	if len(intents) != 1 {
		t.Fatalf("held slot emitted intents: %v", intents)
	}
	accept = true
	h.Release(p)
	current = h.MustAccessByRole(ui.RoleButton, "Page 5")
	if !slices.Equal(intents, []int{8, 5}) || current.Current != ui.CurrentPage {
		t.Fatalf("released leading slot: intents=%v current=%+v", intents, current)
	}
}

func TestPageNavHeldSlotDuringDirectionChange(t *testing.T) {
	page := ui.NewSignal(7)
	var intents []int
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			table.PageNav(func() table.PageNavOptions {
				return table.PageNavOptions{
					Page: page.Get(), PageCount: 19,
					OnPageChange: func(p int) { intents = append(intents, p) },
				}
			})
		})
	}, testkit.WithSize(420, 100), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")
	h.SetDirection(ui.RightToLeft)
	h.Frame()

	r := h.MustFind("Page 6")
	p := pt(r.X+r.W/2, r.Y+r.H/2)
	h.Press(p, 0)
	page.Set(6)
	h.Frame()
	h.Advance(time.Second / 60)
	h.SetDirection(ui.LeftToRight)
	h.Release(p)
	if len(intents) != 0 {
		t.Fatalf("release over a different page emitted %v", intents)
	}
	h.ClickAt(p)
	if !slices.Equal(intents, []int{8}) {
		t.Fatalf("fresh click at the mirrored position emitted %v, want [8]", intents)
	}
}

func TestPageNavMirrorsChevronsAndCurrentMark(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			table.PageNav(table.PageNavOptions{Page: 2, PageCount: 5, OnPageChange: func(int) {}})
		})
	}, testkit.WithSize(420, 100), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")
	h.Frame()

	pixels := func(label string, height float32) []color.RGBA {
		t.Helper()
		r := h.MustFind(label)
		r.H = height
		return cloneRectPixels(h.Image(), r)
	}
	prev, next := pixels("Previous page", 34), pixels("Next page", 34)
	current, ordinary := pixels("Page 2", 7), pixels("Page 4", 7)
	if slices.Equal(prev, next) || slices.Equal(current, ordinary) {
		t.Fatal("expected distinct chevrons and a visible current mark")
	}
	h.SetDirection(ui.RightToLeft)
	h.Frame()
	if !slices.Equal(prev, pixels("Next page", 34)) || !slices.Equal(next, pixels("Previous page", 34)) {
		t.Error("chevrons did not reverse with the layout")
	}
	if !slices.Equal(current, pixels("Page 2", 7)) || !slices.Equal(ordinary, pixels("Page 4", 7)) {
		t.Error("current mark did not follow its page")
	}
}

func TestPageNavMirrorsMovingNumerals(t *testing.T) {
	const width = 420
	pageRef := ui.NewSignal(2)
	pageMov := ui.NewSignal(2)

	reference := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			table.PageNav(func() table.PageNavOptions {
				return table.PageNavOptions{Page: pageRef.Get(), PageCount: 19}
			})
		})
	}, testkit.WithSize(width, 100), testkit.WithMode(theme.AppearanceLight))

	moving := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			table.PageNav(func() table.PageNavOptions {
				return table.PageNavOptions{Page: pageMov.Get(), PageCount: 19}
			})
		})
	}, testkit.WithSize(width, 100), testkit.WithMode(theme.AppearanceLight))

	pageRef.Set(5)
	pageMov.Set(5)
	reference.Frame()
	moving.SetDirection(ui.RightToLeft)
	reference.Advance(20 * time.Millisecond)
	moving.Advance(20 * time.Millisecond)

	fullInk := pageNavNumeralContrast(t, reference.Tester, "4")
	for _, numeral := range []string{"1", "6"} {
		a, b := pageNavNumeralContrast(t, reference.Tester, numeral), pageNavNumeralContrast(t, moving.Tester, numeral)
		if a <= 0 || a >= fullInk || a != b {
			t.Fatalf("fading %s: LTR contrast %d, RTL %d, full %d", numeral, a, b, fullInk)
		}
	}
	for _, target := range []int{5, 6, 4, 19, 2} {
		pageRef.Set(target)
		pageMov.Set(target)
		reference.Frame()
		moving.Frame()
		for frame := range 5 {
			if !moving.Animating() && !moving.FrameRequested() {
				t.Fatalf("motion stopped at page %d, frame %d", target, frame)
			}
			left, right := pageNumerals(reference.Texts()), pageNumerals(moving.Texts())
			if !slices.Equal(left, right) {
				t.Fatalf("page %d frame %d: LTR numerals %v, RTL %v", target, frame, left, right)
			}
			for _, label := range append(left, fmt.Sprintf("第 %d 页", target)) {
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
