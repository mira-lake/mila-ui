package testkit

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestRuntimeProbesObserveMyGoState(t *testing.T) {
	var h1, h2 ui.Handle
	bindSecond := false
	blur := float32(0)
	animate := false
	extraRects := false

	var refs int
	var ctxLayers, painterLayers int
	var ctxMotions int
	var drawOps int

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(ui.RGB(20, 24, 30)).DrawOver(func(p *ui.Painter, _ ui.Rect) {
			painterLayers = ActiveEffectLayers(t, p)
			drawOps = DrawOpCount(t, p)
		}).Children(func() {
			ui.Box(c.Key("first")).Size(40, 20).Bind(&h1)
			if bindSecond {
				ui.Box(c.Key("second")).Size(40, 20).Bind(&h2)
			}
			box := ui.Box(c.Key("animated")).Size(80, 40).Background(ui.RGB(60, 80, 120))
			if blur > 0 {
				box.Blur(blur)
			}
			if animate {
				box.Opacity(box.Animate("opacity", 0.5, 200*time.Millisecond))
			}
			box.Children(func() {
				ui.Box(c).Size(30, 16).Background(ui.RGB(180, 200, 240))
				ui.Text(c, "Probe")
			})
			if extraRects {
				for range 6 {
					ui.Box(c).Size(10, 10).Background(ui.RGB(220, 100, 100))
				}
			}
		})
		refs = RegisteredRefs(t, c)
		ctxLayers = ActiveEffectLayers(t, c)
		ctxMotions = ActiveMotionCount(t, c)
	}, 240, 160)

	initialRefs := refs
	if initialRefs <= 0 {
		t.Fatalf("RegisteredRefs = %d, want > 0", initialRefs)
	}
	bindSecond = true
	tt.Frame()
	if refs != initialRefs+1 {
		t.Fatalf("RegisteredRefs after binding second handle = %d, want %d", refs, initialRefs+1)
	}

	paintsBefore := PaintCount(t, tt)
	if paintsBefore == 0 {
		t.Fatal("PaintCount = 0 after initial frames, want > 0")
	}
	extraRects = true
	opsBefore := drawOps
	tt.Frame()
	if PaintCount(t, tt) <= paintsBefore {
		t.Fatalf("PaintCount did not advance after frame: before=%d after=%d", paintsBefore, PaintCount(t, tt))
	}
	if drawOps <= opsBefore {
		t.Fatalf("DrawOpCount did not increase with extra elements: before=%d after=%d", opsBefore, drawOps)
	}

	if got := ActiveEffectLayers(t, tt); got != 0 || ctxLayers != 0 || painterLayers != 0 {
		t.Fatalf("rest effect layers = (tester=%d ctx=%d painter=%d), want all 0", got, ctxLayers, painterLayers)
	}
	blur = 6
	tt.Frame()
	if got := ActiveEffectLayers(t, tt); got == 0 || painterLayers == 0 {
		t.Fatalf("blurred effect layers = (tester=%d painter=%d), want > 0", got, painterLayers)
	}
	blur = 0
	tt.Frame()
	if got := ActiveEffectLayers(t, tt); got != 0 {
		t.Fatalf("cleared blur effect layers = %d, want 0", got)
	}

	if got := ActiveMotionCount(t, tt); got != 0 || ctxMotions != 0 {
		t.Fatalf("cold ActiveMotionCount = (tester=%d ctx=%d), want 0", got, ctxMotions)
	}
	animate = true
	tt.Frame()
	if got := ActiveMotionCount(t, tt); got != 1 || ctxMotions != 1 {
		t.Fatalf("animated ActiveMotionCount = (tester=%d ctx=%d), want 1", got, ctxMotions)
	}
}

type failCaptureTB struct {
	testing.TB
	failed  bool
	message string
}

func (f *failCaptureTB) Helper() {}

func (f *failCaptureTB) Fatal(args ...any) {
	f.failed = true
	f.message = fmt.Sprint(args...)
	runtime.Goexit()
}

func (f *failCaptureTB) Fatalf(format string, args ...any) {
	f.failed = true
	f.message = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

func expectProbeFatal(t *testing.T, name string, fn func(testing.TB)) {
	t.Helper()
	fb := &failCaptureTB{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn(fb)
	}()
	<-done
	if !fb.failed {
		t.Fatalf("%s did not fail loudly on invalid input", name)
	}
}

func TestRuntimeProbesFailLoudOnInvalidInputs(t *testing.T) {
	expectProbeFatal(t, "RegisteredRefs(nil)", func(tb testing.TB) {
		RegisteredRefs(tb, nil)
	})
	expectProbeFatal(t, "RegisteredRefs(zero)", func(tb testing.TB) {
		RegisteredRefs(tb, &ui.Context{})
	})
	expectProbeFatal(t, "PaintCount(nil)", func(tb testing.TB) {
		PaintCount(tb, nil)
	})
	expectProbeFatal(t, "PaintCount(zero)", func(tb testing.TB) {
		PaintCount(tb, &ui.Tester{})
	})
	expectProbeFatal(t, "ActiveEffectLayers(nil)", func(tb testing.TB) {
		ActiveEffectLayers(tb, (*ui.Context)(nil))
	})
	expectProbeFatal(t, "ActiveEffectLayers(zero)", func(tb testing.TB) {
		ActiveEffectLayers(tb, &ui.Tester{})
	})
	expectProbeFatal(t, "ActiveMotionCount(nil)", func(tb testing.TB) {
		ActiveMotionCount(tb, (*ui.Tester)(nil))
	})
	expectProbeFatal(t, "ActiveMotionCount(zero)", func(tb testing.TB) {
		ActiveMotionCount(tb, &ui.Context{})
	})
	expectProbeFatal(t, "DrawOpCount(nil)", func(tb testing.TB) {
		DrawOpCount(tb, nil)
	})
	expectProbeFatal(t, "DrawOpCount(zero)", func(tb testing.TB) {
		DrawOpCount(tb, &ui.Painter{})
	})
	expectProbeFatal(t, "runtimeStruct(missing-rt)", func(tb testing.TB) {
		type badOwner struct{ other int }
		runtimeStruct(tb, &badOwner{}, "*badOwner")
	})
	expectProbeFatal(t, "runtimeStatesMap(missing-states)", func(tb testing.TB) {
		type badEngine struct{ other int }
		type badOwner struct{ rt *badEngine }
		runtimeStatesMap(tb, &badOwner{rt: &badEngine{}}, "*badOwner")
	})

	// Reject same-Kind wrong concrete types (type drift protection).
	expectProbeFatal(t, "registeredRefs(wrong-elem-type)", func(tb testing.TB) {
		type badEngine struct{ refs []int }
		registeredRefsFromRuntime(tb, reflect.ValueOf(badEngine{refs: []int{1}}))
	})
	expectProbeFatal(t, "paintCount(uint32-paints)", func(tb testing.TB) {
		type badEngine struct {
			paints     uint32
			partPaints int
		}
		paintCountFromRuntime(tb, reflect.ValueOf(badEngine{paints: 1}))
	})
	expectProbeFatal(t, "paintCount(int32-partPaints)", func(tb testing.TB) {
		type badEngine struct {
			paints     uint64
			partPaints int32
		}
		paintCountFromRuntime(tb, reflect.ValueOf(badEngine{paints: 1}))
	})
	expectProbeFatal(t, "validateStatesMap(wrong-key-and-elem-type)", func(tb testing.TB) {
		type fakeState struct{ effectLayer *ui.Canvas }
		m := map[string]*fakeState{"k": {}}
		validateStatesMap(tb, reflect.ValueOf(m), "*fake")
	})
	expectProbeFatal(t, "drawOpCount(wrong-scene-type)", func(tb testing.TB) {
		type fakeScene struct{ Ops []int }
		type fakePainter struct{ s *fakeScene }
		drawOpCountFromPainterValue(tb, reflect.ValueOf(&fakePainter{s: &fakeScene{}}))
	})

	// Build a genuine typed map[uint64]*ui.state from a live Tester to test
	// nil states map and nil *state value rejection without weakening type checks.
	tt := ui.NewTester(func(c *ui.Context) { ui.Box(c).Size(10, 10) }, 64, 64)
	realStates, _ := runtimeStatesMap(t, tt, "*ui.Tester")
	statesMapType := realStates.Type()

	nilStates := reflect.Zero(statesMapType)
	expectProbeFatal(t, "activeEffectLayers(nil-states-map)", func(tb testing.TB) {
		activeEffectLayersFromStates(tb, nilStates, "*ui.Tester")
	})
	expectProbeFatal(t, "activeMotionCount(nil-states-map)", func(tb testing.TB) {
		activeMotionCountFromStates(tb, nilStates, "*ui.Tester")
	})

	corruptStates := reflect.MakeMap(statesMapType)
	corruptStates.SetMapIndex(reflect.ValueOf(uint64(77)), reflect.Zero(statesMapType.Elem()))
	for _, tc := range []struct {
		name string
		fn   func(testing.TB)
	}{
		{"activeEffectLayers(nil-state-entry)", func(tb testing.TB) { activeEffectLayersFromStates(tb, corruptStates, "*ui.Tester") }},
		{"activeMotionCount(nil-state-entry)", func(tb testing.TB) { activeMotionCountFromStates(tb, corruptStates, "*ui.Tester") }},
	} {
		fb := &failCaptureTB{TB: t}
		done := make(chan struct{})
		go func() {
			defer close(done)
			tc.fn(fb)
		}()
		<-done
		if !fb.failed || !strings.Contains(fb.message, "77") {
			t.Fatalf("%s failed=%v msg=%q, want fatal naming key 77", tc.name, fb.failed, fb.message)
		}
	}
}
