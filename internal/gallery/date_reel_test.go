package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"image"
	"image/png"
	"math"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDateReelCatalogAndDemos(t *testing.T) {
	for i, code := range dateReelCodes {
		e, ok := LookupCatalogCode(code)
		if !ok || e.Index != dateReelCatalogIndex(i) || e.ID != dateReelIDs[i] || e.EnglishName != dateReelEnglish[i] {
			t.Fatalf("unexpected registration for %s: %+v (ok=%v)", code, e, ok)
		}
		if e.NavigationGroup != "选择与日期" || e.NavigationModule != "日期时间滚轮" || e.Topic != "date-reel" {
			t.Fatalf("unexpected taxonomy for %s: %+v", code, e)
		}
	}
}

func TestDateReelDemoInteractions(t *testing.T) {
	for index := range 4 {
		for _, lang := range []string{"en", "zh-Hans"} {
			for _, dark := range []bool{false, true} {
				for _, width := range []int{390, 1280} {
					if index == 3 && (lang != "en" || dark || width != 390) {
						continue
					}
					d := &dateReelDemo{}
					tt := newGalleryTester(t, func() {
						c := ui.Current()
						c.SetTheme(theme.Theme(dark))
						ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background), style.Padding(20)).Children(func() {
							renderDateReelForm(index, d, false)
						})
					}, float32(width), 680)
					tt.SetLocale(lang)

					before := d.Moment.Peek()
					switch index {
					case 0:
						mustClick(t, tt, reelCopy(lang, "PresetMonday"))
						if !d.Moment.Peek().Equal(before) {
							t.Fatal("preset mutated committed moment before confirm")
						}
						mustClick(t, tt, reelCopy(lang, "Confirm0"))
						if d.Moment.Peek().Equal(before) || d.Moment.Peek().Minute() != 30 {
							t.Fatalf("confirm did not commit preset moment: %v", d.Moment.Peek())
						}
					case 1:
						// Jan 31 -> step Month Down to Feb -> clamps to Feb 28 (2026) on Confirm!
						monthLabel := map[string]string{"en": "Month", "zh-Hans": "月份"}[lang]
						mustClick(t, tt, monthLabel)
						tt.Key(0, ui.KeyDown)
						mustClick(t, tt, reelCopy(lang, "Confirm1"))
						if d.Moment.Peek().Month() != 2 || d.Moment.Peek().Day() != 28 || d.Moment.Peek().Hour() != 14 || d.Moment.Peek().Minute() != 30 {
							t.Fatalf("calendar reel clamp/confirm unexpected: %v", d.Moment.Peek())
						}
					case 2, 3:
						title, preset, confirm := "Title2", "PresetEvening", "Confirm0"
						if index == 3 {
							title, preset, confirm = "Title3", "Evening", "Confirm3"
						}
						trigger, ok := tt.AccessByRole(ui.RolePopUpButton, reelCopy(lang, title))
						if !ok || trigger.Offscreen {
							t.Fatal("missing date reel trigger")
						}
						tt.ClickAt(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
						if !d.Field.Open() {
							t.Fatal("DateReelPicker did not open")
						}
						confirmRect, ok := tt.Find(reelCopy(lang, confirm))
						if !ok {
							t.Fatal("missing Confirm inside open DateReelPicker")
						}
						if confirmRect.X < 0 || confirmRect.Y < 0 || confirmRect.X+confirmRect.W > float32(width)+0.5 || confirmRect.Y+confirmRect.H > 680.5 {
							t.Fatalf("open DateReelPicker Confirm clipped at width=%d: %+v", width, confirmRect)
						}
						shot(t, tt, fmt.Sprintf("%s-%s-%s-%s-open",
							dateReelCodes[index],
							lang,
							map[bool]string{true: "dark", false: "light"}[dark],
							map[bool]string{true: "narrow", false: "wide"}[width == 390],
						))
						mustClick(t, tt, reelCopy(lang, preset))
						mustClick(t, tt, reelCopy(lang, confirm))
						tt.Frame()
						if d.Field.Open() || d.Moment.Peek().Hour() != 18 {
							t.Fatalf("DateReelPicker confirm failed: open=%v moment=%v", d.Field.Open(), d.Moment.Peek())
						}
					}

					if name, offset := d.Moment.Peek().Zone(); name != "UTC+08" || offset != 8*3600 {
						t.Fatalf("selection changed time zone: %s (%d)", name, offset)
					}
					shot(t, tt, fmt.Sprintf("%s-%s-%s-%s",
						dateReelCodes[index],
						lang,
						map[bool]string{true: "dark", false: "light"}[dark],
						map[bool]string{true: "narrow", false: "wide"}[width == 390],
					))
					tt.Close()
				}
			}
		}
	}
}

func TestDateReelSourceSettings(t *testing.T) {
	s := New()
	defer s.Close()
	for index, code := range dateReelCodes {
		want := compiledExample(code)
		detail := s.dateReelSections(index)
		orig := detail.resolveCode()
		if detail.BuildCode != nil || orig != want {
			t.Fatalf("%s expected static compiled example, dynamic=%v", code, detail.BuildCode != nil)
		}
		if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view() {\n"+orig+"\n}", parser.AllErrors); err != nil {
			t.Fatalf("form %d canonical usage parse error: %v", index, err)
		}

		s.locale = "en"
		if got := s.dateReelSections(index).resolveCode(); got != want {
			t.Fatalf("%s compiled snippet changed under English locale", code)
		}
		s.locale = "zh-Hans"

		d := s.DateReels.Forms.at(index)
		d.Moment.Set(d.Moment.Peek().Add(45 * time.Minute))
		d.Field.SetOpen(true)
		d.TwentyFour.Set(!d.TwentyFour.Peek())
		d.MinuteStep.Set(20)
		d.Disabled.Set(true)
		if allocs := testing.AllocsPerRun(20, func() {
			if compiledExample(code) != orig {
				t.Fatal("runtime state mutated compiled example")
			}
		}); allocs != 0 {
			t.Fatalf("compiledExample lookup allocated: %g", allocs)
		}
		if got := s.dateReelSections(index).resolveCode(); got != want {
			t.Fatalf("%s compiled snippet changed after settings toggle", code)
		}
	}
}

func TestDateReelUsageCacheAndIndependentSurfaces(t *testing.T) {
	// Verify Forms, Modules, and Previews stay isolated.
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/DateReel-03")
	tt := newGalleryTester(t, s.View, 1280, 900)
	trigger, ok := tt.AccessByRole(ui.RolePopUpButton, reelCopy("zh-Hans", "Title2"))
	if !ok {
		t.Fatal("missing DateReel-03 RolePopUpButton trigger")
	}
	tt.ClickAt(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
	d := s.DateReels.Forms[2]
	if d == nil {
		t.Fatal("DateReel-03 form did not mount")
	}
	if !d.Field.Open() {
		t.Fatal("pointer click did not open the picker")
	}
	tt.Key(0, ui.KeyEscape)
	if d.Field.Open() || !tt.Focused(reelCopy("zh-Hans", "Title2")) {
		t.Fatal("Escape did not restore trigger focus")
	}
	tt.Key(0, ui.KeyEnter)
	if !d.Field.Open() || s.DateReels.Modules[2] != nil || s.DateReels.Previews[2] != nil {
		t.Fatal("DateReelPicker instances shared across Form/Module/Preview surfaces")
	}
}

func TestGenerateDateReelBrowserPreviews(t *testing.T) {
	if os.Getenv("MILA_GENERATE_DATE_REEL_PREVIEWS") != "1" {
		t.Skip("explicit asset generation only")
	}
	for _, index := range []int{0, 1} {
		page := 456 + index
		for _, dark := range []bool{false, true} {
			mode := "light"
			if dark {
				mode = "dark"
			}
			d := &dateReelDemo{}
			const canvasW, canvasH = 420, 480
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(dark))
				tok := theme.TokensOf()
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(func() style.Color { return browserStageSurface(*tok.Get()) }), style.Padding(12)).Children(func() {
					renderDateReelForm(index, d, true)
				})
			}, canvasW, canvasH)
			tt.SetLocale("en")
			tt.Frame()

			firstCol := "Day"
			if index == 1 {
				firstCol = "Month"
			}
			stageNode, ok := tt.AccessByRole(ui.RoleStepper, firstCol)
			if !ok {
				t.Fatalf("missing %s stepper in preview generator", firstCol)
			}
			stageTop := int(stageNode.Bounds.Y) + 6
			stageBottom := int(stageNode.Bounds.Y+stageNode.Bounds.H) - 6
			centerY := (stageTop + stageBottom) / 2
			halfH := min(88, (stageBottom-stageTop)/2)
			cropRect := image.Rect(0, centerY-halfH, canvasW, centerY+halfH)
			img := tt.Image().SubImage(cropRect)
			f, err := os.Create(fmt.Sprintf("preview-assets/%s-%02d.png", mode, page))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, img)
			closeErr := f.Close()
			if err != nil {
				t.Fatal(err)
			}
			if closeErr != nil {
				t.Fatal(closeErr)
			}
		}
	}
}

func TestDateReelTimeGalleryCommittedClock(t *testing.T) {
	var d dateReelDemo
	d.init(3)
	d.Moment.Set(demoReelToday().Add(9 * time.Hour))
	tt := newGalleryTester(t, func() { renderDateReelForm(3, &d, false) }, 390, 680)
	tt.SetLocale("en")
	if !tt.HasText("Committed moment: 6:00 PM") {
		t.Fatal("12-hour committed readout should follow the selected clock")
	}
	d.TwentyFour.Set(true)
	tt.Frame()
	if !tt.HasText("Committed moment: 18:00") {
		t.Fatal("24-hour committed readout should follow the selected clock")
	}
}

func TestDateReelPickerCommittedAlignmentAndPopoverCoverage(t *testing.T) {
	for _, tc := range []struct {
		code  string
		title string
	}{
		{"DateReel-03", "Title2"},
		{"DateReel-04", "Title3"},
	} {
		for _, locale := range []string{"en", "zh-Hans"} {
			for _, width := range []int{1440, 390} {
				t.Run(fmt.Sprintf("%s/%s/%d", tc.code, locale, width), func(t *testing.T) {
					s := New()
					t.Cleanup(s.Close)
					s.ComponentsOnly = true
					s.RestoreBrowserLocation("#components/" + tc.code)
					tt := newGalleryTester(t, s.View, float32(width), 900, ui.TesterOptions{ReduceMotion: true})
					tt.SetLocale(locale)

					label := reelCopy(locale, tc.title)
					checkAlignedAndCovered := func(stateName string) {
						t.Helper()
						trigger, ok := tt.AccessByRole(ui.RolePopUpButton, label)
						if !ok {
							t.Fatalf("%s: missing trigger %q", stateName, label)
						}
						status, ok := tt.AccessByRole(ui.RoleStatus, "")
						if !ok {
							t.Fatalf("%s: missing committed status readout", stateName)
						}
						if math.Abs(float64(status.Bounds.X-trigger.Bounds.X)) > 1 {
							t.Fatalf("%s: committed readout X=%g does not align with trigger X=%g", stateName, status.Bounds.X, trigger.Bounds.X)
						}
						tt.ClickAt(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
						tt.Frame()
						popup, ok := tt.AccessByRole(ui.RolePopup, label)
						if !ok {
							t.Fatalf("%s: popover %q did not open", stateName, label)
						}
						if popup.Bounds.X > status.Bounds.X+0.5 ||
							popup.Bounds.X+popup.Bounds.W < status.Bounds.X+status.Bounds.W-0.5 ||
							popup.Bounds.Y > status.Bounds.Y+0.5 ||
							popup.Bounds.Y+popup.Bounds.H < status.Bounds.Y+status.Bounds.H-0.5 {
							t.Fatalf("%s: open popover %+v left committed readout %+v exposed", stateName, popup.Bounds, status.Bounds)
						}
						tt.Key(0, ui.KeyEscape)
					}
					checkAlignedAndCovered("initial")
					if tc.code == "DateReel-03" {
						s.DateReels.Forms[2].Moment.Set(time.Time{})
						tt.Frame()
						checkAlignedAndCovered("empty")
					}
				})
			}
		}
	}
}

func TestDateReelEventTimeBeforeToday(t *testing.T) {
	for _, tc := range []struct{ locale, title, day, reset, cancel, apply string }{
		{"en", "Event time", "Day", "Reset", "Cancel", "Apply"},
		{"zh-Hans", "活动时间", "日期", "重置", "取消", "确定"},
	} {
		for _, index := range []int{0, 2} {
			code := dateReelCodes[index]
			t.Run(code+"/"+tc.locale, func(t *testing.T) {
				s := New()
				t.Cleanup(s.Close)
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/" + code)
				tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{ReduceMotion: true})
				tt.SetLocale(tc.locale)
				d := s.DateReels.Forms[index]
				today := demoReelToday()
				initial, past := today.AddDate(0, 0, 1), today.AddDate(0, 0, -1)
				picker := index == 2
				label := reelCopy(tc.locale, "Title2")
				draft, cancel := d.Inline.Draft, tc.reset
				if picker {
					draft, cancel = d.Field.Draft, tc.cancel
				}
				checkCommitted := func(want time.Time) {
					t.Helper()
					status := reelCopy(tc.locale, "Committed", map[string]any{"value": want.Format("2006-01-02 15:04 -07:00")})
					if got := d.Moment.Peek(); !got.Equal(want) || !tt.HasExactText(status) {
						t.Fatalf("committed %v, want %q", got, status)
					}
					if picker && (d.Field.Open() || !tt.Focused(label)) {
						t.Fatal("picker did not close and restore focus")
					}
				}
				for _, action := range []string{cancel, tc.apply} {
					if picker {
						clickNodeCenter(t, tt, ui.RolePopUpButton, label)
					} else if err := tt.Focus(tc.day); err != nil {
						t.Fatal(err)
					}
					if !tt.HasExactText(tc.title) || !tt.Focused(tc.day) || !draft().Equal(initial) {
						t.Fatalf("expected %q with focus on %q and draft %v, got %v", tc.title, tc.day, initial, draft())
					}
					tt.Key(0, ui.KeyUp)
					tt.Key(0, ui.KeyUp)
					if !draft().Equal(past) || !d.Moment.Peek().Equal(initial) {
						t.Fatalf("expected past draft only, got draft %v and value %v", draft(), d.Moment.Peek())
					}
					clickNodeCenter(t, tt, ui.RoleButton, action)
					if action == cancel {
						checkCommitted(initial)
					} else {
						checkCommitted(past)
					}
				}
			})
		}
	}
}
