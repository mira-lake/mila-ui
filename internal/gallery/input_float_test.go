package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFloatInputCatalogRegistrationAndBilingualDetail(t *testing.T) {
	entry, ok := LookupCatalogCode("FloatInput-01")
	if !ok || entry.Code != "FloatInput-01" || entry.key != floatInputID || entry.NavigationGroup != "输入与编辑" || entry.NavigationModule != "输入框" || entry.Topic != "input" {
		t.Fatalf("unexpected float input registration: %+v ok=%v", entry, ok)
	}
	if got := catalogText("en", entry, "purpose"); got != floatInputCopy("en", "Purpose") {
		t.Fatalf("English catalog purpose = %q, want %q", got, floatInputCopy("en", "Purpose"))
	}
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			s.ComponentsOnly = true
			s.Dark = dark
			s.RestoreBrowserLocation("#components/FloatInput-01")
			tt := newGalleryTester(t, s.View, float32(width), 844)
			if !tt.HasText("FloatInput-01") || !tt.HasText(floatInputCopy("zh-Hans", "BasicLabel")) {
				t.Fatalf("missing zh-Hans copy at width=%d dark=%v", width, dark)
			}
			tt.SetLocale("en")
			if !tt.HasText("Floating Label Input") || !tt.HasText(floatInputCopy("en", "BasicLabel")) {
				t.Fatalf("missing English copy at width=%d dark=%v", width, dark)
			}
			s.Close()
		}
	}
}

func TestFloatInputGalleryEditingSettingsAndHiddenIdleParity(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/FloatInput-01")
	builds := 0
	tt := newGalleryTester(t, func() {
		builds++
		s.View()
	}, 1280, 900)
	tt.SetLocale("en")

	mustClick(t, tt, floatInputCopy("en", "BasicLabel"))
	tt.Type("team@example.com")
	d := &s.FloatInputs.Form
	if d.Basic.Get() != "team@example.com" {
		t.Fatalf("basic value = %q, want team@example.com", d.Basic.Get())
	}
	if s.FloatInputs.Preview.Basic.Get() != "" {
		t.Fatal("detail draft leaked into directory card preview")
	}

	mustClick(t, tt, floatInputCopy("en", "StyleInside"))
	if d.Style.Get() != "inside" {
		t.Fatalf("style toggle did not switch to FloatInside: style=%q", d.Style.Get())
	}

	mustClick(t, tt, floatInputCopy("en", "OptInvalid"))
	if !d.Invalid.Get() || !tt.HasText(floatInputCopy("en", "BasicError")) {
		t.Fatal("invalid toggle did not display error text")
	}

	// Navigating back stops any frame scheduling on the hidden detail page.
	mustClick(t, tt, galleryText("en", "shellBack"))
	tt.Advance(time.Second)
	before, stats := builds, tt.Stats()
	tt.Advance(2 * time.Second)
	after := tt.Stats()
	if builds != before || after.Frames != stats.Frames || after.Made != stats.Made || after.Bindings != stats.Bindings || tt.Timers() != 0 || tt.Animating() || tt.FrameRequested() {
		t.Fatalf("hidden FloatInput-01: builds=%d frames=%d made=%d bindings=%d timers=%d animating=%v pending=%v",
			builds-before, after.Frames-stats.Frames, after.Made-stats.Made, after.Bindings-stats.Bindings, tt.Timers(), tt.Animating(), tt.FrameRequested())
	}

	// Verify FloatInput-01 uses the static compiled canonical snippet across locales and parses cleanly.
	want := compiledExample("FloatInput-01")
	for _, lang := range []string{"zh-Hans", "en"} {
		s.locale = lang
		detail := s.floatInputDetail()
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("FloatInput-01 (%s) expected static compiled example, dynamic=%v", lang, detail.BuildCode != nil)
		}
	}
	if !strings.Contains(want, ".OnClick(func()") {
		t.Fatalf("FloatInput-01 snippet missing toggle OnClick handler:\n%s", want)
	}
	if !strings.Contains(want, `Label:       prop.Str("`+floatInputCopy("en", "InsideNoteLabel")+`")`) ||
		strings.Contains(want, floatInputCopy("en", "InsideNoteHelp")) || !strings.Contains(want, "Style:       floatinput.Inside") {
		t.Fatalf("FloatInput-01 snippet does not match the inside label example:\n%s", want)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "float.go", "package example\nfunc view() {\n"+want+"\n}", 0); err != nil {
		t.Fatalf("FloatInput-01 snippet failed to parse: %v\n%s", err, want)
	}
}

func TestFloatInputFeedbackColorInOLEDAppearance(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.selectAppearance(theme.AppearanceBlack)
	s.RestoreBrowserLocation("#components/FloatInput-01")
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.SetLocale("en")
	tt.Frame()
	status, ok := tt.AccessByRole(ui.RoleStatus, floatInputCopy("en", "FeedbackEmpty"))
	if !ok {
		t.Fatal("missing status feedback under AppearanceBlack")
	}

	want := theme.TokensFor(s.Appearance.Theme).Text.Secondary
	legacy := theme.TokensFor(theme.Theme(s.Dark)).Text.Secondary
	if want == legacy {
		t.Fatalf("expected OLED secondary token %v to differ from dark palette secondary %v", want, legacy)
	}

	img := tt.Image()
	b := img.Bounds()
	minX := max(b.Min.X, int(status.Bounds.X))
	maxX := min(b.Max.X, int(status.Bounds.X+status.Bounds.W))
	minY := max(b.Min.Y, int(status.Bounds.Y))
	maxY := min(b.Max.Y, int(status.Bounds.Y+status.Bounds.H))
	var brightestR, brightestG, brightestB uint8
	bestLuma := -1
	for y := minY; y < maxY; y++ {
		for x := minX; x < maxX; x++ {
			c := img.RGBAAt(x, y)
			luma := int(c.R) + int(c.G) + int(c.B)
			if luma > bestLuma {
				bestLuma = luma
				brightestR, brightestG, brightestB = c.R, c.G, c.B
			}
		}
	}
	if bestLuma <= 0 {
		t.Fatalf("no foreground glyph pixels rendered inside feedback bounds %+v", status.Bounds)
	}
	dist := func(r, g, b uint8, col style.Color) int {
		dr := int(r) - int(col.R)
		if dr < 0 {
			dr = -dr
		}
		dg := int(g) - int(col.G)
		if dg < 0 {
			dg = -dg
		}
		db := int(b) - int(col.B)
		if db < 0 {
			db = -db
		}
		return dr + dg + db
	}
	distWant := dist(brightestR, brightestG, brightestB, want)
	distLegacy := dist(brightestR, brightestG, brightestB, legacy)
	if distWant > 18 || distWant >= distLegacy {
		t.Fatalf("OLED feedback foreground pixel rgb(%d,%d,%d) did not match OLED token %+v (dist=%d) vs legacy %+v (dist=%d)",
			brightestR, brightestG, brightestB, want, distWant, legacy, distLegacy)
	}
}
