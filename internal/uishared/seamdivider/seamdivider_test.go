package seamdivider_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSeamDividerCommitRollbackAndInterrupts(t *testing.T) {
	ui.TakeTurn(t)
	widthA := ui.NewSignal(float32(200))
	widthB := ui.NewSignal(float32(240))
	target := ui.NewSignal(widthA)
	visible := ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	mounted := ui.NewSignal(true)
	mode := ui.NewSignal(theme.AppearanceDark)
	var commits []float32
	collapses := 0
	var armed ui.Reader[bool]

	tt := ui.NewTesterWith(func() {
		theme.Adopt(mode)
		ui.Show(mounted, func() {
			ui.Box().Key("host").Style(s.Width(s.Fill), s.Height(s.Fill)).Disabled(disabled).Children(func() {
				armed = seamdivider.Render(seamdivider.Options{
					Key: "pane",
					Read: func() seamdivider.Spec {
						wSig := target.Get()
						shown := float32(200)
						if wSig != nil {
							if v := wSig.Get(); v > 0 {
								shown = v
							}
						}
						return seamdivider.Spec{
							Label:             "Pane divider",
							Visible:           visible.Get(),
							SeamX:             shown,
							Sign:              1,
							Width:             wSig,
							Shown:             shown,
							Reset:             200,
							DefaultWidth:      200,
							DragMin:           120,
							DragMax:           360,
							MinBound:          120,
							StaticMax:         360,
							DragCollapse:      true,
							CollapseThreshold: 72,
							OnCollapse:        func() { collapses++ },
							OnCommit:          func(w float32) { commits = append(commits, w) },
						}
					},
				})
			})
		}, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	}, 600, 300, ui.TesterOptions{
		Preferences:  ui.Preferences{ReduceMotion: true},
		ReduceMotion: true,
	})
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	// Normal drag updates live width and commits once on release.
	tt.Press(ui.Point{X: 200, Y: 150}, 0)
	tt.MoveTo(ui.Point{X: 240, Y: 150})
	if widthA.Peek() != 240 || len(commits) != 0 {
		t.Fatalf("mid-drag state: widthA=%v commits=%v", widthA.Peek(), commits)
	}
	tt.Release(ui.Point{X: 240, Y: 150})
	if widthA.Peek() != 240 || len(commits) != 1 || commits[0] != 240 {
		t.Fatalf("release commit failed: widthA=%v commits=%v", widthA.Peek(), commits)
	}

	// CancelPress rolls back ordinary drag with zero commit.
	tt.Advance(time.Second)
	tt.Press(ui.Point{X: 240, Y: 150}, 0)
	tt.MoveTo(ui.Point{X: 280, Y: 150})
	tt.CancelPress()
	if widthA.Peek() != 240 || len(commits) != 1 {
		t.Fatalf("CancelPress rollback failed: widthA=%v commits=%v", widthA.Peek(), commits)
	}

	// Escape while dragging rolls back and ignores remaining motion/release.
	tt.Advance(time.Second)
	tt.Press(ui.Point{X: 240, Y: 150}, 0)
	tt.MoveTo(ui.Point{X: 290, Y: 150})
	tt.Key(0, ui.KeyEscape)
	tt.MoveTo(ui.Point{X: 310, Y: 150})
	tt.Release(ui.Point{X: 310, Y: 150})
	if widthA.Peek() != 240 || len(commits) != 1 {
		t.Fatalf("Escape rollback failed: widthA=%v commits=%v", widthA.Peek(), commits)
	}

	// Collapse-armed drag canceled via CancelPress restores pre-drag width without collapsing.
	tt.Advance(time.Second)
	tt.Press(ui.Point{X: 240, Y: 150}, 0)
	tt.MoveTo(ui.Point{X: 20, Y: 150})
	if !armed.Peek() {
		t.Fatal("expected collapse to be armed on deep inward drag")
	}
	tt.CancelPress()
	if widthA.Peek() != 240 || collapses != 0 || armed.Peek() || len(commits) != 1 {
		t.Fatalf("collapse-armed cancel failed: widthA=%v collapses=%d armed=%t commits=%v", widthA.Peek(), collapses, armed.Peek(), commits)
	}

	// Collapse-armed drag released commits collapse and restores pre-drag width.
	tt.Advance(time.Second)
	tt.Press(ui.Point{X: 240, Y: 150}, 0)
	tt.MoveTo(ui.Point{X: 20, Y: 150})
	tt.Release(ui.Point{X: 20, Y: 150})
	if widthA.Peek() != 240 || collapses != 1 || armed.Peek() || len(commits) != 1 {
		t.Fatalf("collapse-armed release failed: widthA=%v collapses=%d armed=%t commits=%v", widthA.Peek(), collapses, armed.Peek(), commits)
	}

	// Source swap mid-drag restores old width signal and delivers zero stale commits.
	tt.Advance(time.Second)
	tt.Press(ui.Point{X: 240, Y: 150}, 0)
	tt.MoveTo(ui.Point{X: 275, Y: 150})
	target.Set(widthB)
	tt.Frame()
	tt.MoveTo(ui.Point{X: 300, Y: 150})
	tt.Release(ui.Point{X: 300, Y: 150})
	if widthA.Peek() != 240 || widthB.Peek() != 240 || len(commits) != 1 {
		t.Fatalf("source swap rollback failed: widthA=%v widthB=%v commits=%v", widthA.Peek(), widthB.Peek(), commits)
	}

	// Hiding mid-drag restores widthB with zero commit.
	tt.Advance(time.Second)
	tt.Press(ui.Point{X: 240, Y: 150}, 0)
	tt.MoveTo(ui.Point{X: 270, Y: 150})
	visible.Set(false)
	tt.Frame()
	tt.Release(ui.Point{X: 270, Y: 150})
	visible.Set(true)
	tt.Frame()
	if widthB.Peek() != 240 || len(commits) != 1 {
		t.Fatalf("hide rollback failed: widthB=%v commits=%v", widthB.Peek(), commits)
	}

	// Disabling ancestor mid-drag restores widthB with zero commit.
	tt.Advance(time.Second)
	tt.Press(ui.Point{X: 240, Y: 150}, 0)
	tt.MoveTo(ui.Point{X: 270, Y: 150})
	disabled.Set(true)
	tt.Frame()
	tt.Release(ui.Point{X: 270, Y: 150})
	disabled.Set(false)
	tt.Frame()
	if widthB.Peek() != 240 || len(commits) != 1 {
		t.Fatalf("disable rollback failed: widthB=%v commits=%v", widthB.Peek(), commits)
	}

	// Unmounting mid-drag invokes OnCleanup and restores widthB with zero commit.
	tt.Advance(time.Second)
	tt.Press(ui.Point{X: 240, Y: 150}, 0)
	tt.MoveTo(ui.Point{X: 270, Y: 150})
	mounted.Set(false)
	tt.Frame()
	tt.Release(ui.Point{X: 270, Y: 150})
	if widthB.Peek() != 240 || len(commits) != 1 {
		t.Fatalf("unmount rollback failed: widthB=%v commits=%v", widthB.Peek(), commits)
	}
}

func TestSeamDividerKeyboardResetAndThemeColors(t *testing.T) {
	ui.TakeTurn(t)
	width := ui.NewSignal(float32(220))
	mode := ui.NewSignal(theme.AppearanceLight)
	var commits []float32
	var rail ui.Element

	tt := ui.NewTester(func() {
		theme.Adopt(mode)
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			seamdivider.Render(seamdivider.Options{
				Key: "kb-pane",
				Ref: &rail,
				Read: func() seamdivider.Spec {
					w := width.Get()
					return seamdivider.Spec{
						Label:        "Keyboard divider",
						Visible:      true,
						SeamX:        w,
						Sign:         1,
						Width:        width,
						Shown:        w,
						Reset:        200,
						DefaultWidth: 200,
						DragMin:      120,
						DragMax:      360,
						MinBound:     120,
						StaticMax:    360,
						OnCommit:     func(v float32) { commits = append(commits, v) },
					}
				},
			})
		})
	}, 600, 300)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	if !rail.Valid() {
		t.Fatal("Ref did not populate mounted rail element")
	}

	if err := tt.Focus("Keyboard divider"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if width.Peek() != 230 || len(commits) != 1 {
		t.Fatalf("KeyRight: width=%v commits=%v", width.Peek(), commits)
	}
	tt.Key(0, ui.KeyHome)
	if width.Peek() != 120 || len(commits) != 2 {
		t.Fatalf("KeyHome: width=%v commits=%v", width.Peek(), commits)
	}
	tt.Key(0, ui.KeyEnd)
	if width.Peek() != 360 || len(commits) != 3 {
		t.Fatalf("KeyEnd: width=%v commits=%v", width.Peek(), commits)
	}
	tt.Key(0, ui.KeyEnter)
	if width.Peek() != 200 || len(commits) != 4 {
		t.Fatalf("KeyEnter reset: width=%v commits=%v", width.Peek(), commits)
	}

	// Double-click resets after resize.
	tt.Key(0, ui.KeyRight)
	tt.ClickCount(ui.Point{X: 210, Y: 150}, 2)
	if width.Peek() != 200 {
		t.Fatalf("double-click reset: width=%v, want 200", width.Peek())
	}

	// Verify semantic color helpers across Light, Dark, and OLED Black.
	lightTok := theme.Resolve(theme.AppearanceLight, false)
	darkTok := theme.Resolve(theme.AppearanceDark, false)
	oledTok := theme.Resolve(theme.AppearanceBlack, false)
	if seamdivider.SeamColor(*lightTok) != lightTok.Border.Subtle {
		t.Fatal("light SeamColor mismatch")
	}
	if seamdivider.SeamColor(*darkTok) != darkTok.Border.Hairline {
		t.Fatal("dark SeamColor mismatch")
	}
	if seamdivider.HoverColor(*darkTok) != darkTok.Action.Primary {
		t.Fatal("dark HoverColor mismatch")
	}
	if seamdivider.HoverColor(*oledTok) != oledTok.Border.Strong {
		t.Fatal("OLED HoverColor mismatch")
	}

	// Theme mode switch repaints cleanly with zero reactivity issues.
	mode.Set(theme.AppearanceBlack)
	tt.Frame()
}

func TestSeamDividerDirectionFixedSubtreeVsInheritedWindowToggle(t *testing.T) {
	for _, fixedLTR := range []bool{true, false} {
		name := "inherited-subtree"
		if fixedLTR {
			name = "fixed-ltr-subtree"
		}
		t.Run(name, func(t *testing.T) {
			ui.TakeTurn(t)
			width := ui.NewSignal(float32(200))
			var rail ui.Element

			tt := ui.NewTester(func() {
				host := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
				if fixedLTR {
					host.Direction(ui.LeftToRight)
				}
				host.Children(func() {
					seamdivider.Render(seamdivider.Options{
						Key: "dir-pane",
						Ref: &rail,
						Read: func() seamdivider.Spec {
							w := width.Get()
							return seamdivider.Spec{
								Label:        "Direction divider",
								Visible:      true,
								SeamX:        w,
								Sign:         1,
								Width:        width,
								Shown:        w,
								Reset:        200,
								DefaultWidth: 200,
								DragMin:      120,
								DragMax:      360,
								MinBound:     120,
								StaticMax:    360,
							}
						},
					})
				})
			}, 600, 300)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			// Toggle window direction to RTL at runtime.
			tt.SetDirection(ui.RightToLeft)
			tt.Frame()

			if err := tt.Focus("Direction divider"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyRight)
			if fixedLTR {
				if width.Peek() != 210 {
					t.Fatalf("fixed LTR subtree KeyRight after window RTL: width=%v, want 210", width.Peek())
				}
			} else {
				if width.Peek() != 190 {
					t.Fatalf("inherited subtree KeyRight after window RTL: width=%v, want 190", width.Peek())
				}
			}

			// Dragging right physically (+30px) increases width in LTR and decreases width in RTL.
			r := rail.Bounds()
			startX := r.X + r.W/2
			startY := r.Y + r.H/2
			beforeDrag := width.Peek()
			tt.Press(ui.Point{X: startX, Y: startY}, 0)
			tt.MoveTo(ui.Point{X: startX + 30, Y: startY})
			tt.Release(ui.Point{X: startX + 30, Y: startY})
			if fixedLTR {
				if width.Peek() != beforeDrag+30 {
					t.Fatalf("fixed LTR subtree drag right: width=%v, want %v", width.Peek(), beforeDrag+30)
				}
			} else {
				if width.Peek() != beforeDrag-30 {
					t.Fatalf("inherited subtree drag right in RTL: width=%v, want %v", width.Peek(), beforeDrag-30)
				}
			}

			// Toggle window back to LTR; inherited subtree returns to LTR behavior.
			tt.SetDirection(ui.LeftToRight)
			tt.Frame()
			beforeKey := width.Peek()
			tt.Key(0, ui.KeyRight)
			if width.Peek() != beforeKey+10 {
				t.Fatalf("KeyRight after returning window to LTR: width=%v, want %v", width.Peek(), beforeKey+10)
			}
		})
	}
}

func TestDividerTracksLocalDirectionAfterMount(t *testing.T) {
	d := newDivider(t, false)
	for _, dir := range []ui.Direction{ui.RightToLeft, ui.LeftToRight} {
		d.rail.Direction(dir)
		d.Frame()
		sign := float32(1)
		if dir == ui.RightToLeft {
			sign = -1
		}
		if err := d.Focus("Divider"); err != nil {
			t.Fatal(err)
		}
		before := d.width.Peek()
		d.Key(0, ui.KeyRight)
		if got := d.width.Peek() - before; got != sign*10 {
			t.Fatalf("%v right arrow delta = %g, want %g", dir, got, sign*10)
		}
		before = d.width.Peek()
		pt := d.rail.Bounds().Center()
		d.Press(pt, 0)
		pt.X += 30
		d.MoveTo(pt)
		d.Release(pt)
		if got := d.width.Peek() - before; got != sign*30 {
			t.Fatalf("%v drag delta = %g, want %g", dir, got, sign*30)
		}
	}
}
