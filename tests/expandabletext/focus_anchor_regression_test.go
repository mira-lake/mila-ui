package expandabletext_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestExpandableTextToggleUnmountPreservesFocusAndTabOrder(t *testing.T) {
	longText := strings.Repeat("Long expandable paragraph designed to wrap across several lines cleanly. ", 10)

	for _, tc := range []struct {
		name     string
		expanded bool
		widen    bool
		reverse  bool
	}{
		{name: "shorten-collapsed-tab-forward", expanded: false, widen: false, reverse: false},
		{name: "shorten-collapsed-shift-tab-back", expanded: false, widen: false, reverse: true},
		{name: "shorten-expanded-tab-forward", expanded: true, widen: false, reverse: false},
		{name: "widen-container-tab-forward", expanded: false, widen: true, reverse: false},
		{name: "widen-container-shift-tab-back", expanded: false, widen: true, reverse: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var c *ui.Context
			var before, after ui.Element
			open := ui.NewSignal(tc.expanded)
			value := ui.NewSignal(longText)
			width := ui.NewSignal[float32](260)
			if tc.widen {
				value.Set("A moderately long single sentence that wraps past two narrow lines cleanly.")
				width.Set(140)
			}

			h := testkit.New(t, func() {
				c = ui.Current()
				ui.Column().Style(s.Width(680), s.Padding(12), s.Gap(8)).Children(func() {
					before = ui.Button("Before")
					expandabletext.Text(open, value, expandabletext.Options{
						Lines:     2,
						MoreLabel: prop.Str("Show more"),
						LessLabel: prop.Str("Show less"),
					}).Style(s.Dynamic(func() s.Attr {
						return s.Width(width.Get())
					}))
					after = ui.Button("After")
				})
			}, testkit.WithSize(720, 420), testkit.WithReduceMotion(true))
			h.Frame()

			toggleLabel := "Show more"
			if tc.expanded {
				toggleLabel = "Show less"
			}
			h.MustFocus(toggleLabel)
			if !h.Focused(toggleLabel) {
				t.Fatalf("%s did not receive focus", toggleLabel)
			}

			if tc.widen {
				width.Set(640)
			} else {
				value.Set("Short line.")
			}
			h.Frame()
			h.Frame()

			if _, ok := h.Find(toggleLabel); ok {
				t.Fatalf("%s stayed mounted after overflow cleared", toggleLabel)
			}
			if !c.Root().FocusWithin() {
				t.Fatal("toggle unmount dropped window focus")
			}

			if tc.reverse {
				h.Key(ui.Shift, ui.KeyTab)
				h.Frame()
				if !before.Focused() {
					t.Fatalf("Shift+Tab after toggle unmount landed on before=%v after=%v", before.Focused(), after.Focused())
				}
			} else {
				h.Key(0, ui.KeyTab)
				h.Frame()
				if !after.Focused() {
					t.Fatalf("Tab after toggle unmount landed on before=%v after=%v", before.Focused(), after.Focused())
				}
			}
		})
	}
}

func TestExpandableTextAnchorAddsNoTabStopAndPreservesExternalFocus(t *testing.T) {
	longText := strings.Repeat("Long expandable paragraph designed to wrap across several lines cleanly. ", 8)
	open := ui.NewSignal(false)
	value := ui.NewSignal("Short.")
	var before, after ui.Element

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Padding(12), s.Gap(8)).Children(func() {
			before = ui.Button("Before")
			expandabletext.Text(open, value, expandabletext.Options{
				Lines:     2,
				MoreLabel: prop.Str("Show more"),
				LessLabel: prop.Str("Show less"),
			})
			after = ui.Button("After")
		})
	}, testkit.WithSize(380, 300), testkit.WithReduceMotion(true))
	h.Frame()

	// Without overflow, Tab moves directly from Before to After with no hidden Tab stop.
	before.Focus()
	h.Frame()
	h.Key(0, ui.KeyTab)
	h.Frame()
	if !after.Focused() {
		t.Fatal("focus anchor introduced an unwanted Tab stop")
	}

	// Unmounting the toggle while another control holds focus must not steal focus.
	value.Set(longText)
	h.Frame()
	h.Frame()
	before.Focus()
	h.Frame()
	value.Set("Short again.")
	h.Frame()
	h.Frame()
	if !before.Focused() {
		t.Fatal("toggle unmount stole unrelated focus from Before")
	}
}
