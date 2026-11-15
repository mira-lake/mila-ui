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
