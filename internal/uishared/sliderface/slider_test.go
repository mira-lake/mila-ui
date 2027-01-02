package sliderface

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
)

func TestObserveControlDisabledSingularAndLifecycle(t *testing.T) {
	t.Run("enabled element with singular transform is not reported disabled", func(t *testing.T) {
		ui.TakeTurn(t)
		var reader ui.Reader[bool]
		var isDisabled func() bool
		tt := ui.NewTester(func() {
			el := ui.Box().Style(s.Width(80), s.Height(24), s.Skew(45, 45))
			reader, isDisabled = ObserveControlDisabled(el)
		}, 160, 60)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		tt.Frame()
		tt.Frame()
		if reader.Peek() || isDisabled() {
			t.Fatalf("enabled+singular reported disabled: reader=%v sync=%v", reader.Peek(), isDisabled())
		}
	})

	t.Run("disabled element with singular transform reports disabled", func(t *testing.T) {
		ui.TakeTurn(t)
		disabled := ui.NewSignal(true)
		var reader ui.Reader[bool]
		var isDisabled func() bool
		tt := ui.NewTester(func() {
			el := ui.Box().Style(s.Width(80), s.Height(24), s.Skew(45, 45)).Disabled(disabled)
			reader, isDisabled = ObserveControlDisabled(el)
		}, 160, 60)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		tt.Frame()
		tt.Frame()
		if !reader.Peek() || !isDisabled() {
			t.Fatalf("disabled+singular reported enabled: reader=%v sync=%v", reader.Peek(), isDisabled())
		}
	})

	t.Run("unmounted and invalid elements fail closed", func(t *testing.T) {
		ui.TakeTurn(t)
		shown := ui.NewSignal(true)
		var reader ui.Reader[bool]
		var layoutReader ui.Reader[bool]
		var isDisabled func() bool
		var invalidReader ui.Reader[bool]
		var invalidSync func() bool
		tt := ui.NewTester(func() {
			invalidReader, invalidSync = ObserveControlDisabled(ui.Element{})
			ui.Show(shown, func() {
				el := ui.Box().Style(s.Width(80), s.Height(24))
				reader, isDisabled = ObserveControlDisabled(el)
				layoutReader = ObserveLayoutDisabled(el)
			})
		}, 160, 60)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		tt.Frame()
		if !invalidReader.Peek() || !invalidSync() {
			t.Fatalf("invalid element reported enabled: reader=%v sync=%v", invalidReader.Peek(), invalidSync())
		}
		if reader.Peek() || layoutReader.Peek() || isDisabled() {
			t.Fatalf("mounted enabled element reported disabled: reader=%v layout=%v sync=%v",
				reader.Peek(), layoutReader.Peek(), isDisabled())
		}

		shown.Set(false)
		tt.Frame()
		if !reader.Peek() || !layoutReader.Peek() || !isDisabled() {
			t.Fatalf("unmounted element reported enabled: reader=%v layout=%v sync=%v",
				reader.Peek(), layoutReader.Peek(), isDisabled())
		}
	})

	t.Run("direct Remove publishes disabled to Get subscribers and singular toggles synchronously", func(t *testing.T) {
		ui.TakeTurn(t)
		disabled := ui.NewSignal(false)
		var el ui.Element
		var reader ui.Reader[bool]
		var isDisabled func() bool
		observed := false
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Skew(45, 45)).Disabled(disabled).Children(func() {
				el = ui.Box().Style(s.Width(80), s.Height(24))
				reader, isDisabled = ObserveControlDisabled(el)
				ui.Watch(reader.Get, func(v, _ bool) { observed = v })
			})
		}, 160, 60)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		tt.Frame()
		disabled.Set(true)
		if !isDisabled() {
			t.Fatal("ObserveControlDisabled missed synchronous disable under singular skew before layout")
		}
		disabled.Set(false)
		if isDisabled() {
			t.Fatal("ObserveControlDisabled missed synchronous re-enable under singular skew before layout")
		}

		el.Remove()
		tt.Frame()
		tt.Frame()
		if !observed || !reader.Peek() || !isDisabled() {
			t.Fatalf("direct Remove did not notify subscriber: observed=%v peek=%v sync=%v",
				observed, reader.Peek(), isDisabled())
		}
	})

	t.Run("large translation with scale and singular skew reports disabled synchronously", func(t *testing.T) {
		ui.TakeTurn(t)
		disabled := ui.NewSignal(false)
		var isDisabled func() bool
		tt := ui.NewTester(func() {
			ui.Box().Style(s.Translate(262144, 262144)).Children(func() {
				ui.Column().Style(s.Scale(0.01), s.Skew(45, 45)).Disabled(disabled).Children(func() {
					el := ui.Box().Style(s.Width(40), s.Height(40))
					_, isDisabled = ObserveControlDisabled(el)
				})
			})
		}, 240, 120)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		tt.Frame()
		disabled.Set(true)
		if !isDisabled() {
			t.Fatal("ObserveControlDisabled returned false immediately on translated scaled singular disable")
		}
		tt.Frame()
		tt.Frame()
		if !isDisabled() {
			t.Fatal("ObserveControlDisabled returned false after 2 frames on translated scaled singular disable")
		}
		disabled.Set(false)
		if isDisabled() {
			t.Fatal("ObserveControlDisabled returned true immediately on translated scaled singular re-enable")
		}
	})
}
