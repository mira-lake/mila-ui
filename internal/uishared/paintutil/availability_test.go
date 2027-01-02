package paintutil

import (
	"context"
	"image/color"
	"math"
	"sync"
	"testing"
	"testing/synctest"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestEffectiveDisabledPolarityInheritanceAndRecovery(t *testing.T) {
	ui.TakeTurn(t)
	parentDis := ui.NewSignal(false)
	selfDis := ui.NewSignal(false)
	var (
		dis          ui.Reader[bool]
		selfDraws    int
		selfClicks   int
		selfHovers   int
		selfKeys     int
		siblingClick int
		target       ui.Element
		sibling      ui.Element
	)

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(8), s.Gap(8)).Children(func() {
			ui.Column().Disabled(parentDis).Children(func() {
				target = ui.ButtonBase().Label("Target").Style(s.Size(60, 28)).
					Disabled(selfDis).
					Draw(func(_ *ui.Painter, _ ui.Rect) { selfDraws++ }).
					OnClick(func() { selfClicks++ }).
					OnHover(func(in bool) {
						if in {
							selfHovers++
						}
					}).
					OnKey(func(ev ui.KeyEvent) bool {
						if ev.Key == ui.KeySpace {
							selfKeys++
							return true
						}
						return false
					})
				dis = EffectiveDisabled(target)
			})
			sibling = ui.ButtonBase().Label("Sibling").Style(s.Size(60, 28)).
				Disabled(dis.Get).
				OnClick(func() { siblingClick++ })
		})
	}, 120, 100)
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()

	// Enabled initially: polarity is false (not disabled).
	if dis.Peek() || ui.Untrack(dis.Get) {
		t.Fatal("expected EffectiveDisabled=false when enabled")
	}
	if selfDraws == 0 {
		t.Fatal("EffectiveDisabled clobbered target Draw")
	}

	// Verify target interaction (hover, click, key) works unhindered.
	b := target.Bounds()
	tt.MoveTo(b.Center())
	tt.ClickAt(b.Center())
	target.Focus()
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if selfClicks != 1 || selfHovers == 0 || selfKeys != 1 {
		t.Fatalf("target interaction broken: clicks=%d hovers=%d keys=%d", selfClicks, selfHovers, selfKeys)
	}

	// Sibling works while enabled.
	sb := sibling.Bounds()
	tt.ClickAt(sb.Center())
	tt.Frame()
	if siblingClick != 1 {
		t.Fatalf("enabled sibling click count = %d, want 1", siblingClick)
	}

	// Self disabled mirrors true to EffectiveDisabled and blocks sibling.
	selfDis.Set(true)
	tt.Frame()
	tt.Frame()
	if !dis.Peek() || !ui.Untrack(dis.Get) {
		t.Fatal("expected EffectiveDisabled=true when self disabled")
	}
	tt.ClickAt(sb.Center())
	tt.Frame()
	if siblingClick != 1 {
		t.Fatalf("disabled sibling fired click: count=%d", siblingClick)
	}

	// Self recovers to false without self-locking.
	selfDis.Set(false)
	tt.Frame()
	tt.Frame()
	if dis.Peek() || ui.Untrack(dis.Get) {
		t.Fatal("EffectiveDisabled failed to recover after self re-enabled")
	}

	// Ancestor disabled propagates and recovers cleanly.
	parentDis.Set(true)
	tt.Frame()
	tt.Frame()
	if !dis.Peek() || !ui.Untrack(dis.Get) {
		t.Fatal("expected EffectiveDisabled=true when ancestor disabled")
	}
	parentDis.Set(false)
	tt.Frame()
	tt.Frame()
	if dis.Peek() || ui.Untrack(dis.Get) {
		t.Fatal("EffectiveDisabled failed to recover after ancestor re-enabled")
	}
}

func TestEffectiveDisabledInvalidLeafAndDisposal(t *testing.T) {
	ui.TakeTurn(t)
	mounted := ui.NewSignal(true)
	var (
		invalidDis ui.Reader[bool]
		leafDis    ui.Reader[bool]
		liveDis    ui.Reader[bool]
	)

	tt := ui.NewTester(func() {
		invalidDis = EffectiveDisabled(ui.Element{})
		leaf := ui.Text("plain leaf")
		leafDis = EffectiveDisabled(leaf)
		ui.Show(mounted.Get, func() {
			box := ui.Box().Style(s.Size(40, 24))
			liveDis = EffectiveDisabled(box)
		})
	}, 100, 60)
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()

	if !invalidDis.Peek() || !ui.Untrack(invalidDis.Get) {
		t.Fatal("invalid element must report EffectiveDisabled=true")
	}
	if !leafDis.Peek() || !ui.Untrack(leafDis.Get) {
		t.Fatal("unsupported plain Text leaf must report EffectiveDisabled=true")
	}
	if liveDis.Peek() || ui.Untrack(liveDis.Get) {
		t.Fatal("mounted box should report EffectiveDisabled=false")
	}

	mounted.Set(false)
	tt.Frame()
	if !liveDis.Peek() || !ui.Untrack(liveDis.Get) {
		t.Fatal("disposed target must report EffectiveDisabled=true")
	}
}

func TestObserveThemeOnAndHelpers(t *testing.T) {
	ui.TakeTurn(t)
	useDark := ui.NewSignal(false)
	var (
		observed ui.Reader[*theme.Tokens]
		painted  []theme.AppearanceMode
		hoverIn  int
		moved    int
		box      ui.Element
		invalid  = ui.NewSignal(false)
	)

	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Themed(func() *ui.Theme {
			if useDark.Get() {
				return theme.Theme(true)
			}
			return theme.Theme(false)
		}).Children(func() {
			_ = InertOwner()
			box = ui.Box().Focusable().Style(s.Size(80, 40))
			observed = ObserveThemeOn(box, func(_ *ui.Painter, _ ui.Rect, tok *theme.Tokens) {
				painted = append(painted, tok.Mode)
			})
			HoverLayer(box, -1, func(in bool) {
				if in {
					hoverIn++
				}
			}, func(_, _ float32) {
				moved++
			})
			BindFocusRing(box, observed, invalid.Get)
		})
	}, 120, 80)
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()

	if observed.Peek().Mode != theme.AppearanceLight {
		t.Fatalf("ObserveThemeOn initial mode = %v, want light", observed.Peek().Mode)
	}
	b := box.Bounds()
	tt.MoveTo(b.Center())
	tt.Frame()
	if hoverIn == 0 || moved == 0 {
		t.Fatalf("HoverLayer did not observe hover/move: hover=%d move=%d", hoverIn, moved)
	}

	// Geometry helpers: PointerLocal, LocalPoint, Inside.
	pt, ok := PointerLocal(box, ui.PointerEvent{Window: ui.Point{X: b.X + 10, Y: b.Y + 5}})
	if !ok || pt.X < 9 || pt.X > 11 || pt.Y < 4 || pt.Y > 6 {
		t.Fatalf("PointerLocal valid = (%+v, %v)", pt, ok)
	}
	if _, ok := PointerLocal(box, ui.PointerEvent{Window: ui.Point{X: float32(math.NaN()), Y: 0}}); ok {
		t.Fatal("PointerLocal accepted NaN")
	}
	if _, ok := PointerLocal(box, ui.PointerEvent{Window: ui.Point{X: 2e6, Y: 0}}); ok {
		t.Fatal("PointerLocal accepted extreme coord > 1e6")
	}
	lx, ly, lw, lh, lok := LocalPoint(box, b.X+10, b.Y+5)
	if !lok || !Inside(lx, ly, lw, lh) {
		t.Fatalf("LocalPoint/Inside failed: (%v,%v,%v,%v,%v)", lx, ly, lw, lh, lok)
	}
	if Inside(-1, 0, lw, lh) || Inside(lw, 0, lw, lh) {
		t.Fatal("Inside failed half-open bounds check")
	}

	// Native theme switch updates ObserveThemeOn.
	useDark.Set(true)
	invalid.Set(true)
	tt.Frame()
	tt.Frame()
	if observed.Peek().Mode != theme.AppearanceDark {
		t.Fatalf("ObserveThemeOn updated mode = %v, want dark", observed.Peek().Mode)
	}
	if len(painted) == 0 || painted[len(painted)-1] != theme.AppearanceDark {
		t.Fatalf("ObserveThemeOn paint did not receive dark tokens: %v", painted)
	}
}

func TestChromeDrawingAndMeterSemantics(t *testing.T) {
	ui.TakeTurn(t)
	known := ui.NewSignal(true)
	val := ui.NewSignal(42.0)
	labelSig := ui.NewSignal("CPU")
	textSig := ui.NewSignal("42%")
	descSig := ui.NewSignal("Usage")
	tok := theme.Resolve(theme.AppearanceDark, false)
	var scrollEl ui.Element

	tt := ui.NewTester(func() {
		tokReader := theme.TokensOf()
		ui.Column().Style(s.Size(s.Fill), s.Gap(4), s.Padding(4), Panel(tokReader)).Children(func() {
			MeterSemantics(func() MeterReading {
				if !known.Get() {
					return MeterReading{Known: false, Label: labelSig.Get(), Text: "Unknown"}
				}
				return MeterReading{
					Known: true, Min: 0, Max: 100, Value: val.Get(),
					Label: labelSig.Get(), Text: textSig.Get(), Description: descSig.Get(),
				}
			})
			ui.Box().Style(s.Size(48, 24), Inset(tokReader)).Draw(func(p *ui.Painter, r ui.Rect) {
				PaintSelectionMark(p, r, tok, false, SelectionMark{})
				PaintDisclosureChevron(p, ui.Rect{X: r.X + 8, Y: r.Y + 4, W: 14, H: 14}, 0.5, false, tok.Text.Muted)
				PaintTreeGuides(p, r, 2, 12, 8, false, tok.Border.Hairline)
			})
			LegendMark(tokReader, 8, 8, func() s.Color { return tok.Status.Success.Mark })
			ui.Box().Style(TrackStyle(tokReader, 8, func() s.Color { return tok.Border.Subtle }))
			scrollEl = ui.Box().Style(s.Size(48, 20), s.NoShrink(true), s.Background(tok.Action.Primary))
			ui.Text("Body").Style(MutedBody(tokReader), HeaderDivider(tokReader))
			ui.TextInput(ui.NewSignal("hi")).Style(EditorInk(tokReader))
			FloatingSurface(ui.Box().Style(s.Size(20, 20)), tokReader)
		})
	}, 120, 160)
	t.Cleanup(tt.Close)
	tt.Frame()

	ScrollEdgeMask(scrollEl, tok.Text.Primary, 10, 100, 0.15, 0.85, 90)
	tt.Frame()
	r := scrollEl.Bounds()
	x, y := int(r.X), int(r.Y+r.H/2)
	edge, mid := tt.Image().RGBAAt(x, y), tt.Image().RGBAAt(x+24, y)
	ScrollEdgeMask(scrollEl, tok.Text.Primary, 0, 0, 0.15, 0.85, 90)
	tt.Frame()
	if edge == mid || tt.Image().RGBAAt(x, y) != mid || tt.Image().RGBAAt(x+24, y) != mid {
		t.Errorf("edge=%v middle=%v cleared=%v", edge, mid, tt.Image().RGBAAt(x, y))
	}

	if ink := SupportingInk(tok, tok.Selection.Surface, tok.Surface.Canvas); theme.ContrastRatio(ink, theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)) < theme.ContrastNormalText {
		t.Fatalf("SupportingInk failed WCAG normal-text contrast: %v", ink)
	}

	// Clearing Label/Text/Description while Known stays true must clear stale a11y strings.
	labelSig.Set("")
	textSig.Set("")
	descSig.Set("")
	tt.Frame()
	readMeters := func() []ui.AccessInfo {
		var result []ui.AccessInfo
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleMeter {
				result = append(result, a)
			}
		}
		return result
	}
	meters := readMeters()
	if len(meters) != 1 || meters[0].Now != 42 {
		t.Fatalf("meter=%+v", meters)
	}
	for _, a := range meters {
		if a.Role == ui.RoleMeter && (a.Name != "" || a.Value != "" || a.Description != "") {
			t.Fatalf("MeterSemantics retained stale accessibility strings after clearing: %+v", a)
		}
	}
	labelSig.Set("CPU")
	textSig.Set("75%")
	descSig.Set("Usage")

	// Switch MeterSemantics from Known=true to Known=false and back.
	known.Set(false)
	tt.Frame()
	group, ok := tt.AccessNamed("CPU")
	if !ok || group.Role != ui.RoleGroup || group.Value != "Unknown" || group.Now != 0 || group.Max != 0 || len(readMeters()) != 0 {
		t.Fatalf("unknown=%+v", group)
	}
	known.Set(true)
	val.Set(75)
	tt.Frame()

	meters = readMeters()
	if len(meters) != 1 || meters[0].Now != 75 || meters[0].Value != "75%" {
		t.Fatalf("restored meter=%+v", meters)
	}
}

func TestBindFocusRingConfiguresInitialFrameWhileInvalidAsyncPending(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ui.TakeTurn(t)
		release := make(chan struct{})
		var releaseOnce sync.Once
		closeRelease := func() { releaseOnce.Do(func() { close(release) }) }
		t.Cleanup(closeRelease)

		key := ui.NewSignal(1)
		var box ui.Element
		var tok *theme.Tokens

		tt := ui.NewTester(func() {
			tokens := theme.Adopt(ui.NewSignal(theme.AppearanceBlack))
			tok = tokens.Peek()
			invalidAsync := ui.NewAsync(key.Get, func(ctx context.Context, _ int) (bool, error) {
				select {
				case <-release:
					return true, nil
				case <-ctx.Done():
					return false, ctx.Err()
				}
			})
			ui.Box().Style(s.Size(s.Fill), s.Padding(20), s.Background(tok.Surface.Canvas)).Children(func() {
				box = ui.ButtonBase().Label("PendingFocus").Style(
					s.Size(100, 32),
					s.Background(tok.Surface.Base),
					s.BorderWidth(1),
					s.BorderColor(tok.Border.Control),
				)
				BindFocusRing(box, tokens, invalidAsync.Get)
			})
		}, 180, 100)
		defer func() {
			tt.Close()
			internaltest.AssertClean(t, tt)
		}()

		synctest.Wait()
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("PendingFocus") {
			t.Fatal("PendingFocus button did not receive keyboard focus")
		}

		r := box.Bounds()
		ringX := int(r.X + r.W/2)
		ringY := int(r.Y) - int(tok.Focus.Offset) - 1
		styleRGBA := func(c s.Color) color.RGBA {
			return color.RGBAModel.Convert(color.NRGBA{R: c.R, G: c.G, B: c.B, A: c.A}).(color.RGBA)
		}

		// While invalidAsync is still pending, Frame 1 must already paint the standard focus ring.
		if got, want := tt.Image().RGBAAt(ringX, ringY), styleRGBA(tok.Focus.Ring); got != want {
			t.Fatalf("pending-async focus ring pixel (%d,%d) = %v, want %v", ringX, ringY, got, want)
		}

		// Once invalidAsync resolves to true, the watcher updates the focus ring to InvalidRing.
		closeRelease()
		synctest.Wait()
		tt.Frame()
		if got, want := tt.Image().RGBAAt(ringX, ringY), styleRGBA(tok.Focus.InvalidRing); got != want {
			t.Fatalf("resolved-invalid focus ring pixel (%d,%d) = %v, want %v", ringX, ringY, got, want)
		}
	})
}

func TestObserveThemeOnPaintRetainsScopedTokens(t *testing.T) {
	ui.TakeTurn(t)
	tok := *theme.Resolve(theme.AppearanceLight, false)
	tok.Selection.Surface = tok.Action.Primary
	var painted s.Color
	var native *ui.Signal[*ui.Theme]
	tt := ui.NewTester(func() {
		theme.WithTokens(ui.NewSignal(&tok), func() {
			native = ui.NewSignal(ui.Untrack(ui.Current().Theme))
			ui.Themed(native).Children(func() {
				ObserveThemeOn(ui.Box().Style(s.Size(28)), func(_ *ui.Painter, _ ui.Rect, got *theme.Tokens) {
					painted = got.Selection.Surface
				})
			})
		})
	}, 100, 60)
	defer tt.Close()
	if painted != tok.Selection.Surface {
		t.Fatal("missing scoped palette before adjustment")
	}
	adjusted := *native.Peek()
	adjusted.DisableAutoDimming = !adjusted.DisableAutoDimming
	native.Set(&adjusted)
	tt.Frame()
	if painted != tok.Selection.Surface {
		t.Fatalf("scoped selection in paint = %v, want %v", painted, tok.Selection.Surface)
	}
}

func TestSupportingInkUsesHostThroughTransparentRow(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceLight, false)
	for _, row := range []s.Color{s.Transparent, tok.Text.Muted.Alpha(.5), tok.Text.Muted} {
		ink := SupportingInk(tok, row, tok.Text.Muted)
		if theme.ContrastRatio(ink, tok.Text.Muted) < theme.ContrastNormalText {
			t.Errorf("row %v ink %v", row, ink)
		}
	}
}

func TestChromePaintStaysInsideNarrowBounds(t *testing.T) {
	ui.TakeTurn(t)
	tok := theme.Resolve(theme.AppearanceLight, false)
	red := s.RGB(255, 0, 0)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Size(80)).Draw(func(p *ui.Painter, _ ui.Rect) {
			for i, rtl := range []bool{false, true} {
				y := float32(i * 40)
				PaintTreeGuides(p, ui.Rect{X: 30, Y: y, W: 20, H: 16}, 1000, 12, 4, rtl, red)
				PaintSelectionMark(p, ui.Rect{X: 30, Y: y + 16, W: 1, H: 24}, tok, rtl, SelectionMark{Color: red})
			}
		})
	}, 80, 80)
	defer tt.Close()
	img := tt.Image()
	for _, pt := range [][2]int{{58, 8}, {22, 48}, {32, 28}, {28, 68}} {
		if got := img.RGBAAt(pt[0], pt[1]); got.R == 255 && got.G == 0 {
			t.Errorf("outside %v = %v", pt, got)
		}
	}
}

func BenchmarkDeepTreeGuides(b *testing.B) {
	ui.TakeTurn(b)
	var el ui.Element
	tt := ui.NewTester(func() {
		el = ui.Box().Style(s.Size(240, 24)).Draw(func(p *ui.Painter, r ui.Rect) {
			PaintTreeGuides(p, r, 1000, 12, 15, false, s.RGB(200, 0, 0))
		})
	}, 240, 24)
	defer tt.Close()
	for b.Loop() {
		el.Repaint()
		tt.Frame()
	}
}

func TestRepaintTargetsAreCapturedAtMount(t *testing.T) {
	ui.TakeTurn(t)
	tick := ui.NewSignal(0)
	var draws [3]int
	tt := ui.NewTester(func() {
		var boxes [3]ui.Element
		ui.Column().Children(func() {
			for i := range boxes {
				boxes[i] = ui.Box().Style(s.Size(20)).Draw(func(_ *ui.Painter, _ ui.Rect) { draws[i]++ })
			}
		})
		targets := []ui.Element{boxes[0]}
		Bind(tick.Get, targets...)
		targets[0] = boxes[1]
		RepaintOn(func() any { return tick.Get() }, targets...)
		targets[0] = boxes[2]
	}, 120, 120)
	defer tt.Close()
	before := draws
	tick.Set(1)
	tt.Frame()
	if draws[0] == before[0] || draws[1] == before[1] {
		t.Errorf("draws before=%v after=%v", before, draws)
	}
}

func BenchmarkBindBatch(b *testing.B) {
	ui.TakeTurn(b)
	show := ui.NewSignal(false)
	source := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		box := ui.Box().Style(s.Size(20))
		ui.Show(show, func() {
			for range 1000 {
				Bind(source.Get, box)
			}
		})
	}, 100, 100)
	defer tt.Close()
	for b.Loop() {
		show.Set(true)
		ui.Flush()
		show.Set(false)
		ui.Flush()
	}
}

func TestEffectiveDisabledPublishesHostRemoval(t *testing.T) {
	ui.TakeTurn(t)
	var host, sibling ui.Element
	var disabled ui.Reader[bool]
	var last bool
	clicks := 0
	tt := ui.NewTester(func() {
		host = ui.Box().Style(s.Size(24))
		disabled = EffectiveDisabled(host)
		ui.Watch(disabled.Get, func(v, _ bool) { last = v })
		sibling = ui.Button("Sibling").Disabled(disabled.Get).OnClick(func() { clicks++ })
	}, 160, 100)
	defer tt.Close()
	tt.Frame()
	tt.ClickAt(sibling.Bounds().Center())
	if clicks != 1 || last {
		t.Fatal("sibling initially disabled")
	}
	host.Remove()
	tt.Frame()
	tt.Frame()
	tt.ClickAt(sibling.Bounds().Center())
	if !disabled.Peek() || !last || clicks != 1 {
		t.Fatalf("removed host: sampled=%v watched=%v clicks=%d", disabled.Peek(), last, clicks)
	}
}

func TestDenseTreeGuidesAvoidOverpainting(t *testing.T) {
	ui.TakeTurn(t)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Size(s.Fill), s.Background(s.RGB(0, 0, 0))).Draw(func(p *ui.Painter, r ui.Rect) {
			PaintTreeGuides(p, r, 4096, 1e-8, 4.5, false, s.RGBA(255, 0, 0, .25))
		})
	}, 32, 32)
	defer tt.Close()
	if got := tt.Image().RGBAAt(4, 10).R; got > 75 || got < 55 {
		t.Fatalf("coincident guides painted red=%d, want one stroke", got)
	}
}

func TestScrollEdgeMaskNonFiniteAndClamping(t *testing.T) {
	ui.TakeTurn(t)
	tok := theme.Resolve(theme.AppearanceDark, false)
	var scrollEl ui.Element
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Size(s.Fill), s.Background(s.RGB(0, 0, 0))).Children(func() {
			scrollEl = ui.Box().Style(s.Size(60, 20), s.Background(s.RGB(240, 60, 40)))
		})
	}, 60, 20)
	defer tt.Close()
	tt.Frame()

	r := scrollEl.Bounds()
	leftX, midX, rightX, midY := int(r.X), int(r.X+r.W/2), int(r.X+r.W-1), int(r.Y+r.H/2)
	unmaskedImg := tt.Image()
	solidMid := unmaskedImg.RGBAAt(midX, midY)
	nan32 := float32(math.NaN())
	posInf32 := float32(math.Inf(1))
	negInf32 := float32(math.Inf(-1))

	for _, tc := range []struct {
		name              string
		start, end, angle float32
	}{
		{"nan start", nan32, 0.85, 90},
		{"inf start", posInf32, 0.85, 90},
		{"nan end", 0.15, nan32, 90},
		{"neg inf end", 0.15, negInf32, 90},
		{"nan angle", 0.15, 0.85, nan32},
		{"inf angle", 0.15, 0.85, posInf32},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ScrollEdgeMask(scrollEl, tok.Text.Primary, 10, 100, 0.15, 0.85, 90)
			tt.Frame()
			img := tt.Image()
			if img.RGBAAt(leftX, midY) == solidMid || img.RGBAAt(rightX, midY) == solidMid {
				t.Fatalf("baseline mask did not fade both edges")
			}

			ScrollEdgeMask(scrollEl, tok.Text.Primary, 10, 100, tc.start, tc.end, tc.angle)
			tt.Frame()
			cleared := tt.Image()
			left, mid, right := cleared.RGBAAt(leftX, midY), cleared.RGBAAt(midX, midY), cleared.RGBAAt(rightX, midY)
			if left != solidMid || mid != solidMid || right != solidMid {
				t.Fatalf("non-finite params did not clear mask: left=%v mid=%v right=%v want=%v", left, mid, right, solidMid)
			}
		})
	}

	// Out-of-range finite start/end clamp to [0, 1].
	ScrollEdgeMask(scrollEl, tok.Text.Primary, 10, 100, 0, 1, 90)
	tt.Frame()
	wantPix := append([]byte(nil), tt.Image().Pix...)
	ScrollEdgeMask(scrollEl, tok.Text.Primary, 10, 100, -0.5, 1.5, 90)
	tt.Frame()
	gotPix := tt.Image().Pix
	if len(gotPix) != len(wantPix) {
		t.Fatalf("pixel length mismatch")
	}
	for i := range wantPix {
		if gotPix[i] != wantPix[i] {
			t.Fatalf("clamped out-of-range mask differed from [0, 1] mask at byte %d", i)
		}
	}
}

func TestScrollEdgeMaskConcurrentWindows(t *testing.T) {
	ui.TakeTurn(t)
	var el1, el2 ui.Element
	tt1 := ui.NewTester(func() { el1 = ui.Box().Style(s.Size(40, 20)) }, 40, 20)
	defer tt1.Close()
	tt2 := ui.NewTester(func() { el2 = ui.Box().Style(s.Size(40, 20)) }, 40, 20)
	defer tt2.Close()

	ink1 := s.RGB(240, 240, 240)
	ink2 := s.RGB(20, 20, 20)
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for i := range 200 {
			ScrollEdgeMask(el1, ink1, 10, 100, 0.15, 0.85, float32(90+i%3))
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for i := range 200 {
			ScrollEdgeMask(el2, ink2, 10, 100, 0.20, 0.80, float32(180+i%3))
		}
	}()
	close(start)
	wg.Wait()
}

func TestPaintSelectionMarkAndChevronNonFiniteAndNilPainter(t *testing.T) {
	ui.TakeTurn(t)
	tok := theme.Resolve(theme.AppearanceDark, false)
	red := s.RGB(255, 0, 0)
	nan32 := float32(math.NaN())
	posInf32 := float32(math.Inf(1))
	negInf32 := float32(math.Inf(-1))

	// Nil painter must return cleanly without panicking.
	PaintSelectionMark(nil, ui.Rect{W: 40, H: 24}, tok, false, SelectionMark{Color: red})
	PaintDisclosureChevron(nil, ui.Rect{W: 24, H: 24}, 0.5, false, red)

	// Non-finite bounds must paint zero pixels.
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Size(s.Fill), s.Background(s.RGB(0, 0, 0))).Draw(func(p *ui.Painter, _ ui.Rect) {
			for _, bad := range []ui.Rect{
				{X: 0, Y: 0, W: posInf32, H: 24},
				{X: nan32, Y: 0, W: 40, H: 24},
				{X: 0, Y: negInf32, W: 40, H: 24},
				{X: 0, Y: 0, W: 40, H: posInf32},
				{X: math.MaxFloat32, Y: 0, W: math.MaxFloat32, H: 24},
			} {
				PaintSelectionMark(p, bad, tok, false, SelectionMark{Color: red})
				PaintSelectionMark(p, bad, tok, false, SelectionMark{Width: nan32, Color: red})
				PaintDisclosureChevron(p, bad, 0.5, false, red)
			}
		})
	}, 48, 32)
	defer tt.Close()
	pix := tt.Image().Pix
	for i := 0; i < len(pix); i += 4 {
		if pix[i] != 0 || pix[i+1] != 0 || pix[i+2] != 0 {
			t.Fatalf("non-finite bounds painted non-black pixel at %d: (%d,%d,%d,%d)", i/4, pix[i], pix[i+1], pix[i+2], pix[i+3])
		}
	}

	// Non-finite SelectionMark fields fall back to standard defaults on valid bounds.
	render := func(cfg SelectionMark) []byte {
		var out []byte
		rt := ui.NewTester(func() {
			ui.Box().Style(s.Size(s.Fill), s.Background(s.RGB(0, 0, 0))).Draw(func(p *ui.Painter, r ui.Rect) {
				PaintSelectionMark(p, r, tok, false, cfg)
			})
		}, 40, 24)
		out = append([]byte(nil), rt.Image().Pix...)
		rt.Close()
		return out
	}
	want := render(SelectionMark{Color: red})
	got := render(SelectionMark{InsetX: nan32, InsetY: posInf32, Width: nan32, Radius: negInf32, Color: red})
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("non-finite SelectionMark config did not match default fallback at byte %d", i)
		}
	}
}

func TestMeterSemanticsNonFiniteAndDegenerateRange(t *testing.T) {
	ui.TakeTurn(t)
	reading := ui.NewSignal(MeterReading{
		Known: true, Min: 0, Max: 100, Value: 42, Label: "Quota", Text: "42%",
	})
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Size(120, 24)).Children(func() {
			MeterSemantics(reading.Get)
		})
	}, 120, 40)
	defer tt.Close()
	tt.Frame()

	findMeters := func() []ui.AccessInfo {
		var out []ui.AccessInfo
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleMeter {
				out = append(out, a)
			}
		}
		return out
	}
	if m := findMeters(); len(m) != 1 || m[0].Now != 42 || m[0].Max != 100 {
		t.Fatalf("initial meter = %+v", m)
	}

	for _, tc := range []struct {
		name string
		r    MeterReading
	}{
		{"nan value", MeterReading{Known: true, Min: 0, Max: 100, Value: math.NaN(), Label: "Quota", Text: "n/a"}},
		{"inf max", MeterReading{Known: true, Min: 0, Max: math.Inf(1), Value: 10, Label: "Quota", Text: "n/a"}},
		{"neg inf min", MeterReading{Known: true, Min: math.Inf(-1), Max: 100, Value: 10, Label: "Quota", Text: "n/a"}},
		{"inverted range", MeterReading{Known: true, Min: 50, Max: 10, Value: 25, Label: "Quota", Text: "n/a"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reading.Set(tc.r)
			tt.Frame()
			if m := findMeters(); len(m) != 0 {
				t.Fatalf("invalid reading stayed RoleMeter: %+v", m)
			}
			grp, ok := tt.AccessNamed("Quota")
			if !ok || grp.Role != ui.RoleGroup || math.IsNaN(grp.Now) || math.IsNaN(grp.Max) || math.IsNaN(grp.Min) || grp.Now != 0 || grp.Max != 0 {
				t.Fatalf("degraded node = %+v (ok=%t)", grp, ok)
			}
		})
	}

	// Zero-span finite range (Min == Max) and recovery back to normal range remain RoleMeter.
	reading.Set(MeterReading{Known: true, Min: 0, Max: 0, Value: 0, Label: "Quota", Text: "0"})
	tt.Frame()
	if m := findMeters(); len(m) != 1 || m[0].Min != 0 || m[0].Max != 0 || m[0].Now != 0 {
		t.Fatalf("zero-span finite meter = %+v", m)
	}
	reading.Set(MeterReading{Known: true, Min: 0, Max: 100, Value: 65, Label: "Quota", Text: "65%"})
	tt.Frame()
	if m := findMeters(); len(m) != 1 || m[0].Now != 65 || m[0].Max != 100 {
		t.Fatalf("recovered meter = %+v", m)
	}
}
