package notificationexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	notificationexamples "github.com/mira-lake/mila-ui/examples/notification"
	"github.com/mira-lake/mila-ui/ui/notification"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNotificationExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)

	t.Run("Notification-01", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var notices notification.State
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				notificationexamples.Notification01(&notices)
			})
		}, 640, 400)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Show notification"); err != nil {
			t.Fatalf("click trigger: %v", err)
		}
		if !tt.HasText("Export ready") {
			t.Fatalf("missing basic notice: %v", tt.Texts())
		}
	})

	t.Run("Notification-02", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var notices notification.State
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				notificationexamples.Notification02(&notices)
			})
		}, 640, 400)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Show success"); err != nil {
			t.Fatalf("click trigger: %v", err)
		}
		if !tt.HasText("Export completed") {
			t.Fatalf("missing success notice: %v", tt.Texts())
		}
	})

	t.Run("Notification-03", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var notices notification.State
		opened := 0
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				notificationexamples.Notification03(&notices, func() { opened++ })
			})
		}, 640, 400)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Show action notice"); err != nil {
			t.Fatalf("click trigger: %v", err)
		}
		if err := tt.Click("Open file"); err != nil {
			t.Fatalf("click action: %v", err)
		}
		if opened != 1 {
			t.Fatalf("opened = %d, want 1", opened)
		}
	})

	t.Run("Notification-04", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var notices notification.State
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl)).Children(func() {
				notificationexamples.Notification04(&notices)
			})
		}, 640, 400)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Start export"); err != nil {
			t.Fatalf("click Start export: %v", err)
		}
		if !tt.HasText("Preparing session transcript") {
			t.Fatalf("missing start notice: %v", tt.Texts())
		}
		if err := tt.Click("Mark ready"); err != nil {
			t.Fatalf("click Mark ready: %v", err)
		}
		if !tt.HasText("Session transcript ready") || tt.HasText("Preparing session transcript") {
			t.Fatalf("in-place update failed: %v", tt.Texts())
		}
	})

	t.Run("Notification-05", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var notices notification.State
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl)).Children(func() {
				notificationexamples.Notification05(&notices)
			})
		}, 640, 480)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Show stack"); err != nil {
			t.Fatalf("click Show stack: %v", err)
		}
		if !tt.HasText("Notification 4") || tt.HasText("Notification 1") {
			t.Fatalf("expected newest 3 notices visible: %v", tt.Texts())
		}
		if err := tt.Click("Dismiss all"); err != nil {
			t.Fatalf("click Dismiss all: %v", err)
		}
		if tt.HasText("Notification 4") {
			t.Fatalf("stack not dismissed: %v", tt.Texts())
		}
	})

	t.Run("Notification-06", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var notices notification.State
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl)).Children(func() {
				notificationexamples.Notification06(&notices)
			})
		}, 960, 480)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Pause on hover"); err != nil {
			t.Fatalf("click Pause on hover: %v", err)
		}
		if err := tt.Click("Continue on hover"); err != nil {
			t.Fatalf("click Continue on hover: %v", err)
		}
		if !tt.HasText("Closes after 8 seconds. Continues counting on pointer hover; pauses on keyboard focus.") {
			t.Fatalf("missing countdown notices: %v", tt.Texts())
		}
	})

	t.Run("Notification-07", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var notices notification.State
		retried := 0
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				notificationexamples.Notification07(&notices, func() { retried++ })
			})
		}, 720, 520)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Show collapsible stack"); err != nil {
			t.Fatalf("click Show collapsible stack: %v", err)
		}
		tt.Advance(300 * time.Millisecond)
		if !tt.HasText("Payment declined") {
			t.Fatalf("missing front collapsible notice: %v", tt.Texts())
		}
		if err := tt.Click("Retry"); err != nil {
			t.Fatalf("click Retry: %v", err)
		}
		if retried != 1 {
			t.Fatalf("retried = %d, want 1", retried)
		}
	})
}

func TestNotificationCenter01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := &notificationexamples.CenterModel{
		Items: ui.NewSignalFunc([]notificationcenter.Item{
			{ID: "export", Group: "Today", Title: "Export completed", Preview: "notes.pdf", Action: "View"},
		}, nil),
	}
	var gotIntent notificationcenter.Intent
	var gotAction string
	var gotErrors []error
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Row().Style(style.Padding(theme.SpaceGroup)).Children(func() {
			notificationexamples.NotificationCenter01(
				model,
				func(err error) { gotErrors = append(gotErrors, err) },
				func(intent notificationcenter.Intent) { gotIntent = intent },
				func(id string) { gotAction = id },
			)
		})
	}, 960, 520)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	if err := tt.Click("Notifications, 1 Unread"); err != nil {
		t.Fatalf("open notification center: %v", err)
	}
	if !tt.HasText("Export completed") {
		t.Fatalf("missing center item: %v", tt.Texts())
	}
	if err := tt.Click("Mark all read"); err != nil {
		t.Fatalf("click Mark all read: %v", err)
	}
	if len(gotIntent.IDs) != 1 || gotIntent.IDs[0] != "export" || !gotIntent.Read {
		t.Fatalf("unexpected intent: %+v", gotIntent)
	}

	// Publish an invalid snapshot (duplicate IDs): must report error once without panicking
	// and preserve the previously accepted snapshot.
	model.Items.Set([]notificationcenter.Item{
		{ID: "dup", Group: "Today", Title: "First duplicate"},
		{ID: "dup", Group: "Today", Title: "Second duplicate"},
	})
	tt.Frame()
	if len(gotErrors) != 1 {
		t.Fatalf("expected 1 snapshot error, got %d (%v)", len(gotErrors), gotErrors)
	}
	if !tt.HasText("Export completed") {
		t.Fatalf("rejected snapshot lost previous items: %v", tt.Texts())
	}

	// Subsequent valid snapshot recovers cleanly without additional errors.
	model.Items.Set([]notificationcenter.Item{
		{ID: "sync", Group: "Today", Title: "Sync complete", Preview: "3 files updated"},
	})
	tt.Frame()
	if len(gotErrors) != 1 {
		t.Fatalf("unexpected extra error after valid snapshot: %v", gotErrors)
	}
	if !tt.HasText("Sync complete") {
		t.Fatalf("recovered snapshot did not render: %v", tt.Texts())
	}
	_ = gotAction
}
