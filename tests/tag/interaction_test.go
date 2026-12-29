package tag_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHeldSpaceInterrupted(t *testing.T) {
	for _, action := range []string{"pointer", "enter"} {
		t.Run(action, func(t *testing.T) {
			selected := ui.NewSignalFunc([]string{}, slices.Equal)
			calls := 0
			h := testkit.New(t, func() {
				tag.AnimatedTags(selected, sampleAnimatedItems()[:1], tag.AnimatedTagsOptions{OnChange: func([]string) { calls++ }})
			}, testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Key(0, ui.KeyTab)
			h.KeyPress(0, ui.KeySpace)
			if action == "pointer" {
				h.MustClick("Add Code Search")
			} else {
				h.Key(0, ui.KeyEnter)
			}
			h.KeyRelease(0, ui.KeySpace)
			if calls != 1 || len(selected.Peek()) != 1 {
				t.Fatalf("calls %d selection %v", calls, selected.Peek())
			}
			h.Key(0, ui.KeySpace)
			if calls != 2 || len(selected.Peek()) != 0 {
				t.Fatal("fresh space did not work")
			}
		})
	}
}

func TestCatalogFocusWithoutCallback(t *testing.T) {
	selected := ui.NewSignalFunc([]string{"search", "terminal"}, slices.Equal)
	h := testkit.New(t, func() {
		tag.AnimatedTags(selected, func() []tag.AnimatedItem {
			if len(selected.Get()) == 2 {
				return sampleAnimatedItems()[:2]
			}
			return []tag.AnimatedItem{{ID: "fresh", Label: "Fresh"}}
		}, tag.AnimatedTagsOptions{})
	}, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyDelete)
	h.Frame()
	if !h.Focused("Add Fresh") {
		t.Fatal("replacement button lost focus")
	}
}

func TestLongClearHeading(t *testing.T) {
	selected := ui.NewSignalFunc([]string{"search"}, slices.Equal)
	title, clearLabel := ui.NewSignal("Selected"), ui.NewSignal("Clear")
	h := testkit.New(t, func() {
		tag.AnimatedTags(selected, sampleAnimatedItems()[:1], tag.AnimatedTagsOptions{
			ShowClear: true, SelectedTitle: title.Get, ClearLabel: clearLabel.Get,
		})
	}, testkit.WithSize(220, 200))
	title.Set("Chosen")
	clearLabel.Set(strings.Repeat("W", 55))
	h.SettleFrames(2)
	if r := h.MustAccessByRole(ui.RoleText, "Chosen").Bounds; r.W < 30 {
		t.Fatalf("heading %v", r)
	}
}

func TestNilCheckClickFocus(t *testing.T) {
	h := testkit.New(t, func() { ui.Button("Before"); tag.CheckableTag(nil, "Missing", tag.Options{}) })
	h.Key(0, ui.KeyTab)
	if node := h.MustAccessByRole(ui.RoleCheckBox, "Missing"); !node.Disabled || node.Checked || node.Focusable || node.Focused {
		t.Errorf("unbound checkbox accessibility = %+v", node)
	}
	h.MustClick("Missing")
	if h.Focused("Missing") || !h.Focused("Before") {
		t.Fatal("disabled checkbox took focus")
	}
	if h.Focus("Missing") == nil || !h.Focused("Before") {
		t.Fatal("disabled checkbox accepted a focus request")
	}
}

func TestRTLLinkIconClearance(t *testing.T) {
	glyph := ui.MustParseSVG([]byte(`<svg viewBox="0 0 13 13"><path d="M0 0H13V1H0Z"/></svg>`))
	h := testkit.New(t, func() {
		tag.LinkTag("WWWWWWW", "https://example.org", tag.LinkTagOptions{Icon: func() *ui.SVG { return glyph }})
	}, testkit.WithSize(240, 50))
	h.SetDirection(ui.RightToLeft)
	h.SettleFrames(2)
	r := h.MustAccessByRole(ui.RoleLink, "WWWWWWW").Bounds
	x, y := int(r.X+r.W)-7, int(r.Y+r.H/2)
	bg := h.Image().RGBAAt(x, y)
	for i := x - 11; i <= x; i++ {
		for j := y - 3; j <= y+3; j++ {
			if h.Image().RGBAAt(i, j) != bg {
				t.Fatalf("ink at %d,%d in icon gap %v", i, j, r)
			}
		}
	}
}

func TestPalettePillFirstFrame(t *testing.T) {
	for _, v := range []tag.Variant{tag.Solid, tag.Subtle} {
		scoped := ui.NewSignal(theme.Theme(true))
		h := testkit.New(t, func() {
			ui.Themed(scoped).Children(func() {
				tag.AnimatedTags(ui.NewSignalFunc([]string{"a"}, slices.Equal), []tag.AnimatedItem{{ID: "a", Label: "Custom", Color: s.Palette.Danger, Icon: icons.Layers()}}, tag.AnimatedTagsOptions{Variant: v})
			})
		}, testkit.WithSize(330, 200), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)
		scoped.Set(theme.Theme(false))
		h.Frame()
		r := h.MustAccessByRole(ui.RoleButton, "Remove Custom").Bounds
		first := bytes.Clone(h.Image().Pix)
		h.SettleFrames(2)
		img := h.Image()
		for y := int(r.Y) + 3; y < int(r.Y+r.H)-3; y++ {
			a, b := img.PixOffset(int(r.X)+3, y), img.PixOffset(int(r.X+r.W)-3, y)
			if !bytes.Equal(first[a:b], img.Pix[a:b]) {
				t.Errorf("variant %v stale row %d", v, y)
				break
			}
		}
	}
}

func TestSpinPaintUsesBoundGlyph(t *testing.T) {
	calls := 0
	h := testkit.New(t, func() {
		tag.Tag("Work", tag.Options{Spin: prop.True, Icon: func() *ui.SVG { calls++; return icons.Layers() }})
	}, testkit.WithReduceMotion(false))
	h.SettleFrames(2)
	before := calls
	h.Advance(100 * time.Millisecond)
	if calls != before {
		t.Fatalf("paint read icon %d times", calls-before)
	}
}

func BenchmarkSpinPaint(b *testing.B) {
	h := testkit.New(b, func() { tag.Tag("Work", tag.Options{Spin: prop.True, Icon: icons.Layers}) }, testkit.WithSize(100, 44), testkit.WithReduceMotion(false))
	b.ReportAllocs()
	for b.Loop() {
		h.Advance(60 * time.Millisecond)
	}
}

func TestTagHoverInk(t *testing.T) {
	view := func(spin prop.Bool) []byte {
		h := testkit.New(t, func() { tag.CheckableTag(ui.NewSignal(false), "Hover", tag.Options{Icon: icons.Layers, Spin: spin}) }, testkit.WithSize(140, 40), testkit.WithReduceMotion(true))
		h.MustHover("Hover")
		h.SettleFrames(2)
		return bytes.Clone(h.Image().Pix)
	}
	if !bytes.Equal(view(nil), view(prop.True)) {
		t.Fatal("unchecked hover differs with spin enabled")
	}
}

func TestAnimatedTagsResizeWrap(t *testing.T) {
	h := testkit.New(t, func() {
		tag.AnimatedTags(ui.NewSignalFunc([]string{}, slices.Equal), sampleAnimatedItems()[:2], tag.AnimatedTagsOptions{})
	}, testkit.WithSize(450, 300))
	h.SetLocale("en")
	bounds := func() ui.Rect { return h.MustAccessByRole(ui.RoleButton, "Add Terminal").Bounds }
	start := bounds()
	h.Resize(205, 300)
	h.SettleFrames(2)
	middle := bounds()
	h.SettleMotion(time.Second)
	end := bounds()
	if end.Y <= start.Y || middle.H >= start.H {
		t.Fatalf("wrap %v -> %v -> %v", start, middle, end)
	}
}

func TestNarrowPillInk(t *testing.T) {
	h := testkit.New(t, func() {
		tag.AnimatedTags(ui.NewSignalFunc([]string{}, slices.Equal), sampleAnimatedItems()[:1], tag.AnimatedTagsOptions{})
	}, testkit.WithSize(68, 300), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	r := h.MustAccessByRole(ui.RoleButton, "Add Code Search").Bounds
	img := h.Image()
	for y := int(r.Y) + 2; y < int(r.Y+r.H)-2; y++ {
		for x := int(r.X+r.W) + 1; x < 68; x++ {
			if img.RGBAAt(x, y) != img.RGBAAt(0, y) {
				t.Fatalf("ink outside %v at %d %d", r, x, y)
			}
		}
	}
}

func TestExplicitToneIsolation(t *testing.T) {
	calls := 0
	testkit.New(t, func() {
		tag.AnimatedTags(ui.NewSignalFunc([]string{"a"}, slices.Equal), []tag.AnimatedItem{{ID: "a", Label: "A", Tone: tag.Success}}, tag.AnimatedTagsOptions{Tone: func() tag.Tone { calls++; return tag.Brand }})
	})
	if calls != 0 {
		t.Fatalf("read fallback %d times", calls)
	}
}

func TestTagHeldKeys(t *testing.T) {
	t.Run("delete", func(t *testing.T) {
		selected := ui.NewSignalFunc([]string{"search"}, slices.Equal)
		calls := 0
		h := testkit.New(t, func() {
			ui.Shortcut(0, ui.KeyDelete, func() { calls++ })
			tag.AnimatedTags(selected, sampleAnimatedItems()[:1], tag.AnimatedTagsOptions{})
		}, testkit.WithReduceMotion(true))
		h.Key(0, ui.KeyTab)
		h.KeyPress(0, ui.KeyDelete)
		h.KeyRepeat(0, ui.KeyDelete)
		h.KeyRelease(0, ui.KeyDelete)
		if calls != 0 || len(selected.Peek()) != 0 {
			t.Fatalf("host calls=%d selected=%v", calls, selected.Peek())
		}
		h.Key(0, ui.KeyDelete)
		if calls != 1 {
			t.Fatal("fresh Delete on available tag did not reach host")
		}
	})
	t.Run("enter", func(t *testing.T) {
		checked := ui.NewSignal(false)
		h := testkit.New(t, func() {
			tag.LinkTag("Docs", "https://example.org", tag.LinkTagOptions{External: true})
			tag.CheckableTag(checked, "Mark", tag.Options{})
		})
		for range 2 {
			h.Key(0, ui.KeyTab)
			h.KeyPress(0, ui.KeyEnter)
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRelease(0, ui.KeyEnter)
		}
		if len(h.OpenedURLs()) != 1 || !checked.Peek() {
			t.Fatalf("opened=%v checked=%v", h.OpenedURLs(), checked.Peek())
		}
	})
}

func TestHeldDeleteFollowsTagFocus(t *testing.T) {
	selected := ui.NewSignalFunc([]string{"search"}, slices.Equal)
	items := ui.NewSignalFunc(sampleAnimatedItems()[:2], nil)
	calls := 0
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyDelete, func() { calls++ })
		tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{OnChange: func([]string) { items.Set(items.Peek()[1:]) }})
	}, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Key(0, ui.KeyTab)
	h.KeyPress(0, ui.KeyDelete)
	if !h.Focused("Add Terminal") {
		t.Fatal("focus did not follow the replacement")
	}
	h.KeyRepeat(0, ui.KeyDelete)
	h.KeyRelease(0, ui.KeyDelete)
	if calls != 0 {
		t.Fatalf("host received %d repeats", calls)
	}
	h.KeyPress(0, ui.KeyDelete)
	h.KeyRepeat(0, ui.KeyDelete)
	h.KeyRelease(0, ui.KeyDelete)
	if calls != 2 {
		t.Fatalf("fresh host presses=%d", calls)
	}
}
