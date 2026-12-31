package settings_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDisclosureResetReturnsToTrigger(t *testing.T) {
	expanded := ui.NewSignal(false)
	h := testkit.New(t, func() {
		modified := ui.NewSignal(true)
		settings.DisclosureRow(expanded, settings.DisclosureRowOptions{
			Title:      prop.Str("Advanced"),
			Modified:   modified.Get,
			ResetLabel: prop.Str("Reset"),
			OnReset:    func() { modified.Set(false) },
		}, func() { ui.Text("body") })
	}, testkit.WithSize(640, 640), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(4)

	h.MustFocus("Advanced · Reset")
	h.KeyPress(0, ui.KeyEnter)
	h.SettleFrames(3)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	h.SettleFrames(4)
	if !h.Focused("Advanced") || expanded.Peek() {
		t.Fatal("expected focus on Advanced")
	}
}

func TestTintResetReturnsToSlider(t *testing.T) {
	h := testkit.New(t, func() {
		settings.TintRow(nil, ui.NewSignal(theme.TintPercent(60)), settings.TintRowOptions{
			Title:      prop.Str("Tint"),
			ResetLabel: prop.Str("Reset"),
		})
	}, testkit.WithSize(640, 640), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(4)

	h.MustFocus("Tint · Reset")
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(4)
	if !h.Focused("Tint") {
		t.Fatal("expected focus on Tint")
	}
}

func TestResetRespectsDeferredFocus(t *testing.T) {
	for _, row := range []string{"disclosure", "tint"} {
		t.Run(row, func(t *testing.T) {
			dirty := ui.NewSignal(true)
			a := ui.Animation{Duration: 100 * time.Millisecond}

			var undo ui.Element
			var edit settings.SliderEdit

			reset := func() {
				dirty.Set(false)
				ui.Flush()

				if !undo.Valid() {
					t.Fatal("Undo missing")
				}

				undo.Focus()
			}

			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					title := prop.Str("Size")
					label := prop.Str("Reset")

					if row == "disclosure" {
						settings.DisclosureRow(
							ui.NewSignal(false),
							settings.DisclosureRowOptions{
								Title:      title,
								Modified:   dirty.Get,
								ResetLabel: label,
								OnReset:    reset,
							},
							func() { ui.Text("Details") },
						)
					} else {
						settings.TintRow(
							&edit,
							ui.NewSignal(theme.TintPercent(60)),
							settings.TintRowOptions{
								Title:      title,
								ResetLabel: label,
								OnReset:    reset,
							},
						)
					}

					ui.Box().Style(
						s.Width(200), s.Height(48),
					).Children(func() {
						ui.Show(dirty, func() {
							ui.Button("Apply").Style(
								ui.Animate(&ui.Transition{
									Animation: a,
								}),
								s.Exit(s.Opacity(0)),
							)
						}, func() {
							undo = ui.Button("Undo").Style(
								ui.Animate(&ui.Transition{
									Animation:  a,
									AfterExits: true,
								}),
								s.Enter(s.Opacity(0)),
							)
						})
					})
				})
			}, testkit.WithSize(640, 420),
				testkit.WithReduceMotion(false))

			h.SetLocale("en")
			h.SettleFrames(3)
			h.MustFocus("Size · Reset")
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(2)
			h.Advance(time.Second)
			h.SettleFrames(2)

			if dirty.Peek() || !h.Focused("Undo") {
				t.Fatalf(
					"dirty=%v undo=%v row=%v",
					dirty.Peek(),
					h.Focused("Undo"),
					h.Focused("Size"),
				)
			}
		})
	}
}

func TestTabAfterResetStaysInSection(t *testing.T) {
	for _, target := range []string{"Restore", "Save · Reset"} {
		t.Run(target, func(t *testing.T) {
			modified := ui.NewSignal(false)
			reset := func() { modified.Set(false) }
			h := testkit.New(t, func() {
				ui.Button("Before")
				settings.Section(settings.SectionOptions{Title: prop.Str("General"), ModifiedCount: func() int {
					if modified.Get() {
						return 1
					}
					return 0
				}, ResetLabel: prop.Str("Restore"), OnReset: reset}, func(sc *settings.Scope) {
					sc.Row(settings.RowOptions{Title: prop.Str("Save"), Modified: modified.Get, ResetLabel: prop.Str("Reset"), OnReset: reset}, func() { ui.Button("Control") })
				})
			}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
			h.SettleFrames(3)
			clean := bytes.Clone(h.Image().Pix)
			modified.Set(true)
			h.SettleFrames(3)
			h.MustFocus(target)
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(3)
			if !bytes.Equal(clean, h.Image().Pix) {
				t.Error("reset left a visible focus ring on its container")
			}
			h.Key(0, ui.KeyTab)
			if !h.Focused("Control") {
				t.Fatal("Tab left the section after reset")
			}
		})
	}
}
