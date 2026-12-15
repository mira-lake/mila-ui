package paginationexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	paginationexamples "github.com/mira-lake/mila-ui/examples/pagination"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPaginationExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("Pagination-01", func(t *testing.T) {
		model := &paginationexamples.PagesModel{Page: ui.NewSignal(2)}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				paginationexamples.Pagination01(model)
			})
		}, 480, 140)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Page 4"); err != nil {
			t.Fatalf("click Page 4: %v", err)
		}
		if model.Page.Peek() != 4 {
			t.Fatalf("Page = %d, want 4", model.Page.Peek())
		}
	})

	t.Run("Pagination-02", func(t *testing.T) {
		model := &paginationexamples.LoadMoreModel{
			Page:   ui.NewSignal(1),
			Loaded: ui.NewSignal(10),
			Busy:   ui.NewSignal(false),
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				paginationexamples.Pagination02(model)
			})
		}, 640, 140)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Load more"); err != nil {
			t.Fatalf("click Load more: %v", err)
		}
		if model.Page.Peek() != 2 || model.Loaded.Peek() != 20 {
			t.Fatalf("page=%d loaded=%d, want 2/20", model.Page.Peek(), model.Loaded.Peek())
		}
	})
}
