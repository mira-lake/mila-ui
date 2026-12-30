package searchresults_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/searchresults"
)

func TestPreviewKeyboardHandoff(t *testing.T) {
	doc := searchresults.NewDocument("a", "1", "notes", "notes", "hit")
	var st searchresults.State
	st.Apply(st.Begin("hit"), searchresults.Batch{Results: hits(t, doc, "hit"), Complete: true})
	dialog := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.DialogBase(dialog, func(_, _ ui.Element) {
			searchresults.Panel(&st, searchresults.Options{Width: 430, Height: 360})
		})
	}, testkit.WithSize(900, 500), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Search files")
	h.Key(0, ui.KeyDown)
	hold := func(k ui.Key) {
		h.KeyPress(0, k)
		h.KeyRepeat(0, k)
		h.KeyRelease(0, k)
	}
	hold(ui.KeyEnter)
	if !h.Focused("← Search results") {
		t.Fatal("held Enter left preview")
	}
	h.Key(0, ui.KeyEnter)
	if !h.Focused("Text matches") {
		t.Fatal("fresh Enter did not return to list")
	}
	h.Key(0, ui.KeyEnter)
	hold(ui.KeyEscape)
	if !h.Focused("Text matches") {
		t.Fatal("held Escape skipped list")
	}
	hold(ui.KeyEscape)
	if !dialog.Peek() || !h.Focused("Search files") {
		t.Fatal("held Escape left query")
	}
	h.Type("x")
	h.Key(0, ui.KeyEscape)
	if dialog.Peek() {
		t.Fatal("fresh Escape did not dismiss dialog")
	}
}

func TestQueryEscapeWithoutDismissal(t *testing.T) {
	var st searchresults.State
	doc := searchresults.NewDocument("a", "1", "notes", "notes", "hit")
	st.Apply(st.Begin("hit"), searchresults.Batch{Results: hits(t, doc, "hit"), Complete: true})
	var repeats int
	h := testkit.New(t, func() {
		ui.Column().OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape && k.Repeat {
				repeats++
			}
			return false
		}).Children(func() { searchresults.Panel(&st, searchresults.Options{Width: 430, Height: 360}) })
	}, testkit.WithSize(900, 500))
	h.SetLocale("en")
	h.MustFocus("Search files")
	h.KeyPress(0, ui.KeyEscape)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if repeats != 1 {
		t.Error("unrelated Escape repeat did not reach host")
	}
	h.Key(0, ui.KeyDown)
	h.KeyPress(0, ui.KeyEscape)
	if !h.Focused("Search files") {
		t.Fatal("Escape did not return to query")
	}
	h.Compose("か", 1)
	h.KeyRepeat(0, ui.KeyEscape)
	if repeats != 2 {
		t.Error("query consumed Escape while composing")
	}
	h.Compose("", 0)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if repeats != 2 {
		t.Error("composition cleared the dismissal marker")
	}
}
