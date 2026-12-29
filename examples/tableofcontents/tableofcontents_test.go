package tableofcontentsexamples_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	tableofcontentsexamples "github.com/mira-lake/mila-ui/examples/tableofcontents"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleArticle() string {
	var b strings.Builder
	b.WriteString("# Design Overview\n\n")
	for i := 1; i <= 12; i++ {
		fmt.Fprintf(&b, "## Section %d\n\nDetailed documentation paragraph for section %d describing component boundaries, scrolling, and keyboard navigation.\n\n", i, i)
	}
	return b.String()
}

func TestTableOfContentsExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	var model tableofcontentsexamples.Model
	defer model.Close()
	article := sampleArticle()

	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
			tableofcontentsexamples.TableOfContents01(&model, article)
		})
	}, 960, 640)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Table of contents"); !ok {
		t.Fatal("missing Table of contents navigation landmark")
	}
	if err := tt.Click("Section 12"); err != nil {
		t.Fatalf("click Section 12: %v", err)
	}
	tt.Advance(time.Second)
	if model.Reader.Scroll().Y() <= 0 {
		t.Fatal("clicking Section 12 did not scroll the reader")
	}

	t.Run("narrow container stacks TOC above article", func(t *testing.T) {
		var narrowModel tableofcontentsexamples.Model
		defer narrowModel.Close()
		narrow := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(200)).Children(func() {
				tableofcontentsexamples.TableOfContents01(&narrowModel, article)
			})
		}, 200, 640)
		defer narrow.Close()
		narrow.SetLocale("en")
		narrow.Frame()
		narrow.Frame()
		if w := narrowModel.Reader.View().Shown().W; w <= 0 {
			t.Fatalf("narrow container collapsed article width to %v", w)
		}
	})
}
