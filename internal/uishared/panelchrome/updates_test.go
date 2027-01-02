package panelchrome_test

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPaneWidthNonFiniteStart(t *testing.T) {
	for name, initial := range map[string]float32{
		"NaN":  float32(math.NaN()),
		"+Inf": float32(math.Inf(1)),
		"-Inf": float32(math.Inf(-1)),
	} {
		t.Run(name, func(t *testing.T) {
			ui.TakeTurn(t)
			width := initial
			var p panelchrome.Updates
			var preview *ui.Signal[float32]
			var commit func(float32)
			h := ui.NewTester(func() {
				preview, commit = p.PaneWidth(&width)
			}, 300, 100)
			defer h.Close()
			preview.Set(245)
			h.Frame()
			if width != 245 {
				t.Errorf("preview width=%v want 245", width)
			}
			p.Refresh()
			h.Frame()
			if math.Float32bits(width) != math.Float32bits(initial) || math.Float32bits(preview.Peek()) != math.Float32bits(initial) {
				t.Fatalf("cancel width=%v preview=%v", width, preview.Peek())
			}
			preview.Set(260)
			h.Frame()
			commit(260)
			p.Refresh()
			h.Frame()
			if width != 260 || preview.Peek() != 260 {
				t.Fatalf("commit width=%v preview=%v", width, preview.Peek())
			}
			internaltest.AssertClean(t, h)
		})
	}
}

func TestPromoteButtonPressAndIdle(t *testing.T) {
	ui.TakeTurn(t)
	disabled := ui.NewSignal(true)
	clicks := 0
	var btn ui.Element
	h := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
			label := func() string { return "Promote" }
			btn = panelchrome.RenderPromoteTabIconButton("promote", label, label, true, func() { clicks++ })
		})
	}, 300, 100)
	defer h.Close()
	h.Frame()
	h.Frame()
	if h.FrameRequested() || h.Timers() != 0 {
		t.Errorf("disabled: requested=%t timers=%d", h.FrameRequested(), h.Timers())
	}
	disabled.Set(false)
	h.Frame()
	pt := btn.Bounds().Center()
	h.Press(pt, 0)
	disabled.Set(true)
	h.Frame()
	h.Frame()
	disabled.Set(false)
	h.Frame()
	h.Release(pt)
	h.Press(pt, 0)
	h.PressButton(pt, 1, 1)
	h.ReleaseButton(pt, 1)
	h.Release(pt)
	if clicks != 0 {
		t.Fatalf("interrupted clicks=%d", clicks)
	}
	h.ClickAt(pt)
	if clicks != 1 {
		t.Fatalf("normal clicks=%d", clicks)
	}
	internaltest.AssertClean(t, h)
}

func TestPromoteButtonOptionalTooltip(t *testing.T) {
	for name, sheen := range map[string]bool{"plain": false, "sheen": true} {
		t.Run(name, func(t *testing.T) {
			ui.TakeTurn(t)
			label := ui.NewSignal("Promote")
			tip := ui.NewSignal("")
			clicks := 0
			h := ui.NewTester(func() {
				theme.Adopt(ui.NewSignal(theme.AppearanceLight))
				ui.Row().Children(func() {
					panelchrome.RenderPromoteTabIconButton("plain", label.Get, nil, sheen, func() { clicks++ })
					panelchrome.RenderPromoteTabIconButton("live", func() string { return "Open" }, tip.Get, sheen, func() { clicks++ })
				})
			}, 300, 100)
			defer h.Close()
			check := func(name, want string) {
				t.Helper()
				info, ok := h.AccessByRole(ui.RoleButton, name)
				if !ok || info.Bounds.W <= 0 || info.Bounds.H <= 0 || info.Description != want {
					t.Fatalf("button %q found=%t bounds=%v tooltip=%q, want %q", name, ok, info.Bounds, info.Description, want)
				}
				h.ClickAt(info.Bounds.Center())
			}
			check("Promote", "")
			check("Open", "")
			label.Set("Promote tab")
			tip.Set("Open in tab")
			h.Frame()
			check("Promote tab", "")
			check("Open", "Open in tab")
			tip.Set("")
			h.Frame()
			check("Open", "")
			if clicks != 5 {
				t.Fatalf("clicks=%d, want 5", clicks)
			}
			internaltest.AssertClean(t, h)
		})
	}
}

func TestRefreshAndControlEditInOneEvent(t *testing.T) {
	for _, order := range []string{"control first", "refresh first"} {
		for _, external := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/host=%t", order, external), func(t *testing.T) {
				ui.TakeTurn(t)
				var p panelchrome.Updates
				field := "initial"
				var value *ui.Signal[string]
				var flag bool
				var selected *ui.Signal[bool]
				changes := 0
				tt := ui.NewTester(func() {
					value = p.BindString(&field, func() { changes++ })
					selected = p.BindBool(&flag)
					edit := func() { value.Set("draft"); selected.Set(true) }
					ui.Button("Update").OnClick(func() {
						if order == "control first" {
							edit()
						}
						if external {
							field = "host"
						}
						p.Refresh()
						if order == "refresh first" {
							edit()
						}
					})
				}, 160, 100)
				defer tt.Close()
				if err := tt.Click("Update"); err != nil {
					t.Fatal(err)
				}
				want, n := "draft", 1
				if external {
					want, n = "host", 0
				}
				if value.Peek() != want || field != want || changes != n {
					t.Errorf("signal=%q field=%q changes=%d, want %q and %d changes", value.Peek(), field, changes, want, n)
				}
				if !selected.Peek() || !flag {
					t.Error("refresh discarded an unrelated boolean edit")
				}
				field = "next"
				flag = false
				p.Refresh()
				tt.Frame()
				if value.Peek() != "next" || selected.Peek() || changes != n {
					t.Error("external refresh failed or triggered notification")
				}
				internaltest.AssertClean(t, tt)
			})
		}
	}
}

func TestPromoteSheenUsesLocalDirection(t *testing.T) {
	ui.TakeTurn(t)
	var btn ui.Element
	render := func(window, local ui.Direction, at time.Duration) []byte {
		tt := ui.NewTesterWith(func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceLight))
			scope := ui.Box().Direction(local).Style(s.Size(48), s.Align(s.Center), s.Justify(s.Center))
			scope.Children(func() {
				btn = panelchrome.RenderPromoteTabIconButton("promote", func() string { return "Promote" }, nil, true, func() {})
			})
		}, 48, 48, ui.TesterOptions{Now: time.Unix(0, int64(at))})
		defer tt.Close()
		tt.SetDirection(window)
		tt.Frame()
		tt.Frame()
		if btn.Bounds().W <= 0 {
			t.Fatal("button not laid out")
		}
		internaltest.AssertClean(t, tt)
		return tt.Image().Pix
	}
	for _, at := range []time.Duration{170 * time.Millisecond, 460 * time.Millisecond} {
		ltr := render(ui.LeftToRight, ui.LeftToRight, at)
		rtl := render(ui.RightToLeft, ui.RightToLeft, at)
		if bytes.Equal(ltr, rtl) {
			t.Fatal("test did not sample the moving highlight")
		}
		if !bytes.Equal(ltr, render(ui.RightToLeft, ui.LeftToRight, at)) || !bytes.Equal(rtl, render(ui.LeftToRight, ui.RightToLeft, at)) {
			t.Errorf("highlight followed window at %v", at)
		}
	}
}

func TestBindClickWithEnterIgnoresRepeatedEnter(t *testing.T) {
	ui.TakeTurn(t)
	clicks := 0
	var btn ui.Element
	tt := ui.NewTester(func() {
		btn = panelchrome.BindClickWithEnter(ui.Button("Run"), func() { clicks++ })
	}, 160, 60)
	defer tt.Close()

	btn.Focus()
	tt.Frame()
	tt.KeyPress(0, ui.KeyEnter)
	tt.KeyRepeat(0, ui.KeyEnter)
	tt.KeyRepeat(0, ui.KeyEnter)
	tt.KeyRelease(0, ui.KeyEnter)
	if clicks != 1 {
		t.Fatalf("BindClickWithEnter clicks after press + 2 repeats = %d, want 1", clicks)
	}
	internaltest.AssertClean(t, tt)
}

func TestUpdatesPaneWidthRollsBackMultiplePanes(t *testing.T) {
	ui.TakeTurn(t)
	leftW, rightW := float32(200), float32(300)
	var p panelchrome.Updates
	var leftPreview, rightPreview *ui.Signal[float32]
	tt := ui.NewTester(func() {
		leftPreview, _ = p.PaneWidth(&leftW)
		rightPreview, _ = p.PaneWidth(&rightW)
	}, 300, 100)
	defer tt.Close()

	leftPreview.Set(250)
	rightPreview.Set(340)
	tt.Frame()
	if leftW != 250 || rightW != 340 {
		t.Fatalf("preview widths = (%v, %v), want (250, 340)", leftW, rightW)
	}

	p.Refresh()
	tt.Frame()
	if leftW != 200 || rightW != 300 || leftPreview.Peek() != 200 || rightPreview.Peek() != 300 {
		t.Fatalf("after Refresh: widths=(%v, %v) previews=(%v, %v), want (200, 300)",
			leftW, rightW, leftPreview.Peek(), rightPreview.Peek())
	}
	internaltest.AssertClean(t, tt)
}

func TestUpdatesPaneWidthSharedPointerConvergesInSingleRefresh(t *testing.T) {
	t.Run("single preview B reverts all bindings", func(t *testing.T) {
		ui.TakeTurn(t)
		sharedW, otherW := float32(100), float32(80)
		var p panelchrome.Updates
		var previewA, previewB, previewC *ui.Signal[float32]
		tt := ui.NewTester(func() {
			previewA, _ = p.PaneWidth(&sharedW)
			previewB, _ = p.PaneWidth(&sharedW)
			previewC, _ = p.PaneWidth(&otherW)
		}, 300, 100)
		defer tt.Close()

		previewB.Set(160)
		tt.Frame()
		if sharedW != 160 {
			t.Fatalf("previewB did not update sharedW: got %v, want 160", sharedW)
		}

		p.Refresh()
		tt.Frame()
		if sharedW != 100 || previewA.Peek() != 100 || previewB.Peek() != 100 || otherW != 80 || previewC.Peek() != 80 {
			t.Fatalf("single Refresh diverged: sharedW=%v A=%v B=%v otherW=%v C=%v, want (100,100,100,80,80)",
				sharedW, previewA.Peek(), previewB.Peek(), otherW, previewC.Peek())
		}
		internaltest.AssertClean(t, tt)
	})

	t.Run("interleaved A then B preview reverts cleanly", func(t *testing.T) {
		ui.TakeTurn(t)
		w := float32(100)
		var p panelchrome.Updates
		var a, b *ui.Signal[float32]
		tt := ui.NewTester(func() {
			a, _ = p.PaneWidth(&w)
			b, _ = p.PaneWidth(&w)
		}, 300, 100)
		defer tt.Close()

		a.Set(140)
		tt.Frame()
		b.Set(160)
		tt.Frame()
		p.Refresh()
		tt.Frame()
		if w != 100 || a.Peek() != 100 || b.Peek() != 100 {
			t.Fatalf("A(140)->B(160)->Refresh = (%v,%v,%v), want (100,100,100)", w, a.Peek(), b.Peek())
		}
		internaltest.AssertClean(t, tt)
	})

	t.Run("interleaved B then A preview reverts cleanly", func(t *testing.T) {
		ui.TakeTurn(t)
		w := float32(100)
		var p panelchrome.Updates
		var a, b *ui.Signal[float32]
		tt := ui.NewTester(func() {
			a, _ = p.PaneWidth(&w)
			b, _ = p.PaneWidth(&w)
		}, 300, 100)
		defer tt.Close()

		b.Set(160)
		tt.Frame()
		a.Set(140)
		tt.Frame()
		p.Refresh()
		tt.Frame()
		if w != 100 || a.Peek() != 100 || b.Peek() != 100 {
			t.Fatalf("B(160)->A(140)->Refresh = (%v,%v,%v), want (100,100,100)", w, a.Peek(), b.Peek())
		}
		internaltest.AssertClean(t, tt)
	})

	t.Run("same-value commit on A clears B rollback ownership", func(t *testing.T) {
		ui.TakeTurn(t)
		w := float32(100)
		var p panelchrome.Updates
		var a, b *ui.Signal[float32]
		var commitA func(float32)
		tt := ui.NewTester(func() {
			a, commitA = p.PaneWidth(&w)
			b, _ = p.PaneWidth(&w)
		}, 300, 100)
		defer tt.Close()

		b.Set(160)
		tt.Frame()
		commitA(160)
		tt.Frame()
		p.Refresh()
		tt.Frame()
		if w != 160 || a.Peek() != 160 || b.Peek() != 160 {
			t.Fatalf("B(160)->commitA(160)->Refresh = (%v,%v,%v), want (160,160,160)", w, a.Peek(), b.Peek())
		}
		internaltest.AssertClean(t, tt)
	})

	t.Run("external mutation and reentrant Refresh stay converged", func(t *testing.T) {
		ui.TakeTurn(t)
		w := float32(100)
		var p panelchrome.Updates
		var a, b *ui.Signal[float32]
		reentered := 0
		tt := ui.NewTester(func() {
			a, _ = p.PaneWidth(&w)
			b, _ = p.PaneWidth(&w)
			ui.Watch(b.Get, func(v, prev float32) {
				if prev == 160 && v == 100 && reentered == 0 {
					reentered++
					p.Refresh()
				}
			})
		}, 300, 100)
		defer tt.Close()

		b.Set(160)
		tt.Frame()
		p.Refresh()
		tt.Frame()
		if w != 100 || a.Peek() != 100 || b.Peek() != 100 || reentered != 1 {
			t.Fatalf("reentrant Refresh: w=%v A=%v B=%v reentered=%d", w, a.Peek(), b.Peek(), reentered)
		}

		w = 130
		p.Refresh()
		tt.Frame()
		if w != 130 || a.Peek() != 130 || b.Peek() != 130 {
			t.Fatalf("external edit 130: w=%v A=%v B=%v", w, a.Peek(), b.Peek())
		}
		internaltest.AssertClean(t, tt)
	})

	t.Run("unmounting dragging peer allows surviving binding to drag without Refresh", func(t *testing.T) {
		ui.TakeTurn(t)
		w, otherW := float32(100), float32(80)
		showA, showB := ui.NewSignal(true), ui.NewSignal(true)
		var p panelchrome.Updates
		var a, b, c *ui.Signal[float32]
		tt := ui.NewTester(func() {
			ui.Show(showA, func() { a, _ = p.PaneWidth(&w) })
			ui.Show(showB, func() { b, _ = p.PaneWidth(&w) })
			c, _ = p.PaneWidth(&otherW)
		}, 300, 100)
		defer tt.Close()

		// Keep an unrelated field mid-drag while the shared field's owner unmounts.
		c.Set(120)
		b.Set(160)
		tt.Frame()
		showB.Set(false)
		tt.Frame()
		if w != 100 || a.Peek() != 100 || otherW != 120 || c.Peek() != 120 {
			t.Fatalf("after B unmount: w=%v A=%v otherW=%v C=%v, want (100,100,120,120)",
				w, a.Peek(), otherW, c.Peek())
		}

		a.Set(180)
		tt.Frame()
		tt.Frame()
		if w != 180 || a.Peek() != 180 || otherW != 120 || c.Peek() != 120 {
			t.Fatalf("after A(180) without Refresh: w=%v A=%v otherW=%v C=%v, want (180,180,120,120)",
				w, a.Peek(), otherW, c.Peek())
		}
		internaltest.AssertClean(t, tt)
	})

	t.Run("interleaved A then B then unmount B calibrates A and allows next drag", func(t *testing.T) {
		ui.TakeTurn(t)
		w := float32(100)
		showA, showB := ui.NewSignal(true), ui.NewSignal(true)
		var p panelchrome.Updates
		var a, b *ui.Signal[float32]
		tt := ui.NewTester(func() {
			ui.Show(showA, func() { a, _ = p.PaneWidth(&w) })
			ui.Show(showB, func() { b, _ = p.PaneWidth(&w) })
		}, 300, 100)
		defer tt.Close()

		a.Set(140)
		tt.Frame()
		b.Set(160)
		tt.Frame()
		showB.Set(false)
		tt.Frame()
		if w != 100 || a.Peek() != 100 {
			t.Fatalf("after A(140)->B(160)->unmount B: w=%v A=%v, want (100,100)", w, a.Peek())
		}

		a.Set(180)
		tt.Frame()
		tt.Frame()
		if w != 180 || a.Peek() != 180 {
			t.Fatalf("after A(180) without Refresh: w=%v A=%v, want (180,180)", w, a.Peek())
		}
		internaltest.AssertClean(t, tt)
	})

	t.Run("unmounting non-dragging peer keeps active drag writable", func(t *testing.T) {
		ui.TakeTurn(t)
		w := float32(100)
		showA, showB := ui.NewSignal(true), ui.NewSignal(true)
		var p panelchrome.Updates
		var b *ui.Signal[float32]
		tt := ui.NewTester(func() {
			ui.Show(showA, func() { _, _ = p.PaneWidth(&w) })
			ui.Show(showB, func() { b, _ = p.PaneWidth(&w) })
		}, 300, 100)
		defer tt.Close()

		b.Set(160)
		tt.Frame()
		showA.Set(false)
		tt.Frame()
		if w != 160 || b.Peek() != 160 {
			t.Fatalf("unmounting non-dragging A altered drag: w=%v B=%v, want (160,160)", w, b.Peek())
		}
		b.Set(170)
		tt.Frame()
		if w != 170 || b.Peek() != 170 {
			t.Fatalf("continuing drag on B after A unmount: w=%v B=%v, want (170,170)", w, b.Peek())
		}
		internaltest.AssertClean(t, tt)
	})

	t.Run("unmounting dragging peer preserves external host edit until Refresh", func(t *testing.T) {
		ui.TakeTurn(t)
		w := float32(100)
		showA, showB := ui.NewSignal(true), ui.NewSignal(true)
		var p panelchrome.Updates
		var a, b *ui.Signal[float32]
		tt := ui.NewTester(func() {
			ui.Show(showA, func() { a, _ = p.PaneWidth(&w) })
			ui.Show(showB, func() { b, _ = p.PaneWidth(&w) })
		}, 300, 100)
		defer tt.Close()

		b.Set(160)
		tt.Frame()
		w = 130
		showB.Set(false)
		tt.Frame()
		if w != 130 {
			t.Fatalf("unmount overwrote external edit: w=%v, want 130", w)
		}
		a.Set(180)
		tt.Frame()
		if w != 130 {
			t.Fatalf("surviving drag overwrote unrefreshed external edit: w=%v, want 130", w)
		}
		p.Refresh()
		tt.Frame()
		if w != 130 || a.Peek() != 130 {
			t.Fatalf("after Refresh: w=%v A=%v, want (130,130)", w, a.Peek())
		}
		internaltest.AssertClean(t, tt)
	})
}
