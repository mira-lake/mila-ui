package choiceface

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"runtime"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func assertPurePaintFrames(t *testing.T, before, after ui.Stats, label string) {
	t.Helper()
	if got := after.Made - before.Made; got != 0 {
		t.Errorf("%s: Made = %d, want 0", label, got)
	}
	if got := after.Measured - before.Measured; got != 0 {
		t.Errorf("%s: Measured = %d, want 0", label, got)
	}
}

func TestCheckboxBoxPressSwellAndReleaseSettle(t *testing.T) {
	ui.TakeTurn(t)
	mode := ui.NewSignal(theme.AppearanceLight)
	state := ui.NewSignal(ui.CheckOff)
	pressed := ui.NewSignal(false)
	var swellVal *ui.Animated

	tt := ui.NewTester(func() {
		tokReader := theme.Adopt(mode)
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(func() s.Color { return tokReader.Get().Surface.Canvas }),
		).Children(func() {
			owner := ui.Row().Key("host").Style(s.Width(28), s.Height(36), s.Align(s.Center), s.Justify(s.Center))
			owner.Children(func() {
				tok := tokReader.Peek()
				CheckboxBox(owner, CheckboxBoxOptions{
					Size:               18,
					Radius:             tok.Radius.Small,
					StateReader:        state,
					PressedReader:      pressed,
					UncheckedFill:      tok.Surface.Inset,
					UncheckedBorder:    tok.Border.Control,
					HoverBorder:        tok.Border.Strong,
					CheckedFill:        tok.Action.Primary,
					MarkInk:            tok.Action.OnPrimary,
					PressGlow:          tok.Action.Primary,
					UncheckedPressGlow: tok.Border.Strong,
				})
				swellVal = PressSwell(owner, PressSwellOptions{
					PressedReader: pressed,
					TokenReader:   ui.NewMemo(func() uint8 { return uint8(state.Get()) }),
				})
			})
		})
	}, 80, 80)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	tt.Frame()
	restImg := bytes.Clone(tt.Image().Pix)
	if swellVal.Peek() != 0 || tt.Animating() || tt.FrameRequested() {
		t.Fatalf("initial mount should rest cleanly: swell=%v anim=%v frameReq=%v",
			swellVal.Peek(), tt.Animating(), tt.FrameRequested())
	}

	// Press should swell outward visibly beyond rest with zero layout churn.
	beforePress := tt.Stats()
	pressed.Set(true)
	tt.Frame()
	tt.Advance(90 * time.Millisecond)
	afterPress := tt.Stats()
	assertPurePaintFrames(t, beforePress, afterPress, "checkbox press swell")
	if swellVal.Peek() <= 0.6 {
		t.Fatalf("pressed swell at 90ms = %v, want > 0.6", swellVal.Peek())
	}
	pressedImg := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(restImg, pressedImg) {
		t.Fatal("pressed swell produced no visible pixel expansion")
	}

	// Release should return smoothly to rest with zero idle frames.
	beforeRelease := tt.Stats()
	pressed.Set(false)
	tt.Frame()
	tt.Advance(700 * time.Millisecond)
	afterRelease := tt.Stats()
	assertPurePaintFrames(t, beforeRelease, afterRelease, "checkbox release settle")
	if swellVal.Peek() != 0 || tt.Animating() || tt.FrameRequested() {
		t.Fatalf("swell after release settle = %v (anim=%v frameReq=%v), want 0 and idle",
			swellVal.Peek(), tt.Animating(), tt.FrameRequested())
	}
	if !bytes.Equal(restImg, tt.Image().Pix) {
		t.Fatal("settled box pixels differ from initial rest state")
	}
}

func TestCheckboxBoxQuickStateChangeTriggersPopAndReversibleStroke(t *testing.T) {
	ui.TakeTurn(t)
	mode := ui.NewSignal(theme.AppearanceDark)
	state := ui.NewSignal(ui.CheckOff)
	var swellVal *ui.Animated
	var maxSwell float32

	tt := ui.NewTester(func() {
		tokReader := theme.Adopt(mode)
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(func() s.Color { return tokReader.Get().Surface.Canvas }),
		).Children(func() {
			owner := ui.Row().Key("host").Style(s.Width(28), s.Height(36), s.Align(s.Center), s.Justify(s.Center))
			owner.Children(func() {
				tok := tokReader.Peek()
				CheckboxBox(owner, CheckboxBoxOptions{
					Size:            18,
					Radius:          tok.Radius.Small,
					StateReader:     state,
					UncheckedFill:   tok.Surface.Inset,
					UncheckedBorder: tok.Border.Control,
					CheckedFill:     tok.Action.Primary,
					MarkInk:         tok.Action.OnPrimary,
				})
				swellVal = PressSwell(owner, PressSwellOptions{
					TokenReader: ui.NewMemo(func() uint8 { return uint8(state.Get()) }),
				})
				ui.Watch(swellVal.Get, func(v, _ float32) {
					if v > maxSwell {
						maxSwell = v
					}
				})
			})
		})
	}, 80, 80)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	offImg := bytes.Clone(tt.Image().Pix)

	// Toggle Off -> On without pointer hold (simulates keyboard Space / fast click).
	beforeToggle := tt.Stats()
	state.Set(ui.CheckOn)
	tt.Frame()
	tt.Advance(70 * time.Millisecond)
	midInImg := bytes.Clone(tt.Image().Pix)
	if maxSwell <= 0.45 {
		t.Fatalf("quick state change pop maxSwell = %v, want > 0.45", maxSwell)
	}
	tt.Advance(700 * time.Millisecond)
	afterToggle := tt.Stats()
	assertPurePaintFrames(t, beforeToggle, afterToggle, "checkbox Off->On")
	onImg := bytes.Clone(tt.Image().Pix)
	if swellVal.Peek() != 0 || tt.Animating() || tt.FrameRequested() {
		t.Fatalf("swell after pop settle = %v (anim=%v), want 0 and settled", swellVal.Peek(), tt.Animating())
	}
	if bytes.Equal(midInImg, offImg) || bytes.Equal(midInImg, onImg) {
		t.Fatal("mid check-in frame should show intermediate stroke/fill motion")
	}

	// Toggle On -> Mixed should paint the mixed minus bar cleanly.
	state.Set(ui.CheckMixed)
	tt.Advance(700 * time.Millisecond)
	mixedImg := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(mixedImg, onImg) || bytes.Equal(mixedImg, offImg) {
		t.Fatal("mixed state should render distinct bar from checked and unchecked")
	}

	// Toggle Mixed -> Off should retract smoothly through an intermediate frame.
	beforeOff := tt.Stats()
	state.Set(ui.CheckOff)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	midOutImg := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(midOutImg, mixedImg) || bytes.Equal(midOutImg, offImg) {
		t.Fatal("mid check-out frame should show retracting bar/fill motion")
	}
	tt.Advance(700 * time.Millisecond)
	assertPurePaintFrames(t, beforeOff, tt.Stats(), "checkbox Mixed->Off")
	if !bytes.Equal(tt.Image().Pix, offImg) {
		t.Fatal("settled unchecked pixels did not match initial off state")
	}
}

func TestCheckboxBoxReduceMotionSnap(t *testing.T) {
	ui.TakeTurn(t)
	mode := ui.NewSignal(theme.AppearanceBlack)
	state := ui.NewSignal(ui.CheckOff)
	pressed := ui.NewSignal(false)
	var tok *theme.Tokens

	tt := ui.NewTester(func() {
		tokReader := theme.Adopt(mode)
		tok = tokReader.Peek()
		motion.Adopt(motion.Policy{ReduceMotion: true})
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(func() s.Color { return tokReader.Get().Surface.Canvas }),
		).Children(func() {
			owner := ui.Row().Key("host").Style(s.Width(28), s.Height(36), s.Align(s.Center), s.Justify(s.Center))
			owner.Children(func() {
				CheckboxBox(owner, CheckboxBoxOptions{
					Size:            18,
					Radius:          tok.Radius.Small,
					StateReader:     state,
					PressedReader:   pressed,
					UncheckedFill:   tok.Surface.Inset,
					UncheckedBorder: tok.Border.Control,
					CheckedFill:     tok.Text.Primary,
					MarkInk:         tok.Surface.Canvas,
				})
			})
		})
	}, 80, 80)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	pressed.Set(true)
	state.Set(ui.CheckOn)
	tt.Frame()

	if tt.Animating() || tt.FrameRequested() {
		t.Fatalf("reduced-motion toggle should settle immediately: anim=%v frameReq=%v", tt.Animating(), tt.FrameRequested())
	}

	// Under ReduceMotion, box snaps immediately to settled size and fill without expansion.
	img := tt.Image()
	wantWhite := color.RGBA{R: tok.Text.Primary.R, G: tok.Text.Primary.G, B: tok.Text.Primary.B, A: 255}
	wantBlack := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
	// Box is centered at (40,40), spanning [31..49, 31..49].
	if got := img.RGBAAt(34, 34); got != wantWhite {
		t.Fatalf("reduced-motion checked fill pixel = %v, want %v", got, wantWhite)
	}
	// One DIP outside the resting 18x18 box must remain pure canvas black (no press swell / glow).
	if got := img.RGBAAt(29, 40); got != wantBlack {
		t.Fatalf("reduced-motion outside pixel = %v, want pure black %v", got, wantBlack)
	}
}

func TestCheckboxBoxOLEDWithoutReduceMotion(t *testing.T) {
	ui.TakeTurn(t)
	mode := ui.NewSignal(theme.AppearanceBlack)
	state := ui.NewSignal(ui.CheckOn)
	pressed := ui.NewSignal(false)
	var tok *theme.Tokens

	tt := ui.NewTester(func() {
		tokReader := theme.Adopt(mode)
		tok = tokReader.Peek()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(func() s.Color { return tokReader.Get().Surface.Canvas }),
		).Children(func() {
			owner := ui.Row().Key("host").Style(s.Width(28), s.Height(36), s.Align(s.Center), s.Justify(s.Center))
			owner.Children(func() {
				// OLED omits PressGlow/UncheckedPressGlow (transparent) while retaining spring swell.
				CheckboxBox(owner, CheckboxBoxOptions{
					Size:            18,
					Radius:          tok.Radius.Small,
					StateReader:     state,
					PressedReader:   pressed,
					UncheckedFill:   tok.Surface.Inset,
					UncheckedBorder: tok.Border.Control,
					CheckedFill:     tok.Text.Primary,
					MarkInk:         tok.Surface.Canvas,
				})
			})
		})
	}, 80, 80)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	resting := bytes.Clone(tt.Image().Pix)
	before := tt.Stats()
	pressed.Set(true)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("OLED without ReduceMotion should still animate press swell")
	}
	tt.Advance(140 * time.Millisecond)
	swelled := tt.Image()
	if bytes.Equal(swelled.Pix, resting) {
		t.Fatal("OLED press swell produced no visible expansion")
	}
	// Outer glow halo beyond the swelled 18px box must remain pure OLED black (#000000).
	wantBlack := color.RGBA{R: 0, G: 0, B: 0, A: 255}
	if got := swelled.RGBAAt(27, 40); got != wantBlack {
		t.Fatalf("OLED perimeter outside swell = %v, want pure black %v", got, wantBlack)
	}
	pressed.Set(false)
	tt.Advance(700 * time.Millisecond)
	assertPurePaintFrames(t, before, tt.Stats(), "OLED checkbox press/release")
	if tt.Animating() || tt.FrameRequested() {
		t.Fatalf("OLED swell did not settle: anim=%v frameReq=%v", tt.Animating(), tt.FrameRequested())
	}
	if !bytes.Equal(tt.Image().Pix, resting) {
		t.Fatal("OLED checkbox did not return to exact resting pixels after release")
	}
}

func TestCheckboxBoxLiveThemeAncestorDisabledAndNilReaders(t *testing.T) {
	ui.TakeTurn(t)
	mode := ui.NewSignal(theme.AppearanceLight)
	state := ui.NewSignal(ui.CheckOn)
	ancestorDisabled := ui.NewSignal(false)
	var nilBool *ui.Signal[bool]
	var nilState *ui.Signal[ui.CheckState]
	var seenDisabled []bool

	tt := ui.NewTester(func() {
		tokReader := theme.Adopt(mode)
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(func() s.Color { return tokReader.Get().Surface.Canvas }),
		).Disabled(ancestorDisabled).Children(func() {
			// Verify typed-nil readers never panic and static ReduceMotion:true stays clean.
			CheckboxBox(ui.Element{}, CheckboxBoxOptions{
				Size:               18,
				Radius:             4,
				StateReader:        nilState,
				PressedReader:      nilBool,
				HoveredReader:      nilBool,
				DisabledReader:     nilBool,
				InvalidReader:      nilBool,
				ReduceMotion:       true,
				ReduceMotionReader: nilBool,
				UncheckedFill:      s.Palette.Surface,
				CheckedFill:        s.Palette.Accent,
				UncheckedBorder:    s.Palette.Border,
				MarkInk:            s.Palette.AccentText,
			})
			owner := ui.Row().Key("live").Style(s.Width(28), s.Height(28), s.Align(s.Center), s.Justify(s.Center))
			owner.Children(func() {
				CheckboxBox(owner, CheckboxBoxOptions{
					Size:        18,
					StateReader: state,
					RadiusFunc:  func() float32 { return tokReader.Get().Radius.Small },
					Colors: func(disabled bool) CheckboxColors {
						tok := tokReader.Get()
						seenDisabled = append(seenDisabled, disabled)
						if disabled {
							return CheckboxColors{
								UncheckedFill:   tok.Disabled.Surface,
								UncheckedBorder: tok.Disabled.Border,
								CheckedFill:     tok.Disabled.Surface,
								CheckedBorder:   tok.Disabled.Border,
								MarkInk:         tok.Disabled.Icon,
							}
						}
						return CheckboxColors{
							UncheckedFill:   tok.Surface.Inset,
							UncheckedBorder: tok.Border.Control,
							CheckedFill:     tok.Action.Primary,
							MarkInk:         tok.Action.OnPrimary,
						}
					},
				})
			})
		})
	}, 100, 100)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	lightImg := bytes.Clone(tt.Image().Pix)
	mode.Set(theme.AppearanceBlack)
	tt.Frame()
	oledImg := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(lightImg, oledImg) {
		t.Fatal("live theme switch Light -> Black did not repaint CheckboxBox")
	}

	// Start animation, then disable an ancestor container mid-flight: must snap and report disabled.
	state.Set(ui.CheckOff)
	tt.Frame()
	ancestorDisabled.Set(true)
	tt.Frame()
	tt.Frame()
	if tt.Animating() || tt.FrameRequested() {
		t.Fatalf("ancestor disable left animation running: anim=%v frameReq=%v", tt.Animating(), tt.FrameRequested())
	}
	painted := tt.Stats().Painted
	tt.Advance(time.Second)
	if tt.Stats().Painted != painted || tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("disabled checkbox kept scheduling work")
	}
	if len(seenDisabled) == 0 || !seenDisabled[len(seenDisabled)-1] {
		t.Fatalf("Colors callback did not receive ancestor disabled=true: %v", seenDisabled)
	}

	// WindowHidden snaps an active transition with zero idle frames.
	ancestorDisabled.Set(false)
	tt.Frame()
	tt.Frame()
	state.Set(ui.CheckOn)
	tt.Frame()
	tt.SetWindowHidden(true)
	tt.Frame()
	if tt.Animating() || tt.FrameRequested() {
		t.Fatalf("WindowHidden left animation pending: anim=%v frameReq=%v", tt.Animating(), tt.FrameRequested())
	}
}

func TestSwitchTrackTravelDragRTLAndZeroLayout(t *testing.T) {
	ui.TakeTurn(t)
	mode := ui.NewSignal(theme.AppearanceLight)
	on := ui.NewSignal(false)
	pressed := ui.NewSignal(false)
	dragging := ui.NewSignal(false)
	dragPos := ui.NewSignal(float32(0))
	busy := ui.NewSignal(false)
	reduce := ui.NewSignal(false)
	mounted := ui.NewSignal(true)
	var trackEl ui.Element

	tt := ui.NewTester(func() {
		tokReader := theme.Adopt(mode)
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(func() s.Color { return tokReader.Get().Surface.Canvas }),
		).Children(func() {
			ui.Show(mounted, func() {
				owner := ui.Row().Key("sw-host").Style(s.Align(s.Center), s.Justify(s.Center))
				owner.Children(func() {
					trackEl = SwitchTrack(owner, SwitchTrackOptions{
						Width:              44,
						Height:             24,
						ThumbSize:          18,
						OnReader:           on,
						PressedReader:      pressed,
						DraggingReader:     dragging,
						DragPosReader:      dragPos,
						BusyReader:         busy,
						ReduceMotionReader: reduce,
						Colors: func(pos float32, disabled bool) SwitchColors {
							tok := tokReader.Get()
							if disabled {
								return SwitchColors{
									Track:           tok.Disabled.Surface,
									Thumb:           tok.Disabled.Icon,
									Edge:            tok.Disabled.Border,
									ContentInk:      tok.Disabled.Text,
									ThumbContentInk: tok.Disabled.Surface,
								}
							}
							return SwitchColors{
								Track:           tok.Surface.Inset.Mix(tok.Action.Primary, pos),
								Thumb:           tok.Action.OnPrimary,
								Edge:            tok.Border.Control.Alpha(1 - pos),
								ContentInk:      tok.Text.Secondary,
								ThumbContentInk: tok.Action.Primary,
								ThumbRim:        tok.Border.Control,
								ThumbShadow:     tok.Shadow.Subtle,
								PressGlow:       tok.Action.Primary,
							}
						},
						TrackContent: func(ink ui.Reader[s.Color]) {
							ui.Box().Style(s.Width(4), s.Height(4), s.Background(ink.Get))
						},
						ThumbContent: func(ink ui.Reader[s.Color]) {
							ui.Box().Style(s.Width(6), s.Height(6), s.Background(ink.Get))
						},
					})
				})
			})
		})
	}, 100, 80)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	tt.Frame()
	offImg := bytes.Clone(tt.Image().Pix)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatalf("resting switch should be idle: anim=%v frameReq=%v", tt.Animating(), tt.FrameRequested())
	}

	// Toggle Off -> On: must animate purely in paint pass (Made == 0, Measured == 0).
	beforeToggle := tt.Stats()
	on.Set(true)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	midImg := bytes.Clone(tt.Image().Pix)
	tt.Advance(700 * time.Millisecond)
	afterToggle := tt.Stats()
	assertPurePaintFrames(t, beforeToggle, afterToggle, "switch Off->On")
	onImg := bytes.Clone(tt.Image().Pix)

	if bytes.Equal(offImg, onImg) {
		t.Fatal("switch Off->On produced identical pixels")
	}
	if bytes.Equal(midImg, offImg) || bytes.Equal(midImg, onImg) {
		t.Fatal("switch mid-travel frame should differ from both rest endpoints")
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Fatalf("switch did not settle idle: anim=%v frameReq=%v", tt.Animating(), tt.FrameRequested())
	}

	// Non-finite DragPos must clamp safely without panicking.
	dragging.Set(true)
	dragPos.Set(float32(math.NaN()))
	tt.Frame()
	dragPos.Set(float32(math.Inf(1)))
	tt.Frame()

	// Under ReduceMotion, live dragging still jumps thumb immediately to DragPos.
	reduce.Set(true)
	dragPos.Set(0.5)
	tt.Frame()
	dragMidImg := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(dragMidImg, onImg) || bytes.Equal(dragMidImg, offImg) {
		t.Fatal("reduced-motion drag at 0.5 did not move thumb to midpoint")
	}
	dragging.Set(false)
	tt.Frame()
	if !bytes.Equal(tt.Image().Pix, onImg) {
		t.Fatal("releasing reduced-motion drag did not return thumb to settled On state")
	}

	// RTL window toggle flips the thumb to the mirrored side.
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	rtlImg := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(rtlImg, onImg) {
		t.Fatal("RTL window switch did not mirror thumb position")
	}
	tt.SetDirection(ui.LeftToRight)
	tt.Frame()

	// Busy state with owner disabled still paints active colors (not disabled).
	busy.Set(true)
	tt.Frame()
	if !trackEl.Valid() {
		t.Fatal("track element unexpectedly invalid")
	}

	// Unmounting mid-animation stops all frame loops cleanly.
	reduce.Set(false)
	busy.Set(false)
	on.Set(false)
	tt.Frame()
	mounted.Set(false)
	tt.Frame()
	if tt.Animating() || tt.FrameRequested() {
		t.Fatalf("unmounting switch mid-animation left frames active: anim=%v frameReq=%v", tt.Animating(), tt.FrameRequested())
	}
}

func TestSwitchTrackDirectionFixedSubtreeVsInherited(t *testing.T) {
	ui.TakeTurn(t)
	on := ui.NewSignal(true)
	var fixedBox, inheritedBox ui.Element

	buildSwitch := func(host ui.Element) {
		SwitchTrack(host, SwitchTrackOptions{
			Width:        44,
			Height:       24,
			ThumbSize:    18,
			OnReader:     on,
			ReduceMotion: true,
			Colors: func(pos float32, _ bool) SwitchColors {
				return SwitchColors{
					Track: s.RGB(20, 20, 20),
					Thumb: s.RGB(240, 240, 240),
				}
			},
		})
	}

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8), s.Gap(12), s.Background(s.RGB(0, 0, 0))).Children(func() {
			fixedBox = ui.Row().Direction(ui.LeftToRight).Style(s.Width(44), s.Height(24))
			fixedBox.Children(func() { buildSwitch(fixedBox) })
			inheritedBox = ui.Row().Style(s.Width(44), s.Height(24))
			inheritedBox.Children(func() { buildSwitch(inheritedBox) })
		})
	}, 80, 80)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	bright := color.RGBA{R: 240, G: 240, B: 240, A: 255}
	sample := func(r ui.Rect, right bool) color.RGBA {
		x := int(r.X + 12)
		if right {
			x = int(r.X + r.W - 12)
		}
		return tt.Image().RGBAAt(x, int(r.Y+r.H/2))
	}

	if sample(fixedBox.Bounds(), true) != bright || sample(inheritedBox.Bounds(), true) != bright {
		t.Fatal("initial LTR switches should place On thumb on the right")
	}

	tt.SetDirection(ui.RightToLeft)
	tt.Frame()

	// Fixed LTR subtree stays on the right; inherited subtree flips to the left.
	if sample(fixedBox.Bounds(), true) != bright {
		t.Fatal("fixed LTR subtree flipped under window RTL")
	}
	if sample(inheritedBox.Bounds(), false) != bright {
		t.Fatal("inherited subtree did not flip On thumb to the left under window RTL")
	}
}

func TestSwitchTrackBusyIgnoresOwnerDisabledAndPressSwellWindowInactiveSnaps(t *testing.T) {
	ui.TakeTurn(t)
	busy := ui.NewSignal(true)
	ownerDis := ui.NewSignal(true)
	pressed := ui.NewSignal(false)
	var seenDis bool
	var swell *ui.Animated

	tt := ui.NewTester(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
			swOwner := ui.Row().Disabled(ownerDis)
			swOwner.Children(func() {
				SwitchTrack(swOwner, SwitchTrackOptions{
					Width:      44,
					Height:     24,
					ThumbSize:  18,
					On:         true,
					BusyReader: busy,
					Colors: func(_ float32, disabled bool) SwitchColors {
						seenDis = disabled
						return SwitchColors{
							Track: s.RGB(30, 120, 220),
							Thumb: s.RGB(255, 255, 255),
						}
					},
				})
			})
			swellOwner := ui.Box().Style(s.Width(24), s.Height(24))
			swell = PressSwell(swellOwner, PressSwellOptions{PressedReader: pressed})
		})
	}, 120, 60)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	tt.Frame()
	if seenDis {
		t.Fatal("busy switch with disabled owner should not paint disabled colors")
	}
	busy.Set(false)
	tt.Frame()
	tt.Frame()
	if !seenDis {
		t.Fatal("clearing busy on a disabled owner did not switch to disabled colors")
	}

	// WindowActive(false) mid-swell snaps immediately with zero idle frames.
	pressed.Set(true)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if swell.Peek() <= 0 {
		t.Fatalf("expected active swell before window deactivation, got %v", swell.Peek())
	}
	tt.SetWindowActive(false)
	tt.Frame()
	if swell.Peek() != 0 || tt.Animating() || tt.FrameRequested() {
		t.Fatalf("inactive window did not snap swell: swell=%v anim=%v frameReq=%v",
			swell.Peek(), tt.Animating(), tt.FrameRequested())
	}
}

func TestCardStyleUnselectedHoverAndPressAcrossModes(t *testing.T) {
	rgbaOf := func(c s.Color) color.RGBA {
		return color.RGBA{R: c.R, G: c.G, B: c.B, A: 255}
	}
	for _, radio := range []bool{true, false} {
		kind := "checkbox"
		if radio {
			kind = "radio"
		}
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			t.Run(kind+"/"+string(mode), func(t *testing.T) {
				ui.TakeTurn(t)
				modeSig := ui.NewSignal(mode)
				var cardEl ui.Element
				var tok *theme.Tokens

				tt := ui.NewTester(func() {
					toks := theme.Adopt(modeSig)
					tok = toks.Peek()
					g := CardGroup{Radio: radio}
					ui.Box().Style(
						s.Width(s.Fill),
						s.Height(s.Fill),
						s.Padding(12),
						s.Background(func() s.Color { return toks.Get().Surface.Canvas }),
					).Children(func() {
						cardEl = ui.ButtonBase().Style(
							s.Width(120),
							s.Height(48),
							s.BorderWidth(theme.BorderWidthBase),
							s.Dynamic(func() s.Attr { return g.cardStyle(toks.Get(), 0) }),
						)
					})
				}, 160, 80)
				t.Cleanup(func() {
					internaltest.AssertClean(t, tt)
					tt.Close()
				})

				b := cardEl.Bounds()
				center := b.Center()

				hover, press := tok.Surface.Subtle, tok.Surface.Base
				if mode == theme.AppearanceBlack {
					hover, press = tok.Surface.Hover, tok.Surface.Pressed
				}
				tt.MoveTo(center)
				tt.Frame()
				img := tt.Image()
				wantHoverBg := rgbaOf(theme.Composite(hover, tok.Surface.Canvas))
				if got := img.RGBAAt(int(center.X), int(center.Y)); got != wantHoverBg {
					t.Errorf("hover interior = %v, want %v", got, wantHoverBg)
				}
				wantHoverEdge := rgbaOf(theme.Composite(tok.Border.Strong, tok.Surface.Canvas))
				if got := img.RGBAAt(int(b.X+b.W/2), int(b.Y)); got != wantHoverEdge {
					t.Errorf("hover top border = %v, want %v", got, wantHoverEdge)
				}

				tt.Press(center, 0)
				tt.Frame()
				img = tt.Image()
				wantPressBg := rgbaOf(theme.Composite(press, tok.Surface.Canvas))
				if got := img.RGBAAt(int(center.X), int(center.Y)); got != wantPressBg {
					t.Errorf("pressed interior = %v, want %v", got, wantPressBg)
				}
				wantPressEdge := rgbaOf(theme.Composite(tok.Action.SecondaryBorderPressed, tok.Surface.Canvas))
				if got := img.RGBAAt(int(b.X+b.W/2), int(b.Y)); got != wantPressEdge {
					t.Errorf("pressed top border = %v, want %v", got, wantPressEdge)
				}
				tt.Release(center)
			})
		}
	}
}

func TestCardStyleFlatPressWithDistinctHover(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceLight, false)
	tok.Surface.Base = tok.Surface.Canvas
	tok.Surface.Pressed = tok.Text.Primary
	var g CardGroup
	hover, press := g.unselectedFills(&tok)
	if hover != tok.Surface.Subtle || press != tok.Surface.Pressed {
		t.Fatalf("hover/press = %v/%v, want %v/%v", hover, press, tok.Surface.Subtle, tok.Surface.Pressed)
	}
}

func TestCardStyleFlatSurfaceContrastFallback(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceLight, false)
	tok.Surface.Subtle, tok.Surface.Base = tok.Surface.Canvas, tok.Surface.Canvas
	tok.Surface.Hover, tok.Surface.Pressed = tok.Border.Control, tok.Text.Primary
	var g CardGroup
	hover, press := g.unselectedFills(&tok)
	if hover != tok.Surface.Subtle || press != tok.Surface.Pressed {
		t.Fatalf("hover/press = %v/%v, want %v/%v", hover, press, tok.Surface.Subtle, tok.Surface.Pressed)
	}

	next := tok
	next.Surface.Hover, next.Surface.Pressed = tok.Text.Primary, tok.Border.Control
	hover, press = g.unselectedFills(&next)
	if hover != next.Surface.Hover || press != next.Surface.Base {
		t.Fatalf("hover/press = %v/%v, want %v/%v", hover, press, next.Surface.Hover, next.Surface.Base)
	}
}

func TestCardStyleUnselectedRadioRingContrastAcrossAllPresets(t *testing.T) {
	ui.TakeTurn(t)
	colorDist := func(a, b s.Color) int {
		dr := int(a.R) - int(b.R)
		dg := int(a.G) - int(b.G)
		db := int(a.B) - int(b.B)
		return dr*dr + dg*dg + db*db
	}
	optsSig := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	var cardEl ui.Element
	var tokReader ui.Reader[*theme.Tokens]

	tt := ui.NewTester(func() {
		tokReader = theme.AdoptOptions(optsSig)
		g := CardGroup{Radio: true}
		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Padding(12),
			s.Background(func() s.Color { return tokReader.Get().Surface.Canvas }),
		).Children(func() {
			cardEl = ui.ButtonBase().Style(
				s.Width(120),
				s.Height(48),
				s.BorderWidth(theme.BorderWidthBase),
				s.Dynamic(func() s.Attr { return g.cardStyle(tokReader.Get(), 0) }),
			)
		})
	}, 160, 80)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	cardBounds := cardEl.Bounds()
	center := cardBounds.Center()
	edgeX, edgeY := int(cardBounds.X+cardBounds.W/2), int(cardBounds.Y)
	type presetCase struct {
		name string
		opts theme.AppearanceOptions
	}
	var cases []presetCase
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		presets := theme.PresetsFor(mode)
		if len(presets) == 0 {
			presets = []theme.PresetInfo{{ID: theme.PresetMoon, Mode: mode, Name: "OLED"}}
		}
		for _, p := range presets {
			for _, hc := range []bool{false, true} {
				opts := theme.AppearanceOptions{Mode: mode, HighContrast: hc}
				switch mode {
				case theme.AppearanceLight:
					opts.LightPreset = p.ID
				case theme.AppearanceDark:
					opts.DarkPreset = p.ID
				}
				label := string(mode) + "/" + p.Name
				if hc {
					label += "/hc"
				}
				cases = append(cases, presetCase{name: label, opts: opts})
			}
		}
	}
	if len(cases) != 18 {
		t.Fatalf("built-in preset x HC matrix size = %d, want 18", len(cases))
	}

	for _, tc := range cases {
		optsSig.Set(tc.opts)
		tt.Frame()
		tok := tokReader.Peek()
		selFace := theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
		selDist := colorDist(selFace, tok.Surface.Canvas)

		tt.MoveTo(center)
		tt.Frame()
		hovImg := tt.Image()
		hovPx := hovImg.RGBAAt(int(center.X), int(center.Y))
		hovEdgePx := hovImg.RGBAAt(edgeX, edgeY)
		hovColor := s.RGB(hovPx.R, hovPx.G, hovPx.B)
		if cr := theme.ContrastRatio(tok.Border.Control, hovColor); cr < theme.ContrastNonText {
			t.Errorf("%s: hover radio ring contrast %.2f < %.2f (ring=%v bg=%v)", tc.name, cr, theme.ContrastNonText, tok.Border.Control, hovColor)
		}
		if d := colorDist(hovColor, tok.Surface.Canvas); d >= selDist {
			t.Errorf("%s: hover surface dist %d >= selected surface dist %d", tc.name, d, selDist)
		}

		tt.Press(center, 0)
		tt.Frame()
		pressImg := tt.Image()
		pressPx := pressImg.RGBAAt(int(center.X), int(center.Y))
		pressEdgePx := pressImg.RGBAAt(edgeX, edgeY)
		pressColor := s.RGB(pressPx.R, pressPx.G, pressPx.B)
		if cr := theme.ContrastRatio(tok.Border.Control, pressColor); cr < theme.ContrastNonText {
			t.Errorf("%s: press radio ring contrast %.2f < %.2f (ring=%v bg=%v)", tc.name, cr, theme.ContrastNonText, tok.Border.Control, pressColor)
		}
		if d := colorDist(pressColor, tok.Surface.Canvas); d >= selDist {
			t.Errorf("%s: press surface dist %d >= selected surface dist %d", tc.name, d, selDist)
		}
		if tc.opts.Mode == theme.AppearanceBlack {
			if hovColor == tok.Surface.Canvas || pressColor == tok.Surface.Canvas {
				t.Errorf("%s: hover %v and press %v must both differ from canvas %v", tc.name, hovColor, pressColor, tok.Surface.Canvas)
			}
		} else if hovColor != tok.Surface.Subtle || pressColor != tok.Surface.Base {
			t.Errorf("%s: hover/press = %v/%v, want %v/%v", tc.name, hovColor, pressColor, tok.Surface.Subtle, tok.Surface.Base)
		}
		if hovPx == pressPx && hovEdgePx == pressEdgePx {
			t.Errorf("%s: hover and press pixels are indistinguishable (fill=%v edge=%v)", tc.name, pressPx, pressEdgePx)
		}
		tt.Release(center)
		tt.Frame()
	}
}

func TestMountCardsReleasesRetiredCheckboxOwners(t *testing.T) {
	ui.TakeTurn(t)
	owner := ui.NewSignal(ui.NewSignal(false))
	first := weak.Make(owner.Peek())
	builds := 0
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		MountCards(ui.Column(), &CardGroup{}, readers.List[*ui.Signal[bool]]{
			Live: func() []*ui.Signal[bool] { return []*ui.Signal[bool]{owner.Get()} },
		}, func(v *ui.Signal[bool]) CardOption {
			return CardOption{ID: "a", Checked: v}
		}, func(*Card) {
			builds++
			ui.ButtonBase()
		})
	}, 200, 80)
	defer tt.Close()
	owner.Notify()
	tt.Frame()
	for range 3 {
		owner.Set(ui.NewSignal(false))
		tt.Frame()
	}
	if builds != 4 {
		t.Fatalf("mounted %d times, want 4", builds)
	}
	for range 3 {
		runtime.GC()
	}
	if first.Value() != nil {
		t.Fatal("mounted group retained the first checkbox owner")
	}
	internaltest.AssertClean(t, tt)
}

func TestSwitchTrackThumbEdgeAndMonotonicColorAnimation(t *testing.T) {
	ui.TakeTurn(t)
	on := ui.NewSignal(false)
	reduce := ui.NewSignal(false)
	var seenColorPos []float32
	var host ui.Element

	tt := ui.NewTester(func() {
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.RGB(0, 0, 0)),
		).Children(func() {
			host = ui.Row().Style(s.Width(44), s.Height(24))
			host.Children(func() {
				SwitchTrack(host, SwitchTrackOptions{
					Width:              44,
					Height:             24,
					ThumbSize:          20,
					OnReader:           on,
					ReduceMotionReader: reduce,
					Colors: func(pos float32, _ bool) SwitchColors {
						seenColorPos = append(seenColorPos, pos)
						return SwitchColors{
							Track:     s.RGB(32, 32, 32).Mix(s.RGB(237, 237, 237), pos),
							Thumb:     s.RGB(61, 61, 61),
							ThumbEdge: s.RGB(20, 20, 20).Alpha(pos),
						}
					},
				})
			})
		})
	}, 80, 60)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	seenColorPos = nil
	on.Set(true)
	tt.Frame()
	for range 12 {
		tt.Advance(30 * time.Millisecond)
	}
	if len(seenColorPos) < 3 {
		t.Fatalf("expected intermediate ColorAnimation samples, got %v", seenColorPos)
	}
	for i := 1; i < len(seenColorPos); i++ {
		if seenColorPos[i]+0.001 < seenColorPos[i-1] {
			t.Fatalf("ColorAnimation regressed from %.4f to %.4f in %v", seenColorPos[i-1], seenColorPos[i], seenColorPos)
		}
	}
	tt.Advance(time.Second)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatalf("switch did not settle idle: anim=%v frameReq=%v", tt.Animating(), tt.FrameRequested())
	}

	// Resting ThumbEdge paints around the ON thumb perimeter while keeping the core intact.
	r := host.Bounds()
	img := tt.Image()
	wantCore := color.RGBA{R: 61, G: 61, B: 61, A: 255}
	wantEdge := color.RGBA{R: 20, G: 20, B: 20, A: 255}
	if got := img.RGBAAt(int(r.X+32), int(r.Y+12)); got != wantCore {
		t.Fatalf("thumb core = %v, want %v", got, wantCore)
	}
	gotEdge := img.RGBAAt(int(r.X+22), int(r.Y+12))
	edgeDelta := max(int(gotEdge.R)-int(wantEdge.R), int(wantEdge.R)-int(gotEdge.R)) +
		max(int(gotEdge.G)-int(wantEdge.G), int(wantEdge.G)-int(gotEdge.G)) +
		max(int(gotEdge.B)-int(wantEdge.B), int(wantEdge.B)-int(gotEdge.B))
	if edgeDelta > 6 {
		t.Fatalf("thumb resting edge = %v, want within 2/channel of %v", gotEdge, wantEdge)
	}

	// ReduceMotion snaps color progress immediately to 0 without lingering frames.
	reduce.Set(true)
	seenColorPos = nil
	on.Set(false)
	tt.Frame()
	if tt.Animating() || tt.FrameRequested() {
		t.Fatalf("ReduceMotion toggle left frames pending: anim=%v frameReq=%v", tt.Animating(), tt.FrameRequested())
	}
	if len(seenColorPos) == 0 || seenColorPos[len(seenColorPos)-1] != 0 {
		t.Fatalf("ReduceMotion did not snap color pos to 0: %v", seenColorPos)
	}
}

func TestResolveSwitchColorsPreservesLightFlatDarkTrackBrightThumb(t *testing.T) {
	white := s.RGB(255, 255, 255)
	darkTrack := s.RGB(31, 79, 214)

	// Custom white-background flat-surface theme: Canvas, Base, and Inset are
	// all white, while Selection.ControlFill is dark and ControlInk is white.
	// A bright thumb inside a dark track stays clearly readable and must not
	// be replaced with Border.Hairline or given a resting ThumbEdge.
	lightFlat := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Tokens()
	lightFlat.Surface.Canvas = white
	lightFlat.Surface.Base = white
	lightFlat.Surface.Inset = white
	lightFlat.Selection.Surface = s.RGB(232, 236, 244)
	lightFlat.Selection.ControlFill = darkTrack
	lightFlat.Selection.ControlInk = white
	lightFlat.Border.Hairline = s.RGB(210, 214, 222)

	cols := ResolveSwitchColors(&lightFlat, 1, false, SwitchColorOptions{})
	if cols.Track != darkTrack {
		t.Fatalf("light flat default ON track = %v, want %v", cols.Track, darkTrack)
	}
	if cols.Thumb != white {
		t.Fatalf("light flat dark-track bright thumb replaced with %v, want %v", cols.Thumb, white)
	}
	if cols.ThumbEdge.A != 0 {
		t.Fatalf("light flat dark-track bright thumb got unexpected ThumbEdge = %v", cols.ThumbEdge)
	}

	// Custom dark OnColor on the same white flat-surface theme also keeps the bright thumb.
	customDark := s.RGB(24, 24, 24)
	colsCustom := ResolveSwitchColors(&lightFlat, 1, false, SwitchColorOptions{OnColor: customDark})
	if colsCustom.Track != customDark {
		t.Fatalf("light flat custom ON track = %v, want %v", colsCustom.Track, customDark)
	}
	if colsCustom.Thumb != white {
		t.Fatalf("light flat custom dark-track thumb = %v, want %v", colsCustom.Thumb, white)
	}
	if colsCustom.ThumbEdge.A != 0 {
		t.Fatalf("light flat custom dark-track got unexpected ThumbEdge = %v", colsCustom.ThumbEdge)
	}

	// Very bright OnColor on a white flat canvas uses dark ink that contrasts strongly
	// against the white canvas, so it must also avoid Border.Hairline replacement.
	veryBright := s.RGB(242, 242, 242)
	colsLightTrack := ResolveSwitchColors(&lightFlat, 1, false, SwitchColorOptions{OnColor: veryBright})
	if colsLightTrack.Thumb == lightFlat.Border.Hairline {
		t.Fatalf("light flat bright-track dark thumb unexpectedly replaced with Hairline %v", colsLightTrack.Thumb)
	}
	if colsLightTrack.ThumbEdge.A != 0 {
		t.Fatalf("light flat bright-track dark thumb got unexpected ThumbEdge = %v", colsLightTrack.ThumbEdge)
	}

	// Contrast case: pure-black flat theme with bright track and dark thumb blending
	// into the black backdrop still applies Border.Hairline + Surface.Hover edge,
	// and keeps the exact same thumb and edge when hosted on a hovered OLED row.
	for _, hc := range []bool{false, true} {
		oledTok := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: hc}).Tokens()
		colsOLED := ResolveSwitchColors(&oledTok, 1, false, SwitchColorOptions{})
		if colsOLED.Thumb != oledTok.Border.Hairline {
			t.Fatalf("OLED (hc=%t) bright-track ON thumb = %v, want %v", hc, colsOLED.Thumb, oledTok.Border.Hairline)
		}
		if colsOLED.ThumbEdge != oledTok.Surface.Hover {
			t.Fatalf("OLED (hc=%t) bright-track ON ThumbEdge = %v, want %v", hc, colsOLED.ThumbEdge, oledTok.Surface.Hover)
		}
		colsOLEDHover := ResolveSwitchColors(&oledTok, 1, false, SwitchColorOptions{Host: oledTok.Surface.Hover})
		if colsOLEDHover.Thumb != colsOLED.Thumb || colsOLEDHover.ThumbEdge != colsOLED.ThumbEdge {
			t.Fatalf("OLED (hc=%t) hovered-row ON thumb=%v edge=%v must match resting thumb=%v edge=%v",
				hc, colsOLEDHover.Thumb, colsOLEDHover.ThumbEdge, colsOLED.Thumb, colsOLED.ThumbEdge)
		}
		colsOLEDBright := ResolveSwitchColors(&oledTok, 1, false, SwitchColorOptions{OnColor: veryBright})
		if colsOLEDBright.Thumb != oledTok.Border.Hairline || colsOLEDBright.ThumbEdge != oledTok.Surface.Hover {
			t.Fatalf("OLED (hc=%t) custom bright-track ON thumb=%v edge=%v, want hairline=%v edge=%v",
				hc, colsOLEDBright.Thumb, colsOLEDBright.ThumbEdge, oledTok.Border.Hairline, oledTok.Surface.Hover)
		}
		colsOLEDColored := ResolveSwitchColors(&oledTok, 1, false, SwitchColorOptions{OnColor: darkTrack})
		if colsOLEDColored.Thumb != oledTok.Status.Neutral.OnFill || colsOLEDColored.ThumbEdge.A != 0 {
			t.Fatalf("OLED (hc=%t) custom dark-track ON thumb=%v edge=%v, want white=%v transparent edge",
				hc, colsOLEDColored.Thumb, colsOLEDColored.ThumbEdge, oledTok.Status.Neutral.OnFill)
		}
	}
}

func TestResolveSwitchColorsFitsLowContrastFlatHairlineReplacement(t *testing.T) {
	// Built-in pure-black OLED keeps Border.Hairline (#3D3D3D / HC #6B6B6B) untouched.
	for _, hc := range []bool{false, true} {
		oled := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: hc}).Tokens()
		cols := ResolveSwitchColors(&oled, 1, false, SwitchColorOptions{})
		if cols.Thumb != oled.Border.Hairline {
			t.Fatalf("built-in OLED (hc=%t) ON thumb = %v, want exact Border.Hairline %v", hc, cols.Thumb, oled.Border.Hairline)
		}
	}

	// Custom dark flat-surface theme whose Border.Hairline (#101010) sits at only
	// ~1.10:1 against pure-black Canvas must lift the replacement thumb to at least
	// the 1.25 backdrop visibility floor while retaining >= 3:1 against the bright track.
	for _, tc := range []struct {
		name     string
		hairline s.Color
	}{
		{name: "opaque_near_black", hairline: s.RGB(0x10, 0x10, 0x10)},
		{name: "translucent_near_black", hairline: s.RGBA(0, 0, 0, 0.96)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			darkFlat := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Tokens()
			darkFlat.Border.Hairline = tc.hairline

			cols := ResolveSwitchColors(&darkFlat, 1, false, SwitchColorOptions{})
			if cr := theme.ContrastRatio(cols.Thumb, darkFlat.Surface.Canvas); cr < switchThumbBackdropBlendFloor {
				t.Fatalf("fitted flat-surface ON thumb %v vs canvas %v contrast = %.2f, want >= %.2f",
					cols.Thumb, darkFlat.Surface.Canvas, cr, switchThumbBackdropBlendFloor)
			}
			if cr := theme.ContrastRatio(cols.Thumb, cols.Track); cr < theme.ContrastNonText {
				t.Fatalf("fitted flat-surface ON thumb %v vs track %v contrast = %.2f, want >= %.2f",
					cols.Thumb, cols.Track, cr, theme.ContrastNonText)
			}
			if cols.Thumb == tc.hairline {
				t.Fatalf("low-contrast hairline %v was returned unadjusted", tc.hairline)
			}
			if cols.ThumbEdge != darkFlat.Surface.Hover {
				t.Fatalf("fitted flat-surface ON ThumbEdge = %v, want %v", cols.ThumbEdge, darkFlat.Surface.Hover)
			}
		})
	}
}

func TestSwitchTrackPaintStateSeparatesTravelAndColorSprings(t *testing.T) {
	ui.TakeTurn(t)
	on := ui.NewSignal(false)
	var state SwitchPaintState

	tt := ui.NewTester(func() {
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.RGB(0, 0, 0)),
		).Children(func() {
			host := ui.Row().Style(s.Width(44), s.Height(24))
			host.Children(func() {
				SwitchTrack(host, SwitchTrackOptions{
					Width:      44,
					Height:     24,
					ThumbSize:  20,
					OnReader:   on,
					PaintState: &state,
					Colors: func(pos float32, _ bool) SwitchColors {
						return SwitchColors{
							Track: s.RGB(32, 32, 32).Mix(s.RGB(237, 237, 237), pos),
							Thumb: s.RGB(61, 61, 61),
						}
					},
				})
			})
		})
	}, 80, 60)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	if state.TravelPos != 0 || state.ColorPos != 0 || state.Disabled {
		t.Fatalf("initial PaintState = %+v, want zeroed OFF state", state)
	}

	on.Set(true)
	tt.Frame()
	var maxDivergence float32
	var maxTravel float32
	prevColor := state.ColorPos
	for range 15 {
		tt.Advance(20 * time.Millisecond)
		if state.ColorPos+0.001 < prevColor {
			t.Fatalf("PaintState.ColorPos regressed from %.4f to %.4f", prevColor, state.ColorPos)
		}
		if state.ColorPos > 1 {
			t.Fatalf("PaintState.ColorPos exceeded 1: %.4f", state.ColorPos)
		}
		prevColor = state.ColorPos
		if state.TravelPos > maxTravel {
			maxTravel = state.TravelPos
		}
		if d := state.TravelPos - state.ColorPos; d > maxDivergence {
			maxDivergence = d
		}
	}
	if maxDivergence < 0.15 {
		t.Fatalf("expected elastic TravelPos to lead critically-damped ColorPos by >= 0.15, got %.4f", maxDivergence)
	}
	if maxTravel <= 1.02 {
		t.Fatalf("expected elastic TravelPos to overshoot 1.0 while ColorPos stays <= 1, got maxTravel=%.4f", maxTravel)
	}
	tt.Advance(time.Second)
	if state.TravelPos != 1 || state.ColorPos != 1 || state.Swell != 0 {
		t.Fatalf("settled PaintState = %+v, want TravelPos=1 ColorPos=1 Swell=0", state)
	}
}

func TestMountCardsArrowKeyAbortsWhenFocusInvalidatesTarget(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode string
	}{
		{name: "target-disabled-on-focus", mode: "disable-target"},
		{name: "target-removed-on-focus", mode: "remove-target"},
		{name: "group-disabled-func-on-focus", mode: "disable-group"},
		{name: "ancestor-disabled-on-focus", mode: "disable-ancestor"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			selected := ui.NewSignal("a")
			bDisabled := ui.NewSignal(false)
			bPresent := ui.NewSignal(true)
			groupDisabled := ui.NewSignal(false)
			ancestorDisabled := ui.NewSignal(false)
			chooses := 0
			focusedB := 0

			tt := ui.NewTester(func() {
				theme.Adopt(ui.NewSignal(theme.AppearanceLight))
				ui.Column().Disabled(ancestorDisabled).Children(func() {
					group := ui.Column().Role(ui.RoleRadioGroup).FocusGroup(ui.Horizontal | ui.Vertical)
					g := &CardGroup{
						Radio:        true,
						DisabledFunc: groupDisabled.Get,
						Choose: func(id string, el ui.Element) {
							chooses++
							selected.Set(id)
							el.SetChanged()
						},
					}
					MountCards(group, g, readers.List[CardOption]{
						Live: func() []CardOption {
							opts := []CardOption{{ID: "a", Label: "Alpha"}}
							if bPresent.Get() {
								opts = append(opts, CardOption{ID: "b", Label: "Beta", Disabled: bDisabled.Get()})
							}
							return opts
						},
					}, func(o CardOption) CardOption { return o }, func(item *Card) {
						id := item.ID
						el := item.Input(func(blocked ui.Reader[bool]) ui.Element {
							btn := ui.RadioBase(selected, id)
							btn.OnClick(func() {
								if blocked.Peek() || selected.Peek() == id {
									return
								}
								selected.Set(id)
								btn.SetChanged()
							})
							return btn
						})
						item.Configure(el, func() float32 {
							if selected.Get() == id {
								return 1
							}
							return 0
						})
						if id == "b" {
							el.OnFocus(func(focused bool) {
								if !focused {
									return
								}
								focusedB++
								switch tc.mode {
								case "disable-target":
									bDisabled.Set(true)
								case "remove-target":
									bPresent.Set(false)
								case "disable-group":
									groupDisabled.Set(true)
								case "disable-ancestor":
									ancestorDisabled.Set(true)
								}
							})
						}
					})
				})
			}, 260, 140)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			if err := tt.Focus("Alpha"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyDown)
			if focusedB != 1 {
				t.Fatalf("%s: target OnFocus count = %d, want 1", tc.mode, focusedB)
			}
			if selected.Peek() != "a" || chooses != 0 {
				t.Fatalf("%s: selection=%q chooses=%d, want %q and 0", tc.mode, selected.Peek(), chooses, "a")
			}
		})
	}
}

func TestResolveSwitchColorsTranslucentHostAndTrack(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceLight, false)
	tok.Surface.Canvas = s.RGB(255, 255, 255)
	tok.Surface.Inset = theme.SRGBA8(0, 0, 0, 64)
	tok.Border.Control = s.RGB(180, 180, 180)
	tok.Text.Primary = s.RGB(0, 0, 0)

	host := theme.SRGBA8(0, 0, 0, 64)
	opaqueHost := theme.Composite(host, tok.Surface.Canvas)
	wantBackdrop := theme.Composite(tok.Surface.Inset, opaqueHost)

	cols := ResolveSwitchColors(&tok, 0, false, SwitchColorOptions{Host: host})
	if cols.ThumbContentInk != wantBackdrop {
		t.Fatalf("translucent host ThumbContentInk = %v, want composited backdrop %v", cols.ThumbContentInk, wantBackdrop)
	}
	if cr := theme.ContrastRatio(cols.Thumb, wantBackdrop); cr < theme.ContrastNonText {
		t.Fatalf("translucent host thumb %v vs real backdrop %v contrast = %.2f, want >= %.2f",
			cols.Thumb, wantBackdrop, cr, theme.ContrastNonText)
	}

	// Control: opaque host equals direct composite.
	opaqueOnly := s.RGB(40, 44, 52)
	colsOpaque := ResolveSwitchColors(&tok, 0, false, SwitchColorOptions{Host: opaqueOnly})
	wantOpaqueBackdrop := theme.Composite(tok.Surface.Inset, opaqueOnly)
	if colsOpaque.ThumbContentInk != wantOpaqueBackdrop {
		t.Fatalf("opaque host ThumbContentInk = %v, want %v", colsOpaque.ThumbContentInk, wantOpaqueBackdrop)
	}
}

func TestCellPulseBlockedPlayAndViewportLifecycle(t *testing.T) {
	t.Run("inactive-window-does-not-retain-target", func(t *testing.T) {
		ui.TakeTurn(t)
		var pulse *CellPulse
		var cell ui.Element

		tt := ui.NewTester(func() {
			grid := ui.Column().Style(s.Width(100), s.Height(100))
			pulse = NewCellPulse(grid)
			grid.Children(func() {
				cell = ui.Box().Style(s.Width(40), s.Height(40))
			})
		}, 120, 120)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		tt.SetWindowActive(false)
		tt.Frame()
		pulse.Play(cell)
		tt.Advance(time.Second)

		if pulse.target.Peek().Valid() {
			t.Fatal("blocked Play left target valid while window was inactive")
		}
		if got := pulse.Peek(cell); got != 0 {
			t.Fatalf("blocked Play amount = %v, want 0", got)
		}
	})

	t.Run("persistent-grid-and-scroll-out-stop", func(t *testing.T) {
		ui.TakeTurn(t)
		var pulse *CellPulse
		scroll := ui.NewScrollState()
		var cells []ui.Element

		tt := ui.NewTester(func() {
			sv := ui.ScrollView().TrackScroll(scroll).Style(s.Width(100), s.Height(60))
			pulse = NewCellPulse(sv)
			sv.Children(func() {
				ui.Column().Children(func() {
					for range 20 {
						cells = append(cells, ui.Box().Style(s.Width(80), s.Height(30)))
					}
				})
			})
		}, 120, 80)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		pulse.Play(cells[0])
		tt.Frame()
		tt.Advance(30 * time.Millisecond)
		if pulse.Peek(cells[0]) <= 0 {
			t.Fatal("visible cell pulse did not start")
		}

		// Scroll cell 0 out of the grid viewport mid-pulse.
		scroll.ScrollTo(0, 400)
		tt.Frame()
		tt.Advance(40 * time.Millisecond)
		if pulse.target.Peek().Valid() || pulse.Peek(cells[0]) != 0 {
			t.Fatalf("scrolled-out cell did not stop pulse: targetValid=%v amount=%v",
				pulse.target.Peek().Valid(), pulse.Peek(cells[0]))
		}
	})

	t.Run("recycled-cell-stops-pulse", func(t *testing.T) {
		ui.TakeTurn(t)
		show := ui.NewSignal(true)
		var pulse *CellPulse
		var cell ui.Element

		tt := ui.NewTester(func() {
			grid := ui.Column().Style(s.Width(100), s.Height(100))
			pulse = NewCellPulse(grid)
			grid.Children(func() {
				ui.Show(show, func() {
					cell = ui.Box().Style(s.Width(40), s.Height(40))
				})
			})
		}, 120, 120)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		pulse.Play(cell)
		tt.Frame()
		tt.Advance(30 * time.Millisecond)
		if pulse.Peek(cell) <= 0 {
			t.Fatal("mounted cell pulse did not start")
		}
		show.Set(false)
		tt.Frame()
		tt.Advance(40 * time.Millisecond)
		if pulse.target.Peek().Valid() || tt.Animating() || tt.FrameRequested() {
			t.Fatalf("unmounted cell left pulse active: targetValid=%v anim=%v req=%v",
				pulse.target.Peek().Valid(), tt.Animating(), tt.FrameRequested())
		}
	})

	t.Run("inactive-before-first-frame-clears-target", func(t *testing.T) {
		ui.TakeTurn(t)
		var pulse *CellPulse
		var cell ui.Element

		tt := ui.NewTester(func() {
			grid := ui.Column().Style(s.Width(100), s.Height(100))
			pulse = NewCellPulse(grid)
			grid.Children(func() {
				cell = ui.Box().Style(s.Width(40), s.Height(40))
			})
		}, 120, 120)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		pulse.Play(cell)
		// Deactivate window before the spring advances off its initial x=1 jump.
		tt.SetWindowActive(false)
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		if pulse.target.Peek().Valid() {
			t.Fatal("window deactivation before first spring tick left target retained")
		}
	})

	t.Run("nested-scroll-under-panel-header-stops-clipped-cell", func(t *testing.T) {
		ui.TakeTurn(t)
		var pulse *CellPulse
		scroll := ui.NewScrollState()
		var cells []ui.Element

		tt := ui.NewTester(func() {
			// Outer panel hosts both a fixed header and a nested scroll view,
			// matching a popup grid whose root is larger than its scroll viewport.
			panel := ui.Column().Style(s.Width(120), s.Height(120))
			pulse = NewCellPulse(panel)
			panel.Children(func() {
				ui.Box().Style(s.Width(120), s.Height(40), s.NoShrink(true))
				ui.ScrollView().TrackScroll(scroll).Style(s.Width(120), s.Height(80)).Children(func() {
					ui.Column().Children(func() {
						for range 12 {
							cells = append(cells, ui.Box().Style(s.Width(100), s.Height(30), s.NoShrink(true)))
						}
					})
				})
			})
		}, 140, 140)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		pulse.Play(cells[0])
		tt.Frame()
		tt.Advance(30 * time.Millisecond)
		if pulse.Peek(cells[0]) <= 0 {
			t.Fatal("visible nested cell pulse did not start")
		}
		// Scroll cell 0 up by 35px: now behind the 40px panel header (still inside
		// panel.Bounds(), but completely clipped out of the nested ScrollView).
		scroll.ScrollTo(0, 35)
		tt.Frame()
		tt.Advance(40 * time.Millisecond)
		if pulse.target.Peek().Valid() || pulse.Peek(cells[0]) != 0 {
			t.Fatalf("cell clipped under panel header kept pulsing: targetValid=%v amount=%v",
				pulse.target.Peek().Valid(), pulse.Peek(cells[0]))
		}
	})
}

func TestMountCardsStaticDedupesAndNavigates(t *testing.T) {
	ui.TakeTurn(t)
	selected := ui.NewSignal("a")
	var mountedOrder []string

	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		group := ui.Column().Role(ui.RoleRadioGroup).FocusGroup(ui.Horizontal | ui.Vertical)
		g := &CardGroup{
			Radio: true,
			Choose: func(id string, el ui.Element) {
				selected.Set(id)
				el.SetChanged()
			},
		}
		MountCards(group, g, readers.List[CardOption]{
			Static: []CardOption{
				{ID: "a", Label: "First"},
				{ID: "b", Label: "Second"},
				{ID: "a", Label: "Duplicate"},
				{ID: "c", Label: "Third"},
			},
		}, func(o CardOption) CardOption { return o }, func(item *Card) {
			mountedOrder = append(mountedOrder, item.ID)
			el := ui.RadioBase(selected, item.ID)
			item.Configure(el, func() float32 { return 0 })
		})
	}, 260, 160)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	if len(mountedOrder) != 3 || mountedOrder[0] != "a" || mountedOrder[1] != "b" || mountedOrder[2] != "c" {
		t.Fatalf("mounted order = %v, want [a b c]", mountedOrder)
	}
	if err := tt.Focus("First"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnd)
	if selected.Peek() != "c" {
		t.Fatalf("KeyEnd selected %q, want %q", selected.Peek(), "c")
	}
	tt.Key(0, ui.KeyHome)
	if selected.Peek() != "a" {
		t.Fatalf("KeyHome selected %q, want %q", selected.Peek(), "a")
	}
	tt.Key(0, ui.KeyDown)
	if selected.Peek() != "b" {
		t.Fatalf("KeyDown selected %q, want %q", selected.Peek(), "b")
	}
}

func BenchmarkMountCardsStatic(b *testing.B) {
	opts := make([]CardOption, 32)
	for i := range opts {
		opts[i] = CardOption{ID: fmt.Sprintf("opt-%d", i), Label: fmt.Sprintf("Option %d", i)}
	}
	b.ReportAllocs()
	for range b.N {
		tt := ui.NewTester(func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceLight))
			group := ui.Column()
			MountCards(group, &CardGroup{Radio: true}, readers.List[CardOption]{Static: opts},
				func(o CardOption) CardOption { return o },
				func(item *Card) { ui.ButtonBase() })
		}, 200, 120)
		tt.Close()
	}
}

func BenchmarkCellPulsePersistentGrid(b *testing.B) {
	const count = 80
	var pulse *CellPulse
	var cells [count]ui.Element
	offset := ui.NewSignal(float32(0))

	tt := ui.NewTester(func() {
		grid := ui.Column().Style(s.Width(200), s.Height(200), s.MarginTop(offset.Get))
		pulse = NewCellPulse(grid)
		grid.Children(func() {
			for i := range count {
				cells[i] = ui.Box().Style(s.Width(20), s.Height(2))
			}
		})
	}, 240, 240)
	b.Cleanup(tt.Close)

	for i := range count {
		pulse.Play(cells[i])
	}
	tt.Advance(time.Second)

	b.ResetTimer()
	for i := range b.N {
		offset.Set(float32(i % 2))
		tt.Frame()
	}
}

func TestAsyncFaceInk(t *testing.T) {
	for _, kind := range []string{"checkbox", "switch"} {
		t.Run(kind, func(t *testing.T) {
			ui.TakeTurn(t)
			var src *ui.AsyncSource[s.Color]
			tt := ui.NewTester(func() {
				ink, supply := ui.NewAsyncSource[s.Color]()
				src = supply
				owner := ui.Box().Style(s.Size(60))
				owner.Children(func() {
					if kind == "checkbox" {
						CheckboxBox(owner, CheckboxBoxOptions{Colors: func(bool) CheckboxColors { return CheckboxColors{UncheckedFill: ink.Get()} }})
					} else {
						SwitchTrack(owner, SwitchTrackOptions{Width: 40, Height: 20, ThumbSize: 16, Colors: func(float32, bool) SwitchColors { return SwitchColors{Track: ink.Get()} }})
					}
				})
			}, 80, 80)
			defer tt.Close()
			tt.Frame()
			before := bytes.Clone(tt.Image().Pix)
			src.Resolve(s.RGB(200, 20, 30))
			tt.Frame()
			if bytes.Equal(before, tt.Image().Pix) {
				t.Fatal("first ink did not repaint")
			}
		})
	}
}
