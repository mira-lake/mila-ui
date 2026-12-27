package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCompactBorderedDescriptionsForm(t *testing.T) {
	entry, ok := LookupCatalogCode("Descriptions-04")
	if !ok || entry.ID != compactDescriptionsID || entry.Index != 544 {
		t.Fatal("compact bordered form has no stable locator")
	}
	for _, language := range []string{"zh-Hans", "en"} {
		for _, dark := range []bool{false, true} {
			for _, width := range []int{280, 680} {
				d := compactDescriptionsDemo{}
				tt := newGalleryTester(t, func() {
					c := ui.Current()
					c.SetTheme(theme.Theme(dark))
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() { renderCompactDescriptions(&d) })
				}, float32(width), 500)
				tt.SetLocale(language)
				compactItems, _ := compactDescriptionsOptions(&d, language)
				origItems, origOpts := descriptionOptions(2, language)
				for i, item := range compactItems {
					originalItem := origItems[i]
					if item.ID != originalItem.ID || prop.ReadText(item.Value) != prop.ReadText(originalItem.Value) {
						t.Fatal("compact variant changed original field identity or data")
					}
					if !tt.HasText(prop.ReadText(item.Label)) || !tt.HasText(prop.ReadText(item.Value)) {
						t.Fatal("compact variant changed the original bordered fields")
					}
				}
				compact, _ := tt.AccessByRole(ui.RoleList, galleryText(language, "compactBorderedDescriptionsLabel"))
				original := newGalleryTester(t, func() {
					c := ui.Current()
					c.SetTheme(theme.Theme(dark))
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() { descriptions.Descriptions(origItems, origOpts) })
				}, float32(width), 500)
				original.SetLocale(language)
				base, _ := original.AccessByRole(ui.RoleList, descCopy(language, "Profile"))
				if compact.Bounds.H >= base.Bounds.H*.8 || compact.Bounds.X+compact.Bounds.W > float32(width-11) {
					t.Fatalf("compact form did not reduce footprint within the container: %v / %v", compact.Bounds, base.Bounds)
				}
				saveDescriptionsEvidence(t, tt, fmt.Sprintf("Descriptions-04-%s-%d-dark-%v", language, width, dark))
				tt.Close()
				original.Close()
			}
		}
	}
	s := New()
	defer s.Close()
	want := compiledExample("Descriptions-04")
	for _, language := range []string{"zh-Hans", "en"} {
		s.locale = language
		detail := s.compactDescriptionsSections()
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("Descriptions-04 (%s) expected static compiled example", language)
		}
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc view(){\n"+want+"\n}", 0); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(want, "Compact:  true") || !strings.Contains(want, "Bordered: true") {
		t.Fatal("usage lost the demonstrated composition")
	}
}

func TestCompactBorderedDescriptionsSettings(t *testing.T) {
	for _, width := range []int{390, 1440} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Descriptions-04")
		tt := newGalleryTester(t, s.View, float32(width), 1000)
		s.CompactDescriptions.Preview.init()
		s.CompactDescriptions.Module.init()
		s.Metadata.ensure()
		mustClick(t, tt, "窄栏（280 DIP）")
		mustClick(t, tt, metadataText("zh-Hans", "LongText"))
		d := &s.CompactDescriptions.Form
		if !d.Narrow.Peek() || !d.LongText.Peek() || s.CompactDescriptions.Preview.Narrow.Peek() || s.CompactDescriptions.Preview.LongText.Peek() ||
			s.CompactDescriptions.Module.Narrow.Peek() || s.CompactDescriptions.Module.LongText.Peek() || s.Metadata.Forms[0].Narrow.Peek() {
			t.Fatal("settings changed another mounted instance")
		}
		if !tt.HasText(galleryText("zh-Hans", "compactBorderedDescriptionsLongValue")) {
			t.Fatal("long text did not follow settings")
		}
		detail := s.compactDescriptionsSections()
		if detail.BuildCode != nil || detail.resolveCode() != compiledExample("Descriptions-04") {
			t.Fatal("Descriptions-04 code should remain the static compiled example")
		}
		saveDescriptionsEvidence(t, tt, fmt.Sprintf("Descriptions-04-long-page-%d", width))
		tt.Close()
		s.Close()
	}
}

func TestCompactDescriptionsMountedBindings(t *testing.T) {
	var d compactDescriptionsDemo
	tt := newGalleryTester(t, func() { renderCompactDescriptions(&d) }, 680, 500)
	tt.SetLocale("en")
	label := galleryText("en", "compactBorderedDescriptionsLabel")
	note := galleryText("en", "compactBorderedDescriptionsLongValue")
	d.Narrow.Set(true)
	d.LongText.Set(true)
	tt.Frame()
	if list, ok := tt.AccessByRole(ui.RoleList, label); !ok || list.Bounds.W != 280 || !tt.HasText(note) {
		t.Fatalf("narrow description or long value missing: %+v", list)
	}
	d.LongText.Set(false)
	d.Narrow.Set(false)
	tt.Frame()
	if list, ok := tt.AccessByRole(ui.RoleList, label); !ok || list.Bounds.W != 520 || tt.HasText(note) {
		t.Fatalf("restoring the description left stale content: %+v", list)
	}
}

func TestCompactBorderedDescriptionsControlsStayFixedAboveTable(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, lang := range []string{"en", "zh-Hans"} {
			t.Run(fmt.Sprintf("%s-%d", lang, width), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/Descriptions-04")
				tt := newGalleryTester(t, s.View, float32(width), 1000)
				defer tt.Close()
				tt.SetLocale(lang)
				tt.Frame()

				narrowLabel := metadataNarrowLabel(lang, descriptionsNarrowWidth)
				longLabel := metadataText(lang, "LongText")
				listLabel := galleryText(lang, "compactBorderedDescriptionsLabel")

				narrowBefore, ok := tt.AccessByRole(ui.RoleCheckBox, narrowLabel)
				if !ok {
					t.Fatalf("missing Narrow checkbox %q", narrowLabel)
				}
				longBefore, ok := tt.AccessByRole(ui.RoleCheckBox, longLabel)
				if !ok {
					t.Fatalf("missing LongText checkbox %q", longLabel)
				}
				listBefore, ok := tt.AccessByRole(ui.RoleList, listLabel)
				if !ok {
					t.Fatalf("missing Descriptions-04 list %q", listLabel)
				}
				if narrowBefore.Bounds.Y+narrowBefore.Bounds.H > listBefore.Bounds.Y ||
					longBefore.Bounds.Y+longBefore.Bounds.H > listBefore.Bounds.Y {
					t.Fatalf("comparison switches must sit above the table: narrow=%+v long=%+v table=%+v",
						narrowBefore.Bounds, longBefore.Bounds, listBefore.Bounds)
				}

				assertFixed := func(step string) {
					t.Helper()
					narrowNow, ok := tt.AccessByRole(ui.RoleCheckBox, narrowLabel)
					if !ok {
						t.Fatalf("%s: missing Narrow checkbox", step)
					}
					longNow, ok := tt.AccessByRole(ui.RoleCheckBox, longLabel)
					if !ok {
						t.Fatalf("%s: missing LongText checkbox", step)
					}
					if dx, dy := narrowNow.Bounds.X-narrowBefore.Bounds.X, narrowNow.Bounds.Y-narrowBefore.Bounds.Y; dx < -0.5 || dx > 0.5 || dy < -0.5 || dy > 0.5 {
						t.Fatalf("%s: Narrow checkbox shifted from %+v to %+v", step, narrowBefore.Bounds, narrowNow.Bounds)
					}
					if dx, dy := longNow.Bounds.X-longBefore.Bounds.X, longNow.Bounds.Y-longBefore.Bounds.Y; dx < -0.5 || dx > 0.5 || dy < -0.5 || dy > 0.5 {
						t.Fatalf("%s: LongText checkbox shifted from %+v to %+v", step, longBefore.Bounds, longNow.Bounds)
					}
				}

				d := &s.CompactDescriptions.Form
				tt.ClickAt(longBefore.Bounds.Center())
				tt.Frame()
				if !d.LongText.Peek() {
					t.Fatal("clicking LongText did not enable long text")
				}
				assertFixed("after enabling LongText")

				// Clicking the original pre-toggle Narrow coordinate must hit reliably.
				tt.ClickAt(narrowBefore.Bounds.Center())
				tt.Frame()
				if !d.Narrow.Peek() {
					t.Fatal("clicking original Narrow coordinate missed after LongText expanded the table")
				}
				assertFixed("after enabling both LongText and Narrow")

				tt.ClickAt(longBefore.Bounds.Center())
				tt.Frame()
				if d.LongText.Peek() {
					t.Fatal("clicking original LongText coordinate did not turn it off")
				}
				assertFixed("after disabling LongText")

				tt.ClickAt(narrowBefore.Bounds.Center())
				tt.Frame()
				if d.Narrow.Peek() {
					t.Fatal("clicking original Narrow coordinate did not turn it off")
				}
				assertFixed("after restoring both toggles")
			})
		}
	}

	t.Run("detail-stage-stays-horizontally-centered", func(t *testing.T) {
		s := New()
		defer s.Close()
		defer func() { s.Browser.documentStageProbe = nil }()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Descriptions-04")
		var box ui.Element
		s.Browser.documentStageProbe = func(id string, el ui.Element) {
			if id == "usage" {
				box = el
			}
		}
		tt := newGalleryTester(t, s.View, 1920, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		defer tt.Close()
		for _, lang := range []string{"zh-Hans", "en"} {
			tt.SetLocale(lang)
			tt.Frame()
			tt.Frame()
			im := tt.Image()
			stage := box.Bounds()
			left, right, ok := previewInkGaps(im, stage, im.RGBAAt(400, 120))
			if !ok || math.Abs(float64(left-right)) > maxPreviewInkImbalance {
				t.Errorf("%s Descriptions-04 stage at %+v has uneven painted margins: left %.0f, right %.0f", lang, stage, left, right)
			}
		}
	})
}
