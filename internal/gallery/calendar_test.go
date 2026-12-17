package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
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
			tt := newGalleryTester(t, s.View, float32(width), 900)
			if !tt.HasText(calendarCodes[i]) {
				t.Fatal("missing", calendarCodes[i], width)
			}
			d := s.Calendars.Forms[i]
			if d == nil {
				t.Fatalf("%s at width %d did not mount", calendarCodes[i], width)
			}
			detail := s.calendarSections(i)
			source := detail.resolveCode()
			want := compiledExample(calendarCodes[i])
			if detail.BuildCode != nil || source != want {
				t.Fatalf("%s expected static compiled example, dynamic=%v", calendarCodes[i], detail.BuildCode != nil)
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc example(){\n"+source+"\n}", 0); err != nil {
				t.Fatal(i, err, source)
			}
			if !strings.Contains(source, "calendar.Calendar(") && !strings.Contains(source, "calendar.DatePicker(") && !strings.Contains(source, "calendar.DateRangePicker(") {
				t.Fatal("missing public API")
			}
			if allocs := testing.AllocsPerRun(10, func() { _ = compiledExample(calendarCodes[i]) }); allocs != 0 {
				t.Fatal("compiledExample lookup allocations", allocs)
			}
			tt.Close()
			s.Close()
		}
	}
}

func TestCalendarGallerySourceUsesPublicPackage(t *testing.T) {
	for i, id := range calendarIDs {
		t.Run(id, func(t *testing.T) {
			source := compiledExample(calendarCodes[i])
			if strings.Contains(source, "mila.") {
				t.Fatal("source references an unimported legacy package", source)
			}
			if i < 3 && !strings.Contains(source, "calendar.Calendar(&model.State,") {
				t.Fatal("inline source must bind model.State cleanly", source)
			}
		})
	}
}

func TestCalendarGalleryCurrentShortcutDefaultsAndSource(t *testing.T) {
	for i, code := range calendarCodes {
		t.Run(code, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			tt := newGalleryTester(t, s.View, 1280, 900)
			d := s.Calendars.Forms[i]
			if d == nil {
				t.Fatal("calendar form did not mount")
			}
			want := i < 8 || i >= 11
			setting, ok := tt.AccessByRole(ui.RoleCheckBox, "当前日期入口")
			if !ok || setting.Checked != want || d.ShowToday.Peek() != want {
				t.Fatal("wrong current-date action default", setting, d.ShowToday.Peek())
			}
			detail := s.calendarSections(i)
			wantCode := compiledExample(code)
			if detail.BuildCode != nil || detail.resolveCode() != wantCode {
				t.Fatalf("%s expected static compiled example, dynamic=%v", code, detail.BuildCode != nil)
			}
			if strings.Contains(wantCode, "ShowToday:    true") != want {
				t.Fatalf("%s canonical example ShowToday mismatch (want=%v):\n%s", code, want, wantCode)
			}
			if err := tt.Click("当前日期入口"); err != nil {
				t.Fatal(err)
			}
			if d.ShowToday.Peek() == want {
				t.Fatal("changing the action option did not update live ShowToday state")
			}
			if got := s.calendarSections(i).resolveCode(); got != wantCode {
				t.Fatalf("%s compiled snippet changed after ShowToday toggle", code)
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
			t.Cleanup(s.Close)
			s.ComponentsOnly = vp.componentsOnly
			s.RestoreBrowserLocation("#components/DateRangePicker-02")
			tt := newGalleryTester(t, s.View, float32(vp.w), float32(vp.h))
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
			tt.ClickAt(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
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
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.code)
			tt := newGalleryTester(t, s.View, 1280, 900)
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
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(dark))
				ui.Column().Style(style.Padding(10)).Children(func() {
					renderCalendarForm(index, &d)
				})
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

func TestCalendarDemoSettingsWhileOpen(t *testing.T) {
	for _, index := range []int{6, 12} {
		t.Run(calendarCodes[index], func(t *testing.T) {
			var d calendarDemo
			tt := newGalleryTester(t, func() {
				ui.Column().Style(style.Padding(20)).Children(func() { renderCalendarForm(index, &d) })
			}, 1100, 800, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale("en")
			label := calCopy("en", fmt.Sprintf("Title%d", index))
			open := func() {
				t.Helper()
				trigger, ok := tt.AccessByRole(ui.RolePopUpButton, label)
				if !ok {
					t.Fatalf("missing picker %q", label)
				}
				tt.ClickAt(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
				tt.Frame()
			}
			open()
			if !d.Field.Open() {
				t.Fatal("picker did not open")
			}
			selectDraft := func(alternate bool) {
				t.Helper()
				label := "November 18, 2026"
				if alternate {
					label = "November 20, 2026"
				}
				if index == 12 {
					label = calCopy("en", "ThisMonth")
					if alternate {
						label = calCopy("en", "Last7")
					}
				}
				mustClick(t, tt, label)
			}
			selectDraft(false)
			d.ShowToday.Set(false)
			tt.Frame()
			if d.Field.Open() {
				t.Fatal("changing ShowToday failed to retire the old mount")
			}
			open()
			selectDraft(false)
			mustClick(t, tt, "Apply")
			checkCommit := func() {
				t.Helper()
				if index == 6 {
					if !d.Day.Peek().Equal(demoToday().AddDate(0, 0, 6)) {
						t.Fatalf("wrong committed day: %v", d.Day.Peek())
					}
				} else if span := d.Range.Peek(); !span.Start.Equal(demoToday().AddDate(0, 0, -11)) || !span.End.Equal(demoToday().AddDate(0, 0, 18)) {
					t.Fatalf("wrong committed range: %+v", span)
				}
			}
			checkCommit()
			open()
			selectDraft(true)
			mustClick(t, tt, "Cancel")
			checkCommit()
			open()
			selectDraft(true)
			d.Disabled.Set(true)
			tt.Frame()
			tt.Frame()
			checkCommit()
			trigger, ok := tt.AccessByRole(ui.RolePopUpButton, label)
			if !ok || !trigger.Disabled || d.Field.Open() {
				t.Fatalf("disabled field kept a live draft: %+v", trigger)
			}
			d.Disabled.Set(false)
			tt.Frame()
			tt.Frame()
			if trigger, ok := tt.AccessByRole(ui.RolePopUpButton, label); !ok || trigger.Disabled {
				t.Fatalf("trigger not restored: %+v", trigger)
			}
			if _, ok := tt.AccessByRole(ui.RolePopup, label); ok {
				t.Fatal("restoring the field resurrected its popup")
			}
			open()
			if !d.Field.Open() {
				t.Fatal("re-enabled picker did not open")
			}
		})
	}
}

func TestCalendarInlineSelectionHeadings(t *testing.T) {
	dateOpts := i18n.DateOptions{Skeleton: "yMMMd"}
	dayLabel := func(locale string, d time.Time) string {
		return i18n.FormatDate(locale, d, i18n.DateOptions{Skeleton: "yMMMMd"})
	}
	today := demoToday()
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run("single/"+locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Calendar-01")
			tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale(locale)

			wantInit := i18n.FormatDate(locale, today, dateOpts)
			if _, ok := tt.AccessByRole(ui.RoleHeading, wantInit); !ok {
				t.Fatalf("missing initial single selection heading %q; texts=%v", wantInit, tt.Texts())
			}
			if _, dup := tt.AccessByRole(ui.RoleHeading, calCopy(locale, "Title0")); dup {
				t.Fatalf("Calendar-01 heading repeated title %q", calCopy(locale, "Title0"))
			}

			nextDay := today.AddDate(0, 0, 1)
			mustClick(t, tt, dayLabel(locale, nextDay))
			wantNext := i18n.FormatDate(locale, nextDay, dateOpts)
			if _, ok := tt.AccessByRole(ui.RoleHeading, wantNext); !ok {
				t.Fatalf("single selection heading did not update to %q; texts=%v", wantNext, tt.Texts())
			}
		})

		t.Run("multiple/"+locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Calendar-02")
			tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale(locale)

			want2 := galleryText(locale, "calSelectedDays", map[string]any{"count": 2})
			if _, ok := tt.AccessByRole(ui.RoleHeading, want2); !ok {
				t.Fatalf("missing initial multiple selection heading %q; texts=%v", want2, tt.Texts())
			}
			if _, dup := tt.AccessByRole(ui.RoleHeading, calCopy(locale, "Title1")); dup {
				t.Fatalf("Calendar-02 heading repeated title %q", calCopy(locale, "Title1"))
			}

			mustClick(t, tt, dayLabel(locale, today.AddDate(0, 0, 1)))
			mustClick(t, tt, dayLabel(locale, today.AddDate(0, 0, 2)))
			want4 := galleryText(locale, "calSelectedDays", map[string]any{"count": 4})
			if _, ok := tt.AccessByRole(ui.RoleHeading, want4); !ok {
				t.Fatalf("multiple selection heading did not update to %q; texts=%v", want4, tt.Texts())
			}

			// Deselecting every day updates the live heading to zero selected.
			for _, offset := range []int{0, 1, 2, 3} {
				mustClick(t, tt, dayLabel(locale, today.AddDate(0, 0, offset)))
				if offset == 2 && locale == "en" {
					if _, ok := tt.AccessByRole(ui.RoleHeading, "1 day selected"); !ok {
						t.Fatal("one selected day needs a singular heading")
					}
				}
			}
			want0 := galleryText(locale, "calSelectedDays", map[string]any{"count": 0})
			if _, ok := tt.AccessByRole(ui.RoleHeading, want0); !ok {
				t.Fatalf("cleared multiple selection heading did not update to %q; texts=%v", want0, tt.Texts())
			}
		})

		t.Run("range/"+locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Calendar-03")
			tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale(locale)

			wantInit := i18n.FormatDateRange(locale, today.AddDate(0, 0, -6), today, dateOpts)
			if _, ok := tt.AccessByRole(ui.RoleHeading, wantInit); !ok {
				t.Fatalf("missing initial range selection heading %q; texts=%v", wantInit, tt.Texts())
			}
			if _, dup := tt.AccessByRole(ui.RoleHeading, calCopy(locale, "Title2")); dup {
				t.Fatalf("Calendar-03 heading repeated title %q", calCopy(locale, "Title2"))
			}

			// First click picks only one endpoint; it must not imply a forward-only end date.
			first := today.AddDate(0, 0, -2) // Nov 10
			mustClick(t, tt, dayLabel(locale, first))
			wantSingle := i18n.FormatDate(locale, first, dateOpts)
			if _, ok := tt.AccessByRole(ui.RoleHeading, wantSingle); !ok {
				t.Fatalf("pending range heading should show %q only; texts=%v", wantSingle, tt.Texts())
			}
			joined := strings.Join(tt.Texts(), "\n")
			if strings.Contains(joined, "Choose end date") || strings.Contains(joined, "选择结束") {
				t.Fatalf("pending range heading prematurely implied an end date: %s", joined)
			}

			// Second click before the first endpoint orders the completed range.
			earlier := today.AddDate(0, 0, -9) // Nov 3
			mustClick(t, tt, dayLabel(locale, earlier))
			wantOrdered := i18n.FormatDateRange(locale, earlier, first, dateOpts)
			if _, ok := tt.AccessByRole(ui.RoleHeading, wantOrdered); !ok {
				t.Fatalf("completed reverse range heading did not update to %q; texts=%v", wantOrdered, tt.Texts())
			}
		})
	}
}

func TestDatePickerBasicPurposeAndConstrainedRule(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run("basic/"+locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/DatePicker-01")
			tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale(locale)

			dueLabel := galleryText(locale, "tableDue")
			trigger, ok := tt.AccessByRole(ui.RolePopUpButton, dueLabel)
			if !ok {
				t.Fatalf("DatePicker-01 trigger missing purpose label %q", dueLabel)
			}
			if _, dup := tt.AccessByRole(ui.RoleHeading, calCopy(locale, "Title3")); dup {
				t.Fatalf("DatePicker-01 stage heading repeated %q", calCopy(locale, "Title3"))
			}
			if _, ok := tt.AccessByRole(ui.RoleHeading, galleryText(locale, "documentSections01")); !ok {
				t.Fatalf("DatePicker-01 missing stage heading %q", galleryText(locale, "documentSections01"))
			}
			count := 0
			title := calCopy(locale, "Title3")
			for _, txt := range tt.Texts() {
				if txt == title {
					count++
				}
			}
			if count > 2 {
				t.Fatalf("DatePicker-01 repeated %q %d times in view; texts=%v", title, count, tt.Texts())
			}
			// Trigger keeps its immediate-pick behavior under the purpose label.
			tt.ClickAt(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
			tt.Frame()
			nextDay := demoToday().AddDate(0, 0, 1)
			mustClick(t, tt, i18n.FormatDate(locale, nextDay, i18n.DateOptions{Skeleton: "yMMMMd"}))
			d := s.Calendars.Forms[3]
			if d == nil {
				t.Fatal("DatePicker-01 did not mount its form")
			}
			if !d.Day.Peek().Equal(nextDay) || d.Field.Open() {
				t.Fatalf("DatePicker-01 pick failed after label change: day=%v open=%v", d.Day.Peek(), d.Field.Open())
			}
		})

		for _, width := range []int{1280, 390} {
			t.Run(fmt.Sprintf("constrained/%s/%d", locale, width), func(t *testing.T) {
				s := New()
				t.Cleanup(s.Close)
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/DatePicker-03")
				tt := newGalleryTester(t, s.View, float32(width), 900, ui.TesterOptions{ReduceMotion: true})
				tt.SetLocale(locale)

				ruleText := calCopy(locale, "Description5")
				ruleRect, ok := tt.Find(ruleText)
				if !ok {
					t.Fatalf("DatePicker-03 missing rule text %q; texts=%v", ruleText, tt.Texts())
				}
				if ruleRect.X < 0 || ruleRect.X+ruleRect.W > float32(width)+0.5 {
					t.Fatalf("DatePicker-03 rule overflowed width %d: %+v", width, ruleRect)
				}
				trigger, ok := tt.AccessByRole(ui.RolePopUpButton, calCopy(locale, "Title5"))
				if !ok {
					t.Fatalf("DatePicker-03 missing trigger %q", calCopy(locale, "Title5"))
				}
				if math.Abs(float64(ruleRect.X-trigger.Bounds.X)) > 1 {
					t.Fatalf("DatePicker-03 rule left edge %g differs from trigger %g", ruleRect.X, trigger.Bounds.X)
				}
				if ruleRect.Y+ruleRect.H > trigger.Bounds.Y {
					t.Fatalf("DatePicker-03 rule should sit above the field: rule=%+v trigger=%+v", ruleRect, trigger.Bounds)
				}
				tt.ClickAt(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
				tt.Frame()
				popup, ok := tt.AccessByRole(ui.RolePopup, calCopy(locale, "Title5"))
				if !ok {
					t.Fatal("DatePicker-03 popup did not open")
				}
				if popup.Bounds.Y < ruleRect.Y+ruleRect.H {
					t.Fatalf("DatePicker-03 popup obscured the rule note: rule=%+v popup=%+v", ruleRect, popup.Bounds)
				}
			})
		}
	}
}
