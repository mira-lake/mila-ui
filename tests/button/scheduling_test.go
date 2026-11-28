package button_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// A distant timer lets the observer count retained paints without waking the
// window during a sample. FramePending alone does not report Painter.After.
func observeButtonPaints(c *ui.Context, count *int) {
	ui.Box(c).Absolute().Size(1, 1).Draw(func(p *ui.Painter, _ ui.Rect) {
		*count++
		p.After(time.Hour)
	})
}

func TestButtonMotionStopsAndResumes(t *testing.T) {
	for _, kind := range []string{"loading", "icon", "progress", "toggle", "mode", "menu", "pixel", "summary glyph", "summary field", "retry field", "slide", "send", "undo committing"} {
		t.Run(kind, func(t *testing.T) {
			const clipW = 160
			var explicit, ancestor, lateParent, chained, confirmed bool
			var selected, open bool
			var offset float32
			var undo button.UndoButtonState
			paints := 0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.ScrollHorizontal(c).Size(clipW, 64).Scrollbars(false).Children(func() {
					parent := ui.Box(c).Absolute().Left(offset).Size(clipW, 64).Disabled(ancestor)
					parent.Children(func() {
						style := button.Style{Busy: true, Disabled: explicit}
						var b ui.Element
						switch kind {
						case "loading":
							b = button.LoadingButton(c, "Load", button.Options{Style: style})
						case "icon":
							b = button.IconButton(c, "Load", icons.Download(), style)
						case "progress":
							b = button.Button(c, "Load", button.Options{Style: style, Progress: true})
						case "toggle":
							b = button.ToggleButton(c, &selected, "Load", button.Options{Style: style, Progress: true})
						case "mode":
							b = button.ModeButton(c, &selected, button.ButtonMode{Label: "Load", Icon: icons.Download()}, button.ButtonMode{Label: "Save"}, style)
						case "menu":
							b = button.MenuButton(c, &open, "Load", button.Options{Style: style, Progress: true}).Trigger
						case "pixel", "summary glyph":
							b = button.PixelButton(c, "Load", button.PixelButtonOptions{Style: style, SummaryGlyph: kind == "summary glyph"})
						case "summary field", "retry field":
							b = ui.Button(c, "Load").Disabled(explicit)
							if kind == "summary field" {
								button.SummaryField(c, b, true)
							} else {
								button.RetryField(c, b)
							}
						case "slide":
							b = button.SlideConfirm(c, &confirmed, "Load", button.SlideConfirmOptions{Busy: true, Disabled: explicit})
						case "send":
							b = button.SendButton(c, button.SendButtonOptions{Status: button.SendSubmitting, Disabled: explicit})
						case "undo committing":
							b = button.UndoButton(c, &undo, "Archive", button.UndoButtonOptions{
								Duration: time.Millisecond, Style: button.Style{Disabled: explicit}, OnCommit: func(uint64) {},
							})
						}
						if chained {
							b.Disabled(true)
						}
					})
					if lateParent {
						parent.Disabled(true)
					}
				})
				observeButtonPaints(c, &paints)
			}, clipW+64, 80)
			if kind == "undo committing" {
				if err := tt.Click("Archive"); err != nil {
					t.Fatal(err)
				}
				tt.Move(clipW+48, 72)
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
						offset = clipW + 2
					case "explicit":
						explicit = true
					case "ancestor":
						ancestor = true
					case "late parent":
						lateParent = true
					case "chained":
						chained = true
					}
					tt.Frame()
					count := paints
					tt.Advance(4 * time.Second)
					if tt.FramePending() || paints != count {
						t.Errorf("paused: pending=%t extra paints=%d", tt.FramePending(), paints-count)
					}
					offset, explicit, ancestor, lateParent, chained = 0, false, false, false, false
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
	var confirmed bool
	var left float32
	paints := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.ScrollHorizontal(c).Size(180, 64).Scrollbars(false).Children(func() {
			button.SlideConfirm(c, &confirmed, "Confirm", button.SlideConfirmOptions{Busy: true}).
				Absolute().Left(left).Width(160)
		})
		observeButtonPaints(c, &paints)
	}, 240, 80)
	tt.Advance(time.Second)
	left = 100
	tt.Frame()
	count := paints
	tt.Advance(time.Second)
	if tt.FramePending() || paints != count {
		t.Fatalf("clipped orbital: pending=%t extra paints=%d", tt.FramePending(), paints-count)
	}
	left = 0
	tt.Frame()
	count = paints
	tt.Advance(time.Second)
	if paints == count {
		t.Fatal("visible orbital did not resume")
	}
}

func TestLoadingOutlineUsesDisabledInk(t *testing.T) {
	for _, source := range []string{"explicit", "ancestor", "chained"} {
		t.Run(source, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				parent := ui.Box(c).Padding(4).DimDisabled(false)
				parent.Children(func() {
					o := button.Style{Variant: button.Primary, Busy: true, ReduceMotion: true, Disabled: source == "explicit"}
					b := button.LoadingButton(c, "Load", button.Options{Style: o}).DimDisabled(false)
					if source == "chained" {
						b.Disabled(true)
					}
				})
				if source == "ancestor" {
					parent.Disabled(true)
				}
			}, 150, 60)
			tt.SetScale(3)
			r, ok := tt.Find("Load")
			if !ok {
				t.Fatal("missing button")
			}
			ink := theme.TokensFor(theme.Theme(true)).Disabled.Icon
			pixel := tt.Image().RGBAAt(int((r.X+r.W/2)*3), int(r.Y*3)+1)
			if pixel.R != ink.R || pixel.G != ink.G || pixel.B != ink.B {
				t.Fatalf("disabled outline pixel = %v, want %v", pixel, ink)
			}
		})
	}
}
