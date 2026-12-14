package actioncluster_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestClusterRejectsStolenPress(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		wantItem string
	}{
		{"External", "Open", ""},
		{"Open", "Open", ""},
		{"Quick note", "Close", ""},
		{"Close", "Quick note", "note"},
		{"Quick note", "Open terminal", "terminal"},
		{"Quick note", "Backdrop", ""},
		{"Backdrop", "Quick note", "note"},
	} {
		for _, secondary := range []int{1, 2} {
			t.Run(fmt.Sprintf("%s-to-%s/%d", tc.from, tc.to, secondary), func(t *testing.T) {
				expanded := tc.to != "Open"
				open := ui.NewSignal(expanded)
				var calls []string
				h := testkit.New(t, func() {
					ui.Row().Style(fillCenter()).Children(func() {
						button.Button("External", button.Options{}).OnClick(func() {
							calls = append(calls, "external")
						})
						actioncluster.Cluster(open, sampleItems(&calls), actioncluster.Options{
							Label: prop.Str("Open"), CloseLabel: prop.Str("Close"), Layout: actioncluster.LayoutFanUp,
							OnSelect: func(id string) { calls = append(calls, id) },
						})
					})
				}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
				h.Frame()
				point := func(name string) ui.Point {
					if name == "Backdrop" {
						return ui.Point{X: 8, Y: 8}
					}
					el, ok := h.AccessNamed(name)
					if !ok {
						t.Fatalf("missing %q", name)
					}
					return el.Bounds.Center()
				}
				from, to := point(tc.from), point(tc.to)
				h.Press(from, 0)
				h.PressButton(to, secondary, 1)
				h.ReleaseButton(to, 0)
				h.ReleaseButton(to, secondary)
				if open.Peek() != expanded || len(calls) != 0 {
					t.Fatalf("stolen press changed open to %v or fired %v", open.Peek(), calls)
				}
				h.ClickAt(to)
				if open.Peek() == expanded {
					t.Fatal("fresh click did not toggle expansion")
				}
				if tc.wantItem == "" {
					if len(calls) != 0 {
						t.Fatalf("unexpected callbacks %v", calls)
					}
				} else if len(calls) != 2 || calls[0] != tc.wantItem || calls[1] != "action:"+tc.wantItem {
					t.Fatalf("fresh click on %s fired %v", tc.to, calls)
				}
			})
		}
	}
}

func TestClusterCanceledPressAndKeyboard(t *testing.T) {
	open := ui.NewSignal(false)
	var actions []string
	var pointerReleases, observedReleases int
	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			trigger := actioncluster.Cluster(open, sampleItems(&actions), actioncluster.Options{
				Label: prop.Str("Open"), CloseLabel: prop.Str("Close"),
			})
			trigger.OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerRelease {
					pointerReleases++
				}
			}).ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerUp {
					observedReleases++
				}
			})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	trigger, ok := h.AccessNamed("Open")
	if !ok {
		t.Fatal("missing trigger")
	}
	at := trigger.Bounds.Center()
	outside := ui.Point{X: 8, Y: 8}
	h.Drag(at, outside)
	h.Press(at, 0)
	h.CancelPress()
	h.PressButton(at, 1, 1)
	h.ReleaseButton(at, 1)
	if open.Peek() || pointerReleases != 2 || observedReleases != 2 {
		t.Fatalf("open=%v, pointer releases=%d, observed releases=%d", open.Peek(), pointerReleases, observedReleases)
	}
	h.Key(0, ui.KeyEnter)
	if !open.Peek() {
		t.Fatal("Enter did not open after canceled presses")
	}
	item, ok := h.AccessNamed("Quick note")
	if !ok {
		t.Fatal("missing item")
	}
	pt := item.Bounds.Center()
	h.Drag(pt, outside)
	h.Press(pt, 0)
	h.PressButton(at, 2, 1)
	h.ReleaseButton(at, 0)
	h.ReleaseButton(at, 2)
	if !open.Peek() || len(actions) != 0 || !h.Focused("Quick note") {
		t.Fatalf("lost item focus or activated after capture change: open=%v, actions=%v", open.Peek(), actions)
	}
	h.Key(0, ui.KeySpace)
	if open.Peek() || len(actions) != 1 || actions[0] != "action:note" {
		t.Fatalf("Space after capture change: open=%v, actions=%v", open.Peek(), actions)
	}
	h.ClickAt(at)
	h.Drag(outside, pt)
	if !open.Peek() || len(actions) != 1 {
		t.Fatal("dragging from backdrop to item should cancel the click")
	}
	h.ClickAt(outside)
	if open.Peek() || h.Timers() != 0 {
		t.Fatalf("backdrop click left open=%v, timers=%d", open.Peek(), h.Timers())
	}
}
