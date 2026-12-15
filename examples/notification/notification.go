// Package notificationexamples contains canonical, compilable Mila UI notification usage examples.
package notificationexamples

import (
	"fmt"
	"time"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/notification"
)

// Notification01 demonstrates a basic window notification viewport and trigger.
//
//mila:example Notification-01
func Notification01(notices *notification.State) {
	// Retain notices (*notification.State) per window and mount Viewport once in the root.
	notification.Viewport(notices, notification.NotificationViewportOptions{})

	button.Button("Show notification", button.Options{}).OnClick(func() {
		notices.Show(notification.Notice{
			ID:          "export",
			Title:       "Export ready",
			Description: "Session transcript has been organized; you can continue working.",
		})
	})
}

// Notification02 demonstrates semantic notification tones.
//
//mila:example Notification-02
func Notification02(notices *notification.State) {
	// Retain notices (*notification.State) per window and mount Viewport once in the root.
	notification.Viewport(notices, notification.NotificationViewportOptions{})

	button.Button("Show success", button.Options{}).OnClick(func() {
		notices.Show(notification.Notice{
			Title:       "Export completed",
			Description: "Archive written to the export folder.",
			Tone:        notification.Success,
		})
		// Other tones: notification.Info, notification.Warning, notification.Error.
	})
}

// Notification03 demonstrates a persistent notification with an explicit action button.
//
//mila:example Notification-03
func Notification03(notices *notification.State, openExportedFile func()) {
	// Retain notices (*notification.State) per window and mount Viewport once in the root.
	notification.Viewport(notices, notification.NotificationViewportOptions{})

	button.Button("Show action notice", button.Options{}).OnClick(func() {
		notices.Show(notification.Notice{
			ID:          "export",
			Title:       "Export bundle ready",
			Description: "Select the action below to open it, or dismiss this notice.",
			Tone:        notification.Success,
			Duration:    -1,
			Action:      "Open file",
			OnAction:    openExportedFile,
		})
	})
}

// Notification04 demonstrates replacing an in-progress notification in place under the same ID.
//
//mila:example Notification-04
func Notification04(notices *notification.State) {
	// Retain notices (*notification.State) per window and mount Viewport once in the root.
	notification.Viewport(notices, notification.NotificationViewportOptions{})

	button.Button("Start export", button.Options{}).Key("start").OnClick(func() {
		notices.Show(notification.Notice{
			ID:          "export",
			Title:       "Preparing session transcript",
			Description: "Retained while the archive is prepared; updates in place when ready.",
			Tone:        notification.Info,
			Duration:    -1,
		})
	})
	// When the host receives the actual result, update the same ID:
	button.Button("Mark ready", button.Options{}).Key("finish").OnClick(func() {
		notices.Show(notification.Notice{
			ID:           "export",
			Title:        "Session transcript ready",
			Description:  "Updated in place under the same ID with a fresh countdown.",
			Tone:         notification.Success,
			ShowProgress: true,
		})
	})
}

// Notification05 demonstrates bounded notification stacking and dismissing the entire stack.
//
//mila:example Notification-05
func Notification05(notices *notification.State) {
	// Retain notices (*notification.State) per window and mount Viewport once in the root.
	notification.Viewport(notices, notification.NotificationViewportOptions{})

	button.Button("Show stack", button.Options{}).Key("stack").OnClick(func() {
		for i := 1; i <= 4; i++ {
			notices.Show(notification.Notice{
				ID:          fmt.Sprintf("notice-%d", i),
				Title:       fmt.Sprintf("Notification %d", i),
				Description: "Up to three notices stay visible; a fourth dismisses the oldest.",
				Tone:        notification.Info,
				Duration:    8 * time.Second,
			})
		}
	})
	// Oldest is dismissed when a fourth arrives. To dismiss this stack:
	button.Button("Dismiss all", button.Options{}).Key("clear").OnClick(notices.DismissAll)
}

// Notification06 demonstrates countdown progress lines with pause-on-hover and continue-on-hover policies.
//
//mila:example Notification-06
func Notification06(notices *notification.State) {
	// Retain notices (*notification.State) per window and mount Viewport once in the root.
	notification.Viewport(notices, notification.NotificationViewportOptions{})

	button.Button("Pause on hover", button.Options{}).Key("pause").OnClick(func() {
		notices.Show(notification.Notice{
			ID:           "countdown-pause",
			Title:        "Pause on hover",
			Description:  "Closes after 8 seconds. Hovering the stack pauses both timer and progress line.",
			Tone:         notification.Info,
			Duration:     8 * time.Second,
			ShowProgress: true,
		})
	})
	// The second button keeps counting while hovered; keyboard focus pauses either notice.
	button.Button("Continue on hover", button.Options{}).Key("continue").OnClick(func() {
		notices.Show(notification.Notice{
			ID:             "countdown-continue",
			Title:          "Continue on hover",
			Description:    "Closes after 8 seconds. Continues counting on pointer hover; pauses on keyboard focus.",
			Tone:           notification.Info,
			Duration:       8 * time.Second,
			ShowProgress:   true,
			NoPauseOnHover: true,
		})
	})
}

// Notification07 demonstrates a collapsible bottom-end notification stack that expands on hover or focus.
//
//mila:example Notification-07
func Notification07(notices *notification.State, retryCharge func()) {
	// Retain notices (*notification.State) per window and mount Viewport once in the root.
	notification.Viewport(notices, notification.NotificationViewportOptions{
		Stack:     notification.StackCollapsible,
		Placement: notification.BottomEnd,
	})

	// Add the newest notice last; hover or Tab expands the stack.
	button.Button("Show collapsible stack", button.Options{}).OnClick(func() {
		notices.Show(notification.Notice{
			ID:          "member",
			Title:       "Emma Collins joined Atlas redesign",
			Description: "They can comment on files and review release handoffs.",
			Tone:        notification.Info,
			Duration:    14 * time.Second,
		})
		notices.Show(notification.Notice{
			ID:           "storage",
			Title:        "Storage is 92% full",
			Description:  "Workspace uses 9.2 of 10 GB. Exports pause at the limit.",
			Tone:         notification.Warning,
			Duration:     14 * time.Second,
			ShowProgress: true,
		})
		notices.Show(notification.Notice{
			ID:          "billing",
			Title:       "Payment declined",
			Description: "Card ending 4242 was declined by the issuer.",
			Tone:        notification.Error,
			Duration:    -1,
			Action:      "Retry",
			OnAction:    retryCharge,
		})
	})
}
