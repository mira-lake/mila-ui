package seamdivider_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSeamDividerWindowHiddenPreservesFocusAndBlocksInput(t *testing.T) {
	ui.TakeTurn(t)
	width := ui.NewSignal(float32(200))
	var commits []float32
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Box().Style(s.Size(s.Fill)).Children(func() {
			seamdivider.Render(seamdivider.Options{
				Key: "pane",
				Read: func() seamdivider.Spec {
					w := width.Get()
					return seamdivider.Spec{
						Label:   "Split",
						Visible: true,
						SeamX:   w,
						Sign:    1,
						Width:   width,
						Shown:   w,
						DragMin: 120,
						DragMax: 420,
						OnCommit: func(v float32) {
							commits = append(commits, v)
						},
					}
				},
			})
		})
	}, 600, 300)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	if err := tt.Focus("Split"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Split") {
		t.Fatal("expected splitter handle to hold focus before hiding window")
	}

	tt.SetWindowHidden(true)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	if width.Peek() != 200 || len(commits) != 0 {
		t.Fatalf("hidden window accepted key resize: width=%v commits=%v", width.Peek(), commits)
	}

	tt.SetWindowHidden(false)
	tt.Frame()
	if !tt.Focused("Split") {
		t.Fatal("temporary WindowHidden(true)->(false) stripped keyboard focus from splitter handle")
	}

	tt.Key(0, ui.KeyRight)
	if width.Peek() != 210 || len(commits) != 1 || commits[0] != 210 {
		t.Fatalf("splitter did not resume keyboard resize after window restore: width=%v commits=%v", width.Peek(), commits)
	}
}

func TestSeamDividerSingularTransformEnabledAndDisabled(t *testing.T) {
	ui.TakeTurn(t)
	width := ui.NewSignal(float32(240))
	disabled := ui.NewSignal(false)
	var commits []float32
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Box().Style(s.Size(s.Fill), s.Skew(45, 45)).Disabled(disabled).Children(func() {
			seamdivider.Render(seamdivider.Options{
				Key: "singular-pane",
				Read: func() seamdivider.Spec {
					w := width.Get()
					return seamdivider.Spec{
						Label:   "Singular Split",
						Visible: true,
						SeamX:   w,
						Sign:    1,
						Width:   width,
						Shown:   w,
						DragMin: 120,
						DragMax: 420,
						OnCommit: func(v float32) {
							commits = append(commits, v)
						},
					}
				},
			})
		})
	}, 600, 300)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	if err := tt.Focus("Singular Split"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if width.Peek() != 250 || len(commits) != 1 || commits[0] != 250 {
		t.Fatalf("enabled splitter under singular transform blocked KeyRight resize: width=%v commits=%v", width.Peek(), commits)
	}

	// Synchronous disablement under a singular transform must still block input.
	disabled.Set(true)
	tt.Key(0, ui.KeyRight)
	if width.Peek() != 250 || len(commits) != 1 {
		t.Fatalf("disabled splitter under singular transform allowed KeyRight resize: width=%v commits=%v", width.Peek(), commits)
	}
}

func TestSeamDividerNonFiniteSpecBoundsAndReset(t *testing.T) {
	t.Run("nan-shown-falls-back-without-corrupting-width", func(t *testing.T) {
		ui.TakeTurn(t)
		width := ui.NewSignal(float32(200))
		var commits []float32
		tt := ui.NewTester(func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceLight))
			ui.Box().Style(s.Size(s.Fill)).Children(func() {
				seamdivider.Render(seamdivider.Options{
					Key: "nan-shown",
					Read: func() seamdivider.Spec {
						return seamdivider.Spec{
							Label:   "NaN Shown",
							Visible: true,
							SeamX:   200,
							Sign:    1,
							Width:   width,
							Shown:   float32(math.NaN()),
							DragMin: 120,
							DragMax: 420,
							OnCommit: func(v float32) {
								commits = append(commits, v)
							},
						}
					},
				})
			})
		}, 600, 300)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		if err := tt.Focus("NaN Shown"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyRight)
		got := width.Peek()
		if math.IsNaN(float64(got)) || math.IsInf(float64(got), 0) || got != 210 {
			t.Fatalf("KeyRight with NaN Shown wrote width=%v commits=%v, want 210", got, commits)
		}
		if len(commits) != 1 || commits[0] != 210 {
			t.Fatalf("unexpected commits=%v, want [210]", commits)
		}
		a, ok := tt.AccessByRole(ui.RoleSplitter, "NaN Shown")
		if !ok || math.IsNaN(a.Now) || math.IsInf(a.Now, 0) {
			t.Fatalf("splitter accessible Now is non-finite: ok=%v now=%v", ok, a.Now)
		}
	})

	t.Run("non-finite-bounds-and-reset-stay-finite", func(t *testing.T) {
		ui.TakeTurn(t)
		width := ui.NewSignal(float32(0))
		dragMin := ui.NewSignal(float32(math.NaN()))
		dragMax := ui.NewSignal(float32(math.Inf(1)))
		var commits []float32
		tt := ui.NewTester(func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceLight))
			ui.Box().Style(s.Size(s.Fill)).Children(func() {
				seamdivider.Render(seamdivider.Options{
					Key: "nan-bounds",
					Read: func() seamdivider.Spec {
						return seamdivider.Spec{
							Label:        "NonFinite Bounds",
							Visible:      true,
							SeamX:        float32(math.NaN()),
							Sign:         1,
							Width:        width,
							Shown:        float32(math.Inf(1)),
							Reset:        200,
							DefaultWidth: float32(math.Inf(1)),
							DragMin:      dragMin.Get(),
							DragMax:      dragMax.Get(),
							MinBound:     float32(math.NaN()),
							StaticMax:    float32(math.NaN()),
							OnCommit: func(v float32) {
								commits = append(commits, v)
							},
						}
					},
				})
			})
		}, 600, 300)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		if err := tt.Focus("NonFinite Bounds"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnd)
		if got := width.Peek(); math.IsNaN(float64(got)) || math.IsInf(float64(got), 0) {
			t.Fatalf("KeyEnd with non-finite DragMax wrote width=%v", got)
		}
		tt.Key(0, ui.KeyEnter)
		if got := width.Peek(); math.IsNaN(float64(got)) || math.IsInf(float64(got), 0) || got != 200 {
			t.Fatalf("KeyEnter reset with non-finite bounds/DefaultWidth wrote width=%v commits=%v, want 200", got, commits)
		}
		a, ok := tt.AccessByRole(ui.RoleSplitter, "NonFinite Bounds")
		if !ok || math.IsNaN(a.Min) || math.IsInf(a.Min, 0) || math.IsNaN(a.Max) || math.IsInf(a.Max, 0) || math.IsNaN(a.Now) || math.IsInf(a.Now, 0) {
			t.Fatalf("accessible range has non-finite value: ok=%v min=%v max=%v now=%v", ok, a.Min, a.Max, a.Now)
		}
	})
}

func TestSeamDividerWindowHiddenClickDoesNotStealFocus(t *testing.T) {
	ui.TakeTurn(t)
	width := ui.NewSignal(float32(200))
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Box().Style(s.Size(s.Fill)).Children(func() {
			ui.Button("Other").Style(s.Position(s.Absolute), s.Left(12), s.Top(12))
			seamdivider.Render(seamdivider.Options{
				Key: "pane",
				Read: func() seamdivider.Spec {
					w := width.Get()
					return seamdivider.Spec{
						Label:   "Split",
						Visible: true,
						SeamX:   w,
						Sign:    1,
						Width:   width,
						Shown:   w,
						DragMin: 120,
						DragMax: 420,
					}
				},
			})
		})
	}, 600, 300)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	if err := tt.Focus("Other"); err != nil {
		t.Fatal(err)
	}
	rail, ok := tt.AccessByRole(ui.RoleSplitter, "Split")
	if !ok {
		t.Fatal("missing splitter")
	}
	pt := rail.Bounds.Center()

	tt.SetWindowHidden(true)
	tt.Frame()
	tt.Press(pt, 0)
	tt.Release(pt)
	tt.SetWindowHidden(false)
	tt.Frame()
	if !tt.Focused("Other") || tt.Focused("Split") {
		t.Fatalf("hidden-window press stole focus: Other=%v Split=%v", tt.Focused("Other"), tt.Focused("Split"))
	}

	// Visible click must still focus the splitter handle normally.
	tt.Press(pt, 0)
	tt.Release(pt)
	if !tt.Focused("Split") {
		t.Fatal("visible click did not focus splitter handle")
	}
}

func TestSeamDividerSameFrameReenableDoubleClickReset(t *testing.T) {
	ui.TakeTurn(t)
	width := ui.NewSignal(float32(200))
	disabled := ui.NewSignal(true)
	var commits []float32
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Box().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
			seamdivider.Render(seamdivider.Options{
				Key: "pane",
				Read: func() seamdivider.Spec {
					w := width.Get()
					return seamdivider.Spec{
						Label:        "Split",
						Visible:      true,
						SeamX:        w,
						Sign:         1,
						Width:        width,
						Shown:        w,
						Reset:        180,
						DefaultWidth: 180,
						DragMin:      120,
						DragMax:      420,
						MinBound:     120,
						StaticMax:    420,
						OnCommit: func(v float32) {
							commits = append(commits, v)
						},
					}
				},
			})
		})
	}, 600, 300)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	rail, ok := tt.AccessByRole(ui.RoleSplitter, "Split")
	if !ok {
		t.Fatal("missing splitter")
	}
	pt := rail.Bounds.Center()

	// Re-enable ancestor and immediately double-click without an intervening Frame.
	disabled.Set(false)
	ui.Flush()
	tt.PressButton(pt, 0, 2)
	tt.Release(pt)
	if width.Peek() != 180 || len(commits) != 1 || commits[0] != 180 {
		t.Fatalf("same-frame re-enabled double-click reset failed: width=%v commits=%v, want 180", width.Peek(), commits)
	}

	// Now paint enabled, then synchronously disable without Frame; double-click must be rejected.
	width.Set(240)
	tt.Frame()
	rail, ok = tt.AccessByRole(ui.RoleSplitter, "Split")
	if !ok {
		t.Fatal("missing splitter after width update")
	}
	pt = rail.Bounds.Center()
	disabled.Set(true)
	ui.Flush()
	tt.PressButton(pt, 0, 2)
	tt.Release(pt)
	if width.Peek() != 240 || len(commits) != 1 {
		t.Fatalf("same-frame disabled double-click reset was not blocked: width=%v commits=%v", width.Peek(), commits)
	}
}

func TestSeamDividerSameFrameReenableFirstDragAndDisableRollback(t *testing.T) {
	t.Run("same-frame-reenable-first-drag-commits", func(t *testing.T) {
		ui.TakeTurn(t)
		width := ui.NewSignal(float32(200))
		disabled := ui.NewSignal(true)
		var commits []float32
		tt := ui.NewTester(func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceLight))
			ui.Box().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
				seamdivider.Render(seamdivider.Options{
					Key: "pane",
					Read: func() seamdivider.Spec {
						w := width.Get()
						return seamdivider.Spec{
							Label:   "Split",
							Visible: true,
							SeamX:   w,
							Sign:    1,
							Width:   width,
							Shown:   w,
							DragMin: 100,
							DragMax: 300,
							OnCommit: func(v float32) {
								commits = append(commits, v)
							},
						}
					},
				})
			})
		}, 600, 300)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		rail, ok := tt.AccessByRole(ui.RoleSplitter, "Split")
		if !ok {
			t.Fatal("missing splitter")
		}
		start := rail.Bounds.Center()
		end := ui.Point{X: start.X + 45, Y: start.Y}

		// Re-enable ancestor and start dragging immediately without an intervening Frame.
		disabled.Set(false)
		ui.Flush()
		tt.Press(start, 0)
		tt.MoveTo(end)
		if width.Peek() != 245 {
			t.Fatalf("same-frame re-enabled drag preview rolled back: width=%v, want 245", width.Peek())
		}
		tt.Release(end)
		if width.Peek() != 245 || len(commits) != 1 || commits[0] != 245 {
			t.Fatalf("same-frame re-enabled drag commit failed: width=%v commits=%v, want 245 [245]", width.Peek(), commits)
		}
	})

	t.Run("same-frame-disable-mid-drag-rolls-back", func(t *testing.T) {
		ui.TakeTurn(t)
		width := ui.NewSignal(float32(200))
		disabled := ui.NewSignal(false)
		var commits []float32
		tt := ui.NewTester(func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceLight))
			ui.Box().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
				seamdivider.Render(seamdivider.Options{
					Key: "pane",
					Read: func() seamdivider.Spec {
						w := width.Get()
						return seamdivider.Spec{
							Label:   "Split",
							Visible: true,
							SeamX:   w,
							Sign:    1,
							Width:   width,
							Shown:   w,
							DragMin: 100,
							DragMax: 300,
							OnCommit: func(v float32) {
								commits = append(commits, v)
							},
						}
					},
				})
			})
		}, 600, 300)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		rail, ok := tt.AccessByRole(ui.RoleSplitter, "Split")
		if !ok {
			t.Fatal("missing splitter")
		}
		start := rail.Bounds.Center()
		mid := ui.Point{X: start.X + 45, Y: start.Y}
		end := ui.Point{X: start.X + 60, Y: start.Y}

		tt.Press(start, 0)
		tt.MoveTo(mid)
		if width.Peek() != 245 {
			t.Fatalf("expected live preview 245 before disabling, got %v", width.Peek())
		}
		disabled.Set(true)
		ui.Flush()
		tt.MoveTo(end)
		tt.Release(end)
		if width.Peek() != 200 || len(commits) != 0 {
			t.Fatalf("same-frame disabled mid-drag did not roll back: width=%v commits=%v", width.Peek(), commits)
		}
	})
}

func TestSeamDividerNegativeAndInvertedBounds(t *testing.T) {
	t.Run("negative-drag-min-and-shown-clamp-non-negative", func(t *testing.T) {
		ui.TakeTurn(t)
		width := ui.NewSignal(float32(200))
		dragMin := ui.NewSignal(float32(-100))
		dragMax := ui.NewSignal(float32(300))
		var commits []float32
		tt := ui.NewTester(func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceLight))
			ui.Box().Style(s.Size(s.Fill)).Children(func() {
				seamdivider.Render(seamdivider.Options{
					Key: "neg-pane",
					Read: func() seamdivider.Spec {
						w := width.Get()
						return seamdivider.Spec{
							Label:   "Neg Split",
							Visible: true,
							SeamX:   200,
							Sign:    1,
							Width:   width,
							Shown:   w,
							DragMin: dragMin.Get(),
							DragMax: dragMax.Get(),
							OnCommit: func(v float32) {
								commits = append(commits, v)
							},
						}
					},
				})
			})
		}, 600, 300)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		if err := tt.Focus("Neg Split"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyHome)
		if width.Peek() != 0 || len(commits) != 1 || commits[0] != 0 {
			t.Fatalf("KeyHome with negative DragMin wrote width=%v commits=%v, want 0", width.Peek(), commits)
		}

		// Negative Width/Shown with positive bounds must fall back cleanly in Range.
		width.Set(-100)
		dragMin.Set(100)
		tt.Frame()
		a, ok := tt.AccessByRole(ui.RoleSplitter, "Neg Split")
		if !ok || a.Min != 100 || a.Max != 300 || a.Now != 100 {
			t.Fatalf("negative Shown accessible range = (min=%v max=%v now=%v), want (100, 300, 100)", a.Min, a.Max, a.Now)
		}
	})

	t.Run("inverted-bounds-and-static-max-below-min-bound", func(t *testing.T) {
		ui.TakeTurn(t)
		width := ui.NewSignal(float32(250))
		var commits []float32
		tt := ui.NewTester(func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceLight))
			ui.Box().Style(s.Size(s.Fill)).Children(func() {
				seamdivider.Render(seamdivider.Options{
					Key: "inv-pane",
					Read: func() seamdivider.Spec {
						return seamdivider.Spec{
							Label:     "Inverted Split",
							Visible:   true,
							SeamX:     200,
							Sign:      1,
							Width:     width,
							Shown:     200,
							Reset:     200,
							DragMin:   300,
							DragMax:   100,
							MinBound:  180,
							StaticMax: 120,
							OnCommit: func(v float32) {
								commits = append(commits, v)
							},
						}
					},
				})
			})
		}, 600, 300)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		a, ok := tt.AccessByRole(ui.RoleSplitter, "Inverted Split")
		if !ok || a.Min != 300 || a.Max != 300 || a.Now != 300 {
			t.Fatalf("inverted bounds accessible range = (min=%v max=%v now=%v), want (300, 300, 300)", a.Min, a.Max, a.Now)
		}

		if err := tt.Focus("Inverted Split"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnter)
		if width.Peek() != 180 || len(commits) != 1 || commits[0] != 180 {
			t.Fatalf("reset with StaticMax < MinBound wrote width=%v commits=%v, want 180", width.Peek(), commits)
		}
	})
}
