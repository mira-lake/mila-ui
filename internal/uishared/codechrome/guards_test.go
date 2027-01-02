package codechrome_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSearchFindBarBlocksHiddenWindowAndSafeFocusReturn(t *testing.T) {
	ui.TakeTurn(t)
	query := ui.NewSignal("match")
	count := ui.NewSignal(3)
	active := ui.NewSignal(1)
	var nextCalls, prevCalls, closeCalls int
	var field *ui.TextInputElement

	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			codechrome.SearchFindBar(codechrome.SearchFindBarOptions{
				Query:     query,
				Count:     count.Get,
				Active:    active.Get,
				AutoFocus: true,
				OnNext:    func() { nextCalls++ },
				OnPrev:    func() { prevCalls++ },
				OnClose:   func() { closeCalls++ },
				OnFieldMount: func(f *ui.TextInputElement) {
					field = f
				},
			})
		})
	}, 360, 120)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})
	tt.SetLocale("en")
	tt.Frame()

	if field == nil || !ui.Untrack(field.Focused) {
		t.Fatal("expected AutoFocus to focus search field")
	}

	// Keys and button clicks while the window is hidden must not execute callbacks.
	nextBtn, ok := tt.AccessByRole(ui.RoleButton, "Next match")
	if !ok {
		t.Fatal("missing Next match button")
	}
	closeBtn, ok := tt.AccessByRole(ui.RoleButton, "Close find")
	if !ok {
		t.Fatal("missing Close find button")
	}

	tt.SetWindowHidden(true)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Key(0, ui.KeyEscape)
	tt.Press(nextBtn.Bounds.Center(), 0)
	tt.Release(nextBtn.Bounds.Center())
	tt.Press(closeBtn.Bounds.Center(), 0)
	tt.Release(closeBtn.Bounds.Center())
	if nextCalls != 0 || prevCalls != 0 || closeCalls != 0 {
		t.Fatalf("SearchFindBar executed actions while WindowHidden=true: next=%d prev=%d close=%d", nextCalls, prevCalls, closeCalls)
	}

	// Restoring window visibility allows normal keyboard navigation again.
	tt.SetWindowHidden(false)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Key(ui.Shift, ui.KeyEnter)
	if nextCalls != 1 || prevCalls != 1 {
		t.Fatalf("SearchFindBar failed to resume navigation after window restore: next=%d prev=%d", nextCalls, prevCalls)
	}

	// Moving focus to a step button then hiding the window must not shift focus back while hidden.
	if err := tt.Focus("Next match"); err != nil {
		t.Fatal(err)
	}
	tt.SetWindowHidden(true)
	tt.Frame()
	count.Set(0)
	tt.Frame()
	if ui.Untrack(field.Focused) {
		t.Fatal("step button focus return moved focus while WindowHidden=true")
	}

	// When visible, disabling a focused step button returns focus to the search field.
	tt.SetWindowHidden(false)
	count.Set(3)
	tt.Frame()
	if err := tt.Focus("Next match"); err != nil {
		t.Fatal(err)
	}
	count.Set(0)
	tt.Frame()
	if !ui.Untrack(field.Focused) {
		t.Fatal("disabling focused step button while visible did not return focus to search field")
	}
}

func TestEditorFontAndLineHeightNonFiniteFallback(t *testing.T) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))

	for _, size := range []float32{nan, posInf, negInf, 0, -4} {
		got := codechrome.EditorFont(editor.Font{Size: size})
		if got.Size != 13 {
			t.Errorf("EditorFont(Size: %v).Size = %v, want 13", size, got.Size)
		}
	}

	for _, tc := range []struct {
		name              string
		fontSize, lh, scl float32
	}{
		{"inf-font-size", posInf, 1.5, 1},
		{"nan-font-size", nan, 1.5, 1},
		{"inf-line-height", 13, posInf, 1},
		{"nan-line-height", 13, nan, 1},
		{"inf-scale", 13, 1.5, posInf},
		{"nan-scale", 13, 1.5, nan},
		{"neg-inf-scale", 13, 1.5, negInf},
	} {
		got := codechrome.LineHeight(editor.Font{Size: tc.fontSize}, tc.lh, tc.scl)
		if math.IsNaN(float64(got)) || math.IsInf(float64(got), 0) || got != 20 {
			t.Errorf("LineHeight(%s) = %v, want 20", tc.name, got)
		}
	}
}

func TestCompositionGuardWatchReadOnlyNilSafe(t *testing.T) {
	ui.TakeTurn(t)
	st := editor.State{Buffer: editor.NewBuffer("hello")}
	var guard codechrome.CompositionGuard
	var nilGuard *codechrome.CompositionGuard

	tt := ui.NewTester(func() {
		nilGuard.WatchReadOnly(&st, func() bool { return false })
		guard.WatchReadOnly(nil, func() bool { return false })
		guard.WatchReadOnly(&st, nil)
		ui.Box().Style(s.Size(40, 40))
	}, 120, 80)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})
}

func TestSearchFindBarCrossHiddenGestureMatrix(t *testing.T) {
	for _, target := range []string{"Close find", "Next match"} {
		t.Run(target, func(t *testing.T) {
			ui.TakeTurn(t)
			query := ui.NewSignal("match")
			count := ui.NewSignal(3)
			active := ui.NewSignal(1)
			var nextCalls, closeCalls int

			tt := ui.NewTester(func() {
				theme.Adopt(ui.NewSignal(theme.AppearanceLight))
				ui.Column().Style(s.Size(s.Fill)).Children(func() {
					codechrome.SearchFindBar(codechrome.SearchFindBarOptions{
						Query:       query,
						CaptureStep: func() func() bool { return func() bool { return true } },
						Count:       count.Get,
						Active:      active.Get,
						OnNext:      func() { nextCalls++ },
						OnClose:     func() { closeCalls++ },
					})
				})
			}, 360, 120)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})
			tt.SetLocale("en")
			tt.Frame()

			btn, ok := tt.AccessByRole(ui.RoleButton, target)
			if !ok {
				t.Fatalf("missing button %q", target)
			}
			pt := btn.Bounds.Center()
			calls := func() int {
				if target == "Close find" {
					return closeCalls
				}
				return nextCalls
			}

			// 1. Normal visible press and release.
			tt.Press(pt, 0)
			tt.Release(pt)
			if got := calls(); got != 1 {
				t.Fatalf("%s normal click: calls=%d, want 1", target, got)
			}

			// 2. Pressed while hidden, released after window becomes visible.
			tt.SetWindowHidden(true)
			tt.Frame()
			tt.Press(pt, 0)
			tt.SetWindowHidden(false)
			tt.Frame()
			tt.Release(pt)
			if got := calls(); got != 1 {
				t.Fatalf("%s hidden-press/visible-release: calls=%d, want 1", target, got)
			}

			// 3. Pressed while visible, window hides and returns before release.
			tt.Press(pt, 0)
			tt.SetWindowHidden(true)
			tt.Frame()
			tt.SetWindowHidden(false)
			tt.Frame()
			tt.Release(pt)
			if got := calls(); got != 1 {
				t.Fatalf("%s visible-press/hide/show/release: calls=%d, want 1", target, got)
			}

			// 4. Pressed and released while hidden.
			tt.SetWindowHidden(true)
			tt.Frame()
			tt.Press(pt, 0)
			tt.Release(pt)
			tt.SetWindowHidden(false)
			tt.Frame()
			if got := calls(); got != 1 {
				t.Fatalf("%s fully-hidden click: calls=%d, want 1", target, got)
			}

			// 5. Focused Space press held across hide/show must not activate on key up.
			if err := tt.Focus(target); err != nil {
				t.Fatal(err)
			}
			tt.KeyPress(0, ui.KeySpace)
			tt.SetWindowHidden(true)
			tt.Frame()
			tt.SetWindowHidden(false)
			tt.Frame()
			tt.KeyRelease(0, ui.KeySpace)
			if got := calls(); got != 1 {
				t.Fatalf("%s cross-hidden Space release: calls=%d, want 1", target, got)
			}
		})
	}
}

func TestSearchFindBarAutoFocusHiddenWindowPreservesFocus(t *testing.T) {
	ui.TakeTurn(t)
	showFind := ui.NewSignal(false)
	count := ui.NewSignal(2)
	var field *ui.TextInputElement

	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			ui.Button("Other")
			ui.Show(showFind, func() {
				codechrome.SearchFindBar(codechrome.SearchFindBarOptions{
					Count:     count.Get,
					AutoFocus: true,
					OnFieldMount: func(f *ui.TextInputElement) {
						field = f
					},
				})
			})
		})
	}, 360, 160)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	if err := tt.Focus("Other"); err != nil {
		t.Fatal(err)
	}
	tt.SetWindowHidden(true)
	tt.Frame()
	showFind.Set(true)
	tt.Frame()
	if field == nil {
		t.Fatal("search field did not mount")
	}
	if !tt.Focused("Other") || ui.Untrack(field.Focused) {
		t.Fatalf("AutoFocus stole focus while WindowHidden=true: Other=%v field=%v", tt.Focused("Other"), ui.Untrack(field.Focused))
	}

	tt.SetWindowHidden(false)
	tt.Frame()
	if !tt.Focused("Other") || ui.Untrack(field.Focused) {
		t.Fatalf("focus did not remain on Other after window restore: Other=%v field=%v", tt.Focused("Other"), ui.Untrack(field.Focused))
	}
}
