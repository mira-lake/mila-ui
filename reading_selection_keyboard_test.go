//go:build mila_enhanced

package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestIndependentKeyboardReselectSameRange(t *testing.T) {
	s := NewProposalState(ProposalDocument{Ref: ProposalRef{Version: "v"}, Markdown: "Single paragraph 中文🙂."}, true)
	s.Open = true
	tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill().Children(func() { ProposalReader(c, s, ProposalOptions{}) }) }, 600, 700)
	r, _ := tt.Find("Single paragraph 中文🙂.")
	tt.ClickAt(r.X+3, r.Y+5)
	tt.Command("selectAll")
	tt.Frame()
	if !s.selection.floating {
		t.Fatal("initial selection absent")
	}
	before := s.selection.rangeValue
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if s.selection.floating {
		t.Fatal("escape failed")
	}
	tt.Command("selectAll")
	tt.Frame()
	if before != s.selection.rangeValue {
		t.Fatal("fixture range changed")
	}
	if !s.selection.floating {
		t.Fatal("same-range keyboard selectAll remains dismissed")
	}
}
func TestKeyboardReselectDoesNotReopenForCopyOrRebuild(t *testing.T) {
	s := NewProposalState(ProposalDocument{Ref: ProposalRef{Version: "v"}, Markdown: "Single paragraph 中文🙂."}, true)
	s.Open = true
	tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill().Children(func() { ProposalReader(c, s, ProposalOptions{}) }) }, 600, 700)
	r, _ := tt.Find("Single paragraph 中文🙂.")
	tt.ClickAt(r.X+3, r.Y+5)
	tt.Key(ui.Cmd, ui.KeyA)
	if !s.selection.floating {
		t.Fatal("native select-all key missing")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Command("copy")
	tt.Frame()
	tt.Frame()
	if s.selection.floating {
		t.Fatal("copy/rebuild reopened dismissed layer")
	}
	tt.SetSize(390, 420)
	tt.Frame()
	tt.Frame()
	if s.selection.floating {
		t.Fatal("resize reopened dismissed layer")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Frame()
	if !s.selection.floating {
		t.Fatal("same-range native select-all key did not reopen")
	}
}
