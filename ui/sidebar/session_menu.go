package sidebar

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/status"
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
// three-section session context menu.
type SessionMenuOptions struct {
	// ObjectID identifies this session across rebuilds and is passed unchanged
	// to OnAction.
	ObjectID string
	// Title is the session heading rendered in the menu header.
	Title string
	// Detail optionally overrides the localized status subtitle in the header.
	// When empty, it derives from Tone via [status.SessionStatusText].
	Detail string
	// HeaderIcon optionally displays the session provider glyph in the header.
	HeaderIcon *ui.SVG
	// Tone reports the session's current lifecycle state. Hibernated sessions
	// switch the hibernate action label and icon to resume.
	Tone status.SessionTone
	// Unread reports whether the session currently has unread activity.
	Unread bool
	// TriggerLabel optionally overrides the accessible menu trigger label.
	TriggerLabel string
	// Outcome optionally displays a host-reported status message in the menu.
	Outcome string
	// ContextOnly omits the inline trigger button when contextTarget is valid.
	ContextOnly bool
	// Disabled disables both the inline trigger and the row context menu.
	Disabled bool
	// MaxHeight optionally caps the menu popup height in DIPs.
	MaxHeight float32
	// TrailingIconMode configures how trailing source icons appear on rows.
	TrailingIconMode menu.TrailingIconMode
	// HoldDuration overrides [DefaultSessionDeleteHoldDuration] (600ms) for
	// SessionActionDelete.
	HoldDuration time.Duration
	// ExtraActions optionally appends additional caller actions into their
	// declared menu sections.
	ExtraActions []menu.ActionItem
	// OnAction handles canonical session menu actions with the original ObjectID.
	OnAction func(objectID string, action SessionMenuActionID)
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

	hibLabel := i18n.TextFor(loc, "sessionMenuHibernate", nil)
	hibIcon := icons.Moon()
	if o.Tone == status.SessionHibernated {
		hibLabel = i18n.TextFor(loc, "sessionMenuResume", nil)
		hibIcon = icons.Play()
	}

	items := make([]menu.ActionItem, 0, 6+len(o.ExtraActions))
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
			Disabled: !status.SessionHasUnread(o.Tone, o.Unread),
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
	if len(o.ExtraActions) > 0 {
		items = append(items, o.ExtraActions...)
	}
	return items
}

// SessionActionMenu attaches a canonical three-section contextual menu to a
// persistent session row using [menu.ActionMenu]. Callers retain one
// *menu.ActionMenuState per session ID in each window.
func SessionActionMenu(state *menu.ActionMenuState, o SessionMenuOptions, contextTarget ui.Element) ui.Element {
	return SessionActionMenuFunc(state, func() SessionMenuOptions { return o }, contextTarget)
}

// SessionActionMenuFunc updates a mounted menu from the host's reactive source.
func SessionActionMenuFunc(state *menu.ActionMenuState, source func() SessionMenuOptions, contextTarget ui.Element) ui.Element {
	c := ui.Current()
	read := ui.NewMemo(func() *SessionMenuOptions { o := source(); return &o })
	detail := func() string {
		o := read.Get()
		if t := strings.TrimSpace(o.Detail); t != "" {
			return t
		}
		return status.SessionStatusTextIn(c, o.Tone)
	}
	trigger := func() string {
		o := read.Get()
		if t := strings.TrimSpace(o.TriggerLabel); t != "" {
			return t
		}
		loc := i18n.ResolveLocaleIn(c)
		if strings.TrimSpace(o.Title) != "" {
			return i18n.TextFor(loc, "sessionMenuTrigger", map[string]any{"title": o.Title})
		}
		return i18n.TextFor(loc, "sessionMenuTriggerFallback", nil)
	}
	init := read.Peek()
	return menu.ActionMenu(state, menu.ActionMenuOptions{
		ObjectID:         func() string { return read.Get().ObjectID },
		TriggerLabel:     trigger,
		Outcome:          func() string { return read.Get().Outcome },
		ContextOnly:      init.ContextOnly,
		Disabled:         func() bool { return read.Get().Disabled },
		MaxHeight:        init.MaxHeight,
		Actions:          func() []menu.ActionItem { return sessionMenuItemsIn(c, *read.Get()) },
		Title:            func() string { return read.Get().Title },
		Detail:           detail,
		HeaderIcon:       func() *ui.SVG { return read.Get().HeaderIcon },
		TrailingIconMode: init.TrailingIconMode,
	}, contextTarget)
}
