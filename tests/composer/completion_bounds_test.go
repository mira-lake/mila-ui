package composer_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
)

func TestCompletionPopupClampsTopAndFlipsBelowNearViewportTop(t *testing.T) {
	items := make([]composer.CompletionItem, 0, 12)
	for i := range 12 {
		items = append(items, composer.CompletionItem{
			ID:       fmt.Sprintf("file-%d", i),
			Trigger:  composer.TriggerMention,
			Label:    fmt.Sprintf("module_%02d.go", i),
			Subtitle: "pkg/service",
			Category: "file",
		})
	}

	t.Run("FlipsBelowWhenNearTopHeader", func(t *testing.T) {
		state := composer.NewState()
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(130, 40, 0, 40).Children(func() {
				composer.Composer(c.Key("comp"), state, composer.Options{
					Completion: composer.CompletionOptions{
						Items: items,
					},
				})
			})
		}, 1024, 900)
		tt.SetLocale("en")
		tt.Frame()
		tf, ok := tt.AccessByRole(ui.RoleTextField, "")
		if !ok {
			t.Fatal("missing composer text field")
		}
		tt.ClickAt(tf.Bounds.X+16, tf.Bounds.Y+16)
		tt.Type("@")
		tt.Frame()
		tt.Frame()
		popup, ok := tt.AccessByRole(ui.RolePopup, "")
		if !ok {
			t.Fatal("expected @ completion popup to open")
		}
		if popup.Bounds.Y < 64 {
			t.Fatalf("completion popup encroached into desktop top header bar: bounds=%+v", popup.Bounds)
		}
		if popup.Bounds.Y < 130 {
			t.Fatalf("expected completion popup to flip below near-top composer, got bounds=%+v", popup.Bounds)
		}
	})

	t.Run("ClampsAboveToTopSafeInset", func(t *testing.T) {
		state := composer.NewState()
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(250, 40, 0, 40).Children(func() {
				composer.Composer(c.Key("comp-mid"), state, composer.Options{
					Completion: composer.CompletionOptions{
						Items: items,
					},
				})
			})
		}, 1024, 900)
		tt.SetLocale("en")
		tt.Frame()
		tf, ok := tt.AccessByRole(ui.RoleTextField, "")
		if !ok {
			t.Fatal("missing composer text field")
		}
		tt.ClickAt(tf.Bounds.X+16, tf.Bounds.Y+16)
		tt.Type("@")
		tt.Frame()
		tt.Frame()
		popup, ok := tt.AccessByRole(ui.RolePopup, "")
		if !ok {
			t.Fatal("expected @ completion popup to open")
		}
		if popup.Bounds.Y < 64 {
			t.Fatalf("completion popup crossed desktop top safe inset: bounds=%+v", popup.Bounds)
		}
	})
}
