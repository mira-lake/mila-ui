package gallery

import (
	"github.com/egoist/mygo/ui"
	"strings"
	"testing"
)

func TestBackdropGalleryRegistrationAndControls(t *testing.T) {
	e, ok := LookupCatalogCode("Backdrop-01")
	if !ok || e.Legacy || e.Index != backdropPage || e.NavigationGroup != "视觉与动效" ||
		e.NavigationModule != "交互底纹" || e.Guide != "backdrop" || e.sections == nil {
		t.Fatalf("unexpected Backdrop-01 catalog entry: %+v ok=%v", e, ok)
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Backdrop-01")
	tt := newGalleryTester(t, s.View, 1280, 900)

	if !tt.HasText(e.Code) || !tt.HasText(backdropCopy("zh-Hans", "StageHint")) {
		t.Fatalf("Backdrop-01 detail page did not render expected title and stage hint; texts=%v", tt.Texts())
	}

	// Updating form settings must not mutate the compact card preview or module demo.
	previewSize := s.Backdrops.Previews[0].Size.Peek()
	moduleSize := s.Backdrops.Modules[0].Size.Peek()
	mustClick(t, tt, backdropCopy("zh-Hans", "SizeCompact"))
	if s.Backdrops.Forms[0].Size.Peek() != "48" {
		t.Fatalf("form size = %q, want 48", s.Backdrops.Forms[0].Size.Peek())
	}
	if s.Backdrops.Previews[0].Size.Peek() != previewSize || s.Backdrops.Modules[0].Size.Peek() != moduleSize {
		t.Fatalf("form size mutated preview=%q or module=%q", s.Backdrops.Previews[0].Size.Peek(), s.Backdrops.Modules[0].Size.Peek())
	}

	mustClick(t, tt, backdropCopy("zh-Hans", "GapWide"))
	if s.Backdrops.Forms[0].Gap.Peek() != "6" {
		t.Fatalf("form gap = %q, want 6", s.Backdrops.Forms[0].Gap.Peek())
	}

	mustClick(t, tt, backdropCopy("zh-Hans", "EdgeFade"))
	if s.Backdrops.Forms[0].EdgeFade.Peek() {
		t.Fatal("EdgeFade checkbox did not toggle off")
	}

	mustClick(t, tt, backdropCopy("zh-Hans", "ReduceMotion"))
	if !s.Backdrops.Forms[0].Reduced.Peek() {
		t.Fatal("ReduceMotion checkbox did not toggle on")
	}

	code := s.Backdrops.Forms[0].source()
	for _, want := range []string{"CellSize:     48", "CellGap:      6", "NoEdgeFade:   true", "ReduceMotion: true"} {
		if !strings.Contains(code, want) {
			t.Fatalf("generated code missing %q:\n%s", want, code)
		}
	}
}

func TestBackdropDismissAndRestore(t *testing.T) {
	family := newBackdropFamily()
	d := &family.Forms[0]
	tt := newGalleryTester(t, func() {
		ui.Column().Children(func() {
			renderBackdropStage(d, false)
			renderBackdropSettings(d)
			ui.Text(d.source)
		})
	}, 1100, 900)
	d.Reduced.Set(true)
	tt.Frame()
	mustClick(t, tt, backdropCopy("zh-Hans", "Dismiss"))
	if !tt.HasText(backdropCopy("zh-Hans", "Restore")) || !tt.HasText("dismissed := ui.NewSignal(true)") || family.Modules[0].Dismissed.Peek() || family.Previews[0].Dismissed.Peek() {
		t.Fatal("dismissal did not update only the form and its current source")
	}
	mustClick(t, tt, backdropCopy("zh-Hans", "Restore"))
	if !tt.HasText("dismissed := ui.NewSignal(false)") || !tt.HasText("DismissedReader: dismissed") || !tt.HasText(backdropCopy("zh-Hans", "Dismiss")) {
		t.Fatal("restore did not clear dismissal")
	}
}

func TestBackdropCopiedUsage(t *testing.T) {
	d := newBackdropFamily().Forms[0]
	testCopiedUsage(t, `package input_test
import (
	"testing"
	"time"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/backdrop"
)
func TestCopiedBackdrop(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(map[bool]string{false:"normal", true:"reduced"}[reduced], func(t *testing.T) {
			var hidden *ui.Signal[bool]
			welcomeContent := func() { ui.Text("Welcome") }
			tt := ui.NewTesterWith(func() {
`+d.source()+`
				hidden = dismissed
			}, 480, 360, ui.TesterOptions{ReduceMotion:reduced})
			defer tt.Close()
			tt.Frame()
			tt.Advance(time.Second)
			hidden.Set(true)
			tt.Frame()
			tt.Advance(50*time.Millisecond)
			if running := tt.FrameRequested() || tt.Timers() != 0; running == reduced {
				t.Fatalf("exit scheduling: reduced=%v running=%v", reduced, running)
			}
			hidden.Set(false)
			tt.Frame()
			tt.Advance(2*time.Second)
			if !tt.HasText("Welcome") || tt.FrameRequested() || tt.Timers() != 0 { t.Fatal("failed to restore") }
		})
	}
}
`, "TestCopiedBackdrop")
}
