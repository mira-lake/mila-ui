package iconpicker_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestHeldEnterDoesNotActivateUpdatedContent(t *testing.T) {
	full := makeCatalog(t, iconpicker.Entry{Name: "heart"}, iconpicker.Entry{Name: "star"})
	small := makeCatalog(t, iconpicker.Entry{Name: "star"})
	src := ui.NewSignal(full)
	v := ui.NewSignal("")
	st := iconpicker.NewState()
	n := 0

	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("before")
			iconpicker.Picker(v, st, iconpicker.Options{
				Label:    prop.Str("Icon"),
				Catalog:  src.Get,
				OnChange: func(string) { n++ },
			})
			ui.Button("after")
		})
	}, testkit.WithSize(480, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	h.Key(0, ui.KeyTab)
	if !h.Focused("before") {
		t.Fatal("expected focus on before")
	}
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyDown)

	src.Set(small)
	h.Advance(100 * time.Millisecond)
	h.KeyPress(0, ui.KeyEnter)

	if !st.Open.Peek() || n != 0 {
		t.Fatalf("unexpected initial selection: open=%t n=%d", st.Open.Peek(), n)
	}

	src.Set(full)
	h.Advance(500 * time.Millisecond)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)

	if n != 0 {
		t.Fatalf("held Enter confirmed restored catalog icon: value=%q calls=%d", v.Peek(), n)
	}
}
