package mount

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestWithActiveTriggerScopesAndRestores(t *testing.T) {
	if got := ActiveTrigger(); got.Valid() {
		t.Fatalf("expected zero trigger outside window, got %v", got)
	}
	WithActiveTrigger(ui.Element{}, nil)

	var first, second ui.Element
	tt := newTester(t, func() {
		ui.Row().Children(func() {
			first = ui.ButtonBase().Label("First").Style(s.Size(60, 24))
			second = ui.ButtonBase().Label("Second").Style(s.Size(60, 24))
		})
	})
	tt.Frame()

	first.OnClick(func() {
		if got := ActiveTrigger(); got.Valid() {
			t.Fatalf("expected zero trigger before scope, got %v", got)
		}
		WithActiveTrigger(first, func() {
			if got := ActiveTrigger(); got != first {
				t.Fatalf("outer trigger = %v, want %v", got, first)
			}
			WithActiveTrigger(second, func() {
				if got := ActiveTrigger(); got != second {
					t.Fatalf("nested trigger = %v, want %v", got, second)
				}
			})
			if got := ActiveTrigger(); got != first {
				t.Fatalf("restored trigger = %v, want %v", got, first)
			}
			WithActiveTrigger(ui.Element{}, func() {
				if got := ActiveTrigger(); got.Valid() {
					t.Fatalf("invalid inner trigger leaked outer %v", got)
				}
			})
			if got := ActiveTrigger(); got != first {
				t.Fatalf("restored trigger after invalid inner = %v, want %v", got, first)
			}
			func() {
				defer func() { _ = recover() }()
				WithActiveTrigger(second, func() {
					panic("boom")
				})
			}()
			if got := ActiveTrigger(); got != first {
				t.Fatalf("restored trigger after panic = %v, want %v", got, first)
			}
		})
		if got := ActiveTrigger(); got.Valid() {
			t.Fatalf("expected zero trigger after scope, got %v", got)
		}
	})

	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
}

func TestWithActiveTriggerZeroAllocs(t *testing.T) {
	var btn ui.Element
	tt := newTester(t, func() {
		btn = ui.ButtonBase().Label("Trigger").Style(s.Size(60, 24))
	})
	tt.Frame()

	var observed ui.Element
	noop := func() { observed = ActiveTrigger() }
	var allocs float64
	btn.OnClick(func() {
		allocs = testing.AllocsPerRun(1000, func() {
			WithActiveTrigger(btn, noop)
		})
	})

	if err := tt.Click("Trigger"); err != nil {
		t.Fatal(err)
	}
	if observed != btn {
		t.Fatalf("observed = %v, want %v", observed, btn)
	}
	if allocs != 0 {
		t.Fatalf("WithActiveTrigger allocated %.2f times per run, want 0", allocs)
	}
}
