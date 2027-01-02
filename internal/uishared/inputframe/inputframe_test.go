package inputframe

import (
	"bytes"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAppearanceGeometryAndTypography(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceLight, false)

	if got := FieldFontSize(tok, theme.ControlMini); got != tok.Typography.Caption {
		t.Errorf("FieldFontSize(Mini) = %v, want %v", got, tok.Typography.Caption)
	}
	if got := FieldFontSize(tok, theme.ControlCompact); got != tok.Typography.Caption {
		t.Errorf("FieldFontSize(Compact) = %v, want %v", got, tok.Typography.Caption)
	}
	if got := FieldFontSize(tok, theme.ControlMedium); got != tok.Typography.Body {
		t.Errorf("FieldFontSize(Medium) = %v, want %v", got, tok.Typography.Body)
	}

	if got := FieldRadius(tok, theme.ControlCompact); got != tok.Radius.Small {
		t.Errorf("FieldRadius(Compact) = %v, want %v", got, tok.Radius.Small)
	}
	if got := FieldRadius(tok, theme.ControlMedium); got != tok.Radius.Control {
		t.Errorf("FieldRadius(Medium) = %v, want %v", got, tok.Radius.Control)
	}

	if got := EffectiveControlRadius(tok, theme.ControlMedium, Underlined, true); got != 0 {
		t.Errorf("EffectiveControlRadius(Underlined, pill) = %v, want 0", got)
	}
	if got := EffectiveControlRadius(tok, theme.ControlMedium, Borderless, true); got != 0 {
		t.Errorf("EffectiveControlRadius(Borderless, pill) = %v, want 0", got)
	}
	if got := EffectiveControlRadius(tok, theme.ControlMedium, Outlined, true); got != tok.Radius.Pill {
		t.Errorf("EffectiveControlRadius(Outlined, pill) = %v, want %v", got, tok.Radius.Pill)
	}
	if got := EffectiveControlRadius(tok, theme.ControlCompact, Filled, false); got != tok.Radius.Small {
		t.Errorf("EffectiveControlRadius(Compact, Filled) = %v, want %v", got, tok.Radius.Small)
	}

	if got := FieldEditorHeight(theme.ControlMedium, Borderless); got != theme.ControlMedium.Height() {
		t.Errorf("FieldEditorHeight(Borderless) = %v, want %v", got, theme.ControlMedium.Height())
	}
	if got := FieldEditorHeight(theme.ControlMedium, Outlined); got != theme.ControlMedium.Height()-2*theme.BorderWidthBase {
		t.Errorf("FieldEditorHeight(Outlined) = %v, want %v", got, theme.ControlMedium.Height()-2*theme.BorderWidthBase)
	}

	side, margin := FieldActionGeometry(theme.ControlMedium)
	if side != theme.ControlMedium.Height()-8 || margin != 3 {
		t.Errorf("FieldActionGeometry(Medium) = (%v, %v), want (%v, 3)", side, margin, theme.ControlMedium.Height()-8)
	}
	miniSide, miniMargin := FieldActionGeometry(theme.ControlMini)
	if miniSide < 16 || miniMargin != 1 {
		t.Errorf("FieldActionGeometry(Mini) = (%v, %v), want (>=16, 1)", miniSide, miniMargin)
	}

	outer, gap := FieldPadding(theme.ControlMedium, Outlined)
	if outer != 12 || gap != 8 {
		t.Errorf("FieldPadding(Medium, Outlined) = (%v, %v), want (12, 8)", outer, gap)
	}
	outer, gap = FieldPadding(theme.ControlCompact, Borderless)
	if outer != 0 || gap != 6 {
		t.Errorf("FieldPadding(Compact, Borderless) = (%v, %v), want (0, 6)", outer, gap)
	}

	if got := ResolveFontFamily(nil, true); got != "" {
		t.Errorf("ResolveFontFamily(nil, true) = %q, want empty", got)
	}
	if got := ResolveFontFamily(nil, false); got != "" {
		t.Errorf("ResolveFontFamily(nil, false) = %q, want empty", got)
	}
	if got := ResolveFontFamily(tok, true); got != tok.Typography.MonoFont {
		t.Errorf("ResolveFontFamily(tok, true) = %q, want %q", got, tok.Typography.MonoFont)
	}
	if got := ResolveFontFamily(tok, false); got != tok.Native.Font {
		t.Errorf("ResolveFontFamily(tok, false) = %q, want %q", got, tok.Native.Font)
	}

	raw := s.RGBA(12, 34, 56, 255)
	if got := ResolveTokensColor(nil, raw); got != raw {
		t.Errorf("ResolveTokensColor(nil, raw) = %v, want %v", got, raw)
	}
	if got := ResolveTokensColor(tok, raw); got != raw {
		t.Errorf("ResolveTokensColor(tok, raw) = %v, want %v", got, raw)
	}
	if got := ResolveTokensColor(tok, tok.Border.Control); !got.IsSet() {
		t.Errorf("ResolveTokensColor(tok, Border.Control) should remain set")
	}
}

func TestFieldStateFrameAndHasNotch(t *testing.T) {
	ui.TakeTurn(t)
	tokLight := theme.Resolve(theme.AppearanceLight, false)
	tokHC := theme.Resolve(theme.AppearanceLight, true)

	tokSig := ui.NewSignal(tokLight)
	disSig := ui.NewSignal(false)
	roSig := ui.NewSignal(false)
	invSig := ui.NewSignal(false)

	makeState := func(app Appearance) FieldState {
		return FieldState{
			Size:       theme.ControlMedium,
			Appearance: app,
			Tokens:     tokSig,
			Disabled:   disSig,
			ReadOnly:   roSig,
			Invalid:    invSig,
		}
	}

	for _, size := range []theme.ControlSize{theme.ControlCompact, theme.ControlMini} {
		for _, app := range []Appearance{Outlined, Filled, Underlined, Borderless} {
			state := makeState(app)
			state.Size = size
			if got, want := state.Frame(ui.Element{}, false, s.Color{}).Radius, EffectiveControlRadius(tokLight, size, app, false); got != want {
				t.Errorf("size %v appearance %v radius=%v, want %v", size, app, got, want)
			}
		}
	}
	// Outlined resting vs notched.
	f := makeState(Outlined).Frame(ui.Element{}, false, s.Color{})
	if f.Background != tokLight.FieldSurface() || f.Edge != tokLight.Border.Control || f.HasNotch() {
		t.Errorf("Outlined resting frame mismatch: %+v", f)
	}
	fn := makeState(Outlined).Frame(ui.Element{}, true, s.Color{})
	if fn.Background != tokLight.FieldSurface() || !fn.HasNotch() {
		t.Errorf("Outlined notched frame mismatch: %+v", fn)
	}

	// Borderless clears radius and edge and never has a notch.
	fb := makeState(Borderless).Frame(ui.Element{}, true, tokLight.Status.Success.Mark)
	if fb.Radius != 0 || fb.Edge != s.Transparent || fb.HasNotch() {
		t.Errorf("Borderless frame mismatch: %+v", fb)
	}

	// Underlined clears radius and never has a notch.
	fu := makeState(Underlined).Frame(ui.Element{}, true, s.Color{})
	if fu.Radius != 0 || fu.HasNotch() {
		t.Errorf("Underlined frame mismatch: %+v", fu)
	}

	// Filled resting is quiet in standard contrast, strong in high contrast.
	state := makeState(Filled)
	filled := FrameMemo(func() FieldFrame { return state.Frame(ui.Element{}, false, s.Color{}) })
	ff := filled.Get()
	if ff.Edge != s.Transparent {
		t.Errorf("Filled resting should be quiet with transparent edge, got %+v", ff)
	}
	tokSig.Set(tokHC)
	ffHC := filled.Get()
	if ffHC.Edge != tokHC.Border.Strong {
		t.Errorf("Filled high-contrast should use Border.Strong, got %+v", ffHC)
	}
	tokOLED := theme.Resolve(theme.AppearanceBlack, false)
	tokSig.Set(tokOLED)
	if got := filled.Get(); got.Background != tokOLED.Surface.Hover || got.Edge != s.Transparent {
		t.Errorf("filled frame did not follow black appearance: %+v", got)
	}
	tokSig.Set(tokLight)
	if got := filled.Get(); *got != *ff {
		t.Error("switching back did not restore the resting frame")
	}

	// Custom border color is applied when enabled and valid, overridden by invalid and disabled.
	custom := s.RGBA(20, 120, 220, 255)
	fc := makeState(Outlined).Frame(ui.Element{}, false, custom)
	if fc.Edge != custom {
		t.Errorf("custom edge = %v, want %v", fc.Edge, custom)
	}
	invSig.Set(true)
	fi := makeState(Outlined).Frame(ui.Element{}, false, custom)
	if fi.Edge != tokLight.Status.Danger.Mark {
		t.Errorf("invalid edge = %v, want %v", fi.Edge, tokLight.Status.Danger.Mark)
	}
	disSig.Set(true)
	fd := makeState(Outlined).Frame(ui.Element{}, false, custom)
	if fd.Edge != tokLight.Disabled.Border || fd.Background != tokLight.Disabled.Surface {
		t.Errorf("disabled should take precedence over invalid: %+v", fd)
	}
	disSig.Set(false)
	invSig.Set(false)
	roSig.Set(true)
	fro := makeState(Underlined).Frame(ui.Element{}, false, s.Color{})
	if fro.Edge != tokLight.Disabled.Border || fro.Background != s.Transparent {
		t.Errorf("read-only Underlined should keep transparent bg and disabled border: %+v", fro)
	}
}

func TestPropBoolReaderAndDisabledRelay(t *testing.T) {
	ui.TakeTurn(t)
	nilReader := PropBoolReader(nil)
	if nilReader.Peek() {
		t.Fatal("PropBoolReader(nil) should be false")
	}

	src := ui.NewSignal(false)
	readProp := PropBoolReader(src.Get)
	if readProp.Peek() {
		t.Fatal("PropBoolReader should mirror initial false")
	}
	src.Set(true)
	if !readProp.Peek() {
		t.Fatal("PropBoolReader should mirror true update")
	}

	var relay *DisabledRelay
	var alive bool
	var relayedReads int
	tt := ui.NewTester(func() {
		alive = true
		ui.OnCleanup(func() { alive = false })
		relay = NewDisabledRelay()
		relay.Bind(src, &alive)
		relay.Bind(nil, &alive) // safe no-op
		ui.Watch(func() bool { return relay.Get() }, func(_, _ bool) {
			relayedReads++
		})
	}, 120, 60)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})
	tt.Frame()

	if !relay.Peek() || !relay.Get() {
		t.Fatalf("relay should reflect src=true, got peek=%v get=%v", relay.Peek(), relay.Get())
	}
	src.Set(false)
	tt.Frame()
	if relay.Peek() || relay.Get() {
		t.Fatalf("relay should reflect src=false, got peek=%v get=%v", relay.Peek(), relay.Get())
	}

	before := relayedReads
	alive = false
	src.Set(true)
	if relay.Peek() != relay.Get() {
		t.Error("stopped relay sampled the live source")
	}
	tt.Frame()
	if relayedReads != before {
		t.Errorf("relay should not write signal after alive=false; reads went %d -> %d", before, relayedReads)
	}
}

func TestBlurProbeAttachAndRepaint(t *testing.T) {
	ui.TakeTurn(t)
	if zero := AttachBlurProbe(ui.Element{}, nil, nil); zero.leaf.Valid() {
		t.Fatal("AttachBlurProbe on invalid host should return empty BlurProbe")
	}

	disSig := ui.NewSignal(false)
	var alive bool
	var probe BlurProbe
	var seen []bool

	tt := ui.NewTester(func() {
		alive = true
		ui.OnCleanup(func() { alive = false })
		host := ui.Box().Disabled(disSig.Get).Style(s.Width(60), s.Height(30))
		probe = AttachBlurProbe(host, &alive, func(disabled bool) {
			seen = append(seen, disabled)
		})
	}, 120, 60)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	tt.Frame()
	if len(seen) == 0 || seen[len(seen)-1] {
		t.Fatalf("expected initial probe paint with disabled=false, got %v", seen)
	}

	disSig.Set(true)
	probe.Repaint()
	tt.Frame()
	if !seen[len(seen)-1] {
		t.Fatalf("expected disabled=true after disabling host, got %v", seen)
	}

	count := len(seen)
	alive = false
	probe.Repaint()
	tt.Frame()
	if len(seen) != count {
		t.Errorf("probe should not invoke callback after alive=false; count %d -> %d", count, len(seen))
	}
}

func TestBindFrameOuterFocusRectAndPaintNotched(t *testing.T) {
	ui.TakeTurn(t)
	if _, ok := OuterFocusRect(ui.Element{}, ui.Element{}, ui.Rect{W: 10, H: 10}); ok {
		t.Fatal("OuterFocusRect should return false for invalid elements")
	}

	mode := ui.NewSignal(theme.AppearanceLight)
	appSig := ui.NewSignal(Outlined)
	disSig := ui.NewSignal(false)
	invSig := ui.NewSignal(false)
	val := ui.NewSignal("hello")

	var frameEl ui.Element
	var ed *ui.TextInputElement
	var notchBorders, notchFocus int
	var lastNotchEdge s.Color
	var notchDis bool

	tt := ui.NewTester(func() {
		theme.Adopt(mode)
		ui.Column().Style(s.Width(240), s.Padding(12), s.Gap(8)).Children(func() {
			frameEl = NewFieldFrame()
			tokens := paintutil.ObserveTheme(frameEl)
			frameEl.Children(func() {
				ed = ui.TextInputBase(val)
				StopCaretOnCleanup(ed)
				BindTextLabel(ed.Element, func() string { return "Sample" })
				BindTextLabel(ed.Element, nil)
				ed.Element.Disabled(disSig.Get).FocusRing(false).DimDisabled(false)
				edDis := paintutil.EffectiveDisabled(ed.Element)
				st := FieldState{
					Size:       theme.ControlMedium,
					Appearance: appSig.Peek(),
					Tokens:     tokens,
					Disabled:   edDis,
					ReadOnly:   PropBoolReader(nil),
					Invalid:    invSig,
				}
				st.AffixRow(true, func() {
					st.AffixIcon(icons.Search)
					st.AffixText(func() string { return "$" }, s.Attr{})
				})
				st.BindEditorStyle(ed.Element, func() bool { return true }, func() bool { return false }, true)
			})
			edDis := paintutil.EffectiveDisabled(ed.Element)
			BindFrame(frameEl, theme.ControlMedium, func() FieldFrame {
				st := FieldState{
					Size:       theme.ControlMedium,
					Appearance: appSig.Get(),
					Tokens:     tokens,
					Disabled:   edDis,
					ReadOnly:   PropBoolReader(nil),
					Invalid:    invSig,
				}
				f := st.Frame(frameEl, false, s.Color{})
				f.Radius = EffectiveControlRadius(f.Tokens, theme.ControlMedium, f.Appearance, false)
				return f
			})

			// Exercise PaintNotched in a passive canvas.
			notchedHost := NewFieldFrame().Style(s.Height(36))
			notchedTokens := paintutil.ObserveTheme(notchedHost)
			canvas, ok := paintutil.PassiveCanvas(notchedHost, paintutil.CanvasStyle)
			if ok {
				read := paintutil.Bind(func() FieldFrame {
					tok := notchedTokens.Get()
					return FieldFrame{
						Tokens:      tok,
						Appearance:  Outlined,
						Notched:     true,
						FocusWithin: !notchDis,
						Disabled:    notchDis,
						Invalid:     invSig.Get(),
						Radius:      tok.Radius.Control,
						Edge:        tok.Border.Control,
					}
				}, canvas)
				canvas.Draw(func(p *ui.Painter, r ui.Rect) {
					read().PaintNotched(p, r, func(_ *ui.Painter, _ ui.Rect, edge s.Color) {
						notchBorders++
						lastNotchEdge = edge
					}, func(_ *ui.Painter, _ ui.Rect, _ *theme.Tokens, _ bool) {
						notchFocus++
					})
				})
			}
		})
	}, 300, 140)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	tt.Frame()
	ed.Element.Focus()
	tt.Frame()

	// Focused PaintNotched draws the single-ring focus stroke instead of the resting border.
	if notchBorders != 0 || notchFocus == 0 {
		t.Fatalf("expected focused PaintNotched to invoke only focus (%d) and skip resting border (%d)", notchFocus, notchBorders)
	}

	// Switch appearances to exercise Underlined, Filled, and Borderless paint paths.
	appSig.Set(Underlined)
	tt.Frame()
	appSig.Set(Filled)
	invSig.Set(true)
	tt.Frame()
	appSig.Set(Borderless)
	tt.Frame()

	// Disable notched frame and verify disabled border fallback suppresses focus paint.
	tokLight := theme.Resolve(theme.AppearanceLight, false)
	notchDis = true
	prevFocus := notchFocus
	invSig.Set(false)
	tt.Frame()
	if notchFocus != prevFocus {
		t.Errorf("disabled PaintNotched should not invoke focus callback; %d -> %d", prevFocus, notchFocus)
	}
	if notchBorders == 0 {
		t.Error("disabled PaintNotched did not invoke border callback")
	}
	if lastNotchEdge != tokLight.Disabled.Border {
		t.Errorf("disabled PaintNotched edge = %v, want %v", lastNotchEdge, tokLight.Disabled.Border)
	}
}

func TestBindRevealTogglesAndRespectsDisabled(t *testing.T) {
	ui.TakeTurn(t)
	if el := BindReveal(ui.NewSignal(false), nil, nil); el.Valid() {
		t.Fatal("BindReveal with nil builder should return invalid element")
	}

	reveal := ui.NewSignal(false)
	disSig := ui.NewSignal(false)
	var lastLabel func() string
	var lastIcon func() *ui.SVG

	tt := ui.NewTester(func() {
		BindReveal(reveal, disSig, func(label func() string, icon func() *ui.SVG) ui.Element {
			lastLabel = label
			lastIcon = icon
			return ui.ButtonBase().Key("reveal-btn").Label(label).Style(s.Width(28), s.Height(28))
		})
	}, 120, 60)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	tt.Frame()
	showLabel := lastLabel()
	showIcon := lastIcon()
	if showLabel == "" || showIcon == nil {
		t.Fatalf("expected non-empty show label and icon, got label=%q icon=%v", showLabel, showIcon)
	}

	if err := tt.Click(showLabel); err != nil {
		t.Fatalf("Click(%q) failed: %v", showLabel, err)
	}
	tt.Frame()
	if !reveal.Peek() {
		t.Fatal("clicking enabled reveal button should toggle reveal to true")
	}
	hideLabel := lastLabel()
	if hideLabel == "" || hideLabel == showLabel {
		t.Errorf("expected hide label to differ from show label %q, got %q", showLabel, hideLabel)
	}

	// Disabled button must block clicks.
	disSig.Set(true)
	tt.Frame()
	_ = tt.Click(hideLabel)
	tt.Frame()
	if !reveal.Peek() {
		t.Fatal("clicking disabled reveal button must not toggle reveal")
	}
}

func TestDisabledRelayRebind(t *testing.T) {
	ui.TakeTurn(t)
	a, b := ui.NewSignal(false), ui.NewSignal(false)
	var r *DisabledRelay
	var reads int
	tt := ui.NewTester(func() {
		r = NewDisabledRelay()
		r.Bind(readers.Pair[bool]{Read: func() bool { reads++; return a.Get() }, Sample: a.Peek}, nil)
		r.Bind(b, nil)
	}, 80, 40)
	defer tt.Close()
	tt.Frame()
	reads = 0
	for _, v := range []bool{true, false} {
		a.Set(v)
		b.Set(!v)
		tt.Frame()
		if reads != 0 {
			t.Errorf("old source read %d times", reads)
		}
		if got := r.Get(); got != b.Peek() || got != r.Peek() {
			t.Errorf("Get=%t Peek=%t current source=%t", got, r.Peek(), b.Peek())
		}
	}
}

func TestGroupedFieldRadius(t *testing.T) {
	ui.TakeTurn(t)
	tok := theme.Resolve(theme.AppearanceLight, false)
	for _, size := range []theme.ControlSize{theme.ControlMini, theme.ControlCompact, theme.ControlMedium} {
		f := FieldFrame{Tokens: tok, Appearance: Outlined, Left: true, Right: true, Radius: FieldRadius(tok, size), Background: tok.Text.Primary}
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Width(80), s.Gap(0)).Children(func() {
				for _, grouped := range []bool{false, true} {
					f.Grouped = grouped
					NewFieldFrame().Style(f.Layout(32, false, s.BorderColor(f.Background)))
				}
			})
		}, 80, 64)
		img := tt.Image()
		half := len(img.Pix) / 2
		if half == 0 || !bytes.Equal(img.Pix[:half], img.Pix[half:]) {
			t.Errorf("size %v single-item group changed field corners", size)
		}
		tt.Close()
	}
}

func TestStrokeRoundedRectRadiiReusesPathZeroAllocs(t *testing.T) {
	ui.TakeTurn(t)
	tok := theme.Resolve(theme.AppearanceBlack, false)
	bounds := ui.Rect{X: 4, Y: 4, W: 120, H: 36}
	radii := [4]float32{6, 0, 0, 6}
	var reusable ui.Path
	// Warm the path's backing command buffer once before measuring steady-state paints.
	tt := ui.NewTester(func() {
		box := ui.Box().Style(s.Width(132), s.Height(48))
		box.Draw(func(p *ui.Painter, _ ui.Rect) {
			paintFocusBorderRadii(p, &reusable, bounds, tok, radii, false)
		})
	}, 132, 48)
	defer tt.Close()
	tt.Frame()

	// Exercise path rebuild/reset directly under zero-allocation budget.
	allocs := testing.AllocsPerRun(50, func() {
		buildRoundedRectRadiiPath(&reusable, bounds, radii, FocusBorderWidth(tok))
	})
	if allocs != 0 {
		t.Fatalf("buildRoundedRectRadiiPath with reused ui.Path allocated %.2f allocs/run, want 0", allocs)
	}
}

func TestAsyncFrame(t *testing.T) {
	ui.TakeTurn(t)
	var src *ui.AsyncSource[bool]
	tt := ui.NewTester(func() {
		valid, supply := ui.NewAsyncSource[bool]()
		src = supply
		frame := NewFieldFrame().Style(s.Width(80))
		state := FieldState{Tokens: paintutil.ObserveTheme(frame), Invalid: valid}
		BindFrame(frame, theme.ControlMedium, func() FieldFrame { return state.Frame(frame, false, s.Color{}) })
	}, 120, 80)
	defer tt.Close()
	src.Resolve(true)
	tt.Frame()
}

func TestCancelCompositionKeepsHostInputMethodOff(t *testing.T) {
	ui.TakeTurn(t)
	blocked := ui.NewSignal(false)
	enabled := false
	tt := ui.NewTester(func() {
		// Some platforms keep composing even when the host disables input methods.
		CancelCompositionOn(blocked.Get, func() bool { return true }, func(on bool) { enabled = on })
	}, 120, 60)
	defer tt.Close()
	tt.Frame()
	blocked.Set(true)
	tt.Frame()
	blocked.Set(false)
	tt.Frame()
	if enabled {
		t.Fatal("restored input methods disabled by the host")
	}
}

func TestDisabledRelayRebindAcrossBranchUnmount(t *testing.T) {
	for _, mode := range []string{"show", "dynamic"} {
		t.Run(mode, func(t *testing.T) {
			ui.TakeTurn(t)
			branch := ui.NewSignal(0)
			src1 := ui.NewSignal(false)
			src2 := ui.NewSignal(false)
			var relay *DisabledRelay
			tt := ui.NewTester(func() {
				relay = NewDisabledRelay()
				if mode == "show" {
					ui.Show(func() bool { return branch.Get() == 0 }, func() {
						alive := true
						ui.OnCleanup(func() { alive = false })
						relay.Bind(src1, &alive)
					}, func() {
						alive := true
						ui.OnCleanup(func() { alive = false })
						relay.Bind(src2, &alive)
					})
				} else {
					ui.DynamicOn(branch.Get, func(cur int) {
						alive := true
						ui.OnCleanup(func() { alive = false })
						if cur == 0 {
							relay.Bind(src1, &alive)
						} else {
							relay.Bind(src2, &alive)
						}
					})
				}
			}, 120, 60)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			tt.Frame()
			branch.Set(1)
			tt.Frame()
			src2.Set(true)
			tt.Frame()
			if !relay.Get() || !relay.Peek() {
				t.Fatalf("%s: after rebind and src2=true, Get()=%v Peek()=%v, want (true, true)",
					mode, relay.Get(), relay.Peek())
			}
			src2.Set(false)
			tt.Frame()
			if relay.Get() || relay.Peek() {
				t.Fatalf("%s: after src2=false, Get()=%v Peek()=%v, want (false, false)",
					mode, relay.Get(), relay.Peek())
			}
		})
	}
}

func TestBuildRoundedRectRadiiPathSanitizesNonFiniteRadii(t *testing.T) {
	ui.TakeTurn(t)
	tok := theme.Resolve(theme.AppearanceLight, false)
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))

	render := func(radii [4]float32) []byte {
		tt := ui.NewTester(func() {
			ui.Box().Style(s.Size(80, 32)).Draw(func(p *ui.Painter, r ui.Rect) {
				PaintFocusBorderRadii(p, r, tok, radii, false)
			})
		}, 80, 32)
		defer tt.Close()
		tt.Frame()
		return append([]byte(nil), tt.Image().Pix...)
	}

	want := render([4]float32{0, 8, 8, 0})
	if got := render([4]float32{nan, 8, 8, 0}); !bytes.Equal(got, want) {
		t.Fatal("NaN corner radius did not normalize to 0 when painting focus border")
	}
	if got := render([4]float32{posInf, 8, 8, 0}); !bytes.Equal(got, want) {
		t.Fatal("+Inf corner radius did not normalize to 0 when painting focus border")
	}

	// Adjacent large finite radii must not overflow float32 sum and zero out corners.
	largeWant := render([4]float32{1e10, 1e10, 0, 0})
	if got := render([4]float32{math.MaxFloat32, math.MaxFloat32, 0, 0}); !bytes.Equal(got, largeWant) {
		t.Fatal("adjacent MaxFloat32 radii overflowed sum and altered rendered focus border")
	}
}
