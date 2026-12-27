package gallery

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func validationTarget(t *testing.T, tt *ui.Tester, role ui.AccessRole, label string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(role, label)
	if !ok || a.Bounds.Empty() || a.Offscreen {
		t.Fatalf("missing visible %q (%v)", label, role)
	}
	return a
}

func checkValidationTargets(t *testing.T, tt *ui.Tester, targets ...ui.AccessInfo) {
	t.Helper()
	for _, before := range targets {
		after := validationTarget(t, tt, before.Role, before.Name)
		if after.Bounds != before.Bounds {
			t.Errorf("%q moved from %v to %v", before.Name, before.Bounds, after.Bounds)
		}
	}
}

func TestFloatingPanelProjectValidationTargets(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.FloatingPanels.ensure().Forms[2].ReduceMotion.Set(true)
			s.RestoreBrowserLocation("#components/FloatingPanel-03")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale(locale)
			label := func(key string) string { return floatingPanelCopy(locale, key) }
			trigger, required := label("EditProject"), label("ProjectNameRequired")
			mustClick(t, tt, trigger)
			title := validationTarget(t, tt, ui.RoleText, label("FormTitle"))
			name := validationTarget(t, tt, ui.RoleTextField, label("ProjectNameLabel"))
			prefix := validationTarget(t, tt, ui.RoleTextField, label("ProjectPrefixLabel"))
			summary := validationTarget(t, tt, ui.RoleTextField, label("ProjectSummaryLabel"))
			cancel := validationTarget(t, tt, ui.RoleButton, label("CancelButton"))
			save := validationTarget(t, tt, ui.RoleButton, label("ApplyButton"))
			point := save.Bounds.Center()
			check := func(value string, invalid bool) {
				t.Helper()
				checkValidationTargets(t, tt, title, name, prefix, summary, cancel, save)
				field := validationTarget(t, tt, name.Role, name.Name)
				if !field.Focused || field.Value != value || field.Invalid != invalid {
					t.Fatalf("want focused name %q, invalid=%t, got %+v", value, invalid, field)
				}
				if invalid {
					alert := validationTarget(t, tt, ui.RoleAlert, required)
					if field.Description != required || len(field.ErrorMessage) != 1 || field.ErrorMessage[0] != required ||
						alert.Bounds.Y < name.Bounds.Y+name.Bounds.H || alert.Bounds.Y+alert.Bounds.H > prefix.Bounds.Y {
						t.Errorf("unexpected feedback %v for %+v", alert.Bounds, field)
					}
				} else if _, found := tt.AccessNamed(required); found || field.Description != "" || len(field.ErrorMessage) != 0 || tt.HasExactText(required) {
					t.Fatal("unexpected required-name message")
				}
			}
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Key(0, ui.KeyBackspace)
			check("", false)
			for range 2 {
				tt.ClickAt(point)
				check("", true)
			}
			tt.Type("Orion Studio")
			check("Orion Studio", false)
			tt.ClickAt(point)
			if !tt.Focused(trigger) || !tt.HasExactText("Orion Studio") {
				t.Fatal("save did not update the card and restore focus")
			}
			mustClick(t, tt, trigger)
			check("Orion Studio", false)
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("   ")
			tt.Key(0, ui.KeyEnter)
			check("   ", true)
			tt.ClickAt(cancel.Bounds.Center())
			if !tt.Focused(trigger) {
				t.Fatal("cancel did not return focus")
			}
			mustClick(t, tt, trigger)
			check("Orion Studio", false)
		})
	}
}

func TestFloatingPanelWrappedNameFeedback(t *testing.T) {
	label := floatingPanelCopy("en", "ProjectNameLabel")
	required := floatingPanelCopy("en", "ProjectNameRequired")
	next := floatingPanelCopy("en", "ProjectPrefixLabel")
	app := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: theme.BaseSizeMax}})
	for _, widths := range [][2]float32{{140, 360}, {360, 140}} {
		width := ui.NewSignal(widths[0])
		name, invalidName := ui.NewSignal(""), ui.NewSignal(false)
		tt := newGalleryTester(t, func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(width), style.Font("monospace")).Children(func() {
				renderCompactField("name", prop.Str(label), "", name, invalidName, prop.Str(required), false, func() { invalidName.Set(true) })
				ui.Text(next)
			})
		}, 960, 720)
		checkClear := func() {
			t.Helper()
			field := validationTarget(t, tt, ui.RoleTextField, label)
			_, alert := tt.AccessByRole(ui.RoleAlert, "")
			_, found := tt.Find(required)
			if field.Invalid || field.Description != "" || len(field.ErrorMessage) != 0 || alert || found || tt.HasText(required) || len(tt.Alerts()) != 0 {
				t.Fatal("a valid name still exposes its error")
			}
		}
		for i, w := range widths {
			if i > 0 {
				width.Set(w)
				tt.Frame()
			}
			// Capture the first layout before any input can run another frame.
			caption := validationTarget(t, tt, ui.RoleText, label)
			field := validationTarget(t, tt, ui.RoleTextField, label)
			below := validationTarget(t, tt, ui.RoleText, next)
			if i == 0 {
				tt.UseScreenReader()
			}
			checkClear()
			tt.ClickAt(field.Bounds.Center())
			if i > 0 {
				tt.Key(ui.Cmd, ui.KeyA)
				tt.Key(0, ui.KeyBackspace)
			}
			checkValidationTargets(t, tt, caption, field, below)
			tt.Key(0, ui.KeyEnter)
			feedback := validationTarget(t, tt, ui.RoleAlert, required)
			invalid := validationTarget(t, tt, field.Role, label)
			if !invalid.Focused || invalid.Value != "" || !invalid.Invalid || invalid.Description != required || len(invalid.ErrorMessage) != 1 || invalid.ErrorMessage[0] != required {
				t.Fatalf("missing field error at width %g: %+v", w, invalid)
			}
			if alerts := tt.Alerts(); len(alerts) != 1 || alerts[0] != required {
				t.Fatalf("unexpected alerts at width %g: %v", w, alerts)
			}
			checkValidationTargets(t, tt, caption, field, below)
			wrapped := feedback.Bounds.H > 1.5*caption.Bounds.H
			if wrapped != (w == 140) || feedback.Bounds.Y < field.Bounds.Y+field.Bounds.H || feedback.Bounds.Y+feedback.Bounds.H > below.Bounds.Y+0.01 {
				t.Errorf("width %g: feedback %v does not fit between %v and %v", w, feedback.Bounds, field.Bounds, below.Bounds)
			}
			tt.Type("A")
			checkClear()
			checkValidationTargets(t, tt, caption, field, below)
		}
	}
}

func TestSliderInputValidationTargets(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Slider-06")
			tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
			tt.SetLocale(locale)
			for _, width := range []float32{1440, 1000} {
				if width == 1000 {
					s.setTypographyOptions(func(o *theme.TypographyOptions) { o.BaseSize = theme.BaseSizeMax })
				}
				tt.Resize(width, 900)
				tt.Frame()
				track := validationTarget(t, tt, ui.RoleSlider, galleryText(locale, "sliderLabel"))
				number := validationTarget(t, tt, ui.RoleTextField, galleryText(locale, "sliderInputLabel"))
				disable := validationTarget(t, tt, ui.RoleCheckBox, galleryText(locale, "sliderDisabled"))
				var message string
				check := func(value float64, draft string, invalid bool, focus ui.AccessInfo) {
					t.Helper()
					checkValidationTargets(t, tt, track, number, disable)
					slider := validationTarget(t, tt, track.Role, track.Name)
					field := validationTarget(t, tt, number.Role, number.Name)
					if slider.Focused != (focus.Role == track.Role) || field.Focused != (focus.Role == number.Role) ||
						validationTarget(t, tt, disable.Role, disable.Name).Focused != (focus.Role == disable.Role) {
						t.Fatalf("draft %q: expected focus on %q", draft, focus.Name)
					}
					if slider.Now != value || s.Sliders.Forms[5].Value.Peek() != value || field.Value != draft || field.Invalid != invalid {
						t.Fatalf("want %g, draft %q, invalid=%t, got %g, %+v", value, draft, invalid, slider.Now, field)
					}
					if invalid {
						if field.Description == "" || len(field.ErrorMessage) != 1 || field.ErrorMessage[0] != field.Description {
							t.Fatalf("missing error association for %+v", field)
						}
						message = field.Description
						feedback := validationTarget(t, tt, ui.RoleText, message)
						if feedback.Bounds.Y < field.Bounds.Y+field.Bounds.H || feedback.Bounds.Y+feedback.Bounds.H > disable.Bounds.Y {
							t.Fatalf("misplaced feedback %v", feedback.Bounds)
						}
					} else if field.Description != "" || message != "" && tt.HasExactText(message) {
						t.Fatal("unexpected numeric feedback")
					}
				}
				tt.ClickAt(number.Bounds.Center())
				edit := func(text string, key ui.Key) {
					tt.Key(ui.Cmd, ui.KeyA)
					tt.Type(text)
					tt.Key(0, key)
				}
				edit("25", ui.KeyEnter)
				check(25, "25", false, number)
				edit("150", ui.KeyEnter)
				check(25, "150", true, number)
				edit("abc", ui.KeyTab)
				check(25, "abc", true, disable)
				r := track.Bounds
				thumb := ui.Point{X: r.X + r.H/2 + (r.W-r.H)/4, Y: r.Center().Y}
				tt.Press(thumb, 0)
				check(25, "25", false, track)
				thumb.X += (r.W - r.H) / 2
				tt.MoveTo(thumb)
				check(75, "75", false, track)
				tt.Release(thumb)
				check(75, "75", false, track)
				tt.Key(0, ui.KeyLeft)
				check(74, "74", false, track)
				tt.ClickAt(number.Bounds.Center())
				edit("150", ui.KeyTab)
				check(74, "150", true, disable)
				tt.Key(ui.Shift, ui.KeyTab)
				check(74, "150", true, number)
				tt.Key(ui.Shift, ui.KeyTab)
				check(74, "150", true, track)
				tt.Key(0, ui.KeyRight)
				check(75, "75", false, track)
			}
		})
	}
}

func TestSliderInputWrappedFeedback(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	stage := s.sliderSections(5).Stages[0]
	const width = 220
	tt := newGalleryTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: theme.BaseSizeMax}}))
		ui.Column().Style(style.Width(width + 2*documentExampleInset)).Children(func() {
			s.renderDocumentStage(stage, width)
		})
	}, 960, 720, reducedMotionTesterOptions)
	tt.SetLocale("en")
	track := validationTarget(t, tt, ui.RoleSlider, galleryText("en", "sliderLabel"))
	number := validationTarget(t, tt, ui.RoleTextField, galleryText("en", "sliderInputLabel"))
	settings := validationTarget(t, tt, ui.RoleText, galleryText("en", "documentExample01"))
	tt.ClickAt(number.Bounds.Center())
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("abc")
	tt.Key(0, ui.KeyTab)
	checkValidationTargets(t, tt, track, number)
	field := validationTarget(t, tt, number.Role, number.Name)
	if !field.Invalid || field.Description == "" || field.Value != "abc" || field.Focused {
		t.Fatalf("missing invalid draft after Tab: %+v", field)
	}
	feedback := validationTarget(t, tt, ui.RoleText, field.Description)
	after := validationTarget(t, tt, settings.Role, settings.Name)
	if feedback.Bounds.H <= field.Bounds.H || feedback.Bounds.Y < field.Bounds.Y+field.Bounds.H ||
		feedback.Bounds.Y+feedback.Bounds.H > after.Bounds.Y || after.Bounds.Y <= settings.Bounds.Y {
		t.Fatalf("expected wrapped error %v below %v to push settings from %v to %v", feedback.Bounds, field.Bounds, settings.Bounds, after.Bounds)
	}
	tt.Press(track.Bounds.Center(), 0)
	checkValidationTargets(t, tt, track, number, settings)
	tt.Release(track.Bounds.Center())
	checkValidationTargets(t, tt, track, number, settings)
}
