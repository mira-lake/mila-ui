package status_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStatusDynamicThemedAndSymbolicColors(t *testing.T) {
	lightTheme := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	darkTheme := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
	blackTheme := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	scopedTheme := ui.NewSignal(lightTheme)

	h := testkit.New(t, func() {
		ui.Themed(scopedTheme).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				status.Indicator(func() status.State { return status.Running }, status.StatusIndicatorOptions{
					Label: prop.Str("Building"),
				})
				status.TaskMarker(func() status.State { return status.Done }, status.TaskMarkerOptions{
					Text: prop.Str("1"),
				})
				symHost := ui.Box().Style(s.Size(20, 20))
				status.Symbol(symHost, func() status.State { return status.Done }, status.SymbolOptions{
					Color: func() s.Color { return s.Palette.Accent },
				})
				status.CompositionTrack(100.0, []status.CompositionPart{
					{Amount: 40, Color: s.Palette.Accent, Text: "Used 40%"},
					{Amount: 20, Color: s.Palette.Danger, Text: "Error 20%"},
				}, status.CompositionOptions{Fallback: prop.Str("Invalid")})
			})
		})
	}, testkit.WithSize(460, 360))
	tt := h.Tester

	imgLight := tt.Image()
	scopedTheme.Set(darkTheme)
	tt.Frame()
	imgDark := tt.Image()
	if imgLight.Pix == nil || imgDark.Pix == nil {
		t.Fatal("missing rendered frames")
	}
	diffLightDark := 0
	for i := 0; i < len(imgLight.Pix) && i < len(imgDark.Pix); i += 4 {
		if imgLight.Pix[i] != imgDark.Pix[i] || imgLight.Pix[i+1] != imgDark.Pix[i+1] || imgLight.Pix[i+2] != imgDark.Pix[i+2] {
			diffLightDark++
		}
	}
	if diffLightDark == 0 {
		t.Fatal("dynamic ui.Themed switch from light to dark produced zero pixel changes")
	}

	scopedTheme.Set(blackTheme)
	tt.Frame()
	if !tt.HasText("Building") {
		t.Fatal("status indicator missing after pure-black theme switch")
	}
}

func TestStatusStaticNilTypedNilAndConstantClosures(t *testing.T) {
	var (
		nilSaveFn   func() status.SaveState
		nilStrSig   *ui.Signal[string]
		nilFloatSig *ui.Signal[float64]
		nilPartsSig *ui.Signal[[]status.CompositionPart]
		nilStateFn  func() status.State
		nilPartsFn  func() []status.CompositionPart
	)
	staticParts := []status.CompositionPart{{Amount: 50, Color: s.Palette.Accent, Text: "Half"}}
	reduced := ui.NewSignal(true)

	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(4)).Children(func() {
				// Typed-nil and nil generic sources must never panic or report StaticEffects.
				status.SaveFeedback(nilSaveFn, nilStrSig)
				status.CompositionTrack(nilFloatSig, nilPartsSig, status.CompositionOptions{})
				status.CompositionTrack(100.0, nilPartsFn, status.CompositionOptions{Fallback: prop.Str("Fallback")})

				markerHost := ui.Box().Style(s.Size(20, 20))
				status.Symbol(markerHost, nilStateFn, status.SymbolOptions{Size: 16})
				markerHost2 := ui.Box().Style(s.Size(20, 20))
				status.Symbol(markerHost2, nilStateFn, status.SymbolOptions{
					Text:  prop.Str("ok"),
					Color: func() s.Color { return s.Palette.Accent },
					Size:  16,
				})

				// Constant-closure options must never report StaticEffects.
				status.Indicator(func() status.State { return status.Running }, status.StatusIndicatorOptions{
					Label: prop.Str("Constant indicator"),
				})
				status.TaskMarker(func() status.State { return status.Done }, status.TaskMarkerOptions{
					Text: prop.Str("2"),
				})
				status.CompositionTrack(
					func() float64 { return 100 },
					func() []status.CompositionPart { return staticParts },
					status.CompositionOptions{Fallback: prop.Str("None")},
				)
			})
		})
	}, testkit.WithSize(460, 640))
	tt := h.Tester

	tt.Frame()
	if !tt.HasText("Constant indicator") {
		t.Fatalf("expected constant-closure content rendered, got texts %v", tt.Texts())
	}
}

func TestStatusInPlaceSliceMutation(t *testing.T) {
	partsBacking := []status.CompositionPart{
		{Amount: 30, Color: s.Palette.Accent, Text: "Initial 30%"},
	}
	partsSig := ui.NewSignalFunc(partsBacking, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(8)).Children(func() {
			status.CompositionTrack(100.0, partsSig, status.CompositionOptions{Fallback: prop.Str("Invalid")})
		})
	}, testkit.WithSize(420, 340))
	tt := h.Tester

	if tt.HasText("Invalid") {
		t.Fatalf("valid initial composition track rendered fallback: %v", tt.Texts())
	}

	// Mutate backing slice in-place and notify without changing slice header.
	partsBacking[0].Amount = 150
	partsSig.Set(partsBacking)
	tt.Frame()

	if !tt.HasText("Invalid") {
		t.Fatalf("in-place composition slice mutation did not propagate to CompositionTrack: %v", tt.Texts())
	}
}

func TestStatusSubtreeRTLPurePaintAndZeroIdleFrames(t *testing.T) {
	reduceSig := ui.NewSignal(false)
	disSig := ui.NewSignal(false)
	stateSig := ui.NewSignal(status.Running)

	h := testkit.New(t, func() {
		ui.Column().
			Direction(ui.RightToLeft).
			Disabled(disSig).
			Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).
			Children(func() {
				theme.WithReducedMotion(reduceSig, func() {
					status.Indicator(stateSig.Get, status.StatusIndicatorOptions{
						Label: prop.Str("Syncing"),
					})
					status.TaskMarker(stateSig.Get, status.TaskMarkerOptions{})
				})
			})
	}, testkit.WithSize(420, 260))
	tt := h.Tester

	// Running indicator advances via pure-paint frames (no element allocations or relayouts).
	tt.Frame()
	before := tt.Stats()
	tt.Advance(48 * time.Millisecond)
	after := tt.Stats()
	if after.Made != before.Made || after.Measured != before.Measured {
		t.Fatalf("pure-paint running animation mutated elements/layout: Made=%d Measured=%d", after.Made-before.Made, after.Measured-before.Measured)
	}

	// ReduceMotion skips completion reveal and stops Bar transitions.
	reduceSig.Set(true)
	stateSig.Set(status.Done)
	tt.Advance(120 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("ReduceMotion left idle work: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}

	// Disabled ancestor freezes even active running spinners to zero frames and zero timers.
	reduceSig.Set(false)
	stateSig.Set(status.Running)
	disSig.Set(true)
	tt.Advance(120 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("Disabled ancestor left idle work: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}

	// WindowHidden freezes active running spinners and dots to zero frames and zero timers.
	disSig.Set(false)
	tt.Frame()
	tt.SetWindowHidden(true)
	tt.Advance(120 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("WindowHidden left idle work: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}

	// Window inactive freezes active running spinners and settles to zero frames and zero timers.
	tt.SetWindowHidden(false)
	tt.SetWindowActive(false)
	tt.Advance(120 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("inactive window left idle work: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
}

func TestSymbolLeafNodesAndInvalidElementSafe(t *testing.T) {
	clicks := 0
	var deadEl ui.Element
	showDead := ui.NewSignal(true)
	reduced := ui.NewSignal(true)

	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
				row := ui.Row().Style(s.Padding(4), s.Gap(6)).OnClick(func() { clicks++ }).Label("HostRow")
				row.Children(func() {
					box := ui.Box().Style(s.Size(18, 18))
					status.Symbol(box, func() status.State { return status.Done }, status.SymbolOptions{
						Color: func() s.Color { return s.Palette.Accent },
						Size:  16,
					})

					txt := ui.Text("PlainText")
					status.Symbol(txt, func() status.State { return status.Running }, status.SymbolOptions{})
				})
				lnk := ui.Link("StandaloneLink", "https://example.invalid")
				status.Symbol(lnk, func() status.State { return status.Failed }, status.SymbolOptions{
					Color: func() s.Color { return s.Palette.Danger },
					Size:  16,
				})
				ui.Show(showDead, func() {
					deadEl = ui.Box().Style(s.Size(16, 16))
				})
				// Zero element must no-op without panic.
				status.Symbol(ui.Element{}, func() status.State { return status.Done }, status.SymbolOptions{})
			})
		})
	}, testkit.WithSize(400, 180))
	tt := h.Tester

	if err := tt.Click("HostRow"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("parent clicks = %d, want 1", clicks)
	}

	// Dispose deadEl then invoke Symbol on stale element: must no-op cleanly.
	showDead.Set(false)
	tt.Frame()
	status.Symbol(deadEl, func() status.State { return status.Done }, status.SymbolOptions{})
}

func TestStatusQueriesOutsideWindowAndLocalizedInsideWindow(t *testing.T) {
	// Truly outside any window: State.Text and State.Color must never panic.
	outStateText := status.Running.Text()
	if outStateText == "" {
		t.Fatal("State.Text() outside window returned empty")
	}
	if col := status.Running.Color(nil); col.A == 0 {
		t.Fatalf("State.Color(nil) outside window returned transparent color: %+v", col)
	}

	// Inside a non-default English locale window: State.Text localizes to English.
	var winStateText string
	h := testkit.New(t, func() {
		ui.Button("ReadLocale").OnClick(func() {
			winStateText = status.Running.Text()
		})
	}, testkit.WithSize(200, 120))
	h.Tester.SetLocale("en")
	if err := h.Tester.Click("ReadLocale"); err != nil {
		t.Fatal(err)
	}

	if winStateText != "In progress" || winStateText == outStateText {
		t.Fatalf("en State.Text() = %q (outside=%q), want %q", winStateText, outStateText, "In progress")
	}
}

func TestRunningTaskMarkerReduceMotionZeroTimers(t *testing.T) {
	localReduce := ui.NewSignal(false)
	policySig := ui.NewSignal(motion.Policy{})

	h := testkit.New(t, func() {
		motion.Adopt(policySig)
		ui.Row().Style(s.Padding(12)).Children(func() {
			theme.WithReducedMotion(localReduce, func() {
				status.TaskMarker(func() status.State { return status.Running }, status.TaskMarkerOptions{})
			})
		})
	}, testkit.WithSize(160, 80))
	tt := h.Tester

	// Scoped ReduceMotion toggled on while keeping State == StatusRunning.
	localReduce.Set(true)
	tt.Frame()
	for range 3 {
		tt.Advance(200 * time.Millisecond)
		if tt.Timers() != 0 || tt.FrameRequested() {
			t.Fatalf("Running TaskMarker with scoped ReduceMotion left idle work: timers=%d frameReq=%v", tt.Timers(), tt.FrameRequested())
		}
	}

	// Resume motion, then enable system/window policy ReduceMotion while staying Running.
	localReduce.Set(false)
	tt.Frame()
	policySig.Set(motion.Policy{ReduceMotion: true})
	tt.Frame()
	for range 3 {
		tt.Advance(200 * time.Millisecond)
		if tt.Timers() != 0 || tt.FrameRequested() {
			t.Fatalf("Running TaskMarker with policy ReduceMotion left idle work: timers=%d frameReq=%v", tt.Timers(), tt.FrameRequested())
		}
	}
}

func TestStatusThemeObserverCoalescesInFlightABBAAndCancelsOnUnmount(t *testing.T) {
	themeA := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	themeB := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
	scoped := ui.NewSignal(themeA)
	mounted := ui.NewSignal(true)
	reduced := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Themed(scoped).Children(func() {
			theme.WithReducedMotion(reduced, func() {
				ui.Show(mounted, func() {
					status.Indicator(func() status.State { return status.Done }, status.StatusIndicatorOptions{
						Label: prop.Str("CoalesceCheck"),
					})
				})
			})
		})
	}, testkit.WithSize(260, 100))
	tt := h.Tester

	imgA := tt.Image()
	// Rapid A -> B -> B -> A transition before posting settles: final frame must match A, never stale B.
	scoped.Set(themeB)
	scoped.Set(themeB)
	scoped.Set(themeA)
	tt.Frame()
	tt.Frame()
	imgFinal := tt.Image()
	diff := 0
	for i := 0; i < len(imgA.Pix) && i < len(imgFinal.Pix); i += 4 {
		if imgA.Pix[i] != imgFinal.Pix[i] || imgA.Pix[i+1] != imgFinal.Pix[i+1] || imgA.Pix[i+2] != imgFinal.Pix[i+2] {
			diff++
		}
	}
	if diff != 0 {
		t.Fatalf("A->B->B->A coalescing committed stale theme B (%d differing pixels)", diff)
	}

	// Queue a pending theme update then unmount before the posted flush runs: must cancel cleanly.
	scoped.Set(themeB)
	tt.Frame()
	mounted.Set(false)
	tt.Frame()
}
