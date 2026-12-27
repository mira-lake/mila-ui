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

	detail := s.backdropSections()
	want := compiledExample("Backdrop-01")
	if detail.BuildCode != nil || detail.resolveCode() != want {
		t.Fatalf("Backdrop-01 code mismatch (dynamic=%v):\ngot:\n%s\nwant:\n%s", detail.BuildCode != nil, detail.resolveCode(), want)
	}
	for _, needle := range []string{"CellSize:  72", "CellGap:   3", "Dismissed: model.Dismissed.Get"} {
		if !strings.Contains(want, needle) {
			t.Fatalf("compiled Backdrop-01 snippet missing %q:\n%s", needle, want)
		}
	}
}

func TestBackdropDismissAndRestore(t *testing.T) {
	family := new(backdropFamily).ensure()
	d := &family.Forms[0]
	tt := newGalleryTester(t, func() {
		ui.Column().Children(func() {
			renderBackdropStage(d, false)
			renderBackdropSettings(d)
		})
	}, 1100, 900)
	d.Reduced.Set(true)
	tt.Frame()
	mustClick(t, tt, backdropCopy("zh-Hans", "Dismiss"))
	if !tt.HasText(backdropCopy("zh-Hans", "StageHidden")) || tt.HasText(backdropCopy("zh-Hans", "StageHint")) || !tt.HasText(backdropCopy("zh-Hans", "Restore")) || !d.Dismissed.Peek() || family.Modules[0].Dismissed.Peek() || family.Previews[0].Dismissed.Peek() {
		t.Fatal("dismissal did not update only the form")
	}
	mustClick(t, tt, backdropCopy("zh-Hans", "Restore"))
	if d.Dismissed.Peek() || !tt.HasText(backdropCopy("zh-Hans", "Dismiss")) || !tt.HasText(backdropCopy("zh-Hans", "StageHint")) || tt.HasText(backdropCopy("zh-Hans", "StageHidden")) {
		t.Fatal("restore did not clear dismissal")
	}
}

func TestBackdropCopiedUsage(t *testing.T) {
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
			model := struct{ Dismissed *ui.Signal[bool] }{Dismissed: ui.NewSignal(false)}
			welcomeContent := func() { ui.Text("Welcome") }
			tt := ui.NewTesterWith(func() {
`+compiledExample("Backdrop-01")+`
			}, 480, 360, ui.TesterOptions{ReduceMotion:reduced})
			defer tt.Close()
			tt.Frame()
			tt.Advance(time.Second)
			model.Dismissed.Set(true)
			tt.Frame()
			tt.Advance(50*time.Millisecond)
			if running := tt.FrameRequested() || tt.Timers() != 0; running == reduced {
				t.Fatalf("exit scheduling: reduced=%v running=%v", reduced, running)
			}
			model.Dismissed.Set(false)
			tt.Frame()
			tt.Advance(2*time.Second)
			if !tt.HasText("Welcome") || tt.FrameRequested() || tt.Timers() != 0 { t.Fatal("failed to restore") }
		})
	}
}
`, "TestCopiedBackdrop")
}
