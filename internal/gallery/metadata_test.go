package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMetadataFormsNativeEvidence(t *testing.T) {
	for index := range metadataIDs {
		for _, language := range []string{"zh-Hans", "en"} {
			for _, dark := range []bool{false, true} {
				for _, width := range []int{280, 680} {
					d := newMetadataDemo()
					tt := newGalleryTester(t, func() {
						c := ui.Current()
						c.SetTheme(theme.Theme(dark))
						ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() { renderMetadata(index, &d) })
					}, float32(width), 500)
					tt.SetLocale(language)
					if index < 2 {
						keys := []string{"Object", "Collection", "Edition", "Directory"}
						if index == 1 {
							keys = []string{"Object", "Availability", "Directory", "Channel"}
						}
						var height float32
						for _, key := range keys {
							row, ok := tt.AccessByRole(ui.RoleListItem, metadataText(language, key))
							if !ok || (height > 0 && row.Bounds.H != height) {
								t.Fatalf("mixed value types broke the compact row rhythm: %s %v", key, row.Bounds)
							}
							height = row.Bounds.H
						}
					}
					for _, name := range []string{metadataText(language, "Object"), metadataText(language, "Directory"), metadataText(language, "Channel")} {
						if node, ok := tt.AccessNamed(name); ok && (node.Bounds.X < 12 || node.Bounds.X+node.Bounds.W > float32(width-11)) {
							t.Fatalf("form=%d language=%s width=%d: %s escaped: %v", index, language, width, name, node.Bounds)
						}
					}
					saveDescriptionsEvidence(t, tt, fmt.Sprintf("metadata-%d-%s-%d-dark-%v", index, language, width, dark))
					if index == 1 {
						mustClick(t, tt, metadataText(language, "CopyPath"))
						if tt.Clipboard() != metadataPath || d.Changes.Peek() != 0 {
							t.Fatal("rich path copy crossed native controls")
						}
					}
					if index >= 2 {
						role := ui.RolePopUpButton
						if index == 3 {
							role = ui.RoleComboBox
						}
						node, ok := tt.AccessByRole(role, metadataText(language, "Channel"))
						if !ok {
							t.Fatal("missing native select")
						}
						tt.ClickAt(ui.Point{X: node.Bounds.X + node.Bounds.W/2, Y: node.Bounds.Y + node.Bounds.H/2})
						saveDescriptionsEvidence(t, tt, fmt.Sprintf("metadata-%d-popup-%s-%d-dark-%v", index, language, width, dark))
						tt.Key(0, ui.KeyEscape)
					}
					code := metadataCode(index, &d, language)
					if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc view(){\n"+code+"\n}", 0); err != nil {
						t.Fatal(err)
					}
					if n := testing.AllocsPerRun(10, func() { metadataCode(index, &d, language) }); n != 0 {
						t.Fatalf("warm usage allocated %v", n)
					}
					tt.Close()
				}
			}
		}
	}
}

func TestMetadataRoutesAndInstanceIsolation(t *testing.T) {
	codes := []string{"Descriptions-08", "Descriptions-09", "Select-09", "Select-10"}
	for index, code := range codes {
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.Index != 540+index || entry.ID != metadataIDs[index] {
			t.Fatalf("missing fixed identity: %s", code)
		}
		if index >= 2 && entry.Category != "输入与选择" {
			t.Fatal("minimal select left its selection category")
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := newGalleryTester(t, s.View, float32(width), 1000)
			if tt.HasText(galleryText("zh-Hans", "documentExample02")) {
				t.Fatal("untouched example showed an empty feedback section")
			}
			mustClick(t, tt, metadataText("zh-Hans", "Narrow"))
			d := &s.Metadata.Forms[index]
			if !d.Narrow.Peek() || s.Metadata.Previews[index].Narrow.Peek() || s.Metadata.Forms[(index+1)%4].Narrow.Peek() {
				t.Fatal("settings escaped their mounted instance")
			}
			if !strings.Contains(metadataCode(index, d, "zh-Hans"), "MaxWidth(280)") {
				t.Fatal("usage did not follow narrow setting")
			}
			saveDescriptionsEvidence(t, tt, fmt.Sprintf("%s-page-%d", code, width))
			if index < 2 {
				mustClick(t, tt, metadataText("zh-Hans", "LongText"))
				if !d.LongText.Peek() || s.Metadata.Previews[index].LongText.Peek() || !tt.HasText(metadataText("zh-Hans", "LongNote")) || !strings.Contains(metadataCode(index, d, "zh-Hans"), metadataText("zh-Hans", "LongNote")) {
					t.Fatal("long-text setting lost its isolated preview or matching usage")
				}
				saveDescriptionsEvidence(t, tt, fmt.Sprintf("%s-long-page-%d", code, width))
			}
			tt.Close()
			s.Close()
		}
	}
}

func TestMetadataSearchRetainsQueryAcrossLocaleAndResize(t *testing.T) {
	d := newMetadataDemo()
	appearance := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
	tt := newGalleryTester(t, func() {
		theme.AdoptAppearance(appearance)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() { renderMetadata(3, &d) })
	}, 680, 500)
	tt.SetLocale("en")
	node, _ := tt.AccessByRole(ui.RoleComboBox, "Channel")
	tt.ClickAt(ui.Point{X: node.Bounds.X + node.Bounds.W/2, Y: node.Bounds.Y + node.Bounds.H/2})
	tt.Type("observations")
	appearance.Set(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
	tt.Resize(280, 500)
	tt.SetLocale("zh-Hans")
	if !tt.Focused("渠道") || d.Query.Peek() != "observations" || d.Selected.Peek() != "stable" || d.Changes.Peek() != 0 {
		t.Fatal("presentation change replaced the current editor")
	}
	tt.SetLocale("en")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if d.Selected.Peek() != "preview" || d.Changes.Peek() != 1 || d.Query.Peek() != "" {
		t.Fatal("search confirmation lost original option identity")
	}
}

func TestMetadataDropdownValueAlignsWithPlainValues(t *testing.T) {
	d := newMetadataDemo()
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() { renderMetadata(1, &d) })
	}, 680, 500)
	tt.SetLocale("en")
	tt.Frame()

	linkBounds, ok := tt.Find("Northstar Archive")
	if !ok {
		t.Fatal("missing plain link value")
	}
	selectText, ok := tt.Find(metadataText("en", "Stable"))
	if !ok {
		t.Fatal("missing select trigger text")
	}
	if diff := selectText.X - linkBounds.X; diff < -1 || diff > 1 {
		t.Fatalf("Descriptions-09 dropdown value left edge %.1f misaligned with plain value %.1f", selectText.X, linkBounds.X)
	}
}

func TestMetadataSearchKeepsCompositionWhileNarrowing(t *testing.T) {
	d := newMetadataDemo()
	tt := newGalleryTester(t, func() { renderMetadata(3, &d) }, 600, 400)
	tt.SetLocale("en")
	node, ok := tt.AccessByRole(ui.RoleComboBox, "Channel")
	if !ok {
		t.Fatal("missing search field")
	}
	tt.ClickAt(ui.Point{X: node.Bounds.X + node.Bounds.W/2, Y: node.Bounds.Y + node.Bounds.H/2})
	tt.Type("p")
	tt.Compose("re", 2)
	d.Narrow.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if !tt.Focused("Channel") || d.Query.Peek() != "p" || d.Selected.Peek() != "stable" || d.Changes.Peek() != 0 {
		t.Fatal("resizing lost the active composition or committed an option")
	}
	tt.Type("re")
	if d.Query.Peek() != "pre" {
		t.Fatalf("committed query = %q", d.Query.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	if d.Selected.Peek() != "preview" || d.Changes.Peek() != 1 || d.Query.Peek() != "" {
		t.Fatal("confirmation after composition did not commit the preview option once")
	}
}
