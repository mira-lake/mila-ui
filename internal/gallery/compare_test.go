package gallery

import (
	"strings"
	"testing"
	"time"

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
			entry, ok := LookupCatalogID(tc.id)
			if !ok {
				t.Fatalf("missing catalog entry %s", tc.id)
			}
			if entry.Code != tc.code {
				t.Fatalf("entry %s code = %q, want %q", tc.id, entry.Code, tc.code)
			}
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.code)
			tt := ui.NewTester(s.View, 1280, 960)
			if !tt.HasText(tc.code) {
				t.Fatalf("gallery view missing form code %s", tc.code)
			}
			if tt.HasText("compareSection") || tt.HasText("catalog_compare_") {
				t.Fatalf("untranslated locale key rendered on %s", tc.code)
			}
			var code string
			switch tc.code {
			case "Compare-01":
				code = compareSliderCode(&s.Compare.Slider)
			case "Compare-02":
				code = compareLiveCode(&s.Compare.Live)
			case "Compare-03":
				code = compareWipeCode(&s.Compare.Wipe)
				if !strings.Contains(code, "model.Pane") {
					t.Fatalf("Compare-03 code should bind model.Pane, got:\n%s", code)
				}
				btn, ok := tt.AccessByRole(ui.RoleButton, compareCopy("zh-Hans", "ToggleSweep"))
				if !ok {
					t.Fatalf("missing Compare-03 sweep toggle button")
				}
				tt.ClickAt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
				tt.Advance(700 * time.Millisecond)
				if s.Compare.Wipe.Pane != "after" || s.Compare.Wipe.Switches != 1 {
					t.Fatalf("Compare-03 toggle did not switch pane: pane=%q switches=%d", s.Compare.Wipe.Pane, s.Compare.Wipe.Switches)
				}
			}
			if !strings.Contains(code, tc.snippet) {
				t.Fatalf("%s example code missing %q:\n%s", tc.code, tc.snippet, code)
			}
		})
	}

	// Verify compact browser preview cards render live content cleanly.
	s := New()
	defer s.Close()
	for _, id := range []string{compareSliderID, compareLiveID, compareWipeID} {
		entry, ok := LookupCatalogID(id)
		if !ok {
			t.Fatalf("missing catalog entry %s", id)
		}
		fn := selectCatalogPreview(entry)
		tp := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(s.Appearance.Theme)
			ui.Box(c).Size(320, 140).Children(func() { fn(s, c) })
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
			s.Compare.Slider.Position = 0
			s.Compare.Slider.Reduced = true
			tt.Frame()
		}},
		{"compare-02-live-dark", "Compare-02", theme.AppearanceDark, nil},
		{"compare-03-wipe-mid", "Compare-03", theme.AppearanceDark, func(s *State, tt *ui.Tester) {
			s.Compare.Wipe.Pane = "after"
			tt.Frame()
			tt.Advance(140 * time.Millisecond)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.Appearance = theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			s.Dark = tc.mode != theme.AppearanceLight
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.code)
			tt := ui.NewTester(s.View, 1180, 740)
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
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		renderCompareConsolePane(c, &scroll, false)
	}, 640, 320)
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText(compareConsoleEntries[0].line) {
		t.Fatal("compare console pane did not render package-level entry")
	}
}
