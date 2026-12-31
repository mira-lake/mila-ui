package imageviewer_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
)

type toolbarCommand struct {
	label string
	key   ui.Key
}

func TestToolbarPressBelongsToOpening(t *testing.T) {
	preview, full := solidBitmap(1200, 600), solidBitmap(2400, 1200)
	for _, cmd := range []toolbarCommand{
		{"Zoom in", ui.KeyEqual},
		{"Zoom out", ui.KeyMinus},
		{"Fit to window", ui.Key0},
		{"Actual size", ui.Key1},
		{"Close image viewer", ui.KeyEscape},
	} {
		for _, change := range []string{"unchanged", "apply", "replace", "reopen"} {
			for _, timing := range []string{"at-release", "after-two-frames"} {
				t.Run(cmd.label+"/"+change+"/"+timing, func(t *testing.T) {
					testToolbarPress(t, cmd, change, timing == "after-two-frames", preview, full)
				})
			}
		}
	}
}

func testToolbarPress(t *testing.T, cmd toolbarCommand, change string, redraw bool, preview, full *ui.Bitmap) {
	t.Helper()
	var state imageviewer.State
	item := imageviewer.Item{Origin: imageviewer.Origin{Item: "first"}, Image: preview}
	open := func() imageviewer.Request {
		req := state.Open(item)
		if cmd.key == ui.Key0 {
			state.ActualSize() // Enable Fit on both openings.
		}
		return req
	}
	req := open()
	fit := float32(0.5) // 600 DIP stage for a 1200 px image.
	update := func() {
		switch change {
		case "apply":
			item.Image = full
			if !state.Apply(req, item) {
				t.Fatal("current request rejected the larger image")
			}
			fit = 0.25
		case "replace", "reopen":
			if change == "replace" {
				item.Origin.Item = "second"
			}
			req = open()
		}
	}
	h := releaseToolbarPress(t, &state, cmd.label, update, redraw)
	if change == "replace" || change == "reopen" {
		wantFit := cmd.key != ui.Key0
		wantScale := fit
		if !wantFit {
			wantScale = 1
		}
		checkToolbarViewport(t, &state, req, wantFit, wantScale)

		if change == "reopen" {
			h.Key(0, cmd.key)
		} else if err := h.Click(cmd.label); err != nil {
			t.Fatal(err)
		}
	}
	if cmd.key == ui.KeyEscape {
		if state.IsOpen() {
			t.Fatal("close did not dismiss the viewer")
		}
		return
	}
	wantScale := fit
	switch cmd.key {
	case ui.KeyEqual:
		wantScale = fit * 1.5
	case ui.KeyMinus:
		wantScale = fit / 1.5
	case ui.Key1:
		wantScale = 1
	}
	checkToolbarViewport(t, &state, req, cmd.key == ui.Key0, wantScale)
}

func checkToolbarViewport(t *testing.T, st *imageviewer.State, req imageviewer.Request, fitted bool, scale float32) {
	t.Helper()
	if !st.IsOpen() || st.Request() != req || st.IsFitted() != fitted || st.EffectiveScale() != scale {
		t.Fatalf("open=%v request=%v fitted=%v scale=%v, want open request=%v fitted=%v scale=%v",
			st.IsOpen(), st.Request(), st.IsFitted(), st.EffectiveScale(), req, fitted, scale)
	}
}

func releaseToolbarPress(t *testing.T, state *imageviewer.State, label string, update func(), redraw bool) *testkit.Harness {
	t.Helper()
	h := testkit.New(t, func() {
		imageviewer.Viewer(state, imageviewer.Options{})
	}, testkit.WithSize(648, 500), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	btn, ok := h.AccessByRole(ui.RoleButton, label)
	if !ok || btn.Disabled || !btn.Focusable || btn.Bounds.W <= 0 {
		t.Fatalf("expected enabled toolbar button %q, got %+v", label, btn)
	}
	pt := btn.Bounds.Center()
	h.Press(pt, 0)
	update()
	if redraw {
		h.Frame()
		h.Frame()
	}
	h.Release(pt)
	h.Frame()
	return h
}

func TestToolbarKeyboardActivationDuringUpdate(t *testing.T) {
	preview, full := solidBitmap(120, 60), solidBitmap(1200, 600)
	for _, input := range []struct {
		name string
		key  ui.Key
	}{{"shortcut", ui.KeyEqual}, {"enter", ui.KeyEnter}, {"space", ui.KeySpace}} {
		for _, change := range []string{"apply", "replace", "reopen"} {
			t.Run(input.name+"/"+change, func(t *testing.T) {
				var st imageviewer.State
				item := imageviewer.Item{Origin: imageviewer.Origin{Item: "first"}, Image: preview}
				req := st.Open(item)
				h := testkit.New(t, func() {
					imageviewer.Viewer(&st, imageviewer.Options{})
				}, testkit.WithSize(648, 500), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				focusZoomIn(t, h)
				applyChange := func() {
					item.Image = full
					switch change {
					case "apply":
						if !st.Apply(req, item) {
							t.Fatal("image upgrade rejected")
						}
					case "replace", "reopen":
						if change == "replace" {
							item.Origin.Item = "second"
						}
						req = st.Open(item)
					}
				}
				switch input.key {
				case ui.KeySpace:
					h.KeyPress(0, ui.KeySpace)
					applyChange()
					h.KeyRelease(0, ui.KeySpace)
				default:
					applyChange()
					if change == "apply" {
						h.Key(0, input.key)
					}
				}
				h.Frame()
				if change != "apply" {
					checkToolbarViewport(t, &st, req, true, 0.5)
					focusZoomIn(t, h)
					h.Key(0, input.key)
				}
				checkToolbarViewport(t, &st, req, false, 0.75)
			})
		}
	}
}

func focusZoomIn(t *testing.T, h *testkit.Harness) {
	t.Helper()
	for range 8 {
		if h.Focused("Zoom in") {
			return
		}
		h.Key(0, ui.KeyTab)
	}
	t.Fatal("Zoom in was unreachable by Tab")
}

func TestToolbarRTLWideWithActionsDoesNotWrap(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Item: "rtl-wide"},
		Image:  solidBitmap(800, 600),
	})
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill)).Direction(ui.RightToLeft).Children(func() {
			imageviewer.Viewer(&state, imageviewer.Options{
				Actions: func() {
					button.Button("Download", button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).Key("dl")
				},
			})
		})
	}, testkit.WithSize(800, 500), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.Frame()

	closeBtn, ok := h.AccessByRole(ui.RoleButton, "Close image viewer")
	if !ok {
		t.Fatal("missing close button")
	}
	dlBtn, ok := h.AccessByRole(ui.RoleButton, "Download")
	if !ok {
		t.Fatal("missing Download action button")
	}
	if closeBtn.Bounds.X >= 400 {
		t.Fatalf("RTL toolbar did not anchor to end (left) edge: close=%+v", closeBtn.Bounds)
	}
	if math.Abs(float64(dlBtn.Bounds.Y-closeBtn.Bounds.Y)) > 4 {
		t.Fatalf("RTL wide toolbar falsely wrapped Actions onto a second row: close=%+v download=%+v", closeBtn.Bounds, dlBtn.Bounds)
	}
	if closeBtn.Bounds.X+closeBtn.Bounds.W > dlBtn.Bounds.X {
		t.Fatalf("expected close button to sit to the left of Download in RTL: close=%+v download=%+v", closeBtn.Bounds, dlBtn.Bounds)
	}
}

func TestToolbarRTLNarrowOverflowStacksAndRecoversOnWiden(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Item: "rtl-narrow"},
		Image:  solidBitmap(800, 600),
	})
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill)).Direction(ui.RightToLeft).Children(func() {
			imageviewer.Viewer(&state, imageviewer.Options{
				Actions: func() {
					button.Button("Export PNG", button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).Key("act1").Style(s.Width(130))
					button.Button("Copy Link", button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).Key("act2").Style(s.Width(130))
				},
			})
		})
	}, testkit.WithSize(480, 500), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.Frame()
	h.Frame()

	closeBtn, ok := h.AccessByRole(ui.RoleButton, "Close image viewer")
	if !ok {
		t.Fatal("missing close button")
	}
	act1, ok := h.AccessByRole(ui.RoleButton, "Export PNG")
	if !ok {
		t.Fatal("missing Export PNG button")
	}
	act2, ok := h.AccessByRole(ui.RoleButton, "Copy Link")
	if !ok {
		t.Fatal("missing Copy Link button")
	}
	// At 480 DIP (> 420 narrowBar threshold), two 130-DIP actions overflow the single RTL row and must stack below.
	if act1.Bounds.Y < closeBtn.Bounds.Y+closeBtn.Bounds.H-0.5 || act2.Bounds.Y < closeBtn.Bounds.Y+closeBtn.Bounds.H-0.5 {
		t.Fatalf("expected RTL overflow to stack Actions below Close without overlap: close=%+v act1=%+v act2=%+v",
			closeBtn.Bounds, act1.Bounds, act2.Bounds)
	}
	for name, b := range map[string]ui.Rect{"close": closeBtn.Bounds, "act1": act1.Bounds, "act2": act2.Bounds} {
		if b.X < 10-0.5 || b.X+b.W > 480-10+0.5 {
			t.Fatalf("stacked RTL toolbar button %s escaped viewport padding: %+v", name, b)
		}
	}

	// Widening past stackedAtW+24 must recover onto a single row in RTL order.
	h.Resize(800, 500)
	h.Frame()
	h.Frame()

	closeWide, ok := h.AccessByRole(ui.RoleButton, "Close image viewer")
	if !ok {
		t.Fatal("missing close button after widen")
	}
	act1Wide, ok := h.AccessByRole(ui.RoleButton, "Export PNG")
	if !ok {
		t.Fatal("missing Export PNG button after widen")
	}
	act2Wide, ok := h.AccessByRole(ui.RoleButton, "Copy Link")
	if !ok {
		t.Fatal("missing Copy Link button after widen")
	}
	if math.Abs(float64(act1Wide.Bounds.Y-closeWide.Bounds.Y)) > 4 || math.Abs(float64(act2Wide.Bounds.Y-closeWide.Bounds.Y)) > 4 {
		t.Fatalf("widened RTL toolbar did not recover to single row: close=%+v act1=%+v act2=%+v",
			closeWide.Bounds, act1Wide.Bounds, act2Wide.Bounds)
	}
	if closeWide.Bounds.X+closeWide.Bounds.W > act1Wide.Bounds.X || closeWide.Bounds.X+closeWide.Bounds.W > act2Wide.Bounds.X {
		t.Fatalf("widened RTL toolbar order invalid: close=%+v act1=%+v act2=%+v",
			closeWide.Bounds, act1Wide.Bounds, act2Wide.Bounds)
	}
}

func TestModeButtonKeyboardActivationPreservesShortcuts(t *testing.T) {
	openAndFocusActual := func(t *testing.T) (*imageviewer.State, *testkit.Harness) {
		t.Helper()
		var st imageviewer.State
		st.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Item: "img1"},
			Image:  solidBitmap(1200, 600),
		})
		h := testkit.New(t, func() {
			imageviewer.Viewer(&st, imageviewer.Options{})
		}, testkit.WithSize(648, 500), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		found := false
		for range 12 {
			if h.Focused("Actual size") {
				found = true
				break
			}
			h.Key(0, ui.KeyTab)
		}
		if !found {
			t.Fatal("Actual size button unreachable by Tab")
		}
		return &st, h
	}

	t.Run("keyboard enter and continuous 1-0-1", func(t *testing.T) {
		st, h := openAndFocusActual(t)
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if st.EffectiveScale() != 1 || st.IsFitted() {
			t.Fatalf("Enter on Actual size failed: scale=%v fitted=%v", st.EffectiveScale(), st.IsFitted())
		}
		h.Key(0, ui.Key0)
		h.Frame()
		if !st.IsFitted() {
			t.Fatalf("Key0 after Enter failed (scale=%v)", st.EffectiveScale())
		}
		h.Key(0, ui.Key1)
		h.Frame()
		if st.EffectiveScale() != 1 || st.IsFitted() {
			t.Fatalf("Key1 after Key0 failed: scale=%v fitted=%v", st.EffectiveScale(), st.IsFitted())
		}
	})

	t.Run("direct Key1 then Key0 then Key1 from focused mode button", func(t *testing.T) {
		st, h := openAndFocusActual(t)
		h.Key(0, ui.Key1)
		h.Frame()
		if st.EffectiveScale() != 1 || st.IsFitted() {
			t.Fatalf("Key1 failed: scale=%v fitted=%v", st.EffectiveScale(), st.IsFitted())
		}
		h.Key(0, ui.Key0)
		h.Frame()
		if !st.IsFitted() {
			t.Fatalf("Key0 after Key1 failed (scale=%v)", st.EffectiveScale())
		}
		h.Key(0, ui.Key1)
		h.Frame()
		if st.EffectiveScale() != 1 || st.IsFitted() {
			t.Fatalf("second Key1 failed: scale=%v fitted=%v", st.EffectiveScale(), st.IsFitted())
		}
	})

	t.Run("numpad 1-0-1 from focused mode button", func(t *testing.T) {
		st, h := openAndFocusActual(t)
		h.CodeDown(0, ui.CodeNumpad1)
		h.CodeUp(0, ui.CodeNumpad1)
		h.Frame()
		if st.EffectiveScale() != 1 || st.IsFitted() {
			t.Fatalf("Numpad1 failed: scale=%v fitted=%v", st.EffectiveScale(), st.IsFitted())
		}
		h.CodeDown(0, ui.CodeNumpad0)
		h.CodeUp(0, ui.CodeNumpad0)
		h.Frame()
		if !st.IsFitted() {
			t.Fatalf("Numpad0 after Numpad1 failed (scale=%v)", st.EffectiveScale())
		}
		h.CodeDown(0, ui.CodeNumpad1)
		h.CodeUp(0, ui.CodeNumpad1)
		h.Frame()
		if st.EffectiveScale() != 1 || st.IsFitted() {
			t.Fatalf("second Numpad1 failed: scale=%v fitted=%v", st.EffectiveScale(), st.IsFitted())
		}
	})

	t.Run("stage KeepFocus double-click zoom preserves shortcuts", func(t *testing.T) {
		st, h := openAndFocusActual(t)
		center := ui.Point{X: 324, Y: 250}
		h.PressButton(center, 0, 1)
		h.ReleaseButton(center, 0)
		h.PressButton(center, 0, 2)
		h.ReleaseButton(center, 0)
		h.Frame()
		if st.IsFitted() {
			t.Fatal("stage double-click did not zoom out of Fit")
		}
		h.Key(0, ui.Key0)
		h.Frame()
		if !st.IsFitted() {
			t.Fatalf("Key0 stopped working after stage KeepFocus zoom (scale=%v)", st.EffectiveScale())
		}
	})

	t.Run("programmatic State commands preserve shortcuts", func(t *testing.T) {
		st, h := openAndFocusActual(t)
		st.ActualSize()
		h.Frame()
		if st.EffectiveScale() != 1 || st.IsFitted() {
			t.Fatalf("State.ActualSize failed: scale=%v fitted=%v", st.EffectiveScale(), st.IsFitted())
		}
		h.Key(0, ui.Key0)
		h.Frame()
		if !st.IsFitted() {
			t.Fatalf("Key0 stopped working after State.ActualSize (scale=%v)", st.EffectiveScale())
		}
		st.ActualSize()
		h.Frame()
		st.Fit()
		h.Frame()
		h.Key(0, ui.Key1)
		h.Frame()
		if st.EffectiveScale() != 1 || st.IsFitted() {
			t.Fatalf("Key1 stopped working after State.Fit (scale=%v)", st.EffectiveScale())
		}
	})
}

func TestToolbarRecoversWhenActionsShrink(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{Image: solidBitmap(800, 600)})
	wide := ui.NewSignal(true)
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{Actions: func() {
			button.Button("Copy", button.Options{}).Style(s.Width(70))
			ui.Show(wide, func() { button.Button("Export", button.Options{}).Style(s.Width(260)) })
		}})
	}, testkit.WithSize(520, 500), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	check := func(wantStacked bool) {
		t.Helper()
		for range 5 {
			h.Frame()
		}
		a, ok := h.AccessByRole(ui.RoleButton, "Copy")
		closeBtn, found := h.AccessByRole(ui.RoleButton, "Close image viewer")
		if !ok || !found || (a.Bounds.Y >= closeBtn.Bounds.Y+closeBtn.Bounds.H) != wantStacked {
			t.Fatalf("Copy=%v Close=%v want stacked=%v", a.Bounds, closeBtn.Bounds, wantStacked)
		}
	}
	check(true)
	wide.Set(false)
	check(false)
	testkit.AssertZeroIdleRepaints(t, h, 10)
}

func TestScaleReadoutShieldsStage(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{Image: solidBitmap(2400, 1200), Title: "Map"})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(960, 620), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.ClickAt(h.MustFind("Map").Center())
	if !state.IsOpen() {
		t.Fatal("clicking the caption dismissed the viewer")
	}
	h.Key(0, ui.Key1)
	for range 10 {
		h.Key(0, ui.KeyUp)
	}
	h.ClickAt(h.MustFind("100%").Center())
	if !state.IsOpen() || state.EffectiveScale() != 1 {
		t.Fatal("clicking the scale reached the stage")
	}
}

func TestFitRingClearsActualSize(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{Image: solidBitmap(1200, 800)})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(960, 620), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	for range 3 {
		h.Key(0, ui.KeyTab)
	}
	h.Key(0, ui.KeyEnter)
	fit := h.MustAccessByRole(ui.RoleButton, "Fit to window")
	if !fit.Focused {
		t.Fatal("fit did not receive focus")
	}
	img := h.Image()
	r := fit.Bounds
	y := int(r.Center().Y)
	left, right := img.RGBAAt(int(r.X)-3, y), img.RGBAAt(int(r.X+r.W)+2, y)
	if left != right {
		t.Fatalf("uneven focus outline: left=%v right=%v", left, right)
	}
}

func TestToolbarClickFocusAndDrag(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{Image: solidBitmap(2400, 1200)})
	note := ui.NewSignal("")
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{Actions: func() {
			ui.TextInput(note).Label("Note").Style(s.Width(120))
		}})
	}, testkit.WithSize(960, 620), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Note")
	h.Type("a")
	if note.Peek() != "a" {
		t.Error("toolbar input did not receive typed text")
	}
	h.MustClick("Zoom in")
	if !h.Focused("Zoom in") {
		t.Error("pointer did not focus Zoom in")
	}
	scale := state.EffectiveScale()
	h.Key(0, ui.KeyEnter)
	if !state.IsOpen() || state.EffectiveScale() <= scale {
		t.Fatal("Enter did not repeat the focused zoom command")
	}
	h.Key(0, ui.Key1)
	at := h.MustFind("100%").Center()
	x, y := state.Pan()
	h.Press(at, 0)
	at.X -= 100
	at.Y += 100
	h.MoveTo(at)
	h.Release(at)
	if px, py := state.Pan(); px != x || py != y || !h.Focused("Zoom in") {
		t.Fatalf("toolbar drag moved image or lost focus: pan=(%v,%v)", px, py)
	}
}
