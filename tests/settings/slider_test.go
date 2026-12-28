package settings_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSliderEditKeepsSettingsChromeOnCommittedValue(t *testing.T) {
	value := ui.NewSignal(60.0)
	var edit settings.SliderEdit
	var saves []float64

	h := testkit.New(t, func() {
		modified := ui.NewMemo(func() bool { return value.Get() != 60 })
		count := ui.NewMemo(func() int {
			if modified.Get() {
				return 1
			}
			return 0
		})
		ui.Button("Reset all").Disabled(func() bool { return !modified.Get() })
		settings.Section(settings.SectionOptions{
			Title:         prop.Str("General"),
			ModifiedCount: count.Get,
			ResetLabel:    prop.Str("Reset group"),
			OnReset:       func() { value.Set(60) },
		}, func(sc *settings.Scope) {
			sc.StackedRow(settings.StackedRowOptions{
				Title:      prop.Str("Budget"),
				Value:      func() string { return fmt.Sprintf("%.0f%%", edit.Preview(value.Get())) },
				Modified:   modified.Get,
				ResetLabel: prop.Str("Reset budget"),
				OnReset:    func() { value.Set(60) },
			}, func() {
				edit.ElasticSlider(value, 20, 100, slider.ElasticSliderOptions{
					Label:    prop.Str("Budget"),
					Step:     5,
					OnCommit: func() { saves = append(saves, value.Peek()) },
				})
			})
		})
	}, testkit.WithSize(600, 300), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	a, ok := h.AccessByRole(ui.RoleSlider, "Budget")
	if !ok {
		t.Fatal("missing budget slider")
	}
	r := a.Bounds
	x := func(v float32) float32 { return r.X + r.W*(v-20)/80 }
	y := r.Y + r.H/2

	check := func(live float32, committed float64, writes ...float64) {
		t.Helper()
		h.Frame()
		if value.Peek() != committed || !slices.Equal(saves, writes) || !h.HasText(fmt.Sprintf("%.0f%%", live)) {
			t.Fatalf("draft=%v, committed=%v, saves=%v, texts=%v", edit.Preview(value.Peek()), value.Peek(), saves, h.Texts())
		}
		_, row := h.AccessByRole(ui.RoleButton, "Budget · Reset budget")
		_, group := h.AccessByRole(ui.RoleButton, "Reset group")
		page, ok := h.AccessByRole(ui.RoleButton, "Reset all")
		mod := committed != 60
		if !ok || row != mod || group != mod || page.Disabled == mod {
			t.Fatalf("at preview %v and committed %v: reset row=%t group=%t page disabled=%t", live, committed, row, group, page.Disabled)
		}
	}

	h.Press(ui.Point{X: x(60), Y: y}, 0)
	for _, v := range []float32{75, 60, 45, 60, 80} {
		h.MoveTo(ui.Point{X: x(v), Y: y})
		check(v, 60)
	}
	h.Release(ui.Point{X: x(85), Y: y})
	check(85, 85, 85)
	h.Press(ui.Point{X: x(85), Y: y}, 0)
	for _, v := range []float32{60, 40, 80, 60} {
		h.MoveTo(ui.Point{X: x(v), Y: y})
		check(v, 85, 85)
	}
	h.Release(ui.Point{X: x(60), Y: y})
	check(60, 60, 85, 60)
	h.ClickAt(ui.Point{X: x(35), Y: y})
	check(35, 35, 85, 60, 35)
	h.Key(0, ui.KeyRight)
	check(40, 40, 85, 60, 35, 40)

	h.Press(ui.Point{X: x(90), Y: y}, 0)
	check(90, 40, 85, 60, 35, 40)
	value.Set(60)
	h.Frame()
	h.Release(ui.Point{X: x(95), Y: y})
	check(60, 60, 85, 60, 35, 40)
}

func TestSliderEditResetDraftAndSameValueExternalWrite(t *testing.T) {
	value := ui.NewSignal(60.0)
	var edit settings.SliderEdit
	commits, cancels := 0, 0

	h := testkit.New(t, func() {
		settings.StackedRow(settings.StackedRowOptions{
			Title: prop.Str("Budget"),
			Value: func() string { return fmt.Sprintf("%.0f%%", edit.Preview(value.Get())) },
		}, func() {
			edit.ElasticSlider(value, 20, 100, slider.ElasticSliderOptions{
				Label:    prop.Str("Budget"),
				Step:     5,
				OnCommit: func() { commits++ },
				OnCancel: func() { cancels++ },
			})
		})
	}, testkit.WithSize(560, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	r := h.MustAccessByRole(ui.RoleSlider, "Budget").Bounds
	x := func(v float32) float32 { return r.X + r.W*(v-20)/80 }
	y := r.Y + r.H/2

	// 1. ResetDraft during an active drag restores preview to committed value without
	// mutating host value or allowing the retired drag release to commit.
	h.Press(ui.Point{X: x(60), Y: y}, 0)
	h.MoveTo(ui.Point{X: x(80), Y: y})
	h.Frame()
	if got := edit.Preview(value.Peek()); got != 80 {
		t.Fatalf("mid-drag preview = %v, want 80", got)
	}
	edit.ResetDraft()
	h.Frame()
	if got := edit.Preview(value.Peek()); got != 60 || value.Peek() != 60 {
		t.Fatalf("after ResetDraft: preview=%v value=%v, want 60/60", got, value.Peek())
	}
	h.Release(ui.Point{X: x(90), Y: y})
	h.Frame()
	if value.Peek() != 60 || edit.Preview(value.Peek()) != 60 || commits != 0 || cancels != 0 {
		t.Fatalf("retired release after ResetDraft mutated state: value=%v preview=%v commits=%d cancels=%d",
			value.Peek(), edit.Preview(value.Peek()), commits, cancels)
	}

	// 2. External write matching the dragged preview value (80) must adopt 80 and
	// retire the drag without an old OnCleanup abort rolling draft back to 60.
	h.Press(ui.Point{X: x(60), Y: y}, 0)
	h.MoveTo(ui.Point{X: x(80), Y: y})
	h.Frame()
	value.Set(80)
	h.Frame()
	h.Release(ui.Point{X: x(85), Y: y})
	h.Frame()
	if value.Peek() != 80 || edit.Preview(value.Peek()) != 80 || commits != 0 || cancels != 0 {
		t.Fatalf("same-value external write regressed: value=%v preview=%v commits=%d cancels=%d",
			value.Peek(), edit.Preview(value.Peek()), commits, cancels)
	}

	// 3. Subsequent fresh drag still previews and commits cleanly.
	h.Press(ui.Point{X: x(80), Y: y}, 0)
	h.MoveTo(ui.Point{X: x(50), Y: y})
	h.Frame()
	if edit.Preview(value.Peek()) != 50 || value.Peek() != 80 {
		t.Fatalf("fresh drag preview=%v value=%v, want 50/80", edit.Preview(value.Peek()), value.Peek())
	}
	h.Release(ui.Point{X: x(50), Y: y})
	h.Frame()
	if value.Peek() != 50 || commits != 1 || cancels != 0 {
		t.Fatalf("fresh drag commit: value=%v commits=%d cancels=%d, want 50/1/0", value.Peek(), commits, cancels)
	}

	// Nil and zero SliderEdit.ResetDraft must be safe no-ops.
	(*settings.SliderEdit)(nil).ResetDraft()
	var zero settings.SliderEdit
	zero.ResetDraft()
}

func TestSliderEditOuterDynamicRemountKeepsExternalSyncForKeyboardStep(t *testing.T) {
	value := ui.NewSignal(60.0)
	remountKey := ui.NewSignal(0)
	var edit settings.SliderEdit
	commits := 0

	h := testkit.New(t, func() {
		ui.DynamicOn(remountKey.Get, func(int) {
			settings.StackedRow(settings.StackedRowOptions{
				Title: prop.Str("Budget"),
				Value: func() string { return fmt.Sprintf("%.0f%%", edit.Preview(value.Get())) },
			}, func() {
				edit.ElasticSlider(value, 20, 100, slider.ElasticSliderOptions{
					Label:    prop.Str("Budget"),
					Step:     5,
					OnCommit: func() { commits++ },
				})
			})
		})
	}, testkit.WithSize(560, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	focusSlider := func() {
		t.Helper()
		for range 8 {
			if h.MustAccessByRole(ui.RoleSlider, "Budget").Focused {
				return
			}
			h.Key(0, ui.KeyTab)
			h.Frame()
		}
		if !h.MustAccessByRole(ui.RoleSlider, "Budget").Focused {
			t.Fatal("failed to focus Budget slider")
		}
	}

	// Remount while idle reusing the same *SliderEdit, then update value externally.
	remountKey.Set(1)
	h.SettleFrames(2)
	value.Set(80)
	h.Frame()
	if got := edit.Preview(value.Peek()); got != 80 {
		t.Fatalf("preview after remount external write = %v, want 80", got)
	}
	focusSlider()
	h.Key(0, ui.KeyRight)
	h.Frame()
	if value.Peek() != 85 || edit.Preview(value.Peek()) != 85 || commits != 1 {
		t.Fatalf("arrow step after outer DynamicOn remount: value=%v preview=%v commits=%d, want 85/85/1",
			value.Peek(), edit.Preview(value.Peek()), commits)
	}

	// Remount while actively dragging must retire the old preview and keep the new mount synced.
	r := h.MustAccessByRole(ui.RoleSlider, "Budget").Bounds
	x := func(v float32) float32 { return r.X + r.W*(v-20)/80 }
	y := r.Y + r.H/2
	h.Press(ui.Point{X: x(85), Y: y}, 0)
	h.MoveTo(ui.Point{X: x(40), Y: y})
	h.Frame()
	if got := edit.Preview(value.Peek()); got != 40 {
		t.Fatalf("mid-drag preview = %v, want 40", got)
	}
	remountKey.Set(2)
	h.SettleFrames(2)
	if got := edit.Preview(value.Peek()); got != 85 || value.Peek() != 85 {
		t.Fatalf("remount during drag did not retire preview: preview=%v value=%v", got, value.Peek())
	}
	h.Release(ui.Point{X: x(40), Y: y})
	h.Frame()
	if value.Peek() != 85 || commits != 1 {
		t.Fatalf("stale release after remount committed: value=%v commits=%d", value.Peek(), commits)
	}
	value.Set(50)
	h.Frame()
	focusSlider()
	h.Key(0, ui.KeyRight)
	h.Frame()
	if value.Peek() != 55 || commits != 2 {
		t.Fatalf("arrow step after drag-remount: value=%v commits=%d, want 55/2", value.Peek(), commits)
	}
}

func TestSliderEditDragBackToStartDoesNotRemountOnExternalWrite(t *testing.T) {
	value := ui.NewSignal(60.0)
	var edit settings.SliderEdit
	commits, cancels := 0, 0

	h := testkit.New(t, func() {
		settings.StackedRow(settings.StackedRowOptions{
			Title: prop.Str("Budget"),
			Value: func() string { return fmt.Sprintf("%.0f%%", edit.Preview(value.Get())) },
		}, func() {
			edit.ElasticSlider(value, 20, 100, slider.ElasticSliderOptions{
				Label:    prop.Str("Budget"),
				Step:     5,
				OnCommit: func() { commits++ },
				OnCancel: func() { cancels++ },
			})
		})
	}, testkit.WithSize(560, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	r := h.MustAccessByRole(ui.RoleSlider, "Budget").Bounds
	x := func(v float32) float32 { return r.X + r.W*(v-20)/80 }
	y := r.Y + r.H/2

	h.Press(ui.Point{X: x(60), Y: y}, 0)
	h.MoveTo(ui.Point{X: x(85), Y: y})
	h.Frame()
	h.MoveTo(ui.Point{X: x(60), Y: y})
	h.Frame()
	h.Release(ui.Point{X: x(60), Y: y})
	h.Frame()
	if commits != 0 || cancels != 0 || value.Peek() != 60 {
		t.Fatalf("drag-back-to-start altered commit state: value=%v commits=%d cancels=%d", value.Peek(), commits, cancels)
	}
	if !h.MustAccessByRole(ui.RoleSlider, "Budget").Focused {
		h.Key(0, ui.KeyTab)
		h.Frame()
	}
	if !h.MustAccessByRole(ui.RoleSlider, "Budget").Focused {
		t.Fatal("failed to focus Budget slider before external write")
	}

	before := h.Stats()
	value.Set(75)
	h.Frame()
	after := h.Stats()
	if after.Made != before.Made {
		t.Fatalf("external write after drag-back-to-start remounted slider: Made delta=%d", after.Made-before.Made)
	}
	if !h.MustAccessByRole(ui.RoleSlider, "Budget").Focused {
		t.Fatal("external write after drag-back-to-start lost slider focus")
	}
	h.Key(0, ui.KeyRight)
	h.Frame()
	if value.Peek() != 80 || commits != 1 {
		t.Fatalf("arrow step after in-place external write: value=%v commits=%d, want 80/1", value.Peek(), commits)
	}
}

func TestSliderIdleResetAndHeldBase(t *testing.T) {
	v := ui.NewSignal(50.)
	var e settings.SliderEdit
	h := testkit.New(t, func() { e.ElasticSlider(v, 0, 100, slider.ElasticSliderOptions{Label: prop.Str("Level"), Step: 5}) }, testkit.WithSize(400, 100))
	h.MustFocus("Level")
	h.Frame()
	before := h.Stats().Made
	e.ResetDraft()
	h.Frame()
	r := h.MustAccessByRole(ui.RoleSlider, "Level")
	if !r.Focused || before != h.Stats().Made {
		t.Error("idle reset remounted slider")
	}
	p := ui.Point{X: r.Bounds.X + r.Bounds.W/2, Y: r.Bounds.Y + r.Bounds.H/2}
	h.Press(p, 0)
	e.ResetDraft()
	h.Frame()
	p.X += 80
	h.Release(p)
	h.Frame()
	if v.Peek() != 50 {
		t.Error("reset did not retire held pointer")
	}
}

func BenchmarkSliderIdleReset(b *testing.B) {
	v := ui.NewSignal(50.)
	var e settings.SliderEdit
	h := testkit.New(b, func() { e.ElasticSlider(v, 0, 100, slider.ElasticSliderOptions{Label: prop.Str("Level"), Step: 5}) }, testkit.WithSize(400, 100))
	b.ReportAllocs()
	for b.Loop() {
		e.ResetDraft()
		h.Frame()
	}
}

func TestSliderResetDuringUnmount(t *testing.T) {
	visible := ui.NewSignal(true)
	v := ui.NewSignal(50.)
	var e settings.SliderEdit
	h := testkit.New(t, func() {
		ui.Show(visible, func() { e.ElasticSlider(v, 0, 100, slider.ElasticSliderOptions{Label: prop.Str("Level"), Step: 5}) })
	}, testkit.WithSize(400, 100))
	r := h.MustAccessByRole(ui.RoleSlider, "Level").Bounds
	p := ui.Point{X: r.X + r.W*.8, Y: r.Y + r.H/2}
	h.Press(p, 0)
	h.Frame()
	visible.Set(false)
	e.ResetDraft()
	h.Frame()
	h.Release(p)
	v.Set(25)
	visible.Set(true)
	h.Frame()
	h.MustFocus("Level")
	h.Key(0, ui.KeyRight)
	h.Frame()
	if v.Peek() != 30 || e.Preview(v.Peek()) != 30 {
		t.Error("stale draft after reset and unmount")
	}
}

func TestSliderEditSynchronousRevertAllowsSubsequentCommit(t *testing.T) {
	v := ui.NewSignal(50.0)
	var e settings.SliderEdit
	commits := 0
	h := testkit.New(t, func() {
		e.ElasticSlider(v, 0, 100, slider.ElasticSliderOptions{
			Label: prop.Str("Level"),
			Step:  5,
			OnCommit: func() {
				commits++
				if commits == 1 {
					v.Set(50)
				}
			},
		})
	}, testkit.WithSize(400, 100), testkit.WithReduceMotion(true))
	h.MustFocus("Level")
	h.Frame()

	h.Key(0, ui.KeyRight)
	h.Frame()
	if commits != 1 || v.Peek() != 50 {
		t.Fatalf("first rejected commit: commits=%d value=%v, want 1 / 50", commits, v.Peek())
	}

	h.Key(0, ui.KeyRight)
	h.Frame()
	if commits != 2 || v.Peek() != 55 || e.Preview(v.Peek()) != 55 {
		t.Fatalf("second commit after synchronous revert failed: commits=%d value=%v preview=%v, want 2 / 55",
			commits, v.Peek(), e.Preview(v.Peek()))
	}
}
