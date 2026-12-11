package button_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// A distant timer lets the observer count retained paints without waking the
// window during a sample. FrameRequested alone does not report Painter.RepaintAfter.
func observeButtonPaints(count *int) {
	ui.Box().Style(s.Position(s.Absolute), s.Width(1), s.Height(1)).Draw(func(p *ui.Painter, _ ui.Rect) {
		*count++
		p.RepaintAfter(time.Hour)
	})
}

func TestButtonMotionStopsAndResumes(t *testing.T) {
	for _, kind := range []string{"loading", "icon", "progress", "toggle", "mode", "menu", "pixel", "summary glyph", "summary field", "retry field", "slide", "send", "undo committing"} {
		t.Run(kind, func(t *testing.T) {
			const clipW = 160
			explicit := ui.NewSignal(false)
			ancestor := ui.NewSignal(false)
			lateParent := ui.NewSignal(false)
			chained := ui.NewSignal(false)
			confirmed := ui.NewSignal(false)
			selected := ui.NewSignal(false)
			open := ui.NewSignal(false)
			offset := ui.NewSignal[float32](0)
			var undo button.UndoButtonState
			paints := 0
			tt := testkit.New(t, func() {
				ui.Box().Style(s.Width(clipW), s.Height(64), s.Overflow(s.ScrollX)).Scrollbars(false).Children(func() {
					parent := ui.Box().Style(
						s.Position(s.Absolute),
						s.Width(clipW),
						s.Height(64),
						s.Dynamic(func() s.Attr { return s.Left(offset.Get()) }),
					).Disabled(func() bool { return ancestor.Get() || lateParent.Get() })
					parent.Children(func() {
						style := button.Style{Busy: true, DisabledFunc: explicit.Get}
						var b ui.Element
						switch kind {
						case "loading":
							b = button.LoadingButton("Load", button.Options{Style: style})
						case "icon":
							b = button.IconButton("Load", icons.Download(), style)
						case "progress":
							b = button.Button("Load", button.Options{Style: style, Progress: true})
						case "toggle":
							b = button.ToggleButton(selected, "Load", button.Options{Style: style, Progress: true})
						case "mode":
							b = button.ModeButton(selected, button.ButtonMode{Label: "Load", Icon: icons.Download()}, button.ButtonMode{Label: "Save"}, style)
						case "menu":
							b = button.MenuButton(open, "Load", button.Options{Style: style, Progress: true}).Trigger
						case "pixel", "summary glyph":
							b = button.PixelButton("Load", button.PixelButtonOptions{Style: style, SummaryGlyph: kind == "summary glyph"})
						case "summary field", "retry field":
							b = ui.Button("Load").Disabled(explicit)
							if kind == "summary field" {
								button.SummaryField(b, true)
							} else {
								button.RetryField(b)
							}
						case "slide":
							b = button.SlideConfirm(confirmed, "Load", button.SlideConfirmOptions{Busy: true, DisabledFunc: explicit.Get})
						case "send":
							b = button.SendButton(button.SendButtonOptions{Status: button.SendSubmitting, DisabledFunc: explicit.Get})
						case "undo committing":
							b = button.UndoButton(&undo, "Archive", button.UndoButtonOptions{
								Duration: time.Millisecond, Style: button.Style{DisabledFunc: explicit.Get}, OnCommit: func(uint64) {},
							})
						}
						b.Disabled(func() bool { return explicit.Get() || chained.Get() })
					})
				})
				observeButtonPaints(&paints)
			}, testkit.WithSize(clipW+64, 80))
			if kind == "undo committing" {
				tt.MustClick("Archive")
				tt.MoveTo(ui.Point{X: clipW + 48, Y: 72})
			}
			tt.Advance(time.Second)
			moving := func(t *testing.T) {
				t.Helper()
				frame := bytes.Clone(tt.Image().Pix)
				for range 48 {
					tt.Advance(100 * time.Millisecond)
					if !bytes.Equal(frame, tt.Image().Pix) {
						return
					}
				}
				t.Fatal("visible enabled control did not animate")
			}
			moving(t)
			for _, stop := range []string{"inactive", "hidden", "clip margin", "explicit", "ancestor", "late parent", "chained"} {
				t.Run(stop, func(t *testing.T) {
					switch stop {
					case "inactive":
						tt.SetWindowActive(false)
					case "hidden":
						tt.SetWindowHidden(true)
					case "clip margin":
						offset.Set(clipW + 2)
					case "explicit":
						explicit.Set(true)
					case "ancestor":
						ancestor.Set(true)
					case "late parent":
						lateParent.Set(true)
					case "chained":
						chained.Set(true)
					}
					tt.Frame()
					tt.Frame()
					count := paints
					tt.Advance(4 * time.Second)
					if tt.FrameRequested() || paints != count {
						t.Errorf("paused: frameRequested=%t extra paints=%d", tt.FrameRequested(), paints-count)
					}
					offset.Set(0)
					explicit.Set(false)
					ancestor.Set(false)
					lateParent.Set(false)
					chained.Set(false)
					tt.SetWindowActive(true)
					tt.SetWindowHidden(false)
					tt.Frame()
					moving(t)
				})
			}
		})
	}
}

func TestSlideBusyOrbitalClippedWithinTrack(t *testing.T) {
	confirmed := ui.NewSignal(false)
	left := ui.NewSignal[float32](0)
	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(180), s.Height(64), s.Overflow(s.ScrollX)).Scrollbars(false).Children(func() {
			button.SlideConfirm(confirmed, "Confirm", button.SlideConfirmOptions{Busy: true}).
				Style(s.Position(s.Absolute), s.Width(160), s.Dynamic(func() s.Attr { return s.Left(left.Get()) }))
		})
	}, testkit.WithSize(240, 80))
	tt.Advance(time.Second)
	left.Set(100)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	painted := tt.Stats().Painted
	clippedSnap := bytes.Clone(tt.Image().Pix)
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() > 0 || tt.Stats().Painted != painted || !bytes.Equal(clippedSnap, tt.Image().Pix) {
		t.Fatalf("clipped orbital: frameRequested=%t timers=%d extra paints=%d", tt.FrameRequested(), tt.Timers(), tt.Stats().Painted-painted)
	}
	left.Set(0)
	tt.Frame()
	painted = tt.Stats().Painted
	visibleSnap := bytes.Clone(tt.Image().Pix)
	tt.Advance(time.Second)
	if tt.Stats().Painted == painted || bytes.Equal(visibleSnap, tt.Image().Pix) {
		t.Fatal("visible orbital did not resume")
	}
}

func TestLoadingOutlineUsesDisabledInk(t *testing.T) {
	for _, source := range []string{"explicit", "ancestor", "chained"} {
		t.Run(source, func(t *testing.T) {
			tt := testkit.New(t, func() {
				parent := ui.Box().Style(s.Padding(4)).DimDisabled(false)
				if source == "ancestor" {
					parent.Disabled(true)
				}
				parent.Children(func() {
					o := button.Style{Variant: button.Primary, Busy: true, ReduceMotion: true, Disabled: source == "explicit"}
					b := button.LoadingButton("Load", button.Options{Style: o}).DimDisabled(false)
					if source == "chained" {
						b.Disabled(true)
					}
				})
			}, testkit.WithSize(150, 60), testkit.WithMode(theme.AppearanceDark))
			tt.SetScale(3)
			tt.Frame()
			r := tt.MustFind("Load")
			ink := tt.Tokens().Peek().Disabled.Icon
			pixel := tt.Image().RGBAAt(int((r.X+r.W/2)*3), int(r.Y*3)+1)
			if pixel.R != ink.R || pixel.G != ink.G || pixel.B != ink.B {
				t.Fatalf("disabled outline pixel = %v, want %v", pixel, ink)
			}
		})
	}
}
