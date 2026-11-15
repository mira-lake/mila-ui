package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"strings"
	"testing"
)

func TestExpandableTextFormsAndFullCopy(t *testing.T) {
	for _, language := range []string{"en", "zh-Hans"} {
		for index := 0; index < 3; index++ {
			t.Run(fmt.Sprintf("%s/%d", language, index), func(t *testing.T) {
				tt := ui.NewTester(func(c *ui.Context) {
					ui.Column(c).Fill().Children(func() { renderExpandableText(c, index) })
				}, 800, 1000)
				tt.SetLocale(language)
				tt.Frame()
				if !strings.Contains(expandableTextSource(index, language), fmt.Sprintf("Lines: %d", expandableTextLines(index))) {
					t.Fatal("usage density differs from preview")
				}
				if err := tt.Click(galleryText(language, "etCopy")); err != nil {
					t.Fatal(err)
				}
				if tt.Clipboard() != galleryText(language, "etBody") {
					t.Fatal("full-text copy lost body")
				}
				if err := tt.Click(galleryText(language, "etMore")); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func TestExpandableTextDurationUsage(t *testing.T) {
	for _, language := range []string{"en", "zh-Hans"} {
		if !strings.Contains(expandableTextSourceDuration(0, language, 180), "Duration: 180 * time.Millisecond") {
			t.Fatal("usage did not reflect chosen duration")
		}
	}
}

func TestExpandableTextCustomizationIsOutsidePreview(t *testing.T) {
	s := New()
	s.Page = 650
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() { s.expandableTextSections(0)[0].Body(c, 720) })
	}, 800, 1000)
	tt.SetLocale("en")
	tt.Frame()
	toggle, ok := tt.Find("Read more")
	if !ok {
		t.Fatal("missing preview disclosure")
	}
	heading, ok := tt.Find(galleryText("en", "documentExample01"))
	if !ok {
		t.Fatal("missing shared customization area")
	}
	control, ok := tt.Find("Transition time")
	if !ok || heading.Y < toggle.Y+toggle.H || control.Y < heading.Y {
		t.Fatalf("settings should follow preview: toggle=%+v heading=%+v slider=%+v", toggle, heading, control)
	}
	if err := tt.Click("320 DIP"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if err := tt.Click("Copy code: Usage"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tt.Clipboard(), "Duration: 600 * time.Millisecond") {
		t.Fatal("customization did not update copyable code")
	}
	s.Browser.ModuleStageOnly = true
	tt.Frame()
	if _, ok := tt.Find("Transition time"); ok {
		t.Fatal("module stage leaked customization controls")
	}
}
