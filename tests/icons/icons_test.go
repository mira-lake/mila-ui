package icons_test

import (
	"slices"
	"sync"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
)

func TestStaticThenDynamicLookupSharesCanonicalGlyph(t *testing.T) {
	want := icons.Check()
	got, ok := icons.ByName("check")
	if !ok || got != want {
		t.Fatalf("ByName after Check = (%p, %v), want (%p, true)", got, ok, want)
	}
	if got := icons.Must("check"); got != want {
		t.Fatalf("Must(check) = %p, want %p", got, want)
	}
	if name, ok := icons.NameOf(want); !ok || name != "check" {
		t.Fatalf("NameOf(Check) = %q, %v, want check, true", name, ok)
	}
}

func TestConcurrentStaticDynamicAndAliasLookupSharesGlyph(t *testing.T) {
	const workers = 96
	start := make(chan struct{})
	results := make(chan *ui.SVG, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func() {
			defer wg.Done()
			<-start
			switch i % 4 {
			case 0:
				results <- icons.SquareActivity()
			case 1:
				results <- icons.ActivitySquare()
			case 2:
				glyph, _ := icons.ByName("square-activity")
				results <- glyph
			case 3:
				glyph, _ := icons.ByName("  ACTIVITY-SQUARE\t")
				results <- glyph
			}
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	var want *ui.SVG
	for got := range results {
		if got == nil {
			t.Fatal("concurrent lookup returned nil")
		}
		if want == nil {
			want = got
		} else if got != want {
			t.Fatalf("concurrent lookup returned %p, want shared pointer %p", got, want)
		}
	}
}

// TestAllIconsParseAndCache warms the process-wide icon cache and must remain
// after the cold-cache tests above.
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
	if icons.Ultrafast() == nil || icons.StarFilled() == nil || icons.Checkout() == nil {
		t.Fatal("nil custom typed icon accessor")
	}
	if icons.ActivitySquare() != icons.SquareActivity() {
		t.Fatal("expected alias ActivitySquare to return the same *ui.SVG as SquareActivity")
	}
}

func TestReverseLookupUsesCanonicalNamesAndProvider(t *testing.T) {
	if name, ok := icons.NameOf(icons.ActivitySquare()); !ok || name != "square-activity" {
		t.Fatalf("alias name = %q, %v", name, ok)
	}
	if name, ok := brands.NameOf(brands.OpenAI()); !ok || name != "openai" {
		t.Fatalf("brand name = %q, %v", name, ok)
	}
	if _, ok := icons.NameOf(brands.OpenAI()); ok {
		t.Fatal("brand found in Lucide")
	}
	if _, ok := brands.NameOf(nil); ok {
		t.Fatal("nil has a brand name")
	}
}

func TestCanonicalNamesAreSortedAndIndependent(t *testing.T) {
	names := icons.Names()
	for i := 1; i < len(names); i++ {
		if names[i-1] >= names[i] {
			t.Fatalf("canonical names are not strictly sorted: %q, %q", names[i-1], names[i])
		}
	}
	if slices.Contains(names, "activity-square") || !slices.Contains(names, "square-activity") {
		t.Fatal("canonical names should include square-activity and omit its historical alias")
	}
	first := names[0]
	names[0] = "changed"
	if got := icons.Names()[0]; got != first {
		t.Fatalf("editing one Names result changed the next result: got %q, want %q", got, first)
	}
}

func TestLookupUsesSharedCanonicalGlyph(t *testing.T) {
	want := icons.SquareActivity()
	for _, name := range []string{"square-activity", "activity-square", "  ACTIVITY-SQUARE\t"} {
		if got, ok := icons.ByName(name); !ok || got != want {
			t.Errorf("ByName(%q) = (%p, %v), want (%p, true)", name, got, ok, want)
		}
		if got := icons.Must(name); got != want {
			t.Errorf("Must(%q) = %p, want %p", name, got, want)
		}
	}
	if allocs := testing.AllocsPerRun(100, func() { icons.ByName("activity-square") }); allocs != 0 {
		t.Errorf("warm canonicalized alias lookup allocates %g times per call, want 0", allocs)
	}
}

func TestLookupOfUnknownName(t *testing.T) {
	const unknown = "no-such-embedded-glyph"
	if got, ok := icons.ByName(unknown); ok || got != nil {
		t.Fatalf("ByName(%q) = (%p, %v), want (nil, false)", unknown, got, ok)
	}
	defer func() {
		if recover() == nil {
			t.Errorf("Must(%q) did not panic", unknown)
		}
	}()
	icons.Must(unknown)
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
