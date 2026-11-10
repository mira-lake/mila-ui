//go:build mila_enhanced

package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestProposalEnhancedCombinedFocusHideReselect(t *testing.T) {
	s := NewProposalState(ProposalDocument{Ref: ProposalRef{Window: "review", Version: "one"}, Markdown: "Review exact paragraph 中文🙂."}, true)
	s.Open = true
	other := ""
	events := 0
	tt := ui.NewTester(func(c *ui.Context) {
		s.Scroll.UserScroll = func(e ui.ConsumedScroll) { events++ }
		ui.Column(c).Fill().Children(func() {
			ui.TextInput(c, &other).Label("review-other")
			ui.Column(c).Grow(1).MinHeight(0).Hidden(!s.Open).Children(func() { ProposalReader(c, s, ProposalOptions{}) })
		})
	}, 600, 700)
	r, ok := tt.Find("Review exact paragraph 中文🙂.")
	if !ok {
		t.Fatal("body absent")
	}
	tt.ClickAt(r.X+4, r.Y+5)
	tt.Command("selectAll")
	tt.Frame()
	if !s.selection.floating {
		t.Fatal("selection did not trigger")
	}
	original := s.selection.rangeValue
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Command("copy")
	tt.SetSize(390, 844)
	tt.Frame()
	if s.selection.floating {
		t.Fatal("programmatic resize/copy reopened selection")
	}
	tt.Command("selectAll")
	tt.Frame()
	if !s.selection.floating || s.selection.rangeValue != original {
		t.Fatal("same-range reselection failed")
	}
	if err := tt.Click("添加批注"); err != nil {
		t.Fatal(err)
	}
	tt.Type("review draft")
	s.Open = false
	tt.Frame()
	if err := tt.Click("review-other"); err != nil {
		t.Fatal(err)
	}
	tt.Type("x")
	s.Open = true
	tt.Frame()
	tt.Frame()
	tt.Type("y")
	if other != "xy" || s.selection.draft != "review draft" {
		t.Fatalf("focus stolen or draft lost other=%q draft=%q", other, s.selection.draft)
	}
	if _, ok := tt.Find("批注意见草稿"); !ok {
		t.Fatal("draft invisible after return")
	}
	if events != 0 {
		t.Fatalf("selection/hide/resize became UserScroll: %d", events)
	}
}
