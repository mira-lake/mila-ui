package gallery

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFoundationGuidanceStatesAndComposedToolbar(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			for _, language := range []string{"zh-Hans", "en"} {
				t.Run(fmt.Sprintf("%d/%v/%s", width, dark, language), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/DesignFoundation-01")
					tt := ui.NewTester(s.View, width, 900)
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
					selected, _ := tt.AccessByRole(ui.RoleToggleButton, foundationCopy(language, "Selected"))
					if selected.Checked {
						t.Fatal("selection specimen did not toggle independently")
					}
					tt.Advance(time.Second)
					if tt.FramePending() {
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
						item, ok := tt.Access(label)
						if !ok || item.Bounds.X < 0 || item.Bounds.X+item.Bounds.W > float32(width) || item.Bounds.Y < 0 || item.Bounds.Y+item.Bounds.H > 900 {
							t.Fatalf("toolbar control %q is outside the visible composition: %+v", label, item)
						}
						mustClick(t, tt, label)
					}
					fast, _ = tt.AccessByRole(ui.RoleToggleButton, foundationCopy(language, "Fast"))
					if fast.Checked || !tt.HasText(foundationCopy(language, "ApplyFeedback")) {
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
					if !ok || item.Bounds.X < 0 || item.Bounds.X+item.Bounds.W > float32(width) || item.Bounds.Y < 0 || item.Bounds.Y+item.Bounds.H > 900 {
						t.Fatalf("real Markdown specimen did not fit: %+v", item)
					}
					tt.ClickAt(item.Bounds.X+2, item.Bounds.Y+item.Bounds.H/2)
					tt.Key(ui.Cmd, ui.KeyA)
					tt.Key(ui.Cmd, ui.KeyC)
					if !strings.Contains(tt.Clipboard(), heading) || strings.Contains(tt.Clipboard(), "## ") {
						t.Fatal("foundation reading specimen lost native rendered selection/copy")
					}
					tt.Advance(600 * time.Millisecond)
					tt.ClickAt(item.Bounds.X+2, item.Bounds.Y+item.Bounds.H/2)
					shot(t, tt, fmt.Sprintf("foundation-reading-%d-%v-%s", width, dark, language))
				})
			}
		}
	}
}

// TestFoundationGuidanceUsageCompiles type-checks every foundation code snippet
// against real Mila UI and MyGo packages (not merely syntax parsing).
func TestFoundationGuidanceUsageCompiles(t *testing.T) {
	snippets := []struct {
		name string
		code string
	}{
		{"surface", foundationSurfaceCode},
		{"colors", foundationColorsCode},
		{"emphasis", foundationEmphasisCode},
		{"states", foundationStatesCode},
		{"composition", foundationCompositionCode},
		{"type", foundationTypeCode},
		{"reading", foundationReadingCode},
		{"geometry", foundationGeometryCode},
		{"themeTryOn", foundationThemeTryOnCode},
		{"threeModes", foundationThreeModesCode},
		{"statusTones", foundationStatusTonesCode},
		{"accentTones", foundationAccentTonesCode},
		{"liveCatalog", foundationLiveCatalogCode},
		{"chartSeries", foundationChartSeriesCode},
		{"typeRamp", foundationTypeRampCode},
		{"spaceRadius", foundationSpaceRadiusCode},
		{"elevationShadows", foundationElevationShadowsCode},
		{"controlAlignment", foundationControlAlignmentCode},
		{"motionScale", foundationMotionScaleCode},
		{"stateMatrix", foundationStateMatrixCode},
		{"selectionMarkers", foundationSelectionMarkersCode},
		{"recipes", foundationRecipesCode},
	}

	var b strings.Builder
	b.WriteString(`package snippets_check

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	_ = icons.Check
	_ = input.Input
	_ = markdown.MarkdownReader
	_ = segmented.Segmented[string]
	_ = button.Button
	_ = theme.TokensFor
)
`)
	for _, sn := range snippets {
		fmt.Fprintf(&b, `
func check_%s(c *ui.Context) {
	var (
		role, title, section, body, help, metadata, source, query, mode string
		selected, fast, edit, applied, hovered, pressed, reduceMotion   bool
		reader     markdown.State
		options    []segmented.SegmentOption
		appearance = theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		tok        = theme.TokensForAppearance(appearance)
	)
	_, _, _, _, _, _, _, _, _ = role, title, section, body, help, metadata, source, query, mode
	_, _, _, _, _, _, _ = selected, fast, edit, applied, hovered, pressed, reduceMotion
	_, _, _, _ = reader, options, appearance, tok
	{
		%s
	}
}
`, sn.name, sn.code)
	}

	// Place the temporary check file inside a temp dir under the module? No—use
	// `go vet` or `go build` via a temp directory inside the repo's go.mod? Better:
	// run `go build` on a single file with `-mod=readonly` from the repo root.
	dir := t.TempDir()
	file := filepath.Join(dir, "snippets.go")
	if err := os.WriteFile(file, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "build", "-o", filepath.Join(dir, "out.a"), file)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("foundation code snippets failed type-check:\n%s\n%v", out, err)
	}
}

func TestFoundationSurfacesOLEDHighContrastAndCopy(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{
		Mode:             theme.AppearanceBlack,
		OverlayOpacity:   0.85,
		HighContrastDiff: true,
	}))
	if !s.HighContrastDiff || s.HighContrast {
		t.Fatalf("AdoptAppearance did not sync HighContrast/HighContrastDiff: hc=%v hcd=%v", s.HighContrast, s.HighContrastDiff)
	}
	s.RestoreBrowserLocation("#components/DesignFoundation-01")
	tt := ui.NewTester(s.View, 1440, 900)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if !tt.HasText(foundationCopy("zh-Hans", "OLEDContractTitle")) {
		t.Fatal("missing OLED contract heading on DesignFoundation-01")
	}
	if !tt.HasText("#000000") {
		t.Fatal("missing live #000000 hex value in OLED mode")
	}

	// Copy a token swatch and verify clipboard + receipt.
	mustClick(t, tt, foundationCopy("zh-Hans", "TokenBackground")+" t.Background #000000")
	if got := tt.Clipboard(); got != "t.Background (#000000)" {
		t.Fatalf("copied swatch = %q, want %q", got, "t.Background (#000000)")
	}
	if !tt.HasText(foundationCopy("zh-Hans", "CopiedToken") + ": t.Background (#000000)") {
		t.Fatal("missing copy feedback receipt")
	}

	// Toggle High Contrast on and verify Mode + OverlayOpacity + HighContrastDiff all persist across mode switches.
	s.documentState().Scroll.Y = 500
	tt.Frame()
	mustClick(t, tt, foundationCopy("zh-Hans", "HighContrast"))
	if !s.HighContrast || !s.Appearance.Options.HighContrast || !s.Appearance.Options.HighContrastDiff || s.Appearance.Options.OverlayOpacity != 0.85 {
		t.Fatalf("setHighContrast dropped AppearanceOptions: %+v", s.Appearance.Options)
	}
	s.selectAppearance(theme.AppearanceLight)
	tt.Frame()
	if !s.HighContrast || !s.HighContrastDiff || theme.ModeOf(s.Appearance.Theme) != theme.AppearanceLight || s.Appearance.Options.OverlayOpacity != 0.85 {
		t.Fatalf("selectAppearance dropped AppearanceOptions: %+v", s.Appearance.Options)
	}

	// Jump to Geometry section and verify live spacing/radius rulers render without drift.
	mustClick(t, tt, galleryText("zh-Hans", "browserContents01", map[string]any{"section": foundationCopy("zh-Hans", "Geometry")}))
	tt.Frame()
	tt.Frame()
	wantPanelRadius := fmt.Sprintf("RadiusPanel · %g", theme.RadiusPanel)
	wantControlRadius := fmt.Sprintf("t.Radius · %g", theme.RadiusControl)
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
				defer s.Close()
				s.ComponentsOnly = true
				s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
				tt := ui.NewTester(s.View, 1440, 900)
				tt.SetLocale(lang)

				// DesignFoundation-02: Semantic Color System, 8 Accent Tones & live catalog
				s.RestoreBrowserLocation("#components/DesignFoundation-02")
				tt.Frame()
				if s.BrowserLocation() != "#components/DesignFoundation-02" {
					t.Fatalf("unexpected location: %s", s.BrowserLocation())
				}
				if !tt.HasText(foundationCopy(lang, "ModeMoonLight")) || !tt.HasText(foundationCopy(lang, "ModeOLEDBlack")) {
					t.Fatal("missing three-appearance comparison cards on DesignFoundation-02")
				}
				shot(t, tt, fmt.Sprintf("f02-modes-%s-%s", mode, lang))
				mustClick(t, tt, galleryText(lang, "browserContents01", map[string]any{"section": foundationCopy(lang, "AccentTonesTitle")}))
				tt.Frame()
				tt.Frame()
				if !tt.HasText(foundationCopy(lang, "AccentIndigo")) || !tt.HasText(foundationCopy(lang, "AccentGreen")) || !tt.HasText(foundationCopy(lang, "AccentPurple")) {
					t.Fatal("missing expanded 8 categorical Accent tone specimens on DesignFoundation-02")
				}
				if !tt.HasText(foundationCopy(lang, "StatusVsAccentNote")) {
					t.Fatal("missing Status vs Accent semantic-intent clarification on DesignFoundation-02")
				}
				mustClick(t, tt, galleryText(lang, "browserContents01", map[string]any{"section": foundationCopy(lang, "LiveCatalogTitle")}))
				tt.Frame()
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
				wantTitleSample := fmt.Sprintf("%g · %s", theme.TypeTitle.Size, foundationCopy(lang, "RampSampleTitle"))
				wantSubheadingSample := fmt.Sprintf("%g · %s", theme.TypeSubheading.Size, foundationCopy(lang, "RampSampleSubheading"))
				if !tt.HasText("TypeDisplay") || !tt.HasText("TypeHeading") || !tt.HasText(foundationCopy(lang, "RampSampleHeading")) ||
					!tt.HasText(wantTitleSample) || !tt.HasText(wantSubheadingSample) {
					t.Fatalf("missing live 11-style TextStyle ramp samples (%q, %q) on DesignFoundation-03", wantTitleSample, wantSubheadingSample)
				}
				if tt.HasText("24 · "+foundationCopy(lang, "RampSampleTitle")) || tt.HasText("15 · "+foundationCopy(lang, "RampSampleSubheading")) {
					t.Fatal("stale hardcoded typography sizes leaked into DesignFoundation-03")
				}
				shot(t, tt, fmt.Sprintf("f03-type-%s-%s", mode, lang))
				mustClick(t, tt, galleryText(lang, "browserContents01", map[string]any{"section": foundationCopy(lang, "ElevationShadowsTitle")}))
				tt.Frame()
				tt.Frame()
				if !tt.HasText("Shadow.Floating") || !tt.HasText("Shadow.Modal") {
					t.Fatal("missing elevation shadow specimens on DesignFoundation-03")
				}
				mustClick(t, tt, galleryText(lang, "browserContents01", map[string]any{"section": foundationCopy(lang, "ControlAlignmentTitle")}))
				tt.Frame()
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
				tt.Frame()
				if !tt.HasText("DurationPress") || !tt.HasText("DurationRelease") {
					t.Fatal("missing tactile press/release motion tokens on DesignFoundation-03")
				}

				// DesignFoundation-04: Interactive State Matrix, Selection Markers, Recipes (incl. ApplyControl) & Governance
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
				tt.Frame()
				for _, key := range []string{"SelectionMarkerBarTitle", "SelectionMarkerCheckTitle", "SelectionMarkerSegmentTitle"} {
					if !tt.HasText(foundationCopy(lang, key)) {
						t.Fatalf("missing selection marker convention %q on DesignFoundation-04", key)
					}
				}
				// Verify all three selection marker panels are genuinely interactive.
				barOverview := foundationCopy(lang, "SelectionMarkerItemOverview")
				barTokens := foundationCopy(lang, "SelectionMarkerItemTokens")
				if opt, ok := tt.AccessByRole(ui.RoleOption, barTokens); !ok || !opt.Selected {
					t.Fatalf("leading-bar specimen did not expose selected option %q: ok=%v opt=%+v", barTokens, ok, opt)
				}
				mustClick(t, tt, barOverview)
				if opt, ok := tt.AccessByRole(ui.RoleOption, barOverview); !ok || !opt.Selected {
					t.Fatalf("leading-bar specimen did not switch selection to %q: ok=%v opt=%+v", barOverview, ok, opt)
				}
				if opt, _ := tt.AccessByRole(ui.RoleOption, barTokens); opt.Selected {
					t.Fatalf("leading-bar specimen kept stale selection on %q", barTokens)
				}

				checkCompact := foundationCopy(lang, "SelectionMarkerOptionCompact")
				checkStandard := foundationCopy(lang, "SelectionMarkerOptionStandard")
				if opt, ok := tt.AccessByRole(ui.RoleOption, checkStandard); !ok || !opt.Selected {
					t.Fatalf("checkmark specimen did not expose selected option %q: ok=%v opt=%+v", checkStandard, ok, opt)
				}
				mustClick(t, tt, checkCompact)
				if opt, ok := tt.AccessByRole(ui.RoleOption, checkCompact); !ok || !opt.Selected {
					t.Fatalf("checkmark specimen did not switch selection to %q: ok=%v opt=%+v", checkCompact, ok, opt)
				}
				if opt, _ := tt.AccessByRole(ui.RoleOption, checkStandard); opt.Selected {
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
				tt.Frame()
				if !tt.HasText("theme.ApplyPanel") || !tt.HasText("theme.ApplyControl") || !tt.HasText("theme.ApplyFloating") || !tt.HasText("Tokens.ApplyInteractiveIn") || !tt.HasText("theme.ApplyDisabled") {
					t.Fatal("missing style recipe cards (including ApplyControl) on DesignFoundation-04")
				}
				shot(t, tt, fmt.Sprintf("f04-recipes-%s-%s", mode, lang))
				mustClick(t, tt, galleryText(lang, "browserContents01", map[string]any{"section": foundationCopy(lang, "GovernanceContractTitle")}))
				tt.Frame()
				tt.Frame()
				if !tt.HasText(foundationCopy(lang, "GovRuleRatchetTitle")) {
					t.Fatal("missing governance contract on DesignFoundation-04")
				}

				tt.Advance(time.Second)
				if tt.FramePending() {
					t.Fatal("foundation pages kept animations pending at rest")
				}
			})
		}
	}
}

func TestFoundationSemanticPagesNarrowViewportAndCopy(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
	s.RestoreBrowserLocation("#components/DesignFoundation-02")
	tt := ui.NewTester(s.View, 390, 900)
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
		if tt.FramePending() {
			t.Fatalf("route %s kept animations pending at rest", route)
		}
	}
}

func TestFoundationMultiThemeTryOnWallAndLiveSwitcher(t *testing.T) {
	for _, lang := range []string{"zh-Hans", "en"} {
		t.Run(lang, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/DesignFoundation-02")
			tt := ui.NewTesterWith(s.View, 1440, 1100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(lang)
			tt.Frame()

			// All 4 Light presets, 4 Dark presets, and Pure Black (OLED) must render side by side.
			for _, hex := range []string{"#f7f6f2", "#f3f1ec", "#eaeff5", "#fffcf0", "#1e1e1c", "#0e0e10", "#1a1917", "#11161d", "#000000"} {
				if !tt.HasText(hex) {
					t.Fatalf("missing candidate preset canvas hex %s on DesignFoundation-02", hex)
				}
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
			wantPaper := ui.Hex("#F3F1EC")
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
			wantNoir := ui.Hex("#0E0E10")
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
			if s.Appearance.Options.Accent != ui.Hex("#2F7A52") {
				t.Fatalf("Accent Pine was not applied: %+v", s.Appearance.Options.Accent)
			}
			defaultAccentLabel := foundationCopy(lang, "TryOnAccentLabel") + " · " + foundationCopy(lang, "AccentDefault")
			mustClick(t, tt, defaultAccentLabel)
			tt.Frame()
			if s.Appearance.Options.Accent != (ui.Color{}) {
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
					node, ok := tt.Access(label)
					if !ok {
						t.Fatalf("missing control %q", label)
					}
					if node.Bounds.Y >= 90 && node.Bounds.Y+node.Bounds.H <= 1020 {
						return
					}
					delta := node.Bounds.Y - 360
					s.documentState().Scroll.Y = max(float32(0), s.documentState().Scroll.Y+delta)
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
			wantNoirOverlay := ui.Hex("#242429")
			px := tt.Image().RGBAAt(int(menuNode.Bounds.X+menuNode.Bounds.W-10), int(menuNode.Bounds.Y+10))
			if px.R != wantNoirOverlay.R || px.G != wantNoirOverlay.G || px.B != wantNoirOverlay.B {
				t.Fatalf("Quiet Noir scoped portal menu painted %v, want Quiet Noir overlay %v (leaked outer Light theme!)", px, wantNoirOverlay)
			}
			shot(t, tt, "tryon-wall-scoped-portal-noir-"+lang)
			tt.Key(0, ui.KeyEscape)
			tt.Frame()

			// Verify deferred virtualized ui.List inside Quiet Noir resolves Quiet Noir's
			// Action.Primary (#ededef) when scrolled into view (buildLate after WithAppearance returns).
			noirListLabel := foundationCopy(lang, "PresetQuietNoir") + " · " + foundationCopy(lang, "TryOnDeferredListTitle")
			listNode, ok := tt.AccessByRole(ui.RoleList, noirListLabel)
			if !ok {
				t.Fatalf("missing virtualized ui.List %q", noirListLabel)
			}
			tt.Scroll(listNode.Bounds.X+listNode.Bounds.W/2, listNode.Bounds.Y+listNode.Bounds.H/2, 0, 120)
			tt.Frame()
			tt.Frame()
			if !tt.HasText("#ededef") {
				t.Fatal("deferred virtualized ui.List in Quiet Noir card did not resolve Quiet Noir Action.Primary (#ededef)")
			}

			// Toggle 4-up Panorama mode and verify zero idle animation leaks.
			s.documentState().Scroll.Y = 0
			tt.Frame()
			mustClick(t, tt, foundationCopy(lang, "TryOnLayout4Up"))
			tt.Frame()
			shot(t, tt, "tryon-wall-paperslate-4up-"+lang)

			tt.Advance(time.Second)
			if tt.FramePending() {
				t.Fatal("Try-On Wall kept animations pending at rest")
			}
		})
	}
}
