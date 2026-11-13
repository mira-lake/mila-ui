package icons_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
)

func TestAllIconsParseAndCache(t *testing.T) {
	names := icons.Names()
	if len(names) < 2000 {
		t.Fatalf("expected full Lucide vocabulary (>2000 icons), got %d", len(names))
	}
	for _, name := range names {
		svg, ok := icons.ByName(name)
		if !ok || svg == nil {
			t.Fatalf("failed to load icon %q", name)
		}
		if svg2, _ := icons.ByName(name); svg2 != svg {
			t.Fatalf("expected cached singleton pointer for %q", name)
		}
	}
	// Verify common typed accessors and historical aliases resolve to identical pointers.
	if icons.Search() == nil || icons.Plus() == nil || icons.SlidersHorizontal() == nil {
		t.Fatal("nil typed icon accessor")
	}
	if icons.ActivitySquare() != icons.SquareActivity() {
		t.Fatal("expected alias ActivitySquare to return the same *ui.SVG as SquareActivity")
	}
}

func TestBrandIconsParseAndCache(t *testing.T) {
	names := brands.Names()
	if len(names) == 0 {
		t.Fatal("expected non-empty brand icon vocabulary")
	}
	for _, name := range names {
		svg, ok := brands.ByName(name)
		if !ok || svg == nil {
			t.Fatalf("failed to load brand icon %q", name)
		}
	}
	if brands.Claude() == nil || brands.OpenAI() == nil || brands.Kimi() == nil || brands.Qwen() == nil {
		t.Fatal("nil typed brand accessor")
	}
}
