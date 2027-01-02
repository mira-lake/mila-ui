package codeblock_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func numberedLines(n int) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "line %02d alpha beta gamma delta\n", i)
	}
	return b.String()
}

func TestCodeBlockPanelHeldEscapeDoesNotLeakToDialog(t *testing.T) {
	for _, tc := range []string{"find-field", "find-match-case", "gotoline-field"} {
		t.Run(tc, func(t *testing.T) {
			open := ui.NewSignal(true)
			var st codeblock.State
			src := numberedLines(30)

			h := testkit.New(t, func() {
				surface.Dialog(open, surface.DialogOptions{
					Title: prop.Str("Preview"),
				}, func() {
					codeblock.CodeBlock(&st, src, codeblock.Options{
						Title:    prop.Str("sample.go"),
						Label:    prop.Str("Code"),
						Controls: true,
						Height:   200,
					})
				}, nil, nil)
			}, testkit.WithSize(640, 420), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			h.MustFocus("Code")
			switch tc {
			case "find-field":
				h.Key(ui.Cmd, ui.KeyF)
				h.Frame()
				if !h.Focused("Find text") {
					t.Fatal("Find text field did not focus")
				}
			case "find-match-case":
				h.Key(ui.Cmd, ui.KeyF)
				h.Frame()
				h.MustFocus("Match case")
				h.Frame()
			case "gotoline-field":
				h.Key(ui.Ctrl, ui.KeyG)
				h.Frame()
				if !h.Focused("Go to line") {
					t.Fatal("Go to line field did not focus")
				}
			}

			h.KeyPress(0, ui.KeyEscape)
			h.Frame()
			if !open.Peek() {
				t.Fatalf("%s: first Escape closed enclosing Dialog", tc)
			}
			if _, ok := h.Find("Find text"); ok {
				t.Fatalf("%s: Find text stayed open after first Escape", tc)
			}
			if _, ok := h.Find("Go to line"); ok {
				t.Fatalf("%s: Go to line stayed open after first Escape", tc)
			}
			if !h.Focused("Code") {
				t.Fatalf("%s: focus did not return to Code after first Escape", tc)
			}
			h.Advance(200 * time.Millisecond)
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
			h.Frame()
			if !open.Peek() {
				t.Fatalf("%s: held Escape repeat after closing panel leaked and closed enclosing Dialog", tc)
			}

			// Clear any selection left from find, then confirm a fresh Escape closes the Dialog.
			st.Editor().Select(0, 0)
			h.Frame()
			h.Key(0, ui.KeyEscape)
			h.Frame()
			if open.Peek() {
				t.Fatalf("%s: fresh Escape when panels are closed did not close enclosing Dialog", tc)
			}
		})
	}
}

func TestCodeBlockLatestUnmountHandsOffFocus(t *testing.T) {
	for _, tc := range []string{"disable-follow", "scroll-to-bottom", "disable-follow-collapsed", "preserves-external"} {
		t.Run(tc, func(t *testing.T) {
			var c *ui.Context
			var st codeblock.State
			var outside ui.Element
			follow := ui.NewSignal(true)
			src := ui.NewSignal(numberedLines(60))

			h := testkit.New(t, func() {
				c = ui.Current()
				ui.Column().Style(s.Width(520), s.Padding(12), s.Gap(8)).Children(func() {
					codeblock.CodeBlock(&st, src, codeblock.Options{
						Title:        prop.Str("log.txt"),
						Label:        prop.Str("Log"),
						Controls:     true,
						Collapsible:  true,
						FollowOutput: follow.Get,
						Height:       140,
					})
					outside = ui.Button("Outside")
				})
			}, testkit.WithSize(580, 320), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(3)

			// Scroll up so Latest output appears.
			st.Editor().SetScrollY(0)
			h.SettleFrames(3)
			if _, ok := h.AccessByRole(ui.RoleButton, "Latest output"); !ok {
				t.Fatal("Latest output button did not appear after scrolling up")
			}

			if tc == "preserves-external" {
				outside.Focus()
				h.Frame()
				follow.Set(false)
				h.SettleFrames(3)
				if !outside.Focused() {
					t.Fatal("Latest unmount stole unrelated external focus")
				}
				return
			}

			if tc == "disable-follow-collapsed" {
				st.SetCollapsed(true)
				h.SettleFrames(2)
			}

			h.MustFocus("Latest output")
			if !h.Focused("Latest output") {
				t.Fatal("Latest output did not receive focus")
			}

			switch tc {
			case "disable-follow", "disable-follow-collapsed":
				follow.Set(false)
			case "scroll-to-bottom":
				st.Editor().SetScrollY(1e6)
			}
			h.SettleFrames(3)

			if _, ok := h.AccessByRole(ui.RoleButton, "Latest output"); ok {
				t.Fatalf("%s: Latest output button did not unmount", tc)
			}
			if !c.Root().FocusWithin() {
				t.Fatalf("%s: Latest unmount dropped window focus", tc)
			}
			if tc == "disable-follow-collapsed" {
				if !h.Focused("Expand code") {
					t.Fatalf("%s: expected focus on Expand code when collapsed", tc)
				}
			} else if !h.Focused("Log") {
				t.Fatalf("%s: expected focus on code viewport when expanded", tc)
			}
		})
	}
}

func TestCodeBlockFocusHandoffsPreserveOuterScroll(t *testing.T) {
	t.Run("host-collapse", func(t *testing.T) {
		var st codeblock.State
		scroll := ui.NewScrollState()

		h := testkit.New(t, func() {
			ui.ScrollView().TrackScroll(scroll).Style(s.Width(500), s.Height(140)).Children(func() {
				ui.Box().Style(s.Height(260), s.NoShrink(true))
				codeblock.CodeBlock(&st, numberedLines(10), codeblock.Options{
					Title:       prop.Str("a.go"),
					Label:       prop.Str("Code"),
					Collapsible: true,
					Controls:    true,
					Height:      120,
				})
				ui.Box().Style(s.Height(200), s.NoShrink(true))
			})
		}, testkit.WithSize(540, 180), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		h.MustFocus("Code")
		scroll.ScrollTo(0, 0)
		h.Frame()
		beforeY := scroll.Y()
		st.SetCollapsed(true)
		h.Frame()
		if !h.Focused("Expand code") {
			t.Fatal("host collapse did not hand focus to Expand code")
		}
		if got := scroll.Y(); got != beforeY {
			t.Fatalf("host collapse scrolled outer ScrollView from %v to %v", beforeY, got)
		}
	})

	t.Run("latest-expanded-and-collapsed", func(t *testing.T) {
		for _, collapsed := range []bool{false, true} {
			name := "expanded"
			if collapsed {
				name = "collapsed"
			}
			t.Run(name, func(t *testing.T) {
				var st codeblock.State
				scroll := ui.NewScrollState()
				src := ui.NewSignal(numberedLines(60))

				h := testkit.New(t, func() {
					ui.ScrollView().TrackScroll(scroll).Style(s.Width(500), s.Height(140)).Children(func() {
						ui.Box().Style(s.Height(260), s.NoShrink(true))
						codeblock.CodeBlock(&st, src, codeblock.Options{
							Title:        prop.Str("log.txt"),
							Label:        prop.Str("Log"),
							Collapsible:  true,
							Controls:     true,
							FollowOutput: prop.True,
							Height:       120,
						})
						ui.Box().Style(s.Height(200), s.NoShrink(true))
					})
				}, testkit.WithSize(540, 180), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.SettleFrames(3)

				// Bring CodeBlock into view so Latest output mounts after scrolling up.
				scroll.ScrollTo(0, 260)
				h.SettleFrames(3)
				st.Editor().SetScrollY(0)
				h.SettleFrames(3)
				if collapsed {
					st.SetCollapsed(true)
					h.SettleFrames(2)
				}

				h.MustFocus("Latest output")
				scroll.ScrollTo(0, 0)
				h.Frame()
				beforeY := scroll.Y()

				h.Key(0, ui.KeyEnter)
				h.SettleFrames(3)
				if got := scroll.Y(); got != beforeY {
					t.Fatalf("Latest output (%s) scrolled outer ScrollView from %v to %v", name, beforeY, got)
				}
			})
		}
	})
}

func TestCodeBlockHeaderToolsIgnoreHeldEnterRepeat(t *testing.T) {
	t.Run("header-toggles", func(t *testing.T) {
		var st codeblock.State
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(520), s.Padding(12)).Children(func() {
				codeblock.CodeBlock(&st, numberedLines(10), codeblock.Options{
					Title:       prop.Str("a.go"),
					Label:       prop.Str("Code"),
					Controls:    true,
					Collapsible: true,
					Height:      140,
				})
			})
		}, testkit.WithSize(560, 260), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Soft wrap")
		h.KeyPress(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		h.Frame()
		if !st.Wrap() {
			t.Fatal("held Enter repeat toggled Soft wrap back to false")
		}

		h.MustFocus("Line numbers")
		h.KeyPress(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		h.Frame()
		if !st.LineNumbers() {
			t.Fatal("held Enter repeat toggled Line numbers back to false")
		}

		h.MustFocus("Collapse code")
		h.KeyPress(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		h.Frame()
		if !st.Collapsed() {
			t.Fatal("held Enter repeat toggled Collapse code back to expanded")
		}
	})

	t.Run("latest-collapsed-does-not-leak-repeat-enter-to-collapse", func(t *testing.T) {
		var st codeblock.State
		src := ui.NewSignal(numberedLines(60))

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(520), s.Padding(12)).Children(func() {
				codeblock.CodeBlock(&st, src, codeblock.Options{
					Title:        prop.Str("log.txt"),
					Label:        prop.Str("Log"),
					Controls:     true,
					Collapsible:  true,
					FollowOutput: prop.True,
					Height:       140,
				})
			})
		}, testkit.WithSize(560, 260), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(3)

		st.Editor().SetScrollY(0)
		h.SettleFrames(3)
		st.SetCollapsed(true)
		h.SettleFrames(2)

		h.MustFocus("Latest output")
		h.KeyPress(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		h.SettleFrames(3)

		if !st.Collapsed() {
			t.Fatal("held Enter on Latest output while collapsed leaked repeat Enter into Expand code and expanded the block")
		}
		if !h.Focused("Expand code") {
			t.Fatal("expected focus on Expand code after Latest output activation while collapsed")
		}

		// Fresh Enter on Expand code still expands normally.
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if st.Collapsed() {
			t.Fatal("fresh Enter on Expand code did not expand the block")
		}
	})
}

func TestCodeBlockLatestUnmountHonorsHostBlur(t *testing.T) {
	for _, tc := range []string{"direct-blur", "flushed-blur", "posted-flushed-blur", "watch-post-blur"} {
		t.Run(tc, func(t *testing.T) {
			var c *ui.Context
			var st codeblock.State
			follow := ui.NewSignal(true)
			src := ui.NewSignal(numberedLines(60))

			h := testkit.New(t, func() {
				c = ui.Current()
				if tc == "watch-post-blur" {
					ui.Watch(follow.Get, func(on, _ bool) {
						if !on {
							c.Post(c.Blur)
						}
					})
				}
				ui.Column().Style(s.Width(520), s.Padding(12)).Children(func() {
					codeblock.CodeBlock(&st, src, codeblock.Options{
						Title:        prop.Str("log.txt"),
						Label:        prop.Str("Log"),
						Controls:     true,
						Collapsible:  true,
						FollowOutput: follow.Get,
						Height:       140,
					})
				})
			}, testkit.WithSize(580, 320), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(3)

			st.Editor().SetScrollY(0)
			h.SettleFrames(3)
			h.MustFocus("Latest output")
			if !h.Focused("Latest output") {
				t.Fatal("Latest output did not take focus")
			}

			switch tc {
			case "direct-blur":
				follow.Set(false)
				c.Blur()
			case "flushed-blur":
				follow.Set(false)
				ui.Flush()
				c.Blur()
			case "posted-flushed-blur":
				c.Post(func() {
					follow.Set(false)
					ui.Flush()
					c.Blur()
				})
			case "watch-post-blur":
				follow.Set(false)
			}
			for range 4 {
				h.Frame()
			}

			if c.Root().FocusWithin() {
				t.Fatalf("%s: Latest unmount overrode host Blur (rootFocusWithin=true)", tc)
			}
		})
	}
}

func TestCodeBlockLatestUnmountDuringSameBatchExpand(t *testing.T) {
	for _, tc := range []string{"follow-off-then-expand", "expand-then-follow-off", "follow-off-expand-then-blur"} {
		t.Run(tc, func(t *testing.T) {
			var c *ui.Context
			var st codeblock.State
			follow := ui.NewSignal(true)
			src := ui.NewSignal(numberedLines(60))

			h := testkit.New(t, func() {
				c = ui.Current()
				ui.Column().Style(s.Width(520), s.Padding(12)).Children(func() {
					codeblock.CodeBlock(&st, src, codeblock.Options{
						Title:        prop.Str("log.txt"),
						Label:        prop.Str("Log"),
						Controls:     true,
						Collapsible:  true,
						FollowOutput: follow.Get,
						Height:       140,
					})
				})
			}, testkit.WithSize(580, 320), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(3)

			st.Editor().SetScrollY(0)
			h.SettleFrames(3)
			st.SetCollapsed(true)
			h.SettleFrames(3)

			h.MustFocus("Latest output")
			if !h.Focused("Latest output") {
				t.Fatal("Latest output did not take focus while collapsed")
			}

			c.Post(func() {
				switch tc {
				case "follow-off-then-expand":
					follow.Set(false)
					st.SetCollapsed(false)
				case "expand-then-follow-off":
					st.SetCollapsed(false)
					follow.Set(false)
				case "follow-off-expand-then-blur":
					follow.Set(false)
					st.SetCollapsed(false)
					ui.Flush()
					c.Blur()
				}
			})
			for range 5 {
				h.Frame()
			}

			if tc == "follow-off-expand-then-blur" {
				if c.Root().FocusWithin() {
					t.Fatalf("%s: deferred handoff overrode host Blur (rootFocusWithin=true)", tc)
				}
				return
			}
			if !c.Root().FocusWithin() || !h.Focused("Log") {
				t.Fatalf("%s: expected focus on expanded Log viewport, got rootFocusWithin=%v logFocused=%v",
					tc, c.Root().FocusWithin(), h.Focused("Log"))
			}
		})
	}
}

func TestCodeBlockFindButtonHeldEnterDoesNotAdvanceMatch(t *testing.T) {
	var st codeblock.State
	src := "alpha beta\nalpha gamma\nalpha delta\n"

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(560), s.Padding(12)).Children(func() {
			codeblock.CodeBlock(&st, src, codeblock.Options{
				Title:    prop.Str("match.txt"),
				Label:    prop.Str("Code"),
				Controls: true,
				Height:   160,
			})
		})
	}, testkit.WithSize(600, 260), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	st.Select(0, 5)
	h.Frame()
	h.MustFocus("Find in code")
	if !h.Focused("Find in code") {
		t.Fatal("Find in code button did not take focus")
	}

	// Holding Enter on Find in code opens Find and focuses Find text; the inherited
	// repeat must not advance the match selection to the second occurrence.
	h.KeyPress(0, ui.KeyEnter)
	h.Frame()
	if !h.Focused("Find text") {
		t.Fatal("Find text field did not focus after opening Find")
	}
	initialSel := st.Editor().Selection()
	if initialSel.Start() != 0 || initialSel.End() != 5 {
		t.Fatalf("unexpected initial match selection: %+v, want {0 5}", initialSel)
	}

	h.KeyRepeat(0, ui.KeyEnter)
	h.Frame()
	if got := st.Editor().Selection(); got != initialSel {
		t.Fatalf("inherited Enter repeat advanced match selection from %+v to %+v", initialSel, got)
	}
	h.KeyRelease(0, ui.KeyEnter)
	h.Frame()

	// A fresh Enter press inside Find text advances to the second match, and
	// a repeat originating inside Find text continues advancing to the third match.
	h.KeyPress(0, ui.KeyEnter)
	h.Frame()
	secondSel := st.Editor().Selection()
	if secondSel.Start() != 11 || secondSel.End() != 16 {
		t.Fatalf("fresh Enter inside Find text moved selection to %+v, want {11 16}", secondSel)
	}
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	h.Frame()
	thirdSel := st.Editor().Selection()
	if thirdSel.Start() != 23 || thirdSel.End() != 28 {
		t.Fatalf("continuous Enter repeat inside Find text moved selection to %+v, want {23 28}", thirdSel)
	}
}
