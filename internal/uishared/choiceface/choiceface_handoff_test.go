package choiceface

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNearestEnabledOrder(t *testing.T) {
	avail := func(set ...string) func(string) bool {
		return func(id string) bool { return slices.Contains(set, id) }
	}
	cases := []struct {
		name         string
		oldOrder     []string
		curOrder     []string
		oldIndex     int
		oldID        string
		preferSameID bool
		available    func(string) bool
		want         []string
	}{
		{
			name:      "remove-middle-right-before-left",
			oldOrder:  []string{"a", "b", "c"},
			curOrder:  []string{"a", "c"},
			oldIndex:  1,
			oldID:     "b",
			available: avail("a", "c"),
			want:      []string{"c", "a"},
		},
		{
			name:      "remove-middle-skips-disabled-right",
			oldOrder:  []string{"a", "b", "c", "d"},
			curOrder:  []string{"a", "c", "d"},
			oldIndex:  1,
			oldID:     "b",
			available: avail("a", "d"),
			want:      []string{"a", "d"},
		},
		{
			name:      "replace-all-uses-clamped-index",
			oldOrder:  []string{"a", "b", "c"},
			curOrder:  []string{"x", "y"},
			oldIndex:  2,
			oldID:     "c",
			available: avail("x", "y"),
			want:      []string{"y", "x"},
		},
		{
			name:         "prefer-same-id-when-available",
			oldOrder:     []string{"a", "b", "c"},
			curOrder:     []string{"a", "b", "c"},
			oldIndex:     1,
			oldID:        "b",
			preferSameID: true,
			available:    avail("a", "b", "c"),
			want:         []string{"b", "c", "a"},
		},
		{
			name:         "prefer-same-id-falls-back-when-unavailable",
			oldOrder:     []string{"a", "b", "c"},
			curOrder:     []string{"a", "b", "c"},
			oldIndex:     1,
			oldID:        "b",
			preferSameID: true,
			available:    avail("a", "c"),
			want:         []string{"c", "a"},
		},
		{
			name:      "all-disabled-empty",
			oldOrder:  []string{"a", "b"},
			curOrder:  []string{"a", "b"},
			oldIndex:  0,
			oldID:     "a",
			available: avail(),
			want:      []string{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := NearestEnabledOrder(tc.oldOrder, tc.curOrder, tc.oldIndex, tc.oldID, tc.preferSameID, tc.available)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("NearestEnabledOrder = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestHandoffDisabledRadioPreventsScroll(t *testing.T) {
	ui.TakeTurn(t)
	scroll := ui.NewScrollState()
	sel := ui.NewSignal("a")
	radios := make(map[string]ui.Element)

	tt := ui.NewTester(func() {
		ui.ScrollView().TrackScroll(scroll).Style(s.Width(280), s.Height(120)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(220))
				for _, id := range []string{"a", "b", "c"} {
					el := ui.RadioBase(sel, id).Label(id).Style(s.Height(32))
					radios[id] = el
				}
			})
		})
	}, 320, 160)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	radios["b"].Focus()
	tt.Frame()
	scroll.ScrollTo(0, 0)
	tt.Frame()
	if scroll.Y() != 0 {
		t.Fatalf("setup scroll Y = %.1f, want 0", scroll.Y())
	}

	HandoffDisabledRadio([]string{"a", "b", "c"}, radios, func(id string) bool { return id == "b" })
	tt.Frame()

	if !radios["c"].Focused() {
		t.Fatal("expected HandoffDisabledRadio to focus c")
	}
	if scroll.Y() != 0 {
		t.Fatalf("HandoffDisabledRadio scrolled outer ScrollView to Y=%.1f, want 0", scroll.Y())
	}
}

func TestCardGroupMapCleanupOnIDRotation(t *testing.T) {
	ui.TakeTurn(t)
	a := ui.NewSignal(false)
	opts := ui.NewSignalFunc([]CardOption{
		{ID: "a", Label: "Alpha", Checked: a},
	}, nil)
	g := &CardGroup{List: true}

	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		group := ui.Column()
		MountCards(group, g, readers.ListOf[CardOption](opts),
			func(o CardOption) CardOption { return o },
			func(item *Card) {
				card := item.Input(func(ui.Reader[bool]) ui.Element {
					return ui.ButtonBase()
				})
				item.Configure(card, func() float32 { return 0 })
			})
	}, 260, 180)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	for i := range 100 {
		sig := ui.NewSignal(false)
		opts.Set([]CardOption{
			{ID: "a", Label: "Alpha", Checked: a},
			{ID: fmt.Sprintf("m-%d", i), Label: "Dynamic", Checked: sig},
		})
		tt.Frame()
	}
	// Replace same-ID card signal and confirm new instance remains registered.
	a2 := ui.NewSignal(false)
	opts.Set([]CardOption{
		{ID: "a", Label: "Alpha", Checked: a2},
	})
	tt.Frame()

	if len(g.cards) != 1 || len(g.mountedEnabled) != 1 {
		t.Fatalf("CardGroup maps retained stale entries: cards=%d mountedEnabled=%d, want 1/1", len(g.cards), len(g.mountedEnabled))
	}
	if el, ok := g.cards["a"]; !ok || !el.Valid() {
		t.Fatalf("CardGroup lost replacement handle for a: ok=%v valid=%v", ok, el.Valid())
	}
}

func TestRegisterSlotHandleCleanupOnIDRotation(t *testing.T) {
	ui.TakeTurn(t)
	type row struct {
		id   string
		rev  int
		menu bool
	}
	rows := ui.NewSignalFunc([]row{{id: "a"}}, nil)
	triggers := make(map[string]ui.Element)

	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			ui.For(rows.Get, func(r row) string {
				return fmt.Sprintf("%s#%d", r.id, r.rev)
			}, func(r row) {
				var trig ui.Element
				if r.menu {
					trig = ui.Button(r.id)
				}
				RegisterSlotHandle(triggers, r.id, trig)
			})
		})
	}, 220, 140)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	for i := range 100 {
		rows.Set([]row{
			{id: "a"},
			{id: fmt.Sprintf("m-%d", i), rev: 1, menu: true},
		})
		tt.Frame()
	}
	// Same-ID replacement: old cleanup must not delete the newly mounted handle.
	rows.Set([]row{
		{id: "a"},
		{id: "m-99", rev: 2, menu: true},
	})
	tt.Frame()
	if el, ok := triggers["m-99"]; !ok || !el.Valid() || len(triggers) != 1 {
		t.Fatalf("same-ID replacement corrupted triggers map: ok=%v valid=%v len=%d", ok, el.Valid(), len(triggers))
	}

	rows.Set([]row{{id: "a"}})
	tt.Frame()
	if len(triggers) != 0 {
		t.Fatalf("triggers map retained %d stale handle(s) after 100 rotations, want 0", len(triggers))
	}
}
