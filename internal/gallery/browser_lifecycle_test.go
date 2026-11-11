package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDetailDoesNotBuildUnvisitedCatalog(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/input-text")
	tt := ui.NewTester(s.View, 1440, 844)
	if len(s.Browser.Images) != 0 || len(s.ButtonFamily.Previews) != 0 || len(s.InputFamily.Previews) != 0 {
		t.Fatal("direct detail constructed unseen catalog images or controls")
	}
	mustClick(t, tt, "项目名称")
	tt.Type("detail draft")
	detail := inputExampleState(&s.InputFamily.Examples, "plain")
	s.Query = "普通输入框"
	s.browserNavigate(-1, "~")
	tt.Frame()
	mustClick(t, tt, "项目名称")
	tt.Type("card draft")
	card := inputExampleState(&s.InputFamily.Previews, "input-text")
	if detail == card || detail.Value != "detail draft" || card.Value != "card draft" {
		t.Fatal("catalog and detail drafts crossed owners")
	}
	mustClick(t, tt, displayName("zh-Hans", catalogEntry(96)))
	mustClick(t, tt, "项目名称")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if detail.Value != "" || card.Value != "card draft" {
		t.Fatal("returning to detail lost native undo or changed the card")
	}
	s.browserNavigate(-1, "~")
	tt.Frame()
	mustClick(t, tt, "项目名称")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if card.Value != "" {
		t.Fatal("returning to a visited catalog discarded native undo")
	}
}

func TestEmptyBrowserLocationOpensCatalogAndPreservesLegacyRoutes(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	for _, location := range []string{"", "#", "#components"} {
		s.RestoreBrowserLocation(location)
		tt := ui.NewTester(s.View, 390, 844)
		if s.Mode != "catalog" || s.Browser.DetailBuilt {
			t.Fatalf("%q opened a hidden legacy detail", location)
		}
		if !tt.HasText("组件") {
			t.Fatal("default catalogue missing")
		}
	}
	s.RestoreBrowserLocation("#components/1")
	if s.Page != 1 || s.Mode != "" || !catalogEntry(s.Page).Legacy {
		t.Fatal("explicit old numeric route no longer works")
	}
}

func BenchmarkBrowserDirectInput(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/input-text")
		b.StartTimer()
		ui.NewTester(s.View, 1440, 844)
		b.StopTimer()
		s.Close()
	}
}
