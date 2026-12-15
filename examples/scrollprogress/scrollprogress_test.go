package scrollprogressexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	scrollprogressexamples "github.com/mira-lake/mila-ui/examples/scrollprogress"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestScrollProgress01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	policy := ui.NewSignal(motion.Policy{})
	model := &scrollprogressexamples.Model{Scroll: ui.NewScrollState()}
	renderArticle := func() {
		ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
			ui.Text("Article body").Style(style.Height(1200))
		})
	}
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		motion.Adopt(policy)
		ui.Column().Style(style.Width(480), style.Padding(theme.SpaceGroup)).Children(func() {
			scrollprogressexamples.ScrollProgress01(model, renderArticle)
		})
	}, 540, 420)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	model.Scroll.ScrollTo(0, model.Scroll.MaxY())
	tt.Frame()
	if model.Scroll.Y() <= 0 {
		t.Fatalf("article did not scroll: Y=%v MaxY=%v", model.Scroll.Y(), model.Scroll.MaxY())
	}
	if err := tt.Click("Back to top"); err != nil {
		t.Fatalf("click Back to top: %v", err)
	}
	tt.Advance(50 * time.Millisecond)
	if !model.Scroll.Scrolling() {
		t.Fatal("expected smooth scroll back to top")
	}
	policy.Set(motion.Policy{ReduceMotion: true})
	tt.Frame()
	if model.Scroll.Scrolling() {
		t.Fatal("reduced motion did not cancel active smooth scroll")
	}
	if err := tt.Click("Back to top"); err != nil {
		t.Fatalf("click Back to top under reduced motion: %v", err)
	}
	if model.Scroll.Y() != 0 {
		t.Fatalf("reduced-motion Back to top left Y=%v", model.Scroll.Y())
	}
}
