package codeblock_test

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
)

const greetSample = `package sample

// Greet keeps the original Unicode text.
func Greet(name string) string {
	if name == "" {
		return "你好，世界"
	}

	message := "Hello, " + name
	return message
}
`

func findStepKey(prev bool) (ui.Modifiers, ui.Key) {
	if ui.Cmd == ui.Super {
		if prev {
			return ui.Shift | ui.Cmd, ui.KeyG
		}
		return ui.Cmd, ui.KeyG
	}
	if prev {
		return ui.Shift, ui.KeyF3
	}
	return 0, ui.KeyF3
}

func rectsOverlap(a, b ui.Rect) bool {
	return a.W > 0 && a.H > 0 && b.W > 0 && b.H > 0 &&
		a.X < b.X+b.W && a.X+a.W > b.X && a.Y < b.Y+b.H && a.Y+a.H > b.Y
}

func assertMatchVisibleUnoccluded(t *testing.T, tt *testkit.Harness, st *codeblock.State, label string) (ui.Rect, ui.Rect) {
	t.Helper()
	panel, ok := findBarPanel(tt.Tester)
	if !ok {
		t.Fatalf("missing open find panel among %v", tt.Texts())
	}
	code, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("missing code viewport %q", label)
	}
	ed := st.Editor()
	sel := ed.Selection()
	start, end := min(sel.Anchor, sel.Head), max(sel.Anchor, sel.Head)
	r0, ok0 := ed.Rect(start)
	r1, ok1 := ed.Rect(end)
	if start == end || !ok0 || !ok1 {
		t.Fatalf("match range [%d,%d] not laid out: ok=%t/%t", start, end, ok0, ok1)
	}
	match := ui.Rect{
		X: code.Bounds.X + min(r0.X, r1.X),
		Y: code.Bounds.Y + min(r0.Y, r1.Y),
		W: max(1, max(r0.X+r0.W, r1.X+r1.W)-min(r0.X, r1.X)),
		H: max(1, max(r0.Y+r0.H, r1.Y+r1.H)-min(r0.Y, r1.Y)),
	}
	if match.X < code.Bounds.X-1 || match.X+match.W > code.Bounds.X+code.Bounds.W+1 ||
		match.Y < code.Bounds.Y-1 || match.Y+match.H > code.Bounds.Y+code.Bounds.H+1 {
		t.Fatalf("match %+v clipped outside code %+v", match, code.Bounds)
	}
	if rectsOverlap(match, panel.Bounds) {
		t.Fatalf("match %+v occluded by find panel %+v (code=%+v)", match, panel.Bounds, code.Bounds)
	}
	return panel.Bounds, code.Bounds
}

func TestCodeBlockShortFindMatchAndContextUnoccluded(t *testing.T) {
	for _, tc := range []struct {
		name    string
		width   float32
		numbers bool
		wrap    bool
	}{
		{"wide-numbered", 720, true, false},
		{"wide-plain", 720, false, false},
		{"wide-wrapped", 720, true, true},
		{"narrow-numbered", 300, true, false},
		{"narrow-plain", 300, false, false},
		{"narrow-wrapped", 300, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st codeblock.State
			st.SetLineNumbers(tc.numbers)
			st.SetWrap(tc.wrap)
			tt := testkit.New(t, func() {
				codeblock.CodeBlock(&st, greetSample, codeblock.Options{
					Title: prop.Str("greet.go"), Language: prop.Str("go"),
					Controls: true, Collapsible: true, Copy: true,
				})
			}, testkit.WithSize(tc.width, 420))
			tt.SetLocale("en")
			tt.Frame()
			restCode, _ := tt.AccessByRole(ui.RoleTextField, "greet.go")
			restH := restCode.Bounds.H

			if err := tt.Click("Find in code"); err != nil {
				t.Fatal(err)
			}
			tt.Type("text")
			tt.Frame()
			if n, cur := st.Editor().FindMatches(); n != 1 || cur != 0 {
				t.Fatalf("text matches = (%d, %d), want (1, 0)", n, cur)
			}
			assertMatchVisibleUnoccluded(t, tt, &st, "greet.go")
			if first, last := st.Editor().VisibleLines(); first > 2 || last < 3 {
				t.Fatalf("context around line 3 missing: visible=%d..%d", first, last)
			}

			// Multi-match ("name") and zero-match must keep nav controls stationary.
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("name")
			tt.Frame()
			if n, _ := st.Editor().FindMatches(); n != 3 {
				t.Fatalf("name matches = %d, want 3", n)
			}
			prev0, _ := tt.AccessByRole(ui.RoleButton, "Previous match")
			next0, _ := tt.AccessByRole(ui.RoleButton, "Next match")
			close0, _ := tt.AccessByRole(ui.RoleButton, "Close find")
			assertNavStable := func(step string) {
				t.Helper()
				p, _ := tt.AccessByRole(ui.RoleButton, "Previous match")
				n, _ := tt.AccessByRole(ui.RoleButton, "Next match")
				c, _ := tt.AccessByRole(ui.RoleButton, "Close find")
				if p.Bounds != prev0.Bounds || n.Bounds != next0.Bounds || c.Bounds != close0.Bounds {
					t.Fatalf("%s shifted nav: prev %+v->%+v next %+v->%+v close %+v->%+v", step, prev0.Bounds, p.Bounds, next0.Bounds, n.Bounds, close0.Bounds, c.Bounds)
				}
			}
			for range 3 {
				assertMatchVisibleUnoccluded(t, tt, &st, "greet.go")
				if err := tt.Click("Next match"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				assertNavStable("next")
			}
			if err := tt.Click("Previous match"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			assertMatchVisibleUnoccluded(t, tt, &st, "greet.go")
			assertNavStable("prev")

			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("zzzz_no_match")
			tt.Frame()
			assertNavStable("no-results")

			if err := tt.Click("Copy original source"); err != nil {
				t.Fatal(err)
			}
			if tt.Clipboard() != greetSample {
				t.Fatalf("copy returned %q", tt.Clipboard())
			}

			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if _, open := tt.Find("Find text"); open || !st.Editor().Focused() {
				t.Fatal("Escape did not close find and refocus code")
			}
			if after, _ := tt.AccessByRole(ui.RoleTextField, "greet.go"); after.Bounds.H != restH {
				t.Fatalf("height after close = %v, want %v", after.Bounds.H, restH)
			}
		})
	}
}

func TestCodeBlockFindFixedHeightFallbackAndResizeSelection(t *testing.T) {
	for _, tc := range []struct {
		w, h, resizeW float32
		fallback      bool
		checkReturn   bool
	}{
		{720, 140, 520, false, false}, {460, 84, 520, false, false},
		{420, 84, 520, false, false}, {420, 64, 520, false, false},
		{320, 120, 520, false, false}, {270, 160, 520, false, false},
		{240, 160, 520, false, false}, {160, 160, 520, false, false},
		{420, 48, 520, true, false}, {280, 76, 520, true, true},
		{520, 76, 280, false, true},
	} {
		t.Run(fmt.Sprintf("%gx%g->%g", tc.w, tc.h, tc.resizeW), func(t *testing.T) {
			var root ui.Element
			var st codeblock.State
			tt := testkit.New(t, func() {
				root = codeblock.CodeBlock(&st, "name\nword\nname\n", codeblock.Options{
					Title: prop.Str("probe"), Controls: true, Height: tc.h,
				})
			}, testkit.WithSize(tc.w, 440))
			tt.SetLocale("en")
			tt.Frame()
			beforeH := root.Bounds().H

			clickCodeBody(t, tt.Tester, "probe")
			tt.Key(ui.Cmd, ui.KeyF)
			tt.Type("name")
			tt.Frame()

			if root.Bounds().H != beforeH {
				t.Fatalf("fixed height grew: %v -> %v", beforeH, root.Bounds().H)
			}
			if n, _ := st.Editor().FindMatches(); n != 2 {
				t.Fatalf("matches = %d, want 2", n)
			}
			query, okQ := tt.AccessByRole(ui.RoleTextField, "Find text")
			closeBtn, okC := tt.AccessByRole(ui.RoleButton, "Close find")
			if !okQ || !okC || query.Offscreen || closeBtn.Offscreen || query.Bounds.W <= 0 || closeBtn.Bounds.X+closeBtn.Bounds.W > tc.w {
				t.Fatalf("controls unreachable: query=%+v close=%+v", query, closeBtn)
			}
			if !tc.fallback {
				assertMatchVisibleUnoccluded(t, tt, &st, "probe")
			}

			// Selection and native undo inside the query field survive crossing docked/overlay and wrap thresholds.
			tt.Key(ui.Shift, ui.KeyLeft)
			tt.Resize(tc.resizeW, 440)
			tt.Frame()
			tt.Type("X")
			if a, _ := tt.AccessByRole(ui.RoleTextField, "Find text"); a.Value != "namX" {
				t.Fatalf("query selection lost across resize: %q", a.Value)
			}
			tt.Key(ui.Cmd, ui.KeyZ)
			if a, _ := tt.AccessByRole(ui.RoleTextField, "Find text"); a.Value != "name" {
				t.Fatalf("query undo lost across resize: %q", a.Value)
			}
			if tc.checkReturn {
				tt.Resize(520, 440)
				tt.Frame()
				qNow, _ := tt.AccessByRole(ui.RoleTextField, "Find text")
				codeNow, _ := tt.AccessByRole(ui.RoleTextField, "probe")
				if codeNow.Bounds.Y < qNow.Bounds.Y+qNow.Bounds.H {
					t.Fatalf("bar stayed overlaid after widening: code=%+v query=%+v", codeNow.Bounds, qNow.Bounds)
				}
			}

			closeNow, _ := tt.AccessByRole(ui.RoleButton, "Close find")
			if closeNow.Offscreen {
				t.Fatalf("close button offscreen: %+v", closeNow)
			}
			tt.ClickAt(closeNow.Bounds.Center())
			tt.Frame()
			if _, open := tt.AccessByRole(ui.RoleTextField, "Find text"); open {
				t.Fatal("Close find button did not close find bar")
			}
			tt.Resize(tc.w, 440)
			tt.Frame()
			if afterCode, _ := tt.AccessByRole(ui.RoleTextField, "probe"); afterCode.Bounds.H != tc.h || root.Bounds().H != beforeH {
				t.Fatalf("fixed height did not restore: code=%v root=%v (want %v/%v)", afterCode.Bounds.H, root.Bounds().H, tc.h, beforeH)
			}
		})
	}
}

func TestCodeBlockFindKeepsMultiSelectionIMEJumpAndNonCollapsibleClose(t *testing.T) {
	openProbe := func(t *testing.T, preCollapse bool) (*testkit.Harness, *codeblock.State) {
		t.Helper()
		var st codeblock.State
		if preCollapse {
			st.SetCollapsed(true)
		}
		tt := testkit.New(t, func() {
			codeblock.CodeBlock(&st, strings.Repeat("name\nword\n", 12), codeblock.Options{
				Title: prop.Str("probe"), Controls: true, Height: 160,
			})
		}, testkit.WithSize(520, 440))
		tt.SetLocale("en")
		tt.Frame()
		clickCodeBody(t, tt.Tester, "probe")
		tt.Key(ui.Cmd, ui.KeyF)
		tt.Type("name")
		tt.Frame()
		return tt, &st
	}

	t.Run("multi-selection-preserved-on-shrink", func(t *testing.T) {
		tt, st := openProbe(t, false)
		ed := st.Editor()
		ed.SetSelections(editor.Selection{Anchor: 105, Head: 109}, editor.Selection{Anchor: 5, Head: 9})
		tt.Frame()
		before := ed.Selection()
		tt.Resize(280, 440)
		tt.Frame()
		if after := ed.Selection(); after != before {
			t.Fatalf("primary selection moved on shrink: %+v -> %+v", before, after)
		}
	})

	t.Run("ime-preedit-protected-from-cmd-f", func(t *testing.T) {
		tt, _ := openProbe(t, false)
		tt.Compose("pin", 3)
		tt.Frame()
		tt.KeyPress(ui.Cmd, ui.KeyF)
		tt.Frame()
		tt.Compose("", 0)
		tt.Frame()
		if q, _ := tt.AccessByRole(ui.RoleTextField, "Find text"); q.Value != "name" {
			t.Fatalf("preedit retained after cancel: %q", q.Value)
		}
	})

	t.Run("ctrl-g-opens-go-to-line", func(t *testing.T) {
		tt, _ := openProbe(t, false)
		tt.Key(ui.Ctrl, ui.KeyG)
		tt.Frame()
		if !tt.Focused("Go to line") {
			t.Fatal("Ctrl+G did not focus Go to line")
		}
	})

	t.Run("precollapsed-non-collapsible-close-clickable", func(t *testing.T) {
		tt, _ := openProbe(t, true)
		btn, ok := tt.AccessByRole(ui.RoleButton, "Close find")
		if !ok || btn.Offscreen {
			t.Fatalf("Close find unavailable: %+v", btn)
		}
		tt.ClickAt(btn.Bounds.Center())
		tt.Frame()
		if _, open := tt.AccessByRole(ui.RoleTextField, "Find text"); open {
			t.Fatal("Close find failed when Collapsible is false")
		}
	})
}

func TestCodeBlockFindModesRTLAndPlatformShortcuts(t *testing.T) {
	t.Run("compact-and-embedded", func(t *testing.T) {
		for _, mode := range []string{"compact-short", "embedded-short", "compact-long"} {
			t.Run(mode, func(t *testing.T) {
				var st codeblock.State
				src, query := "go test ./tests/export", "export"
				if mode == "compact-long" {
					src = "first target line\n" + strings.Repeat("padding line\n", 40) + "last target line\n"
					query = "target"
				}
				o := codeblock.Options{
					Title: prop.Str("Result"), Controls: true, MaxHeight: 140,
					Compact: mode != "embedded-short", Embedded: mode == "embedded-short",
				}
				var root ui.Element
				tt := testkit.New(t, func() { root = codeblock.CodeBlock(&st, src, o) }, testkit.WithSize(360, 360))
				tt.SetLocale("en")
				tt.Frame()
				restCode, _ := tt.AccessByRole(ui.RoleTextField, "Result")
				restH, headerH := restCode.Bounds.H, root.Bounds().H-restCode.Bounds.H

				btn := "Find in code"
				if o.Compact {
					btn = "Find in code · Result"
				}
				if err := tt.Click(btn); err != nil {
					t.Fatal(err)
				}
				tt.Type(query)
				tt.Frame()
				assertMatchVisibleUnoccluded(t, tt, &st, "Result")
				if mode == "compact-long" {
					if err := tt.Click("Next match"); err != nil {
						t.Fatal(err)
					}
					tt.Frame()
					if st.Editor().ScrollY() <= 0 {
						t.Fatalf("Next match did not scroll: scrollY=%v", st.Editor().ScrollY())
					}
					assertMatchVisibleUnoccluded(t, tt, &st, "Result")
				}
				if bodyH := root.Bounds().H - headerH; bodyH > o.MaxHeight+1 {
					t.Fatalf("%s exceeded MaxHeight %.1f: body=%.1f", mode, o.MaxHeight, bodyH)
				}
				tt.Key(0, ui.KeyEscape)
				tt.Frame()
				if after, _ := tt.AccessByRole(ui.RoleTextField, "Result"); after.Bounds.H != restH {
					t.Fatalf("%s did not restore height: %v != %v", mode, after.Bounds.H, restH)
				}
			})
		}
	})

	t.Run("rtl-step-keys-and-chinese-status", func(t *testing.T) {
		var st codeblock.State
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(0, 16)).Children(func() {
				codeblock.CodeBlock(&st, greetSample, codeblock.Options{
					Title: prop.Str("greet.go"), Language: prop.Str("go"), Controls: true,
				})
			})
		}, testkit.WithSize(720, 420))
		tt.SetLocale("zh-Hans")
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		if err := tt.Click("查找代码"); err != nil {
			t.Fatal(err)
		}
		tt.Type("name")
		tt.Frame()
		panelRect, _ := assertMatchVisibleUnoccluded(t, tt, &st, "greet.go")
		if panelRect.X < 16 || panelRect.X+panelRect.W > 704 {
			t.Fatalf("RTL find panel escaped host: %+v", panelRect)
		}
		prev0, _ := tt.AccessByRole(ui.RoleButton, "上一个匹配")
		next0, _ := tt.AccessByRole(ui.RoleButton, "下一个匹配")

		_, cur0 := st.Editor().FindMatches()
		mods, key := findStepKey(false)
		tt.Key(mods, key)
		tt.Frame()
		if _, cur1 := st.Editor().FindMatches(); cur1 == cur0 {
			t.Fatalf("step-next key did not advance match: %d -> %d", cur0, cur1)
		}
		assertMatchVisibleUnoccluded(t, tt, &st, "greet.go")
		mods, key = findStepKey(true)
		tt.Key(mods, key)
		tt.Frame()
		if _, cur2 := st.Editor().FindMatches(); cur2 != cur0 {
			t.Fatalf("step-prev key did not rewind match: %d", cur2)
		}
		prev1, _ := tt.AccessByRole(ui.RoleButton, "上一个匹配")
		next1, _ := tt.AccessByRole(ui.RoleButton, "下一个匹配")
		if prev1.Bounds != prev0.Bounds || next1.Bounds != next0.Bounds {
			t.Fatalf("Chinese status shifted nav: prev %+v->%+v next %+v->%+v", prev0.Bounds, prev1.Bounds, next0.Bounds, next1.Bounds)
		}
	})
}
