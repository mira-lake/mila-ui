package sidebar_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestSessionMenuItemsCanonicalStructureAndCallbacks(t *testing.T) {
	type call struct {
		id     string
		action sidebar.SessionMenuActionID
	}
	var got []call
	var items []menu.ActionItem

	h := testkit.New(t, func() {
		ui.Effect(func() {
			_ = ui.Current().Locale()
			items = sidebar.SessionMenuItems(sidebar.SessionMenuOptions{
				ObjectID: "sess-42",
				Tone:     func() session.Tone { return session.Running },
				Unread:   prop.True,
				OnAction: func(objectID string, action sidebar.SessionMenuActionID) {
					got = append(got, call{id: objectID, action: action})
				},
			})
		})
	}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	if len(items) != 6 {
		t.Fatalf("len(SessionMenuItems) = %d, want 6", len(items))
	}

	wantOrder := []struct {
		id       sidebar.SessionMenuActionID
		section  int
		command  string
		danger   bool
		disabled bool
		hold     time.Duration
	}{
		{sidebar.SessionActionOpen, 0, "", false, false, 0},
		{sidebar.SessionActionFork, 0, "/fork", false, false, 0},
		{sidebar.SessionActionHibernate, 1, "", false, false, 0},
		{sidebar.SessionActionMarkRead, 1, "", false, false, 0},
		{sidebar.SessionActionArchive, 2, "/archive", false, false, 0},
		{sidebar.SessionActionDelete, 2, "/delete", true, false, sidebar.DefaultSessionDeleteHoldDuration},
	}

	for i, w := range wantOrder {
		it := items[i]
		if it.ID != string(w.id) {
			t.Errorf("item[%d].ID = %q, want %q", i, it.ID, w.id)
		}
		if it.Section != w.section {
			t.Errorf("item[%d] (%s).Section = %d, want %d", i, it.ID, it.Section, w.section)
		}
		if it.Command != w.command {
			t.Errorf("item[%d] (%s).Command = %q, want %q", i, it.ID, it.Command, w.command)
		}
		if it.Danger != w.danger {
			t.Errorf("item[%d] (%s).Danger = %v, want %v", i, it.ID, it.Danger, w.danger)
		}
		if it.Disabled != w.disabled {
			t.Errorf("item[%d] (%s).Disabled = %v, want %v", i, it.ID, it.Disabled, w.disabled)
		}
		if it.HoldDuration != w.hold {
			t.Errorf("item[%d] (%s).HoldDuration = %v, want %v", i, it.ID, it.HoldDuration, w.hold)
		}
		if it.Label == "" || it.Icon == nil {
			t.Errorf("item[%d] (%s) missing label (%q) or icon (%v)", i, it.ID, it.Label, it.Icon)
		}
		if it.OnInvoke == nil {
			t.Fatalf("item[%d] (%s) OnInvoke is nil", i, it.ID)
		}
		it.OnInvoke("sess-42")
	}

	if len(got) != len(wantOrder) {
		t.Fatalf("OnAction calls = %d, want %d", len(got), len(wantOrder))
	}
	for i, w := range wantOrder {
		if got[i].id != "sess-42" || got[i].action != w.id {
			t.Errorf("call[%d] = %+v, want {id:sess-42 action:%s}", i, got[i], w.id)
		}
	}
}

func TestSessionMenuItemsReflectsSessionStatesAndExtensions(t *testing.T) {
	itemByID := func(items []menu.ActionItem, id sidebar.SessionMenuActionID) menu.ActionItem {
		t.Helper()
		for _, it := range items {
			if it.ID == string(id) {
				return it
			}
		}
		t.Fatalf("missing action item %q in %+v", id, items)
		return menu.ActionItem{}
	}

	var activeRead, unreadTone, hibernated, custom []menu.ActionItem
	h := testkit.New(t, func() {
		ui.Effect(func() {
			_ = ui.Current().Locale()
			activeRead = sidebar.SessionMenuItems(sidebar.SessionMenuOptions{
				Tone: func() session.Tone { return session.Idle },
			})
			unreadTone = sidebar.SessionMenuItems(sidebar.SessionMenuOptions{
				Tone: func() session.Tone { return session.Unread },
			})
			hibernated = sidebar.SessionMenuItems(sidebar.SessionMenuOptions{
				Tone: func() session.Tone { return session.Hibernated },
			})
			custom = sidebar.SessionMenuItems(sidebar.SessionMenuOptions{
				Tone:         func() session.Tone { return session.Waiting },
				HoldDuration: 1200 * time.Millisecond,
				OnAction:     func(string, sidebar.SessionMenuActionID) {},
				DisabledReason: func(id sidebar.SessionMenuActionID) string {
					if id == sidebar.SessionActionArchive {
						return "An active session cannot be archived."
					}
					return ""
				},
				ExtraActions: func() []menu.ActionItem {
					return []menu.ActionItem{
						{ID: "pin", Label: "Pin session", Section: 0, Icon: icons.Pin()},
					}
				},
			})
		})
	}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	// Idle read session: MarkRead is disabled; OnInvoke is nil when OnAction is nil.
	idleMarkRead := itemByID(activeRead, sidebar.SessionActionMarkRead)
	if !idleMarkRead.Disabled {
		t.Error("expected MarkRead to be disabled for an idle read session")
	}
	if idleMarkRead.OnInvoke != nil {
		t.Error("expected OnInvoke to be nil when OnAction is nil")
	}

	// Unread tone enables MarkRead even when Unread bool prop is zero.
	if itemByID(unreadTone, sidebar.SessionActionMarkRead).Disabled {
		t.Error("expected MarkRead to be enabled when Tone is session.Unread")
	}

	// Hibernated session switches Hibernate label and icon to Resume.
	activeHib := itemByID(activeRead, sidebar.SessionActionHibernate)
	hibResume := itemByID(hibernated, sidebar.SessionActionHibernate)
	if activeHib.Label == hibResume.Label {
		t.Errorf("hibernated session kept active hibernate label %q", hibResume.Label)
	}
	if activeHib.Icon == hibResume.Icon {
		t.Error("hibernated session did not switch hibernate icon to resume icon")
	}

	archive := itemByID(custom, sidebar.SessionActionArchive)
	if !archive.Disabled || archive.OnInvoke != nil || archive.Reason != "An active session cannot be archived." {
		t.Error("archive was not disabled with its reason")
	}
	if open := itemByID(custom, sidebar.SessionActionOpen); open.Disabled || open.OnInvoke == nil {
		t.Error("unrelated action disabled")
	}

	// Custom HoldDuration overrides delete hold and ExtraActions appends cleanly.
	del := itemByID(custom, sidebar.SessionActionDelete)
	if del.HoldDuration != 1200*time.Millisecond {
		t.Errorf("custom delete HoldDuration = %v, want 1.2s", del.HoldDuration)
	}
	if len(custom) != 7 || custom[6].ID != "pin" || custom[6].Label != "Pin session" {
		t.Errorf("ExtraActions not appended cleanly: len=%d last=%+v", len(custom), custom[len(custom)-1])
	}
}

func TestSessionCommandMenu(t *testing.T) {
	var items []menu.ActionItem
	var target string
	var action sidebar.SessionMenuActionID
	h := testkit.New(t, func() {
		ui.Effect(func() {
			items = sidebar.SessionMenuItems(sidebar.SessionMenuOptions{
				CommandMode: true, HeaderIcon: icons.Terminal, QueueCommand: prop.Str("codex queue"),
				OnAction: func(id string, a sidebar.SessionMenuActionID) { target, action = id, a },
			})
		})
	}, testkit.WithSize(320, 120))
	h.SetLocale("en")
	h.Frame()
	want := []string{"/tag", "/pin", "/rename", "/move", "/cd", "--add-dir", "/fork", "--config", "codex queue", "/export", "/resume", "/quit", "/archive", "/delete", "/info"}
	if len(items) != len(want) {
		t.Fatalf("got %d commands, want %d", len(items), len(want))
	}
	for i, item := range items {
		section := []int{0, 0, 0, 0, 1, 1, 1, 1, 1, 1, 2, 2, 2, 2, 3}[i]
		source := icons.Terminal()
		if i == 0 || i == 1 || i == 3 || i == 14 {
			source = icons.AppWindow()
		}
		if item.Command != want[i] || item.Section != section || item.TrailingIcon != source || item.Icon == nil || item.Label == "" || item.Disabled || item.OnInvoke == nil {
			t.Fatalf("unexpected command %d: %+v", i, item)
		}
		target, action = "", ""
		item.OnInvoke("original")
		if target != "original" || string(action) != item.ID {
			t.Fatalf("%s invoked %s on %q", item.ID, action, target)
		}
	}
	if hint := items[2].Shortcut; hint == nil || hint.Key != ui.KeyF2 || hint.Modifiers != 0 {
		t.Fatal("missing F2 rename")
	}
	if hint := items[9].Shortcut; hint == nil || hint.Key != ui.KeyE || hint.Modifiers != ui.Alt {
		t.Fatal("missing Alt+E export")
	}
	if del := items[13]; !del.Danger || del.HoldDuration != sidebar.DefaultSessionDeleteHoldDuration {
		t.Fatal("missing hold confirmation")
	}
}

func TestSessionCommandsReadSourcesOnlyWhileContextOpen(t *testing.T) {
	var state menu.ActionMenuState
	reads := 0
	queue := ui.NewSignal("first queue")
	h := testkit.New(t, func() {
		row := ui.Row().Style(s.Width(240), s.Height(34)).OnClick(func() {}).Label("Session row")
		row.Children(func() { ui.Text("Session row") })
		sidebar.SessionActionMenu(&state, sidebar.SessionMenuOptions{
			ObjectID: "s", Title: prop.Str("Session title"),
			CommandMode: true, ContextOnly: true,
			QueueCommand: func() string {
				reads++
				return queue.Get()
			},
			OnAction: func(string, sidebar.SessionMenuActionID) {},
		}, row)
	}, testkit.WithSize(640, 800), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	if reads != 0 {
		t.Fatalf("closed menu read its command source %d times", reads)
	}
	h.RightClickAt(h.MustFind("Session row").Center())
	h.Frame()
	if !state.IsContextOpen() || !h.HasText("first queue") || !h.HasText("Session title") || h.HasText("Unknown") {
		t.Fatalf("unexpected command menu without a tone: %v", h.Texts())
	}
	queue.Set("second queue")
	h.Frame()
	if !h.HasText("second queue") {
		t.Fatal("open menu did not track the command source")
	}
	state.Dismiss()
	h.Frame()
	closedReads := reads
	queue.Set("third queue")
	h.Frame()
	if reads != closedReads {
		t.Fatalf("dismissed menu kept reading commands: %d -> %d", closedReads, reads)
	}
}
