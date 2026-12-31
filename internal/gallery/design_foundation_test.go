package gallery

import (
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFoundationGuidanceStatesAndComposedToolbar(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			for _, language := range []string{"zh-Hans", "en"} {
				t.Run(fmt.Sprintf("%d/%v/%s", width, dark, language), func(t *testing.T) {
					s := New()
					t.Cleanup(s.Close)
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/DesignFoundation-01")
					tt := newGalleryTester(t, s.View, float32(width), 900)
					tt.SetLocale(language)
					jump := func(key string) {
						t.Helper()
						if width < 1200 {
							mustClick(t, tt, galleryText(language, "shellContents"))
						}
						mustClick(t, tt, galleryText(language, "browserContents01", map[string]any{"section": foundationCopy(language, key)}))
						tt.Frame()
						tt.Frame()
					}
					jump("States")
					busy, ok := tt.AccessByRole(ui.RoleButton, foundationCopy(language, "Busy"))
					if !ok || !busy.Busy || !busy.Disabled {
						t.Fatal("busy specimen lost native availability semantics")
					}
					unavailable, ok := tt.AccessByRole(ui.RoleButton, foundationCopy(language, "Unavailable"))
					if !ok || !unavailable.Disabled || unavailable.Busy {
						t.Fatal("unavailable specimen was confused with ongoing work")
					}
					mustClick(t, tt, foundationCopy(language, "Selected"))
					selected, ok := tt.AccessByRole(ui.RoleToggleButton, foundationCopy(language, "Selected"))
					if !ok || selected.Checked {
						t.Fatal("selection specimen did not toggle independently")
					}
					tt.Advance(time.Second)
					if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
						t.Fatal("static busy specimen kept the reading page animating")
					}
					shot(t, tt, fmt.Sprintf("foundation-states-%d-%v-%s", width, dark, language))
					jump("Composition")
					fast, ok := tt.AccessByRole(ui.RoleToggleButton, foundationCopy(language, "Fast"))
					if !ok || !fast.Checked {
						t.Fatal("toolbar inherited the separate state specimen's selection")
					}
					mode := fmt.Sprintf("%s，切换到%s", foundationCopy(language, "Review"), foundationCopy(language, "Edit"))
					if language == "en" {
						mode = "Review, switch to Edit"
					}
					for _, label := range []string{mode, foundationCopy(language, "Fast"), foundationCopy(language, "Apply")} {
						item, ok := tt.AccessNamed(label)
						if !ok || item.Offscreen || item.Bounds.X < 0 || item.Bounds.X+item.Bounds.W > float32(width) || item.Bounds.Y < 0 || item.Bounds.Y+item.Bounds.H > 900 {
							t.Fatalf("toolbar control %q is outside the visible composition: %+v", label, item)
						}
						mustClick(t, tt, label)
					}
					fast, ok = tt.AccessByRole(ui.RoleToggleButton, foundationCopy(language, "Fast"))
					if !ok || fast.Checked || !tt.HasText(foundationCopy(language, "ApplyFeedback")) {
						t.Fatal("toolbar choices or click receipt did not update")
					}
					shot(t, tt, fmt.Sprintf("foundation-composition-%d-%v-%s", width, dark, language))
					jump("Typography")
					if r, ok := tt.Find(foundationCopy(language, "TitleSample")); !ok || r.X < 0 || r.X+r.W > float32(width) {
						t.Fatal("grouped interface title overflowed the reading column")
					}
					shot(t, tt, fmt.Sprintf("foundation-type-%d-%v-%s", width, dark, language))
					jump("ReadingTypography")
					heading := strings.TrimPrefix(strings.SplitN(foundationCopy(language, "ReadingSource"), "\n", 2)[0], "## ")
					item, ok := tt.AccessByRole(ui.RoleHeading, heading)
					if !ok || item.Offscreen || item.Bounds.X < 0 || item.Bounds.X+item.Bounds.W > float32(width) || item.Bounds.Y < 0 || item.Bounds.Y+item.Bounds.H > 900 {
						t.Fatalf("real Markdown specimen did not fit: %+v", item)
					}
					tt.ClickAt(ui.Point{X: item.Bounds.X + 2, Y: item.Bounds.Y + item.Bounds.H/2})
					tt.Key(ui.Cmd, ui.KeyA)
					tt.Key(ui.Cmd, ui.KeyC)
					if !strings.Contains(tt.Clipboard(), heading) || strings.Contains(tt.Clipboard(), "## ") {
						t.Fatal("foundation reading specimen lost native rendered selection/copy")
					}
					tt.Advance(600 * time.Millisecond)
					tt.ClickAt(ui.Point{X: item.Bounds.X + 2, Y: item.Bounds.Y + item.Bounds.H/2})
					shot(t, tt, fmt.Sprintf("foundation-reading-%d-%v-%s", width, dark, language))
				})
			}
		}
	}
}

// TestFoundationGuidanceUsageCompiles verifies that every foundation reading
// page emits its compiled examples/foundation/ snippets in exact section render
// order and that every snippet parses as valid Go statements.
func TestFoundationGuidanceUsageCompiles(t *testing.T) {
	pages := []struct {
		formCode string
		sections []string
	}{
		{
			formCode: "DesignFoundation-01",
			sections: []string{"surfaces", "colors", "emphasis", "states", "composition", "type", "reading-type", "geometry", "sizes"},
		},
		{
			formCode: "DesignFoundation-02",
			sections: []string{"theme-try-on", "three-modes", "status-tones", "accent-tones", "live-catalog", "chart-series"},
		},
		{
			formCode: "DesignFoundation-03",
			sections: []string{"type-ramp", "space-radius", "elevation-shadows", "control-alignment", "motion-scale"},
		},
		{
			formCode: "DesignFoundation-04",
			sections: []string{"state-matrix", "selection-markers", "style-recipes"},
		},
	}

	fset := token.NewFileSet()
	for _, page := range pages {
		entry, ok := LookupCatalogCode(page.formCode)
		if !ok || entry.readingSections == nil {
			t.Fatalf("missing reading-page catalog entry for %s", page.formCode)
		}
		wantSnippets := make([]string, 0, len(page.sections))
		for _, section := range page.sections {
			code := page.formCode + "#" + section
			snippet, srcPath, ok := compiledGalleryExample(code)
			if !ok || strings.TrimSpace(snippet) == "" {
				t.Fatalf("missing compiled example for %s", code)
			}
			if !strings.HasPrefix(srcPath, "examples/foundation/") {
				t.Fatalf("%s sourcePath = %q, want prefix examples/foundation/", code, srcPath)
			}
			if _, err := parser.ParseFile(fset, code+".go", "package example\nfunc view() {\n"+snippet+"\n}\n", 0); err != nil {
				t.Fatalf("%s compiled snippet failed syntax check: %v\n%s", code, err, snippet)
			}
			wantSnippets = append(wantSnippets, snippet)
		}

		// Render the actual reading page and confirm emitted snippets match compiled
		// section examples in exact render order.
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + page.formCode)
		var captured []string
		s.Browser.captureExampleCode = func(code string) {
			if !slices.Contains(captured, code) {
				captured = append(captured, code)
			}
		}
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			ui.Show(func() bool { return c.Locale() == "en" }, s.View)
		}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		s.Close()

		if len(captured) != len(wantSnippets) {
			t.Fatalf("%s rendered %d snippet(s), want %d", page.formCode, len(captured), len(wantSnippets))
		}
		for i := range wantSnippets {
			if captured[i] != wantSnippets[i] {
				t.Fatalf("%s rendered snippet[%d] (%s#%s) drifted from compiled example\ngot:\n%s\nwant:\n%s",
					page.formCode, i, page.formCode, page.sections[i], captured[i], wantSnippets[i])
			}
		}
	}
}

func TestFoundationCopyMovesBetweenSwatches(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
	s.RestoreBrowserLocation("#components/DesignFoundation-01")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	tt.Frame()

	// Two identical color values, followed by a swatch in another section.
	swatches := []string{
		foundationCopy("en", "TokenBackground") + " t.Background #000000",
		foundationCopy("en", "TokenSurface") + " t.Surface #000000",
		foundationCopy("en", "Brand") + " p.Brand.Primary " + theme.FormatHex(s.Appearance.Tokens().Brand.Primary),
	}
	copied := galleryText("en", "documentCodeCopied")
	var previous string
	for _, name := range swatches {
		if err := tt.Focus(name); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnter)
		receipt := foundationCopy("en", "CopiedToken") + ": " + tt.Clipboard()
		if !tt.HasExactText(receipt) || previous != "" && tt.HasExactText(previous) {
			t.Fatalf("expected %q to replace %q", receipt, previous)
		}
		previous = receipt
		for _, other := range swatches {
			row, ok := tt.AccessByRole(ui.RoleButton, other)
			if !ok || strings.Contains(row.Description, copied) != (other == name) {
				t.Fatalf("expected only %q to show a receipt, got %q: %+v", name, other, row)
			}
		}
	}
}

func TestFoundationSurfacesOLEDHighContrastAndCopy(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{
		Mode:             theme.AppearanceBlack,
		PanelMaterial:    theme.PanelTranslucent,
		HighContrastDiff: true,
	}))
	if !s.HighContrastDiff || s.HighContrast {
		t.Fatalf("AdoptAppearance did not sync HighContrast/HighContrastDiff: hc=%v hcd=%v", s.HighContrast, s.HighContrastDiff)
	}
	s.RestoreBrowserLocation("#components/DesignFoundation-01")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if !tt.HasText(foundationCopy("zh-Hans", "OLEDContractTitle")) {
		t.Fatal("missing OLED contract heading on DesignFoundation-01")
	}
	if !tt.HasText("#000000") {
		t.Fatal("missing live #000000 hex value in OLED mode")
	}

	// Copy a token swatch and verify clipboard + receipt.
	background := foundationCopy("zh-Hans", "TokenBackground") + " t.Background #000000"
	mustClick(t, tt, background)
	if got := tt.Clipboard(); got != "t.Background (#000000)" {
		t.Fatalf("copied swatch = %q, want %q", got, "t.Background (#000000)")
	}
	if !tt.HasText(foundationCopy("zh-Hans", "CopiedToken") + ": t.Background (#000000)") {
		t.Fatal("missing copy feedback receipt")
	}
	first, _ := tt.AccessByRole(ui.RoleButton, background)
	if !strings.Contains(first.Description, galleryText("zh-Hans", "documentCodeCopied")) {
		t.Fatalf("missing local copy receipt: %+v", first)
	}

	// Keep a retry in flight while moving to another swatch of the same color.
	copies := &s.designFoundationDemo().clipboard
	late := copies.current.begin(tt.Clipboard())
	tt.FailClipboard(errors.New("denied"))
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	late(nil)
	tt.Frame()
	surface := foundationCopy("zh-Hans", "TokenSurface") + " t.Surface #000000"
	first, _ = tt.AccessByRole(ui.RoleButton, background)
	second, _ := tt.AccessByRole(ui.RoleButton, surface)
	if strings.Contains(first.Description, galleryText("zh-Hans", "documentCodeCopied")) ||
		!strings.Contains(second.Description, galleryText("zh-Hans", "documentCodeCopyFailed")) ||
		!tt.Focused(surface) || !tt.HasExactText(foundationCopy("zh-Hans", "CopyFailed")) {
		t.Fatalf("failed copy lost its target or accepted a late success: %+v, %+v", first, second)
	}
	tt.FailClipboard(nil)
	tt.Key(0, ui.KeySpace)
	tt.Advance(4 * time.Second)
	second, _ = tt.AccessByRole(ui.RoleButton, surface)
	if tt.Clipboard() != "t.Surface (#000000)" || strings.Contains(second.Description, galleryText("zh-Hans", "documentCodeCopied")) ||
		!tt.HasExactText(foundationCopy("zh-Hans", "CopiedToken")+": "+tt.Clipboard()) {
		t.Fatal("retry should keep the full receipt after the local mark clears")
	}

	// Toggle High Contrast on and verify Mode + PanelMaterial + HighContrastDiff all persist across mode switches.
	contrast := foundationCopy("zh-Hans", "HighContrast")
	toggle, ok := foundationBounds(tt, ui.RoleToggleButton, contrast)
	if !ok || toggle.H <= 0 {
		t.Fatalf("missing high contrast toggle: %+v", toggle)
	}
	doc := s.documentState()
	viewport := doc.viewport.Bounds()
	doc.Scroll.ScrollTo(0, doc.Scroll.Y()+toggle.Center().Y-viewport.Center().Y)
	tt.Frame()
	control, ok := tt.AccessByRole(ui.RoleToggleButton, contrast)
	if !ok || control.Offscreen || control.Checked || control.Bounds.H < toggle.H-1 {
		t.Fatalf("high contrast toggle is not fully visible and off: before=%+v viewport=%+v after=%+v", toggle, viewport, control)
	}
	mustClick(t, tt, contrast)
	if control, ok := tt.AccessByRole(ui.RoleToggleButton, contrast); !ok || !control.Checked {
		t.Fatal("click did not enable the high contrast toggle")
	}
	if !s.HighContrast || !s.Appearance.Options.HighContrast || !s.Appearance.Options.HighContrastDiff || s.Appearance.Options.PanelMaterial != theme.PanelTranslucent {
		t.Fatalf("setHighContrast dropped AppearanceOptions: %+v", s.Appearance.Options)
	}
	s.selectAppearance(theme.AppearanceLight)
	tt.Frame()
	if !s.HighContrast || !s.HighContrastDiff || theme.ModeOf(s.Appearance.Theme) != theme.AppearanceLight || s.Appearance.Options.PanelMaterial != theme.PanelTranslucent {
		t.Fatalf("selectAppearance dropped AppearanceOptions: %+v", s.Appearance.Options)
	}

	// Jump to Geometry section and verify live spacing/radius rulers render without drift.
	mustClick(t, tt, galleryText("zh-Hans", "browserContents01", map[string]any{"section": foundationCopy("zh-Hans", "Geometry")}))
	tt.Frame()
	tt.Frame()
	wantPanelRadius := fmt.Sprintf("RadiusPanel · %g", theme.TokensFor(nil).Radius.Panel)
	wantControlRadius := fmt.Sprintf("t.Radius · %g", theme.TokensFor(nil).Radius.Control)
	if !tt.HasText("SpaceControl · 12") || !tt.HasText(wantPanelRadius) || !tt.HasText(wantControlRadius) {
		t.Fatalf("geometry rulers drifted from live theme tokens: want %q and %q", wantPanelRadius, wantControlRadius)
	}
	if tt.HasText("RadiusPanel · 12") || tt.HasText("t.Radius · 6") {
		t.Fatal("stale hardcoded radii leaked into DesignFoundation-01 geometry rulers")
	}

	// Jump to Control scale section and verify live heights + usage guidance render.
	mustClick(t, tt, galleryText("zh-Hans", "browserContents01", map[string]any{"section": foundationCopy("zh-Hans", "Sizes")}))
	tt.Frame()
	tt.Frame()
	for _, key := range []string{"SizesMeaning", "SmallUsage", "MediumUsage", "LargeUsage"} {
		if !tt.HasText(foundationCopy("zh-Hans", key)) {
			t.Fatalf("missing control scale guidance %q on DesignFoundation-01", key)
		}
	}
}

func TestFoundationSemanticSystemPages(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		for _, lang := range []string{"zh-Hans", "en"} {
			t.Run(fmt.Sprintf("%s/%s", mode, lang), func(t *testing.T) {
				s := New()
				s.ComponentsOnly = true
				s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))

				// DesignFoundation-02: Semantic Color System, 8 Accent Tones & live catalog
				s.RestoreBrowserLocation("#components/DesignFoundation-02")
				t.Cleanup(s.Close)
				tt := newGalleryTester(t, s.View, 1440, 900)
				tt.SetLocale(lang)
				tt.Frame()
				if s.BrowserLocation() != "#components/DesignFoundation-02" {
					t.Fatalf("unexpected location: %s", s.BrowserLocation())
				}
				if !tt.HasText(foundationCopy(lang, "ModeMoonLight")) || !tt.HasText(foundationCopy(lang, "ModeOLEDBlack")) {
					t.Fatal("missing three-appearance comparison cards on DesignFoundation-02")
				}
				shot(t, tt, fmt.Sprintf("f02-modes-%s-%s", mode, lang))
				if !tt.HasText(galleryText(lang, "foundationNavStatus")) {
					t.Fatal("missing compact outline caption for status colors")
				}
				mustClick(t, tt, galleryText(lang, "browserContents01", map[string]any{"section": foundationCopy(lang, "StatusTonesTitle")}))
				tt.Frame()
				var nameWidth float32
				for _, key := range []string{"ToneNeutral", "ToneInfo", "ToneSuccess", "ToneWarning", "ToneDanger"} {
					r, ok := tt.Find(foundationCopy(lang, key))
					if !ok || r.W <= 0 || (nameWidth != 0 && math.Abs(float64(r.W-nameWidth)) > 1) {
						t.Fatalf("status label %s must line up with its siblings: %v, previous width %v", key, r, nameWidth)
					}
					nameWidth = r.W
				}
				mustClick(t, tt, galleryText(lang, "browserContents01", map[string]any{"section": foundationCopy(lang, "AccentTonesTitle")}))
				tt.Frame()
				if !tt.HasText(foundationCopy(lang, "AccentIndigo")) || !tt.HasText(foundationCopy(lang, "AccentGreen")) || !tt.HasText(foundationCopy(lang, "AccentPurple")) {
					t.Fatal("missing expanded 8 categorical Accent tone specimens on DesignFoundation-02")
				}
				if !tt.HasText(foundationCopy(lang, "StatusVsAccentNote")) {
					t.Fatal("missing Status vs Accent semantic-intent clarification on DesignFoundation-02")
				}
				mustClick(t, tt, galleryText(lang, "browserContents01", map[string]any{"section": foundationCopy(lang, "LiveCatalogTitle")}))
				tt.Frame()
				// Filter catalog to Status group and verify accessible toggle checked state + isolation
				mustClick(t, tt, foundationCopy(lang, "GroupStatus"))
				tt.Frame()
				if stBtn, ok := tt.AccessByRole(ui.RoleToggleButton, foundationCopy(lang, "GroupStatus")); !ok || !stBtn.Checked {
					t.Fatalf("GroupStatus filter lost accessible toggle checked state: ok=%v checked=%v", ok, stBtn.Checked)
				}
				if !tt.HasText("Status.Success.Text") {
					t.Fatal("status group filter did not show Status.Success.Text")
				}
				if tt.HasText("Surface.Canvas") {
					t.Fatal("status group filter leaked non-status Surface.Canvas token")
				}
				// Filter catalog to Border & Accent groups
				mustClick(t, tt, foundationCopy(lang, "GroupBorder"))
				tt.Frame()
				if !tt.HasText("Border.Control") || !tt.HasText("AA UI") {
					t.Fatal("border group filter did not show Border.Control with AA UI grade")
				}
				mustClick(t, tt, foundationCopy(lang, "GroupAccent"))
				tt.Frame()
				if !tt.HasText("Accent.Indigo.Text") || !tt.HasText("Accent.Green.Text") {
					t.Fatal("accent group filter did not show Accent.Indigo/Green tokens")
				}
				shot(t, tt, fmt.Sprintf("f02-catalog-%s-%s", mode, lang))
				// Toggle High Contrast AND High Contrast Diff inside live catalog settings
				mustClick(t, tt, foundationCopy(lang, "HighContrast"))
				tt.Frame()
				if !s.HighContrast || !s.Appearance.Options.HighContrast {
					t.Fatalf("high contrast toggle failed on DesignFoundation-02: %v", s.HighContrast)
				}
				mustClick(t, tt, foundationCopy(lang, "HighContrastDiff"))
				tt.Frame()
				if !s.HighContrastDiff || !s.Appearance.Options.HighContrastDiff {
					t.Fatalf("high contrast diff toggle failed on DesignFoundation-02: %v", s.HighContrastDiff)
				}
				mustClick(t, tt, foundationCopy(lang, "GroupProgress"))
				tt.Frame()
				if !tt.HasText("Progress.Track") || !tt.HasText("Progress.Active") || !tt.HasText("Progress.Complete") {
					t.Fatal("progress group filter did not show all three progress tokens")
				}
				if tt.HasText("Accent.Indigo.Text") {
					t.Fatal("progress group filter leaked an accent token")
				}

				// DesignFoundation-03: 11 Typography styles, spacing, shadows, control heights & motion
				s.RestoreBrowserLocation("#components/DesignFoundation-03")
				tt.Frame()
				wantTitleSample := fmt.Sprintf("%g · %s", theme.TokensFor(nil).Typography.Style(theme.TextTitle).Size, foundationCopy(lang, "RampSampleTitle"))
				wantSubheadingSample := fmt.Sprintf("%g · %s", theme.TokensFor(nil).Typography.Style(theme.TextSubheading).Size, foundationCopy(lang, "RampSampleSubheading"))
				if !tt.HasText("TextDisplay") || !tt.HasText("TextHeading") || !tt.HasText(foundationCopy(lang, "RampSampleHeading")) ||
					!tt.HasText(wantTitleSample) || !tt.HasText(wantSubheadingSample) {
					t.Fatalf("missing live 11-style TextStyle ramp samples (%q, %q) on DesignFoundation-03", wantTitleSample, wantSubheadingSample)
				}
				if tt.HasText("24 · "+foundationCopy(lang, "RampSampleTitle")) || tt.HasText("15 · "+foundationCopy(lang, "RampSampleSubheading")) {
					t.Fatal("stale hardcoded typography sizes leaked into DesignFoundation-03")
				}
				shot(t, tt, fmt.Sprintf("f03-type-%s-%s", mode, lang))
				mustClick(t, tt, galleryText(lang, "browserContents01", map[string]any{"section": foundationCopy(lang, "ElevationShadowsTitle")}))
				tt.Frame()
				if !tt.HasText("Shadow.Floating") || !tt.HasText("Shadow.Modal") {
					t.Fatal("missing elevation shadow specimens on DesignFoundation-03")
				}
				mustClick(t, tt, galleryText(lang, "browserContents01", map[string]any{"section": foundationCopy(lang, "ControlAlignmentTitle")}))
				tt.Frame()
				wantAlign := galleryText(lang, "foundationControlAlignRow", map[string]any{"token": "ControlHeightMedium", "height": fmt.Sprintf("%g", theme.ControlHeightMedium)})
				if !tt.HasText(wantAlign) {
					t.Fatalf("missing localized control alignment row label %q", wantAlign)
				}
				if lang == "zh-Hans" && tt.HasText("Segmented track adds outer frame") {
					t.Fatal("hardcoded English control alignment suffix leaked into zh-Hans")
				}
				shot(t, tt, fmt.Sprintf("f03-align-%s-%s", mode, lang))
				mustClick(t, tt, galleryText(lang, "browserContents01", map[string]any{"section": foundationCopy(lang, "MotionScaleTitle")}))
				tt.Frame()
				if !tt.HasText("DurationPress") || !tt.HasText("DurationRelease") {
					t.Fatal("missing tactile press/release motion tokens on DesignFoundation-03")
				}

				// DesignFoundation-04: Interactive State Matrix, Selection Markers, Recipes (incl. ControlStyle) & Governance
				s.RestoreBrowserLocation("#components/DesignFoundation-04")
				tt.Frame()
				if !tt.HasText(foundationCopy(lang, "StateFocusedSelected")) || !tt.HasText(foundationCopy(lang, "FocusRingSpecimen")) {
					t.Fatal("missing interactive state matrix or focus ring specimens on DesignFoundation-04")
				}
				if !tt.HasText(foundationCopy(lang, "BusyReduceMotionNote")) {
					t.Fatal("missing Processing (ReduceMotion) clarification on DesignFoundation-04")
				}
				shot(t, tt, fmt.Sprintf("f04-states-%s-%s", mode, lang))
				mustClick(t, tt, galleryText(lang, "browserContents01", map[string]any{"section": foundationCopy(lang, "SelectionMarkersTitle")}))
				tt.Frame()
				for _, key := range []string{"SelectionMarkerBarTitle", "SelectionMarkerCheckTitle", "SelectionMarkerSegmentTitle"} {
					if !tt.HasText(foundationCopy(lang, key)) {
						t.Fatalf("missing selection marker convention %q on DesignFoundation-04", key)
					}
				}
				// Verify all three selection marker panels are genuinely interactive.
				barOverview := foundationCopy(lang, "SelectionMarkerItemOverview")
				barTokens := foundationCopy(lang, "SelectionMarkerItemTokens")
				if opt, ok := tt.AccessByRole(ui.RoleListItem, barTokens); !ok || !opt.Selected {
					t.Fatalf("leading-bar specimen did not expose selected option %q: ok=%v opt=%+v", barTokens, ok, opt)
				}
				overviewOpt, ok := tt.AccessByRole(ui.RoleListItem, barOverview)
				if !ok || overviewOpt.Bounds.W <= 0 {
					t.Fatalf("leading-bar specimen missing option %q: ok=%v opt=%+v", barOverview, ok, overviewOpt)
				}
				tt.ClickAt(overviewOpt.Bounds.Center())
				if opt, ok := tt.AccessByRole(ui.RoleListItem, barOverview); !ok || !opt.Selected {
					t.Fatalf("leading-bar specimen did not switch selection to %q: ok=%v opt=%+v", barOverview, ok, opt)
				}
				if opt, _ := tt.AccessByRole(ui.RoleListItem, barTokens); opt.Selected {
					t.Fatalf("leading-bar specimen kept stale selection on %q", barTokens)
				}

				checkCompact := foundationCopy(lang, "SelectionMarkerOptionCompact")
				checkStandard := foundationCopy(lang, "SelectionMarkerOptionStandard")
				if opt, ok := tt.AccessByRole(ui.RoleListItem, checkStandard); !ok || !opt.Selected {
					t.Fatalf("checkmark specimen did not expose selected option %q: ok=%v opt=%+v", checkStandard, ok, opt)
				}
				mustClick(t, tt, checkCompact)
				if opt, ok := tt.AccessByRole(ui.RoleListItem, checkCompact); !ok || !opt.Selected {
					t.Fatalf("checkmark specimen did not switch selection to %q: ok=%v opt=%+v", checkCompact, ok, opt)
				}
				if opt, _ := tt.AccessByRole(ui.RoleListItem, checkStandard); opt.Selected {
					t.Fatalf("checkmark specimen kept stale selection on %q", checkStandard)
				}

				segCode := foundationCopy(lang, "SelectionMarkerSegCode")
				mustClick(t, tt, segCode)
				if opt, ok := tt.AccessByRole(ui.RoleRadio, segCode); !ok || !opt.Checked {
					t.Fatalf("segmented specimen did not switch selection to %q: ok=%v opt=%+v", segCode, ok, opt)
				}
				shot(t, tt, fmt.Sprintf("f04-selection-markers-%s-%s", mode, lang))
				mustClick(t, tt, galleryText(lang, "browserContents01", map[string]any{"section": foundationCopy(lang, "StyleRecipesTitle")}))
				tt.Frame()
				if !tt.HasText("tok.PanelStyle") || !tt.HasText("tok.ControlStyle") || !tt.HasText("tok.FloatingStyle") || !tt.HasText("tok.InteractiveStyle") || !tt.HasText("tok.DisabledStyle") {
					t.Fatal("missing style recipe cards (including ControlStyle) on DesignFoundation-04")
				}
				shot(t, tt, fmt.Sprintf("f04-recipes-%s-%s", mode, lang))
				mustClick(t, tt, galleryText(lang, "browserContents01", map[string]any{"section": foundationCopy(lang, "GovernanceContractTitle")}))
				tt.Frame()
				if !tt.HasText(foundationCopy(lang, "GovRuleRatchetTitle")) {
					t.Fatal("missing governance contract on DesignFoundation-04")
				}

				tt.Advance(time.Second)
				if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
					t.Fatal("foundation pages kept animations pending at rest")
				}
			})
		}
	}
}

func TestFoundationSemanticPagesNarrowViewportAndCopy(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
	s.RestoreBrowserLocation("#components/DesignFoundation-02")
	tt := newGalleryTester(t, s.View, 390, 900)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// Jump to Live Catalog on narrow viewport and click a token row to copy
	mustClick(t, tt, galleryText("zh-Hans", "shellContents"))
	mustClick(t, tt, galleryText("zh-Hans", "browserContents01", map[string]any{"section": foundationCopy("zh-Hans", "LiveCatalogTitle")}))
	tt.Frame()
	tt.Frame()
	mustClick(t, tt, foundationCopy("zh-Hans", "GroupSurface"))
	tt.Frame()
	mustClick(t, tt, "Surface.Canvas tok.Surface.Canvas #000000")
	if got := tt.Clipboard(); got != "tok.Surface.Canvas // #000000" {
		t.Fatalf("copied live catalog token = %q, want %q", got, "tok.Surface.Canvas // #000000")
	}
	if !tt.HasText(foundationCopy("zh-Hans", "CopiedToken") + ": tok.Surface.Canvas // #000000") {
		t.Fatal("missing live catalog copy receipt")
	}

	// Clipboard failure must clear stale receipt and show explicit failure message.
	tt.FailClipboard(errors.New("clipboard unavailable"))
	mustClick(t, tt, "Surface.Base tok.Surface.Base #000000")
	tt.Frame()
	if tt.HasText(foundationCopy("zh-Hans", "CopiedToken") + ": tok.Surface.Canvas // #000000") {
		t.Fatal("stale copy receipt remained after clipboard write failure")
	}
	if !tt.HasText(foundationCopy("zh-Hans", "CopyFailed")) {
		t.Fatal("missing CopyFailed feedback after clipboard write failure")
	}
	tt.FailClipboard(nil)

	// Open DesignFoundation-03 at 390 DIP and verify Motion Scale does not clip horizontally.
	s.RestoreBrowserLocation("#components/DesignFoundation-03")
	tt.Frame()
	mustClick(t, tt, galleryText("zh-Hans", "shellContents"))
	mustClick(t, tt, galleryText("zh-Hans", "browserContents01", map[string]any{"section": foundationCopy("zh-Hans", "MotionScaleTitle")}))
	tt.Frame()
	tt.Frame()
	if r, ok := tt.Find("DurationRelease · 450ms"); !ok || r.X < 0 || r.X+r.W > 390 {
		t.Fatalf("DurationRelease row overflowed 390 DIP viewport: ok=%v bounds=%+v", ok, r)
	}

	// Open DesignFoundation-04 and module overview at narrow width and verify idle stability.
	for _, route := range []string{"#components/DesignFoundation-04", "#components/module/design-foundations"} {
		s.RestoreBrowserLocation(route)
		tt.Frame()
		tt.Advance(time.Second)
		if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
			t.Fatalf("route %s kept animations pending at rest", route)
		}
	}
}

// Original bounds in the access tree include offscreen rows. AccessByRole
// clips the box to the viewport, which conceals wrapping and overflow.
func foundationBounds(tt *ui.Tester, role ui.AccessRole, name string) (ui.Rect, bool) {
	for _, node := range tt.AccessAll() {
		if (role == 0 || node.Role == role) && node.Name == name {
			return node.UnclippedBounds, true
		}
	}
	return ui.Rect{}, false
}

func TestFoundationMultiThemeTryOnWallAndLiveSwitcher(t *testing.T) {
	for _, lang := range []string{"zh-Hans", "en"} {
		t.Run(lang, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/DesignFoundation-02")
			tt := newGalleryTester(t, s.View, 1440, 1100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(lang)
			tt.Frame()

			for _, key := range []string{"TryOnRadiusLabel", "TryOnMaterialLabel", "TryOnTintLabel", "TryOnLayoutLabel"} {
				assertRecessedTrack(t, tt, foundationCopy(lang, key), theme.AppearanceDark)
			}

			// All 4 Light presets, 4 Dark presets, and Pure Black (OLED) must render side by side.
			for _, hex := range []string{"#f7f6f2", "#f3f1ec", "#eaeff5", "#fffcf0", "#1e1e1c", "#0e0e10", "#1a1917", "#11161d", "#000000"} {
				if !tt.HasText(hex) {
					t.Fatalf("missing candidate preset canvas hex %s on DesignFoundation-02", hex)
				}
			}
			// Verify real 2-up card bounds (2 cards on row 1, 2 cards on row 2, positive heights).
			lightCardNames := []string{
				foundationCopy(lang, "PresetMoonLight"),
				foundationCopy(lang, "PresetPaperSlate"),
				foundationCopy(lang, "PresetMistSlate"),
				foundationCopy(lang, "PresetPaperInk"),
			}
			getLightCardBounds := func() []ui.Rect {
				t.Helper()
				rects := make([]ui.Rect, 0, len(lightCardNames))
				for _, name := range lightCardNames {
					card, ok := foundationBounds(tt, ui.RoleGroup, name)
					if !ok {
						t.Fatalf("missing preset card group %q", name)
					}
					if card.W <= 0 || card.H <= 200 {
						t.Fatalf("preset card %q has invalid bounds %+v", name, card)
					}
					if card.X < 0 || card.X+card.W > 1440.5 {
						t.Fatalf("preset card %q overflowed 1440 DIP viewport: %+v", name, card)
					}
					rects = append(rects, card)
				}
				return rects
			}
			twoUp := getLightCardBounds()
			if math.Abs(float64(twoUp[0].Y-twoUp[1].Y)) > 1 || twoUp[1].X < twoUp[0].X+twoUp[0].W-1 {
				t.Fatalf("2-up row 1 cards are not side by side: c0=%+v c1=%+v", twoUp[0], twoUp[1])
			}
			if twoUp[2].Y < twoUp[0].Y+twoUp[0].H-1 || math.Abs(float64(twoUp[2].Y-twoUp[3].Y)) > 1 || twoUp[3].X < twoUp[2].X+twoUp[2].W-1 {
				t.Fatalf("2-up row 2 cards are not arranged below row 1: row1=%+v c2=%+v c3=%+v", twoUp[0], twoUp[2], twoUp[3])
			}
			// 8-family semantic ink + derived Moss swatches must be visible.
			for _, family := range []string{"Brand", "Blue", "Indigo", "Purple", "Teal", "Green", "Moss", "Amber", "Rose"} {
				if !tt.HasText(family) {
					t.Fatalf("missing ink swatch %q on Try-On Wall", family)
				}
			}
			shot(t, tt, "tryon-wall-dark-2up-"+lang)

			// Switch active Gallery window to Light Paper Slate via live switcher.
			paperSlateLabel := foundationCopy(lang, "TryOnLightPresetLabel") + " · " + foundationCopy(lang, "PresetPaperSlate")
			mustClick(t, tt, paperSlateLabel)
			tt.Frame()
			if s.Appearance.Options.Mode != theme.AppearanceLight || s.Appearance.Options.LightPreset != theme.PresetPaperSlate {
				t.Fatalf("Paper Slate switch failed: %+v", s.Appearance.Options)
			}
			wantPaper := style.Hex("#F3F1EC")
			if got := tt.Image().RGBAAt(1438, 2); got.R != wantPaper.R || got.G != wantPaper.G || got.B != wantPaper.B {
				t.Fatalf("window canvas after Paper Slate = %v, want %v", got, wantPaper)
			}
			shot(t, tt, "tryon-wall-paperslate-2up-"+lang)

			// Switch Dark preset to Quiet Noir and verify LightPreset is retained independently.
			quietNoirLabel := foundationCopy(lang, "TryOnDarkPresetLabel") + " · " + foundationCopy(lang, "PresetQuietNoir")
			mustClick(t, tt, quietNoirLabel)
			tt.Frame()
			if s.Appearance.Options.Mode != theme.AppearanceDark ||
				s.Appearance.Options.DarkPreset != theme.PresetQuietNoir ||
				s.Appearance.Options.LightPreset != theme.PresetPaperSlate {
				t.Fatalf("Quiet Noir switch dropped independent LightPreset: %+v", s.Appearance.Options)
			}
			wantNoir := style.Hex("#0E0E10")
			if got := tt.Image().RGBAAt(1438, 2); got.R != wantNoir.R || got.G != wantNoir.G || got.B != wantNoir.B {
				t.Fatalf("window canvas after Quiet Noir = %v, want %v", got, wantNoir)
			}

			// Switch RadiusStyle to Soft and PanelMaterial to Translucent.
			mustClick(t, tt, foundationCopy(lang, "RadiusSoft"))
			tt.Frame()
			if s.Appearance.Options.Radius != theme.RadiusSoft || s.Appearance.Theme.Radius != theme.RadiusTokensFor(theme.RadiusSoft).Control {
				t.Fatalf("RadiusSoft did not rebuild appearance cleanly: opts=%+v radius=%g", s.Appearance.Options, s.Appearance.Theme.Radius)
			}
			mustClick(t, tt, foundationCopy(lang, "MaterialTranslucent"))
			tt.Frame()
			if s.Appearance.Options.PanelMaterial != theme.PanelTranslucent || s.Appearance.Overlay.A == 255 {
				t.Fatalf("PanelTranslucent did not rebuild translucent overlay: opts=%+v alpha=%d", s.Appearance.Options, s.Appearance.Overlay.A)
			}

			// Switch back to Solid so portal overlay pixel assertions are exact opaque surfaces.
			mustClick(t, tt, foundationCopy(lang, "MaterialSolid"))
			tt.Frame()

			// Switch Accent swatch to Pine and then reset to Preset default.
			pineLabel := foundationCopy(lang, "TryOnAccentLabel") + " · " + foundationCopy(lang, "AccentPine")
			mustClick(t, tt, pineLabel)
			tt.Frame()
			if s.Appearance.Options.Accent != style.Hex("#2F7A52") {
				t.Fatalf("Accent Pine was not applied: %+v", s.Appearance.Options.Accent)
			}
			defaultAccentLabel := foundationCopy(lang, "TryOnAccentLabel") + " · " + foundationCopy(lang, "AccentDefault")
			mustClick(t, tt, defaultAccentLabel)
			tt.Frame()
			if s.Appearance.Options.Accent != (style.Color{}) {
				t.Fatalf("Accent reset failed: %+v", s.Appearance.Options.Accent)
			}

			// Switch Tint quick toggle 0% -> 100% -> 40%.
			mustClick(t, tt, foundationCopy(lang, "TryOnTint0"))
			tt.Frame()
			if !tt.HasText("Tint 0%") {
				t.Fatal("Tint 0% toggle did not update cards")
			}
			mustClick(t, tt, foundationCopy(lang, "TryOnTint100"))
			tt.Frame()
			if !tt.HasText("Tint 100%") {
				t.Fatal("Tint 100% toggle did not update cards")
			}
			mustClick(t, tt, foundationCopy(lang, "TryOnTint40"))
			tt.Frame()

			// Switch outer window to Light Paper Slate, then open the Light Paper Ink
			// card's scoped Portal Menu vs Quiet Noir card's scoped Portal Menu to
			// prove Portal overlays inherit each card's scoped appearance without leaking.
			mustClick(t, tt, paperSlateLabel)
			tt.Frame()

			scrollToTarget := func(label string) {
				t.Helper()
				for range 10 {
					bounds, ok := foundationBounds(tt, 0, label)
					if !ok {
						t.Fatalf("missing control %q", label)
					}
					if bounds.Y >= 90 && bounds.Y+bounds.H <= 1020 {
						return
					}
					delta := bounds.Y - 360
					s.documentState().Scroll.ScrollTo(0, max(float32(0), s.documentState().Scroll.Y()+delta))
					tt.Frame()
					tt.Frame()
				}
			}

			// Open Mist Slate card's scoped portal menu while on Light Paper Slate.
			mistMenuTrigger := foundationCopy(lang, "PresetMistSlate") + " · " + foundationCopy(lang, "TryOnMenuTrigger")
			scrollToTarget(mistMenuTrigger)
			mustClick(t, tt, mistMenuTrigger)
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleMenu, ""); !ok {
				t.Fatal("Mist Slate scoped portal menu did not open")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()

			// Scroll down to Dark band, open Quiet Noir's scoped portal menu while the
			// outer Gallery window is still Light Paper Slate, and verify the opened
			// menu paints Quiet Noir's dark overlay (#242429), not Light #ffffff!
			noirMenuTrigger := foundationCopy(lang, "PresetQuietNoir") + " · " + foundationCopy(lang, "TryOnMenuTrigger")
			scrollToTarget(noirMenuTrigger)
			mustClick(t, tt, noirMenuTrigger)
			tt.Frame()
			menuNode, ok := tt.AccessByRole(ui.RoleMenu, "")
			if !ok {
				t.Fatal("Quiet Noir scoped portal menu did not open")
			}
			wantNoirOverlay := style.Hex("#242429")
			px := tt.Image().RGBAAt(int(menuNode.Bounds.X+menuNode.Bounds.W-10), int(menuNode.Bounds.Y+10))
			if px.R != wantNoirOverlay.R || px.G != wantNoirOverlay.G || px.B != wantNoirOverlay.B {
				t.Fatalf("Quiet Noir scoped portal menu painted %v, want Quiet Noir overlay %v (leaked outer Light theme!)", px, wantNoirOverlay)
			}
			shot(t, tt, "tryon-wall-scoped-portal-noir-"+lang)
			tt.Key(0, ui.KeyEscape)
			tt.Frame()

			// Verify deferred virtualized ui.List inside Quiet Noir resolves Quiet Noir's
			// Action.Primary (#ededef) inside that specific list's bounds (after WithAppearance returns).
			noirListLabel := foundationCopy(lang, "PresetQuietNoir") + " · " + foundationCopy(lang, "TryOnDeferredListTitle")
			scrollToTarget(noirListLabel)
			listNode, ok := tt.AccessByRole(ui.RoleList, noirListLabel)
			if !ok {
				t.Fatalf("missing virtualized ui.List %q", noirListLabel)
			}
			tt.Scroll(listNode.Bounds.Center(), 0, 120)
			tt.Frame()
			tt.Frame()
			listNode, _ = tt.AccessByRole(ui.RoleList, noirListLabel)
			if !foundationTextInRect(tt, listNode.Bounds, "#ededef") {
				t.Fatalf("deferred virtualized ui.List in Quiet Noir card did not resolve #ededef within list bounds %+v", listNode.Bounds)
			}

			// Verify Quiet Noir's token filter input actually filters its virtualized list rows.
			noirInputLabel := foundationCopy(lang, "PresetQuietNoir") + " · " + foundationCopy(lang, "TryOnInputLabel")
			scrollToTarget(noirInputLabel)
			mustClick(t, tt, noirInputLabel)
			tt.Type("focus")
			tt.Frame()
			listNode, ok = tt.AccessByRole(ui.RoleList, noirListLabel)
			if !ok {
				t.Fatalf("Quiet Noir list disappeared after typing matching filter")
			}
			wantNoirFocus := theme.FormatHex(theme.NewAppearance(theme.AppearanceOptions{
				Mode:       theme.AppearanceDark,
				DarkPreset: theme.PresetQuietNoir,
			}).Tokens().Focus.Ring)
			if !foundationTextInRect(tt, listNode.Bounds, "Focus") || !foundationTextInRect(tt, listNode.Bounds, wantNoirFocus) {
				t.Fatalf("Quiet Noir filter input did not filter virtualized list to Focus (%s) within %+v", wantNoirFocus, listNode.Bounds)
			}
			if foundationTextInRect(tt, listNode.Bounds, "Canvas") {
				t.Fatalf("Quiet Noir filter input leaked unmatched Canvas row into filtered list %+v", listNode.Bounds)
			}
			// Non-matching query renders clean empty state without panicking, then clearing restores Canvas.
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("zzzz-no-match")
			tt.Frame()
			if !tt.HasText(foundationCopy(lang, "TryOnListEmpty")) {
				t.Fatal("missing empty-filter state in Try-On card list")
			}
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Key(0, ui.KeyBackspace)
			tt.Frame()
			listNode, ok = tt.AccessByRole(ui.RoleList, noirListLabel)
			if !ok || !foundationTextInRect(tt, listNode.Bounds, "Canvas") {
				t.Fatalf("clearing Quiet Noir filter did not restore Canvas row in list %+v", listNode.Bounds)
			}

			// Verify the didactic three-mode section below still renders Moon's canvas hexes (#f7f6f2 / #1e1e1c)
			// even while the active Gallery preset is Light Paper Slate + Dark Quiet Noir.
			mustClick(t, tt, galleryText(lang, "browserContents01", map[string]any{"section": foundationCopy(lang, "ThreeModesTitle")}))
			tt.Frame()
			tt.Frame()
			moonLightCard, ok := tt.Find(foundationCopy(lang, "ModeMoonLight"))
			if !ok || moonLightCard.H <= 0 {
				t.Fatal("missing three-mode Moon bright card")
			}
			if !tt.HasText("#f7f6f2") || !tt.HasText("#1e1e1c") {
				t.Fatal("three-mode didactic showcase drifted away from Moon canvas hexes after preset switch")
			}
			// The try-on wall also shows these colors. Each comparison title
			// must be visible with its own value immediately alongside it.
			nodes := tt.AccessAll()
			for _, pair := range []struct{ key, hex string }{
				{"ModeMoonLight", "#f7f6f2"}, {"ModeMoonDark", "#1e1e1c"}, {"ModeOLEDBlack", "#000000"},
			} {
				title := foundationCopy(lang, pair.key)
				found := false
				for i, n := range nodes {
					if n.Role != ui.RoleText || n.Name != title || n.Offscreen || n.Bounds.W <= 0 || n.Bounds.H <= 0 || i+1 == len(nodes) {
						continue
					}
					next := nodes[i+1]
					found = next.Role == ui.RoleText && next.Name == pair.hex && !next.Offscreen && next.Bounds.W > 0 && next.Bounds.H > 0 &&
						next.Bounds.X >= n.Bounds.X+n.Bounds.W-1 &&
						math.Abs(float64(next.Bounds.Center().Y-n.Bounds.Center().Y)) <= 1
					break
				}
				if !found {
					r, _ := foundationBounds(tt, ui.RoleText, title)
					t.Fatalf("missing visible comparison header %q at %v with canvas %s", title, r, pair.hex)
				}
			}

			// Toggle 4-up Panorama mode and verify all 4 Light cards sit side by side on row 1.
			s.documentState().Scroll.ScrollTo(0, 0)
			tt.Frame()
			mustClick(t, tt, foundationCopy(lang, "TryOnLayout4Up"))
			tt.Frame()
			fourUp := getLightCardBounds()
			for i := 1; i < len(fourUp); i++ {
				if math.Abs(float64(fourUp[i].Y-fourUp[0].Y)) > 1 {
					t.Fatalf("4-up Panorama card %d wrapped onto another row: c0=%+v c%d=%+v", i, fourUp[0], i, fourUp[i])
				}
				if fourUp[i].X < fourUp[i-1].X+fourUp[i-1].W-1 {
					t.Fatalf("4-up Panorama card %d overlapped card %d: prev=%+v cur=%+v", i, i-1, fourUp[i-1], fourUp[i])
				}
			}
			shot(t, tt, "tryon-wall-paperslate-4up-"+lang)

			tt.Advance(time.Second)
			if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
				t.Fatal("Try-On Wall kept animations pending at rest")
			}
		})
	}
}

func TestFoundationTryOnNarrowViewportNoOverflow(t *testing.T) {
	for _, width := range []int{320, 390} {
		for _, lang := range []string{"zh-Hans", "en"} {
			for _, route := range []string{"#components/DesignFoundation-02", "#components/module/design-foundations"} {
				t.Run(fmt.Sprintf("%d/%s/%s", width, lang, route), func(t *testing.T) {
					s := New()
					t.Cleanup(s.Close)
					s.ComponentsOnly = true
					s.RestoreBrowserLocation(route)
					tt := newGalleryTester(t, s.View, float32(width), 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
					tt.SetLocale(lang)
					tt.Frame()

					if route == "#components/module/design-foundations" {
						// Jump directly to DesignFoundation-02 inside the Design Foundations module.
						mustClick(t, tt, galleryText(lang, "shellContents"))
						e, _ := LookupCatalogCode("DesignFoundation-02")
						tocTitle := sidebarLabel(lang, e)
						if badge := sidebarBadge(e); badge != "" {
							tocTitle = badge + " · " + tocTitle
						}
						mustClick(t, tt, galleryText(lang, "browserContents01", map[string]any{"section": tocTitle}))
						tt.Frame()
						tt.Frame()
					}

					// Control deck must exist and stay within [0, width].
					deck, ok := foundationBounds(tt, ui.RoleGroup, foundationCopy(lang, "TryOnSwitcherTitle"))
					if !ok || deck.W <= 0 || deck.H <= 0 {
						t.Fatalf("missing Try-On control deck at %d DIP: ok=%v bounds=%+v", width, ok, deck)
					}
					if deck.X < -0.5 || deck.X+deck.W > float32(width)+0.5 {
						t.Fatalf("Try-On control deck overflowed %d DIP viewport: %+v", width, deck)
					}

					// Single-column Light cards must stack vertically with positive heights and zero horizontal overflow.
					c0, ok0 := foundationBounds(tt, ui.RoleGroup, foundationCopy(lang, "PresetMoonLight"))
					c1, ok1 := foundationBounds(tt, ui.RoleGroup, foundationCopy(lang, "PresetPaperSlate"))
					if !ok0 || !ok1 || c0.H <= 180 || c1.H <= 180 {
						t.Fatalf("missing single-column preset cards at %d DIP: c0=(%v %+v) c1=(%v %+v)", width, ok0, c0, ok1, c1)
					}
					if c1.Y < c0.Y+c0.H-1 {
						t.Fatalf("narrow %d DIP cards did not stack single-column: c0=%+v c1=%+v", width, c0, c1)
					}

					// Check EVERY visible control inside the Try-On deck and first cards stays within [0, width].
					checkLimitBottom := c1.Y + c1.H + 2
					for _, n := range tt.AccessAll() {
						if n.UnclippedBounds.W <= 0 || n.UnclippedBounds.H <= 0 {
							continue
						}
						if n.UnclippedBounds.Y+n.UnclippedBounds.H < deck.Y || n.UnclippedBounds.Y > checkLimitBottom {
							continue
						}
						if n.UnclippedBounds.X < -0.5 || n.UnclippedBounds.X+n.UnclippedBounds.W > float32(width)+0.5 {
							t.Fatalf("narrow %d DIP node %q (role=%v) overflowed viewport: %+v", width, n.Name, n.Role, n.UnclippedBounds)
						}
					}
				})
			}
		}
	}
}

func TestFoundationTryOnCrossRouteTintSync(t *testing.T) {
	cases := []struct {
		name     string
		tint     theme.Tint
		wantKey  string
		wantText string
	}{
		{"mono-0", theme.TintPercent(0), "TryOnTint0", "Tint 0%"},
		{"vivid-100", theme.TintPercent(100), "TryOnTint100", "Tint 100%"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{
				Mode: theme.AppearanceDark,
				Tint: tc.tint,
			}))
			tt := newGalleryTester(t, s.View, 1440, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")

			// 1. Enter Design Foundations module stage directly with non-default Tint.
			s.RestoreBrowserLocation("#components/module/design-foundations")
			tt.Frame()
			e, _ := LookupCatalogCode("DesignFoundation-02")
			tocTitle := sidebarLabel("en", e)
			if badge := sidebarBadge(e); badge != "" {
				tocTitle = badge + " · " + tocTitle
			}
			mustClick(t, tt, galleryText("en", "browserContents01", map[string]any{"section": tocTitle}))
			tt.Frame()
			tt.Frame()

			wantRadio, ok := tt.AccessByRole(ui.RoleRadio, foundationCopy("en", tc.wantKey))
			if !ok || !wantRadio.Checked {
				t.Fatalf("module stage Tint radio %q not checked immediately: ok=%v checked=%v", tc.wantKey, ok, wantRadio.Checked)
			}
			defaultRadio, _ := tt.AccessByRole(ui.RoleRadio, foundationCopy("en", "TryOnTint40"))
			if defaultRadio.Checked {
				t.Fatal("module stage fell back to stale 40% Tint radio")
			}
			if !tt.HasText(tc.wantText) || tt.HasText("Tint 40%") {
				t.Fatalf("module stage swatches did not reflect %s immediately", tc.wantText)
			}

			// 2. Navigate to standalone DesignFoundation-02 and verify the same Tint persists.
			s.RestoreBrowserLocation("#components/DesignFoundation-02")
			tt.Frame()
			wantRadio, ok = tt.AccessByRole(ui.RoleRadio, foundationCopy("en", tc.wantKey))
			if !ok || !wantRadio.Checked {
				t.Fatalf("standalone DesignFoundation-02 Tint radio %q not checked: ok=%v checked=%v", tc.wantKey, ok, wantRadio.Checked)
			}
			if !tt.HasText(tc.wantText) || tt.HasText("Tint 40%") {
				t.Fatalf("standalone DesignFoundation-02 swatches did not reflect %s", tc.wantText)
			}

			// 3. Toggle to the opposite extreme on standalone page and return to module stage.
			nextKey, nextText := "TryOnTint100", "Tint 100%"
			if tc.wantKey == "TryOnTint100" {
				nextKey, nextText = "TryOnTint0", "Tint 0%"
			}
			mustClick(t, tt, foundationCopy("en", nextKey))
			tt.Frame()

			s.RestoreBrowserLocation("#components/module/design-foundations")
			tt.Frame()
			tt.Frame()
			nextRadio, ok := tt.AccessByRole(ui.RoleRadio, foundationCopy("en", nextKey))
			if !ok || !nextRadio.Checked {
				t.Fatalf("returning to module stage lost updated Tint %q: ok=%v checked=%v", nextKey, ok, nextRadio.Checked)
			}
			if !tt.HasText(nextText) {
				t.Fatalf("returning to module stage did not render %s", nextText)
			}
		})
	}
}

func foundationTextInRect(tt *ui.Tester, container ui.Rect, want string) bool {
	for _, n := range tt.AccessAll() {
		if n.Name != want {
			continue
		}
		if n.Bounds.W <= 0 || n.Bounds.H <= 0 {
			continue
		}
		if n.Bounds.X >= container.X-1 && n.Bounds.X+n.Bounds.W <= container.X+container.W+1 &&
			n.Bounds.Y >= container.Y-1 && n.Bounds.Y+n.Bounds.H <= container.Y+container.H+1 {
			return true
		}
	}
	return false
}

func TestTryOnDeferredListUsesRowContextTokens(t *testing.T) {
	outerApp := theme.NewAppearance(theme.AppearanceOptions{
		Mode:       theme.AppearanceDark,
		Typography: theme.TypographyOptions{BaseSize: 12},
	})
	smallApp := theme.NewAppearance(theme.AppearanceOptions{
		Mode:        theme.AppearanceLight,
		LightPreset: theme.PresetMoon,
		Typography:  theme.TypographyOptions{BaseSize: 12},
	})
	largeApp := theme.NewAppearance(theme.AppearanceOptions{
		Mode:        theme.AppearanceLight,
		LightPreset: theme.PresetPaperInk,
		Typography:  theme.TypographyOptions{BaseSize: 16},
	})
	smallHex := theme.FormatHex(smallApp.Tokens().Surface.Canvas)
	largeHex := theme.FormatHex(largeApp.Tokens().Surface.Canvas)
	if smallHex == largeHex {
		t.Fatalf("expected distinct canvas hexes for test presets, both %q", smallHex)
	}

	smallCard, largeCard := newFoundationTryOnCard(), newFoundationTryOnCard()
	tt := newGalleryTester(t, func() {
		theme.AdoptAppearance(outerApp)
		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(16), style.Padding(12)).Children(func() {
			theme.WithAppearance(smallApp, func() {
				renderTryOnDeferredList(smallCard, func() string { return "Moon Light" }, nil)
			}).Style(style.Width(260))
			theme.WithAppearance(largeApp, func() {
				renderTryOnDeferredList(largeCard, func() string { return "Paper Ink" }, nil)
			}).Style(style.Width(260))
		})
	}, 600, 200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	smallRect, okSmall := tt.Find(smallHex)
	largeRect, okLarge := tt.Find(largeHex)
	if !okSmall || !okLarge {
		t.Fatalf("missing deferred row hex labels: small(%q)=%v large(%q)=%v texts=%v", smallHex, okSmall, largeHex, okLarge, tt.Texts())
	}
	if largeRect.H <= smallRect.H || largeRect.W <= smallRect.W {
		t.Fatalf("deferred list row did not apply scoped typography: small=%+v large=%+v", smallRect, largeRect)
	}
}

func TestFoundationThreeModesCacheReusesAndInvalidates(t *testing.T) {
	var cache foundationThreeModesCache
	base := theme.AppearanceOptions{
		Mode:        theme.AppearanceDark,
		LightPreset: theme.PresetPaperSlate,
		DarkPreset:  theme.PresetQuietNoir,
	}
	first := cache.ensure(base)
	if !cache.ready {
		t.Fatal("three-modes cache did not mark ready")
	}
	if first[0].Mode != theme.AppearanceLight || first[1].Mode != theme.AppearanceDark || first[2].Mode != theme.AppearanceBlack {
		t.Fatalf("unexpected cached modes: %v, %v, %v", first[0].Mode, first[1].Mode, first[2].Mode)
	}

	// Switching only the active mode or preset keeps the Moon three-modes cache valid.
	keyBefore := cache.key
	sameModeChange := base
	sameModeChange.Mode = theme.AppearanceLight
	sameModeChange.LightPreset = theme.PresetMistSlate
	sameModeChange.DarkPreset = theme.PresetMidnightSlate
	second := cache.ensure(sameModeChange)
	if cache.key != keyBefore || second != first {
		t.Fatal("mode/preset-only change unnecessarily invalidated Moon three-modes cache")
	}

	// Changing shared appearance options (accent, contrast, typography) invalidates immediately.
	updated := base
	updated.HighContrast = true
	updated.Typography.BaseSize = 16
	third := cache.ensure(updated)
	if !third[0].HighContrast || third[0].Typography.Body != 16 {
		t.Fatalf("three-modes cache did not invalidate on option change: hc=%v body=%.1f", third[0].HighContrast, third[0].Typography.Body)
	}
}

func TestFoundationTryOnCacheKeyTracksTypographyAndHostFont(t *testing.T) {
	st := newFoundationTryOnState()
	base := theme.AppearanceOptions{Mode: theme.AppearanceDark}
	const hostA = "Mila UI Geist, Mila UI Noto Sans SC, system-ui"
	const hostB = "Custom Sans, Mila UI Noto Sans SC, system-ui"

	st.ensureAppearances(base, hostA)
	if len(st.lightApps) == 0 || len(st.darkApps) == 0 || st.oledApp == nil {
		t.Fatal("ensureAppearances did not populate preset appearances")
	}
	firstLight := st.lightApps[0]
	if firstLight.Theme.Font != hostA {
		t.Fatalf("initial try-on appearance font = %q, want %q", firstLight.Theme.Font, hostA)
	}

	// Identical options and host font reuse cached appearances.
	st.ensureAppearances(base, hostA)
	if st.lightApps[0] != firstLight {
		t.Fatal("identical options rebuilt cached try-on appearances")
	}

	// Changing ReadingSize invalidates the cache immediately.
	withReading := base
	withReading.Typography.ReadingSize = 20
	st.ensureAppearances(withReading, hostA)
	if st.lightApps[0] == firstLight || st.lightApps[0].Tokens().Typography.ReadingSize != 20 {
		t.Fatalf("ReadingSize change did not invalidate try-on cache: reading=%.1f", st.lightApps[0].Tokens().Typography.ReadingSize)
	}
	afterReading := st.lightApps[0]

	// Changing MonoFont invalidates the cache immediately.
	withMono := withReading
	withMono.Typography.MonoFont = "JetBrains Mono"
	st.ensureAppearances(withMono, hostA)
	if st.lightApps[0] == afterReading || !strings.HasPrefix(st.lightApps[0].Tokens().Typography.MonoFont, "JetBrains Mono") {
		t.Fatalf("MonoFont change did not invalidate try-on cache: mono=%q", st.lightApps[0].Tokens().Typography.MonoFont)
	}
	afterMono := st.lightApps[0]

	// Changing host font invalidates the cache when UIFont is empty.
	st.ensureAppearances(withMono, hostB)
	if st.lightApps[0] == afterMono || st.lightApps[0].Theme.Font != hostB {
		t.Fatalf("hostFont change did not invalidate try-on cache: font=%q want %q", st.lightApps[0].Theme.Font, hostB)
	}

	// Setting explicit UIFont overrides hostFont and invalidates cleanly.
	withUI := withMono
	withUI.Typography.UIFont = "Inter"
	st.ensureAppearances(withUI, hostB)
	if !strings.HasPrefix(st.lightApps[0].Theme.Font, "Inter") {
		t.Fatalf("UIFont change did not propagate into try-on appearance: font=%q", st.lightApps[0].Theme.Font)
	}
}

func TestFoundationTryOnWallHeightAndPresetStability(t *testing.T) {
	t.Run("preset-switcher-stability", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/DesignFoundation-02")
		tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		// Switching top preset buttons must not shift sibling preset targets.
		darkHeading := foundationCopy("en", "TryOnDarkPresetLabel")
		quietLabel := darkHeading + " · " + foundationCopy("en", "PresetQuietNoir")
		graphiteLabel := darkHeading + " · " + foundationCopy("en", "PresetGraphiteEmber")
		oledLabel := darkHeading + " · " + foundationCopy("en", "PresetOLEDShort")
		quietBefore, okQ := tt.AccessByRole(ui.RoleButton, quietLabel)
		graphiteBefore, okG := tt.AccessByRole(ui.RoleButton, graphiteLabel)
		oledBefore, okO := tt.AccessByRole(ui.RoleButton, oledLabel)
		if !okQ || !okG || !okO {
			t.Fatalf("missing dark preset buttons: quiet=%v graphite=%v oled=%v", okQ, okG, okO)
		}
		tt.ClickAt(quietBefore.Bounds.Center())
		tt.Frame()
		quietAfter, okQ2 := tt.AccessByRole(ui.RoleButton, quietLabel)
		graphiteAfter, okG2 := tt.AccessByRole(ui.RoleButton, graphiteLabel)
		oledAfter, okO2 := tt.AccessByRole(ui.RoleButton, oledLabel)
		if !okQ2 || !okG2 || !okO2 {
			t.Fatal("preset buttons disappeared after switch")
		}
		if math.Abs(float64(quietAfter.Bounds.X-quietBefore.Bounds.X)) > 0.5 ||
			math.Abs(float64(quietAfter.Bounds.W-quietBefore.Bounds.W)) > 0.5 {
			t.Fatalf("Quiet Noir shifted or resized under pointer when selected: before=%+v after=%+v", quietBefore.Bounds, quietAfter.Bounds)
		}
		if math.Abs(float64(graphiteAfter.Bounds.X-graphiteBefore.Bounds.X)) > 0.5 ||
			math.Abs(float64(graphiteAfter.Bounds.Y-graphiteBefore.Bounds.Y)) > 0.5 {
			t.Fatalf("Graphite Ember shifted when switching presets: before=%+v after=%+v", graphiteBefore.Bounds, graphiteAfter.Bounds)
		}
		if math.Abs(float64(oledAfter.Bounds.X-oledBefore.Bounds.X)) > 0.5 ||
			math.Abs(float64(oledAfter.Bounds.Y-oledBefore.Bounds.Y)) > 0.5 {
			t.Fatalf("OLED Black shifted when switching presets: before=%+v after=%+v", oledBefore.Bounds, oledAfter.Bounds)
		}
	})

	t.Run("4up-card-height-and-compact-header", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/DesignFoundation-02")
		tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		// Switch to 4-up and check that activating or invoking card actions keeps card height constant.
		mustClick(t, tt, foundationCopy("en", "TryOnLayout4Up"))
		tt.Frame()
		mistName := foundationCopy("en", "PresetMistSlate")
		mistCardBefore, ok := tt.AccessByRole(ui.RoleGroup, mistName)
		if !ok {
			t.Fatalf("missing %q try-on card", mistName)
		}
		mustClick(t, tt, mistName+" · "+foundationCopy("en", "TryOnMenuTrigger"))
		tt.Frame()
		mustClick(t, tt, foundationCopy("en", "TryOnMenuApply"))
		tt.Frame()
		mistCardAfterApply, ok := tt.AccessByRole(ui.RoleGroup, mistName)
		if !ok {
			t.Fatalf("missing %q card after apply", mistName)
		}
		if math.Abs(float64(mistCardAfterApply.Bounds.H-mistCardBefore.Bounds.H)) > 0.5 {
			t.Fatalf("4-up card height jumped after menu apply: before=%.1f after=%.1f", mistCardBefore.Bounds.H, mistCardAfterApply.Bounds.H)
		}
		activeBtn, ok := tt.AccessByRole(ui.RoleButton, mistName+" · "+foundationCopy("en", "TryOnActivePreset"))
		if !ok || activeBtn.Bounds.W > 32 {
			t.Fatalf("4-up active header action should stay compact while preserving accessible label: ok=%v bounds=%+v", ok, activeBtn.Bounds)
		}
		mustClick(t, tt, mistName+" · "+foundationCopy("en", "TryOnMenuTrigger"))
		tt.Frame()
		mustClick(t, tt, foundationCopy("en", "TryOnMenuInspect"))
		tt.Frame()
		mistCardAfterAction, ok := tt.AccessByRole(ui.RoleGroup, mistName)
		if !ok || math.Abs(float64(mistCardAfterAction.Bounds.H-mistCardBefore.Bounds.H)) > 0.5 {
			t.Fatalf("4-up card height jumped after long inspect receipt: before=%.1f after=%.1f", mistCardBefore.Bounds.H, mistCardAfterAction.Bounds.H)
		}
	})
}

func TestDesignFoundation04CurrentRecipeMethodCopy(t *testing.T) {
	stale := []string{"ApplyInteractiveIn", "ApplyFocusRing", "ApplyDisabled", "ApplyPanel", "ApplyInset", "ApplyControl", "ApplyFloating", "ApplyToneInteractive"}
	required := map[string][]string{
		"InteractiveMatrixTitle": {"InteractiveStyle", "ConfigureFocusRing", "DisabledStyle"},
		"SelectionMarkerBarDesc": {"InteractiveStyle"},
		"StyleRecipesMeaning":    {"PanelStyle", "InsetStyle", "ControlStyle", "FloatingStyle", "InteractiveStyle", "ConfigureFocusRing", "DisabledStyle", "ToneInteractiveStyle"},
	}
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run(lang, func(t *testing.T) {
			for key, wantMethods := range required {
				text := foundationCopy(lang, key)
				for _, want := range wantMethods {
					if !strings.Contains(text, want) {
						t.Errorf("locale=%s key=%s missing current method %q: %q", lang, key, want, text)
					}
				}
				for _, old := range stale {
					if strings.Contains(text, old) {
						t.Errorf("locale=%s key=%s still mentions removed method %q: %q", lang, key, old, text)
					}
				}
			}
			controlDesc := foundationCopy(lang, "RecipeControlDesc")
			if lang == "en" && !strings.Contains(controlDesc, "InsetStyle") {
				t.Errorf("locale=%s key=RecipeControlDesc missing current method InsetStyle: %q", lang, controlDesc)
			}
			for _, old := range stale {
				if strings.Contains(controlDesc, old) {
					t.Errorf("locale=%s key=RecipeControlDesc still mentions removed method %q: %q", lang, old, controlDesc)
				}
			}
		})
	}
}

func TestFoundationMarkRTLReactiveAndPureDraw(t *testing.T) {
	markPixelCount := func(tt *ui.Tester, mark style.Color, x0, x1 int) int {
		want := color.RGBA{R: mark.R, G: mark.G, B: mark.B, A: mark.A}
		img := tt.Image()
		count := 0
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := x0; x < x1; x++ {
				if img.RGBAAt(x, y) == want {
					count++
				}
			}
		}
		return count
	}

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	markColor := app.Tokens().Selection.Mark

	t.Run("direction-and-reactive-selection", func(t *testing.T) {
		cases := []struct {
			name        string
			hasOverride bool
			dirOverride ui.Direction
			windowRTL   bool
			expectRight bool
		}{
			{name: "ltr", expectRight: false},
			{name: "window-rtl", windowRTL: true, expectRight: true},
			{name: "subtree-rtl", hasOverride: true, dirOverride: ui.RightToLeft, expectRight: true},
			{name: "subtree-ltr-in-rtl", hasOverride: true, dirOverride: ui.LeftToRight, windowRTL: true, expectRight: false},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				selected := ui.NewSignal(true)
				var row ui.Element
				tt := newGalleryTester(t, func() {
					theme.AdoptAppearance(app)
					box := ui.Box().Style(style.Width(120), style.Height(32))
					if tc.hasOverride {
						box.Direction(tc.dirOverride)
					}
					box.Children(func() {
						row = ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill))
						foundationMark(row, selected.Get)
					})
				}, 120, 32, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				if tc.windowRTL {
					tt.SetDirection(ui.RightToLeft)
				}
				tt.Frame()

				left := markPixelCount(tt, markColor, 0, 12)
				right := markPixelCount(tt, markColor, 108, 120)
				if tc.expectRight {
					if right == 0 || left != 0 {
						t.Fatalf("expected mark on right edge only: left=%d right=%d", left, right)
					}
				} else if left == 0 || right != 0 {
					t.Fatalf("expected mark on left edge only: left=%d right=%d", left, right)
				}

				selected.Set(false)
				tt.Frame()
				if left, right := markPixelCount(tt, markColor, 0, 12), markPixelCount(tt, markColor, 108, 120); left != 0 || right != 0 {
					t.Fatalf("deselected mark remained painted: left=%d right=%d", left, right)
				}

				selected.Set(true)
				tt.Frame()
				left = markPixelCount(tt, markColor, 0, 12)
				right = markPixelCount(tt, markColor, 108, 120)
				if tc.expectRight && right == 0 || !tc.expectRight && left == 0 {
					t.Fatalf("reselected mark did not repaint: left=%d right=%d", left, right)
				}

				// Steady repaints must not mutate tree structure, shape text, run bindings, or allocate in Draw.
				before := tt.Stats()
				markAllocs := testing.AllocsPerRun(20, func() {
					row.Repaint()
					tt.Frame()
				})
				after := tt.Stats()
				if after.Painted <= before.Painted {
					t.Fatal("row.Repaint did not repaint foundationMark row")
				}
				if after.Made != before.Made || after.Measured != before.Measured || after.Arranged != before.Arranged ||
					after.Shaped != before.Shaped || after.Bindings != before.Bindings {
					t.Fatalf("foundationMark repaint did unexpected work: made=%d measured=%d arranged=%d shaped=%d bindings=%d",
						after.Made-before.Made, after.Measured-before.Measured, after.Arranged-before.Arranged,
						after.Shaped-before.Shaped, after.Bindings-before.Bindings)
				}
				if markAllocs > 0 {
					t.Fatalf("foundationMark repaint allocated %.1f allocs/run, want 0", markAllocs)
				}
			})
		}
	})

	t.Run("foundation-option-rtl-click-and-focus", func(t *testing.T) {
		choice := ui.NewSignal("tokens")
		tt := newGalleryTester(t, func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(180), style.Gap(4)).Role(ui.RoleListBox).Label("Choices").Children(func() {
				foundationOption(choice, "overview", "Overview", false)
				foundationOption(choice, "tokens", "Tokens", false)
			})
		}, 200, 96, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()

		tokensOpt, ok := tt.AccessByRole(ui.RoleListItem, "Tokens")
		if !ok || !tokensOpt.Selected {
			t.Fatalf("missing initial selected Tokens option: ok=%v opt=%+v", ok, tokensOpt)
		}
		overviewOpt, ok := tt.AccessByRole(ui.RoleListItem, "Overview")
		if !ok || overviewOpt.Selected {
			t.Fatalf("missing initial unselected Overview option: ok=%v opt=%+v", ok, overviewOpt)
		}

		// Click real bounds of Overview in RTL: selection, focus, and right-edge mark all transfer cleanly.
		tt.ClickAt(overviewOpt.Bounds.Center())
		tt.Frame()
		if choice.Peek() != "overview" {
			t.Fatalf("choice = %q, want overview", choice.Peek())
		}
		overviewOpt, ok = tt.AccessByRole(ui.RoleListItem, "Overview")
		if !ok || !overviewOpt.Selected || !overviewOpt.Focused {
			t.Fatalf("Overview option did not gain selection and focus: ok=%v opt=%+v", ok, overviewOpt)
		}
		b := overviewOpt.Bounds
		img := tt.Image()
		want := color.RGBA{R: markColor.R, G: markColor.G, B: markColor.B, A: markColor.A}
		leftHits, rightHits := 0, 0
		for y := int(b.Y); y < int(b.Y+b.H); y++ {
			for x := int(b.X); x < int(b.X+10); x++ {
				if img.RGBAAt(x, y) == want {
					leftHits++
				}
			}
			for x := int(b.X + b.W - 10); x < int(b.X+b.W); x++ {
				if img.RGBAAt(x, y) == want {
					rightHits++
				}
			}
		}
		if rightHits == 0 || leftHits != 0 {
			t.Fatalf("RTL foundationOption mark painted at wrong edge: left=%d right=%d bounds=%+v", leftHits, rightHits, b)
		}
	})
}
