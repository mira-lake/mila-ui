package slider_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
)

func TestInputDraftTransitions(t *testing.T) {
	for _, name := range []string{"focus", "host", "modified tab", "outside press", "preedit", "preedit repeated write", "error reuse"} {
		t.Run(name, func(t *testing.T) {
			v := ui.NewSignal(50.)
			hidden := ui.NewSignal(false)
			var next ui.Element
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.Column().Hidden(hidden).Children(func() {
						slider.Input(v, 0, 1000, slider.SliderInputOptions{Options: slider.Options{Step: 10}, InputLabel: prop.Str("Exact")})
					})
					next = ui.Button("Next")
				})
			}, testkit.WithSize(360, 160))
			field := func() ui.AccessInfo { return sliderAccess(t, h, ui.RoleTextField, "Exact") }
			if name == "host" {
				v.Set(33)
				h.Frame()
				h.MustClick("Exact")
				h.Key(0, ui.KeyTab)
				h.Frame()
				if field().Invalid {
					t.Error("unedited host value marked invalid")
				}
				return
			}
			h.MustClick("Exact")
			h.Key(ui.Ctrl, ui.KeyA)
			h.Type("30")
			h.Frame()
			switch name {
			case "focus":
				next.Focus()
				h.Frame()
				h.Frame()
				if v.Peek() != 30 {
					t.Errorf("after focus transfer got %g", v.Peek())
				}
			case "modified tab", "outside press":
				if name == "modified tab" {
					h.Key(ui.Ctrl, ui.KeyTab)
				} else {
					h.PressButton(ui.Point{X: 300, Y: 140}, 1, 1)
				}
				if !field().Focused {
					t.Fatal("editor lost focus before hide")
				}
				hidden.Set(true)
				h.Frame()
				if v.Peek() != 50 {
					t.Errorf("hide committed %g", v.Peek())
				}
			case "preedit", "preedit repeated write":
				h.Compose("9", 1)
				want, text := 30., "30"
				if name == "preedit repeated write" {
					v.Set(30)
					ui.Flush()
					want, text = 40, "40"
				}
				v.Set(want)
				h.Frame()
				if active, off := h.TextInputActive(); !active || !off {
					t.Errorf("missing platform cancellation: active=%t off=%t", active, off)
				}
				h.Frame()
				if active, off := h.TextInputActive(); !active || off {
					t.Fatalf("input method did not resume: active=%t off=%t", active, off)
				}
				if !field().Focused {
					t.Fatal("host replacement lost focus")
				}
				h.MustClick("Next")
				h.Frame()
				if v.Peek() != want || field().Value != text || field().Invalid {
					t.Errorf("after blur got %g, draft %q", v.Peek(), field().Value)
				}
			case "error reuse":
				h.Type("1")
				h.Key(0, ui.KeyEnter)
				h.Frame()
				if len(field().ErrorMessage) != 1 {
					t.Fatal("missing error description")
				}
				h.Key(ui.Ctrl, ui.KeyA)
				h.Type("31")
				h.Frame()
				h.AssertBudget("reshow error", testkit.Budget{Made: testkit.Zero}, func() { h.Key(0, ui.KeyEnter); h.Frame() })
				if len(field().ErrorMessage) != 1 {
					t.Fatal("missing repeated error description")
				}
			}
		})
	}
}

func TestInputNonFiniteWidth(t *testing.T) {
	measure := func(width float32) float32 {
		h := testkit.New(t, func() {
			slider.Input(nil, 0, 100, slider.SliderInputOptions{InputWidth: width, InputLabel: prop.Str("Exact")})
		}, testkit.WithSize(360, 120))
		return sliderAccess(t, h, ui.RoleTextField, "Exact").Bounds.W
	}
	want := measure(80)
	for _, width := range []float32{float32(math.NaN()), float32(math.Inf(1))} {
		if got := measure(width); got != want {
			t.Errorf("width %g: got %g", width, got)
		}
	}
}

func TestInputDisabledNativeDimming(t *testing.T) {
	render := func(explicit bool) *testkit.Harness {
		return testkit.New(t, func() {
			el := slider.Input(nil, 0, 100, slider.SliderInputOptions{}).Disabled(true)
			if explicit {
				el.DimDisabled(false)
			}
		}, testkit.WithoutTheme(), testkit.WithSize(360, 120))
	}
	if !testkit.ImagesEqual(render(false).SnapshotRGBA(), render(true).SnapshotRGBA()) {
		t.Error("native theme dims disabled input twice")
	}
}

func TestRangeNaNMaximumPosition(t *testing.T) {
	hi := ui.NewSignal(math.NaN())
	h := testkit.New(t, func() { slider.RangeSlider(ui.NewSignal(20.), hi, 0, 100, slider.Options{Label: prop.Str("Budget")}) }, testkit.WithSize(300, 100))
	h.SetLocale("en")
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		h.SetDirection(dir)
		hi.Set(math.NaN())
		h.Frame()
		bound := func() ui.Rect { return sliderAccess(t, h, ui.RoleSlider, "Budget maximum").Bounds }
		got := bound()
		hi.Set(100)
		h.Frame()
		if want := bound(); got != want {
			t.Errorf("direction %v: high NaN at %v, want %v", dir, got, want)
		}
	}
}

func TestElasticReactivePalette(t *testing.T) {
	col := ui.NewSignal(s.Palette.Accent)
	h := testkit.New(t, func() { slider.ElasticSlider(ui.NewSignal(65.), 0, 100, slider.ElasticSliderOptions{Color: col.Get}) }, testkit.WithSize(300, 100))
	h.SettleFrames(4)
	before := h.SnapshotRGBA()
	col.Set(s.Palette.Danger)
	h.Frame()
	if testkit.ImagesEqual(before, h.SnapshotRGBA()) {
		t.Error("palette change did not repaint")
	}
}

func TestKeyboardFromInvalidValue(t *testing.T) {
	for _, kind := range []string{"single", "elastic"} {
		t.Run(kind, func(t *testing.T) {
			v := ui.NewSignal(math.NaN())
			changes := 0
			onChange := func() { changes++ }
			h := testkit.New(t, func() {
				if kind == "elastic" {
					slider.ElasticSlider(v, 0, 100, slider.ElasticSliderOptions{Step: 5, OnChange: onChange})
				} else {
					slider.Slider(v, 0, 100, slider.Options{Step: 5, OnChange: onChange})
				}
			})
			h.Key(0, ui.KeyTab)
			for _, tc := range []struct {
				start float64
				key   ui.Key
				want  float64
			}{{math.NaN(), ui.KeyHome, 0}, {math.NaN(), ui.KeyLeft, 0}, {150, ui.KeyLeft, 95}, {math.Inf(1), ui.KeyLeft, 95}, {-25, ui.KeyRight, 5}} {
				v.Set(tc.start)
				h.Frame()
				changes = 0
				h.Key(0, tc.key)
				if v.Peek() != tc.want || changes != 1 {
					t.Errorf("from %g via %v: got %g, changes %d, want %g once", tc.start, tc.key, v.Peek(), changes, tc.want)
				}
			}
		})
	}
}

func BenchmarkHiddenBubbleMount(b *testing.B) {
	for b.Loop() {
		tt := ui.NewTester(func() {
			ui.Column().Children(func() {
				slider.Slider(nil, 0, 100, slider.Options{HideBubble: true})
				slider.RangeSlider(nil, nil, 0, 100, slider.Options{HideBubble: true})
			})
		}, 320, 120)
		tt.Close()
	}
}

func TestDragOutsideListener(t *testing.T) {
	for _, kind := range []string{"single", "range", "elastic"} {
		t.Run(kind, func(t *testing.T) {
			v, hi := ui.NewSignal(20.), ui.NewSignal(90.)
			var el ui.Element
			outside, commits, cancels := 0, 0, 0
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					switch kind {
					case "single":
						el = slider.Slider(v, 0, 100, slider.Options{})
					case "range":
						el = slider.RangeSlider(v, hi, 0, 100, slider.Options{})
					case "elastic":
						el = slider.ElasticSlider(v, 0, 100, slider.ElasticSliderOptions{OnCommit: func() { commits++ }, OnCancel: func() { cancels++ }})
					}
					el.OnPressOutside(func() { outside++ })
				})
			}, testkit.WithSize(320, 160))
			r := el.LayoutBounds()
			y := r.Y + r.H/2
			pressXY(h, 65, y)
			moveXY(h, 120, y)
			if v.Peek() <= 20 || outside != 0 || cancels != 0 {
				t.Fatalf("self press interrupted drag: value=%g outside=%d cancels=%d", v.Peek(), outside, cancels)
			}
			blank := ui.Point{X: 120, Y: 140}
			h.PressButton(blank, 1, 1)
			frozen := v.Peek()
			moveXY(h, 220, y)
			releaseXY(h, 220, y)
			h.ReleaseButton(blank, 1)
			if outside != 1 || v.Peek() != frozen || commits != 0 || hi.Peek() != 90 {
				t.Errorf("outside=%d value=%g (was %g) high=%g commits=%d", outside, v.Peek(), frozen, hi.Peek(), commits)
			}
			if kind == "elastic" && (v.Peek() != 20 || cancels != 1) {
				t.Errorf("rollback value=%g cancels=%d", v.Peek(), cancels)
			}
		})
	}
}

func TestHiddenBubbleSize(t *testing.T) {
	var controls [2]ui.Element
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			opts := slider.Options{HideBubble: true}
			controls[0] = slider.Slider(nil, 0, 100, opts)
			controls[1] = slider.RangeSlider(nil, nil, 0, 100, opts)
		})
	}, testkit.WithSize(320, 120))
	h.Resize(400, 120)
	h.Frame()
	// A newly requested size reader is zero until the next layout.
	// An existing bubble subscription would already have measured the track.
	for i, el := range controls {
		if el.LayoutBounds().W <= 0 {
			t.Fatal("track missing from layout")
		}
		if got := el.Size().Peek(); got != (ui.Size{}) {
			t.Errorf("track %d has an unused size subscription: %v", i, got)
		}
	}
}

func BenchmarkHiddenBubbleResize(b *testing.B) {
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			slider.Slider(nil, 0, 100, slider.Options{HideBubble: true})
			slider.RangeSlider(nil, nil, 0, 100, slider.Options{HideBubble: true})
		})
	}, 320, 120)
	defer tt.Close()
	width := float32(320)
	for b.Loop() {
		width = 720 - width
		tt.Resize(width, 120)
	}
}
