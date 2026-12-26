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
	"github.com/mira-lake/mila-ui/ui/prop"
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
	for _, kind := range []string{"loading", "icon", "progress", "toggle", "menu"} {
		t.Run(kind, func(t *testing.T) {
			const clipW = 160
			explicit := ui.NewSignal(false)
			ancestor := ui.NewSignal(false)
			lateParent := ui.NewSignal(false)
			chained := ui.NewSignal(false)
			selected := ui.NewSignal(false)
			open := ui.NewSignal(false)
			offset := ui.NewSignal[float32](0)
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
						style := button.Style{Busy: prop.True}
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
						case "menu":
							b = button.MenuButton(open, "Load", button.Options{Style: style, Progress: true}).Trigger
						}
						b.Disabled(func() bool { return explicit.Get() || chained.Get() })
					})
				})
				observeButtonPaints(&paints)
			}, testkit.WithSize(clipW+64, 80))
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

func TestLoadingOutlineUsesDisabledInk(t *testing.T) {
	for _, source := range []string{"ancestor", "chained"} {
		t.Run(source, func(t *testing.T) {
			tt := testkit.New(t, func() {
				parent := ui.Box().Style(s.Padding(4)).DimDisabled(false)
				if source == "ancestor" {
					parent.Disabled(true)
				}
				parent.Children(func() {
					o := button.Style{Variant: button.Primary, Busy: prop.True}
					b := button.LoadingButton("Load", button.Options{Style: o}).DimDisabled(false)
					if source == "chained" {
						b.Disabled(true)
					}
				})
			}, testkit.WithSize(150, 60), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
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

func TestModeBusyUsesOrdinaryButtonFeedback(t *testing.T) {
	for _, withIcon := range []bool{false, true} {
		h := testkit.New(t, func() {
			style := button.Style{Busy: prop.True}
			first := button.ButtonMode{Label: prop.Str("Save")}
			if withIcon {
				first.Icon = icons.Play
			}
			ui.Column().Children(func() {
				button.Button("Save", button.Options{Style: style, Icon: first.Icon})
				button.ModeButton(ui.NewSignal(false), [2]button.ButtonMode{first, {Label: prop.Str("Edit")}}, style)
			})
		})
		h.Advance(time.Second)
		before := h.Stats().Painted
		h.Advance(time.Second)
		if extra := h.Stats().Painted - before; extra != 0 {
			t.Errorf("icon=%t: unexpected progress paints %d", withIcon, extra)
		}
	}
}
