package iconpicker_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestUnavailablePopupActionHandsOffFocus(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "star"})
	v := ui.NewSignal("star")
	st := iconpicker.NewState()
	submit := 0

	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { submit++ })
		ui.Column().Children(func() {
			ui.Button("before")
			iconpicker.Picker(v, st, iconpicker.Options{
				Label: prop.Str("Icon"), SearchLabel: prop.Str("Search"),
				Clearable:  true,
				ClearLabel: prop.Str("Clear"),
				Catalog:    func() *iconpicker.Catalog { return cat },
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
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	if !h.Focused("Clear") {
		t.Fatal("expected focus on Clear button")
	}

	v.Set("")
	h.Advance(200 * time.Millisecond)

	if !h.Focused("Search") {
		t.Fatal("search did not receive focus")
	}

	h.Key(0, ui.KeyEnter)
	if submit != 0 {
		t.Fatalf("vanished Clear button dropped focus into window Enter: submit=%d open=%t", submit, st.Open.Peek())
	}
}

func TestRemovingClearWhilePopupRetires(t *testing.T) {
	for _, mode := range []string{"close", "disable", "host focus"} {
		t.Run(mode, func(t *testing.T) {
			cat := makeCatalog(t, iconpicker.Entry{Name: "star"})
			v, st := ui.NewSignal("star"), iconpicker.NewState()
			var trigger, after ui.Element
			var ctx *ui.Context
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					ctx = ui.Current()
					trigger = iconpicker.Picker(v, st, iconpicker.Options{
						Label: prop.Str("Icon"), SearchLabel: prop.Str("Search"),
						ClearLabel: prop.Str("Clear"), Clearable: true,
						Catalog: func() *iconpicker.Catalog { return cat },
					})
					after = ui.Button("After")
				})
			}, testkit.WithSize(480, 480))
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnter)
			h.MustFocus("Clear")
			switch mode {
			case "close":
				st.Open.Set(false)
			case "disable":
				trigger.Disabled(true)
			case "host focus":
				after.Focus()
			}
			v.Set("")
			ui.Flush()
			if ctx.FocusTakesText() {
				t.Error("search was focused while retiring")
			}
			h.Frame()
			if h.Focused("Search") || st.Open.Peek() || mode == "host focus" && !h.Focused("After") {
				t.Fatal("retiring popup took focus")
			}
		})
	}
}
