package iconpicker_test

import (
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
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
			var s iconpicker.State
			value, disabled := "", false
			if tc.close {
				value = tag[:len("folder")]
			}
			tt := ui.NewTester(func(c *ui.Context) {
				iconpicker.Picker(c.Key("icon"), &value, &s, iconpicker.Options{Catalog: cat, Disabled: disabled})
			}, 400, 450)
			if tc.open {
				click(t, tt, ui.RolePopUpButton, "Icon")
				if !tc.close {
					tt.Key(0, ui.KeyDown)
				}
				if _, ok := tt.AccessByRole(ui.RoleButton, "folder"); !ok {
					t.Fatal("original tile missing")
				}
			}
			if tc.close {
				tt.Key(0, ui.KeyEscape)
				value = "" // The host releases its initial choice.
			}
			disabled, s.Query = tc.disable, tc.query
			if tc.empty {
				cat = makeCatalog(t)
			} else {
				cat = makeCatalog(t, iconpicker.Entry{Name: "heart"})
			}
			for range 6 {
				tt.Advance(250 * time.Millisecond)
				tt.Frame()
			}
			wantOpen := tc.open && !tc.close && !tc.disable
			_, heart := tt.AccessByRole(ui.RoleButton, "heart")
			if s.Open != wantOpen || heart != (wantOpen && !tc.empty && tc.query == "") || value != "" {
				t.Fatalf("replacement: open=%t, heart visible=%t, value=%q", s.Open, heart, value)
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
			oldID, oldLabel := weak.Make(unsafe.StringData(id)), weak.Make(unsafe.StringData(label))
			old := grouped(id[:len("saved")], label[:len("Saved")])
			next := grouped("saved", "Saved")
			cat := old
			var s iconpicker.State
			value := ""
			tt := ui.NewTester(func(c *ui.Context) {
				iconpicker.Picker(c.Key("icon"), &value, &s, iconpicker.Options{Catalog: cat})
			}, 400, 450)
			click(t, tt, ui.RolePopUpButton, "Icon")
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
				cat = next
				tt.Frame()
				cat = old
				tt.Frame()
			}
			cat = next
			for range 6 {
				tt.Advance(250 * time.Millisecond)
				tt.Frame()
			}
			runtime.GC()
			if idHeld, labelHeld := oldID.Value() != nil, oldLabel.Value() != nil; idHeld || labelHeld {
				t.Fatalf("replaced group retained: ID=%t, label=%t", idHeld, labelHeld)
			}
			runtime.KeepAlive(tt)
			runtime.KeepAlive(&s)
		})
	}
}

func TestReplacementKeepsHighlightByNameUntilConfirmation(t *testing.T) {
	pinned := func(name string) iconpicker.Entry {
		return iconpicker.Entry{Name: name, Categories: []string{"saved"}, Tags: []string{"pin"}}
	}
	original := makeCatalog(t, pinned("folder"), pinned("star"))
	next := makeCatalog(t, pinned("star"), pinned("heart"))
	cat := original
	s := iconpicker.State{Category: "saved"}
	value, changes, hidden := "folder", 0, false
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Hidden(hidden).Children(func() {
			iconpicker.Picker(c.Key("icon"), &value, &s, iconpicker.Options{
				Catalog: cat, OnChange: func(string) { changes++ },
			})
		})
	}, 400, 450)
	click(t, tt, ui.RolePopUpButton, "Icon")
	tt.Type("pin")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnd)
	value = "heart" // The host changes its choice while browsing.
	for _, replacement := range []*iconpicker.Catalog{next, original, next} {
		cat = replacement
		tt.Frame()
		star, ok := tt.AccessByRole(ui.RoleButton, "star")
		if !ok || !star.Focused || star.Checked || value != "heart" || changes != 0 {
			t.Fatalf("replacement highlight: star=%+v, value=%q, changes=%d", star, value, changes)
		}
		heart, ok := tt.AccessByRole(ui.RoleButton, "heart")
		if ok != (cat == next) || ok && !heart.Checked {
			t.Fatalf("host selection in replacement: %+v", heart)
		}
	}
	// With grid focus and an unchanged catalog, idle time needs no rebuild.
	before := builds
	tt.Advance(time.Second)
	if tt.FramePending() || builds != before {
		t.Fatalf("idle grid requested a frame or rebuilt %d times", builds-before)
	}
	cat = makeCatalog(t, iconpicker.Entry{Name: "heart", Categories: []string{"saved"}})
	tt.Frame()
	if editing, _ := tt.TextInputActive(); !editing || !s.Open || !tt.HasText("No matching icons") {
		t.Fatal("filtering away the focused grid did not return focus to search")
	}
	cat = original
	tt.Frame()
	hidden = true
	tt.Frame()
	hidden = false
	tt.Frame()
	if s.Open {
		t.Fatal("restoring the hidden anchor reopened the picker")
	}
	click(t, tt, ui.RolePopUpButton, "Icon")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if s.Open || s.Query != "pin" || s.Category != "saved" || value != "star" || changes != 1 {
		t.Fatalf("confirmation after reopening: open=%t, filters=(%q,%q), value=%q, changes=%d",
			s.Open, s.Query, s.Category, value, changes)
	}
	cat = next
	click(t, tt, ui.RolePopUpButton, "Icon")
	click(t, tt, ui.RoleButton, "heart")
	if s.Open || value != "heart" || changes != 2 {
		t.Fatalf("pointer confirmation after replacement: open=%t, value=%q, changes=%d", s.Open, value, changes)
	}
}
