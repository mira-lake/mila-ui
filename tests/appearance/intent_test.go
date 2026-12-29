package appearance_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestReadingCancelAfterRejectedReturn(t *testing.T) {
	for _, end := range []string{"saving", "release", "cancel", "escape", "blur", "hide", "secondary"} {
		t.Run(end, func(t *testing.T) {
			var other ui.Element
			model := ui.NewSignal(appearance.SettingsValue{})
			var calls []float32
			var saving bool

			h := testkit.New(t, func() {
				c := ui.Current()
				other = ui.Button("Other")
				appearance.SettingsPanel(nil, model, appearance.SettingsOptions{
					HidePreview: true,
					OnThemeChange: func(next theme.AppearanceOptions) {
						calls = append(calls, next.Typography.ReadingSize)
						if saving {
							return
						}
						model.Set(appearance.SettingsValue{Theme: next})
						saving = true
						c.After(250*time.Millisecond, func() {
							saving = false
						})
					},
				})
			}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))

			h.SetLocale("en")
			h.Frame()

			slider := func() ui.AccessInfo {
				return h.MustAccessByRole(ui.RoleSlider, "Reading font size")
			}
			size := func() float32 {
				return model.Peek().Theme.Typography.ReadingSize
			}

			r := slider().Bounds
			start := ui.Point{X: r.X + r.W/3, Y: r.Center().Y}

			// Start at 16 (Follow UI=0), drag to 18 (accepted), drag back to 16 (rejected while saving).
			h.Press(start, 0)
			h.MoveTo(r.Center())
			h.MoveTo(start)
			if end != "saving" {
				h.Advance(300 * time.Millisecond)
				switch end {
				case "escape":
					h.Key(0, ui.KeyEscape)
				case "blur":
					other.Focus()
				case "hide":
					h.SetWindowHidden(true)
					h.Frame()
					h.SetWindowHidden(false)
					h.Frame()
				case "secondary":
					h.PressButton(start, 2, 1)
					h.ReleaseButton(start, 2)
				}
				if end == "cancel" {
					h.CancelPress()
				} else {
					h.Release(start)
				}
				h.Advance(time.Second)
				if size() != 0 || slider().Now != 16 || !slices.Equal(calls, []float32{18, 0, 0}) {
					t.Fatalf("end: size=%v slider=%v calls=%v", size(), slider().Now, calls)
				}
				return
			}
			h.Release(start)
			h.Advance(time.Second)

			if size() != 18 || !slices.Equal(calls, []float32{18, 0, 0}) {
				t.Fatalf("first drag: size=%v calls=%v", size(), calls)
			}
			if got := slider().Now; got != 18 {
				t.Errorf("slider=%v, host=18", got)
			}

			h.Key(0, ui.KeyEscape)
			if size() != 18 || len(calls) != 3 {
				t.Fatalf("Escape after release: size=%v calls=%v", size(), calls)
			}

			// Second drag to 20, wait for save completion, then cancel with Escape.
			second := ui.Point{X: r.X + 2*r.W/3, Y: r.Center().Y}
			h.Press(second, 0)
			h.Advance(time.Second)

			if size() != 20 || saving {
				t.Fatalf("second drag: size=%v saving=%v", size(), saving)
			}

			h.Key(0, ui.KeyEscape)
			h.Release(second)
			h.Advance(time.Second)

			if size() != 18 ||
				!slices.Equal(calls, []float32{18, 0, 0, 20, 18}) {
				t.Fatalf("Escape: size=%v calls=%v", size(), calls)
			}
		})
	}
}
