package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCompareGalleryFormsRenderAndInteract(t *testing.T) {
	for _, tc := range []struct {
		code    string
		id      string
		snippet string
	}{
		{"Compare-01", compareSliderID, "compare.Compare("},
		{"Compare-02", compareLiveID, "compare.HandleOnly"},
		{"Compare-03", compareWipeID, "compare.Wipe("},
	} {
		t.Run(tc.code, func(t *testing.T) {
			entry, ok := lookupCatalogKeyForTest(tc.id)
			if !ok {
				t.Fatalf("missing catalog entry %s", tc.id)
			}
			if entry.Code != tc.code {
				t.Fatalf("entry %s code = %q, want %q", tc.id, entry.Code, tc.code)
			}
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.code)
			tt := newGalleryTester(t, s.View, 1280, 960)
			if !tt.HasText(tc.code) {
				t.Fatalf("gallery view missing form code %s", tc.code)
			}
			if tt.HasText("compareSection") || tt.HasText("catalog_compare_") {
				t.Fatalf("untranslated locale key rendered on %s", tc.code)
			}
			detail := entry.sections(s)
			if detail.BuildCode != nil {
				t.Fatalf("%s should use static compiled example Code instead of BuildCode", tc.code)
			}
			code := detail.resolveCode()
			if want := compiledExample(tc.code); code != want {
				t.Fatalf("%s code mismatch:\ngot:\n%s\nwant:\n%s", tc.code, code, want)
			}
			if tc.code == "Compare-03" {
				if !strings.Contains(code, "model.Pane.Get") {
					t.Fatalf("Compare-03 code should pass model.Pane.Get, got:\n%s", code)
				}
				btn, ok := tt.AccessByRole(ui.RoleButton, compareCopy("zh-Hans", "ToggleSweep"))
				if !ok {
					t.Fatalf("missing Compare-03 sweep toggle button")
				}
				tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
				tt.Advance(700 * time.Millisecond)
				if s.Compare.Wipe.Pane.Peek() != "after" || s.Compare.Wipe.Switches != 1 {
					t.Fatalf("Compare-03 toggle did not switch pane: pane=%q switches=%d", s.Compare.Wipe.Pane.Peek(), s.Compare.Wipe.Switches)
				}
			}
			if strings.Contains(code, "Radius:") && strings.Contains(code, "tokens.Get()") && !strings.Contains(code, "style.Radius(func() float32") {
				t.Fatalf("%s example code freezes tokens.Get() in Radius option:\n%s", tc.code, code)
			}
			if !strings.Contains(code, "style.Radius(func() float32 { return tokens.Get().Radius.Panel })") {
				t.Fatalf("%s example code missing reactive panel radius binding:\n%s", tc.code, code)
			}
			if !strings.Contains(code, tc.snippet) {
				t.Fatalf("%s example code missing %q:\n%s", tc.code, tc.snippet, code)
			}
		})
	}

	// Verify compact browser preview cards render live content cleanly.
	s := New()
	t.Cleanup(s.Close)
	for _, id := range []string{compareSliderID, compareLiveID, compareWipeID} {
		entry, ok := lookupCatalogKeyForTest(id)
		if !ok {
			t.Fatalf("missing catalog entry %s", id)
		}
		spec := selectCatalogPreview(entry)
		tp := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(s.Appearance.Theme)
			ui.Box().Style(style.Width(320), style.Height(140)).Children(func() { spec.draw(s, spec.index) })
		}, 320, 140)
		tp.SetLocale("zh-Hans")
		tp.Frame()
		if id != compareSliderID && !tp.HasText(compareCopy("zh-Hans", "StructuredTitle")) {
			t.Fatalf("compact preview card %s did not render visible structured pane content (texts=%v)", id, tp.Texts())
		}
	}
}

func TestCompareGalleryVisualEvidence(t *testing.T) {
	for _, tc := range []struct {
		name string
		code string
		mode theme.AppearanceMode
		step func(s *State, tt *ui.Tester)
	}{
		{"compare-01-light", "Compare-01", theme.AppearanceLight, nil},
		{"compare-01-dark", "Compare-01", theme.AppearanceDark, nil},
		{"compare-01-oled", "Compare-01", theme.AppearanceBlack, nil},
		{"compare-01-edge-peek", "Compare-01", theme.AppearanceDark, func(s *State, tt *ui.Tester) {
			s.Compare.Slider.Position.Set(0)
			s.Compare.Slider.Reduced.Set(true)
			tt.Frame()
		}},
		{"compare-02-live-dark", "Compare-02", theme.AppearanceDark, nil},
		{"compare-03-wipe-mid", "Compare-03", theme.AppearanceDark, func(s *State, tt *ui.Tester) {
			s.Compare.Wipe.Pane.Set("after")
			tt.Frame()
			tt.Advance(140 * time.Millisecond)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.Appearance = theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			s.Dark = tc.mode != theme.AppearanceLight
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.code)
			tt := newGalleryTester(t, s.View, 1180, 740)
			if tc.step != nil {
				tc.step(s, tt)
			}
			shot(t, tt, tc.name)
		})
	}
}

func TestCompareConsoleEntriesPackageArray(t *testing.T) {
	if len(compareConsoleEntries) != 8 {
		t.Fatalf("expected 8 console entries, got %d", len(compareConsoleEntries))
	}

	scroll := ui.NewScrollState()
	tt := newGalleryTester(t, func() {
		renderCompareConsolePane(scroll, false)
	}, 640, 320)
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText(compareConsoleEntries[0].line) {
		t.Fatal("compare console pane did not render package-level entry")
	}
}

func TestMotionCompareBindings(t *testing.T) {
	var f compareFamily
	f.SliderPreview.init()
	f.LiveModule.init()
	f.LivePreview.init()
	t.Run("slider", func(t *testing.T) {
		d := &f.Slider
		tt := newGalleryTester(t, func() { renderCompareSliderDemo(d, false) }, 820, 500)
		tt.SetLocale("en")
		if !tt.HasText(compareCopy("en", "LiveReadout")+" 50%") || d.Position.Peek() != 0.5 || d.LastCommit.Peek() != 0.5 {
			t.Fatal("the handle and both readouts should start at the midpoint")
		}
		made := tt.Stats().Made
		mustClick(t, tt, "100%")
		if !tt.HasText(compareCopy("en", "LiveReadout")+" 100%") || d.Position.Peek() != 1 || f.SliderPreview.Position.Peek() != 0.5 || tt.Stats().Made != made {
			t.Fatalf("slider rebuilt or lost its readout: %v, made=%d -> %d", tt.Texts(), made, tt.Stats().Made)
		}
	})
	t.Run("workspace", func(t *testing.T) {
		d := &f.Live
		tt := newGalleryTester(t, func() { renderCompareLiveDemo(d, false) }, 820, 500)
		tt.SetLocale("en")
		mustClick(t, tt, compareCopy("en", "RevealConsole"))
		if d.Position.Peek() != 0 {
			t.Fatal("console preset did not reveal the console")
		}
		mustClick(t, tt, compareCopy("en", "RevealStructured"))
		if d.Position.Peek() != 1 {
			t.Fatal("structured preset did not reveal the task list")
		}
		tt.Advance(time.Second)
		made := tt.Stats().Made
		mustClick(t, tt, compareCopy("en", "Task2"))
		mustClick(t, tt, compareCopy("en", "RunCheck")+" (2)")
		if !tt.HasText("2 / 3") || !tt.HasText(compareCopy("en", "RunCheck")+" (3)") || f.LiveModule.Tasks[1].Peek() || f.LivePreview.Runs.Peek() != 2 || tt.Stats().Made != made {
			t.Fatalf("workspace rebuilt or lost its state: %v, made=%d -> %d", tt.Texts(), made, tt.Stats().Made)
		}
	})
}

func TestCompareClippedActionsSkipKeyboardActivation(t *testing.T) {
	d := compareLiveDemo{}
	tt := newGalleryTester(t, func() { renderCompareLiveDemo(&d, false) }, 900, 500)
	tt.SetLocale("en")
	tt.Frame()
	focusNext := func() {
		t.Helper()
		if err := tt.Focus(compareCopy("en", "LiveAria")); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
	}
	initial := d.Runs.Peek()
	d.Position.Set(.5)
	tt.Advance(time.Second)
	focusNext()
	if d.Runs.Peek() != initial {
		t.Fatal("keyboard ran the covered check")
	}
	d.Position.Set(1)
	tt.Advance(time.Second)
	focusNext()
	if d.Runs.Peek() != initial+1 {
		t.Fatal("visible check was not reachable")
	}
}

func TestCompareVisibleCheckboxWithClippedLabel(t *testing.T) {
	d := compareLiveDemo{}
	tt := newGalleryTester(t, func() { renderCompareLiveDemo(&d, false) }, 520, 650)
	tt.SetLocale("en")
	d.Position.Set(.5)
	tt.Advance(time.Second)
	item, ok := tt.AccessByRole(ui.RoleCheckBox, compareCopy("en", "Task1"))
	if !ok {
		t.Fatal("missing first checkbox")
	}
	before := d.Tasks[0].Peek()
	tt.ClickAt(ui.Point{X: item.Bounds.X + 10, Y: item.Bounds.Center().Y})
	if d.Tasks[0].Peek() == before {
		t.Fatal("visible box with a clipped label did not toggle")
	}
	d.Position.Set(.02)
	tt.Advance(time.Second)
	if err := tt.Focus(compareCopy("en", "LiveAria")); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if tt.Focused(item.Name) {
		t.Fatal("Tab reached the completely hidden checkbox")
	}
}
