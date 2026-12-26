package buttonface

import (
	"bytes"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMetricsRadiusFontSizeAndSpacing(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceLight, false)

	if got := Radius(tok, Style{Pill: true, Size: Mini}); got != tok.Radius.Pill {
		t.Errorf("pill radius = %v, want %v", got, tok.Radius.Pill)
	}
	if got := Radius(tok, Style{Size: Mini}); got != tok.Radius.Small {
		t.Errorf("mini radius = %v, want %v", got, tok.Radius.Small)
	}
	if got := Radius(tok, Style{Size: Compact}); got != tok.Radius.Small {
		t.Errorf("compact radius = %v, want %v", got, tok.Radius.Small)
	}
	if got := Radius(tok, Style{Size: theme.ControlMedium}); got != tok.Radius.Control {
		t.Errorf("medium radius = %v, want %v", got, tok.Radius.Control)
	}

	if got := FontSize(tok, Style{Size: Mini}); got != tok.Typography.Caption {
		t.Errorf("mini font size = %v, want %v", got, tok.Typography.Caption)
	}
	if got := FontSize(tok, Style{Size: Compact}); got != tok.Typography.Caption {
		t.Errorf("compact font size = %v, want %v", got, tok.Typography.Caption)
	}
	if got := FontSize(tok, Style{Size: Small}); got != tok.Typography.Body {
		t.Errorf("small font size = %v, want %v", got, tok.Typography.Body)
	}

	var prevPad float32
	for _, sz := range []Size{Mini, Compact, Small, theme.ControlMedium, Large} {
		pad, gap := SizeSpacing(sz, tok)
		if pad <= 0 || gap <= 0 {
			t.Errorf("size %v returned non-positive spacing (%v, %v)", sz, pad, gap)
		}
		if pad < prevPad {
			t.Errorf("size %v padding %v regressed below previous %v", sz, pad, prevPad)
		}
		prevPad = pad
	}
}

func TestResolveActionFaceStates(t *testing.T) {
	light := theme.Resolve(theme.AppearanceLight, false)

	neutral := ResolveActionFace(light, Neutral, false, false, false, false, false)
	if neutral.Background != light.Action.Secondary || neutral.Ink != light.Action.OnSecondary || neutral.Border != light.Border.Control {
		t.Errorf("neutral rest = %+v", neutral)
	}

	primaryHover := ResolveActionFace(light, Primary, false, false, false, true, false)
	if primaryHover.Background != light.Action.PrimaryHover || primaryHover.Border != light.Action.PrimaryBorderHover {
		t.Errorf("primary hover = %+v", primaryHover)
	}

	selectedNeutral := ResolveActionFace(light, Neutral, false, true, false, false, false)
	if selectedNeutral.Background != light.Selection.Surface || selectedNeutral.Ink != light.Selection.Text || selectedNeutral.Border != light.Selection.Border {
		t.Errorf("selected neutral = %+v", selectedNeutral)
	}

	// Primary and Danger ignore selection tint.
	selectedPrimary := ResolveActionFace(light, Primary, false, true, false, false, false)
	if selectedPrimary.Background != light.Action.Primary {
		t.Errorf("selected primary background = %v, want %v", selectedPrimary.Background, light.Action.Primary)
	}

	quietIconDis := ResolveActionFace(light, Quiet, true, false, true, false, false)
	if quietIconDis.Background != s.Transparent || quietIconDis.Border != s.Transparent || quietIconDis.Ink != light.Disabled.Icon {
		t.Errorf("quiet icon disabled = %+v", quietIconDis)
	}

	oled := theme.Resolve(theme.AppearanceBlack, false)
	oledQuietHover := ResolveActionFace(oled, Quiet, false, false, false, true, false)
	if oledQuietHover.Border != s.Transparent {
		t.Errorf("OLED standard quiet hover border = %v, want transparent", oledQuietHover.Border)
	}
	if oledQuietHover.Background != oled.Action.GhostHover {
		t.Errorf("OLED quiet hover background = %v, want %v", oledQuietHover.Background, oled.Action.GhostHover)
	}
	oledNeutralHover := ResolveActionFace(oled, Neutral, false, false, false, true, false)
	oledNeutralPress := ResolveActionFace(oled, Neutral, false, false, false, false, true)
	if oledNeutralHover.Background != oled.Action.SecondaryHover || oledNeutralHover.Border != oled.Border.Control {
		t.Errorf("OLED standard neutral hover = %+v, want fill=%v steady border=%v", oledNeutralHover, oled.Action.SecondaryHover, oled.Border.Control)
	}
	if oledNeutralPress.Background != oled.Action.SecondaryPressed || oledNeutralPress.Border != oled.Border.Control {
		t.Errorf("OLED standard neutral press = %+v, want fill=%v steady border=%v", oledNeutralPress, oled.Action.SecondaryPressed, oled.Border.Control)
	}
	oledHC := theme.Resolve(theme.AppearanceBlack, true)
	oledHCQuietHover := ResolveActionFace(oledHC, Quiet, false, false, false, true, false)
	if oledHCQuietHover.Border != oledHC.Action.GhostBorderHover || oledHCQuietHover.Background != oledHC.Action.GhostHover {
		t.Errorf("OLED HC quiet hover = %+v, want fill=%v border=%v", oledHCQuietHover, oledHC.Action.GhostHover, oledHC.Action.GhostBorderHover)
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			tok := theme.Resolve(mode, hc)
			selQuiet := ResolveActionFace(tok, Quiet, false, true, false, false, false)
			wantSelQuietBorder := s.Transparent
			if hc {
				wantSelQuietBorder = tok.Selection.Outline
			}
			if selQuiet.Border != wantSelQuietBorder {
				t.Errorf("%s hc=%t selected Quiet border = %v, want %v", mode, hc, selQuiet.Border, wantSelQuietBorder)
			}
			selNeutral := ResolveActionFace(tok, Neutral, false, true, false, false, false)
			if selNeutral.Border != tok.Selection.Border {
				t.Errorf("%s hc=%t selected Neutral border = %v, want Selection.Border %v", mode, hc, selNeutral.Border, tok.Selection.Border)
			}
		}
	}
}

func TestIsNilBoolReader(t *testing.T) {
	if !IsNilBoolReader(nil) {
		t.Error("IsNilBoolReader(nil) = false, want true")
	}
	var typedNil *ui.Signal[bool]
	if !IsNilBoolReader(typedNil) {
		t.Error("IsNilBoolReader(typedNil) = false, want true")
	}
	if !IsNilBoolReader(readers.Pair[bool]{Read: prop.True}) {
		t.Error("IsNilBoolReader(half-pair) = false, want true")
	}
	sig := ui.NewSignal(true)
	if IsNilBoolReader(sig) {
		t.Error("IsNilBoolReader(valid signal) = true, want false")
	}
	if PressTransition() == nil {
		t.Error("PressTransition() = nil")
	}
}

func TestLabelNormalization(t *testing.T) {
	static := Label("Save")
	if static.Live || static.Initial != "Save" || static.Read() != "Save" {
		t.Errorf("static Label = %+v", static)
	}

	sig := ui.NewSignal("Run")
	live := Label(sig)
	if !live.Live || live.Initial != "Run" || live.Read() != "Run" {
		t.Errorf("live Label = %+v", live)
	}
	sig.Set("Stop")
	if live.Read() != "Stop" {
		t.Errorf("updated live Label.Read() = %q, want Stop", live.Read())
	}

	empty := LiveLabel(nil)
	if empty.Live || empty.Initial != "" || empty.Read() != "" {
		t.Errorf("LiveLabel(nil) = %+v", empty)
	}
	dyn := LiveLabel(sig.Get)
	if !dyn.Live || dyn.Initial != "Stop" || dyn.Read() != "Stop" {
		t.Errorf("LiveLabel(sig.Get) = %+v", dyn)
	}
}

func TestOutlineGeometryClampingAndWrap(t *testing.T) {
	rect := ui.Rect{X: 10, Y: 20, W: 40, H: 20}
	rad := clampedProgressRadii(rect, [4]float32{30, 30, 30, 30}, 1)
	if sum := rad[0] + rad[3]; sum > float64(rect.H)+1e-6 {
		t.Errorf("clamped vertical radii sum = %v, exceeds height %v", sum, rect.H)
	}

	perim := 2*float64(rect.W+rect.H) + (math.Pi/2-2)*(rad[0]+rad[1]+rad[2]+rad[3])
	p0 := outlinePoint(rect, rad, 0, perim)
	pWrap := outlinePoint(rect, rad, perim, perim)
	pNeg := outlinePoint(rect, rad, -perim, perim)
	if math.Abs(float64(p0[0]-pWrap[0])) > 1e-4 || math.Abs(float64(p0[1]-pWrap[1])) > 1e-4 {
		t.Errorf("outlinePoint wrap mismatch: p0=%v pWrap=%v", p0, pWrap)
	}
	if math.Abs(float64(p0[0]-pNeg[0])) > 1e-4 || math.Abs(float64(p0[1]-pNeg[1])) > 1e-4 {
		t.Errorf("outlinePoint negative wrap mismatch: p0=%v pNeg=%v", p0, pNeg)
	}
}

func TestObserveDisabledAndDisabledBase(t *testing.T) {
	ui.TakeTurn(t)
	mode := ui.NewSignal(theme.AppearanceLight)
	parentDis := ui.NewSignal(false)
	selfDis := ui.NewSignal(false)
	var observed ui.Reader[bool]

	tt := ui.NewTester(func() {
		theme.Adopt(mode)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			ui.Box().Disabled(parentDis).Children(func() {
				b := ui.ButtonBase().Disabled(selfDis)
				observed = ObserveDisabled(b)
				StyleButton(b, Style{Variant: Neutral, Size: theme.ControlMedium}, StyleOpts{ApplySize: true, TabStop: prop.True})
				lbl := Label("Target")
				BindTextLabel(b, lbl)
				RenderContent(b, lbl, ContentOptions{Style: Style{Variant: Neutral, Size: theme.ControlMedium}}, nil, nil)
			})
			db := DisabledBase(ui.RoleButton)
			StyleButton(db, Style{Variant: Neutral, Size: theme.ControlMedium}, StyleOpts{
				ApplySize:       true,
				SkipBusyControl: true,
				SkipFocusRing:   true,
				OverrideFace:    DisabledFaceOverride(false),
			})
			BindTextLabel(db, Label("Unavailable"))
		})
	}, 240, 120)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	if observed.Peek() {
		t.Fatal("ObserveDisabled reported disabled while enabled")
	}
	parentDis.Set(true)
	tt.Frame()
	if !observed.Peek() {
		t.Fatal("ObserveDisabled missed inherited ancestor Disabled")
	}
	parentDis.Set(false)
	tt.Frame()
	if observed.Peek() {
		t.Fatal("ObserveDisabled stayed disabled after ancestor re-enabled")
	}
	selfDis.Set(true)
	tt.Frame()
	if !observed.Peek() {
		t.Fatal("ObserveDisabled missed direct Disabled")
	}
}

func TestStyleButtonAndAttachProgressMotionLifecycle(t *testing.T) {
	ui.TakeTurn(t)
	mode := ui.NewSignal(theme.AppearanceLight)
	busy := ui.NewSignal(false)
	reduced := ui.NewSignal(false)
	clicks := 0

	tt := ui.NewTester(func() {
		theme.Adopt(mode)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			theme.WithReducedMotion(reduced, func() {
				st := Style{
					Variant:  Primary,
					Size:     theme.ControlMedium,
					IconOnly: true,
					Busy:     busy.Get,
				}
				b := ui.ButtonBase().OnClick(func() { clicks++ })
				StyleButton(b, st, StyleOpts{ApplySize: true, TabStop: prop.True})
				lbl := Label("Refresh")
				BindTextLabel(b, lbl)
				BindTextTooltip(b, lbl)
				RenderContent(b, lbl, ContentOptions{Style: st, Progress: true}, nil, nil)
			})
		})
	}, 160, 100)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("idle button should not request animation frames")
	}

	rect, ok := tt.Find("Refresh")
	if !ok {
		t.Fatal("Refresh button not found")
	}
	tt.ClickAt(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	if clicks != 1 {
		t.Fatalf("enabled click count = %d, want 1", clicks)
	}

	busy.Set(true)
	tt.Frame()
	tt.ClickAt(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	if clicks != 1 {
		t.Fatalf("busy click bypassed lockout: clicks = %d", clicks)
	}

	tt.Advance(time.Second)
	frameA := bytes.Clone(tt.Image().Pix)
	before := tt.Stats()
	tt.Advance(400 * time.Millisecond)
	after := tt.Stats()
	if after.Made != before.Made || after.Measured != before.Measured {
		t.Fatalf("busy outline caused layout churn: made=%d measured=%d", after.Made-before.Made, after.Measured-before.Measured)
	}
	if bytes.Equal(frameA, tt.Image().Pix) {
		t.Fatal("busy outline sweep did not animate")
	}

	reduced.Set(true)
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("reduced motion busy outline did not settle cleanly")
	}
}

func TestDrawPacedCanvasStopsWhenIdle(t *testing.T) {
	ui.TakeTurn(t)
	mode := ui.NewSignal(theme.AppearanceLight)
	active := ui.NewSignal(true)
	draws := 0

	tt := ui.NewTester(func() {
		theme.Adopt(mode)
		pace := motion.PaceOf(motion.CadenceAmbient)
		canvas := ui.Box().Style(s.Width(40), s.Height(40))
		DrawPacedCanvas(canvas, pace, func(_ *ui.Painter, _ ui.Rect) bool {
			draws++
			return active.Peek()
		})
	}, 80, 80)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	tt.Advance(150 * time.Millisecond)
	if draws < 2 {
		t.Fatalf("paced canvas draws while active = %d, want >= 2", draws)
	}
	active.Set(false)
	tt.Advance(150 * time.Millisecond)
	settledDraws := draws
	tt.Advance(300 * time.Millisecond)
	if draws != settledDraws || tt.Animating() || tt.FrameRequested() {
		t.Fatalf("paced canvas did not stop after returning false: draws %d -> %d, anim=%v req=%v",
			settledDraws, draws, tt.Animating(), tt.FrameRequested())
	}
}
