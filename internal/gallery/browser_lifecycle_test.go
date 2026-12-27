package gallery

import (
	"runtime"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDetailDoesNotBuildUnvisitedCatalog(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/input-text")
	tt := newGalleryTester(t, s.View, 1440, 844)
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
	if detail == card || detail.Value.Peek() != "detail draft" || card.Value.Peek() != "card draft" {
		t.Fatal("catalog and detail drafts crossed owners")
	}
	mustClick(t, tt, sidebarLabel("zh-Hans", catalogEntry(96)))
	mustClick(t, tt, "项目名称")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if detail.Value.Peek() != "" || card.Value.Peek() != "card draft" {
		t.Fatal("returning to detail lost native undo or changed the card")
	}
	s.browserNavigate(-1, "~")
	tt.Frame()
	mustClick(t, tt, "项目名称")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if card.Value.Peek() != "" {
		t.Fatal("returning to a visited catalog discarded native undo")
	}
}

func TestEmptyBrowserLocationOpensHomeAndPreservesComponentRoutes(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	var tt *ui.Tester
	for _, tc := range []struct {
		location string
		wantMode string
		wantText string
	}{
		{"", "home", "Mila UI"},
		{"#", "home", "Mila UI"},
		{"#components", "catalog", "组件"},
		{"#ai", "ai", galleryText("zh-Hans", "forAITitle")},
	} {
		s.RestoreBrowserLocation(tc.location)
		// These are route changes in one window. A retained native ListState
		// must not be mounted into several independent Tester runtimes.
		if tt == nil {
			tt = newGalleryTester(t, s.View, 390, 844)
		} else {
			tt.Frame()
		}
		if s.Mode != tc.wantMode || s.Browser.DetailBuilt {
			t.Fatalf("%q resolved to mode=%q detailBuilt=%v, want mode=%q", tc.location, s.Mode, s.Browser.DetailBuilt, tc.wantMode)
		}
		if !tt.HasText(tc.wantText) {
			t.Fatalf("%q missing expected content %q", tc.location, tc.wantText)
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
	tt := newGalleryTester(t, s.View, 1440, 844)
	s.Browser.CatalogScroll.ScrollTo(0, 320)
	tt.Frame()
	if s.Browser.CatalogScroll.Y() != 320 {
		t.Fatalf("initial catalog scroll clamped: %v", s.Browser.CatalogScroll.Y())
	}
	s.RestoreBrowserLocation("#components/button")
	tt.Frame()
	if s.Browser.CatalogScroll.Y() != 320 {
		t.Fatalf("hidden catalog clamped scroll offset: %v", s.Browser.CatalogScroll.Y())
	}
	s.RestoreBrowserLocation("#components")
	tt.Frame()
	if s.Browser.CatalogScroll.Y() != 320 {
		t.Fatalf("catalog model state lost across detail visit: scroll=%v", s.Browser.CatalogScroll.Y())
	}
	s.RestoreBrowserLocation("#components?q=Slider-06")
	s.Browser.CatalogScroll.ScrollTo(0, 0)
	tt.Frame()
	inp, ok := tt.AccessByRole(ui.RoleTextField, galleryText("zh-Hans", "sliderInputLabel"))
	if !ok {
		t.Fatal("missing slider-input preview text box")
	}
	tt.ClickAt(ui.Point{X: inp.Bounds.X + inp.Bounds.W/2, Y: inp.Bounds.Y + inp.Bounds.H/2})
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("72")
	tt.Key(0, ui.KeyEnter)
	if s.Sliders.Previews[5].Value.Peek() != 72 {
		t.Fatalf("slider-input preview did not commit typed value: %v", s.Sliders.Previews[5].Value.Peek())
	}
	s.RestoreBrowserLocation("#components/button")
	tt.Frame()
	s.RestoreBrowserLocation("#components?q=Slider-06")
	tt.Frame()
	inp, ok = tt.AccessByRole(ui.RoleTextField, galleryText("zh-Hans", "sliderInputLabel"))
	if !ok {
		t.Fatal("slider-input preview missing on return")
	}
	tt.ClickAt(ui.Point{X: inp.Bounds.X + inp.Bounds.W/2, Y: inp.Bounds.Y + inp.Bounds.H/2})
	tt.Key(ui.Ctrl, ui.KeyZ)
	tt.Key(0, ui.KeyEnter)
	if s.Sliders.Previews[5].Value.Peek() == 72 {
		t.Fatal("hidden catalog discarded slider-input native editor undo")
	}
}

func BenchmarkBrowserDirectInput(b *testing.B) {
	ui.TakeTurn(b)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/input-text")
		b.StartTimer()
		tt := ui.NewTester(s.View, 1440, 844)
		b.StopTimer()
		closeGalleryTester(b, tt)
		s.Close()
	}
}

func TestCatalogFilterRoundTripRetainsNativeSelectionAndUndo(t *testing.T) {
	for _, location := range []string{
		"#components?q=Input-02",          // Other card, same module and group.
		"#components?q=TextArea-01",       // Other module, same group.
		"#components?group=数据可视化",         // Entire original group excluded.
		"#components?q=no-such-component", // Zero results.
	} {
		t.Run(location, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components?q=Input-01")
			tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
			s.Browser.CatalogScroll.ScrollTo(0, 0)
			for range 3 {
				tt.Frame()
			}
			if _, ok := tt.AccessByRole(ui.RoleTextField, "项目名称"); ok {
				t.Fatal("excluded input remained visible")
			}
			if s.Browser.LastFrameHiddenPreviews != 1 || card.Value.Peek() != "alpha bravo" {
				t.Fatalf("filter did not retain exactly the edited preview: hidden=%d value=%q", s.Browser.LastFrameHiddenPreviews, card.Value.Peek())
			}
			// The filtered viewport can legitimately mount specialized fixtures.
			// Returning to the input must not initialize any additional ones.
			materialized := [4]bool{s.FileTrees.Previews[7] != nil, s.DiffViewers.Previews[0] != nil, s.CodeEditors.Previews[0] != nil, s.MarkdownReaders.Previews[0] != nil}
			s.RestoreBrowserLocation("#components?q=Input-01")
			s.Browser.CatalogScroll.ScrollTo(0, 0)
			tt.Frame()
			field, ok := tt.AccessByRole(ui.RoleTextField, "项目名称")
			if !ok {
				t.Fatal("input missing on return")
			}
			// Shift-click at the end restores focus without replacing the
			// native anchor. A remounted editor anchors at the end and copies
			// nothing here, even though its model still contains the draft.
			tt.Press(ui.Point{X: field.Bounds.X + field.Bounds.W - 4, Y: field.Bounds.Y + field.Bounds.H/2}, ui.Shift)
			tt.Release(ui.Point{X: field.Bounds.X + field.Bounds.W - 4, Y: field.Bounds.Y + field.Bounds.H/2})
			tt.SetClipboard("selection was lost")
			tt.Key(ui.Ctrl, ui.KeyC)
			if tt.Clipboard() != "bravo" {
				t.Fatalf("filter round trip discarded native selection: copied %q", tt.Clipboard())
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if card.Value.Peek() != "" {
				t.Fatalf("filter round trip discarded native undo: got %q, want empty", card.Value.Peek())
			}
			tt.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
			if card.Value.Peek() != "alpha bravo" {
				t.Fatalf("filter round trip discarded native redo: got %q", card.Value.Peek())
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
			tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
			tt.Press(ui.Point{X: x, Y: y}, 0)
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
				tt.Release(ui.Point{X: x, Y: y})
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

func TestCoalescedSingletonFilterRoundTripRetainsNativeSelectionAndUndo(t *testing.T) {
	codeEntry, ok := LookupCatalogCode("CodeInput-01")
	if !ok {
		t.Fatal("CodeInput-01 missing from catalog")
	}
	numEntry, ok := LookupCatalogCode("NumberInput-01")
	if !ok {
		t.Fatal("NumberInput-01 missing from catalog")
	}

	for _, away := range []string{
		"#components?q=no-such-component", // Zero results (hidden group retention).
		"#components?q=NumberInput-01",    // Sibling singleton in the same canonical run.
		"#components?q=TextArea-01",       // Different module in the same group.
		"#components?group=输入与编辑",         // Unfiltered group containing the full canonical run.
		"#components?group=数据可视化",         // Different category group.
		"#components/Button-01",           // Detail page.
	} {
		t.Run("CodeInput-01/"+away, func(t *testing.T) {
			codeMounts := 0
			s := New()
			s.Browser.catalogMountProbe = func(page int) {
				if page == codeEntry.Index {
					codeMounts++
				}
			}
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components?q=CodeInput-01")
			tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			if codeMounts != 1 {
				t.Fatalf("initial CodeInput-01 mounts = %d, want 1", codeMounts)
			}
			mustClick(t, tt, "数字验证码第1位")
			tt.Type("4")
			card := inputExampleState(&s.InputFamily.Previews, "input-code")
			if card.Code.Value() != "4" || !s.Browser.InteractedCatalogCards[codeEntry.Index] {
				t.Fatalf("CodeInput-01 did not record edit/interaction: value=%q interacted=%v", card.Code.Value(), s.Browser.InteractedCatalogCards[codeEntry.Index])
			}
			// Select slot 1 text so native selection & undo history are active on the mounted editor.
			mustClick(t, tt, "数字验证码第1位")
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Key(ui.Ctrl, ui.KeyC)
			if tt.Clipboard() != "4" {
				t.Fatalf("CodeInput-01 slot 1 selection copy = %q, want %q", tt.Clipboard(), "4")
			}

			s.RestoreBrowserLocation(away)
			s.Browser.CatalogScroll.ScrollTo(0, 0)
			for range 3 {
				tt.Frame()
			}
			if s.Browser.LastFrameHiddenPreviews != 1 {
				t.Fatalf("away=%s: hidden retained previews = %d, want 1", away, s.Browser.LastFrameHiddenPreviews)
			}
			if codeMounts != 1 {
				t.Fatalf("away=%s: CodeInput-01 remounted when away (mounts=%d)", away, codeMounts)
			}

			s.RestoreBrowserLocation("#components?q=CodeInput-01")
			s.Browser.CatalogScroll.ScrollTo(0, 0)
			tt.Frame()
			if codeMounts != 1 {
				t.Fatalf("away=%s: CodeInput-01 remounted on return (mounts=%d, want 1)", away, codeMounts)
			}
			slot1, ok := tt.AccessByRole(ui.RoleTextField, "数字验证码第1位")
			if !ok {
				t.Fatal("CodeInput-01 slot 1 missing on return")
			}
			// Shift-click keeps native selection anchor if editor was not remounted.
			tt.Press(ui.Point{X: slot1.Bounds.X + slot1.Bounds.W - 2, Y: slot1.Bounds.Y + slot1.Bounds.H/2}, ui.Shift)
			tt.Release(ui.Point{X: slot1.Bounds.X + slot1.Bounds.W - 2, Y: slot1.Bounds.Y + slot1.Bounds.H/2})
			tt.SetClipboard("selection lost")
			tt.Key(ui.Ctrl, ui.KeyC)
			if tt.Clipboard() != "4" {
				t.Fatalf("away=%s: CodeInput-01 filter round trip lost native selection: copied %q", away, tt.Clipboard())
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if card.Code.Value() != "" {
				t.Fatalf("away=%s: CodeInput-01 filter round trip lost native undo: got %q, want empty", away, card.Code.Value())
			}
		})
	}

	// Verify NumberInput-01 (second singleton in the same run) also preserves mount, selection and undo.
	t.Run("NumberInput-01/round-trip", func(t *testing.T) {
		numMounts := 0
		s := New()
		s.Browser.catalogMountProbe = func(page int) {
			if page == numEntry.Index {
				numMounts++
			}
		}
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components?q=NumberInput-01")
		tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		if numMounts != 1 {
			t.Fatalf("initial NumberInput-01 mounts = %d, want 1", numMounts)
		}
		label := galleryText("zh-Hans", "renderInputExample23")
		mustClick(t, tt, label)
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type("8")
		card := inputExampleState(&s.InputFamily.Previews, "input-number")
		if card.Value.Peek() != "8" || !s.Browser.InteractedCatalogCards[numEntry.Index] {
			t.Fatalf("NumberInput-01 did not record edit: value=%q interacted=%v", card.Value.Peek(), s.Browser.InteractedCatalogCards[numEntry.Index])
		}
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Key(ui.Ctrl, ui.KeyC)
		if tt.Clipboard() != "8" {
			t.Fatalf("NumberInput-01 initial copy = %q, want 8", tt.Clipboard())
		}
		for _, away := range []string{"#components?q=no-such-component", "#components?q=CodeInput-01"} {
			s.RestoreBrowserLocation(away)
			s.Browser.CatalogScroll.ScrollTo(0, 0)
			for range 3 {
				tt.Frame()
			}
			if s.Browser.LastFrameHiddenPreviews != 1 {
				t.Fatalf("NumberInput-01 away=%s: hidden=%d, want 1", away, s.Browser.LastFrameHiddenPreviews)
			}
			if numMounts != 1 {
				t.Fatalf("NumberInput-01 away=%s: remounted while hidden (mounts=%d)", away, numMounts)
			}
		}
		s.RestoreBrowserLocation("#components?q=NumberInput-01")
		s.Browser.CatalogScroll.ScrollTo(0, 0)
		tt.Frame()
		if numMounts != 1 {
			t.Fatalf("NumberInput-01 remounted on return (mounts=%d, want 1)", numMounts)
		}
		field, ok := tt.AccessNamed(label)
		if !ok {
			t.Fatal("NumberInput-01 field missing on return")
		}
		// Shift-click the center of the numeric text box (away from the +/- steppers).
		tt.Press(ui.Point{X: field.Bounds.X + field.Bounds.W/2 + 4, Y: field.Bounds.Y + field.Bounds.H/2}, ui.Shift)
		tt.Release(ui.Point{X: field.Bounds.X + field.Bounds.W/2 + 4, Y: field.Bounds.Y + field.Bounds.H/2})
		tt.SetClipboard("selection lost")
		tt.Key(ui.Ctrl, ui.KeyC)
		if tt.Clipboard() != "8" {
			t.Fatalf("NumberInput-01 lost native selection across filter round-trip: copied %q", tt.Clipboard())
		}
		tt.Key(ui.Ctrl, ui.KeyZ)
		if card.Value.Peek() == "8" {
			t.Fatalf("NumberInput-01 lost native undo across filter round-trip: value stayed %q", card.Value.Peek())
		}
	})
}

func TestPlanCatalogZeroAllocsWarmed(t *testing.T) {
	for _, tc := range []struct {
		name, query, category string
	}{
		{"all", "", ""},
		{"filtered", "input", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var b browserState
			proj := browserCatalogProjection(tc.query, tc.category)
			// Warm reusable plan backing slices.
			b.planCatalog(proj, 3, 24)
			allocs := testing.AllocsPerRun(50, func() {
				b.planCatalog(proj, 3, 24)
			})
			if allocs != 0 {
				t.Fatalf("planCatalog(%s) allocated %.1f times per call on warmed run, want 0", tc.name, allocs)
			}
		})
	}
}

func TestHiddenDetailRetentionSkipsDesignFoundation02AndPreservesEditedNativeState(t *testing.T) {
	reduced := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}

	t.Run("design-foundation-02 unmounts when hidden", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/DesignFoundation-02")
		tt := newGalleryTester(t, s.View, 1440, 900, reduced)
		tt.SetLocale("en")
		tt.Frame()
		if !s.Browser.DetailBuilt {
			t.Fatal("DesignFoundation-02 detail view did not build")
		}
		docPage := s.Page
		s.documentStateFor(docPage).Scroll.ScrollTo(0, 240)
		tt.Frame()

		// Return to catalog: DesignFoundation-02 must stop building while hidden.
		s.browserNavigate(-1, "~")
		tt.Frame()
		if s.Mode != "catalog" || s.Browser.DetailBuilt {
			t.Fatalf("DesignFoundation-02 stayed built while hidden in catalog: mode=%q detailBuilt=%v", s.Mode, s.Browser.DetailBuilt)
		}
		// Subsequent catalog interaction frames keep hidden detail unbuilt.
		for i := range 3 {
			s.Browser.CatalogScroll.ScrollTo(0, float32(i*40))
			tt.Frame()
			if s.Browser.DetailBuilt {
				t.Fatalf("catalog scroll frame %d unexpectedly rebuilt hidden DesignFoundation-02", i)
			}
		}

		// Navigating back rebuilds cleanly and keeps the document scroll position.
		s.RestoreBrowserLocation("#components/DesignFoundation-02")
		tt.Frame()
		if !s.Browser.DetailBuilt || s.documentStateFor(docPage).Scroll.Y() != 240 {
			t.Fatalf("returning to DesignFoundation-02 lost document state: detailBuilt=%v scrollY=%.1f",
				s.Browser.DetailBuilt, s.documentStateFor(docPage).Scroll.Y())
		}
	})

	t.Run("untouched code-editor does not retain hidden", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/CodeEditor-01")
		tt := newGalleryTester(t, s.View, 1440, 900, reduced)
		tt.SetLocale("en")
		tt.Frame()
		if !s.Browser.DetailBuilt {
			t.Fatal("CodeEditor-01 detail view did not build")
		}
		s.browserNavigate(-1, "~")
		tt.Frame()
		if s.Browser.DetailBuilt {
			t.Fatal("untouched CodeEditor-01 remained built while hidden in catalog")
		}
	})
}

func TestCatalogRoundTripPreservesUnmountedDetailChoices(t *testing.T) {
	reduced := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}

	t.Run("DesignFoundation-02 try-on card and live token catalog", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/DesignFoundation-02")
		tt := newGalleryTester(t, s.View, 1440, 1200, reduced)
		tt.SetLocale("en")
		tt.Frame()

		// Switch try-on wall layout to Panorama (4-up).
		panorama, ok := tt.AccessByRole(ui.RoleRadio, foundationCopy("en", "TryOnLayout4Up"))
		if !ok {
			t.Fatal("missing 4-up layout radio on DesignFoundation-02")
		}
		tt.ClickAt(ui.Point{X: panorama.Bounds.X + panorama.Bounds.W/2, Y: panorama.Bounds.Y + panorama.Bounds.H/2})
		tt.Frame()

		// Type a filter query into the first Light preset card and select a row.
		lightInfo := foundationPresetsFor("light")[0]
		presetName := foundationPresetLabel("en", lightInfo)
		inputLabel := presetName + " · " + foundationCopy("en", "TryOnInputLabel")
		field, ok := tt.AccessByRole(ui.RoleTextField, inputLabel)
		if !ok {
			t.Fatalf("missing try-on card input %q", inputLabel)
		}
		tt.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
		tt.Type("ra")
		tt.Frame()

		cardID := "light-" + foundationPresetKey(lightInfo.ID)
		card := s.designFoundation.Form.tryOn.card(cardID)
		if card.query.Peek() != "ra" {
			t.Fatalf("try-on card query = %q, want %q", card.query.Peek(), "ra")
		}
		card.selectedRow.Set("Brand")
		tt.Frame()

		// Switch live token catalog group from Surface to Status.
		s.activeContentsState().jump("live-catalog")
		tt.Frame()

		tt.Frame()
		statusBtn, ok := tt.AccessByRole(ui.RoleToggleButton, foundationCopy("en", "GroupStatus"))
		if !ok {
			t.Fatal("missing Status token catalog group button")
		}
		tt.ClickAt(ui.Point{X: statusBtn.Bounds.X + statusBtn.Bounds.W/2, Y: statusBtn.Bounds.Y + statusBtn.Bounds.H/2})
		tt.Frame()
		if s.designFoundation.Form.catalogGroup.Peek() != "status" {
			t.Fatalf("live catalog group = %q, want status", s.designFoundation.Form.catalogGroup.Peek())
		}

		// Navigate to catalog and scroll: hidden detail must unmount cleanly.
		s.browserNavigate(-1, "~")
		for i := range 3 {
			s.Browser.CatalogScroll.ScrollTo(0, float32(i*60))
			tt.Frame()
			if s.Mode != "catalog" || s.Browser.DetailBuilt {
				t.Fatalf("catalog frame %d kept DesignFoundation-02 built: mode=%q detailBuilt=%v", i, s.Mode, s.Browser.DetailBuilt)
			}
		}

		// Return to DesignFoundation-02: layout, typed query, selected row, and token group persist.
		s.RestoreBrowserLocation("#components/DesignFoundation-02")
		tt.Frame()
		if s.designFoundation.Form.tryOn.layoutMode.Peek() != "panorama" {
			t.Fatalf("try-on layoutMode = %q after round-trip, want panorama", s.designFoundation.Form.tryOn.layoutMode.Peek())
		}
		returnedCard := s.designFoundation.Form.tryOn.card(cardID)
		if returnedCard.query.Peek() != "ra" || returnedCard.selectedRow.Peek() != "Brand" {
			t.Fatalf("try-on card state lost after round-trip: query=%q selectedRow=%q", returnedCard.query.Peek(), returnedCard.selectedRow.Peek())
		}
		if s.designFoundation.Form.catalogGroup.Peek() != "status" {
			t.Fatalf("live catalog group lost after round-trip: got %q, want status", s.designFoundation.Form.catalogGroup.Peek())
		}
		statusBtn, ok = tt.AccessByRole(ui.RoleToggleButton, foundationCopy("en", "GroupStatus"))
		if !ok || !statusBtn.Checked {
			t.Fatalf("Status group toggle not checked after round-trip: ok=%v checked=%v", ok, statusBtn.Checked)
		}
		if s.designFoundation.Module.tryOn.layoutMode != nil || s.designFoundation.Module.catalogGroup != nil {
			t.Fatal("detail DesignFoundation-02 choices leaked into module state")
		}
	})

	t.Run("DesignFoundation-01 states and composition toolbar", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/DesignFoundation-01")
		tt := newGalleryTester(t, s.View, 1440, 1200, reduced)
		tt.SetLocale("en")
		tt.Frame()

		s.activeContentsState().jump("states")
		tt.Frame()

		tt.Frame()
		mustClick(t, tt, foundationCopy("en", "Selected"))
		tt.Frame()

		s.activeContentsState().jump("composition")
		tt.Frame()

		tt.Frame()
		mustClick(t, tt, foundationCopy("en", "Fast"))
		mustClick(t, tt, foundationCopy("en", "Apply"))
		tt.Frame()

		s.browserNavigate(-1, "~")
		tt.Frame()
		if s.Browser.DetailBuilt {
			t.Fatal("DesignFoundation-01 remained built while hidden in catalog")
		}

		s.RestoreBrowserLocation("#components/DesignFoundation-01")
		tt.Frame()
		if s.designFoundation.Form.selected.Peek() {
			t.Fatal("DesignFoundation-01 Selected toggle reset across catalog round-trip")
		}
		if s.designFoundation.Form.toolbar.Fast.Peek() || !s.designFoundation.Form.toolbar.Applied.Peek() {
			t.Fatalf("DesignFoundation-01 toolbar reset across catalog round-trip: %+v", s.designFoundation.Form.toolbar)
		}
	})

	t.Run("ExpandableText-01 settings and expanded state", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/ExpandableText-01")
		tt := newGalleryTester(t, s.View, 1440, 1000, reduced)
		tt.SetLocale("en")
		tt.Frame()

		mustClick(t, tt, galleryText("en", "etMore"))
		narrowBox, ok := tt.AccessByRole(ui.RoleCheckBox, galleryText("en", "etNarrow"))
		if !ok {
			t.Fatal("missing Narrow checkbox on ExpandableText-01")
		}
		tt.ClickAt(ui.Point{X: narrowBox.Bounds.X + narrowBox.Bounds.W/2, Y: narrowBox.Bounds.Y + narrowBox.Bounds.H/2})
		s.ExpandableTexts.Forms[0].Duration.Set(420)
		tt.Frame()
		if !s.ExpandableTexts.Forms[0].Expanded.Peek() || !s.ExpandableTexts.Forms[0].Narrow.Peek() {
			t.Fatalf("ExpandableText-01 did not apply edits: expanded=%v narrow=%v",
				s.ExpandableTexts.Forms[0].Expanded.Peek(), s.ExpandableTexts.Forms[0].Narrow.Peek())
		}

		s.browserNavigate(-1, "~")
		tt.Frame()
		if s.Browser.DetailBuilt {
			t.Fatal("ExpandableText-01 remained built while hidden in catalog")
		}

		s.RestoreBrowserLocation("#components/ExpandableText-01")
		tt.Frame()
		if !s.ExpandableTexts.Forms[0].Expanded.Peek() || !s.ExpandableTexts.Forms[0].Narrow.Peek() || s.ExpandableTexts.Forms[0].Duration.Peek() != 420 {
			t.Fatalf("ExpandableText-01 lost state across catalog round-trip: %+v", s.ExpandableTexts.Forms[0])
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, galleryText("en", "etLess")); !ok {
			t.Fatal("ExpandableText-01 collapsed after catalog round-trip")
		}
		narrowBox, ok = tt.AccessByRole(ui.RoleCheckBox, galleryText("en", "etNarrow"))
		if !ok || !narrowBox.Checked {
			t.Fatalf("ExpandableText-01 Narrow checkbox lost checked state: ok=%v checked=%v", ok, narrowBox.Checked)
		}
	})
}

// Programmatic restores and native typing share a filter, but only user
// actions should write back into platform history.
func TestBrowserWindowRouteAndNativeSearchStayInSync(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components?q=Badge-01")
	if s.window != nil || s.Browser.CatalogScroll == nil || s.Browser.InfoScroll == nil || s.documentState().Scroll == nil {
		t.Fatal("startup navigation needs scroll state before window creation")
	}
	writes := 0
	s.ConfigureBrowserNavigation(func(path string, replace bool) {
		writes++
		if writes > 4 {
			t.Fatalf("history wrote back recursively at %q", path)
		}
	}, func(int) {})
	roots := 0
	tt := newGalleryTester(t, func() { roots++; s.View() }, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	w := s.window
	check := func() {
		t.Helper()
		if roots != 1 || s.window != w || *w.route.Peek() != s.destination() || w.query.Peek() != s.Query || w.category.Peek() != s.Category {
			t.Fatalf("route and search diverged: renders=%d route=%+v destination=%+v query=%q/%q category=%q/%q", roots, *w.route.Peek(), s.destination(), w.query.Peek(), s.Query, w.category.Peek(), s.Category)
		}
	}
	check()
	s.RestoreBrowserLocation("#components/Input-01?q=Input-01")
	tt.Frame()
	check()
	detail := s.Browser.detailBody
	s.RestoreBrowserLocation("#components/Input-01?q=Badge-02")
	tt.Resize(1090, 820)
	tt.Frame()
	check()
	if !detail.Valid() || s.Browser.detailBody != detail || writes != 0 {
		t.Fatalf("filter/resize replaced the editor or echoed history: writes=%d", writes)
	}
	label := galleryText(s.locale, "shellSearchLabel")
	mustClick(t, tt, label)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("9")
	tt.Frame()
	check()
	if s.Mode != "catalog" || s.Query != "9" || writes != 1 || !tt.Focused(label) {
		t.Fatalf("native typing lost focus or wrote the wrong route: mode=%q query=%q writes=%d", s.Mode, s.Query, writes)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	tt.Frame()
	check()
	if s.Query != "Badge-02" {
		t.Fatalf("search undo restored %q", s.Query)
	}
	before := writes
	s.RestoreBrowserLocation("#components/module/button")
	tt.Frame()
	check()
	if writes != before {
		t.Fatal("history restore emitted a navigation")
	}
	w.query.Set("Tabs-01")
	tt.Frame()
	check()
	if s.Mode != "catalog" || s.Query != "Tabs-01" || writes != before+1 {
		t.Fatalf("editor signal did not publish exactly once: mode=%q query=%q writes=%d", s.Mode, s.Query, writes)
	}
}

func TestBrowserLocaleRetainsDocumentEditors(t *testing.T) {
	for _, tc := range []struct{ code, action string }{
		{"Input-01", "Project name"},
		{"EnvEditor-01", "Add variable"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.code)
			tt := newGalleryTester(t, s.View, 1440, 1060, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale("en")
			mustClick(t, tt, tc.action)
			tt.Type("INITIAL_DRAFT")
			body := s.Browser.detailBody
			tt.SetLocale("zh-Hans")
			tt.Frame()
			if !body.Valid() || body != s.Browser.detailBody || !body.FocusWithin() || !tt.HasText(galleryText("zh-Hans", "shellBack")) {
				t.Fatal("changing languages lost the focused document or left its toolbar untranslated")
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			tt.Type("NEXT_DRAFT")
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Key(ui.Ctrl, ui.KeyC)
			if got := tt.Clipboard(); got != "NEXT_DRAFT" {
				t.Fatalf("language update discarded native undo or focus: %q", got)
			}
			s.RestoreBrowserLocation("#components?q=" + tc.code)
			tt.Frame()
			if !body.Valid() || !s.Browser.DetailBuilt || body.FocusWithin() {
				t.Fatal("hiding the edited document lost its owner or left the editor focused")
			}
			s.RestoreBrowserLocation("#components/" + tc.code)
			tt.Frame()
			if !body.Valid() || s.Browser.detailBody != body {
				t.Fatal("returning from the catalog replaced the edited document")
			}
		})
	}
}

func TestNewDefersFallbackScrollAllocation(t *testing.T) {
	s0 := New()
	s0.Close()
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	const samples = 10
	batch := make([]*State, samples)
	for i := range batch {
		batch[i] = New()
	}
	runtime.ReadMemStats(&after)
	for _, st := range batch {
		st.Close()
	}
	allocs := testing.AllocsPerRun(5, func() {
		st := New()
		st.Close()
	})
	t.Logf("New()+Close() allocs/op=%.0f approxTotalAlloc/New=%d bytes", allocs, (after.TotalAlloc-before.TotalAlloc)/samples)

	s := New()
	defer s.Close()
	if s.Scroll != nil {
		t.Fatalf("New eagerly allocated fallback Scroll slice of len %d", len(s.Scroll))
	}
	first, ok := LookupCatalogCode("Working-01")
	if !ok {
		t.Fatal("missing Working-01 catalog entry")
	}
	s.Page, s.Mode = first.Index, ""
	tt := newGalleryTester(t, s.View, 600, 1024, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	if first.Index >= len(s.Scroll) || s.Scroll[first.Index] == nil {
		t.Fatalf("fallback view did not lazily allocate Scroll[%d]", first.Index)
	}
}

func TestCatalogScrollScreenReusesLayoutPlan(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	if len(s.Browser.catalogPlan.groups) == 0 {
		t.Fatal("expected populated catalogPlan")
	}

	// Scroll within the already-measured viewport band: planCatalog must not rebuild.
	// Prime the far edge first. Fractional row heights can put a new row
	// inside the overscan band between the two scroll offsets.
	s.Browser.CatalogScroll.ScrollTo(0, 22)
	tt.Frame()
	tt.Frame()
	s.Browser.CatalogScroll.ScrollTo(0, 10)
	tt.Frame()
	origGroup := s.Browser.catalogPlan.groups[0].name
	s.Browser.catalogPlan.groups[0].name = "sentinel-unchanged-plan"
	s.Browser.CatalogScroll.ScrollTo(0, 22)
	tt.Frame()
	rebuiltOnSmallScroll := s.Browser.catalogPlan.groups[0].name != "sentinel-unchanged-plan"
	s.Browser.catalogPlan.groups[0].name = origGroup

	// Scroll one full screen (900 DIP) in 15px steps and measure allocations and rebuilds.
	const steps = 60
	var y float32 = 20
	rebuilds := 0
	for range steps {
		s.Browser.catalogPlan.groups[0].name = "sentinel-unchanged-plan"
		y += 15
		s.Browser.CatalogScroll.ScrollTo(0, y)
		tt.Frame()
		if s.Browser.catalogPlan.groups[0].name != "sentinel-unchanged-plan" {
			rebuilds++
		} else {
			s.Browser.catalogPlan.groups[0].name = origGroup
		}
	}
	// Measure one full viewport screen (900 DIP in 60x15px steps) through catalogTiles.
	var prevTiles []catalogTile
	screenAllocs := testing.AllocsPerRun(5, func() {
		win := catalogWindow{
			visible: true,
			locale:  "en",
			font:    s.Appearance.Theme.Font,
			width:   s.Browser.CatalogLayoutWidth,
			height:  900,
		}
		prevTiles = nil
		for i := range steps {
			win.scrollY = float32(i * 15)
			if tiles := s.catalogTiles(win, prevTiles); !catalogTilesEqual(tiles, prevTiles) {
				prevTiles = slices.Clone(tiles)
			}
		}
	})
	t.Logf("catalog scroll metrics: smallScrollRebuilt=%v screenRebuilds=%d/%d screenCatalogTilesAllocs=%.0f",
		rebuiltOnSmallScroll, rebuilds, steps, screenAllocs)
	if rebuiltOnSmallScroll {
		t.Fatal("scrolling 12px within unchanged layout rebuilt catalogPlan")
	}
}
