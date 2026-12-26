package imageviewer_test

import (
	"bytes"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestImageViewerNilTypedNilAndConstantClosureInputs(t *testing.T) {
	var nilItemFn func() imageviewer.Item

	var st imageviewer.State
	item := imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "const"},
		Image:  solidBitmap(120, 80),
		Title:  "Constant specimen",
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			imageviewer.Viewer(nil, imageviewer.Options{})
			imageviewer.Viewer(&st, imageviewer.Options{})

			imageviewer.Thumbnail(nil, item, imageviewer.ThumbnailOptions{})
			imageviewer.Thumbnail(&st, nilItemFn, imageviewer.ThumbnailOptions{})
			imageviewer.Thumbnail(&st, func() imageviewer.Item { return item }, imageviewer.ThumbnailOptions{})
		})
	}, testkit.WithSize(480, 400), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Advance(time.Second)
	if h.FrameRequested() {
		t.Fatal("idle viewers/thumbnails with nil or constant closures kept requesting frames")
	}
}

func TestImageViewerPurePaintZoomBudgetAndMidFlightReduceMotion(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "budget", Item: "img"},
		Image:  solidBitmap(1200, 800),
		Title:  "Budget specimen",
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(960, 640), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")
	h.Advance(time.Second)
	if h.FrameRequested() {
		t.Fatal("open viewer did not settle before zoom budget test")
	}

	// Start a zoom animation; steady frames must paint purely via LivePose
	// without rebuilding or re-measuring layout.
	state.ZoomIn()
	h.Frame()
	if !h.FrameRequested() {
		t.Fatal("zoom animation did not start")
	}
	h.AssertBudget("steady-zoom-frame", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Frame()
		h.Frame()
	})

	// Toggling system ReduceMotion mid-flight must snap immediately with zero
	// pending frames left over.
	h.SetPreferences(ui.Preferences{ReduceMotion: true})
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("mid-flight ReduceMotion toggle left pending frames")
	}

	// Closing under ReduceMotion must settle cleanly with zero exit timer frames.
	state.Dismiss()
	h.Frame()
	if state.IsOpen() || h.FrameRequested() {
		t.Fatal("ReduceMotion close did not settle immediately")
	}
}

func TestImageViewerLiveThemeSwitchAndDynamicThemedSubtree(t *testing.T) {
	lightApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	darkApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	subTheme := ui.NewSignal(lightApp.Theme)

	var state imageviewer.State
	item := imageviewer.Item{
		Origin:  imageviewer.Origin{Window: "w", Source: "theme", Item: "t1"},
		Image:   solidBitmap(200, 140),
		Title:   "Theme Specimen",
		Caption: "Theme caption",
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(12), s.Background(s.Palette.Background)).Children(func() {
			ui.Themed(subTheme).Children(func() {
				imageviewer.Thumbnail(&state, item, imageviewer.ThumbnailOptions{})
			})
			imageviewer.Viewer(&state, imageviewer.Options{})
		})
	}, testkit.WithSize(720, 480), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	lightThumb := bytes.Clone(h.Image().Pix)
	subTheme.Set(darkApp.Theme)
	h.Frame()
	h.Frame()
	darkThumb := bytes.Clone(h.Image().Pix)
	if bytes.Equal(lightThumb, darkThumb) {
		t.Fatal("dynamic ui.Themed(signal) subtree did not update Thumbnail pixels")
	}

	state.Open(item)
	h.Frame()
	openLight := bytes.Clone(h.Image().Pix)

	h.SetMode(theme.AppearanceDark)
	openDark := bytes.Clone(h.Image().Pix)
	if bytes.Equal(openLight, openDark) {
		t.Fatal("live switch from Light to Dark did not repaint open Viewer")
	}

	h.SetMode(theme.AppearanceBlack)
	openOLED := bytes.Clone(h.Image().Pix)
	if bytes.Equal(openDark, openOLED) {
		t.Fatal("live switch from Dark to OLED did not repaint open Viewer")
	}
}

func TestImageViewerNonClobberingRootSlotsAndDragCancellation(t *testing.T) {
	var state imageviewer.State
	item := imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "slots", Item: "s1"},
		Image:  solidBitmap(1600, 1000),
		Title:  "Slot Specimen",
	}
	thumbDraws := 0
	thumbHovers := 0
	viewerDraws := 0

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(20)).Children(func() {
			imageviewer.Thumbnail(&state, item, imageviewer.ThumbnailOptions{}).
				DrawOver(func(_ *ui.Painter, _ ui.Rect) { thumbDraws++ }).
				OnHover(func(in bool) {
					if in {
						thumbHovers++
					}
				})
			imageviewer.Viewer(&state, imageviewer.Options{}).
				DrawOver(func(_ *ui.Painter, _ ui.Rect) { viewerDraws++ })
		})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	if thumbDraws == 0 || viewerDraws == 0 {
		t.Fatalf("caller DrawOver slots were clobbered: thumb=%d viewer=%d", thumbDraws, viewerDraws)
	}
	r, ok := h.Find("Inspect image: Slot Specimen")
	if !ok {
		t.Fatal("missing thumbnail")
	}
	h.MoveTo(r.Center())
	if thumbHovers == 0 {
		t.Fatal("caller OnHover slot on Thumbnail was clobbered")
	}

	// Open viewer, zoom to 1:1, begin drag, then cancel via secondary button press
	// and via window focus loss.
	if err := h.Click("Inspect image: Slot Specimen"); err != nil {
		t.Fatal(err)
	}
	state.ActualSize()
	h.Frame()

	// Secondary button cancels active drag cleanly.
	h.Press(pt(400, 320), 0)
	h.MoveTo(pt(440, 320))
	panAfterMove, _ := state.Pan()
	if panAfterMove == 0 {
		t.Fatal("drag did not pan before secondary button")
	}
	h.PressButton(pt(440, 320), 1, 1)
	h.ReleaseButton(pt(440, 320), 1)
	h.MoveTo(pt(500, 320))
	h.Release(pt(500, 320))
	if got, _ := state.Pan(); got != panAfterMove {
		t.Fatalf("drag continued after secondary button cancel: before=%v after=%v", panAfterMove, got)
	}

	// Window blur cancels active drag cleanly.
	h.Press(pt(400, 320), 0)
	h.MoveTo(pt(430, 320))
	panBeforeBlur, _ := state.Pan()
	h.SetFocused(false)
	h.SetFocused(true)
	h.MoveTo(pt(520, 320))
	h.Release(pt(520, 320))
	if got, _ := state.Pan(); got != panBeforeBlur {
		t.Fatalf("drag continued after window focus loss: before=%v after=%v", panBeforeBlur, got)
	}
}

func TestImageViewerFocusNotStolenByActionsInputSpaceHoldOrUpperDialog(t *testing.T) {
	t.Run("actions_text_input_and_ime", func(t *testing.T) {
		var state imageviewer.State
		state.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Window: "w", Source: "focus", Item: "ime"},
			Image:  solidBitmap(800, 600),
			Title:  "IME specimen",
		})
		textSig := ui.NewSignal("")
		blurCount := 0
		h := testkit.New(t, func() {
			imageviewer.Viewer(&state, imageviewer.Options{
				Actions: func() {
					ui.TextInput(textSig).Label("Note").Style(s.Width(120)).OnFocus(func(focused bool) {
						if !focused {
							blurCount++
						}
					})
				},
			})
		}, testkit.WithSize(960, 600), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		if err := h.Focus("Note"); err != nil {
			t.Fatal(err)
		}
		blursBefore := blurCount
		h.Key(0, ui.KeyA)
		h.Type("a")
		h.Key(0, ui.KeyB)
		h.Type("b")
		h.Compose("ni", 2)
		h.Key(0, ui.KeyN)
		h.Type("好")
		if got := textSig.Peek(); got != "ab好" {
			t.Fatalf("Actions text input got %q, want %q", got, "ab好")
		}
		if !h.Focused("Note") {
			t.Fatal("focus left Actions text input during typing/IME")
		}
		if blurCount != blursBefore {
			t.Fatalf("Actions text input received %d unexpected blurs during typing/IME", blurCount-blursBefore)
		}
	})

	t.Run("space_hold_not_canceled", func(t *testing.T) {
		var state imageviewer.State
		state.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Window: "w", Source: "focus", Item: "space"},
			Image:  solidBitmap(800, 600),
			Title:  "Space specimen",
		})
		clicks := 0
		blurs := 0
		h := testkit.New(t, func() {
			imageviewer.Viewer(&state, imageviewer.Options{
				Actions: func() {
					ui.Button("Run action").OnFocus(func(focused bool) {
						if !focused {
							blurs++
						}
					}).OnClick(func() { clicks++ })
				},
			})
		}, testkit.WithSize(960, 600), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		if err := h.Focus("Run action"); err != nil {
			t.Fatal(err)
		}
		blursBefore := blurs
		h.KeyPress(0, ui.KeySpace)
		h.Key(0, ui.KeyA)
		h.KeyRelease(0, ui.KeySpace)
		if clicks != 1 {
			t.Fatalf("held Space activation clicks=%d, want 1", clicks)
		}
		if blurs != blursBefore {
			t.Fatalf("held Space button received %d unexpected blurs", blurs-blursBefore)
		}
	})

	t.Run("upper_dialog_retains_focus", func(t *testing.T) {
		var state imageviewer.State
		state.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Window: "w", Source: "focus", Item: "upper"},
			Image:  solidBitmap(800, 600),
			Title:  "Underlying image",
		})
		upperOpen := ui.NewSignal(false)
		upperBlurs := 0
		h := testkit.New(t, func() {
			imageviewer.Viewer(&state, imageviewer.Options{})
			ui.Dialog(upperOpen, func(panel ui.Element) {
				panel.Label("Confirm sheet").Children(func() {
					ui.Button("Confirm upper").AutoFocus().OnFocus(func(focused bool) {
						if !focused {
							upperBlurs++
						}
					})
				})
			})
		}, testkit.WithSize(960, 600), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		upperOpen.Set(true)
		h.Frame()
		if !h.Focused("Confirm upper") {
			t.Fatal("upper dialog control did not receive focus")
		}
		blursBefore := upperBlurs
		h.Key(0, ui.KeyA)
		h.CodeDown(0, ui.CodeNumpadAdd)
		h.CodeUp(0, ui.CodeNumpadAdd)
		if !h.Focused("Confirm upper") {
			t.Fatal("focus was stolen from upper dialog")
		}
		if upperBlurs != blursBefore {
			t.Fatalf("upper dialog control received %d unexpected blurs", upperBlurs-blursBefore)
		}
	})
}

func TestImageViewerActionsTextInputKeepsDigitsNumpadAndArrows(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "keys", Item: "edit"},
		Image:  solidBitmap(1600, 1000),
		Title:  "Key scope specimen",
	})
	textSig := ui.NewSignal("")
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{
			Actions: func() {
				ui.TextInput(textSig).Label("Rename").Style(s.Width(140))
			},
		})
	}, testkit.WithSize(960, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	// Start zoomed so both scale and pan would change if any shortcut leaked.
	state.ActualSize()
	h.Frame()
	if err := h.Focus("Rename"); err != nil {
		t.Fatal(err)
	}
	scaleBefore := state.EffectiveScale()
	panXBefore, panYBefore := state.Pan()

	for _, tc := range []struct {
		key ui.Key
		ch  string
	}{
		{ui.Key0, "0"},
		{ui.Key1, "1"},
		{ui.KeyEqual, "="},
		{ui.KeyMinus, "-"},
	} {
		h.Key(0, tc.key)
		h.Type(tc.ch)
	}
	for _, code := range []ui.KeyCode{
		ui.CodeNumpadAdd,
		ui.CodeNumpadSubtract,
		ui.CodeNumpad0,
		ui.CodeNumpad1,
	} {
		h.CodeDown(0, code)
		h.CodeUp(0, code)
	}
	h.Key(0, ui.KeyLeft)
	h.Key(0, ui.KeyRight)
	h.Key(0, ui.KeyUp)
	h.Key(0, ui.KeyDown)
	h.Key(ui.Shift, ui.KeyLeft)

	if got := textSig.Peek(); got != "01=-" {
		t.Fatalf("Actions text input got %q, want %q", got, "01=-")
	}
	if got := state.EffectiveScale(); got != scaleBefore {
		t.Fatalf("scale changed while editing Actions input: got %v, want %v", got, scaleBefore)
	}
	if px, py := state.Pan(); px != panXBefore || py != panYBefore {
		t.Fatalf("pan changed while editing Actions input: got (%v,%v), want (%v,%v)", px, py, panXBefore, panYBefore)
	}

	// Moving focus back to a built-in toolbar control restores single execution
	// of viewer keyboard and numpad shortcuts.
	if err := h.Focus("Close image viewer"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyLeft)
	if px, _ := state.Pan(); px == panXBefore {
		t.Fatal("arrow key did not pan after leaving Actions text input")
	}
	h.Key(0, ui.Key0)
	if !state.IsFitted() {
		t.Fatal("0 key did not fit image after leaving Actions text input")
	}
	h.Key(0, ui.Key1)
	if state.EffectiveScale() != 1 {
		t.Fatalf("1 key scale=%v, want 1", state.EffectiveScale())
	}
	h.Key(0, ui.KeyEqual)
	zoomedScale := state.EffectiveScale()
	if !(zoomedScale > 1) {
		t.Fatalf("= key did not zoom in: scale=%v", zoomedScale)
	}
	h.Key(0, ui.KeyMinus)
	if !(state.EffectiveScale() < zoomedScale) {
		t.Fatalf("- key did not zoom out: scale=%v", state.EffectiveScale())
	}
	beforeNumpad := state.EffectiveScale()
	h.CodeDown(0, ui.CodeNumpadAdd)
	h.CodeUp(0, ui.CodeNumpadAdd)
	if !(state.EffectiveScale() > beforeNumpad) {
		t.Fatalf("numpad add did not zoom in: before=%v after=%v", beforeNumpad, state.EffectiveScale())
	}
	h.CodeDown(0, ui.CodeNumpad0)
	h.CodeUp(0, ui.CodeNumpad0)
	if !state.IsFitted() {
		t.Fatal("numpad 0 did not fit image")
	}
}

func TestImageViewerDisableMidFlightDoesNotPublishInsideDraw(t *testing.T) {
	inDrawStack := func() bool {
		st := string(debug.Stack())
		return strings.Contains(st, "(*engine).paint(") || strings.Contains(st, "(*Painter).node(")
	}

	var state imageviewer.State
	disabled := ui.NewSignal(false)
	cleanupInDraw := 0
	focusInDraw := 0

	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
			imageviewer.Viewer(&state, imageviewer.Options{
				Actions: func() {
					ui.OnCleanup(func() {
						if inDrawStack() {
							cleanupInDraw++
						}
					})
					ui.Button("Inspect action").OnFocus(func(bool) {
						if inDrawStack() {
							focusInDraw++
						}
					})
				},
			})
		})
	}, testkit.WithSize(800, 600))
	h.SetLocale("en")

	// Disable mid open-flight.
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "draw", Item: "open"},
		Image:  solidBitmap(1000, 700),
		Title:  "Open flight",
	})
	h.Frame()
	disabled.Set(true)
	h.Frame()
	h.Frame()
	if cleanupInDraw != 0 || focusInDraw != 0 {
		t.Fatalf("open-flight disable ran callbacks inside Draw: cleanup=%d focus=%d", cleanupInDraw, focusInDraw)
	}
	if h.Timers() != 0 || h.FrameRequested() {
		t.Fatalf("open-flight disable left timers=%d frameRequested=%v", h.Timers(), h.FrameRequested())
	}

	// Re-enable, settle, start animated exit flight, then disable mid exit-flight.
	disabled.Set(false)
	h.Frame()
	h.Frame()
	h.Advance(time.Second)
	state.Dismiss()
	h.Frame()
	if h.Timers() == 0 {
		t.Fatal("expected exit flight timer before mid-exit disable")
	}
	disabled.Set(true)
	h.Frame()
	h.Frame()
	if cleanupInDraw != 0 || focusInDraw != 0 {
		t.Fatalf("exit-flight disable ran callbacks inside Draw: cleanup=%d focus=%d", cleanupInDraw, focusInDraw)
	}
	if h.Timers() != 0 || h.FrameRequested() {
		t.Fatalf("exit-flight disable left timers=%d frameRequested=%v", h.Timers(), h.FrameRequested())
	}
}

func TestImageViewerSwappingNonNilActionsWhileOpenUpdatesWideAndNarrow(t *testing.T) {
	for _, tc := range []struct {
		name  string
		width float32
	}{
		{name: "wide", width: 960},
		{name: "narrow", width: 420},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state imageviewer.State
			state.Open(imageviewer.Item{
				Origin: imageviewer.Origin{Window: "w", Source: "swap", Item: tc.name},
				Image:  solidBitmap(1000, 700),
				Title:  "Swap actions",
			})
			aClicks, bClicks := 0, 0
			actSig := ui.NewSignal("a")

			h := testkit.New(t, func() {
				imageviewer.Viewer(&state, imageviewer.Options{
					Actions: func() {
						ui.DynamicOn(actSig.Get, func(which string) {
							if which == "a" {
								ui.Button("Action A").Key("act-a").OnClick(func() { aClicks++ })
								return
							}
							ui.Button("Action B").Key("act-b").OnClick(func() { bClicks++ })
						})
					},
				})
			}, testkit.WithSize(tc.width, 520), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			if !h.HasText("Action A") {
				t.Fatal("initial Action A missing")
			}
			if err := h.Focus("Zoom in"); err != nil {
				t.Fatal(err)
			}

			actSig.Set("b")
			h.Frame()

			if h.HasText("Action A") {
				t.Fatal("stale Action A still rendered after swapping Actions")
			}
			if !h.HasText("Action B") {
				t.Fatal("replacement Action B missing after swapping Actions")
			}
			if !h.Focused("Zoom in") {
				t.Fatal("external built-in toolbar focus was lost when swapping Actions")
			}
			if err := h.Click("Action B"); err != nil {
				t.Fatal(err)
			}
			if bClicks != 1 || aClicks != 0 {
				t.Fatalf("clicks after swap: A=%d B=%d, want A=0 B=1", aClicks, bClicks)
			}
		})
	}
}

func TestImageViewerClosedSnapshotReleasesItemReferences(t *testing.T) {
	waitCollected := func(t *testing.T, label string, ptr weak.Pointer[ui.Bitmap]) {
		t.Helper()
		testkit.WaitUntil(t, nil, 2*time.Second, func() bool {
			runtime.GC()
			return ptr.Value() == nil
		})
		if ptr.Value() != nil {
			t.Fatalf("%s: closed viewer still retained strong reference to bitmap", label)
		}
	}

	openFresh := func(state *imageviewer.State, id string) weak.Pointer[ui.Bitmap] {
		bmp := solidBitmap(128, 96)
		wp := weak.Make(bmp)
		state.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Window: "w", Source: "gc", Item: id},
			Image:  bmp,
			Title:  "GC " + id,
		})
		return wp
	}

	t.Run("instant_close", func(t *testing.T) {
		var state imageviewer.State
		h := testkit.New(t, func() {
			imageviewer.Viewer(&state, imageviewer.Options{})
		}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
		wp := openFresh(&state, "instant")
		h.Frame()
		state.Dismiss()
		h.Frame()
		waitCollected(t, "instant_close", wp)
	})

	t.Run("animated_close_and_mid_flight_reopen", func(t *testing.T) {
		var state imageviewer.State
		h := testkit.New(t, func() {
			imageviewer.Viewer(&state, imageviewer.Options{})
		}, testkit.WithSize(640, 480))

		wp1 := openFresh(&state, "first")
		h.Advance(time.Second)
		state.Dismiss()
		h.Frame()
		h.Advance(48 * time.Millisecond)

		// Mid-flight reopen replaces first item cleanly.
		wp2 := openFresh(&state, "second")
		h.Advance(time.Second)
		if _, ok := h.AccessByRole(ui.RoleDialog, "GC second"); !ok {
			t.Fatal("reopened second item did not render")
		}
		waitCollected(t, "mid_flight_replaced_first", wp1)

		// Animated close finishes and releases second item too.
		state.Dismiss()
		h.Advance(time.Second)
		waitCollected(t, "animated_close_second", wp2)
	})
}

func TestImageViewerSecondaryPressOnSiblingToolbarClearsStageDrag(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "drag", Item: "sibling"},
		Image:  solidBitmap(1600, 1000),
		Title:  "Sibling cancel",
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(900, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	state.ActualSize()
	h.Frame()

	stageCenter := pt(450, 320)
	h.MoveTo(stageCenter)
	h.Press(stageCenter, 0)
	h.MoveTo(pt(490, 320))
	if got := h.Cursor(); got != s.CursorGrabbing {
		t.Fatalf("stage drag cursor=%v, want CursorGrabbing", got)
	}
	panAfterDrag, _ := state.Pan()
	if panAfterDrag == 0 {
		t.Fatal("stage drag did not pan")
	}

	zoomBtn, ok := h.AccessByRole(ui.RoleButton, "Zoom in")
	if !ok {
		t.Fatal("missing Zoom in button")
	}
	h.MoveTo(zoomBtn.Bounds.Center())
	h.PressButton(zoomBtn.Bounds.Center(), 1, 1)
	h.ReleaseButton(zoomBtn.Bounds.Center(), 1)
	panAfterCancel, _ := state.Pan()

	// Returning to stage without releasing primary must already show grab cursor
	// and must not continue dragging.
	h.MoveTo(stageCenter)
	if got := h.Cursor(); got != s.CursorGrab {
		t.Fatalf("cursor after sibling secondary press=%v, want CursorGrab", got)
	}
	h.MoveTo(pt(540, 320))
	if px, _ := state.Pan(); px != panAfterCancel {
		t.Fatalf("pan moved after sibling secondary press cleared drag: before=%v after=%v", panAfterCancel, px)
	}
	h.Release(pt(540, 320))
}

func TestImageViewerTriggerSwapDoesNotReleaseNewOwner(t *testing.T) {
	var state imageviewer.State
	var trigT, trigU imageviewer.Trigger

	itemA := ui.NewSignal(imageviewer.Item{
		Origin:  imageviewer.Origin{Window: "w", Source: "trig", Item: "a"},
		Image:   solidBitmap(80, 60),
		Title:   "Item A",
		Trigger: &trigT,
	})
	itemB := imageviewer.Item{
		Origin:  imageviewer.Origin{Window: "w", Source: "trig", Item: "b"},
		Image:   solidBitmap(80, 60),
		Title:   "Item B",
		Trigger: &trigT,
	}
	mountA := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(16), s.Gap(24)).Children(func() {
			ui.Show(mountA, func() {
				imageviewer.Thumbnail(&state, itemA.Get, imageviewer.ThumbnailOptions{
					Label: prop.Str("Thumb A"), Width: 100, Height: 80,
				}).Key("thumb-a")
			})
			imageviewer.Thumbnail(&state, itemB, imageviewer.ThumbnailOptions{
				Label: prop.Str("Thumb B"), Width: 100, Height: 80,
			}).Key("thumb-b")
		})
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	bRect, ok := h.Find("Thumb B")
	if !ok {
		t.Fatal("missing Thumb B")
	}
	if !trigT.Valid() || trigT.Bounds() != bRect {
		t.Fatalf("initial trigT bounds=%+v valid=%v, want %+v", trigT.Bounds(), trigT.Valid(), bRect)
	}

	// Swap Thumb A away from trigT to trigU; trigT must remain bound to Thumb B.
	nextA := itemA.Peek()
	nextA.Trigger = &trigU
	itemA.Set(nextA)
	h.Frame()

	if !trigT.Valid() || trigT.Bounds() != bRect {
		t.Fatalf("swapping Thumb A released Thumb B's trigger: bounds=%+v valid=%v, want %+v", trigT.Bounds(), trigT.Valid(), bRect)
	}
	aRect, ok := h.Find("Thumb A")
	if !ok || !trigU.Valid() || trigU.Bounds() != aRect {
		t.Fatalf("trigU did not bind to Thumb A: bounds=%+v valid=%v, want %+v", trigU.Bounds(), trigU.Valid(), aRect)
	}

	// Unmounting Thumb A must also keep trigT bound to Thumb B.
	mountA.Set(false)
	h.Frame()
	bRectAfter, ok := h.Find("Thumb B")
	if !ok {
		t.Fatal("missing Thumb B after unmounting A")
	}
	if !trigT.Valid() || trigT.Bounds() != bRectAfter {
		t.Fatalf("unmounting Thumb A broke trigT: bounds=%+v valid=%v, want %+v", trigT.Bounds(), trigT.Valid(), bRectAfter)
	}

	if err := h.Click("Thumb B"); err != nil {
		t.Fatal(err)
	}
	if !state.IsOpen() {
		t.Fatal("Thumb B did not open viewer")
	}
	h.Key(0, ui.KeyEscape)
	if state.IsOpen() {
		t.Fatal("Escape did not close viewer")
	}
	if !h.Focused("Thumb B") {
		t.Fatal("closing viewer did not return focus to Thumb B")
	}
}

func TestImageViewerExitTimerMatchesDurationWithoutRearming(t *testing.T) {
	canvas := s.Hex("#ccddee")
	for _, tc := range []struct {
		name           string
		withImage      bool
		withTrigger    bool
		wantDur        time.Duration
		framesBefore   int // each h.Frame advances 16ms
		framesToFinish int
	}{
		{name: "no_image", withImage: false, withTrigger: false, wantDur: 190 * time.Millisecond, framesBefore: 11, framesToFinish: 1},
		{name: "image_no_trigger", withImage: true, withTrigger: false, wantDur: 190 * time.Millisecond, framesBefore: 11, framesToFinish: 1},
		{name: "image_with_trigger", withImage: true, withTrigger: true, wantDur: 210 * time.Millisecond, framesBefore: 13, framesToFinish: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state imageviewer.State
			var trig imageviewer.Trigger
			item := imageviewer.Item{
				Origin: imageviewer.Origin{Window: "w", Source: "exit", Item: tc.name},
				Title:  "Exit timing " + tc.name,
			}
			if tc.withImage {
				item.Image = solidBitmap(240, 160)
			} else {
				item.Error = "Load failed"
			}
			if tc.withTrigger {
				item.Trigger = &trig
			}

			h := testkit.New(t, func() {
				ui.Box().Style(s.Size(s.Fill), s.Background(canvas)).Children(func() {
					if tc.withTrigger {
						imageviewer.Thumbnail(&state, item, imageviewer.ThumbnailOptions{
							Label: prop.Str("Open " + tc.name), Width: 96, Height: 72,
						})
					}
					imageviewer.Viewer(&state, imageviewer.Options{})
				})
			}, testkit.WithSize(640, 480))
			h.SetLocale("en")

			if tc.withTrigger {
				if err := h.Click("Open " + tc.name); err != nil {
					t.Fatal(err)
				}
			} else {
				state.Open(item)
				h.Frame()
			}
			h.Advance(time.Second)
			if h.Timers() != 0 {
				t.Fatalf("expected 0 timers once open settled, got %d", h.Timers())
			}

			state.Dismiss()
			if next, ok := h.NextTimer(); !ok || next != tc.wantDur {
				t.Fatalf("initial exit timer=%v ok=%v, want %v", next, ok, tc.wantDur)
			}

			// Step frame-by-frame (16ms each) to just before the exit deadline.
			for range tc.framesBefore {
				h.Frame()
			}
			if h.Timers() != 1 {
				t.Fatalf("after %d frames (%dms): expected exit timer still active, got %d", tc.framesBefore, tc.framesBefore*16, h.Timers())
			}

			// Step past the exact exit deadline (must unmount without re-arming a second 210ms timer).
			for range tc.framesToFinish {
				h.Frame()
			}
			if h.Timers() != 0 {
				next, _ := h.NextTimer()
				t.Fatalf("after deadline (%dms): exit timer re-armed instead of finishing, timers=%d next=%v", (tc.framesBefore+tc.framesToFinish)*16, h.Timers(), next)
			}
			if h.FrameRequested() {
				t.Fatalf("after deadline: viewer still requested frames")
			}
			corner := h.Image().RGBAAt(630, 470)
			if corner.R != canvas.R || corner.G != canvas.G || corner.B != canvas.B || corner.A != canvas.A {
				t.Fatalf("after deadline: scrim layer still mounted over canvas: got %v want %v", corner, canvas)
			}
		})
	}
}

func TestImageViewerDisabledContracts(t *testing.T) {
	item := imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "disabled", Item: "img"},
		Image:  solidBitmap(200, 120),
		Title:  "Disabled specimen",
	}

	t.Run("thumbnail", func(t *testing.T) {
		var st imageviewer.State
		var fires int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return imageviewer.Thumbnail(&st, item, imageviewer.ThumbnailOptions{
					Label:  prop.Str("Open specimen"),
					OnOpen: func(imageviewer.Request) { fires++ },
				})
			},
			Trigger: func(h *testkit.Harness) {
				if r, ok := h.Find("Open specimen"); ok {
					h.ClickAt(r.Center())
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("viewer", func(t *testing.T) {
		var st imageviewer.State
		dis := ui.NewSignal(false)
		var fires int
		h := testkit.New(t, func() {
			st.Open(item)
			imageviewer.Viewer(&st, imageviewer.Options{
				Actions: func() {
					ui.Button("Export").OnClick(func() { fires++ })
				},
			}).Disabled(dis)
		}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		if _, ok := h.AccessByRole(ui.RoleDialog, "Disabled specimen"); !ok {
			t.Fatal("viewer dialog missing before disable")
		}
		dis.Set(true)
		h.SettleFrames(2)
		if _, ok := h.AccessByRole(ui.RoleDialog, "Disabled specimen"); ok {
			t.Fatal("disabled viewer kept dialog open")
		}
		if !st.IsOpen() {
			t.Fatal("disabling viewer owner should suspend presentation without closing state")
		}
		testkit.AssertZeroIdleRepaints(t, h, 10)

		dis.Set(false)
		h.SettleFrames(2)
		if _, ok := h.AccessByRole(ui.RoleDialog, "Disabled specimen"); !ok {
			t.Fatal("viewer dialog did not restore after re-enable")
		}
		if err := h.Click("Export"); err != nil {
			t.Fatal(err)
		}
		if fires != 1 {
			t.Fatalf("restored viewer action fires=%d, want 1", fires)
		}
	})
}
