package input_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestSearchInputHeldEscapeDoesNotLeakToDialog(t *testing.T) {
	open := ui.NewSignal(true)
	query := ui.NewSignal("alpha")
	var ed *ui.TextInputElement

	h := testkit.New(t, func() {
		surface.Dialog(open, surface.DialogOptions{
			Title: prop.Str("Filter"),
		}, func() {
			ed = input.SearchInput(query, input.SearchOptions{
				Placeholder: prop.Str("Search"),
			})
		}, nil, nil)
	}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	ed.Focus()
	h.Frame()
	if !ed.Focused() || !open.Peek() {
		t.Fatalf("setup failed: focused=%v dialogOpen=%v", ed.Focused(), open.Peek())
	}

	h.KeyPress(0, ui.KeyEscape)
	h.Frame()
	if query.Peek() != "" || !open.Peek() {
		t.Fatalf("first Escape failed: query=%q dialogOpen=%v", query.Peek(), open.Peek())
	}

	h.Advance(200 * time.Millisecond)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	h.Frame()
	if !open.Peek() {
		t.Fatal("held Escape repeat after SearchInput clear leaked and closed enclosing Dialog")
	}

	// Typing after a held Escape still works and can be cleared again.
	h.Type("beta")
	h.Frame()
	if query.Peek() != "beta" {
		t.Fatalf("typing after held Escape failed: query=%q", query.Peek())
	}
	h.KeyPress(0, ui.KeyEscape)
	h.Advance(200 * time.Millisecond)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	h.Frame()
	if query.Peek() != "" || !open.Peek() {
		t.Fatalf("second held Escape failed: query=%q dialogOpen=%v", query.Peek(), open.Peek())
	}

	// A fresh Escape when already empty still closes the enclosing Dialog.
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if open.Peek() {
		t.Fatal("fresh Escape on empty SearchInput did not close enclosing Dialog")
	}
}

func TestSearchInputHeldEscapeRefillDoesNotClearAgain(t *testing.T) {
	for _, tc := range []struct {
		name         string
		initial      string
		refillOnCall bool
		refillByType bool
	}{
		{name: "type-refill", initial: "alpha", refillByType: true},
		{name: "host-set-refill", initial: "alpha"},
		{name: "onclear-sync-refill", initial: "alpha", refillOnCall: true},
		{name: "initially-empty-then-typed", initial: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			query := ui.NewSignal(tc.initial)
			clears := 0
			var ed *ui.TextInputElement

			h := testkit.New(t, func() {
				surface.Dialog(open, surface.DialogOptions{
					Title: prop.Str("Filter"),
				}, func() {
					ed = input.SearchInput(query, input.SearchOptions{
						Placeholder: prop.Str("Search"),
						OnClear: func() {
							clears++
							if tc.refillOnCall && clears == 1 {
								query.Set("second")
							}
						},
					})
				}, nil, nil)
			}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			ed.Focus()
			h.Frame()
			if tc.initial == "" {
				h.Type("first")
				h.Frame()
				if query.Peek() != "first" {
					t.Fatalf("typing into initially empty search failed: %q", query.Peek())
				}
			}

			h.KeyPress(0, ui.KeyEscape)
			h.Frame()
			if clears != 1 || !open.Peek() {
				t.Fatalf("first Escape failed: clears=%d query=%q dialog=%v", clears, query.Peek(), open.Peek())
			}

			if !tc.refillOnCall {
				if tc.refillByType {
					h.Type("second")
				} else {
					query.Set("second")
				}
				h.Frame()
			}
			if query.Peek() != "second" {
				t.Fatalf("expected refilled query \"second\", got %q", query.Peek())
			}

			// Repeat from the same held Escape must not clear the refilled query or close Dialog.
			h.Advance(200 * time.Millisecond)
			h.KeyRepeat(0, ui.KeyEscape)
			h.Frame()
			if clears != 1 || query.Peek() != "second" || !open.Peek() {
				t.Fatalf("held Escape repeat cleared refilled query or closed Dialog: clears=%d query=%q dialog=%v",
					clears, query.Peek(), open.Peek())
			}
			h.KeyRelease(0, ui.KeyEscape)
			h.Frame()

			// Fresh Escape after releasing clears "second", and another fresh Escape closes Dialog.
			h.Key(0, ui.KeyEscape)
			h.Frame()
			if clears != 2 || query.Peek() != "" || !open.Peek() {
				t.Fatalf("fresh Escape after release failed: clears=%d query=%q dialog=%v", clears, query.Peek(), open.Peek())
			}
			h.Key(0, ui.KeyEscape)
			h.Frame()
			if open.Peek() {
				t.Fatal("fresh Escape on empty query did not close Dialog")
			}
		})
	}
}

func TestSearchInputEmptyFirstEscapeRefillDoesNotClearOnRepeat(t *testing.T) {
	t.Run("type-during-held-escape", func(t *testing.T) {
		query := ui.NewSignal("")
		clears := 0
		var ed *ui.TextInputElement

		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(300), s.Padding(12)).Children(func() {
				ed = input.SearchInput(query, input.SearchOptions{
					Placeholder: prop.Str("Search"),
					OnClear:     func() { clears++ },
				})
			})
		}, testkit.WithSize(360, 140), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		ed.Focus()
		h.Frame()

		h.KeyPress(0, ui.KeyEscape)
		h.Type("first")
		h.Frame()
		if query.Peek() != "first" {
			t.Fatalf("expected typed query \"first\", got %q", query.Peek())
		}

		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRelease(0, ui.KeyEscape)
		h.Frame()
		if query.Peek() != "first" || clears != 0 || !ed.Focused() {
			t.Fatalf("repeat from empty-first Escape cleared typed query: query=%q clears=%d focused=%v",
				query.Peek(), clears, ed.Focused())
		}

		// Fresh Escape after releasing clears the typed query.
		h.Key(0, ui.KeyEscape)
		h.Frame()
		if query.Peek() != "" || clears != 1 {
			t.Fatalf("fresh Escape after release failed: query=%q clears=%d", query.Peek(), clears)
		}
	})

	t.Run("parent-shortcut-restores-query", func(t *testing.T) {
		query := ui.NewSignal("")
		clears := 0
		hosts := 0
		var ed *ui.TextInputElement

		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(300), s.Padding(12)).OnShortcut(0, ui.KeyEscape, func() {
				hosts++
				query.Set("restored")
			}).Children(func() {
				ed = input.SearchInput(query, input.SearchOptions{
					Placeholder: prop.Str("Search"),
					OnClear:     func() { clears++ },
				})
			})
		}, testkit.WithSize(360, 140), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		ed.Focus()
		h.Frame()

		h.KeyPress(0, ui.KeyEscape)
		h.Frame()
		if query.Peek() != "restored" || hosts != 1 || clears != 0 {
			t.Fatalf("parent shortcut did not restore query on empty Escape: query=%q hosts=%d clears=%d",
				query.Peek(), hosts, clears)
		}

		h.Advance(200 * time.Millisecond)
		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRelease(0, ui.KeyEscape)
		h.Frame()
		if query.Peek() != "restored" || clears != 0 || hosts != 1 || !ed.Focused() {
			t.Fatalf("repeat from empty-first Escape cleared restored query: query=%q clears=%d hosts=%d focused=%v",
				query.Peek(), clears, hosts, ed.Focused())
		}

		// Fresh Escape after release clears the restored query without firing parent shortcut.
		h.Key(0, ui.KeyEscape)
		h.Frame()
		if query.Peek() != "" || clears != 1 || hosts != 1 {
			t.Fatalf("fresh Escape after release failed: query=%q clears=%d hosts=%d", query.Peek(), clears, hosts)
		}
	})
}

func TestSearchInputClearButtonRetirementHonorsHostBlur(t *testing.T) {
	for _, tc := range []string{"direct-blur", "flushed-blur", "posted-flushed-blur", "watch-post-blur"} {
		t.Run(tc, func(t *testing.T) {
			query := ui.NewSignal("alpha")
			var c *ui.Context
			var ed *ui.TextInputElement

			h := testkit.New(t, func() {
				c = ui.Current()
				if tc == "watch-post-blur" {
					ui.Watch(query.Get, func(v, _ string) {
						if v == "" {
							c.Post(c.Blur)
						}
					})
				}
				ui.Column().Style(s.Width(300), s.Padding(12)).Children(func() {
					ed = input.SearchInput(query, input.SearchOptions{
						Placeholder: prop.Str("Search"),
					})
				})
			}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			h.MustFocus("Clear search")
			if !h.Focused("Clear search") {
				t.Fatal("Clear search did not take focus")
			}

			switch tc {
			case "direct-blur":
				query.Set("")
				c.Blur()
			case "flushed-blur":
				query.Set("")
				ui.Flush()
				c.Blur()
			case "posted-flushed-blur":
				c.Post(func() {
					query.Set("")
					ui.Flush()
					c.Blur()
				})
			case "watch-post-blur":
				query.Set("")
			}
			for range 4 {
				h.Frame()
			}

			if ed.Focused() || c.Root().FocusWithin() {
				t.Fatalf("%s: retired clear button overrode host Blur: ed.Focused=%v rootFocusWithin=%v",
					tc, ed.Focused(), c.Root().FocusWithin())
			}
		})
	}
}

func TestSearchInputClearButtonRetirementHandsOffFocus(t *testing.T) {
	for _, reduce := range []bool{true, false} {
		modeName := "animated"
		if reduce {
			modeName = "reduced"
		}
		for _, cause := range []string{"clear", "readonly", "external-focus"} {
			t.Run(modeName+"/"+cause, func(t *testing.T) {
				query := ui.NewSignal("alpha")
				ro := ui.NewSignal(false)
				var c *ui.Context
				var ed *ui.TextInputElement
				var other ui.Element

				h := testkit.New(t, func() {
					c = ui.Current()
					ui.Column().Style(s.Width(300), s.Padding(12), s.Gap(8)).Children(func() {
						ed = input.SearchInput(query, input.SearchOptions{
							Placeholder: prop.Str("Search"),
							ReadOnly:    ro.Get,
						})
						other = ui.Button("Outside")
					})
				}, testkit.WithSize(360, 160), testkit.WithReduceMotion(reduce))
				h.SetLocale("en")
				h.Frame()

				if cause == "external-focus" {
					other.Focus()
					h.Frame()
					query.Set("")
					h.Advance(500 * time.Millisecond)
					if !other.Focused() {
						t.Fatal("external clear stole unrelated focus")
					}
					return
				}

				h.MustFocus("Clear search")
				if !h.Focused("Clear search") {
					t.Fatal("Clear search button did not take focus")
				}
				if cause == "clear" {
					query.Set("")
				} else {
					ro.Set(true)
				}
				h.Frame()
				h.Advance(500 * time.Millisecond)

				if !ed.Focused() || !c.Root().FocusWithin() {
					t.Fatalf("clear button retirement (%s, reduce=%v) lost focus: ed.Focused=%v rootFocusWithin=%v",
						cause, reduce, ed.Focused(), c.Root().FocusWithin())
				}
			})
		}
	}
}

func TestSearchInputClearQueryPreservesOuterScrollAndBlocksInheritedEnter(t *testing.T) {
	t.Run("prevent-scroll", func(t *testing.T) {
		query := ui.NewSignal("alpha")
		scroll := ui.NewScrollState()

		h := testkit.New(t, func() {
			ui.ScrollView().TrackScroll(scroll).Style(s.Width(320), s.Height(140)).Children(func() {
				ui.Box().Style(s.Height(260), s.NoShrink(true))
				input.SearchInput(query, input.SearchOptions{
					Placeholder: prop.Str("Search"),
				})
				ui.Box().Style(s.Height(200), s.NoShrink(true))
			})
		}, testkit.WithSize(360, 180), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Clear search")
		scroll.ScrollTo(0, 0)
		h.Frame()
		beforeY := scroll.Y()
		if beforeY != 0 {
			t.Fatalf("expected scroll at 0 before clear, got %v", beforeY)
		}

		h.Key(0, ui.KeyEnter)
		h.Frame()
		if query.Peek() != "" {
			t.Fatalf("Enter on Clear search did not clear query: %q", query.Peek())
		}
		if got := scroll.Y(); got != beforeY {
			t.Fatalf("clearQuery scrolled outer ScrollView from %v to %v", beforeY, got)
		}
	})

	t.Run("held-enter-no-submit", func(t *testing.T) {
		query := ui.NewSignal("alpha")
		submits := 0
		var ed *ui.TextInputElement

		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(280), s.Padding(12)).Children(func() {
				ed = input.SearchInput(query, input.SearchOptions{
					Placeholder: prop.Str("Search"),
				})
				ed.OnSubmit(func() { submits++ })
			})
		}, testkit.WithSize(340, 120), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Clear search")
		h.KeyPress(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		h.Frame()

		if query.Peek() != "" || !ed.Focused() {
			t.Fatalf("Clear search did not clear and focus editor: query=%q focused=%v", query.Peek(), ed.Focused())
		}
		if submits != 0 {
			t.Fatalf("held Enter on Clear search leaked repeat into editor OnSubmit (%d)", submits)
		}

		// A fresh Enter on the focused editor still submits normally.
		h.Key(0, ui.KeyEnter)
		if submits != 1 {
			t.Fatalf("fresh Enter after clear did not submit: submits=%d", submits)
		}
	})
}

func TestSelectInputHeldEscapeAndOpenReadOnlyHandoff(t *testing.T) {
	t.Run("held-escape-from-popup", func(t *testing.T) {
		dialogOpen := ui.NewSignal(true)
		selected := ui.NewSignal("One")
		val := ui.NewSignal("")

		h := testkit.New(t, func() {
			surface.Dialog(dialogOpen, surface.DialogOptions{
				Title: prop.Str("Select dialog"),
			}, func() {
				input.SelectInput(selected, val, input.SelectInputOptions{
					SelectLabel: prop.Str("Choice"),
					Choices:     func() []string { return []string{"One", "Two", "Three"} },
					Input:       input.Options{Label: prop.Str("Value")},
				})
			}, nil, nil)
		}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustClick("Choice")
		h.Frame()
		if !h.MustFindAccess("Choice").Expanded {
			t.Fatal("SelectInput popup did not open")
		}

		h.KeyPress(0, ui.KeyEscape)
		h.Advance(200 * time.Millisecond)
		if h.MustFindAccess("Choice").Expanded || !dialogOpen.Peek() {
			t.Fatalf("first Escape state: expanded=%v dialogOpen=%v", h.MustFindAccess("Choice").Expanded, dialogOpen.Peek())
		}

		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRelease(0, ui.KeyEscape)
		h.Frame()
		if !dialogOpen.Peek() {
			t.Fatal("held Escape repeat after closing SelectInput popup leaked and closed enclosing Dialog")
		}

		// Fresh Escape when popup is closed closes the enclosing Dialog.
		h.Key(0, ui.KeyEscape)
		h.Frame()
		if dialogOpen.Peek() {
			t.Fatal("fresh Escape on closed SelectInput did not close enclosing Dialog")
		}
	})

	t.Run("held-escape-after-keyboard-open", func(t *testing.T) {
		dialogOpen := ui.NewSignal(true)
		selected := ui.NewSignal("One")
		val := ui.NewSignal("")

		h := testkit.New(t, func() {
			surface.Dialog(dialogOpen, surface.DialogOptions{
				Title: prop.Str("Select dialog"),
			}, func() {
				input.SelectInput(selected, val, input.SelectInputOptions{
					SelectLabel: prop.Str("Choice"),
					Choices:     func() []string { return []string{"One", "Two"} },
					Input:       input.Options{Label: prop.Str("Value")},
				})
			}, nil, nil)
		}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Choice")
		h.Key(0, ui.KeySpace)
		h.Frame()
		if !h.MustFindAccess("Choice").Expanded {
			t.Fatal("Space on Choice did not open SelectInput popup")
		}

		h.KeyPress(0, ui.KeyEscape)
		h.Advance(200 * time.Millisecond)
		if h.MustFindAccess("Choice").Expanded || !dialogOpen.Peek() {
			t.Fatalf("first Escape state: expanded=%v dialogOpen=%v", h.MustFindAccess("Choice").Expanded, dialogOpen.Peek())
		}
		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRelease(0, ui.KeyEscape)
		h.Frame()
		if !dialogOpen.Peek() {
			t.Fatal("held Escape repeat after keyboard-opened popup leaked and closed enclosing Dialog")
		}
		if h.MustFindAccess("Choice").Expanded {
			t.Fatal("SelectInput popup stayed open after Escape")
		}

		h.Key(0, ui.KeyEscape)
		h.Frame()
		if dialogOpen.Peek() {
			t.Fatal("fresh Escape on closed SelectInput trigger did not close enclosing Dialog")
		}
	})

	t.Run("open-readonly-hands-off-to-editor", func(t *testing.T) {
		selected := ui.NewSignal("One")
		val := ui.NewSignal("hello")
		ro := ui.NewSignal(false)
		var c *ui.Context
		var ed *ui.TextInputElement

		h := testkit.New(t, func() {
			c = ui.Current()
			ui.Column().Style(s.Width(360), s.Padding(12)).Children(func() {
				ed = input.SelectInput(selected, val, input.SelectInputOptions{
					SelectLabel: prop.Str("Choice"),
					Choices:     func() []string { return []string{"One", "Two"} },
					Input:       input.Options{Label: prop.Str("Value"), ReadOnly: ro.Get},
				})
			})
		}, testkit.WithSize(420, 280), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustClick("Choice")
		h.Frame()
		if !h.MustFindAccess("Choice").Expanded {
			t.Fatal("SelectInput popup did not open")
		}

		ro.Set(true)
		h.Frame()
		h.Frame()
		if h.MustFindAccess("Choice").Expanded {
			t.Fatal("SelectInput popup stayed open when ReadOnly became true")
		}
		if !ed.Focused() || !c.Root().FocusWithin() {
			t.Fatalf("ReadOnly=true while SelectInput popup open dropped focus: ed.Focused=%v rootFocusWithin=%v overlayFocus=%v",
				ed.Focused(), c.Root().FocusWithin(), c.FocusInOverlay())
		}
	})

	t.Run("readonly-does-not-steal-external-focus", func(t *testing.T) {
		selected := ui.NewSignal("One")
		val := ui.NewSignal("hello")
		ro := ui.NewSignal(false)
		var outside ui.Element

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(360), s.Padding(12), s.Gap(8)).Children(func() {
				input.SelectInput(selected, val, input.SelectInputOptions{
					SelectLabel: prop.Str("Choice"),
					Choices:     func() []string { return []string{"One", "Two"} },
					Input:       input.Options{Label: prop.Str("Value"), ReadOnly: ro.Get},
				})
				outside = ui.Button("Outside")
			})
		}, testkit.WithSize(420, 280), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		outside.Focus()
		h.Frame()
		ro.Set(true)
		h.Frame()
		h.Frame()
		if !outside.Focused() {
			t.Fatal("ReadOnly=true stole unrelated external focus")
		}
	})
}
