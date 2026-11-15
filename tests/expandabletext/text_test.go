package expandabletext_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"strings"
	"testing"
	"time"
)

func TestMeasuredOverflowAndHostState(t *testing.T) {
	open := false
	value := strings.Repeat("中文 English text mixed with long instructions. ", 15) + "\n\nhttps://example.org/" + strings.Repeat("long", 60)
	width := float32(300)
	var root ui.Handle
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			c.Key("message-id")
			expandabletext.Text(c, &open, value, expandabletext.Options{Lines: 3, ReduceMotion: true}).Width(width).Bind(&root)
		})
	}, 800, 1200)
	tt.Advance(time.Second)
	if _, ok := tt.Find("Read more"); !ok {
		t.Fatal("missing overflow trigger")
	}
	if err := tt.Click("Read more"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !open {
		t.Fatal("click did not update host state")
	}
	if _, ok := tt.Find(value); !ok {
		t.Fatal("original text missing")
	}
	value = "Short text."
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := tt.Find("Show less"); ok {
		t.Fatal("short content has toggle")
	}
	if !open {
		t.Fatal("render overwrote host intent")
	}
}

func TestWidthTypographyAndIndependentIdentity(t *testing.T) {
	width := float32(180)
	size := float32(14)
	body := "中文 English words with a wrapping line and instructions."
	a, b := false, false
	reverse := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			build := func(id string, open *bool) {
				c.Key(id)
				expandabletext.Text(c, open, body, expandabletext.Options{Lines: 2, FontSize: size, ReduceMotion: true}).Width(width)
			}
			if reverse {
				build("b", &b)
				build("a", &a)
			} else {
				build("a", &a)
				build("b", &b)
			}
		})
	}, 900, 1000)
	tt.Frame()
	if _, ok := tt.Find("Read more"); !ok {
		t.Fatal("narrow text should overflow")
	}
	a = true
	reverse = true
	tt.Frame()
	if !a || b {
		t.Fatal("state crossed identity")
	}
	width = 800
	tt.Frame()
	if _, ok := tt.Find("Read more"); ok {
		t.Fatal("wide short content retained toggle")
	}
	size = 64
	tt.Frame()
	if _, ok := tt.Find("Read more"); !ok {
		t.Fatal("font change did not remeasure")
	}
}

func TestMotionReversalAndRemovalStop(t *testing.T) {
	open, visible := false, true
	value := strings.Repeat("A readable paragraph with 中文 text. ", 25)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			if visible {
				c.Key("stable")
				expandabletext.Text(c, &open, value, expandabletext.Options{}).Width(300)
			}
		})
	}, 500, 1400)
	tt.Frame()
	for i := 0; i < 5; i++ {
		open = !open
		tt.Frame()
		tt.Advance(60 * time.Millisecond)
	}
	tt.Advance(2 * time.Second)
	if tt.FramePending() {
		t.Fatal("resting motion keeps frames pending")
	}
	visible = false
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("removed text keeps frames pending")
	}
}

func TestNativeSelectionAndKeyboard(t *testing.T) {
	value := strings.Repeat("Native selection 中文. ", 12)
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Children(func() {
			c.Key("message")
			expandabletext.Text(c, &open, value, expandabletext.Options{ReduceMotion: true}).Width(320)
		})
	}, 600, 800)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if !open {
		t.Fatal("keyboard did not open disclosure")
	}
	r, ok := tt.Find(value)
	if !ok {
		t.Fatal("missing full value")
	}
	tt.ClickAt(r.X+20, r.Y+10)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != value {
		t.Fatalf("selection changed original value: %q", tt.Clipboard())
	}
	if err := tt.Click("Show less"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	if !open {
		t.Fatal("collapse lost trigger keyboard focus")
	}
}

func TestEmptyAndUncontrolledStayIdle(t *testing.T) {
	for _, value := range []string{"", "Short content", strings.Repeat("long words ", 100)} {
		tt := ui.NewTester(func(c *ui.Context) { expandabletext.Text(c, nil, value, expandabletext.Options{}).Width(280) }, 400, 900)
		tt.Frame()
		tt.Advance(time.Second)
		if _, ok := tt.Find("Read more"); ok {
			t.Fatal("nil state should display full content")
		}
		if tt.FramePending() {
			t.Fatal("uncontrolled content keeps requesting frames")
		}
	}
}

func TestPreviewTrimsOnlyTrailingEmptyLineBoxes(t *testing.T) {
	value := "First 中文😀\n\nSecond paragraph\n\nThird paragraph\n\nFourth paragraph"
	for _, tc := range []struct {
		lines int
		wantY float32
	}{{2, 34}, {4, 94}} {
		open := false
		tt := ui.NewTester(func(c *ui.Context) {
			expandabletext.Text(c, &open, value, expandabletext.Options{Lines: tc.lines, FontSize: 20, LineHeight: 1.5, ReduceMotion: true}).Width(500)
		}, 600, 700)
		tt.Frame()
		toggle, ok := tt.Find("Read more")
		if !ok || toggle.Y != tc.wantY {
			t.Fatalf("%d-line budget: toggle at %+v, want Y=%v (preserving interior gaps)", tc.lines, toggle, tc.wantY)
		}
		if !tt.HasText(value) {
			t.Fatal("clamp changed full original value")
		}
		if err := tt.Click("Read more"); err != nil {
			t.Fatal(err)
		}
		r, _ := tt.Find(value)
		tt.ClickAt(r.X+10, r.Y+10)
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Key(ui.Cmd, ui.KeyC)
		if tt.Clipboard() != value {
			t.Fatal("full-value selection changed paragraph breaks")
		}
	}
}
