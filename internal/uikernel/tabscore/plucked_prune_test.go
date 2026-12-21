package tabscore

import "testing"

func TestPruneWithDuplicateIDs(t *testing.T) {
	var p PluckedState
	p.PrepareItem("gone", false)
	keep := p.PrepareItem("keep", false)
	p.gen++
	p.PrepareItem("keep", false)
	p.PrepareItem("keep", true)
	p.Prune(2)
	if len(p.strings) != 1 || p.strings["keep"] != keep {
		t.Fatalf("after duplicate frame: %v", p.strings)
	}
}
