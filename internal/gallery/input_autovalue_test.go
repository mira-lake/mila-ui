package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAutoValueInputGalleryFormAndInteraction(t *testing.T) {
	entry, ok := LookupCatalogCode("Input-11")
	if !ok || entry.Code != "Input-11" || entry.ID != autoValueInputID || entry.NavigationGroup != "输入与编辑" || entry.NavigationModule != "输入框" || entry.Topic != "input" {
		t.Fatalf("unexpected Input-11 registration: ok=%v entry=%+v", ok, entry)
	}

	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Input-11")
	tt := ui.NewTester(s.View, 1280, 900)
	if !tt.HasText("Input-11") || !tt.HasText("sa-amber-tide") || !tt.HasText("随机") {
		t.Fatalf("missing Input-11 auto-value content; texts=%v", tt.Texts())
	}

	mustClick(t, tt, "分支名")
	tt.Frame()
	tt.Type("gallery-demo")
	tt.Frame()
	if s.AutoValueInputs.Form.Value != "sa-gallery-demo" {
		t.Fatalf("Form.Value = %q, want %q", s.AutoValueInputs.Form.Value, "sa-gallery-demo")
	}
	if s.AutoValueInputs.Preview.Value != "" {
		t.Fatalf("preview state leaked: %q", s.AutoValueInputs.Preview.Value)
	}

	// Cached code source must update whenever AutoIndex rerolls (including wrap-around).
	d := newAutoValueInputDemo()
	src0 := d.source("en")
	if !strings.Contains(src0, "sa-amber-tide") {
		t.Fatalf("expected initial source to include sa-amber-tide, got:\n%s", src0)
	}
	d.AutoIndex++
	src1 := d.source("en")
	if !strings.Contains(src1, "sa-cobalt-moss") || src1 == src0 {
		t.Fatalf("rerolled source did not update cached auto value:\n%s", src1)
	}
	d.AutoIndex += len(autoValueDemoSuffixes) - 1
	srcWrap := d.source("en")
	if srcWrap != src0 {
		t.Fatalf("wrapped source mismatch:\n%s", srcWrap)
	}
}
