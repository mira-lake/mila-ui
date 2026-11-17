package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCalendarGalleryForms(t *testing.T) {
	for i, id := range calendarIDs {
		e, ok := LookupCatalogCode(calendarCodes[i])
		if !ok || e.ID != id || e.Index != 271+i {
			t.Fatalf("registration %s: %+v", id, e)
		}
		for _, width := range []int{390, 1280} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + calendarCodes[i])
			tt := ui.NewTester(s.View, width, 900)
			if !tt.HasText(calendarCodes[i]) {
				t.Fatal("missing", calendarCodes[i], width)
			}
			source := s.Calendars.Forms[i].source(i, "zh-Hans")
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc example(){\n"+source+"\n}", 0); err != nil {
				t.Fatal(i, err, source)
			}
			if !strings.Contains(source, "calendar.Calendar(") && !strings.Contains(source, "calendar.DatePicker(") && !strings.Contains(source, "calendar.DateRangePicker(") {
				t.Fatal("missing public API")
			}
			if allocs := testing.AllocsPerRun(10, func() { s.Calendars.Forms[i].source(i, "zh-Hans") }); allocs != 0 {
				t.Fatal("source cache allocations", allocs)
			}
			s.Close()
		}
	}
}

func TestCalendarGallerySourceUsesPublicPackage(t *testing.T) {
	for i, id := range calendarIDs {
		t.Run(id, func(t *testing.T) {
			d := calendarDemo{}
			source := d.source(i, "en")
			if strings.Contains(source, "mila.") {
				t.Fatal("source references an unimported legacy package", source)
			}
			if i < 3 && (!strings.Contains(source, "state calendar.CalendarState") || !strings.Contains(source, "calendar.Calendar(c, &state,")) {
				t.Fatal("inline source must not shadow the calendar package with its state", source)
			}
		})
	}
}

func TestCalendarGalleryCurrentShortcutDefaultsAndSource(t *testing.T) {
	for i, code := range calendarCodes {
		t.Run(code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := ui.NewTester(s.View, 1280, 900)
			d := &s.Calendars.Forms[i]
			want := i < 8 || i >= 11
			setting, ok := tt.AccessByRole(ui.RoleCheckBox, "当前日期入口")
			if !ok || setting.Checked != want || d.ShowToday != want {
				t.Fatal("wrong current-date action default", setting, d.ShowToday)
			}
			if !strings.Contains(d.source(i, "zh-Hans"), fmt.Sprintf("ShowToday: %t", want)) {
				t.Fatal("initial snippet does not match the rendered configuration")
			}
			if err := tt.Click("当前日期入口"); err != nil {
				t.Fatal(err)
			}
			if d.ShowToday == want || !strings.Contains(d.source(i, "zh-Hans"), fmt.Sprintf("ShowToday: %t", !want)) {
				t.Fatal("changing the action option did not update the matching source")
			}
		})
	}
}

// The overview's 176-DIP cards cannot contain a full calendar. Keep native
// snapshots there and the actual interactive grid on module/detail pages.
func TestCalendarPreviewAssets(t *testing.T) {
	dir := os.Getenv("MILA_CALENDAR_PREVIEWS")
	if dir == "" {
		t.Skip("explicit native thumbnail generation")
	}
	for _, dark := range []bool{false, true} {
		for index := range 3 {
			d := calendarDemo{}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Padding(10).Children(func() { c.Key("calendar"); renderCalendarForm(c, index, &d) })
			}, 300, 344)
			mode := "light"
			if dark {
				mode = "dark"
			}
			f, err := os.Create(filepath.Join(dir, fmt.Sprintf("%s-%02d.png", mode, 271+index)))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, tt.Image())
			f.Close()
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}
