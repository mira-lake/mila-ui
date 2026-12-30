package appearance_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestResetPreservesHostTint(t *testing.T) {
	for _, section := range []bool{true, false} {
		val := appearance.SettingsValue{Theme: theme.AppearanceOptions{Mode: theme.AppearanceLight, Tint: theme.TintPercent(25)}, Zoom: 1}
		label := "Restore defaults"
		if section {
			label = fmt.Sprintf("Reset (%d)", appearance.ThemeModifiedCount(val))
		}
		t.Run(label, func(t *testing.T) {
			model := ui.NewSignal(val)
			h := testkit.New(t, func() {
				appearance.SettingsPanel(appearance.NewSettingsState(), model, appearance.SettingsOptions{
					HidePreview:   true,
					OnTintCommit:  func(theme.Tint) { val.Theme.Tint = theme.TintPercent(60); model.Set(val) },
					OnThemeChange: func(next theme.AppearanceOptions) { val.Theme = next; model.Set(val) },
				})
			}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			clickRole(t, h, ui.RoleButton, label)
			if val.Theme.Mode != theme.AppearanceDark || val.Theme.Tint != theme.TintPercent(60) {
				t.Fatalf("mode %v, tint %+v", val.Theme.Mode, val.Theme.Tint)
			}
		})
	}
}

func TestResetDraftsBetweenMounts(t *testing.T) {
	st := appearance.NewSettingsState()
	initial := st.CustomAccent.Peek()
	show := ui.NewSignal(true)
	model := ui.NewSignal(appearance.SettingsValue{})
	h := testkit.New(t, func() {
		ui.Show(show, func() { appearance.SettingsPanel(st, model, appearance.SettingsOptions{HidePreview: true}) })
	})
	st.CustomAccent.Set(s.RGB(12, 34, 56))
	show.Set(false)
	h.Frame()
	st.ResetDrafts()
	show.Set(true)
	h.Frame()
	if got := st.CustomAccent.Peek(); got != initial {
		t.Fatalf("retained draft %v, want %v", got, initial)
	}
}

func TestPreviewToggleRespectsHostFocus(t *testing.T) {
	st := appearance.NewSettingsState()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			external := ui.Button("External")
			appearance.SettingsPanel(st, ui.NewSignal(appearance.SettingsValue{}), appearance.SettingsOptions{ViewportHeight: 460})
			ui.Watch(st.PreviewExpanded.Get, func(expanded, _ bool) {
				if expanded {
					external.Focus()
				}
			})
		})
	}, testkit.WithSize(720, 560), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.MustFocus("Show")
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(3)
	if !st.PreviewExpanded.Peek() || !h.Focused("External") {
		t.Fatal("preview reclaimed host focus")
	}
}

func TestReadingSizeCancelAfterRejectedStep(t *testing.T) {
	model := ui.NewSignal(appearance.SettingsValue{Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark}})
	rejected := false
	h := testkit.New(t, func() {
		appearance.SettingsPanel(appearance.NewSettingsState(), model, appearance.SettingsOptions{
			HidePreview: true,
			OnThemeChange: func(next theme.AppearanceOptions) {
				if next.Typography.ReadingSize > 20 {
					rejected = true
					return
				}
				model.Set(appearance.SettingsValue{Theme: next})
			},
		})
	}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	r := h.MustAccessByRole(ui.RoleSlider, "Reading font size").Bounds
	h.Press(r.Center(), 0)
	h.MoveTo(ui.Point{X: r.X + r.W*.99, Y: r.Center().Y})
	if !rejected || model.Peek().Theme.Typography.ReadingSize != 18 {
		t.Fatalf("rejected %v, size %v", rejected, model.Peek().Theme.Typography.ReadingSize)
	}
	h.CancelPress()
	h.Frame()
	if got := model.Peek().Theme.Typography.ReadingSize; got != 0 {
		t.Fatalf("cancel retained %v", got)
	}
}

func TestRejectedTintCommitDisablesPanel(t *testing.T) {
	initial := theme.TintPercent(25)
	live := initial
	disabled := ui.NewSignal(false)
	model := ui.NewSignal(appearance.SettingsValue{Theme: theme.AppearanceOptions{Tint: initial}})
	h := testkit.New(t, func() {
		ui.Column().Disabled(disabled).Children(func() {
			appearance.SettingsPanel(appearance.NewSettingsState(), model, appearance.SettingsOptions{
				HidePreview:   true,
				OnTintPreview: func(tint theme.Tint) { live = tint },
				OnTintCommit:  func(theme.Tint) { disabled.Set(true) },
			})
		})
	}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	r := h.MustAccessByRole(ui.RoleSlider, "Interface color tint").Bounds
	end := ui.Point{X: r.X + r.W*.85, Y: r.Center().Y}
	h.Press(r.Center(), 0)
	h.MoveTo(end)
	if live == initial {
		t.Fatal("no preview")
	}
	h.Release(end)
	h.Frame()
	if !disabled.Peek() || live != initial {
		t.Fatalf("disabled %v, preview %+v", disabled.Peek(), live)
	}
}

func TestTintRejectedPreview(t *testing.T) {
	for _, step := range []string{"preview", "commit", "accept"} {
		t.Run(step, func(t *testing.T) {
			st := appearance.NewSettingsState()
			model := ui.NewSignal(appearance.SettingsValue{
				Theme: theme.AppearanceOptions{
					Tint: theme.TintPercent(25),
				},
			})
			app := ui.NewSignal(model.Peek().Theme)
			off := ui.NewSignal(false)
			commits := 0

			h := testkit.New(t, func() {
				theme.AdoptOptions(app)
				appearance.SettingsPanel(st, model, appearance.SettingsOptions{
					HidePreview: true,
					OnTintPreview: func(x theme.Tint) {
						v := model.Peek().Theme
						v.Tint = x
						app.Set(v)
						if step == "preview" {
							off.Set(true)
						}
					},
					OnTintCommit: func(theme.Tint) {
						commits++
						if step == "accept" {
							model.Set(appearance.SettingsValue{Theme: app.Peek()})
							return
						}
						st.ResetDrafts()
					},
				}).Disabled(off)
			}, testkit.WithSize(900, 2600),
				testkit.WithoutTheme(), testkit.WithReduceMotion(true))

			h.SetLocale("en")
			h.Frame()
			slider := func() ui.AccessInfo {
				return h.MustAccessByRole(
					ui.RoleSlider, "Interface color tint")
			}
			r := slider().Bounds
			if step == "preview" {
				h.ClickAt(ui.Point{X: r.X + r.W/4, Y: r.Center().Y})
				h.Key(0, ui.KeyRight)
			} else {
				h.ClickAt(r.Center())
			}

			h.Frame()
			off.Set(false)
			h.Frame()
			want := float64(25)
			wantCommits := 1
			if step == "preview" {
				wantCommits = 0
			}
			if step == "accept" {
				want = 50
			}
			if commits != wantCommits || app.Peek().Tint != model.Peek().Theme.Tint ||
				slider().Now != want {
				t.Fatalf("commits=%d app=%v model=%v slider=%v",
					commits, app.Peek().Tint,
					model.Peek().Theme.Tint, slider().Now)
			}
		})
	}
}

func TestReadingSizeUnmountAfterRejectedReturn(t *testing.T) {
	v := ui.NewSignal(appearance.SettingsValue{
		Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
	})
	show := ui.NewSignal(true)
	busy := false
	var calls []float32

	h := testkit.New(t, func() {
		c := ui.Current()
		ui.Show(show, func() {
			appearance.SettingsPanel(nil, v, appearance.SettingsOptions{
				HidePreview: true,
				OnThemeChange: func(x theme.AppearanceOptions) {
					calls = append(calls, x.Typography.ReadingSize)
					if busy {
						return
					}
					acceptTheme(v)(x)
					busy = true
					c.After(250*time.Millisecond, func() {
						busy = false
					})
				},
			})
		})
	}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))

	h.SetLocale("en")
	h.Frame()
	r := h.MustAccessByRole(ui.RoleSlider, "Reading font size").Bounds
	p := ui.Point{X: r.X + r.W/3, Y: r.Center().Y}

	h.Press(p, 0)
	h.MoveTo(r.Center())
	h.MoveTo(p)
	h.Advance(300 * time.Millisecond)

	if busy || v.Peek().Theme.Typography.ReadingSize != 18 {
		t.Fatal("setup")
	}

	show.Set(false)
	h.Frame()
	h.Release(p)
	h.Advance(time.Second)

	if size := v.Peek().Theme.Typography.ReadingSize; size != 0 {
		t.Fatalf("size=%v calls=%v", size, calls)
	}
	show.Set(true)
	h.Frame()
	h.ClickAt(r.Center())
	if v.Peek().Theme.Typography.ReadingSize != 18 {
		t.Fatal("fresh size edit failed")
	}
}

func TestReadingSizeResetDuringDrag(t *testing.T) {
	for _, unmount := range []bool{false, true} {
		t.Run(fmt.Sprintf("unmount=%t", unmount), func(t *testing.T) {
			st := appearance.NewSettingsState()
			model := ui.NewSignal(appearance.SettingsValue{Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark}})
			show := ui.NewSignal(true)
			calls := 0
			h := testkit.New(t, func() {
				ui.Show(show, func() {
					appearance.SettingsPanel(st, model, appearance.SettingsOptions{HidePreview: true, OnThemeChange: func(next theme.AppearanceOptions) {
						calls++
						acceptTheme(model)(next)
					}})
				})
			}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			pt := h.MustAccessByRole(ui.RoleSlider, "Reading font size").Bounds.Center()
			h.Press(pt, 0)
			if model.Peek().Theme.Typography.ReadingSize != 18 {
				t.Fatal("missing preview")
			}
			st.ResetDrafts()
			show.Set(!unmount)
			h.Frame()
			h.Release(pt)
			if size := model.Peek().Theme.Typography.ReadingSize; size != 0 || calls != 2 {
				t.Fatalf("reset size=%v calls=%d", size, calls)
			}
			show.Set(true)
			h.Frame()
			h.ClickAt(pt)
			if model.Peek().Theme.Typography.ReadingSize != 18 || calls != 3 {
				t.Fatal("fresh edit failed")
			}
		})
	}
}
