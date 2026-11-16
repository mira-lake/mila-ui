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
	mustClick(t, tt, sidebarLabel("zh-Hans", catalogEntry(96)))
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
	var tt *ui.Tester
	for _, location := range []string{"", "#", "#components"} {
		s.RestoreBrowserLocation(location)
		// These are route changes in one window. A retained native ListState
		// must not be mounted into several independent Tester runtimes.
		if tt == nil {
			tt = ui.NewTester(s.View, 390, 844)
		} else {
			tt.Frame()
		}
		if s.Mode != "catalog" || s.Browser.DetailBuilt {
			t.Fatalf("%q opened a hidden legacy detail", location)
		}
		if !tt.HasText("组件") {
			t.Fatal("default catalogue missing")
		}
	}
	s.RestoreBrowserLocation("#components/86")
	if s.Page != 86 || s.Mode != "" {
		t.Fatal("explicit numeric route no longer works")
	}
}

func TestHiddenCatalogRetainsStatefulPreviewsAndModelState(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")
	tt := ui.NewTester(s.View, 1440, 844)
	s.Browser.CatalogScroll.Y = 320
	s.Browser.PreviewCount = 3
	tt.Frame()
	if s.Browser.CatalogScroll.Y != 320 {
		t.Fatalf("initial catalog scroll clamped: %v", s.Browser.CatalogScroll.Y)
	}
	s.RestoreBrowserLocation("#components/button")
	tt.Frame()
	if s.Browser.CatalogScroll.Y != 320 {
		t.Fatalf("hidden catalog clamped scroll offset: %v", s.Browser.CatalogScroll.Y)
	}
	s.RestoreBrowserLocation("#components")
	tt.Frame()
	if s.Browser.PreviewCount != 3 || s.Browser.CatalogScroll.Y != 320 {
		t.Fatalf("catalog model state lost across detail visit: count=%d scroll=%v", s.Browser.PreviewCount, s.Browser.CatalogScroll.Y)
	}
	s.RestoreBrowserLocation("#components?q=Slider-06")
	s.Browser.CatalogScroll.Y = 0
	tt.Frame()
	inp, ok := tt.AccessByRole(ui.RoleTextField, galleryText("zh-Hans", "sliderInputLabel"))
	if !ok {
		t.Fatal("missing slider-input preview text box")
	}
	tt.ClickAt(inp.Bounds.X+inp.Bounds.W/2, inp.Bounds.Y+inp.Bounds.H/2)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("72")
	tt.Key(0, ui.KeyEnter)
	if s.Sliders.Previews[5].Value != 72 {
		t.Fatalf("slider-input preview did not commit typed value: %v", s.Sliders.Previews[5].Value)
	}
	s.RestoreBrowserLocation("#components/button")
	tt.Frame()
	s.RestoreBrowserLocation("#components?q=Slider-06")
	tt.Frame()
	inp, ok = tt.AccessByRole(ui.RoleTextField, galleryText("zh-Hans", "sliderInputLabel"))
	if !ok {
		t.Fatal("slider-input preview missing on return")
	}
	tt.ClickAt(inp.Bounds.X+inp.Bounds.W/2, inp.Bounds.Y+inp.Bounds.H/2)
	tt.Key(ui.Ctrl, ui.KeyZ)
	tt.Key(0, ui.KeyEnter)
	if s.Sliders.Previews[5].Value == 72 {
		t.Fatal("hidden catalog discarded slider-input native editor undo")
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

func TestCatalogFilterRoundTripRetainsNativeSelectionAndUndo(t *testing.T) {
	for _, location := range []string{
		"#components?q=Input-02",          // Other card, same module and group.
		"#components?q=Button-01",         // Other module, same group.
		"#components?group=专业组件",          // Entire original group excluded.
		"#components?q=no-such-component", // Zero results.
	} {
		t.Run(location, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components?q=Input-01")
			tt := ui.NewTesterWith(s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			mustClick(t, tt, "项目名称")
			tt.Type("alpha bravo")
			card := inputExampleState(&s.InputFamily.Previews, "input-text")
			// Anchor at the beginning of bravo, caret at the end. A normal
			// click or Tab on return would overwrite the selection under test.
			tt.Key(0, ui.KeyHome)
			for range 6 {
				tt.Key(0, ui.KeyRight)
			}
			tt.Key(ui.Shift, ui.KeyEnd)
			tt.Key(ui.Ctrl, ui.KeyC)
			if tt.Clipboard() != "bravo" || !s.Browser.InteractedCatalogCards[96] {
				t.Fatalf("preview did not acquire native selection/interaction: clipboard=%q", tt.Clipboard())
			}
			s.RestoreBrowserLocation(location)
			s.Browser.CatalogScroll.Y = 0
			for range 3 {
				tt.Frame()
			}
			if _, ok := tt.AccessByRole(ui.RoleTextField, "项目名称"); ok {
				t.Fatal("excluded input remained visible")
			}
			if s.Browser.LastFrameHiddenPreviews != 1 || card.Value != "alpha bravo" {
				t.Fatalf("filter did not retain exactly the edited preview: hidden=%d value=%q", s.Browser.LastFrameHiddenPreviews, card.Value)
			}
			// The filtered viewport can legitimately mount specialized fixtures.
			// Returning to the input must not initialize any additional ones.
			materialized := [4]bool{s.FileTrees.Previews[7] != nil, s.DiffViewers.Previews[0] != nil, s.CodeEditors.Previews[0] != nil, s.MarkdownReaders.Previews[0] != nil}
			s.RestoreBrowserLocation("#components?q=Input-01")
			s.Browser.CatalogScroll.Y = 0
			tt.Frame()
			field, ok := tt.AccessByRole(ui.RoleTextField, "项目名称")
			if !ok {
				t.Fatal("input missing on return")
			}
			// Shift-click at the end restores focus without replacing the
			// native anchor. A remounted editor anchors at the end and copies
			// nothing here, even though its model still contains the draft.
			tt.ClickAtWith(ui.Shift, field.Bounds.X+field.Bounds.W-4, field.Bounds.Y+field.Bounds.H/2)
			tt.SetClipboard("selection was lost")
			tt.Key(ui.Ctrl, ui.KeyC)
			if tt.Clipboard() != "bravo" {
				t.Fatalf("filter round trip discarded native selection: copied %q", tt.Clipboard())
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if card.Value != "" {
				t.Fatalf("filter round trip discarded native undo: got %q, want empty", card.Value)
			}
			tt.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
			if card.Value != "alpha bravo" {
				t.Fatalf("filter round trip discarded native redo: got %q", card.Value)
			}
			if after := [4]bool{s.FileTrees.Previews[7] != nil, s.DiffViewers.Previews[0] != nil, s.CodeEditors.Previews[0] != nil, s.MarkdownReaders.Previews[0] != nil}; after != materialized {
				t.Fatal("retaining an input materialized unrelated heavy fixtures")
			}
		})
	}
}

func TestCatalogNavigationFocusDoesNotRetainUntouchedPreview(t *testing.T) {
	for _, navigation := range []string{"title-pointer", "try-pointer", "title-keyboard", "try-keyboard"} {
		t.Run(navigation, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components?q=CodeEditor-01")
			tt := ui.NewTesterWith(s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			e, ok := LookupCatalogID(codeEditorIDs[0])
			if !ok || s.CodeEditors.Previews[0] == nil {
				t.Fatal("code-editor preview was not mounted")
			}
			title, trial := sidebarLabel("zh-Hans", e), galleryText("zh-Hans", "shellOpen")
			label := title
			if navigation == "try-pointer" || navigation == "try-keyboard" {
				label = trial
			}
			nav, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok || !nav.Focusable {
				t.Fatalf("navigation button missing or not focusable: %q", label)
			}
			x, y := nav.Bounds.X+nav.Bounds.W/2, nav.Bounds.Y+nav.Bounds.H/2
			tt.Press(x, y)
			tt.Frame()
			if !tt.Focused(label) || s.Mode != "catalog" || s.Browser.InteractedCatalogCards[e.Index] {
				t.Fatalf("navigation focus acquired preview retention or lost normal focus: label=%q mode=%q interacted=%v", label, s.Mode, s.Browser.InteractedCatalogCards[e.Index])
			}
			if navigation == "title-keyboard" || navigation == "try-keyboard" {
				tt.CancelPress()
				// Traverse the two adjacent navigation actions in both
				// directions without entering the editor above them.
				if label == title {
					tt.Key(0, ui.KeyTab)
					if !tt.Focused(trial) {
						t.Fatal("Tab did not reach the open action")
					}
					tt.Key(ui.Shift, ui.KeyTab)
				} else {
					tt.Key(ui.Shift, ui.KeyTab)
					if !tt.Focused(title) {
						t.Fatal("Shift+Tab did not reach the title action")
					}
					tt.Key(0, ui.KeyTab)
				}
				if !tt.Focused(label) || s.Browser.InteractedCatalogCards[e.Index] {
					t.Fatal("keyboard navigation changed preview retention")
				}
				tt.Key(0, ui.KeyEnter)
			} else {
				tt.Release(x, y)
			}
			for range 3 {
				tt.Frame()
			}
			if s.Mode != "" || s.Page != e.Index || s.Browser.LastFrameHiddenPreviews != 0 || s.Browser.InteractedCatalogCards[e.Index] {
				t.Fatalf("navigation retained untouched editor: mode=%q page=%d hidden=%d interacted=%v", s.Mode, s.Page, s.Browser.LastFrameHiddenPreviews, s.Browser.InteractedCatalogCards[e.Index])
			}
		})
	}
}
