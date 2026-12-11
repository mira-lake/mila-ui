package notificationcenter_test

import (
	"reflect"
	"slices"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
)

type actionCenter struct {
	state     notificationcenter.State
	tester    *ui.Tester
	onRelease func()
	actions   []string
	intents   []notificationcenter.Intent
}

func newActionCenter(t *testing.T, a, b notificationcenter.Item) *actionCenter {
	t.Helper()
	f := &actionCenter{}
	f.adopt(t, a, b)
	f.tester = tester(t, func() {
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24)).Children(func() {
			notificationcenter.Center(&f.state, notificationcenter.Options{
				ReduceMotion: true, Configure: func(panel ui.Element) {
					panel.ObserveInput(func(ev ui.InputEvent) {
						if update := f.onRelease; update != nil && ev.Kind == ui.InputPointerUp {
							f.onRelease = nil
							update()
						}
					})
				},
				OnAction: func(id string) { f.actions = append(f.actions, id) },
				OnIntent: func(i notificationcenter.Intent) { f.intents = append(f.intents, i) },
			})
		})
	}, 640, 720)
	click(t, f.tester, "通知，1 条未读")
	return f
}

func (f *actionCenter) adopt(t *testing.T, items ...notificationcenter.Item) {
	t.Helper()
	if err := f.state.SetItems(items); err != nil {
		t.Fatal(err)
	}
}

type adoptionTime string

const (
	whileHeld adoptionTime = "while held"
	atRelease adoptionTime = "during release capture"
)

func (f *actionCenter) releaseWith(t *testing.T, label string, items []notificationcenter.Item, when adoptionTime) {
	t.Helper()
	b, ok := f.tester.AccessByRole(ui.RoleButton, label)
	if !ok || b.Disabled || b.Offscreen {
		t.Fatalf("unavailable button %q", label)
	}
	x, y := b.Bounds.X+b.Bounds.W/2, b.Bounds.Y+b.Bounds.H/2
	f.tester.Press(ui.Point{X: x, Y: y}, 0)
	if when == whileHeld {
		f.adopt(t, items...)
		f.tester.Frame()
	} else {
		f.onRelease = func() { f.adopt(t, items...) }
	}
	f.tester.Release(ui.Point{X: x, Y: y})
	if f.onRelease != nil {
		t.Fatal("release missed capture")
	}
	f.tester.Advance(time.Second)
}

func TestRowActionsAtActivation(t *testing.T) {
	a := notificationcenter.Item{ID: "a", Title: "Alpha", Detail: "Details", Action: "View object"}
	b := notificationcenter.Item{ID: "b", Title: "Beta", Read: true}
	read, noView, renamed := a, a, a
	read.Read = true
	noView.Action = ""
	renamed.Title = "Updated title"
	renamed.Action = "Open object"

	for _, tc := range []struct {
		name, button string
		unreadOnly   bool
		items        []notificationcenter.Item
		actions      []string
		intents      []notificationcenter.Intent
		focus        string
	}{
		{name: "removed view", button: a.Action, items: []notificationcenter.Item{b}, focus: "全部"},
		{name: "removed dismiss", button: "移除通知", items: []notificationcenter.Item{b}, focus: "全部"},
		{name: "removed mark read", button: "标为已读", items: []notificationcenter.Item{b}, focus: "全部"},
		{name: "view withdrawn", button: a.Action, items: []notificationcenter.Item{noView, b}, focus: a.Title},
		{name: "already read", button: "标为已读", items: []notificationcenter.Item{read, b}, focus: "标为未读"},
		{name: "view filtered", button: a.Action, unreadOnly: true, items: []notificationcenter.Item{read, b}, focus: "全部"},
		{name: "dismiss filtered", button: "移除通知", unreadOnly: true, items: []notificationcenter.Item{read, b}, focus: "全部"},
		{name: "view moved", button: a.Action, items: []notificationcenter.Item{b, renamed}, actions: []string{"a"}, focus: renamed.Action},
		{name: "dismiss now read", button: "移除通知", items: []notificationcenter.Item{read, b},
			intents: []notificationcenter.Intent{{IDs: []string{"a"}, Remove: true}}, focus: "移除通知"},
		{name: "mark moved", button: "标为已读", items: []notificationcenter.Item{b, renamed},
			intents: []notificationcenter.Intent{{IDs: []string{"a"}, Read: true}}, focus: "标为已读"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newActionCenter(t, a, b)
			if tc.unreadOnly {
				click(t, f.tester, "未读")
			}
			click(t, f.tester, a.Title)
			f.releaseWith(t, tc.button, tc.items, atRelease)
			if !slices.Equal(f.actions, tc.actions) || !reflect.DeepEqual(f.intents, tc.intents) {
				t.Errorf("actions %v, intents %+v, want %v, %+v", f.actions, f.intents, tc.actions, tc.intents)
			}
			if button, ok := f.tester.AccessByRole(ui.RoleButton, tc.focus); !ok || !button.Focused {
				t.Errorf("want focus on %q", tc.focus)
			}
			for _, item := range tc.items {
				if item.ID == a.ID && !(tc.unreadOnly && item.Read) {
					row, ok := f.tester.AccessByRole(ui.RoleButton, item.Title)
					if !ok || !row.Expanded || !f.tester.HasText(item.Detail) {
						t.Errorf("refresh lost expanded details for %q", item.ID)
					}
				}
			}
		})
	}
}

func TestHeldReadActionKeepsItsDirection(t *testing.T) {
	for _, startRead := range []bool{false, true} {
		a := notificationcenter.Item{ID: "a", Title: "Alpha", Read: startRead}
		b := notificationcenter.Item{ID: "b", Title: "Beta", Read: !startRead}
		before, after := "标为已读", "标为未读"
		if startRead {
			before, after = after, before
		}
		changed := a
		changed.Read = !startRead
		for _, when := range []adoptionTime{whileHeld, atRelease} {
			t.Run(before+"/"+string(when), func(t *testing.T) {
				f := newActionCenter(t, a, b)
				click(t, f.tester, a.Title)
				f.releaseWith(t, before, []notificationcenter.Item{changed, b}, when)
				if len(f.intents) != 0 {
					t.Fatalf("held %q emitted %+v after switching to %q", before, f.intents, after)
				}
				if button, ok := f.tester.AccessByRole(ui.RoleButton, after); !ok || !button.Focused {
					t.Fatalf("want focus on %q", after)
				}
				f.tester.Key(0, ui.KeyEnter)
				want := []notificationcenter.Intent{{IDs: []string{a.ID}, Read: startRead}}
				if !reflect.DeepEqual(f.intents, want) {
					t.Fatalf("Enter on %q emitted %+v, want %+v", after, f.intents, want)
				}
				click(t, f.tester, after)
				if !reflect.DeepEqual(f.intents[1:], want) {
					t.Errorf("fresh click on %q emitted %+v, want %+v", after, f.intents[1:], want)
				}
			})
		}
	}
}

func TestFilteredDisclosureKeepsItsExpansion(t *testing.T) {
	a := notificationcenter.Item{ID: "a", Title: "Alpha", Detail: "Details"}
	b := notificationcenter.Item{ID: "b", Title: "Beta", Read: true}
	read := a
	read.Read = true
	for _, when := range []adoptionTime{whileHeld, atRelease} {
		t.Run(string(when), func(t *testing.T) {
			f := newActionCenter(t, a, b)
			click(t, f.tester, "未读")
			click(t, f.tester, a.Title)
			f.releaseWith(t, a.Title, []notificationcenter.Item{read, b}, when)
			if _, ok := f.tester.AccessByRole(ui.RoleButton, a.Title); ok {
				t.Fatal("read item still visible in the unread view")
			}
			click(t, f.tester, "全部")
			if row, ok := f.tester.AccessByRole(ui.RoleButton, a.Title); !ok || !row.Expanded || !f.tester.HasText(a.Detail) {
				t.Fatal("activation after the row left the view collapsed its details")
			}
		})
	}
}

func TestBatchActionsAtActivation(t *testing.T) {
	a := notificationcenter.Item{ID: "a", Title: "Alpha"}
	b := notificationcenter.Item{ID: "b", Title: "Beta", Read: true}
	c := notificationcenter.Item{ID: "c", Title: "Gamma"}
	for _, tc := range []struct {
		name, button string
		items        []notificationcenter.Item
		want         []notificationcenter.Intent
	}{
		{"last unread removed", "全部标为已读", []notificationcenter.Item{b}, nil},
		{"last read removed", "清除已读", []notificationcenter.Item{a}, nil},
		{"current unread", "全部标为已读", []notificationcenter.Item{c, a, b}, []notificationcenter.Intent{{IDs: []string{"c", "a"}, Read: true}}},
		{"current read", "清除已读", []notificationcenter.Item{{ID: c.ID, Read: true}, a}, []notificationcenter.Intent{{IDs: []string{"c"}, Remove: true}}},
	} {
		for _, when := range []adoptionTime{whileHeld, atRelease} {
			t.Run(tc.name+"/"+string(when), func(t *testing.T) {
				f := newActionCenter(t, a, b)
				f.releaseWith(t, tc.button, tc.items, when)
				if !reflect.DeepEqual(f.intents, tc.want) || len(f.actions) != 0 {
					t.Fatalf("actions %v, intents %+v, want intents %+v", f.actions, f.intents, tc.want)
				}
				if len(tc.want) == 0 {
					if all, _ := f.tester.AccessByRole(ui.RoleButton, "全部"); !all.Focused {
						t.Error("disabled batch action lost focus fallback")
					}
					return
				}
				f.intents[0].IDs[0] = "edited"
				click(t, f.tester, tc.button)
				if !reflect.DeepEqual(f.intents[1:], tc.want) {
					t.Errorf("second activation emitted %+v after editing the first request", f.intents[1:])
				}
			})
		}
	}
}
