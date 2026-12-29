package searchresults_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/searchresults"
)

func resultKeyboardBatch(t *testing.T, id string) searchresults.Batch {
	t.Helper()
	doc := searchresults.NewDocument(id, "v1", id+".go", id+"/"+id+".go", "hit")
	r, err := searchresults.NewResult(id+":0", doc, searchresults.Range{Start: 0, End: 3})
	if err != nil {
		t.Fatal(err)
	}
	return searchresults.Batch{Results: []searchresults.Result{r}}
}

func TestHeldShortcutDoesNotOpenReplacementResult(t *testing.T) {
	var st searchresults.State
	q := st.Begin("hit")
	if !st.Apply(q, resultKeyboardBatch(t, "A")) {
		t.Fatal("initial batch A rejected")
	}

	var opened []string
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("prev")
			searchresults.Panel(&st, searchresults.Options{
				Width:  760,
				Height: 420,
				OnOpen: func(r searchresults.Result) {
					opened = append(opened, r.Document().ID())
				},
			})
			ui.Button("next")
		})
	}, testkit.WithSize(800, 520), testkit.WithReduceMotion(true))

	h.Key(0, ui.KeyTab)
	if !h.Focused("prev") {
		t.Fatal("expected focus on prev")
	}
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyDown)

	h.KeyPress(ui.Alt, ui.KeyEnter)
	if len(opened) != 1 || opened[0] != "A" {
		t.Fatalf("expected initial open A, got %v", opened)
	}

	if !st.Apply(q, resultKeyboardBatch(t, "B")) {
		t.Fatal("replacement batch B rejected")
	}
	h.Frame()

	h.Advance(500 * time.Millisecond)
	h.KeyRepeat(ui.Alt, ui.KeyEnter)
	h.KeyRelease(ui.Alt, ui.KeyEnter)

	if len(opened) != 1 {
		t.Fatalf("held Alt+Enter opened replacement batch object too: opened=%v", opened)
	}
}
