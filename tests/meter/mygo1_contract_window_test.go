package meter_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMeterUsageEscapeBubblesToOuterExpandableCardBothLayouts(t *testing.T) {
	for _, customLayout := range []bool{false, true} {
		name := "default_layout"
		if customLayout {
			name = "custom_layout"
		}
		t.Run(name, func(t *testing.T) {
			cardOpen := ui.NewSignal(true)
			o := usageMotionOptions()
			if customLayout {
				o.Layout = func(overview, breakdown func()) {
					overview()
					breakdown()
				}
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(420), s.Padding(8)).Children(func() {
					card.ExpandableCard(cardOpen, card.ExpandableCardOptions{
						Title: prop.Str("OuterStorageCard"),
					}, func() {
						meter.UsageMeter(6.0, 10.0, o)
					})
				})
			}, testkit.WithSize(460, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt := h.Tester

			// Pin Documents legend item.
			if err := tt.Click("Documents, 4.0 GB"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if doc, _ := tt.AccessByRole(ui.RoleToggleButton, "Documents, 4.0 GB"); !doc.Checked {
				t.Fatal("Documents did not pin on click")
			}

			// First Escape clears pinned inspection; outer card stays open.
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if doc, _ := tt.AccessByRole(ui.RoleToggleButton, "Documents, 4.0 GB"); doc.Checked {
				t.Fatal("first Escape did not clear pinned segment")
			}
			if !cardOpen.Peek() {
				t.Fatal("first Escape collapsed outer ExpandableCard before clearing pin")
			}

			// Second Escape bubbles cleanly to outer ExpandableCard, folding it and focusing its header.
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if cardOpen.Peek() {
				t.Fatal("second Escape did not bubble to collapse outer ExpandableCard")
			}
			if !tt.Focused("OuterStorageCard") {
				t.Fatal("second Escape did not restore focus to OuterStorageCard header")
			}
		})
	}
}
