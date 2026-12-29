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
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDescriptionsGalleryFormsAndUsage(t *testing.T) {
	codes := []string{"Descriptions-01", "Descriptions-02", "Descriptions-03", "Descriptions-05", "Descriptions-06", "Descriptions-07", "Statistic-01"}
	s := New()
	for i, id := range descriptionsIDs {
		e, ok := LookupCatalogCode(codes[i])
		if !ok || e.key != id || navigationGroup(e) != "内容与集合" {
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
	for _, want := range []string{"Status", "Execution node"} {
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

func TestDescriptions01BasicColumnLayout(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	tok := theme.TokensFor(nil)
	for _, fontFamily := range []string{"", galleryfont.Family} {
		fontName := "system"
		if fontFamily != "" {
			fontName = "geist"
		}
		textAttr := style.Of(style.Font(fontFamily), style.FontSize(tok.Typography.Body), style.LineHeight(1.5))
		singleLineH := ui.ShapeText("Mode", textAttr, 0).Height
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			for _, locale := range []string{"en", "zh-Hans"} {
				t.Run(fmt.Sprintf("%s/%s/%s/desktop", fontName, mode, locale), func(t *testing.T) {
					s := New()
					t.Cleanup(s.Close)
					defer func() { s.Browser.documentStageProbe = nil }()
					s.ComponentsOnly = true
					s.ConfigureTypeface(fontFamily)
					s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode, ReduceMotion: true}))
					s.RestoreBrowserLocation("#components/Descriptions-01")
					var stageBox ui.Element
					s.Browser.documentStageProbe = func(id string, el ui.Element) {
						if id == "usage" {
							stageBox = el
						}
					}
					tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
					tt.SetLocale(locale)
					tt.Frame()
					tt.Frame()

					if _, ok := tt.AccessByRole(ui.RoleList, descCopy(locale, "Profile")); !ok {
						t.Fatalf("missing Descriptions-01 list")
					}
					labels := []string{
						descCopy(locale, "Name"),
						descCopy(locale, "Model"),
						descCopy(locale, "Mode"),
						descCopy(locale, "Region"),
					}
					values := []string{"Editor", "Sol", "Build", "US West"}
					var valueX float32
					for i := range labels {
						labelNode, ok := tt.AccessByRole(ui.RoleText, labels[i])
						if !ok {
							t.Fatalf("missing label text %q", labels[i])
						}
						valueNode, ok := tt.AccessByRole(ui.RoleText, values[i])
						if !ok {
							t.Fatalf("missing value text %q", values[i])
						}
						lr, vr := labelNode.Bounds, valueNode.Bounds
						wantLabelW := ui.ShapeText(labels[i], textAttr, 0).Width
						wantValueW := ui.ShapeText(values[i], textAttr, 0).Width
						if lr.W+0.5 < wantLabelW || lr.H > singleLineH+2 {
							t.Errorf("label %q wrapped on generous desktop width: rect=%+v (shapedW=%.1f, singleLineH=%.1f)",
								labels[i], lr, wantLabelW, singleLineH)
						}
						if vr.W+0.5 < wantValueW || vr.H > singleLineH+2 {
							t.Errorf("value %q wrapped on generous desktop width: rect=%+v (shapedW=%.1f, singleLineH=%.1f)",
								values[i], vr, wantValueW, singleLineH)
						}
						if lr.X+lr.W > vr.X+0.5 {
							t.Errorf("label %q overlaps value %q: label=%+v value=%+v", labels[i], values[i], lr, vr)
						}
						if i == 0 {
							valueX = vr.X
						} else if math.Abs(float64(vr.X-valueX)) > 1 {
							t.Errorf("value %q left edge %.1f misaligned with first value %.1f", values[i], vr.X, valueX)
						}
					}
					if !stageBox.Valid() {
						t.Fatal("missing preview stage")
					}
					im := tt.Image()
					stage := stageBox.Bounds()
					bg := im.RGBAAt(int(stage.X)+4, int(stage.Y)+4)
					left, right, ok := previewInkGaps(im, stage, bg)
					if !ok || math.Abs(float64(right-left)) > maxPreviewInkImbalance {
						t.Errorf("stage centering regression: left=%.1f right=%.1f asym=%+.1f", left, right, right-left)
					}
				})
			}
		}
		// Narrow standalone containers (including 300 DIP) must stay within bounds without overflow.
		for _, width := range []float32{220, 300} {
			for _, locale := range []string{"en", "zh-Hans"} {
				t.Run(fmt.Sprintf("%s/narrow-%.0f/%s", fontName, width, locale), func(t *testing.T) {
					tt := newGalleryTester(t, func() {
						c := ui.Current()
						th := theme.Theme(false)
						th.Font = fontFamily
						c.SetTheme(th)
						ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
							renderDescriptions(0)
						})
					}, width, 600)
					tt.SetLocale(locale)
					tt.Frame()
					list, ok := tt.AccessByRole(ui.RoleList, descCopy(locale, "Profile"))
					if !ok {
						t.Fatalf("missing narrow Descriptions-01 list")
					}
					innerMax := width - 32
					if list.Bounds.X < 15.5 || list.Bounds.W > innerMax+0.5 || list.Bounds.X+list.Bounds.W > width-15.5 {
						t.Errorf("narrow Descriptions-01 overflowed %.0f DIP container: list=%+v (innerMax=%.1f)", width, list.Bounds, innerMax)
					}
					for _, text := range []string{descCopy(locale, "Name"), "Editor", "US West"} {
						node, ok := tt.AccessByRole(ui.RoleText, text)
						if !ok {
							t.Errorf("missing %q in narrow %.0f DIP container", text, width)
							continue
						}
						r := node.Bounds
						if r.X < 15.5 || r.X+r.W > width-15.5 {
							t.Errorf("text %q overflowed narrow %.0f DIP container: %+v", text, width, r)
						}
					}
				})
			}
		}
	}
}

func TestDescriptions02And03LabelWrappingAndWidthCap(t *testing.T) {
	t.Run("descriptions-02-labels-stay-single-line", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Descriptions-02")
		tt := newGalleryTester(t, s.View, 1440, 900)
		tt.SetLocale("en")
		tt.Frame()

		list, ok := tt.AccessByRole(ui.RoleList, descCopy("en", "Readings"))
		if !ok {
			t.Fatal("missing Descriptions-02 readings list")
		}
		if list.Bounds.W <= 0 || list.Bounds.W > 361 {
			t.Fatalf("Descriptions-02 width = %.1f, want <= 360", list.Bounds.W)
		}
		cost, ok := tt.Find(descCopy("en", "Cost"))
		if !ok {
			t.Fatal("missing Cost label")
		}
		for _, key := range []string{"Elapsed", "Tokens", "Speed", "Cache"} {
			got, ok := tt.Find(descCopy("en", key))
			if !ok {
				t.Fatalf("missing label %s", key)
			}
			if got.H > cost.H+2 {
				t.Fatalf("Descriptions-02 label %q wrapped: H=%.1f vs single-line Cost H=%.1f", descCopy("en", key), got.H, cost.H)
			}
		}
	})

	t.Run("descriptions-03-wide-single-line-and-narrow-cap", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Descriptions-03")
		tt := newGalleryTester(t, s.View, 1440, 900)
		tt.SetLocale("en")
		tt.Frame()

		mode, ok := tt.Find(descCopy("en", "Mode"))
		if !ok {
			t.Fatal("missing Mode label")
		}
		for _, key := range []string{"Name", "Model", "Region"} {
			got, ok := tt.Find(descCopy("en", key))
			if !ok {
				t.Fatalf("missing label %s", key)
			}
			if got.H > mode.H+2 {
				t.Fatalf("Descriptions-03 wide label %q wrapped: H=%.1f vs single-line Mode H=%.1f", descCopy("en", key), got.H, mode.H)
			}
		}

		// Narrow containers keep the label column capped so values remain readable.
		narrow := newGalleryTester(t, func() {
			c := ui.Current()
			c.SetTheme(theme.Theme(false))
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() { renderDescriptions(2) })
		}, 280, 500)
		defer narrow.Close()
		narrow.SetLocale("en")
		narrow.Frame()
		list, ok := narrow.AccessByRole(ui.RoleList, descCopy("en", "Profile"))
		if !ok {
			t.Fatal("missing narrow Descriptions-03 list")
		}
		val, ok := narrow.Find("US West")
		if !ok {
			t.Fatal("missing narrow value")
		}
		labelShare := (val.X - list.Bounds.X) / list.Bounds.W
		if labelShare > 0.50 {
			t.Fatalf("narrow Descriptions-03 label column took too much width: val.X=%.1f list=%+v share=%.2f", val.X, list.Bounds, labelShare)
		}
	})
}

func TestDescriptions07OmitsRepeatedConnectionWord(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Descriptions-07")
	tt := newGalleryTester(t, s.View, 1440, 900)

	tt.SetLocale("en")
	tt.Frame()
	if tt.HasText("Connection status") {
		t.Fatal("Descriptions-07 still repeats Connection in Connection status")
	}
	statusLabel, ok := tt.Find("Status")
	if !ok {
		t.Fatal("Descriptions-07 missing concise Status label")
	}
	endpointLabel, ok := tt.Find("Execution node")
	if !ok {
		t.Fatal("Descriptions-07 missing Execution node label")
	}
	if statusLabel.H > endpointLabel.H+2 {
		t.Fatalf("Descriptions-07 Status label wrapped: H=%.1f vs Execution node H=%.1f", statusLabel.H, endpointLabel.H)
	}
	if !tt.HasText("Connection") || !tt.HasText("Connected") {
		t.Fatal("Descriptions-07 lost Connection group heading or Connected tag")
	}

	tt.SetLocale("zh-Hans")
	tt.Frame()
	if tt.HasText("连接状态") {
		t.Fatal("Descriptions-07 zh-Hans still repeats 连接 in 连接状态")
	}
	if !tt.HasText("连接信息") || !tt.HasText("状态") || !tt.HasText("已连接") {
		t.Fatal("Descriptions-07 zh-Hans missing expected Connection/Status/Connected copy")
	}
}

func TestWorkingDescriptionsDetailEvidence(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			s.ComponentsOnly, s.Dark = true, dark
			s.WorkingBars.ensure().Forms[5].Live = false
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

func TestDescriptions06VerticalEnglishSingleLineLabelsAndAlignedValues(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.ConfigureTypeface(galleryfont.Family)
	s.RestoreBrowserLocation("#components/Descriptions-06")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	modeLabel, ok := tt.AccessByRole(ui.RoleText, "Mode")
	if !ok {
		t.Fatal("missing Mode label")
	}
	appLabel, ok := tt.AccessByRole(ui.RoleText, "Application name")
	if !ok {
		t.Fatal("missing Application name label")
	}
	if appLabel.Bounds.H > modeLabel.Bounds.H+2 {
		t.Fatalf("Application name wrapped in vertical 4-column desktop layout: H=%.1f vs Mode H=%.1f", appLabel.Bounds.H, modeLabel.Bounds.H)
	}

	var firstValY float32
	for i, val := range []string{"Editor", "Sol", "Build", "US West"} {
		node, ok := tt.AccessByRole(ui.RoleText, val)
		if !ok {
			t.Fatalf("missing value %q", val)
		}
		if i == 0 {
			firstValY = node.Bounds.Y
		} else if math.Abs(float64(node.Bounds.Y-firstValY)) > 1 {
			t.Fatalf("vertical value %q Y=%.1f misaligned with Editor Y=%.1f", val, node.Bounds.Y, firstValY)
		}
	}
}
