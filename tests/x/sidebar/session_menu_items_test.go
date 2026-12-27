package sidebar_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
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
		{sidebar.SessionActionArchive, 2, "/archive", false, false, sidebar.DefaultSessionDeleteHoldDuration},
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

	if got := items[4].Label; got != "Hold to archive" {
		t.Errorf("archive label = %q, want %q", got, "Hold to archive")
	}
	if got := items[5].Label; got != "Hold to delete" {
		t.Errorf("delete label = %q, want %q", got, "Hold to delete")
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
	if archive.Danger || archive.HoldDuration != sidebar.DefaultSessionDeleteHoldDuration {
		t.Errorf("archive danger/hold = (%v, %v), want (false, %v)", archive.Danger, archive.HoldDuration, sidebar.DefaultSessionDeleteHoldDuration)
	}
	if open := itemByID(custom, sidebar.SessionActionOpen); open.Disabled || open.OnInvoke == nil {
		t.Error("unrelated action disabled")
	}

	// Custom HoldDuration overrides delete hold and ExtraActions appends cleanly.
	del := itemByID(custom, sidebar.SessionActionDelete)
	if !del.Danger || del.HoldDuration != 1200*time.Millisecond {
		t.Errorf("custom delete danger/HoldDuration = (%v, %v), want (true, 1.2s)", del.Danger, del.HoldDuration)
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
	if arch := items[12]; arch.Danger || arch.HoldDuration != sidebar.DefaultSessionDeleteHoldDuration || arch.Label != "Hold to archive" {
		t.Fatalf("unexpected archive hold config: %+v", arch)
	}
	if del := items[13]; !del.Danger || del.HoldDuration != sidebar.DefaultSessionDeleteHoldDuration || del.Label != "Hold to delete" {
		t.Fatalf("missing delete hold confirmation: %+v", del)
	}

	// Custom HoldDuration in CommandMode still applies only to Delete.
	var customItems []menu.ActionItem
	hCustom := testkit.New(t, func() {
		ui.Effect(func() {
			customItems = sidebar.SessionMenuItems(sidebar.SessionMenuOptions{
				CommandMode:  true,
				HoldDuration: 1200 * time.Millisecond,
			})
		})
	}, testkit.WithSize(320, 120))
	hCustom.SetLocale("zh-Hans")
	hCustom.Frame()
	if arch := customItems[12]; arch.Danger || arch.HoldDuration != sidebar.DefaultSessionDeleteHoldDuration || arch.Label != "长按归档" {
		t.Fatalf("custom CommandMode archive changed: %+v", arch)
	}
	if del := customItems[13]; !del.Danger || del.HoldDuration != 1200*time.Millisecond || del.Label != "长按删除" {
		t.Fatalf("custom CommandMode delete regressed: %+v", del)
	}
}

func TestSessionCommandsReadSourcesOnlyWhileContextOpen(t *testing.T) {
	for _, contextOnly := range []bool{false, true} {
		name := "button"
		if contextOnly {
			name = "context"
		}
		t.Run(name, func(t *testing.T) {
			var state menu.ActionMenuState
			var invoked sidebar.SessionMenuActionID
			reads := 0
			queue := ui.NewSignal("initial queue")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(350, 0, 0, 0)).Children(func() {
					row := ui.Row().Style(s.Width(240), s.Height(34)).OnClick(func() {}).Label("Session row")
					row.Children(func() {
						ui.Text("Session row").Style(s.Grow(1))
						sidebar.SessionActionMenu(&state, sidebar.SessionMenuOptions{
							ObjectID: "s", Title: prop.Str("Session title"),
							CommandMode: true, ContextOnly: contextOnly, TriggerLabel: prop.Str("Commands"),
							QueueCommand: func() string {
								reads++
								return queue.Get()
							},
							OnAction: func(_ string, id sidebar.SessionMenuActionID) { invoked = id },
						}, row)
					})
				})
			}, testkit.WithSize(800, 760), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			queue.Set("first queue")
			h.Frame()
			if reads != 0 {
				t.Fatalf("closed menu read its command source %d times", reads)
			}
			if contextOnly {
				h.RightClickAt(h.MustFind("Session row").Center())
			} else {
				button := h.MustClickAccess("Commands").Bounds
				h.Frame()
				// The complete list fits only beside the trigger.
				if !state.IsOpen() || !h.HasText("first queue") || h.MustFind("Session title").Center().X <= button.X+button.W {
					t.Fatalf("first button opening did not place the full list beside the trigger: %v", h.Texts())
				}
				queue.Set("switched queue")
				h.RightClickAt(h.MustFind("Session row").Center())
			}
			h.Frame()
			if state.IsOpen() || !state.IsContextOpen() || !h.HasText(queue.Peek()) || !h.HasText("Session title") || h.HasText("Unknown") {
				t.Fatalf("unexpected command menu without a tone: %v", h.Texts())
			}
			before := reads
			queue.Set("second queue")
			h.Frame()
			if got := reads - before; got != 1 {
				t.Errorf("open menu read the command source %d times on update, want 1", got)
			}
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
			if contextOnly {
				h.RightClickAt(h.MustFind("Session row").Center())
			} else {
				h.MustClickAccess("Commands")
			}
			h.Frame()
			if !h.HasText("third queue") {
				t.Fatal("reopened menu did not refresh the command source")
			}
			h.MustClick("Native queue")
			h.Frame()
			if invoked != sidebar.SessionActionQueue || state.IsOpen() || state.IsContextOpen() {
				t.Fatalf("queue click invoked %q, button=%v context=%v", invoked, state.IsOpen(), state.IsContextOpen())
			}
			closedReads = reads
			queue.Set("fourth queue")
			h.Frame()
			if reads != closedReads {
				t.Fatalf("menu kept reading commands after dispatch: %d -> %d", closedReads, reads)
			}
		})
	}
}

func TestSessionActionMenuArchiveHoldInteractions(t *testing.T) {
	const frameStep = 16 * time.Millisecond
	type actionCall struct {
		id     string
		action sidebar.SessionMenuActionID
	}

	for _, commandMode := range []bool{false, true} {
		for _, locale := range []string{"en", "zh-Hans"} {
			archiveLabel, deleteLabel := "Hold to archive", "Hold to delete"
			if locale == "zh-Hans" {
				archiveLabel, deleteLabel = "长按归档", "长按删除"
			}
			name := "status/" + locale
			if commandMode {
				name = "command/" + locale
			}
			t.Run(name, func(t *testing.T) {
				var targetState, activeState menu.ActionMenuState
				objectID := ui.NewSignal("sess-target")
				disabled := ui.NewSignal(false)
				archiveDisabled := ui.NewSignal(false)
				customHold := ui.NewSignal(time.Duration(0))
				selected := "sess-active"
				var calls []actionCall

				h := testkit.New(t, func() {
					// Leave enough time between progress repaints to observe the hold deadline.
					motion.Adopt(motion.Policy{MaxFPS: 10})
					ui.Column().Style(s.Width(280), s.Gap(4)).Children(func() {
						activeRow := ui.Row().Style(s.Width(s.Fill), s.Height(34)).OnClick(func() { selected = "sess-active" }).Label("Active row")
						activeRow.Children(func() { ui.Text("Active row") })
						sidebar.SessionActionMenu(&activeState, sidebar.SessionMenuOptions{
							ObjectID:    "sess-active",
							Title:       prop.Str("Active row"),
							CommandMode: commandMode,
							ContextOnly: true,
							OnAction: func(id string, act sidebar.SessionMenuActionID) {
								calls = append(calls, actionCall{id, act})
							},
						}, activeRow)

						targetRow := ui.Row().Style(s.Width(s.Fill), s.Height(34)).OnClick(func() { selected = "sess-target" }).Label("Target row")
						targetRow.Children(func() { ui.Text("Target row") })
						type targetSpec struct {
							id   string
							hold time.Duration
						}
						ui.DynamicOn(func() targetSpec {
							return targetSpec{id: objectID.Get(), hold: customHold.Get()}
						}, func(ts targetSpec) {
							sidebar.SessionActionMenu(&targetState, sidebar.SessionMenuOptions{
								ObjectID:     ts.id,
								Title:        prop.Str("Target row"),
								CommandMode:  commandMode,
								ContextOnly:  true,
								HoldDuration: ts.hold,
								DisabledReason: func(act sidebar.SessionMenuActionID) string {
									if act == sidebar.SessionActionArchive && archiveDisabled.Get() {
										return "busy"
									}
									return ""
								},
								OnAction: func(origID string, act sidebar.SessionMenuActionID) {
									calls = append(calls, actionCall{origID, act})
								},
							}, targetRow).Disabled(disabled.Get)
						})
					})
				}, testkit.WithSize(640, 1000), testkit.WithReduceMotion(true))
				h.SetLocale(locale)
				h.Frame()

				openTarget := func() {
					t.Helper()
					h.RightClickAt(h.MustFind("Target row").Center())
					h.Frame()
					if !targetState.IsContextOpen() {
						t.Fatal("target context menu did not open")
					}
					if selected != "sess-active" {
						t.Fatalf("opening context menu changed selection to %q", selected)
					}
				}
				findItem := func(label string) (ui.Rect, bool) {
					t.Helper()
					item, ok := h.AccessByRole(ui.RoleMenuItem, label)
					if !ok {
						t.Fatalf("missing menu item %q in %v", label, h.Texts())
					}
					return item.Bounds, item.Disabled
				}

				// 1. Short click does not execute and leaves menu open.
				openTarget()
				archBounds, _ := findItem(archiveLabel)
				p := archBounds.Center()
				h.ClickAt(p)
				if len(calls) != 0 || !targetState.IsContextOpen() {
					t.Fatalf("short click executed or closed menu: calls=%v open=%v", calls, targetState.IsContextOpen())
				}

				// 2. Early release at 599ms cancels and does not accumulate onto next press.
				h.Press(p, 0)
				h.Advance(599*time.Millisecond - 2*frameStep)
				if len(calls) != 0 {
					t.Fatalf("archive fired early at 599ms: %v", calls)
				}
				h.Release(p)
				if len(calls) != 0 || !targetState.IsContextOpen() {
					t.Fatalf("early release executed or closed menu: calls=%v open=%v", calls, targetState.IsContextOpen())
				}
				h.Press(p, 0)
				h.Advance(300 * time.Millisecond)
				h.Release(p)
				if len(calls) != 0 || !targetState.IsContextOpen() {
					t.Fatalf("partial hold accumulated across presses: calls=%v open=%v", calls, targetState.IsContextOpen())
				}

				// 3. Moving pointer out cancels hold without invoking.
				h.Press(p, 0)
				h.Advance(300 * time.Millisecond)
				h.MoveTo(ui.Point{X: 2, Y: 2})
				h.Advance(600 * time.Millisecond)
				h.Release(ui.Point{X: 2, Y: 2})
				if len(calls) != 0 || !targetState.IsContextOpen() {
					t.Fatalf("pointer leave did not cancel hold: calls=%v open=%v", calls, targetState.IsContextOpen())
				}

				// 4. Full 600ms pointer hold archives original target once and closes menu.
				h.Press(p, 0)
				h.Advance(600*time.Millisecond - 2*frameStep)
				if len(calls) != 1 || calls[0] != (actionCall{"sess-target", sidebar.SessionActionArchive}) || targetState.IsContextOpen() || selected != "sess-active" {
					t.Fatalf("completed pointer hold wrong: calls=%v open=%v selected=%q", calls, targetState.IsContextOpen(), selected)
				}
				h.Release(p)
				h.Advance(time.Second)
				if len(calls) != 1 || targetState.IsContextOpen() || h.Timers() != 0 {
					t.Fatalf("post-hold release repeated or leaked timer: calls=%v timers=%d", calls, h.Timers())
				}

				// 5. Keyboard hold (Space & Enter): short press/early release cancel, 600ms confirms once.
				for _, key := range []ui.Key{ui.KeySpace, ui.KeyEnter} {
					calls = nil
					openTarget()
					h.Key(0, ui.KeyEnd)
					h.Key(0, ui.KeyUp) // Delete (CommandMode: Details->Delete->Archive; Status: Delete->Archive)
					if commandMode {
						h.Key(0, ui.KeyUp)
					}
					// Short tap keeps open.
					h.Key(0, key)
					if len(calls) != 0 || !targetState.IsContextOpen() {
						t.Fatalf("short key %v executed or closed: calls=%v open=%v", key, calls, targetState.IsContextOpen())
					}
					// Release at 599ms cancels.
					h.KeyPress(0, key)
					h.Advance(599*time.Millisecond - 2*frameStep)
					h.KeyRelease(0, key)
					if len(calls) != 0 || !targetState.IsContextOpen() {
						t.Fatalf("early key %v release executed or closed: calls=%v open=%v", key, calls, targetState.IsContextOpen())
					}
					// Full 600ms confirms once and closes.
					h.KeyPress(0, key)
					h.Advance(600*time.Millisecond - 2*frameStep)
					if len(calls) != 1 || calls[0] != (actionCall{"sess-target", sidebar.SessionActionArchive}) || targetState.IsContextOpen() {
						t.Fatalf("full key %v hold failed: calls=%v open=%v", key, calls, targetState.IsContextOpen())
					}
					h.KeyRelease(0, key)
					h.Advance(time.Second)
					if len(calls) != 1 || h.Timers() != 0 {
						t.Fatalf("key %v release repeated or leaked timer: calls=%v timers=%d", key, calls, h.Timers())
					}
				}

				// 6. Mid-hold dismiss, blur, disable, and object replacement never late-fire.
				for _, cancelCase := range []string{"dismiss", "blur", "disable-menu", "disable-item", "replace-object"} {
					calls = nil
					openTarget()
					apBounds, _ := findItem(archiveLabel)
					ap := apBounds.Center()
					idleTimers := h.Timers()
					h.Press(ap, 0)
					h.Advance(550*time.Millisecond - 2*frameStep)
					if delay, ok := h.NextTimer(); !ok || delay != 50*time.Millisecond {
						t.Fatalf("before %s: archive hold timer due in %v, armed=%v", cancelCase, delay, ok)
					}
					switch cancelCase {
					case "dismiss":
						targetState.Dismiss()
					case "blur":
						h.SetWindowActive(false)
					case "disable-menu":
						disabled.Set(true)
					case "disable-item":
						archiveDisabled.Set(true)
					case "replace-object":
						objectID.Set("sess-replaced")
					}
					if cancelCase != "blur" { // SetWindowActive already runs one frame.
						h.Frame()
					}
					// The renderer may still owe one paint. The earlier action deadline must be gone.
					if delay, ok := h.NextTimer(); ok && delay <= 50*time.Millisecond-frameStep {
						t.Fatalf("mid-hold %s retained the archive timer: due in %v", cancelCase, delay)
					}
					h.Advance(100 * time.Millisecond)
					if got := h.Timers(); got != idleTimers {
						t.Fatalf("mid-hold %s left %d timers, want %d", cancelCase, got, idleTimers)
					}
					h.Advance(800 * time.Millisecond)
					h.Release(ap)
					if len(calls) != 0 {
						t.Fatalf("mid-hold %s late-fired: %v", cancelCase, calls)
					}
					// Restore clean state.
					targetState.Dismiss()
					h.SetWindowActive(true)
					disabled.Set(false)
					archiveDisabled.Set(false)
					objectID.Set("sess-target")
					h.Frame()
				}

				// 7. Disabled archive from start never fires.
				calls = nil
				archiveDisabled.Set(true)
				h.Frame()
				openTarget()
				disabledBounds, isDisabled := findItem(archiveLabel)
				if !isDisabled {
					t.Fatal("archive item did not report disabled state")
				}
				h.Press(disabledBounds.Center(), 0)
				h.Advance(800 * time.Millisecond)
				h.Release(disabledBounds.Center())
				if len(calls) != 0 {
					t.Fatalf("disabled archive invoked OnAction: %v", calls)
				}
				targetState.Dismiss()
				archiveDisabled.Set(false)
				h.Frame()

				// 8. Custom HoldDuration overrides Delete only; Archive stays at 600ms.
				calls = nil
				customHold.Set(1200 * time.Millisecond)
				h.Frame()
				openTarget()
				dpBounds, _ := findItem(deleteLabel)
				dp := dpBounds.Center()
				h.Press(dp, 0)
				h.Advance(1199*time.Millisecond - 2*frameStep)
				h.Release(dp)
				if len(calls) != 0 || !targetState.IsContextOpen() {
					t.Fatalf("custom delete at 1199ms: calls=%v open=%v", calls, targetState.IsContextOpen())
				}
				h.Press(dp, 0)
				h.Advance(1200*time.Millisecond - 2*frameStep)
				if len(calls) != 1 || calls[0] != (actionCall{"sess-target", sidebar.SessionActionDelete}) || targetState.IsContextOpen() {
					t.Fatalf("custom 1200ms delete failed at threshold: calls=%v open=%v", calls, targetState.IsContextOpen())
				}
				h.Release(dp)

				calls = nil
				openTarget()
				apBounds, _ := findItem(archiveLabel)
				ap := apBounds.Center()
				h.Press(ap, 0)
				h.Advance(600*time.Millisecond - 2*frameStep)
				if len(calls) != 1 || calls[0] != (actionCall{"sess-target", sidebar.SessionActionArchive}) || targetState.IsContextOpen() {
					t.Fatalf("archive did not keep 600ms under custom delete HoldDuration: calls=%v open=%v", calls, targetState.IsContextOpen())
				}
				h.Release(ap)
			})
		}
	}
}

func BenchmarkSessionMenuCommandUpdate(b *testing.B) {
	var state menu.ActionMenuState
	queue := ui.NewSignal("/queue")
	reads := 0
	h := testkit.New(b, func() {
		sidebar.SessionActionMenu(&state, sidebar.SessionMenuOptions{
			ObjectID: "s", TriggerLabel: prop.Str("Commands"), CommandMode: true,
			QueueCommand: func() string {
				reads++
				return queue.Get()
			},
			OnAction: func(string, sidebar.SessionMenuActionID) {},
		}, ui.Element{})
	}, testkit.WithSize(800, 760), testkit.WithReduceMotion(true))
	h.MustClickAccess("Commands")
	h.Frame()
	reads = 0
	b.ReportAllocs()
	for b.Loop() {
		if queue.Peek() == "/queue" {
			queue.Set("/tasks")
		} else {
			queue.Set("/queue")
		}
		h.Frame()
	}
	b.ReportMetric(float64(reads)/float64(b.N), "reads/op")
}
