package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBackdropGalleryRegistrationAndControls(t *testing.T) {
	e, ok := LookupCatalogCode("Backdrop-01")
	if !ok || e.Legacy || e.Index != backdropPage || e.NavigationGroup != "视觉与动效" ||
		e.NavigationModule != "交互底纹" || e.Guide != "backdrop" || e.sections == nil {
		t.Fatalf("unexpected Backdrop-01 catalog entry: %+v ok=%v", e, ok)
	}

	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Backdrop-01")
	tt := ui.NewTester(s.View, 1280, 900)

	if !tt.HasText(e.Code) || !tt.HasText(backdropCopy("zh-Hans", "StageHint")) {
		t.Fatalf("Backdrop-01 detail page did not render expected title and stage hint; texts=%v", tt.Texts())
	}

	// Updating form settings must not mutate the compact card preview or module demo.
	previewSize := s.Backdrops.Previews[0].Size
	moduleSize := s.Backdrops.Modules[0].Size
	mustClick(t, tt, backdropCopy("zh-Hans", "SizeCompact"))
	if s.Backdrops.Forms[0].Size != "48" {
		t.Fatalf("form size = %q, want 48", s.Backdrops.Forms[0].Size)
	}
	if s.Backdrops.Previews[0].Size != previewSize || s.Backdrops.Modules[0].Size != moduleSize {
		t.Fatalf("form size mutated preview=%q or module=%q", s.Backdrops.Previews[0].Size, s.Backdrops.Modules[0].Size)
	}

	mustClick(t, tt, backdropCopy("zh-Hans", "GapWide"))
	if s.Backdrops.Forms[0].Gap != "6" {
		t.Fatalf("form gap = %q, want 6", s.Backdrops.Forms[0].Gap)
	}

	mustClick(t, tt, backdropCopy("zh-Hans", "EdgeFade"))
	if s.Backdrops.Forms[0].EdgeFade {
		t.Fatal("EdgeFade checkbox did not toggle off")
	}

	mustClick(t, tt, backdropCopy("zh-Hans", "ReduceMotion"))
	if !s.Backdrops.Forms[0].Reduced {
		t.Fatal("ReduceMotion checkbox did not toggle on")
	}

	code := s.Backdrops.Forms[0].source()
	for _, want := range []string{"CellSize:     48", "CellGap:      6", "NoEdgeFade:   true", "ReduceMotion: true"} {
		if !strings.Contains(code, want) {
			t.Fatalf("generated code missing %q:\n%s", want, code)
		}
	}
}
