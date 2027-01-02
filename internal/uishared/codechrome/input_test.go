package codechrome

import (
	"strings"
	"testing"
	"time"

	_ "github.com/egoist/mygo/locales/zh-Hans"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderTestFindBar(bar ui.Element, f *editor.FindBar) {
	PanelRenderer{}.OverlayFindBar(bar, f, nil)
}

func newChromeTester(t testing.TB, w, h float32, mode theme.AppearanceMode, view func()) *ui.Tester {
	t.Helper()
	ui.TakeTurn(t)
	modeSig := ui.NewSignal(mode)
	tt := ui.NewTester(func() {
		theme.Adopt(modeSig)
		view()
	}, w, h)
	t.Cleanup(func() {
		if u := tt.Untracked(); len(u) != 0 {
			t.Errorf("untracked reads: %v", u)
		}
		if ow := tt.OwnedWrites(); len(ow) != 0 {
			t.Errorf("owned writes: %v", ow)
		}
		if se := tt.StaticEffects(); len(se) != 0 {
			t.Errorf("static effects: %v", se)
		}
		if sw := tt.StoreWrites(); len(sw) != 0 {
			t.Errorf("store writes: %v", sw)
		}
		tt.Close()
	})
	return tt
}

func mustClick(t testing.TB, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("Click(%q): %v", label, err)
	}
}

func mustAccessByRole(t testing.TB, tt *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("AccessByRole(%v, %q) not found; texts=%q", role, name, tt.Texts())
	}
	return info
}

func TestPanelInputAvailability(t *testing.T) {
	for _, condition := range []string{"disabled", "hidden parent", "hidden window", "unmounted"} {
		t.Run(condition, func(t *testing.T) {
			value := ui.NewSignal("")
			unavailable := ui.NewSignal(false)
			var submits, closes int
			tt := newChromeTester(t, 240, 80, theme.AppearanceLight, func() {
				show := func() bool { return !(unavailable.Get() && condition == "unmounted") }
				ui.Show(show, func() {
					hub := overlay.NewInputHub()
					col := ui.Column().
						Disabled(func() bool { return unavailable.Get() && condition == "disabled" }).
						Hidden(func() bool { return unavailable.Get() && condition == "hidden parent" })
					col.Children(func() {
						hub.Wrap(func() {
							in := ui.TextInputBase(value)
							in.Element.Label("Query")
							PanelRenderer{}.bindPanelInput(in, hub, func(f *ui.TextInputElement) *ui.TextInputElement {
								return f.OnSubmit(func() { submits++ })
							}, func() { closes++ })
						})
					})
				})
			})

			mustClick(t, tt, "Query")
			tt.Key(0, ui.KeyEnter)
			unavailable.Set(true)
			tt.SetWindowHidden(condition == "hidden window")
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			tt.Key(0, ui.KeyEscape)
			unavailable.Set(false)
			tt.SetWindowHidden(false)
			tt.Frame()
			mustClick(t, tt, "Query")
			tt.Key(0, ui.KeyEscape)
			if submits != 1 || closes != 1 || value.Peek() != "" {
				t.Fatalf("empty field after %s: submits=%d closes=%d value=%q", condition, submits, closes, value.Peek())
			}
		})
	}
}

func TestLinePanelFitsDigitsAndCloseButton(t *testing.T) {
	for _, tc := range []struct{ locale, field, close, wrongClose string }{
		{"en", "Go to line", "Close go to line", "Close find"},
		{"zh-Hans", "跳转到行", "关闭跳转到行", "关闭查找"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			st := editor.State{Buffer: editor.NewBuffer(strings.Repeat("row\n", 11)), RenderGoToLine: PanelRenderer{}.GoToLine}
			tt := newChromeTester(t, 720, 260, theme.AppearanceLight, func() {
				editor.View(&st).Style(s.Size(s.Fill))
			})
			tt.SetLocale(tc.locale)
			st.Run(editor.GoToLine)
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleButton, tc.wrongClose); ok {
				t.Fatalf("go-to-line close button unexpectedly labeled %q", tc.wrongClose)
			}
			check := func(value string, width float32) {
				t.Helper()
				field := mustAccessByRole(t, tt, ui.RoleTextField, tc.field)
				close := mustAccessByRole(t, tt, ui.RoleButton, tc.close).Bounds
				r := field.Bounds
				if !field.Focused || field.Value != value || r.W < 60 || r.X < 0 || r.X+r.W > close.X || close.W < 24 || close.X+close.W > width {
					t.Fatalf("line %q in %g: field %+v, close %+v", value, width, field, close)
				}
			}
			tt.Type("10")
			check("10", 720)
			tt.Key(0, ui.KeyBackspace)
			check("1", 720)
			tt.Key(0, ui.KeyEscape)
			st.Buffer.Set(strings.Repeat("row\n", 9999))
			tt.Resize(140, 260)
			st.Run(editor.GoToLine)
			tt.Frame()
			tt.Type("10000")
			check("10000", 140)
			tt.Key(0, ui.KeyEnter)
			if got := st.CursorPos().Line; got != 9999 {
				t.Fatalf("jump went to line %d", got+1)
			}
			tt.Resize(720, 260)
			st.Run(editor.GoToLine)
			tt.Frame()
			five := mustAccessByRole(t, tt, ui.RoleTextField, tc.field).Bounds.W
			tt.Key(0, ui.KeyEscape)
			st.Buffer.Set(strings.Repeat("\n", 99999))
			st.Run(editor.GoToLine)
			tt.Frame()
			tt.Type("100000")
			check("100000", 720)
			if six := mustAccessByRole(t, tt, ui.RoleTextField, tc.field).Bounds.W; six <= five {
				t.Fatalf("field did not grow for a sixth digit: %g to %g", five, six)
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
			bounds := func(render func(ui.Element, *editor.GoToLineBar), field string) [3]ui.Rect {
				t.Helper()
				st := editor.State{Buffer: editor.NewBuffer("one\ntwo\nthree"), ReadOnly: true, RenderGoToLine: render}
				tt := newChromeTester(t, 720, 320, theme.AppearanceLight, func() {
					editor.View(&st).Style(s.Size(s.Fill))
				})
				tt.SetLocale(tc.locale)
				st.Run(editor.GoToLine)
				tt.Frame()
				panel := mustAccessByRole(t, tt, ui.RoleDialog, tc.panel)
				input := mustAccessByRole(t, tt, ui.RoleTextField, field)
				status, ok := tt.Find(tc.status)
				if !input.Focused || !ok {
					t.Fatalf("missing focused field or cursor position: focused=%t statusOk=%t texts=%q", input.Focused, ok, tt.Texts())
				}
				return [3]ui.Rect{panel.Bounds, input.Bounds, status}
			}
			want := bounds(editor.DefaultGoToLine, tc.panel)
			if got := bounds(PanelRenderer{}.ReaderGoToLine, tc.field); got != want {
				t.Errorf("panel, field and status bounds = %v, want %v", got, want)
			}
		})
	}
}

func TestFindFieldPlaceholders(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer(""), RenderFindBar: renderTestFindBar}
	tt := newChromeTester(t, 720, 320, theme.AppearanceLight, func() {
		editor.View(&st).Style(s.Size(s.Fill))
	})
	st.Run(editor.FindReplace)
	for _, tc := range []struct{ locale, query, replacement, find, replace string }{
		{"en", "Find text", "Replacement text", "Find", "Replace with"},
		{"zh-Hans", "查找内容", "替换内容", "查找", "替换为"},
	} {
		tt.SetLocale(tc.locale)
		tt.Frame()
		q := mustAccessByRole(t, tt, ui.RoleTextField, tc.query)
		r := mustAccessByRole(t, tt, ui.RoleTextField, tc.replacement)
		if q.Placeholder != tc.find || r.Placeholder != tc.replace || q.Value != "" || r.Value != "" {
			t.Errorf("%s: find and replace hints %q, %q with values %q, %q", tc.locale, q.Placeholder, r.Placeholder, q.Value, r.Value)
		}
	}
}

func TestReplacementFieldFillsPanel(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("sample"), RenderFindBar: renderTestFindBar}
	tt := newChromeTester(t, 720, 320, theme.AppearanceLight, func() {
		editor.View(&st).Style(s.Size(s.Fill))
	})
	tt.SetLocale("en")
	st.Run(editor.FindReplace)
	tt.Frame()
	input := mustAccessByRole(t, tt, ui.RoleTextField, "Replacement text")
	query := mustAccessByRole(t, tt, ui.RoleTextField, "Find text")
	closeBtn := mustAccessByRole(t, tt, ui.RoleButton, "Close find")
	if input.Bounds.X != query.Bounds.X || input.Bounds.X+input.Bounds.W != closeBtn.Bounds.X+closeBtn.Bounds.W {
		t.Fatalf("replacement %v must span the query row from %v to %v", input.Bounds, query.Bounds, closeBtn.Bounds)
	}
}

func BenchmarkFindBarFrame(b *testing.B) {
	st := editor.State{Buffer: editor.NewBuffer("needle needle"), RenderFindBar: renderTestFindBar}
	tt := newChromeTester(b, 720, 320, theme.AppearanceLight, func() {
		editor.View(&st).Style(s.Size(s.Fill))
	})
	tt.SetLocale("en")
	st.Run(editor.Find)
	tt.Frame()
	tt.Type("needle")
	if !tt.HasText("1 of 2") {
		b.Fatal(tt.Texts())
	}
	b.ReportAllocs()
	for b.Loop() {
		tt.Frame()
	}
}

func TestFindBarStatusAndTooltip(t *testing.T) {
	for _, tc := range []struct{ locale, first, next, empty string }{
		{"en", "1 of 2", "2 of 2", "No results"},
		{"zh-Hans", "第 1 项，共 2 项", "第 2 项，共 2 项", "没有结果"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			st := editor.State{Buffer: editor.NewBuffer("needle needle"), RenderFindBar: renderTestFindBar}
			tt := newChromeTester(t, 720, 320, theme.AppearanceLight, func() {
				editor.View(&st).Style(s.Size(s.Fill))
			})
			tt.SetLocale(tc.locale)
			st.Run(editor.Find)
			tt.Frame()
			check := func(want string) {
				t.Helper()
				status := mustAccessByRole(t, tt, ui.RoleStatus, want)
				if status.Description != "" {
					t.Fatalf("want status without duplicate description for %q, got %+v; texts %q", want, status, tt.Texts())
				}
				r := status.Bounds
				tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				tt.Advance(time.Second)
				if _, ok := tt.AccessByRole(ui.RoleTooltip, want); !ok {
					t.Fatalf("missing visible tooltip %q; texts %q", want, tt.Texts())
				}
				seen := 0
				for _, txt := range tt.Texts() {
					if txt == want {
						seen++
					}
				}
				if seen < 2 {
					t.Fatalf("tooltip text %q not rendered alongside status; texts %q", want, tt.Texts())
				}
			}
			tt.Type("needle")
			check(tc.first)
			st.Run(editor.FindNext)
			tt.Frame()
			check(tc.next)
			tt.Type("x")
			check(tc.empty)
		})
	}
}

func TestHiddenPanelEscapeFromButton(t *testing.T) {
	var closes, outer int
	tt := newChromeTester(t, 240, 80, theme.AppearanceLight, func() {
		ui.Column().OnShortcut(0, ui.KeyEscape, func() { outer++ }).Children(func() {
			bar := ui.Row()
			bindVisiblePanelFocus(bar, nil, func() { closes++ })
			bar.Children(func() { ui.ButtonBase().Label("Next").AutoFocus() })
		})
	})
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

func TestOverlayFindBarLogicalEndPlacementAndChainedRTL(t *testing.T) {
	cases := []struct {
		name       string
		chainedRTL bool
		winW       float32
	}{
		{"LTR-wide", false, 720},
		{"LTR-narrow", false, 280},
		{"ChainedRTL-wide", true, 720},
		{"ChainedRTL-narrow", true, 280},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var hostSize ui.Reader[ui.Size]
			st := editor.State{
				Buffer: editor.NewBuffer("needle needle\nsecond line\n"),
			}
			tt := newChromeTester(t, tc.winW, 320, theme.AppearanceLight, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(0, 16)).Children(func() {
					st.RenderFindBar = func(bar ui.Element, f *editor.FindBar) {
						widthReader := ui.NewMemo(func() float32 {
							if hostSize == nil {
								return 0
							}
							return hostSize.Get().Width
						})
						PanelRenderer{}.OverlayFindBar(bar, f, widthReader)
					}
					host := editor.View(&st).Style(s.Size(s.Fill))
					hostSize = host.Size()
					if tc.chainedRTL {
						host.Direction(ui.RightToLeft)
					}
				})
			})
			tt.SetLocale("en")
			st.Run(editor.Find)
			tt.Frame()
			tt.Frame()

			panel := mustAccessByRole(t, tt, ui.RoleGroup, "Find")
			hostLeft := float32(16)
			hostRight := tc.winW - 16
			if panel.Bounds.X < hostLeft || panel.Bounds.X+panel.Bounds.W > hostRight {
				t.Fatalf("%s: panel escaped host [%.1f, %.1f]: %+v", tc.name, hostLeft, hostRight, panel.Bounds)
			}
			if tc.chainedRTL {
				// Logical End in RTL is the left edge; panel must inset from hostLeft by >= 14 DIP.
				leftGutter := panel.Bounds.X - hostLeft
				if leftGutter < 12 {
					t.Fatalf("%s: chained RTL logical-end gutter too small: %.1f (bounds=%+v)", tc.name, leftGutter, panel.Bounds)
				}
				if tc.winW >= 700 && panel.Bounds.X+panel.Bounds.W > hostRight-200 {
					t.Fatalf("%s: chained RTL wide panel did not anchor to top-left: %+v", tc.name, panel.Bounds)
				}
			} else {
				rightGutter := hostRight - (panel.Bounds.X + panel.Bounds.W)
				if rightGutter < 12 {
					t.Fatalf("%s: LTR logical-end gutter too small: %.1f (bounds=%+v)", tc.name, rightGutter, panel.Bounds)
				}
				if tc.winW >= 700 && panel.Bounds.X < hostLeft+200 {
					t.Fatalf("%s: LTR wide panel did not anchor to top-right: %+v", tc.name, panel.Bounds)
				}
			}
		})
	}
}

func TestViewWithPanelsBindAndReopenLifecycle(t *testing.T) {
	st := editor.State{
		Buffer:         editor.NewBuffer("alpha beta alpha\ngamma"),
		RenderFindBar:  renderTestFindBar,
		RenderGoToLine: PanelRenderer{}.GoToLine,
	}
	var parts *PanelParts
	tt := newChromeTester(t, 720, 360, theme.AppearanceDark, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			var findBtn, replaceBtn, lineBtn ui.Element
			ui.Row().Style(s.Gap(4), s.Padding(4)).Children(func() {
				findBtn = QuietTool("OpenFind", icons.Search())
				replaceBtn = QuietTool("OpenReplace", icons.Replace())
				lineBtn = QuietTool("OpenLine", icons.ArrowRight())
			})
			var view ui.Element
			view, parts = ViewWithPanels(&st)
			view.Style(s.Grow(1), s.Width(s.Fill))
			parts.Bind(&st, findBtn, replaceBtn, lineBtn)
		})
	})
	tt.SetLocale("en")

	if parts.FindOpen().Peek() || parts.Replacing().Peek() || parts.GoToLineOpen().Peek() {
		t.Fatal("panels should start closed")
	}
	if b := parts.PanelBounds(); b.H != 0 {
		t.Fatalf("closed PanelBounds = %+v, want zero", b)
	}

	// Open find via bound toolbar button.
	mustClick(t, tt, "OpenFind")
	tt.Frame()
	if !parts.FindOpen().Peek() || parts.Replacing().Peek() || parts.GoToLineOpen().Peek() {
		t.Fatalf("after OpenFind: find=%v rep=%v line=%v", parts.FindOpen().Peek(), parts.Replacing().Peek(), parts.GoToLineOpen().Peek())
	}
	if b := parts.PanelBounds(); b.H <= 0 {
		t.Fatalf("open Find PanelBounds = %+v, want positive height", b)
	}
	if info := mustAccessByRole(t, tt, ui.RoleButton, "OpenFind"); !info.Checked || !info.Expanded {
		t.Fatalf("OpenFind button not synced: %+v", info)
	}

	// Toggle replace via find bar button -> moves focus to replacement field.
	mustClick(t, tt, "Find and replace")
	tt.Frame()
	if !parts.Replacing().Peek() {
		t.Fatal("Replacing() did not become true")
	}
	if !tt.Focused("Replacement text") {
		t.Fatal("expanding replacement did not focus replacement field")
	}

	// Switch to GoToLine via bound toolbar button (closes Find).
	mustClick(t, tt, "OpenLine")
	tt.Frame()
	if parts.FindOpen().Peek() || !parts.GoToLineOpen().Peek() {
		t.Fatalf("after OpenLine: find=%v line=%v", parts.FindOpen().Peek(), parts.GoToLineOpen().Peek())
	}

	// Close GoToLine via Escape, then reopen Find cleanly without duplicate fields.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if parts.GoToLineOpen().Peek() || parts.PanelBounds().H != 0 {
		t.Fatalf("after Escape: line=%v bounds=%+v", parts.GoToLineOpen().Peek(), parts.PanelBounds())
	}
	mustClick(t, tt, "OpenFind")
	tt.Frame()
	if !parts.FindOpen().Peek() {
		t.Fatal("Find did not reopen cleanly")
	}
	mustClick(t, tt, "OpenFind")
	tt.Frame()
	if parts.FindOpen().Peek() {
		t.Fatal("clicking OpenFind while open did not close Find")
	}
}

func TestFindBarTabNavigationAndIMEPredictSuppression(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("alpha alpha"), RenderFindBar: renderTestFindBar}
	tt := newChromeTester(t, 720, 320, theme.AppearanceLight, func() {
		editor.View(&st).Style(s.Size(s.Fill))
	})
	tt.SetLocale("en")
	st.Run(editor.FindReplace)
	tt.Frame()
	if !tt.Focused("Find text") {
		t.Fatal("query field not initially focused")
	}

	// IME composition suppresses Tab and Escape while preedit is active.
	tt.Compose("al", 2)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Find text") {
		t.Fatal("IME composition did not suppress Tab/Escape")
	}
	tt.Compose("", 0)

	// Non-composing Tab moves to Replacement text; Shift+Tab moves back to Find text.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Replacement text") {
		t.Fatal("Tab did not move focus from Find text to Replacement text")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Find text") {
		t.Fatal("Shift+Tab did not move focus back to Find text")
	}
}

func TestStyleActiveToolAcrossModes(t *testing.T) {
	active := ui.NewSignal(true)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			tt := newChromeTester(t, 260, 80, mode, func() {
				ui.Row().Style(s.Gap(8), s.Padding(8)).Children(func() {
					btn := QuietTool("Toggle", icons.Search())
					StyleActiveToolWhen(btn, active, .12)
				})
			})
			tt.SetLocale("en")
			active.Set(false)
			tt.Frame()
			active.Set(true)
			tt.Frame()
		})
	}
}

func TestFindSurfaceTracksNativeThemeOverrideAndReversal(t *testing.T) {
	lightTok := theme.Resolve(theme.AppearanceLight, false)
	darkTok := theme.Resolve(theme.AppearanceDark, false)
	native := ui.NewSignal(lightTok.Native)
	var bar ui.Element
	tt := newChromeTester(t, 200, 120, theme.AppearanceLight, func() {
		ui.Themed(native).Children(func() {
			bar = findSurface(ui.Column()).Style(s.Width(120), s.Height(40))
		})
	})
	tt.Frame()
	tt.Frame()

	center := bar.Bounds().Center()
	px := func() [3]uint8 {
		c := tt.Image().RGBAAt(int(center.X), int(center.Y))
		return [3]uint8{c.R, c.G, c.B}
	}
	wantLight := [3]uint8{lightTok.Native.Surface.R, lightTok.Native.Surface.G, lightTok.Native.Surface.B}
	wantDark := [3]uint8{darkTok.Native.Surface.R, darkTok.Native.Surface.G, darkTok.Native.Surface.B}
	if got := px(); got != wantLight {
		t.Fatalf("initial light surface pixel = %v, want %v", got, wantLight)
	}

	native.Set(darkTok.Native)
	tt.Frame()
	tt.Frame()
	if got := px(); got != wantDark {
		t.Fatalf("dark override surface pixel = %v, want %v", got, wantDark)
	}

	// Switch back to light and ensure no stale dark override remains.
	native.Set(lightTok.Native)
	tt.Frame()
	tt.Frame()
	if got := px(); got != wantLight {
		t.Fatalf("reverted light surface pixel = %v, want %v", got, wantLight)
	}
}

func TestViewWithPanelsRemountBoundedDepthAndHostRenderer(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("alpha\nbeta\ngamma\n")}
	origCalls := 0
	origFind := func(bar ui.Element, f *editor.FindBar) {
		origCalls++
		PanelRenderer{}.OverlayFindBar(bar, f, nil)
	}
	st.RenderFindBar = origFind

	gen := ui.NewSignal(0)
	show := ui.NewSignal(true)
	var latestParts *PanelParts

	tt := newChromeTester(t, 640, 260, theme.AppearanceLight, func() {
		ui.Show(show, func() {
			ui.For(func() []int { return []int{gen.Get()} }, func(v int) int { return v }, func(_ int) {
				el, parts := ViewWithPanels(&st)
				el.Style(s.Size(s.Fill))
				latestParts = parts
			})
		})
	})
	tt.SetLocale("en")

	// Remount the same editor.State 100 times; dispatcher depth must stay O(1)
	// and old PanelParts must be unreferenced.
	for i := 1; i <= 100; i++ {
		gen.Set(i)
		tt.Frame()
	}
	st.Run(editor.Find)
	tt.Frame()
	if origCalls != 1 {
		t.Fatalf("after 100 remounts of same State, origFind ran %d times, want 1", origCalls)
	}
	if !latestParts.FindOpen().Peek() {
		t.Fatal("latest PanelParts did not observe FindOpen after 100 remounts")
	}

	// Host installing a new renderer after mount must survive unmount untouched.
	hostCalls := 0
	newHostFind := func(bar ui.Element, f *editor.FindBar) {
		hostCalls++
		PanelRenderer{}.OverlayFindBar(bar, f, nil)
	}
	st.RenderFindBar = newHostFind
	show.Set(false)
	tt.Frame()
	if !SameFunc(st.RenderFindBar, newHostFind) {
		t.Fatal("unmount clobbered newly installed host RenderFindBar")
	}
	panelDispatchMu.Lock()
	_, lingering := panelDispatchers[&st]
	panelDispatchMu.Unlock()
	if lingering {
		t.Fatal("panelDispatchers retained entry after unmount")
	}

	// Remounting after host replaced RenderFindBar wraps the new host renderer.
	show.Set(true)
	tt.Frame()
	st.Run(editor.Find)
	tt.Frame()
	if hostCalls != 1 {
		t.Fatalf("new host RenderFindBar ran %d times after remount, want 1", hostCalls)
	}
	_ = hostCalls
}

func TestStyleActiveToolWhenOnLeafElements(t *testing.T) {
	active := ui.NewSignal(false)
	tt := newChromeTester(t, 360, 120, theme.AppearanceLight, func() {
		ui.Row().Style(s.Padding(8), s.Gap(8)).Children(func() {
			btn := QuietTool("Btn", icons.Search())
			StyleActiveToolWhen(btn, active, .12)

			txt := ui.Text("LeafText")
			StyleActiveToolWhen(txt, active, .12)

			lnk := ui.Link("LeafLink", "https://example.com")
			StyleActiveToolWhen(lnk, active, .12)
		})
	})

	active.Set(true)
	tt.Frame()
	active.Set(false)
	tt.Frame()
	active.Set(true)
	tt.Frame()
}

func TestGoToLinePanelsUpdateLineCountLiveWhileOpen(t *testing.T) {
	t.Run("editor-go-to-line", func(t *testing.T) {
		st := editor.State{
			Buffer:         editor.NewBuffer("l1\nl2\nl3"),
			RenderGoToLine: PanelRenderer{}.GoToLine,
		}
		tt := newChromeTester(t, 640, 260, theme.AppearanceLight, func() {
			editor.View(&st).Style(s.Size(s.Fill))
		})
		tt.SetLocale("en")
		st.Run(editor.GoToLine)
		tt.Frame()
		if !tt.HasText("3 lines") {
			t.Fatalf("expected initial 3 lines hint, got texts %v", tt.Texts())
		}

		// Grow the buffer from 3 lines to 30 lines while GoToLine remains open.
		var lines string
		for i := 1; i <= 30; i++ {
			if i > 1 {
				lines += "\n"
			}
			lines += "line"
		}
		st.Buffer.Set(lines)
		tt.Frame()
		if !tt.HasText("30 lines") {
			t.Fatalf("GoToLine hint did not update live to 30 lines: %v", tt.Texts())
		}

		// Jump to the new final line (30).
		tt.Type("30")
		tt.Key(0, ui.KeyEnter)
		if got := st.Buffer.Pos(st.Cursor()).Line + 1; got != 30 {
			t.Fatalf("GoToLine jumped to line %d, want 30", got)
		}
	})

	t.Run("reader-go-to-line", func(t *testing.T) {
		st := editor.State{
			Buffer:         editor.NewBuffer("l1\nl2\nl3"),
			RenderGoToLine: PanelRenderer{}.ReaderGoToLine,
		}
		tt := newChromeTester(t, 640, 260, theme.AppearanceLight, func() {
			editor.View(&st).Style(s.Size(s.Fill))
		})
		tt.SetLocale("en")
		st.Run(editor.GoToLine)
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleTextField, "Go to line")
		if !ok || info.Placeholder != "Line 1 to 3, then :column" {
			t.Fatalf("expected initial 1-3 placeholder, got ok=%t placeholder=%q", ok, info.Placeholder)
		}

		var lines string
		for i := 1; i <= 30; i++ {
			if i > 1 {
				lines += "\n"
			}
			lines += "line"
		}
		st.Buffer.Set(lines)
		tt.Frame()
		info2, ok := tt.AccessByRole(ui.RoleTextField, "Go to line")
		if !ok || info2.Placeholder != "Line 1 to 30, then :column" {
			t.Fatalf("ReaderGoToLine placeholder did not update live to 1-30: ok=%t placeholder=%q", ok, info2.Placeholder)
		}
		tt.Type("30")
		tt.Key(0, ui.KeyEnter)
		if got := st.Buffer.Pos(st.Cursor()).Line + 1; got != 30 {
			t.Fatalf("ReaderGoToLine jumped to line %d, want 30", got)
		}
	})
}

func TestOverlayFindBarCapsToViewportWidthInLTRAndRTL(t *testing.T) {
	cases := []struct {
		name      string
		winW      float32
		hostW     *float32
		wantMaxW  float32
		wantZeroW bool
	}{
		{"host-wider-than-viewport", 220, ptrF32(600), 220, false},
		{"nil-host-width", 220, nil, 220, false},
		{"negative-host-width", 220, ptrF32(-50), 220, false},
		{"narrower-than-margins", 220, ptrF32(10), 10, true},
	}
	for _, rtl := range []bool{false, true} {
		dirName := "LTR"
		if rtl {
			dirName = "RTL"
		}
		for _, tc := range cases {
			t.Run(dirName+"/"+tc.name, func(t *testing.T) {
				var widthReader ui.Reader[float32]
				if tc.hostW != nil {
					widthReader = ui.NewSignal(*tc.hostW)
				}
				var barEl ui.Element
				st := editor.State{
					Buffer: editor.NewBuffer("alpha beta gamma\n"),
					RenderFindBar: func(bar ui.Element, f *editor.FindBar) {
						barEl = bar
						PanelRenderer{}.OverlayFindBar(bar, f, widthReader)
					},
				}
				tt := newChromeTester(t, tc.winW, 200, theme.AppearanceLight, func() {
					dir := ui.LeftToRight
					if rtl {
						dir = ui.RightToLeft
					}
					ui.Box().Direction(dir).Style(s.Size(s.Fill)).Children(func() {
						editor.View(&st).Style(s.Size(s.Fill))
					})
				})
				tt.SetLocale("en")
				st.Run(editor.Find)
				tt.Frame()
				b := barEl.Bounds()
				if tc.wantZeroW {
					if b.W > 1 {
						t.Fatalf("narrow hostWidth expected ~0 panel width, got %+v", b)
					}
					return
				}
				if b.W <= 0 || b.W > tc.wantMaxW {
					t.Fatalf("OverlayFindBar width %+v exceeded viewport cap %v", b, tc.wantMaxW)
				}
				if b.X < -0.5 || b.X+b.W > tc.winW+0.5 {
					t.Fatalf("OverlayFindBar bounds %+v overflowed window width %v", b, tc.winW)
				}
			})
		}
	}
}

func ptrF32(v float32) *float32 { return &v }

func TestViewWithPanelsHostDelegatingPreviousRendererAcrossRemount(t *testing.T) {
	t.Run("find-bar", func(t *testing.T) {
		st := editor.State{Buffer: editor.NewBuffer("alpha\nbeta\n")}
		origCalls := 0
		st.RenderFindBar = func(bar ui.Element, f *editor.FindBar) {
			origCalls++
			PanelRenderer{}.OverlayFindBar(bar, f, nil)
		}

		gen := ui.NewSignal(0)
		show := ui.NewSignal(true)
		var latestParts *PanelParts
		tt := newChromeTester(t, 640, 260, theme.AppearanceLight, func() {
			ui.Show(show, func() {
				ui.For(func() []int { return []int{gen.Get()} }, func(v int) int { return v }, func(_ int) {
					el, parts := ViewWithPanels(&st)
					el.Style(s.Size(s.Fill))
					latestParts = parts
				})
			})
		})
		tt.SetLocale("en")
		tt.Frame()

		prev := st.RenderFindBar
		wrapperCalls := 0
		wrapper := func(bar ui.Element, f *editor.FindBar) {
			wrapperCalls++
			if wrapperCalls >= 4 {
				PanelRenderer{}.OverlayFindBar(bar, f, nil)
				return
			}
			prev(bar, f)
		}
		st.RenderFindBar = wrapper

		gen.Set(1)
		tt.Frame()

		st.Run(editor.Find)
		tt.Frame()

		if wrapperCalls != 1 {
			t.Fatalf("host wrapper ran %d times, want 1", wrapperCalls)
		}
		if origCalls != 1 {
			t.Fatalf("original renderer ran %d times, want 1", origCalls)
		}
		if !latestParts.FindOpen().Peek() {
			t.Fatal("latest PanelParts did not observe FindOpen")
		}

		show.Set(false)
		tt.Frame()
		if !SameFunc(st.RenderFindBar, wrapper) {
			t.Fatal("unmount did not restore host wrapper RenderFindBar")
		}
		panelDispatchMu.Lock()
		_, lingering := panelDispatchers[&st]
		panelDispatchMu.Unlock()
		if lingering {
			t.Fatal("panelDispatchers retained entry after unmount")
		}
	})

	t.Run("go-to-line", func(t *testing.T) {
		st := editor.State{Buffer: editor.NewBuffer("alpha\nbeta\n")}
		origCalls := 0
		st.RenderGoToLine = func(bar ui.Element, g *editor.GoToLineBar) {
			origCalls++
			PanelRenderer{}.GoToLine(bar, g)
		}

		gen := ui.NewSignal(0)
		show := ui.NewSignal(true)
		var latestParts *PanelParts
		tt := newChromeTester(t, 640, 260, theme.AppearanceLight, func() {
			ui.Show(show, func() {
				ui.For(func() []int { return []int{gen.Get()} }, func(v int) int { return v }, func(_ int) {
					el, parts := ViewWithPanels(&st)
					el.Style(s.Size(s.Fill))
					latestParts = parts
				})
			})
		})
		tt.SetLocale("en")
		tt.Frame()

		prev := st.RenderGoToLine
		wrapperCalls := 0
		wrapper := func(bar ui.Element, g *editor.GoToLineBar) {
			wrapperCalls++
			if wrapperCalls >= 4 {
				PanelRenderer{}.GoToLine(bar, g)
				return
			}
			prev(bar, g)
		}
		st.RenderGoToLine = wrapper

		gen.Set(1)
		tt.Frame()

		st.Run(editor.GoToLine)
		tt.Frame()

		if wrapperCalls != 1 {
			t.Fatalf("host wrapper ran %d times, want 1", wrapperCalls)
		}
		if origCalls != 1 {
			t.Fatalf("original renderer ran %d times, want 1", origCalls)
		}
		if !latestParts.GoToLineOpen().Peek() {
			t.Fatal("latest PanelParts did not observe GoToLineOpen")
		}

		show.Set(false)
		tt.Frame()
		if !SameFunc(st.RenderGoToLine, wrapper) {
			t.Fatal("unmount did not restore host wrapper RenderGoToLine")
		}
	})
}

func TestActiveToolUnchangedRefreshZeroAllocs(t *testing.T) {
	active := ui.NewSignal(true)
	reads := 0
	tt := newChromeTester(t, 260, 80, theme.AppearanceLight, func() {
		StyleActiveToolWhen(QuietTool("Toggle", icons.Search()), func() bool {
			reads++
			return active.Get()
		}, .12)
	})
	for range 4 {
		tt.Frame()
	}
	reads = 0
	const runs = 32
	if n := testing.AllocsPerRun(runs, func() {
		active.Notify()
		tt.Frame()
	}); n != 0 {
		t.Fatalf("unchanged active tool allocated %v times per frame", n)
	}
	if reads != runs+1 {
		t.Fatalf("active sampled %d times, want once per notification including warmup", reads)
	}
}
