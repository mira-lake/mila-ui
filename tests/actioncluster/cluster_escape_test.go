package actioncluster_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	ac "github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestClusterEscapePress(t *testing.T) {
	parent := ui.NewSignal(true)
	open := ui.NewSignal(false)

	h := testkit.New(t, func() {
		surface.Dialog(parent, surface.DialogOptions{
			Title: prop.Str("Details"),
		}, func() {
			ui.Button("Before").AutoFocus()
			ac.Cluster(open, []ac.Item{
				{ID: "a", Label: "A"},
			}, ac.Options{})
			ui.Button("After")
		}, nil, nil)
	}, testkit.WithReduceMotion(true))

	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyDown)
	if !open.Peek() {
		t.Fatal("cluster")
	}

	h.KeyPress(0, ui.KeyEscape)
	if open.Peek() || !parent.Peek() {
		t.Fatal("first Escape should dismiss only the cluster")
	}
	h.Advance(500 * time.Millisecond)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if !parent.Peek() {
		t.Fatal("held Escape closed dialog")
	}
	h.Key(0, ui.KeyDown)
	if !open.Peek() {
		t.Fatal("did not reopen")
	}
	h.Key(0, ui.KeyEscape)
	if open.Peek() || !parent.Peek() {
		t.Fatal("single Escape should dismiss child")
	}
	h.Key(0, ui.KeyEscape)
	if parent.Peek() {
		t.Fatal("fresh Escape did not reach dialog")
	}
}
