package iconpicker_test

import (
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func makeCatalog(t *testing.T, entries ...iconpicker.Entry) *iconpicker.Catalog {
	t.Helper()
	cat, err := iconpicker.NewCatalog(entries, nil)
	if err != nil {
		t.Fatal(err)
	}
	return cat
}

func TestCatalogReplacementReleasesSnapshot(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		open, close, disable, empty bool
		query                       string
	}{
		{name: "closed"},
		{name: "after Escape", open: true, close: true},
		{name: "disabled with replacement", open: true, disable: true},
		{name: "empty replacement", open: true, empty: true},
		{name: "no matches", open: true, query: "folder"},
		{name: "matching replacement", open: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The canonical name and tag are slices of the same host string.
			tag := "folder" + strings.Repeat("x", 2<<20)
			cat := makeCatalog(t, iconpicker.Entry{Name: tag[:len("folder")], Tags: []string{tag}})
			oldCatalog, oldTag := weak.Make(cat), weak.Make(unsafe.StringData(tag))
			source := ui.NewSignal(cat)
			var s iconpicker.State
			value, disabled := ui.NewSignal(""), ui.NewSignal(false)
			if tc.close {
				value.Set(tag[:len("folder")])
			}
			tt := testkit.New(t, func() {
				iconpicker.Picker(value, &s, iconpicker.Options{Catalog: source.Get}).Disabled(disabled)
			}, testkit.WithSize(400, 450)).Tester
			if tc.open {
				click(t, tt, ui.RolePopUpButton, "图标")
				if !tc.close {
					tt.Key(0, ui.KeyDown)
				}
				if _, ok := tt.AccessByRole(ui.RoleButton, "folder"); !ok {
					t.Fatal("original tile missing")
				}
			}
			if tc.close {
				tt.Key(0, ui.KeyEscape)
				value.Set("") // The host releases its initial choice.
			}
			disabled.Set(tc.disable)
			s.Query.Set(tc.query)
			if tc.empty {
				source.Set(makeCatalog(t))
			} else {
				source.Set(makeCatalog(t, iconpicker.Entry{Name: "heart"}))
			}
			for range 6 {
				tt.Advance(250 * time.Millisecond)
				tt.Frame()
			}
			wantOpen := tc.open && !tc.close && !tc.disable
			_, heart := tt.AccessByRole(ui.RoleButton, "heart")
			if s.Open.Peek() != wantOpen || heart != (wantOpen && !tc.empty && tc.query == "") || value.Peek() != "" {
				t.Fatalf("replacement: open=%t, heart visible=%t, value=%q", s.Open.Peek(), heart, value.Peek())
			}
			runtime.GC()
			if oldCatalog.Value() != nil || oldTag.Value() != nil {
				t.Fatal("picker retained the replaced catalog or its tag")
			}
			runtime.KeepAlive(tt)
			runtime.KeepAlive(&s)
		})
	}
}

func TestReplacedCatalogReleasesGroupKeysAndLabels(t *testing.T) {
	for _, mode := range []string{"closed", "empty", "same keys"} {
		t.Run(mode, func(t *testing.T) {
			grouped := func(id, label string) *iconpicker.Catalog {
				t.Helper()
				cat, err := iconpicker.NewCatalog(
					[]iconpicker.Entry{{Name: "folder", Categories: []string{id}}},
					[]iconpicker.Category{{ID: id, Label: label}},
				)
				if err != nil {
					t.Fatal(err)
				}
				return cat
			}
			id := "saved" + strings.Repeat("i", 2<<20)
			label := "Saved" + strings.Repeat("l", 2<<20)
			old := grouped(id[:len("saved")], label[:len("Saved")])
			stored := old.Categories()[0]
			// Slicing preserves the ID's backing store. A displayed label
			// is copied so the text cache can keep it without pinning label.
			if unsafe.StringData(stored.ID) != unsafe.StringData(id) ||
				unsafe.StringData(stored.Label) == unsafe.StringData(label) {
				t.Fatal("unexpected group storage")
			}
			oldCatalog := weak.Make(old)
			oldID := weak.Make(unsafe.StringData(stored.ID))
			callerLabel := weak.Make(unsafe.StringData(label))
			next := grouped("saved", "Saved")
			source := ui.NewSignal(old)
			var s iconpicker.State
			value := ui.NewSignal("")
			tt := testkit.New(t, func() {
				iconpicker.Picker(value, &s, iconpicker.Options{Catalog: source.Get})
			}, testkit.WithSize(400, 450)).Tester
			click(t, tt, ui.RolePopUpButton, "图标")
			tt.Key(0, ui.KeyDown)
			if _, ok := tt.AccessByRole(ui.RoleHeading, "Saved"); !ok {
				t.Fatal("original group heading missing")
			}
			switch mode {
			case "closed":
				tt.Key(0, ui.KeyEscape)
			case "empty":
				next = makeCatalog(t)
			case "same keys":
				source.Set(next)
				tt.Frame()
				source.Set(old)
				tt.Frame()
			}
			source.Set(next)
			for range 6 {
				tt.Advance(250 * time.Millisecond)
				tt.Frame()
			}
			runtime.GC()
			if oldCatalog.Value() != nil || oldID.Value() != nil || callerLabel.Value() != nil {
				t.Fatalf("replaced group retained: catalog=%t ID=%t caller label=%t",
					oldCatalog.Value() != nil, oldID.Value() != nil, callerLabel.Value() != nil)
			}
			runtime.KeepAlive(tt)
			runtime.KeepAlive(&s)
		})
	}
}

func TestReplacementReleasesUnrenderedGroupStorage(t *testing.T) {
	// Project the last group but keep its heading beyond the virtual
	// viewport so the text cache never receives the catalog's copy.
	names := icons.Names()
	id := strings.Repeat("hidden-group-", 8)
	label := strings.Repeat("Further choices ", 8)
	entries := make([]iconpicker.Entry, 201)
	for i := range entries {
		entries[i] = iconpicker.Entry{Name: names[i], Categories: []string{"first"}}
	}
	entries[len(entries)-1].Categories = []string{id}
	old, err := iconpicker.NewCatalog(entries, []iconpicker.Category{
		{ID: "first", Label: "First"}, {ID: id, Label: label},
	})
	if err != nil {
		t.Fatal(err)
	}
	group := old.Categories()[1]
	oldID := weak.Make(unsafe.StringData(group.ID))
	oldLabel := weak.Make(unsafe.StringData(group.Label))
	source := ui.NewSignal(old)
	state := iconpicker.NewState()
	state.Open.Set(true)
	value := ui.NewSignal("")
	h := testkit.New(t, func() {
		iconpicker.Picker(value, state, iconpicker.Options{Catalog: source.Get, CountText: prop.Str("results")})
	}, testkit.WithSize(400, 450))
	h.MustAccessByRole(ui.RoleStatus, "201 results")
	h.MustAccessByRole(ui.RoleHeading, "First")
	if _, ok := h.AccessByRole(ui.RoleHeading, label); ok {
		t.Fatal("last heading entered the viewport")
	}
	source.Set(makeCatalog(t, iconpicker.Entry{Name: "star"}, iconpicker.Entry{Name: "heart"}))
	h.Frame()
	h.MustAccessByRole(ui.RoleButton, "star")
	h.MustAccessByRole(ui.RoleStatus, "2 results")
	runtime.GC()
	if oldID.Value() != nil || oldLabel.Value() != nil {
		t.Fatalf("catalog group storage retained: ID=%t label=%t", oldID.Value() != nil, oldLabel.Value() != nil)
	}
	runtime.KeepAlive(h)
	runtime.KeepAlive(state)
}

func TestReplacementKeepsHighlightByNameUntilConfirmation(t *testing.T) {
	pinned := func(name string) iconpicker.Entry {
		return iconpicker.Entry{Name: name, Categories: []string{"saved"}, Tags: []string{"pin"}}
	}
	original := makeCatalog(t, pinned("folder"), pinned("star"))
	next := makeCatalog(t, pinned("star"), pinned("heart"))
	source := ui.NewSignal(original)
	s := iconpicker.State{Category: ui.NewSignal("saved")}
	value, changes, hidden := ui.NewSignal("folder"), 0, ui.NewSignal(false)
	builds := 0
	tt := testkit.New(t, func() {
		builds++
		ui.Column().Hidden(hidden).Children(func() {
			iconpicker.Picker(value, &s, iconpicker.Options{
				Catalog: source.Get, OnChange: func(string) { changes++ },
			})
		})
	}, testkit.WithSize(400, 450)).Tester
	click(t, tt, ui.RolePopUpButton, "图标")
	tt.Type("pin")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnd)
	value.Set("heart") // The host changes its choice while browsing.
	for _, replacement := range []*iconpicker.Catalog{next, original, next} {
		source.Set(replacement)
		tt.Frame()
		star, ok := tt.AccessByRole(ui.RoleButton, "star")
		if !ok || !star.Focused || star.Selected || value.Peek() != "heart" || changes != 0 {
			t.Fatalf("replacement highlight: star=%+v, value=%q, changes=%d", star, value.Peek(), changes)
		}
		heart, ok := tt.AccessByRole(ui.RoleButton, "heart")
		if ok != (source.Peek() == next) || ok && !heart.Selected {
			t.Fatalf("host selection in replacement: %+v", heart)
		}
	}
	// With grid focus and an unchanged catalog, idle time needs no rebuild.
	before := builds
	tt.Advance(time.Second)
	if tt.FrameRequested() || builds != before {
		t.Fatalf("idle grid requested a frame or rebuilt %d times", builds-before)
	}
	source.Set(makeCatalog(t, iconpicker.Entry{Name: "heart", Categories: []string{"saved"}}))
	tt.Frame()
	if editing, _ := tt.TextInputActive(); !editing || !s.Open.Peek() || !tt.HasText("没有匹配的图标") {
		t.Fatal("filtering away the focused grid did not return focus to search")
	}
	source.Set(original)
	tt.Frame()
	hidden.Set(true)
	tt.Frame()
	hidden.Set(false)
	tt.Frame()
	if s.Open.Peek() {
		t.Fatal("restoring the hidden anchor reopened the picker")
	}
	click(t, tt, ui.RolePopUpButton, "图标")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if s.Open.Peek() || s.Query.Peek() != "pin" || s.Category.Peek() != "saved" || value.Peek() != "star" || changes != 1 {
		t.Fatalf("confirmation after reopening: open=%t, filters=(%q,%q), value=%q, changes=%d",
			s.Open.Peek(), s.Query.Peek(), s.Category.Peek(), value.Peek(), changes)
	}
	source.Set(next)
	click(t, tt, ui.RolePopUpButton, "图标")
	click(t, tt, ui.RoleButton, "heart")
	if s.Open.Peek() || value.Peek() != "heart" || changes != 2 {
		t.Fatalf("pointer confirmation after replacement: open=%t, value=%q, changes=%d", s.Open.Peek(), value.Peek(), changes)
	}
}

func TestHighlightBelongsToBoundField(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "heart"}, iconpicker.Entry{Name: "star"})
	for _, tc := range []struct {
		name          string
		same          bool
		initial, want string
	}{
		{name: "same field", same: true, want: "star"},
		{name: "new empty field"},
		{name: "new selected field", initial: "heart", want: "heart"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := iconpicker.NewState()
			first := ui.NewSignal("heart")
			next := ui.NewSignal(tc.initial)
			if tc.same {
				next = first
			}
			replace := ui.NewSignal(false)
			changes := 0
			h := testkit.New(t, func() {
				ui.DynamicOn(replace.Get, func(second bool) {
					value := first
					if second {
						value = next
					}
					iconpicker.Picker(value, state, iconpicker.Options{
						Label: prop.Str("Icon"), Catalog: func() *iconpicker.Catalog { return cat },
						OnChange: func(string) { changes++ },
					})
				})
			})
			click(t, h.Tester, ui.RolePopUpButton, "Icon")
			h.Key(0, ui.KeyDown)
			h.Key(0, ui.KeyRight)
			if !h.MustAccessByRole(ui.RoleButton, "star").Focused {
				t.Fatal("could not highlight star")
			}
			replace.Set(true)
			h.Frame()
			click(t, h.Tester, ui.RolePopUpButton, "Icon")
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnter)
			if next.Peek() != tc.want || !tc.same && (changes != 0 || first.Peek() != "heart") {
				t.Fatalf("after remount got %q, want %q, changes=%d", next.Peek(), tc.want, changes)
			}
		})
	}
}
