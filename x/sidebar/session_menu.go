package sidebar

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/session"
)

// DefaultSessionDeleteHoldDuration is the continuous hold duration required to
// confirm destructive session deletion when HoldDuration is left zero.
const DefaultSessionDeleteHoldDuration = overlay.HoldConfirmDuration

// SessionMenuActionID identifies a canonical action emitted by
// [SessionActionMenu].
type SessionMenuActionID string

const (
	// SessionActionOpen opens or focuses the session view.
	SessionActionOpen SessionMenuActionID = "open"
	// SessionActionFork creates a branched continuation session.
	SessionActionFork SessionMenuActionID = "fork"
	// SessionActionHibernate suspends an active session or resumes a hibernated one.
	SessionActionHibernate SessionMenuActionID = "hibernate"
	// SessionActionMarkRead clears the session's unread indicator.
	SessionActionMarkRead SessionMenuActionID = "mark-read"
	// SessionActionArchive moves the session out of the active sidebar list.
	SessionActionArchive SessionMenuActionID = "archive"
	// SessionActionDelete permanently removes the session after hold confirmation.
	SessionActionDelete SessionMenuActionID = "delete"
)

// SessionMenuOptions describes host-supplied session identity, status, and
// action callbacks for [SessionActionMenu]. Zero values produce a standard
// three-section session context menu. Chain Element.Disabled on the returned
// element to disable both the inline trigger and row context menu.
type SessionMenuOptions struct {
	// ObjectID identifies this session for the lifetime of the mount and is
	// passed unchanged to OnAction.
	ObjectID string
	// Title is the session heading rendered in the menu header.
	Title prop.Text
	// Detail optionally overrides the localized status subtitle in the header.
	// When empty, it derives from Tone via [session.StatusText].
	Detail prop.Text
	// HeaderIcon optionally displays the session provider glyph in the header.
	HeaderIcon func() *ui.SVG
	// Tone reports the session's current lifecycle state. Hibernated sessions
	// switch the hibernate action label and icon to resume.
	Tone func() session.Tone
	// Unread reports whether the session currently has unread activity.
	Unread prop.Bool
	// TriggerLabel optionally overrides the accessible menu trigger label.
	TriggerLabel prop.Text
	// Outcome optionally displays a host-reported status message in the menu.
	Outcome prop.Text
	// ContextOnly omits the inline trigger button when contextTarget is valid.
	ContextOnly bool
	// MaxHeight optionally caps the menu popup height in DIPs.
	MaxHeight float32
	// TrailingIconMode configures how trailing source icons appear on rows.
	TrailingIconMode menu.TrailingIconMode
	// HoldDuration overrides [DefaultSessionDeleteHoldDuration] (600ms) for
	// SessionActionDelete.
	HoldDuration time.Duration
	// DisabledReason may return an explanation for an unavailable built-in
	// action. Such actions are disabled and never invoke OnAction.
	DisabledReason func(SessionMenuActionID) string
	// ExtraActions optionally appends additional caller actions into their
	// declared menu sections.
	ExtraActions func() []menu.ActionItem
	// OnAction handles canonical session menu actions with the original ObjectID.
	OnAction func(objectID string, action SessionMenuActionID)
}

func readSessionTone(fn func() session.Tone) session.Tone {
	if fn == nil {
		return ""
	}
	return fn()
}

// SessionMenuItems builds the canonical localized action list for a persistent
// session context menu so callers can pass options directly to
// [SessionActionMenu] or inspect and extend the structured items.
func SessionMenuItems(o SessionMenuOptions) []menu.ActionItem {
	return sessionMenuItemsIn(ui.Current(), o)
}

func sessionMenuItemsIn(c *ui.Context, o SessionMenuOptions) []menu.ActionItem {
	loc := i18n.ResolveLocaleIn(c)
	invoke := func(action SessionMenuActionID) func(string) {
		if o.OnAction == nil {
			return nil
		}
		return func(id string) { o.OnAction(id, action) }
	}
	holdDur := o.HoldDuration
	if holdDur <= 0 {
		holdDur = DefaultSessionDeleteHoldDuration
	}

	tone := readSessionTone(o.Tone)
	unread := prop.ReadBool(o.Unread)
	var extra []menu.ActionItem
	if o.ExtraActions != nil {
		extra = o.ExtraActions()
	}

	hibLabel := i18n.TextFor(loc, "sessionMenuHibernate", nil)
	hibIcon := icons.Moon()
	if tone == session.Hibernated {
		hibLabel = i18n.TextFor(loc, "sessionMenuResume", nil)
		hibIcon = icons.Play()
	}

	items := make([]menu.ActionItem, 0, 6+len(extra))
	items = append(items,
		menu.ActionItem{
			ID:       string(SessionActionOpen),
			Label:    i18n.TextFor(loc, "sessionMenuOpen", nil),
			Section:  0,
			Icon:     icons.AppWindow(),
			OnInvoke: invoke(SessionActionOpen),
		},
		menu.ActionItem{
			ID:       string(SessionActionFork),
			Label:    i18n.TextFor(loc, "sessionMenuFork", nil),
			Command:  "/fork",
			Section:  0,
			Icon:     icons.GitFork(),
			OnInvoke: invoke(SessionActionFork),
		},
		menu.ActionItem{
			ID:       string(SessionActionHibernate),
			Label:    hibLabel,
			Section:  1,
			Icon:     hibIcon,
			OnInvoke: invoke(SessionActionHibernate),
		},
		menu.ActionItem{
			ID:       string(SessionActionMarkRead),
			Label:    i18n.TextFor(loc, "sessionMenuMarkRead", nil),
			Section:  1,
			Icon:     icons.Check(),
			Disabled: !session.HasUnread(tone, unread),
			OnInvoke: invoke(SessionActionMarkRead),
		},
		menu.ActionItem{
			ID:       string(SessionActionArchive),
			Label:    i18n.TextFor(loc, "sessionMenuArchive", nil),
			Command:  "/archive",
			Section:  2,
			Icon:     icons.Archive(),
			OnInvoke: invoke(SessionActionArchive),
		},
		menu.ActionItem{
			ID:           string(SessionActionDelete),
			Label:        i18n.TextFor(loc, "sessionMenuHoldDelete", nil),
			Command:      "/delete",
			Section:      2,
			Danger:       true,
			HoldDuration: holdDur,
			Icon:         icons.Trash2(),
			OnInvoke:     invoke(SessionActionDelete),
		},
	)
	if o.DisabledReason != nil {
		for i := range items {
			if why := o.DisabledReason(SessionMenuActionID(items[i].ID)); why != "" {
				items[i].Disabled = true
				items[i].Reason = why
				items[i].OnInvoke = nil
			}
		}
	}
	if len(extra) > 0 {
		items = append(items, extra...)
	}
	return items
}

// SessionActionMenu attaches a canonical three-section contextual menu to a
// persistent session row using [menu.ActionMenu]. Callers retain one
// *menu.ActionMenuState per session ID in each window. Even with ContextOnly,
// SessionActionMenu returns a valid chainable host element so chaining
// Element.Disabled disables both the inline trigger and row context menu.
func SessionActionMenu(state *menu.ActionMenuState, o SessionMenuOptions, contextTarget ui.Element) ui.Element {
	c := ui.Current()
	detail := func() string {
		if t := strings.TrimSpace(prop.ReadText(o.Detail)); t != "" {
			return t
		}
		return i18n.SessionStatusTextIn(c, string(readSessionTone(o.Tone)))
	}
	trigger := func() string {
		if t := strings.TrimSpace(prop.ReadText(o.TriggerLabel)); t != "" {
			return t
		}
		loc := i18n.ResolveLocaleIn(c)
		if title := strings.TrimSpace(prop.ReadText(o.Title)); title != "" {
			return i18n.TextFor(loc, "sessionMenuTrigger", map[string]any{"title": title})
		}
		return i18n.TextFor(loc, "sessionMenuTriggerFallback", nil)
	}
	return mountActionMenuHost(state, menu.ActionMenuOptions{
		ObjectID:         prop.Str(o.ObjectID),
		TriggerLabel:     trigger,
		Outcome:          o.Outcome,
		ContextOnly:      o.ContextOnly,
		MaxHeight:        o.MaxHeight,
		Actions:          func() []menu.ActionItem { return sessionMenuItemsIn(c, o) },
		Title:            o.Title,
		Detail:           detail,
		HeaderIcon:       o.HeaderIcon,
		TrailingIconMode: o.TrailingIconMode,
	}, contextTarget)
}
