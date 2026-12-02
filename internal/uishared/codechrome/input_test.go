package codechrome

import (
	"testing"
	"time"

	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestPanelInputAvailability(t *testing.T) {
	for _, condition := range []string{"disabled", "hidden parent", "hidden window", "unmounted"} {
		t.Run(condition, func(t *testing.T) {
			var value string
			var unavailable bool
			var submits, closes int
			tt := ui.NewTester(func(c *ui.Context) {
				if unavailable && condition == "unmounted" {
					return
				}
				ui.Column(c).Disabled(unavailable && condition == "disabled").
					Hidden(unavailable && condition == "hidden parent").Children(func() {
					in := ui.TextInputBase(c, &value).Label("Query")
					bindPanelInput(c, in, func(in ui.Element) ui.Element {
						if in.Submitted() {
							submits++
						}
						return in
					}, func() { closes++ })
				})
			}, 240, 80)
			focus := func() {
				t.Helper()
				if err := tt.Click("Query"); err != nil {
					t.Fatal(err)
				}
			}
			focus()
			tt.Key(0, ui.KeyEnter)
			unavailable = true
			tt.SetWindowHidden(condition == "hidden window")
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			tt.Key(0, ui.KeyEscape)
			unavailable = false
			tt.SetWindowHidden(false)
			tt.Frame()
			focus()
			tt.Key(0, ui.KeyEscape)
			if submits != 1 || closes != 1 || value != "" {
				t.Fatalf("empty field after %s: submits=%d closes=%d value=%q", condition, submits, closes, value)
			}
		})
	}
}

func TestReaderLinePanelLayout(t *testing.T) {
	for _, tc := range []struct{ locale, panel, field, status string }{
		{"en", "Go to line", "Go to line", "Current line 1 of 3, column 1"},
		{"zh-Hans", "转到行", "跳转到行", "第 1 行，共 3 行，第 1 列"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			bounds := func(render func(*ui.Context, ui.Element, *editor.GoToLineBar), field string) [3]ui.Rect {
				t.Helper()
				s := editor.State{Buffer: editor.NewBuffer("one\ntwo\nthree"), ReadOnly: true, RenderGoToLine: render}
				tt := ui.NewTester(func(c *ui.Context) { editor.View(c, &s).Fill() }, 720, 320)
				tt.SetLocale(tc.locale)
				s.Run(editor.GoToLine)
				tt.Frame()
				panel, p := tt.AccessByRole(ui.RoleDialog, tc.panel)
				input, i := tt.AccessByRole(ui.RoleTextField, field)
				status, ok := tt.Find(tc.status)
				if !p || !i || !input.Focused || !ok {
					t.Fatalf("missing panel, focused field or cursor position: %v", tt.Texts())
				}
				return [3]ui.Rect{panel.Bounds, input.Bounds, status}
			}
			want := bounds(editor.DefaultGoToLine, tc.panel)
			if got := bounds(ReaderGoToLine, tc.field); got != want {
				t.Errorf("panel, field and status bounds = %v, want %v", got, want)
			}
		})
	}
}

func TestReplacementFieldFillsPanel(t *testing.T) {
	s := editor.State{Buffer: editor.NewBuffer("sample"), RenderFindBar: FindBar}
	tt := ui.NewTester(func(c *ui.Context) { editor.View(c, &s).Fill() }, 720, 320)
	tt.SetLocale("en")
	s.Run(editor.FindReplace)
	tt.Frame()
	input, i := tt.AccessByRole(ui.RoleTextField, "Replacement text")
	query, q := tt.AccessByRole(ui.RoleTextField, "Find text")
	close, x := tt.AccessByRole(ui.RoleButton, "Close find")
	if !i || !q || !x || input.Bounds.X != query.Bounds.X || input.Bounds.X+input.Bounds.W != close.Bounds.X+close.Bounds.W {
		t.Fatalf("replacement %v must span the query row from %v to %v", input.Bounds, query.Bounds, close.Bounds)
	}
}

func BenchmarkFindBarFrame(b *testing.B) {
	s := editor.State{Buffer: editor.NewBuffer("needle needle"), RenderFindBar: FindBar}
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		editor.View(c, &s).Fill()
	}, 720, 320)
	tt.SetLocale("en")
	s.Run(editor.Find)
	tt.Frame()
	tt.Type("needle")
	if !tt.HasText("1 of 2") {
		b.Fatal(tt.Texts())
	}
	builds = 0
	b.ReportAllocs()
	for b.Loop() {
		tt.Frame()
	}
	b.ReportMetric(float64(builds)/float64(b.N), "builds/op")
}

func TestFindBarStatusAndTooltip(t *testing.T) {
	for _, tc := range []struct{ locale, first, next, empty string }{
		{"en", "1 of 2", "2 of 2", "No results"},
		{"zh-Hans", "第 1 项，共 2 项", "第 2 项，共 2 项", "没有结果"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			s := editor.State{Buffer: editor.NewBuffer("needle needle"), RenderFindBar: FindBar}
			tt := ui.NewTester(func(c *ui.Context) { editor.View(c, &s).Fill() }, 720, 320)
			tt.SetLocale(tc.locale)
			s.Run(editor.Find)
			tt.Frame()
			check := func(want string) {
				t.Helper()
				status, ok := tt.AccessByRole(ui.RoleStatus, want)
				if !ok || status.Description != want {
					t.Fatalf("want status and tooltip %q, got %+v; texts %q", want, status, tt.Texts())
				}
				r := status.Bounds
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
				tt.Advance(time.Second)
				if _, ok := tt.AccessByRole(ui.RoleTooltip, want); !ok {
					t.Fatalf("missing visible tooltip %q; texts %q", want, tt.Texts())
				}
			}
			tt.Type("needle")
			check(tc.first)
			s.Run(editor.FindNext)
			tt.Frame()
			check(tc.next)
			tt.Type("x")
			check(tc.empty)
		})
	}
}

func TestHiddenPanelEscapeFromButton(t *testing.T) {
	var closes, outer int
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).OnShortcut(0, ui.KeyEscape, func() { outer++ }).Children(func() {
			bar := ui.Row(c)
			bindVisiblePanelFocus(c, bar, func() { closes++ })
			bar.Children(func() { ui.ButtonBase(c).Label("Next").AutoFocus() })
		})
	}, 240, 80)
	if !tt.Focused("Next") {
		t.Fatal("panel button did not take focus")
	}
	tt.SetWindowHidden(true)
	tt.Key(0, ui.KeyEscape)
	if closes != 0 || outer != 0 {
		t.Fatalf("hidden panel closed %d times, outer closed %d times", closes, outer)
	}
	tt.SetWindowHidden(false)
	tt.Key(0, ui.KeyEscape)
	if closes != 1 || outer != 0 {
		t.Fatalf("visible panel closed %d times, outer closed %d times", closes, outer)
	}
}
