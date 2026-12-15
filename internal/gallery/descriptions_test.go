package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDescriptionsGalleryFormsAndUsage(t *testing.T) {
	codes := []string{"Descriptions-01", "Descriptions-02", "Descriptions-03", "Descriptions-05", "Descriptions-06", "Descriptions-07"}
	s := New()
	for i, id := range descriptionsIDs {
		e, ok := LookupCatalogCode(codes[i])
		if !ok || e.ID != id || navigationGroup(e) != "内容与集合" {
			t.Fatal("missing discoverable descriptions form")
		}
		want := compiledExample(codes[i])
		for _, language := range galleryCatalog.Languages() {
			s.locale = language
			detail := s.descriptionsSections(i)
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("%s (%s): expected static compiled example", codes[i], language)
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc view() {\n"+want+"\n}", 0); err != nil {
				t.Fatal(err)
			}
		}
		for _, width := range []int{300, 820} {
			for _, dark := range []bool{false, true} {
				tt := newGalleryTester(t, func() {
					c := ui.Current()
					c.SetTheme(theme.Theme(dark))
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() { renderDescriptions(i) })
				}, float32(width), 760)
				saveDescriptionsEvidence(t, tt, fmt.Sprintf("%s-%d-dark-%v", codes[i], width, dark))
				tt.Close()
			}
		}
	}
	s.Close()
	s = New()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/module/descriptions")
	tt := newGalleryTester(t, s.View, 1440, 1000)
	if s.Mode != "module" || tt.HasText(descCopy("zh-Hans", "Contract")) || tt.HasText("Agent 阅读") {
		t.Fatal("module leaked usage controls")
	}
	for i := range descriptionsIDs {
		if !tt.HasText(descCopy("zh-Hans", fmt.Sprintf("Title%d", i))) {
			t.Fatal("module omitted a form")
		}
	}
	saveDescriptionsEvidence(t, tt, "module-descriptions")
	s.RestoreBrowserLocation("#components/Descriptions-07")
	tt.Frame()
	if !tt.HasText("复制") || tt.HasText(descCopy("zh-Hans", "ContractTitle")) {
		t.Fatal("detail did not match minimal layout")
	}
	tt.SetLocale("en")
	for _, want := range []string{"Connection status", "Execution node"} {
		if !tt.HasText(want) {
			t.Errorf("missing English descriptions text %q", want)
		}
	}
	s.Close()
}

func TestGroupedDescriptionsPreviewCentersPaintedContentInBothLanguages(t *testing.T) {
	s := New()
	defer s.Close()
	defer func() { s.Browser.documentStageProbe = nil }()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Descriptions-07")
	var box ui.Element
	s.Browser.documentStageProbe = func(id string, el ui.Element) {
		if id == "usage" {
			box = el
		}
	}
	tt := newGalleryTester(t, s.View, 1920, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	for _, language := range []string{"zh-Hans", "en"} {
		tt.SetLocale(language)
		tt.Frame()
		tt.Frame()
		im := tt.Image()
		stage := box.Bounds()
		left, right, ok := previewInkGaps(im, stage, im.RGBAAt(400, 120))
		if !ok || math.Abs(float64(left-right)) > maxPreviewInkImbalance {
			t.Errorf("%s grouped preview at %+v has uneven painted margins: left %.0f, right %.0f", language, stage, left, right)
		}
	}
}

func TestDescriptions02CompactWidthIsBounded(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Descriptions-02")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	list, ok := tt.AccessByRole(ui.RoleList, descCopy("zh-Hans", "Readings"))
	if !ok {
		t.Fatal("missing Descriptions-02 compact readings list")
	}
	if list.Bounds.W <= 0 || list.Bounds.W > 361 {
		t.Fatalf("Descriptions-02 compact list width = %.1f, want <= 360", list.Bounds.W)
	}
}

func TestWorkingDescriptionsDetailEvidence(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			s.ComponentsOnly, s.Dark = true, dark
			s.WorkingBars.Forms[5].Live = false
			s.RestoreBrowserLocation("#components/Working-02")
			tt := newGalleryTester(t, s.View, float32(width), 1000)
			mustClick(t, tt, "详情")
			if !tt.HasText("24,800 Token") || !tt.HasText("0 Token") || !tt.HasText("85.7 %") || !tt.HasText("1m 24s") || !tt.HasText("本轮身份") || !tt.HasText("Token 构成") {
				t.Fatal("compact details lost exact readings")
			}
			saveDescriptionsEvidence(t, tt, fmt.Sprintf("working-detail-%d-dark-%v", width, dark))
			tt.Close()
			s.Close()
		}
	}
}

func saveDescriptionsEvidence(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if path := os.Getenv("DESCRIPTIONS_EVIDENCE"); path != "" {
		file, err := os.Create(filepath.Join(path, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if err := png.Encode(file, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
}
