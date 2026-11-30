package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFloatInputCatalogRegistrationAndBilingualDetail(t *testing.T) {
	entry, ok := LookupCatalogPage(floatInputPage)
	if !ok || entry.Code != "Input-10" || entry.ID != floatInputID || entry.NavigationGroup != "基础控件" || entry.NavigationModule != "输入框" || entry.Topic != "input" {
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
			s.RestoreBrowserLocation("#components/Input-10")
			tt := ui.NewTester(s.View, width, 844)
			if !tt.HasText("Input-10") || !tt.HasText(floatInputCopy("zh-Hans", "BasicLabel")) {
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
	s.RestoreBrowserLocation("#components/Input-10")
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		s.View(c)
	}, 1280, 900)
	tt.SetLocale("en")

	mustClick(t, tt, floatInputCopy("en", "BasicLabel"))
	tt.Type("team@example.com")
	d := &s.FloatInputs.Form
	if d.Basic != "team@example.com" {
		t.Fatalf("basic value = %q, want team@example.com", d.Basic)
	}
	if s.FloatInputs.Preview.Basic != "" {
		t.Fatal("detail draft leaked into directory card preview")
	}

	mustClick(t, tt, floatInputCopy("en", "StyleInside"))
	if d.Style != "inside" || !strings.Contains(d.basicSource("en"), "Style:       input.FloatInside") {
		t.Fatalf("style toggle did not switch to FloatInside: style=%q src=%s", d.Style, d.basicSource("en"))
	}

	mustClick(t, tt, floatInputCopy("en", "OptInvalid"))
	if !d.Invalid || !tt.HasText(floatInputCopy("en", "BasicError")) {
		t.Fatal("invalid toggle did not display error text")
	}
	if !strings.Contains(d.basicSource("en"), "Invalid:      true") {
		t.Fatalf("usage code did not reflect Invalid: %s", d.basicSource("en"))
	}

	// Navigating back stops any frame scheduling on the hidden detail page.
	mustClick(t, tt, galleryText("en", "shellBack"))
	tt.Advance(time.Second)
	before := builds
	tt.Advance(2 * time.Second)
	if builds != before || tt.FramePending() {
		t.Fatalf("hidden Input-10 rebuilt %d times (pending=%v)", builds-before, tt.FramePending())
	}

	// Verify every generated Go snippet parses cleanly and includes live toggle actions.
	stylesSrc := floatInputStylesSource("en")
	if !strings.Contains(stylesSrc, ".OnClick(func()") {
		t.Fatalf("styles snippet missing toggle OnClick handler:\n%s", stylesSrc)
	}
	if !strings.Contains(stylesSrc, "Help:        "+`"`+floatInputCopy("en", "InsideNoteHelp")+`"`) {
		t.Fatalf("styles snippet missing InsideNoteHelp:\n%s", stylesSrc)
	}
	snippets := []string{
		d.basicSource("en"),
		stylesSrc,
		floatInputIconPresetSource("en"),
		d.passwordSource("en"),
		floatInputStatesSource("en"),
	}
	for i, src := range snippets {
		if _, err := parser.ParseFile(token.NewFileSet(), "float.go", "package example\nfunc view(c *ui.Context) {\n"+src+"\n}", 0); err != nil {
			t.Fatalf("snippet %d failed to parse: %v\n%s", i, err, src)
		}
	}
}

func TestFloatInputFeedbackColorInOLEDAppearance(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.selectAppearance(theme.AppearanceBlack)
	s.RestoreBrowserLocation("#components/Input-10")
	tt := ui.NewTester(s.View, 1280, 900)
	tt.SetLocale("en")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, floatInputCopy("en", "FeedbackEmpty")); !ok {
		t.Fatal("missing status feedback under AppearanceBlack")
	}
}
