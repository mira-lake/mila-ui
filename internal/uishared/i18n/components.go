package i18n

import "github.com/egoist/mygo/ui"

// StatusStateTextIn returns the localized label for a ui/status.State ordinal
// using c's locale (or the catalog source locale when c is nil).
// Ordinals follow ui/status.State: 0=Unknown, 1=Pending, 2=Running, 3=Done, 4=Failed.
func StatusStateTextIn(c *ui.Context, state uint8) string {
	key := "indicatorUnknown"
	switch state {
	case 1:
		key = "indicatorPending"
	case 2:
		key = "indicatorRunning"
	case 3:
		key = "indicatorDone"
	case 4:
		key = "indicatorFailed"
	}
	return TextFor(ResolveLocaleIn(c), key, nil)
}

// BadgePresenceTextIn returns the localized label for a ui/badge.BadgePresence
// ordinal using c's locale (or the catalog source locale when c is nil).
// Ordinals follow ui/badge.BadgePresence: 1=Online, 2=Offline, 3=Busy, 4=Degraded, 5=Error.
func BadgePresenceTextIn(c *ui.Context, presence uint8) string {
	var key string
	switch presence {
	case 1:
		key = "presenceOnline"
	case 2:
		key = "presenceOffline"
	case 3:
		key = "presenceBusy"
	case 4:
		key = "presenceDegraded"
	case 5:
		key = "presenceError"
	default:
		return ""
	}
	return TextFor(ResolveLocaleIn(c), key, nil)
}

// BadgeAccessibleSummaryIn resolves a visible badge's accessible description
// using c's locale for presence and unread-dot fallbacks.
func BadgeAccessibleSummaryIn(c *ui.Context, visible bool, label, displayText string, presence uint8, dot bool) string {
	if !visible {
		return ""
	}
	if label != "" {
		return label
	}
	if displayText != "" {
		return displayText
	}
	if text := BadgePresenceTextIn(c, presence); text != "" {
		return text
	}
	if dot {
		return TextFor(ResolveLocaleIn(c), "badgeUnread", nil)
	}
	return ""
}

// StatusBarLabelFor returns the localized label for a built-in status.BarStatusID.
func StatusBarLabelFor(loc, id string) string {
	switch id {
	case "operational":
		return TextFor(loc, "statusBarOperational", nil)
	case "degraded":
		return TextFor(loc, "statusBarDegraded", nil)
	case "outage":
		return TextFor(loc, "statusBarOutage", nil)
	case "maintenance":
		return TextFor(loc, "statusBarMaintenance", nil)
	case "unknown":
		return TextFor(loc, "statusBarUnknown", nil)
	default:
		return id
	}
}

// SessionStatusTextFor returns the localized primary label for a session tone
// string in loc, falling back to "sessionUnknown" for empty or unknown values.
func SessionStatusTextFor(loc, tone string) string {
	key := "sessionUnknown"
	switch tone {
	case "idle":
		key = "sessionIdle"
	case "running":
		key = "sessionRunning"
	case "waiting":
		key = "sessionWaiting"
	case "interrupting":
		key = "sessionInterrupting"
	case "agents":
		key = "sessionAgents"
	case "unread":
		key = "sessionUnread"
	case "hibernated":
		key = "sessionHibernated"
	case "offline":
		key = "sessionReleased"
	case "error":
		key = "sessionError"
	}
	return TextFor(loc, key, nil)
}

// SessionStatusTextIn returns the localized primary label for a session tone
// string using c's locale (or the catalog source locale when c is nil).
func SessionStatusTextIn(c *ui.Context, tone string) string {
	return SessionStatusTextFor(ResolveLocaleIn(c), tone)
}
