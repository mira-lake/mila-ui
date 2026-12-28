package buttonface

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	if oledNeutralHover.Background != oled.Action.SecondaryHover || oledNeutralHover.Border != oled.Action.SecondaryBorderHover {
		t.Errorf("OLED standard neutral hover = %+v, want fill=%v border=%v", oledNeutralHover, oled.Action.SecondaryHover, oled.Action.SecondaryBorderHover)
	}
	if oledNeutralPress.Background != oled.Action.SecondaryPressed || oledNeutralPress.Border != oled.Action.SecondaryBorderPressed {
		t.Errorf("OLED standard neutral press = %+v, want fill=%v border=%v", oledNeutralPress, oled.Action.SecondaryPressed, oled.Action.SecondaryBorderPressed)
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
	var typedNil *ui.Signal[bool]
	var nilPair *readers.Pair[bool]
	sig := ui.NewSignal(true)

	cases := []struct {
		name string
		r    ui.Reader[bool]
		want bool
	}{
		{name: "untyped-nil", r: nil, want: true},
		{name: "typed-nil-signal", r: typedNil, want: true},
		{name: "typed-nil-pair-ptr", r: nilPair, want: true},
		{name: "value-pair-missing-sample", r: readers.Pair[bool]{Read: prop.True}, want: true},
		{name: "value-pair-missing-read", r: readers.Pair[bool]{Sample: prop.True}, want: true},
		{name: "ptr-pair-missing-sample", r: &readers.Pair[bool]{Read: prop.True}, want: true},
		{name: "ptr-pair-missing-read", r: &readers.Pair[bool]{Sample: prop.True}, want: true},
		{name: "value-pair-complete", r: readers.Pair[bool]{Read: prop.True, Sample: prop.True}, want: false},
		{name: "ptr-pair-complete", r: &readers.Pair[bool]{Read: prop.True, Sample: prop.True}, want: false},
		{name: "valid-signal", r: sig, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsNilBoolReader(tc.r); got != tc.want {
				t.Errorf("IsNilBoolReader(%s) = %v, want %v", tc.name, got, tc.want)
			}
		})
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

	r, rad, lengths, perim, ok := outlineInfo(ui.Rect{X: rect.X - 1, Y: rect.Y - 1, W: rect.W + 2, H: rect.H + 2}, [4]float32{30, 30, 30, 30}, 2)
	if !ok {
		t.Fatal("outlineInfo returned !ok")
	}
	p0 := appendOutlineSpan(nil, r, rad, lengths, perim, 0, 1)[0]
	pWrap := appendOutlineSpan(nil, r, rad, lengths, perim, perim, perim+1)[0]
	pNeg := appendOutlineSpan(nil, r, rad, lengths, perim, -perim, -perim+1)[0]
	if math.Abs(float64(p0[0]-pWrap[0])) > 1e-4 || math.Abs(float64(p0[1]-pWrap[1])) > 1e-4 {
		t.Errorf("outline span wrap mismatch: p0=%v pWrap=%v", p0, pWrap)
	}
	if math.Abs(float64(p0[0]-pNeg[0])) > 1e-4 || math.Abs(float64(p0[1]-pNeg[1])) > 1e-4 {
		t.Errorf("outline span negative wrap mismatch: p0=%v pNeg=%v", p0, pNeg)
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

func TestMeasureLabelWidthSingleLine(t *testing.T) {
	ui.TakeTurn(t)
	mode := ui.NewSignal(theme.AppearanceLight)
	var ctx *ui.Context
	var tok *theme.Tokens

	tt := ui.NewTester(func() {
		toks := theme.Adopt(mode)
		ctx = ui.Current()
		tok = toks.Peek()
		ui.Box().Style(s.Width(100), s.Height(40))
	}, 120, 60)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	fontSize := tok.Typography.Body
	tokNoFont := *tok
	tokNoFont.Native = nil

	labels := []string{
		"",
		"A",
		"A\n" + strings.Repeat("W", 100),
		"Hello\nworld",
		"First line…\nsecond longer line",
	}
	for _, tc := range []struct {
		name string
		tok  *theme.Tokens
	}{
		{name: "with-font", tok: tok},
		{name: "without-font", tok: &tokNoFont},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, label := range labels {
				got := MeasureLabelWidth(ctx, tc.tok, label, fontSize)
				var want float32
				if label != "" {
					if tc.tok.Native != nil && tc.tok.Native.Font != "" {
						want = ctx.ShapeText(label, s.Of(s.Font(tc.tok.Native.Font), s.FontSize(fontSize), s.FontWeight(s.Medium), s.SingleLine(true)), 0).Width
					} else {
						want = ctx.ShapeText(label, s.Of(s.FontSize(fontSize), s.FontWeight(s.Medium), s.SingleLine(true)), 0).Width
					}
				}
				if got != want {
					t.Errorf("MeasureLabelWidth(%q) = %v, want single-line width %v", label, got, want)
				}
			}
		})
	}
}

func TestDisabledBaseBusyProgressStaysStatic(t *testing.T) {
	ui.TakeTurn(t)
	mode := ui.NewSignal(theme.AppearanceLight)
	var obsDisabledBase, obsNativeDisabled ui.Reader[bool]

	tt := ui.NewTester(func() {
		theme.Adopt(mode)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			st := Style{Variant: Primary, Size: theme.ControlMedium, Busy: prop.True}

			db := DisabledBase(ui.RoleToggleButton)
			obsDisabledBase = ObserveDisabled(db)
			StyleButton(db, st, StyleOpts{
				ApplySize:       true,
				SkipBusyControl: true,
				SkipFocusRing:   true,
				OverrideFace:    DisabledFaceOverride(false),
			})
			lbl := Label("Semantic")
			BindTextLabel(db, lbl)
			RenderContent(db, lbl, ContentOptions{Style: st, Progress: true}, nil, nil)

			nb := ui.ButtonBase().Disabled(true)
			obsNativeDisabled = ObserveDisabled(nb)
			StyleButton(nb, st, StyleOpts{ApplySize: true, TabStop: prop.True})
			lbl2 := Label("Native")
			BindTextLabel(nb, lbl2)
			RenderContent(nb, lbl2, ContentOptions{Style: st, Progress: true}, nil, nil)
		})
	}, 220, 120)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	if !obsDisabledBase.Peek() {
		t.Errorf("ObserveDisabled(DisabledBase) = false, want true")
	}
	if !obsNativeDisabled.Peek() {
		t.Errorf("ObserveDisabled(native disabled) = false, want true")
	}

	tt.Advance(time.Second)
	frameA := bytes.Clone(tt.Image().Pix)
	tt.Advance(400 * time.Millisecond)
	if !bytes.Equal(frameA, tt.Image().Pix) {
		t.Fatal("disabled busy button pixels changed over time")
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Fatalf("disabled busy button kept scheduling frames: anim=%v req=%v", tt.Animating(), tt.FrameRequested())
	}
}

func TestProgressSweepFollowsCornersWithoutCutting(t *testing.T) {
	distToRectPerimeter := func(r ui.Rect, pt [2]float32) float64 {
		px, py := float64(pt[0]), float64(pt[1])
		x0, y0 := float64(r.X), float64(r.Y)
		x1, y1 := x0+float64(r.W), y0+float64(r.H)
		// Distance to each of the 4 straight segments of the axis-aligned rect.
		clampX := max(x0, min(x1, px))
		clampY := max(y0, min(y1, py))
		dTop := math.Hypot(px-clampX, py-y0)
		dBot := math.Hypot(px-clampX, py-y1)
		dLeft := math.Hypot(px-x0, py-clampY)
		dRight := math.Hypot(px-x1, py-clampY)
		return min(min(dTop, dBot), min(dLeft, dRight))
	}

	r, rad, lengths, perim, ok := outlineInfo(ui.Rect{X: 0, Y: 0, W: 1000, H: 36}, [4]float32{0, 0, 0, 0}, 1.5)
	if !ok {
		t.Fatal("outlineInfo returned !ok")
	}

	// Check every sweep segment across a full revolution including corners and wrap.
	const segments = 40
	tail := perim * 0.24
	for step := range 20 {
		head := perim * float64(step) / 20
		for i := 1; i <= segments; i++ {
			d0 := head - tail + float64(i-1)/segments*tail
			d1 := head - tail + float64(i)/segments*tail
			pts := appendOutlineSpan(nil, r, rad, lengths, perim, d0, d1)
			if len(pts) < 2 {
				t.Fatalf("segment %d returned %d points", i, len(pts))
			}
			for j := 1; j < len(pts); j++ {
				mid := [2]float32{(pts[j-1][0] + pts[j][0]) / 2, (pts[j-1][1] + pts[j][1]) / 2}
				if d := distToRectPerimeter(r, mid); d > 0.25 {
					t.Fatalf("sweep chord cut corner at head=%.1f seg=%d: p0=%v p1=%v midDist=%.3f DIP",
						head, i, pts[j-1], pts[j], d)
				}
			}
		}
	}

	// Asymmetric split-button radii (rounded left, sharp right seam) also follow
	// both arcs and sharp corners without cutting across the interior.
	ar, arad, alen, aperim, ok := outlineInfo(ui.Rect{X: 0, Y: 0, W: 600, H: 36}, [4]float32{6, 0, 0, 6}, 1.5)
	if !ok {
		t.Fatal("outlineInfo(asymmetric) returned !ok")
	}
	// Span crossing the sharp top-right corner must include the exact corner vertex.
	trDist := alen[0]
	pts := appendOutlineSpan(nil, ar, arad, alen, aperim, trDist-5, trDist+5)
	wantCorner := [2]float32{ar.X + ar.W, ar.Y}
	foundCorner := false
	for _, pt := range pts {
		if pt == wantCorner {
			foundCorner = true
			break
		}
	}
	if !foundCorner {
		t.Fatalf("asymmetric span across sharp top-right corner missed vertex %v: pts=%v", wantCorner, pts)
	}
	// Span crossing a rounded corner stays within 0.25 DIP of the true arc radius
	// at every chord midpoint (preventing coarse chords from cutting the arc).
	tlArcStart := aperim - alen[7]
	arcPts := appendOutlineSpan(nil, ar, arad, alen, aperim, tlArcStart, aperim)
	if len(arcPts) < 4 {
		t.Fatalf("rounded corner span too coarse: len=%d", len(arcPts))
	}
	cx, cy, cr := float64(ar.X)+arad[0], float64(ar.Y)+arad[0], arad[0]
	for j := 1; j < len(arcPts); j++ {
		mx := (float64(arcPts[j-1][0]) + float64(arcPts[j][0])) / 2
		my := (float64(arcPts[j-1][1]) + float64(arcPts[j][1])) / 2
		radialErr := math.Abs(math.Hypot(mx-cx, my-cy) - cr)
		if radialErr > 0.25 {
			t.Fatalf("rounded corner chord cut arc: p0=%v p1=%v radialErr=%.3f DIP", arcPts[j-1], arcPts[j], radialErr)
		}
	}
}

func TestStrokeDashedAsymmetricClippedPhaseAndOverflow(t *testing.T) {
	ui.TakeTurn(t)
	radii := [4]float32{6, 0, 0, 6}

	// Render a 200x40 asymmetric button in a full viewport and in a narrow 60x40
	// clipped viewport; the clipped 60x40 region must match pixels identically
	// (dash phase preserved across the clip boundary).
	render := func(clipW float32) []byte {
		tt := ui.NewTester(func() {
			ui.Box().Style(s.Width(clipW), s.Height(40), s.Overflow(s.Clip)).Children(func() {
				canvas := ui.Box().Style(s.Width(200), s.Height(40))
				canvas.Draw(func(p *ui.Painter, bounds ui.Rect) {
					strokeDashedOutlineRadii(p, bounds, radii, 1.5, s.RGB(0, 120, 255))
				})
			})
		}, 200, 40)
		defer tt.Close()
		img := tt.Image()
		// Extract the left 58x40 crop (avoiding clip edge antialiasing at x=59).
		crop := make([]byte, 0, 58*40*4)
		for y := range 40 {
			for x := range 58 {
				c := img.RGBAAt(x, y)
				crop = append(crop, c.R, c.G, c.B, c.A)
			}
		}
		return crop
	}

	fullCrop := render(200)
	clippedCrop := render(60)
	if !bytes.Equal(fullCrop, clippedCrop) {
		t.Fatal("clipped asymmetric dashed outline pixels differ from unclipped outline")
	}

	// Ultra-wide asymmetric buttons (both 200k DIP past typical cut limits and
	// 2M DIP past path span limits) must still paint real dashes and gaps along
	// the visible bottom-left edge rather than turning solid or disappearing.
	for _, width := range []float32{200000, 2000000} {
		ttWide := ui.NewTester(func() {
			ui.Box().Style(s.Width(60), s.Height(60), s.Background(s.RGB(0, 0, 0)), s.Overflow(s.Clip)).Children(func() {
				canvas := ui.Box().Style(s.Width(60), s.Height(60))
				canvas.Draw(func(p *ui.Painter, _ ui.Rect) {
					strokeDashedOutlineRadii(p, ui.Rect{X: 0, Y: 0, W: width, H: 60}, radii, 1.5, s.RGB(0, 120, 255))
				})
			})
		}, 80, 80)
		img := ttWide.Image()
		ttWide.Close()
		var lit, gap int
		for x := 10; x <= 54; x++ {
			col := img.RGBAAt(x, 59)
			if col.B > 100 {
				lit++
			} else if col.B < 20 {
				gap++
			}
		}
		if lit < 8 || gap < 6 {
			t.Errorf("width=%.0f bottom-left edge expected both dashes and gaps, got lit=%d gap=%d", width, lit, gap)
		}
	}

	// Extreme finite float32 dimensions whose float32 sum overflows to +Inf must
	// not hang or panic.
	ttOverflow := ui.NewTester(func() {
		canvas := ui.Box().Style(s.Width(60), s.Height(60))
		canvas.Draw(func(p *ui.Painter, _ ui.Rect) {
			huge := ui.Rect{X: 0, Y: 0, W: math.MaxFloat32 * 0.6, H: math.MaxFloat32 * 0.6}
			strokeDashedOutlineRadii(p, huge, radii, 1.5, s.RGB(0, 120, 255))
		})
	}, 80, 80)
	t.Cleanup(ttOverflow.Close)
	ttOverflow.Frame()
}

func TestRenderContentLeadingIconReadCountAndToggle(t *testing.T) {
	ui.TakeTurn(t)
	mode := ui.NewSignal(theme.AppearanceLight)
	showIcon := ui.NewSignal(true)
	var leadReads int
	var btn ui.Element

	tt := ui.NewTester(func() {
		theme.Adopt(mode)
		ui.Row().Style(s.Padding(8)).Children(func() {
			st := Style{Variant: Neutral, Size: theme.ControlMedium}
			btn = ui.ButtonBase()
			StyleButton(btn, st, StyleOpts{ApplySize: true, TabStop: prop.True})
			lbl := Label("Save")
			BindTextLabel(btn, lbl)
			RenderContent(btn, lbl, ContentOptions{
				Style: st,
				Icon: func() *ui.SVG {
					leadReads++
					if showIcon.Get() {
						return icons.Check()
					}
					return nil
				},
			}, nil, nil)
		})
	}, 240, 80)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	wWithIcon := btn.Bounds().W
	if leadReads > 2 {
		t.Errorf("initial leading icon reads = %d, want <= 2", leadReads)
	}

	leadReads = 0
	showIcon.Set(false)
	tt.Frame()
	wWithoutIcon := btn.Bounds().W
	if leadReads > 2 {
		t.Errorf("leading icon reads on toggle = %d, want <= 2", leadReads)
	}
	if wWithoutIcon >= wWithIcon {
		t.Errorf("hiding leading icon did not collapse width: with=%v without=%v", wWithIcon, wWithoutIcon)
	}

	showIcon.Set(true)
	tt.Frame()
	if got := btn.Bounds().W; math.Abs(float64(got-wWithIcon)) > 0.5 {
		t.Errorf("restoring leading icon width = %v, want %v", got, wWithIcon)
	}
}

func BenchmarkStrokeDashedAsymmetricClipped(b *testing.B) {
	radii := [4]float32{6, 0, 0, 6}
	cases := []struct {
		name  string
		width float32
	}{
		{"w=200", 200},
		{"w=2k", 2000},
		{"w=20k", 20000},
		{"w=200k", 200000},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			var canvas ui.Element
			w := tc.width
			tt := ui.NewTester(func() {
				canvas = ui.Box().Style(s.Width(60), s.Height(60))
				canvas.Draw(func(p *ui.Painter, _ ui.Rect) {
					strokeDashedOutlineRadii(p, ui.Rect{X: 0, Y: 0, W: w, H: 60}, radii, 1.5, s.RGB(0, 120, 255))
				})
			}, 160, 80)
			b.Cleanup(tt.Close)
			tt.Frame()
			b.ResetTimer()
			for i := range b.N {
				// Vary width each iteration so cold uncached rasterization is measured.
				w = tc.width + float32(i%17)*1.5
				canvas.Repaint()
				tt.Frame()
			}
		})
	}
}

func TestIconAngleHiddenAndInvalid(t *testing.T) {
	ui.TakeTurn(t)
	angle := ui.NewSignal(float32(math.NaN()))
	hidden := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Row().Hidden(hidden).Children(func() {
			Icon(ContentOptions{
				Icon: icons.Play, IconAngle: angle.Get,
				TrackIcon: func(ui.Element) prop.Bool { return func() bool { return !hidden.Get() } },
			})
		})
	}, 200, 80)
	defer tt.Close()
	tt.Frame()
	angle.Set(90)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("visible glyph did not turn")
	}
	hidden.Set(true)
	tt.Frame()
	tt.Frame()
	angle.Set(180)
	tt.Frame()
	tt.Frame()
	if tt.Animating() || tt.FrameRequested() {
		t.Error("hidden glyph kept turning")
	}
	hidden.Set(false)
	tt.Frame()
	angle.Set(float32(math.Inf(1)))
	tt.Frame()
	if tt.Animating() {
		t.Fatal("invalid angle changed the target")
	}
	internaltest.AssertClean(t, tt)
}

func TestExpansionScopeTracksEachMount(t *testing.T) {
	first, second := ui.NewSignal(true), ui.NewSignal(true)
	show := ui.NewSignal(true)
	var outer, inner *ExpansionScope
	tt := ui.NewTester(func() {
		outer = WithExpansionScope(ExpansionRow{}, func() {
			inner = WithExpansionScope(ExpansionRow{}, func() {
				RegisterExpansion(first.Get)
			})
			ui.Show(show, func() {
				RegisterExpansion(first.Get)
				RegisterExpansion(second.Get)
			})
		})
	}, 240, 120)
	defer tt.Close()
	check := func(scope *ExpansionScope, mounted, active bool) {
		t.Helper()
		tt.Frame()
		if m, a := scope.State(); m != mounted || a != active {
			t.Fatalf("mounted=%v active=%v, want %v and %v", m, a, mounted, active)
		}
	}
	check(outer, true, true)
	first.Set(false)
	check(inner, true, false)
	check(outer, true, true)
	second.Set(false)
	check(outer, true, false)
	second.Set(true)
	check(outer, true, true)
	show.Set(false)
	check(outer, false, false)
	show.Set(true)
	check(outer, false, false)
	internaltest.AssertClean(t, tt)
}
