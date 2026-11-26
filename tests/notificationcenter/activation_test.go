package notificationcenter_test

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
)

type actionCenter struct {
	state      notificationcenter.State
	tester     *ui.Tester
	afterBuild func()
	actions    []string
	intents    []notificationcenter.Intent
}

func newActionCenter(t *testing.T, a, b notificationcenter.Item) *actionCenter {
	t.Helper()
	f := &actionCenter{}
	f.adopt(t, a, b)
	f.tester = ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			notificationcenter.Center(c, &f.state, notificationcenter.Options{
				ReduceMotion: true,
				OnAction:     func(id string) { f.actions = append(f.actions, id) },
				OnIntent:     func(i notificationcenter.Intent) { f.intents = append(f.intents, i) },
			})
		})
		if update := f.afterBuild; update != nil {
			f.afterBuild = nil
			update()
		}
	}, 640, 720)
	click(t, f.tester, "Notifications, 1 Unread")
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
	whileHeld   adoptionTime = "while held"
	afterCenter adoptionTime = "after release frame builds center"
)

func (f *actionCenter) releaseWith(t *testing.T, label string, items []notificationcenter.Item, when adoptionTime) {
	t.Helper()
	b, ok := f.tester.AccessByRole(ui.RoleButton, label)
	if !ok || b.Disabled || b.Offscreen {
		t.Fatalf("unavailable button %q", label)
	}
	x, y := b.Bounds.X+b.Bounds.W/2, b.Bounds.Y+b.Bounds.H/2
	f.tester.Press(x, y)
	if when == whileHeld {
		f.adopt(t, items...)
		f.tester.Frame()
	} else {
		f.afterBuild = func() { f.adopt(t, items...) }
	}
	f.tester.Release(x, y)
	if f.afterBuild != nil {
		t.Fatal("release did not build the center")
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
		{name: "removed view", button: a.Action, items: []notificationcenter.Item{b}, focus: "All"},
		{name: "removed dismiss", button: "Dismiss notification", items: []notificationcenter.Item{b}, focus: "All"},
		{name: "removed mark read", button: "Mark read", items: []notificationcenter.Item{b}, focus: "All"},
		{name: "view withdrawn", button: a.Action, items: []notificationcenter.Item{noView, b}, focus: a.Title},
		{name: "already read", button: "Mark read", items: []notificationcenter.Item{read, b}, focus: "Mark unread"},
		{name: "view filtered", button: a.Action, unreadOnly: true, items: []notificationcenter.Item{read, b}, focus: "All"},
		{name: "dismiss filtered", button: "Dismiss notification", unreadOnly: true, items: []notificationcenter.Item{read, b}, focus: "All"},
		{name: "view moved", button: a.Action, items: []notificationcenter.Item{b, renamed}, actions: []string{"a"}, focus: renamed.Action},
		{name: "dismiss now read", button: "Dismiss notification", items: []notificationcenter.Item{read, b},
			intents: []notificationcenter.Intent{{IDs: []string{"a"}, Remove: true}}, focus: "Dismiss notification"},
		{name: "mark moved", button: "Mark read", items: []notificationcenter.Item{b, renamed},
			intents: []notificationcenter.Intent{{IDs: []string{"a"}, Read: true}}, focus: "Mark read"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newActionCenter(t, a, b)
			if tc.unreadOnly {
				click(t, f.tester, "Unread")
			}
			click(t, f.tester, a.Title)
			f.releaseWith(t, tc.button, tc.items, afterCenter)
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
		before, after := "Mark read", "Mark unread"
		if startRead {
			before, after = after, before
		}
		changed := a
		changed.Read = !startRead
		for _, when := range []adoptionTime{whileHeld, afterCenter} {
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
	for _, when := range []adoptionTime{whileHeld, afterCenter} {
		t.Run(string(when), func(t *testing.T) {
			f := newActionCenter(t, a, b)
			click(t, f.tester, "Unread")
			click(t, f.tester, a.Title)
			f.releaseWith(t, a.Title, []notificationcenter.Item{read, b}, when)
			if _, ok := f.tester.AccessByRole(ui.RoleButton, a.Title); ok {
				t.Fatal("read item still visible in the unread view")
			}
			click(t, f.tester, "All")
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
		{"last unread removed", "Mark all read", []notificationcenter.Item{b}, nil},
		{"last read removed", "Clear read", []notificationcenter.Item{a}, nil},
		{"current unread", "Mark all read", []notificationcenter.Item{c, a, b}, []notificationcenter.Intent{{IDs: []string{"c", "a"}, Read: true}}},
		{"current read", "Clear read", []notificationcenter.Item{{ID: c.ID, Read: true}, a}, []notificationcenter.Intent{{IDs: []string{"c"}, Remove: true}}},
	} {
		for _, when := range []adoptionTime{whileHeld, afterCenter} {
			t.Run(tc.name+"/"+string(when), func(t *testing.T) {
				f := newActionCenter(t, a, b)
				f.releaseWith(t, tc.button, tc.items, when)
				if !reflect.DeepEqual(f.intents, tc.want) || len(f.actions) != 0 {
					t.Fatalf("actions %v, intents %+v, want intents %+v", f.actions, f.intents, tc.want)
				}
				if len(tc.want) == 0 {
					if all, _ := f.tester.AccessByRole(ui.RoleButton, "All"); !all.Focused {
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
