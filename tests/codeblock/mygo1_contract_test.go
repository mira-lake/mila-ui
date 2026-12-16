package codeblock_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCodeBlockStateNilAndOffWindowSafeAndFirstReadTracks(t *testing.T) {
	// Nil receiver must never panic on any public method.
	var nilState *codeblock.State
	nilState.SetWrap(true)
	nilState.SetLineNumbers(true)
	nilState.SetCollapsed(true)
	nilState.SetStyle(codeblock.CodeStyleGitHub)
	nilState.SetColorMode(codeblock.CodeColorDark)
	nilState.SetHighlights([]codeblock.CodeLineRange{{First: 1, Last: 1}})
	nilState.SetSource("ignored")
	nilState.Select(0, 5)
	nilState.ScrollTo(1)
	if nilState.Wrap() || nilState.LineNumbers() || nilState.Collapsed() ||
		nilState.Source() != "" || nilState.SelectedSource() != "" ||
		nilState.Highlights() != nil ||
		nilState.ViewOffset(3) != 0 || nilState.RawOffset(3) != 0 ||
		nilState.Editor() != nil || nilState.ResolvedTheme() != nil {
		t.Fatal("nil *State returned non-zero values")
	}

	// Zero-value off-window safety: no active window, no ui.Current panic.
	var off codeblock.State
	off.SetSource("hello\r\nworld\r\n")
	off.SetWrap(true)
	off.SetLineNumbers(true)
	off.SetCollapsed(true)
	off.SetStyle(codeblock.CodeStyleGitHub)
	off.SetColorMode(codeblock.CodeColorLight)
	off.SetHighlights([]codeblock.CodeLineRange{{First: 1, Last: 2}})
	off.Select(0, 5)
	off.ScrollTo(2)
	if !off.Wrap() || !off.LineNumbers() || !off.Collapsed() || off.SelectedSource() != "hello" || len(off.Highlights()) != 1 {
		t.Fatal("off-window State getters/setters failed")
	}

	// Nil AppearanceState safe off-window.
	var nilApp *codeblock.AppearanceState
	app, ed := nilApp.ResolveFor(nil, codeblock.CodeStyleAuto, codeblock.CodeColorAuto, nil)
	if app.Theme == nil || ed == nil {
		t.Fatal("nil AppearanceState.ResolveFor returned nil")
	}

	// First tracked read inside a window subscribes immediately.
	var st codeblock.State
	var wrapObserved, numObserved, colObserved bool
	var sourceObserved string
	var highlightsObserved int
	tt := testkit.New(t, func() {
		ui.Watch(st.Wrap, func(v, _ bool) { wrapObserved = v })
		ui.Watch(st.LineNumbers, func(v, _ bool) { numObserved = v })
		ui.Watch(st.Collapsed, func(v, _ bool) { colObserved = v })
		ui.Watch(st.Source, func(v, _ string) { sourceObserved = v })
		ui.Effect(func() { highlightsObserved = len(st.Highlights()) })
		codeblock.CodeBlock(&st, "initial\n", codeblock.Options{Controls: true, Collapsible: true})
	}, testkit.WithSize(400, 240))
	st.SetWrap(true)
	st.SetLineNumbers(true)
	st.SetCollapsed(true)
	st.SetSource("updated\n")
	st.SetHighlights([]codeblock.CodeLineRange{{First: 1, Last: 1}})
	tt.Frame()
	if !wrapObserved || !numObserved || !colObserved || sourceObserved != "updated\n" || highlightsObserved != 1 {
		t.Fatalf("first-read tracking missed updates: wrap=%t num=%t col=%t src=%q hl=%d", wrapObserved, numObserved, colObserved, sourceObserved, highlightsObserved)
	}
}

func TestCodeBlockReactivePropsAndStateOverrides(t *testing.T) {
	var st codeblock.State
	titleSig := ui.NewSignal("dynamic.go")
	st.SetStyle(codeblock.CodeStyleGitHub)
	st.SetColorMode(codeblock.CodeColorLight)
	st.SetHighlights([]codeblock.CodeLineRange{{First: 1, Last: 1}})
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, func() string { return "const x = 1\n" }, codeblock.Options{
			Title:        titleSig.Get,
			Language:     prop.Str("go"),
			Label:        prop.Str("DynamicLabel"),
			Copy:         true,
			Collapsible:  true,
			Controls:     true,
			FollowOutput: prop.False,
			Height:       140,
			MaxHeight:    240,
			Style:        codeblock.CodeStyleDracula,
			ColorMode:    codeblock.CodeColorDark,
		})
	}, testkit.WithSize(480, 260), testkit.WithReduceMotion(true))
	if _, ok := tt.AccessByRole(ui.RoleTextField, "DynamicLabel"); !ok {
		t.Fatal("Label prop did not apply")
	}
	if !tt.HasText("dynamic.go") {
		t.Fatal("Title prop did not apply")
	}
	if st.ResolvedTheme().Dark || st.Editor().Theme.Background != s.Hex("#ffffff") {
		t.Fatalf("State SetStyle/SetColorMode did not override Options defaults: dark=%t bg=%v", st.ResolvedTheme().Dark, st.Editor().Theme.Background)
	}
	if len(st.Editor().LineBackgrounds) != 1 {
		t.Fatalf("State SetHighlights did not apply: %+v", st.Editor().LineBackgrounds)
	}
	if err := tt.Click("复制原文"); err != nil {
		t.Fatal(err)
	}
	if !hasAccessButton(tt.Tester, "已复制原文") {
		t.Fatal("Copy receipt did not appear")
	}
	titleSig.Set("renamed.go")
	tt.Frame()
	if !tt.HasText("renamed.go") {
		t.Fatal("Title signal update did not propagate")
	}
	if !hasAccessButton(tt.Tester, "已复制原文") {
		t.Fatal("live Title update remounted Copy button and cleared active receipt")
	}
}

func TestCodeBlockDynamicOwnerSwitchAndBatchSwap(t *testing.T) {
	var stateA, stateB codeblock.State
	stateA.SetSource("doc A\n")
	stateB.SetSource("doc B\n")
	ownerSig := ui.NewSignal[*codeblock.State](&stateA)
	sourceSig := ui.NewSignal("doc A\n")
	var swapStep int
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.DynamicOn(ownerSig.Get, func(cur *codeblock.State) {
				codeblock.CodeBlock(cur, sourceSig, codeblock.Options{
					Title:    prop.Str("swap.go"),
					Controls: true,
					Height:   140,
				})
			})
			ui.Button("BatchSwap").OnClick(func() {
				// Runs inside a single reactive.Batch so owner and source change atomically.
				swapStep++
				switch swapStep {
				case 1:
					ownerSig.Set(nil)
					sourceSig.Set("isolated nil doc\n")
				case 2:
					ownerSig.Set(&stateB)
					sourceSig.Set("doc B updated\n")
				case 3:
					ownerSig.Set(&stateA)
					sourceSig.Set("doc A\n")
				}
			})
		})
	}, testkit.WithSize(440, 280))
	tt.Frame()

	// Switch to nil owner + new source in the same batch: stateA must not be overwritten.
	tt.MustClick("BatchSwap")
	tt.Frame()
	if stateA.Source() != "doc A\n" {
		t.Fatalf("nil owner fell back to stateA: stateA.Source()=%q", stateA.Source())
	}
	if err := tt.Click("自动换行"); err != nil {
		t.Fatal(err)
	}
	if stateA.Wrap() {
		t.Fatal("toggling wrap on nil owner mutated stateA")
	}

	// Switch nil -> stateB with doc B in the same batch.
	tt.MustClick("BatchSwap")
	tt.Frame()
	if stateB.Source() != "doc B updated\n" || stateA.Source() != "doc A\n" {
		t.Fatalf("batch swap misrouted source: A=%q B=%q", stateA.Source(), stateB.Source())
	}

	// Switch back to stateA: stateA keeps its original wrap=false and source.
	tt.MustClick("BatchSwap")
	tt.Frame()
	if stateA.Wrap() || stateA.Source() != "doc A\n" {
		t.Fatalf("round-trip to stateA polluted state: wrap=%t src=%q", stateA.Wrap(), stateA.Source())
	}
}

func TestCodeBlockZeroFrameAncestorDisableAndOuterCallerLock(t *testing.T) {
	var st codeblock.State
	ancestorDis := ui.NewSignal(false)
	ownDis := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Disabled(ancestorDis.Get).Children(func() {
			codeblock.CodeBlock(&st, "line 1\nline 2\n", codeblock.Options{
				Title:       prop.Str("guard.go"),
				Controls:    true,
				Collapsible: true,
				Copy:        true,
				Height:      120,
			}).Disabled(ownDis)
		})
	}, testkit.WithSize(440, 240))

	// Zero-frame ancestor disable between pointer down and pointer up must block toggle.
	wrapBtn, ok := tt.AccessByRole(ui.RoleButton, "自动换行")
	if !ok {
		t.Fatal("missing wrap button")
	}
	pt := ui.Point{X: wrapBtn.Bounds.X + wrapBtn.Bounds.W/2, Y: wrapBtn.Bounds.Y + wrapBtn.Bounds.H/2}
	tt.PressButton(pt, 0, 1)
	ancestorDis.Set(true)
	// Intentionally no tt.Frame() between ancestor disable and release!
	tt.ReleaseButton(pt, 0)
	if st.Wrap() {
		t.Fatal("zero-frame ancestor disable failed to block wrap button click")
	}
	ancestorDis.Set(false)
	tt.Frame()

	// Caller-chained .Disabled(true) on returned root must stay locked across internal updates.
	var st2 codeblock.State
	title2 := ui.NewSignal("locked.go")
	tt2 := testkit.New(t, func() {
		codeblock.CodeBlock(&st2, "line 1\n", codeblock.Options{
			Title:    title2.Get,
			Controls: true,
			Height:   120,
		}).Disabled(true)
	}, testkit.WithSize(440, 240))
	title2.Set("locked-2.go")
	st2.SetLineNumbers(true)
	tt2.Frame()
	if btn, ok := tt2.AccessByRole(ui.RoleButton, "自动换行"); ok && !btn.Disabled {
		t.Fatal("internal update clobbered caller-chained .Disabled(true)")
	}
}

func TestCodeBlockSiblingSecondaryPressDoesNotTriggerClick(t *testing.T) {
	center := func(t *testing.T, tt *testkit.Harness, label string) ui.Point {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing button %q", label)
		}
		return ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}
	}
	stealPress := func(tt *testkit.Harness, a, b ui.Point, nonPrimary int) {
		tt.PressButton(a, 0, 1)
		tt.PressButton(b, nonPrimary, 1)
		tt.ReleaseButton(b, 0)
		tt.ReleaseButton(b, nonPrimary)
		tt.Frame()
	}

	const rawMixed = "first\r\nsecond\nthird\r\n" +
		"line 04\nline 05\nline 06\nline 07\nline 08\nline 09\nline 10\n" +
		"line 11\nline 12\nline 13\nline 14\nline 15\nline 16\nline 17\n" +
		"line 18\nline 19\nline 20\nline 21\nline 22\nline 23\nline 24\n" +
		"line 25\nline 26\nline 27\nline 28\nline 29\nline 30\n"

	for _, nonPrimary := range []int{1, 2} {
		t.Run(fmt.Sprintf("button_%d", nonPrimary), func(t *testing.T) {
			type targetCase struct {
				name       string
				buttonA    string
				buttonB    string
				setup      func(t *testing.T, tt *testkit.Harness, st *codeblock.State)
				assertStay func(t *testing.T, tt *testkit.Harness, st *codeblock.State)
				assertAct  func(t *testing.T, tt *testkit.Harness, st *codeblock.State)
			}
			cases := []targetCase{
				{
					name:    "copy",
					buttonA: "Soft wrap",
					buttonB: "Copy original source",
					setup: func(t *testing.T, tt *testkit.Harness, _ *codeblock.State) {
						tt.SetClipboard("sentinel-unchanged")
					},
					assertStay: func(t *testing.T, tt *testkit.Harness, st *codeblock.State) {
						if got := tt.Clipboard(); got != "sentinel-unchanged" {
							t.Fatalf("Copy fired under stolen capture: clipboard=%q", got)
						}
						if st.Wrap() {
							t.Fatal("source button Wrap toggled under stolen capture")
						}
					},
					assertAct: func(t *testing.T, tt *testkit.Harness, _ *codeblock.State) {
						if got := tt.Clipboard(); got != rawMixed {
							t.Fatalf("normal Copy did not preserve exact raw mixed newlines: got=%q", got)
						}
					},
				},
				{
					name:    "find_closed",
					buttonA: "Soft wrap",
					buttonB: "Find in code",
					assertStay: func(t *testing.T, tt *testkit.Harness, _ *codeblock.State) {
						if _, open := tt.Find("Find text"); open {
							t.Fatal("Find opened under stolen capture")
						}
					},
					assertAct: func(t *testing.T, tt *testkit.Harness, _ *codeblock.State) {
						if _, open := tt.Find("Find text"); !open {
							t.Fatal("normal Find click did not open find bar")
						}
					},
				},
				{
					name:    "find_open",
					buttonA: "Soft wrap",
					buttonB: "Find in code",
					setup: func(t *testing.T, tt *testkit.Harness, _ *codeblock.State) {
						if err := tt.Click("Find in code"); err != nil {
							t.Fatal(err)
						}
						if _, open := tt.Find("Find text"); !open {
							t.Fatal("precondition: find bar did not open")
						}
					},
					assertStay: func(t *testing.T, tt *testkit.Harness, _ *codeblock.State) {
						if _, open := tt.Find("Find text"); !open {
							t.Fatal("open Find bar closed under stolen capture")
						}
					},
					assertAct: func(t *testing.T, tt *testkit.Harness, _ *codeblock.State) {
						if _, open := tt.Find("Find text"); open {
							t.Fatal("normal Find click did not close open find bar")
						}
					},
				},
				{
					name:    "wrap",
					buttonA: "Line numbers",
					buttonB: "Soft wrap",
					assertStay: func(t *testing.T, _ *testkit.Harness, st *codeblock.State) {
						if st.Wrap() || st.LineNumbers() {
							t.Fatalf("stolen capture toggled wrap=%t numbers=%t", st.Wrap(), st.LineNumbers())
						}
					},
					assertAct: func(t *testing.T, _ *testkit.Harness, st *codeblock.State) {
						if !st.Wrap() {
							t.Fatal("normal Wrap click did not enable wrap")
						}
					},
				},
				{
					name:    "line_numbers",
					buttonA: "Soft wrap",
					buttonB: "Line numbers",
					assertStay: func(t *testing.T, _ *testkit.Harness, st *codeblock.State) {
						if st.LineNumbers() || st.Wrap() {
							t.Fatalf("stolen capture toggled wrap=%t numbers=%t", st.Wrap(), st.LineNumbers())
						}
					},
					assertAct: func(t *testing.T, _ *testkit.Harness, st *codeblock.State) {
						if !st.LineNumbers() {
							t.Fatal("normal LineNumbers click did not enable line numbers")
						}
					},
				},
				{
					name:    "collapse",
					buttonA: "Soft wrap",
					buttonB: "Collapse code",
					assertStay: func(t *testing.T, _ *testkit.Harness, st *codeblock.State) {
						if st.Collapsed() || st.Wrap() {
							t.Fatalf("stolen capture toggled collapsed=%t wrap=%t", st.Collapsed(), st.Wrap())
						}
					},
					assertAct: func(t *testing.T, _ *testkit.Harness, st *codeblock.State) {
						if !st.Collapsed() {
							t.Fatal("normal Collapse click did not collapse block")
						}
					},
				},
				{
					name:    "jump_latest",
					buttonA: "Soft wrap",
					buttonB: "Latest output",
					setup: func(t *testing.T, tt *testkit.Harness, st *codeblock.State) {
						st.Editor().SetScrollY(0)
						tt.Frame()
						tt.Frame()
						if _, ok := tt.AccessByRole(ui.RoleButton, "Latest output"); !ok {
							t.Fatal("precondition: Latest output button not visible after scrolling away from end")
						}
					},
					assertStay: func(t *testing.T, _ *testkit.Harness, st *codeblock.State) {
						if st.Editor().ScrollY() > 1 {
							t.Fatalf("Latest output scrolled under stolen capture: scrollY=%v", st.Editor().ScrollY())
						}
					},
					assertAct: func(t *testing.T, tt *testkit.Harness, st *codeblock.State) {
						tt.Frame()
						if st.Editor().ScrollY() <= 0 {
							t.Fatalf("normal Latest output click did not scroll to end: scrollY=%v", st.Editor().ScrollY())
						}
					},
				},
			}

			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					var st codeblock.State
					tt := testkit.New(t, func() {
						codeblock.CodeBlock(&st, rawMixed, codeblock.Options{
							Title:        prop.Str("sec.go"),
							Controls:     true,
							Copy:         true,
							Collapsible:  true,
							FollowOutput: prop.True,
							Height:       120,
						})
					}, testkit.WithSize(560, 260))
					tt.SetLocale("en")
					tt.Frame()
					if tc.setup != nil {
						tc.setup(t, tt, &st)
					}
					ptA := center(t, tt, tc.buttonA)
					ptB := center(t, tt, tc.buttonB)
					stealPress(tt, ptA, ptB, nonPrimary)
					tc.assertStay(t, tt, &st)

					// Verify a normal primary click on B still activates cleanly afterward.
					if err := tt.Click(tc.buttonB); err != nil {
						t.Fatalf("normal click %q failed: %v", tc.buttonB, err)
					}
					tc.assertAct(t, tt, &st)
				})
			}
		})
	}
}

func TestCodeBlockFindAndCopyZeroFrameAncestorDisableAndDelayedRebind(t *testing.T) {
	for _, initiallyOpen := range []bool{false, true} {
		t.Run(fmt.Sprintf("find_open_%t", initiallyOpen), func(t *testing.T) {
			var st codeblock.State
			ancDis := ui.NewSignal(false)
			controlsSig := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(520)).Disabled(ancDis).Children(func() {
					ui.DynamicOn(controlsSig.Get, func(controls bool) {
						codeblock.CodeBlock(&st, "alpha\r\nbeta\ngamma\r\n", codeblock.Options{
							Title:    prop.Str("rebind.go"),
							Controls: controls,
							Copy:     true,
							Height:   140,
						})
					})
				})
			}, testkit.WithSize(560, 260))
			tt.SetLocale("en")
			tt.Frame()

			// Enable Controls dynamically so Find is bound via the delayed c.Post(bindPanelsToFind) path.
			controlsSig.Set(true)
			tt.Frame()
			tt.Frame()

			if initiallyOpen {
				if err := tt.Click("Find in code"); err != nil {
					t.Fatal(err)
				}
				if _, open := tt.Find("Find text"); !open {
					t.Fatal("precondition: find bar did not open")
				}
			}

			findInfo, ok := tt.AccessByRole(ui.RoleButton, "Find in code")
			if !ok {
				t.Fatal("missing Find button after delayed rebind")
			}
			findPt := ui.Point{X: findInfo.Bounds.X + findInfo.Bounds.W/2, Y: findInfo.Bounds.Y + findInfo.Bounds.H/2}
			tt.PressButton(findPt, 0, 1)
			ancDis.Set(true) // Zero-frame disable before release.
			tt.ReleaseButton(findPt, 0)
			tt.Frame()
			_, openNow := tt.Find("Find text")
			if openNow != initiallyOpen {
				t.Fatalf("zero-frame ancestor disable allowed Find toggle: open=%t want %t", openNow, initiallyOpen)
			}

			// Re-enable and verify Copy is also blocked by zero-frame ancestor disable.
			ancDis.Set(false)
			tt.Frame()
			tt.SetClipboard("keep-sentinel")
			copyInfo, ok := tt.AccessByRole(ui.RoleButton, "Copy original source")
			if !ok {
				t.Fatal("missing Copy button")
			}
			copyPt := ui.Point{X: copyInfo.Bounds.X + copyInfo.Bounds.W/2, Y: copyInfo.Bounds.Y + copyInfo.Bounds.H/2}
			tt.PressButton(copyPt, 0, 1)
			ancDis.Set(true)
			tt.ReleaseButton(copyPt, 0)
			tt.Frame()
			if got := tt.Clipboard(); got != "keep-sentinel" {
				t.Fatalf("zero-frame ancestor disable allowed Copy: clipboard=%q", got)
			}

			// Verify secondary/middle steal also fails on delayed-rebound Find.
			ancDis.Set(false)
			tt.Frame()
			wrapInfo, ok := tt.AccessByRole(ui.RoleButton, "Soft wrap")
			if !ok {
				t.Fatal("missing Wrap button")
			}
			wrapPt := ui.Point{X: wrapInfo.Bounds.X + wrapInfo.Bounds.W/2, Y: wrapInfo.Bounds.Y + wrapInfo.Bounds.H/2}
			for _, btn := range []int{1, 2} {
				tt.PressButton(wrapPt, 0, 1)
				tt.PressButton(findPt, btn, 1)
				tt.ReleaseButton(findPt, 0)
				tt.ReleaseButton(findPt, btn)
				tt.Frame()
				_, openAfter := tt.Find("Find text")
				if openAfter != initiallyOpen {
					t.Fatalf("delayed-rebound Find toggled under button %d steal: open=%t want %t", btn, openAfter, initiallyOpen)
				}
			}
		})
	}
}

func TestCodeBlockFollowOutputScrollUpWithoutAppendShowsJumpLatest(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 80; i++ {
		fmt.Fprintf(&b, "line %02d: %s\n", i, strings.Repeat("word ", 14))
	}
	longText := b.String()

	for _, wrap := range []bool{false, true} {
		t.Run(fmt.Sprintf("wrap_%t", wrap), func(t *testing.T) {
			var st codeblock.State
			st.SetWrap(wrap)
			tt := testkit.New(t, func() {
				codeblock.CodeBlock(&st, longText, codeblock.Options{
					Title:        prop.Str("stream.log"),
					Controls:     true,
					FollowOutput: prop.True,
					Height:       140,
				})
			}, testkit.WithSize(460, 260))
			tt.SetLocale("en")
			// Drain initial layout + wrap metric sampling Posts so we start settled at the end.
			tt.SettleFrames(4)
			endY := st.Editor().ScrollY()
			if endY <= 0 {
				t.Fatalf("expected FollowOutput to start at bottom, scrollY=%v", endY)
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Latest output"); ok {
				t.Fatal("Latest output should be hidden while at end")
			}

			// Scroll back to mid-document WITHOUT appending any new content.
			midY := endY / 2
			st.Editor().SetScrollY(midY)
			tt.Frame()
			tt.Frame() // Drain scroll probe Post.
			if _, ok := tt.AccessByRole(ui.RoleButton, "Latest output"); !ok {
				t.Fatalf("Latest output remained hidden after scrolling back to %v (end=%v, wrap=%t)", midY, endY, wrap)
			}

			// Click Latest output and verify it scrolls back to the bottom and hides again.
			if err := tt.Click("Latest output"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Frame()
			if st.Editor().ScrollY() < endY-2 {
				t.Fatalf("Latest output did not return to end: got=%v want>=%v", st.Editor().ScrollY(), endY-2)
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Latest output"); ok {
				t.Fatal("Latest output stayed visible after returning to end")
			}
		})
	}
}

func TestCodeBlockMixedNewlineToolbarCopyAndSelectedSourceExactBytes(t *testing.T) {
	const mixed = "alpha\r\nbeta\ngamma\r\ndelta"
	var st codeblock.State
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, mixed, codeblock.Options{
			Title:  prop.Str("mixed.txt"),
			Copy:   true,
			Height: 140,
		})
	}, testkit.WithSize(460, 240))
	tt.SetLocale("en")
	tt.Frame()

	// Full toolbar copy must write exact original bytes (both CRLF and LF intact).
	if err := tt.Click("Copy original source"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != mixed {
		t.Fatalf("toolbar copy = %q, want exact %q", got, mixed)
	}

	// SelectedSource must also preserve exact mixed original newlines across spans.
	st.Select(0, len("alpha\r\nbeta\ngamma\r\n"))
	if got := st.SelectedSource(); got != "alpha\r\nbeta\ngamma\r\n" {
		t.Fatalf("SelectedSource = %q, want %q", got, "alpha\r\nbeta\ngamma\r\n")
	}
}

func TestCodeBlockSymbolicCustomThemeResolvesConcreteAcrossAllEntryPoints(t *testing.T) {
	lightApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	darkApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	lightTok := lightApp.Tokens()
	darkTok := darkApp.Tokens()

	wideLight := s.P3(0.55, 1.0, 0.55)
	wideDark := s.P3(0.0, 0.32, 0.0)
	if !wideLight.IsWide() || !wideDark.IsWide() {
		t.Fatalf("precondition: expected Display P3 colors outside sRGB: light=%t dark=%t", wideLight.IsWide(), wideDark.IsWide())
	}

	for _, parentCase := range []struct {
		name string
		app  *theme.Appearance
		tok  theme.Tokens
		dark bool
	}{
		{"light", lightApp, lightTok, false},
		{"dark", darkApp, darkTok, true},
	} {
		t.Run(parentCase.name, func(t *testing.T) {
			type symCase struct {
				name     string
				custom   *editor.Theme
				wantBg   s.Color
				wantText s.Color
				wantDark bool
				wantWide bool
			}
			cases := []symCase{
				{
					name:     "palette_same",
					custom:   &editor.Theme{Background: s.Palette.Background, Text: s.Palette.Text},
					wantBg:   parentCase.app.Theme.Background,
					wantText: parentCase.app.Theme.Text,
					wantDark: parentCase.dark,
				},
				{
					name:     "palette_inverted",
					custom:   &editor.Theme{Background: s.Palette.Text, Text: s.Palette.Background},
					wantBg:   parentCase.app.Theme.Text,
					wantText: parentCase.app.Theme.Background,
					wantDark: !parentCase.dark,
				},
				{
					name:     "light_dark_wide",
					custom:   &editor.Theme{Background: s.LightDark(wideLight, wideDark), Text: s.Palette.Text},
					wantBg:   map[bool]s.Color{false: wideLight, true: wideDark}[parentCase.dark],
					wantText: parentCase.app.Theme.Text,
					wantDark: parentCase.dark,
					wantWide: true,
				},
			}

			for _, sc := range cases {
				t.Run(sc.name, func(t *testing.T) {
					origBg, origText := sc.custom.Background, sc.custom.Text

					// 1. ResolveFor
					var stFor codeblock.AppearanceState
					appFor, edFor := stFor.ResolveFor(&parentCase.tok, codeblock.CodeStyleMila, codeblock.CodeColorAuto, sc.custom)
					// 2. ResolveAppearance
					var stApp codeblock.AppearanceState
					appExp, edExp := stApp.ResolveAppearance(*parentCase.app, codeblock.CodeStyleMila, codeblock.CodeColorAuto, sc.custom)
					// 3. Resolve inside window-adopted theme + rendered CodeBlock
					var stRes codeblock.AppearanceState
					var appRes theme.Appearance
					var edRes *editor.Theme
					var cbState codeblock.State
					customSig := ui.NewSignalFunc(sc.custom, nil)
					customRev := ui.NewSignal(0)
					tt := testkit.New(t, func() {
						ui.Effect(func() {
							appRes, edRes = stRes.Resolve(codeblock.CodeStyleMila, codeblock.CodeColorAuto, customSig.Get())
						})
						ui.DynamicOn(customRev.Get, func(int) {
							codeblock.CodeBlock(&cbState, "let x = 1;\n", codeblock.Options{
								Title:    prop.Str("sym.ts"),
								Language: prop.Str("typescript"),
								Controls: true,
								Theme:    sc.custom,
								Height:   120,
							})
						})
					}, testkit.WithSize(460, 220), testkit.WithMode(parentCase.app.Options.Mode))
					tt.Frame()

					// Caller theme must NEVER be mutated.
					if sc.custom.Background != origBg || sc.custom.Text != origText {
						t.Fatal("Resolve mutated caller's symbolic *editor.Theme")
					}

					for label, got := range map[string]struct {
						face *ui.Theme
						ed   *editor.Theme
					}{
						"ResolveFor":        {appFor.Theme, edFor},
						"ResolveAppearance": {appExp.Theme, edExp},
						"Resolve":           {appRes.Theme, edRes},
						"CodeBlock":         {cbState.ResolvedTheme(), cbState.Editor().Theme},
					} {
						if got.face.Background.Themed() || got.face.Text.Themed() {
							t.Fatalf("%s left symbolic color in resolved face: bg=%+v text=%+v", label, got.face.Background, got.face.Text)
						}
						if got.face.Background != sc.wantBg || got.face.Text != sc.wantText || got.face.Dark != sc.wantDark {
							t.Fatalf("%s face mismatch: got bg=%+v text=%+v dark=%t, want bg=%+v text=%+v dark=%t",
								label, got.face.Background, got.face.Text, got.face.Dark, sc.wantBg, sc.wantText, sc.wantDark)
						}
						if got.ed.Background.Themed() || got.ed.Text.Themed() {
							t.Fatalf("%s left symbolic color in resolved editor theme", label)
						}
						if got.ed.Background != sc.wantBg || got.ed.Text != sc.wantText {
							t.Fatalf("%s editor theme mismatch: got bg=%+v text=%+v, want bg=%+v text=%+v",
								label, got.ed.Background, got.ed.Text, sc.wantBg, sc.wantText)
						}
						if sc.wantWide && (!got.face.Background.IsWide() || !got.ed.Background.IsWide()) {
							t.Fatalf("%s stripped wide-gamut identity from symbolic color", label)
						}
					}

					// Switch parent theme light <-> dark and verify reactive re-resolution.
					otherMode := theme.AppearanceDark
					otherApp := darkApp
					if parentCase.dark {
						otherMode = theme.AppearanceLight
						otherApp = lightApp
					}
					tt.SetMode(otherMode)
					tt.Frame()
					tt.Frame()
					wantSwitchedBg := otherApp.Theme.Resolve(origBg)
					if cbState.ResolvedTheme().Background != wantSwitchedBg || appRes.Theme.Background != wantSwitchedBg {
						t.Fatalf("switching parent theme did not re-resolve symbolic bg: cb=%+v res=%+v want=%+v",
							cbState.ResolvedTheme().Background, appRes.Theme.Background, wantSwitchedBg)
					}

					// In-place replace with concrete colors and verify immediate propagation and unchanged pointer.
					concreteBg := s.RGB(18, 24, 38)
					concreteText := s.RGB(230, 236, 245)
					sc.custom.Background = concreteBg
					sc.custom.Text = concreteText
					customSig.Notify()
					customRev.Set(customRev.Peek() + 1)
					tt.Frame()
					if cbState.ResolvedTheme().Background != concreteBg || cbState.ResolvedTheme().Text != concreteText || !cbState.ResolvedTheme().Dark || cbState.Editor().Theme != sc.custom {
						t.Fatalf("in-place concrete replacement failed: bg=%+v text=%+v dark=%t samePtr=%t",
							cbState.ResolvedTheme().Background, cbState.ResolvedTheme().Text, cbState.ResolvedTheme().Dark, cbState.Editor().Theme == sc.custom)
					}
					sc.custom.Background = origBg
					sc.custom.Text = origText
				})
			}
		})
	}
}

func TestCodeBlockDynamicNativeThemedVsWithAppearanceResolveContract(t *testing.T) {
	// 1. Bare ui.Themed: CodeBlock updates via its paint probe + ResolveFor, while a
	// standalone consumer calling AppearanceState.Resolve tracks theme.TokensOf (mount-time
	// inheritance under bare ui.Themed).
	var cbThemed codeblock.State
	var resThemed codeblock.AppearanceState
	var directDarkThemed bool
	lightTheme := theme.Theme(false)
	darkTheme := theme.Theme(true)
	activeTheme := ui.NewSignal(lightTheme)
	ttThemed := testkit.New(t, func() {
		ui.Themed(activeTheme.Get).Style(s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ui.Effect(func() {
					app, _ := resThemed.Resolve(codeblock.CodeStyleMila, codeblock.CodeColorAuto, nil)
					directDarkThemed = app.Theme.Dark
				})
				codeblock.CodeBlock(&cbThemed, "package p\n", codeblock.Options{Title: prop.Str("themed.go"), Language: prop.Str("go"), Height: 120})
			})
		})
	}, testkit.WithSize(420, 200), testkit.WithoutTheme())
	if cbThemed.ResolvedTheme().Dark || directDarkThemed {
		t.Fatal("expected initial light resolved theme under bare ui.Themed")
	}
	activeTheme.Set(darkTheme)
	ttThemed.Frame()
	ttThemed.Frame()
	if !cbThemed.ResolvedTheme().Dark {
		t.Fatal("dynamic ui.Themed switch to dark did not reach CodeBlock")
	}
	if directDarkThemed {
		t.Fatal("bare ui.Themed unexpectedly mutated theme.TokensOf; update Resolve contract docs if SDK changed")
	}

	// 2. theme.WithAppearance: both CodeBlock and a consumer capturing theme.TokensOf()
	// at mount for ResolveFor update reactively on subtree appearance switches.
	var cbApp codeblock.State
	var resApp codeblock.AppearanceState
	var directDarkApp bool
	lightApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	darkApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	activeApp := ui.NewSignal(lightApp)
	ttApp := testkit.New(t, func() {
		theme.WithAppearance(activeApp, func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				scopedTok := theme.TokensOf()
				ui.Effect(func() {
					app, _ := resApp.ResolveFor(scopedTok.Get(), codeblock.CodeStyleMila, codeblock.CodeColorAuto, nil)
					directDarkApp = app.Theme.Dark
				})
				codeblock.CodeBlock(&cbApp, "package p\n", codeblock.Options{Title: prop.Str("app.go"), Language: prop.Str("go"), Height: 120})
			})
		})
	}, testkit.WithSize(420, 200))
	if cbApp.ResolvedTheme().Dark || directDarkApp {
		t.Fatal("expected initial light resolved theme under WithAppearance")
	}
	activeApp.Set(darkApp)
	ttApp.Frame()
	ttApp.Frame()
	if !cbApp.ResolvedTheme().Dark || !directDarkApp {
		t.Fatalf("WithAppearance switch did not update both CodeBlock (%t) and ResolveFor(TokensOf()) (%t)", cbApp.ResolvedTheme().Dark, directDarkApp)
	}

	// 3. Window-level theme.Adopt: both CodeBlock and direct AppearanceState.Resolve update reactively.
	var cbAdopt codeblock.State
	var resAdopt codeblock.AppearanceState
	var directDarkAdopt bool
	ttAdopt := testkit.New(t, func() {
		ui.Effect(func() {
			app, _ := resAdopt.Resolve(codeblock.CodeStyleMila, codeblock.CodeColorAuto, nil)
			directDarkAdopt = app.Theme.Dark
		})
		codeblock.CodeBlock(&cbAdopt, "package p\n", codeblock.Options{Title: prop.Str("adopt.go"), Language: prop.Str("go"), Height: 120})
	}, testkit.WithSize(420, 200), testkit.WithMode(theme.AppearanceLight))
	if cbAdopt.ResolvedTheme().Dark || directDarkAdopt {
		t.Fatal("expected initial light resolved theme under window adoption")
	}
	ttAdopt.SetMode(theme.AppearanceDark)
	ttAdopt.Frame()
	if !cbAdopt.ResolvedTheme().Dark || !directDarkAdopt {
		t.Fatalf("window adoption switch did not update both CodeBlock (%t) and Resolve (%t)", cbAdopt.ResolvedTheme().Dark, directDarkAdopt)
	}
}

func TestCodeBlockSteadyStateZeroWorkAndNoIdleTimers(t *testing.T) {
	var st codeblock.State
	st.SetLineNumbers(true)
	source := strings.Repeat("const v = 1;\n", 100)
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, source, codeblock.Options{
			Title:      prop.Str("steady.ts"),
			Language:   prop.Str("typescript"),
			Controls:   true,
			Copy:       true,
			Height:     160,
			Highlights: []codeblock.CodeLineRange{{First: 2, Last: 4}},
		})
	}, testkit.WithSize(440, 260))

	st.ScrollTo(30)
	tt.Frame()
	tt.Advance(theme.DurationSlow + 1200*time.Millisecond)
	if tt.Timers() != 0 || tt.MotionPending() {
		t.Fatalf("settled pulse left pending work: anim=%t req=%t timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
	}
	// Advance well past any plausible timer window (2 seconds) to verify zero idle timers or churn.
	tt.AssertBudget("settled steady state", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		tt.Advance(2 * time.Second)
	})
	if tt.Timers() != 0 {
		t.Fatalf("idle steady state spawned timers: %d", tt.Timers())
	}
}

func TestCodeBlockPulseZeroTimersAcrossHoldFadeDisableHideAndUnmount(t *testing.T) {
	assertStoppedImmediately := func(t *testing.T, tt *testkit.Harness, phase string) {
		t.Helper()
		if tt.Timers() != 0 || tt.MotionPending() {
			t.Fatalf("%s left immediate pending work: anim=%t req=%t timers=%d", phase, tt.Animating(), tt.FrameRequested(), tt.Timers())
		}
		tt.Frame()
		if tt.Timers() != 0 || tt.MotionPending() {
			t.Fatalf("%s re-armed work on next frame: anim=%t req=%t timers=%d", phase, tt.Animating(), tt.FrameRequested(), tt.Timers())
		}
	}

	source := strings.Repeat("const v = 1;\n", 100)

	// 1. Hold phase -> disable, window hide, unmount (immediate Timers()==0 check).
	for _, stopKind := range []string{"disable", "window_hide", "unmount"} {
		t.Run("hold/"+stopKind, func(t *testing.T) {
			var st codeblock.State
			dis := ui.NewSignal(false)
			mounted := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				ui.Show(mounted.Get, func() {
					codeblock.CodeBlock(&st, source, codeblock.Options{
						HideHeader: true,
						Height:     160,
					}).Disabled(dis)
				})
			}, testkit.WithSize(400, 200))

			st.ScrollTo(40)
			tt.Frame()
			if tt.Timers() == 0 {
				t.Fatal("precondition: expected active hold-phase timer immediately after ScrollTo")
			}
			switch stopKind {
			case "disable":
				dis.Set(true)
				tt.Frame()
			case "window_hide":
				tt.SetWindowHidden(true)
			case "unmount":
				mounted.Set(false)
				tt.Frame()
			}
			assertStoppedImmediately(t, tt, "hold/"+stopKind)
		})
	}

	// 2. Fade phase -> disable, window blur, window hide, unmount (immediate Timers()==0 + no frame loop).
	for _, stopKind := range []string{"disable", "window_inactive", "window_hide", "unmount"} {
		t.Run("fade/"+stopKind, func(t *testing.T) {
			var st codeblock.State
			dis := ui.NewSignal(false)
			mounted := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				ui.Show(mounted.Get, func() {
					codeblock.CodeBlock(&st, source, codeblock.Options{
						HideHeader: true,
						Height:     160,
					}).Disabled(dis)
				})
			}, testkit.WithSize(400, 200))

			st.ScrollTo(50)
			tt.Frame()
			tt.Advance(theme.DurationSlow + 50*time.Millisecond)
			if !tt.Animating() && !tt.FrameRequested() {
				t.Fatal("precondition: expected active fade-phase animation frame")
			}
			switch stopKind {
			case "disable":
				dis.Set(true)
				tt.Frame()
			case "window_inactive":
				tt.SetWindowActive(false)
				tt.Frame()
			case "window_hide":
				tt.SetWindowHidden(true)
			case "unmount":
				mounted.Set(false)
				tt.Frame()
			}
			assertStoppedImmediately(t, tt, "fade/"+stopKind)
		})
	}
}

func TestCodeBlockDisabledContract(t *testing.T) {
	var st *codeblock.State
	var fires int
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			st = &codeblock.State{}
			fires = 0
			ui.Watch(st.Wrap, func(next, prev bool) {
				if next != prev {
					fires++
				}
			})
			return codeblock.CodeBlock(st, "package main\nfunc main() {}\n", codeblock.Options{
				Title:       prop.Str("contract.go"),
				Label:       prop.Str("contract-code"),
				Language:    prop.Str("go"),
				Controls:    true,
				Copy:        true,
				Collapsible: true,
				Height:      140,
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			st.SetLineNumbers(!st.LineNumbers())
			if st.LineNumbers() {
				st.SetColorMode(codeblock.CodeColorDark)
			} else {
				st.SetColorMode(codeblock.CodeColorLight)
			}
			h.Frame()
		},
		Trigger: func(h *testkit.Harness) {
			if btn, ok := h.AccessByRole(ui.RoleButton, "自动换行"); ok {
				h.ClickAt(testkit.AccessCenter(btn))
			} else if btn, ok := h.AccessByRole(ui.RoleButton, "Soft wrap"); ok {
				h.ClickAt(testkit.AccessCenter(btn))
			}
		},
		Fires: func() int { return fires },
	})
}
