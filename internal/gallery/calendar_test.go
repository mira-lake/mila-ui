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
			d := s.Calendars.Forms[i]
			if d == nil {
				t.Fatalf("%s at width %d did not mount", calendarCodes[i], width)
			}
			source := d.source(i, "zh-Hans")
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc example(){\n"+source+"\n}", 0); err != nil {
				t.Fatal(i, err, source)
			}
			if !strings.Contains(source, "calendar.Calendar(") && !strings.Contains(source, "calendar.DatePicker(") && !strings.Contains(source, "calendar.DateRangePicker(") {
				t.Fatal("missing public API")
			}
			if allocs := testing.AllocsPerRun(10, func() { d.source(i, "zh-Hans") }); allocs != 0 {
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
			if i < 3 && (!strings.Contains(source, "state calendar.State") || !strings.Contains(source, "calendar.Calendar(c, &state,")) {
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
			d := s.Calendars.Forms[i]
			if d == nil {
				t.Fatal("calendar form did not mount")
			}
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

func TestDateRangePickerPresetPopoverGeometry(t *testing.T) {
	for _, vp := range []struct {
		name           string
		w, h           int
		componentsOnly bool
		locale         string
	}{
		{"desktop-1440x900-comp-zh", 1440, 900, true, "zh-Hans"},
		{"desktop-1440x900-comp-en", 1440, 900, true, "en"},
		{"mobile-390x844-comp-zh", 390, 844, true, "zh-Hans"},
		{"mobile-390x844-comp-en", 390, 844, true, "en"},
	} {
		t.Run(vp.name, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = vp.componentsOnly
			s.RestoreBrowserLocation("#components/DateRangePicker-02")
			tt := ui.NewTester(s.View, vp.w, vp.h)
			tt.SetLocale(vp.locale)
			label := "快捷日期范围"
			applyLabel := "确定"
			nov30Label := "2026年11月30日"
			if vp.locale == "en" {
				label = "Preset Range Picker"
				applyLabel = "Apply"
				nov30Label = "November 30, 2026"
			}
			trigger, ok := tt.AccessByRole(ui.RolePopUpButton, label)
			if !ok {
				t.Fatalf("missing trigger %q in %s", label, vp.name)
			}
			tt.ClickAt(trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2)
			tt.Frame()
			popup, ok := tt.AccessByRole(ui.RolePopup, label)
			if !ok {
				t.Fatalf("popup did not open in %s", vp.name)
			}
			nov30, ok30 := tt.AccessByRole(ui.RoleButton, nov30Label)
			apply, okApply := tt.AccessByRole(ui.RoleButton, applyLabel)
			if !ok30 || !okApply {
				t.Fatalf("missing nov30 (%v) or apply (%v)", ok30, okApply)
			}
			if popup.Bounds.Y < 11.5 || popup.Bounds.Y+popup.Bounds.H > float32(vp.h)-11.5 {
				t.Errorf("%s: popup escaped viewport bounds: popup=%+v viewport=%dx%d", vp.name, popup.Bounds, vp.w, vp.h)
			}
			if nov30.Bounds.Y+nov30.Bounds.H > apply.Bounds.Y-16 {
				t.Errorf("%s: 6th week row (Nov 30) clipped behind footer: nov30=%+v apply=%+v", vp.name, nov30.Bounds, apply.Bounds)
			}
			if vp.w >= 1440 && popup.Bounds.Y < trigger.Bounds.Y+trigger.Bounds.H {
				t.Errorf("%s: desktop popup flipped unnecessarily: trigger=%+v popup=%+v", vp.name, trigger.Bounds, popup.Bounds)
			}
		})
	}
}

func TestCalendarQuarterAndYearContractCopy(t *testing.T) {
	for _, tc := range []struct {
		code      string
		locale    string
		wantSub   string
		forbidSub string
	}{
		{"DatePicker-07", "zh-Hans", "季度", "按日/周"},
		{"DatePicker-07", "zh-Hans", "Q4", "点月份标题跳月"},
		{"DatePicker-07", "en", "Quarter", "by day or week"},
		{"DatePicker-07", "en", "Q4", "month heading"},
		{"DatePicker-08", "zh-Hans", "按年选择", "按日/周"},
		{"DatePicker-08", "zh-Hans", "2026", "窄屏收为单月"},
		{"DatePicker-08", "en", "Year", "by day or week"},
		{"DatePicker-08", "en", "2026", "Narrow layouts show one month"},
	} {
		t.Run(tc.code+"/"+tc.locale+"/"+tc.wantSub, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.code)
			tt := ui.NewTester(s.View, 1280, 900)
			tt.SetLocale(tc.locale)
			joined := strings.Join(tt.Texts(), "\n")
			if !strings.Contains(joined, tc.wantSub) {
				t.Errorf("%s (%s) missing expected contract text %q", tc.code, tc.locale, tc.wantSub)
			}
			if strings.Contains(joined, tc.forbidSub) {
				t.Errorf("%s (%s) still contains mismatched day-level contract text %q", tc.code, tc.locale, tc.forbidSub)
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
