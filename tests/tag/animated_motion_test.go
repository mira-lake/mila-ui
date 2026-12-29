package tag_test

import (
	"bytes"
	"fmt"
	"math"
	"runtime"
	"slices"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAnimatedTagsFlightAndReversal(t *testing.T) {
	selected := ui.NewSignalFunc([]string{"search", "terminal", "git"}, slices.Equal)
	changes := 0
	tt := testkit.New(t, func() {
		tag.AnimatedTags(selected, sampleAnimatedItems(), tag.AnimatedTagsOptions{
			OnChange: func([]string) { changes++ },
		})
	}, testkit.WithSize(310, 500))
	tt.SetLocale("en")
	point := func(name string) ui.Point {
		return rectCenter(tt.MustAccessByRole(ui.RoleButton, name).Bounds)
	}
	start := point("Remove Code Search")
	origin := tt.MustAccessByRole(ui.RoleButton, "Remove Code Search").Bounds.X
	left := point("Remove Terminal")
	lower := point("Remove Git Worktree")
	if left.Y != start.Y || lower.Y <= start.Y {
		t.Fatalf("missing wrap: %v %v %v", start, left, lower)
	}
	tt.ClickAt(start)
	tt.ClickAt(start)
	if changes != 1 {
		t.Fatalf("replay at origin made %d changes", changes)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Remove Code Search"); ok {
		t.Fatal("departed action still accessible")
	}
	work := tt.AssertBudget("flight across a disappearing line", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero, Shaped: testkit.Zero,
	}, func() { tt.Advance(32 * time.Millisecond) })
	mid := point("Add Code Search")
	slide := tt.MustAccessByRole(ui.RoleButton, "Remove Terminal").Bounds
	rise := point("Remove Git Worktree")
	if work.Layers == 0 || mid.Y <= start.Y || mid.Y >= point("Add SQL Query").Y ||
		rectCenter(slide).X >= left.X || slide.X <= origin || rise.Y >= lower.Y || rise.Y <= start.Y {
		t.Fatalf("mid-flight %v, slide %v, rise %v, work %+v", mid, slide, rise, work)
	}
	// A host edit can retarget an in-flight button before it lands.
	selected.Set([]string{"search", "terminal", "git"})
	tt.Frame()
	turn := point("Remove Code Search")
	if math.Abs(float64(turn.Y-mid.Y)) > 20 || turn.Y <= start.Y {
		t.Fatalf("jump at reversal: %v to %v", mid, turn)
	}
	tt.SettleMotion(time.Second)
	if end := point("Remove Code Search"); end != start || changes != 1 || tt.Timers() != 0 {
		t.Fatalf("landed at %v, want %v, changes %d, timers %d", end, start, changes, tt.Timers())
	}
}

func TestAnimatedTagsRepeatClickAfterSiblingReflow(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprintf("reduced=%t", reduced), func(t *testing.T) {
			selected := ui.NewSignalFunc([]string{"search", "terminal", "git"}, slices.Equal)
			tt := testkit.New(t, func() {
				tag.AnimatedTags(selected, sampleAnimatedItems(), tag.AnimatedTagsOptions{})
			}, testkit.WithSize(560, 400), testkit.WithReduceMotion(reduced))
			tt.SetLocale("en")
			pt := tt.MustAccessByRole(ui.RoleButton, "Add SQL Query").Bounds.Center()
			tt.ClickAt(pt)
			if !reduced {
				tt.Advance(theme.DurationNormal)
			}
			if b := tt.MustAccessByRole(ui.RoleButton, "Add Code Patch").Bounds; !b.Contains(pt) {
				t.Fatalf("expected neighbor at %v, got %v", pt, b)
			}
			tt.ClickAt(pt)
			if got := selected.Peek(); !slices.Equal(got, []string{"search", "terminal", "git", "sql"}) {
				t.Fatalf("repeated click transferred a neighbor: %v", got)
			}
			tt.Advance(time.Second)
			// Some platforms count a second press even after the spring settles.
			tt.PressButton(pt, 0, 2)
			tt.ReleaseButton(pt, 0)
			if got := selected.Peek(); !slices.Equal(got, []string{"search", "terminal", "git", "sql"}) {
				t.Fatalf("platform double click transferred a neighbor: %v", got)
			}
			tt.ClickAt(pt)
			if got := selected.Peek(); !slices.Equal(got, []string{"search", "terminal", "git", "sql", "patch"}) {
				t.Fatalf("neighbor not editable after reflow: %v", got)
			}
		})
	}
}

func TestAnimatedTagsCrossingKeepsVisibleNeighborClickable(t *testing.T) {
	items := append(sampleAnimatedItems(),
		tag.AnimatedItem{ID: "diff", Label: "Diff Review", Icon: icons.Layers()},
		tag.AnimatedItem{ID: "long", Label: "Multi-line Flex Wrap Reflow Verification", Icon: icons.Sparkles()},
	)
	selected := ui.NewSignalFunc([]string{"search", "terminal", "git"}, slices.Equal)
	tt := testkit.New(t, func() {
		tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{})
	}, testkit.WithSize(576, 420))
	tt.SetLocale("en")
	tt.MustClick("Add Multi-line Flex Wrap Reflow Verification")
	for range 12 {
		moving := tt.MustAccessByRole(ui.RoleButton, "Remove Multi-line Flex Wrap Reflow Verification").Bounds
		neighbor := tt.MustAccessByRole(ui.RoleButton, "Add Web Browser").Bounds.Center()
		if moving.Contains(neighbor) {
			tt.ClickAt(neighbor)
			if got := selected.Peek(); !slices.Equal(got, []string{"search", "terminal", "git", "long", "browser"}) {
				t.Fatalf("faded tag intercepted the visible button at %v: %v", neighbor, got)
			}
			return
		}
		tt.Frame()
	}
	t.Fatal("the transfer did not cross the neighboring button")
}

func TestAnimatedTagsInterruptAndSnap(t *testing.T) {
	for _, system := range []bool{false, true} {
		t.Run(fmt.Sprintf("system=%t", system), func(t *testing.T) {
			reduced := ui.NewSignal(false)
			selected := ui.NewSignalFunc([]string(nil), slices.Equal)
			tt := testkit.New(t, func() {
				theme.WithReducedMotion(reduced, func() {
					tag.AnimatedTags(selected, sampleAnimatedItems()[:1], tag.AnimatedTagsOptions{
						ShowClear: true,
					})
				})
			}, testkit.WithSize(380, 280))
			tt.SetLocale("en")
			tt.Key(0, ui.KeyTab)
			for i := range 5 {
				tt.Key(0, ui.KeyEnter)
				if len(selected.Peek()) != 1-i%2 {
					t.Fatalf("lost transfer at %d: %v", i, selected.Peek())
				}
				tt.Advance(20 * time.Millisecond)
			}
			if system {
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			} else {
				reduced.Set(true)
			}
			tt.Frame()
			b := tt.MustAccessByRole(ui.RoleButton, "Remove Code Search").Bounds
			if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("did not snap: animating %t, requested %t, timers %d", tt.Animating(), tt.FrameRequested(), tt.Timers())
			}
			tt.Advance(time.Second)
			if at := tt.MustAccessByRole(ui.RoleButton, "Remove Code Search").Bounds; at != b {
				t.Fatalf("moved after snap: %v to %v", b, at)
			}
		})
	}
}

func TestAnimatedTagsPressOwnership(t *testing.T) {
	selected := ui.NewSignalFunc([]string{"search"}, slices.Equal)
	chain, own := ui.NewSignal(false), ui.NewSignal(false)
	var edits int
	items := ui.NewSignalFunc(sampleAnimatedItems()[:3], slices.Equal)
	tt := testkit.New(t, func() {
		ui.Column().KeepFocus().Style(s.Width(420), s.Translate(22, 12)).Children(func() {
			ui.Column().Disabled(own).Children(func() {
				tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{
					ShowClear: true,
					OnChange:  func([]string) { edits++ },
				}).Disabled(chain)
			})
		})
	}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	a := rectCenter(tt.MustAccessByRole(ui.RoleButton, "Remove Code Search").Bounds)
	b := rectCenter(tt.MustAccessByRole(ui.RoleButton, "Add Terminal").Bounds)
	clearPt := rectCenter(tt.MustAccessByRole(ui.RoleButton, "Clear").Bounds)
	for _, button := range []int{1, 2} {
		for _, to := range []ui.Point{b, clearPt, a} {
			tt.PressButton(a, 0, 1)
			tt.PressButton(to, button, 1)
			tt.ReleaseButton(to, 0)
			tt.ReleaseButton(to, button)
			if edits != 0 {
				t.Fatalf("button %d stole activation at %v: %v", button, to, selected.Peek())
			}
		}
	}
	chain.Set(true)
	own.Set(true)
	own.Set(false)
	tt.Frame()
	tt.ClickAt(b)
	chain.Set(false)
	tt.SettleFrames(2)
	tt.Press(b, 0)
	chain.Set(true)
	tt.Release(b)
	chain.Set(false)
	tt.SettleFrames(2)
	tt.Press(b, 0)
	replacement := slices.Clone(items.Peek())
	replacement[1].Label = "Console"
	items.Set(replacement)
	tt.Release(b)
	if edits != 0 {
		t.Fatalf("stale or disabled press accepted: %v", selected.Peek())
	}
	b = rectCenter(tt.MustAccessByRole(ui.RoleButton, "Add Console").Bounds)
	tt.FingerDown(b)
	tt.FingerCancel()
	tt.FingerDown(b)
	tt.FingerUp(b)
	tt.Frame()
	if edits != 1 || !slices.Equal(selected.Peek(), []string{"search", "terminal"}) {
		t.Fatalf("finger actions: edits %d, selection %v", edits, selected.Peek())
	}
}

func TestAnimatedTagsNeutralAndExplicitTones(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			sel := ui.NewSignalFunc([]string{"n", "s", "s", "c"}, slices.Equal)
			tone := ui.NewSignal(tag.Neutral)
			variant := ui.NewSignal(tag.Subtle)
			tt := testkit.New(t, func() {
				ui.DynamicOn(variant.Get, func(v tag.Variant) {
					tag.AnimatedTags(sel, []tag.AnimatedItem{
						{ID: "n", Label: "Neutral"},
						{ID: "s", Label: "Success", Tone: tag.Success},
						{ID: "c", Label: "Custom", Color: s.Palette.Danger},
					}, tag.AnimatedTagsOptions{Variant: v, Tone: tone.Get})
				})
			}, testkit.WithSize(430, 280), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tok := theme.Resolve(mode, false)
			check := func(label string, want s.Color) {
				t.Helper()
				b := tt.MustAccessByRole(ui.RoleButton, "Remove "+label).Bounds
				got := tt.Image().RGBAAt(int(b.X+4), int(b.Y+12))
				if got.R != want.R || got.G != want.G || got.B != want.B {
					t.Fatalf("%s fill %v, want %v", label, got, want)
				}
			}
			check("Neutral", tok.RestingSurface(tok.Surface.Raised))
			n := tt.MustAccessByRole(ui.RoleButton, "Remove Neutral").Bounds
			tray := tt.Image().RGBAAt(int(n.X+4), int(n.Y-5))
			want := tok.RestingSurface(tok.Surface.Inset)
			if tray.R != want.R || tray.G != want.G || tray.B != want.B {
				t.Fatalf("tray fill %v, want %v", tray, want)
			}
			variant.Set(tag.Solid)
			tt.Frame()
			check("Neutral", tok.Status.Neutral.Fill)
			tone.Set(tag.Brand)
			tt.Frame()
			check("Neutral", tok.Accent.Brand.Fill)
			check("Success", tok.Status.Success.Fill)
			check("Custom", tok.ToneFromSeed(tok.Native.Resolve(s.Palette.Danger)).Fill)
		})
	}
}

func TestAnimatedTagsReplaceWhileSpaceHeld(t *testing.T) {
	selected := ui.NewSignalFunc([]string{"absent", "search", "search"}, slices.Equal)
	first := ui.NewSignalFunc(sampleAnimatedItems()[:2], slices.Equal)
	second := ui.NewSignalFunc([]tag.AnimatedItem{
		{ID: "search", Label: "Find"}, {ID: "terminal", Label: "Console"},
	}, slices.Equal)
	useSecond := ui.NewSignal(false)
	var changes [][]string
	tt := testkit.New(t, func() {
		tag.AnimatedTags(selected, func() []tag.AnimatedItem {
			if useSecond.Get() {
				return second.Get()
			}
			return first.Get()
		}, tag.AnimatedTagsOptions{
			OnChange: func(next []string) {
				changes = append(changes, slices.Clone(next))
				selected.Set([]string{"terminal"})
				second.Set([]tag.AnimatedItem{{ID: "terminal", Label: "Shell"}})
			},
		})
	}, testkit.WithSize(450, 300), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Key(0, ui.KeyTab)
	tt.KeyPress(0, ui.KeySpace)
	useSecond.Set(true)
	tt.Frame()
	first.Set(nil)
	tt.KeyRepeat(0, ui.KeySpace)
	tt.KeyRelease(0, ui.KeySpace)
	if len(changes) != 0 || !tt.Focused("Remove Find") || tt.HasText("Code Search") {
		t.Fatalf("replacement inherited a held key or lost focus: %v", changes)
	}
	tt.KeyPress(0, ui.KeySpace)
	tt.KeyRepeat(0, ui.KeySpace)
	tt.KeyRelease(0, ui.KeySpace)
	if len(changes) != 1 || !slices.Equal(changes[0], []string{"absent"}) || !slices.Equal(selected.Peek(), []string{"terminal"}) {
		t.Fatalf("reentrant selection update: %v, current %v", changes, selected.Peek())
	}
	if !tt.Focused("Remove Shell") || tt.HasText("Find") || tt.Timers() != 0 {
		t.Fatal("stale catalog after reentrant update")
	}
}

func TestAnimatedTagsCurrentPaletteAtPaint(t *testing.T) {
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
	light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	scoped := ui.NewSignal(dark)
	selected := ui.NewSignalFunc([]string{"custom"}, slices.Equal)
	tt := testkit.New(t, func() {
		ui.Themed(scoped).Style(s.Width(s.Fill)).Children(func() {
			tag.AnimatedTags(selected, []tag.AnimatedItem{{ID: "custom", Label: "Custom", Color: s.Palette.Danger}}, tag.AnimatedTagsOptions{
				Variant: tag.Solid,
			})
		})
	}, testkit.WithSize(360, 280))
	tt.SetLocale("en")
	for _, next := range []*ui.Theme{light, dark, light} {
		scoped.Set(next)
		for frame := range 2 {
			tt.Frame()
			b := tt.MustAccessByRole(ui.RoleButton, "Remove Custom").Bounds
			got := tt.Image().RGBAAt(int(b.X+4), int(b.Y+12))
			want := theme.TokensPtrFor(next).ToneFromSeed(next.Resolve(s.Palette.Danger)).Fill
			if got.R != want.R || got.G != want.G || got.B != want.B {
				t.Fatalf("stale seed pixel on frame %d: %v, want %v", frame, got, want)
			}
		}
	}
}

func TestAnimatedTagsCatalogExitAndReturn(t *testing.T) {
	items := ui.NewSignalFunc(sampleAnimatedItems()[:3], slices.Equal)
	reduced := ui.NewSignal(false)
	selected := ui.NewSignalFunc([]string{"search"}, slices.Equal)
	tt := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{})
		})
	}, testkit.WithSize(380, 280))
	tt.SetLocale("en")
	items.Set(sampleAnimatedItems()[1:3])
	tt.Frame()
	tt.Advance(32 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Remove Code Search"); ok {
		t.Fatal("a deleted catalog item remained accessible")
	}
	reduced.Set(true)
	tt.Frame()
	if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
		t.Errorf("deleting item did not settle: animating %t, requested %t, timers %d", tt.Animating(), tt.FrameRequested(), tt.Timers())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Remove Code Search"); ok {
		t.Fatal("a deleted catalog item came back on reduction")
	}
	items.Set(sampleAnimatedItems()[:3])
	tt.Frame()
	tt.MustClick("Remove Code Search")
	if len(selected.Peek()) != 0 {
		t.Fatal("restored catalog entry failed to transfer")
	}
}

func TestAnimatedTagsReduceAndClearTogether(t *testing.T) {
	const oldHint = "All tags are selected"
	const newHint = "Click tags below to add them here"
	mount := func(selected *ui.Signal[[]string]) *testkit.Harness {
		tt := testkit.New(t, func() {
			emptyMemo := ui.NewMemo(func() bool { return len(selected.Get()) == 0 })
			theme.WithReducedMotion(emptyMemo, func() {
				tag.AnimatedTags(selected, sampleAnimatedItems()[:2], tag.AnimatedTagsOptions{
					ShowClear: true,
				})
			})
		}, testkit.WithSize(380, 280))
		tt.SetLocale("en")
		return tt
	}
	selected := ui.NewSignalFunc([]string{"search", "terminal"}, slices.Equal)
	tt := mount(selected)
	tt.MustAccessByRole(ui.RoleButton, "Clear")
	tt.MustAccessByRole(ui.RoleText, oldHint)
	// Exiting copies need not be accessible. Compare the painted frame
	// with a control that has always had an empty selection.
	empty := mount(ui.NewSignalFunc([]string(nil), slices.Equal))
	want := empty.Image()
	checkEmpty := func() {
		t.Helper()
		if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatal("a simultaneous reset left the old header or empty hint in motion")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Clear"); ok || tt.HasExactText(oldHint) {
			t.Fatal("clear action or available hint survived reset")
		}
		count := 0
		for _, node := range tt.AccessAll() {
			if node.Role != ui.RoleText {
				continue
			}
			switch node.Name {
			case oldHint:
				t.Fatal("old hint remained accessible")
			case newHint:
				count++
			}
		}
		if count != 1 || !tt.HasExactText(newHint) {
			t.Fatalf("expected one selected hint, got %d", count)
		}
		if !bytes.Equal(tt.Image().Pix, want.Pix) {
			t.Fatal("reset left different pixels from a fresh empty selection")
		}
	}
	selected.Set(nil)
	tt.Frame()
	checkEmpty()
	tt.Advance(time.Second)
	checkEmpty()
}

func TestAnimatedTagsKeyboardAfterCatalogChange(t *testing.T) {
	for _, tc := range []struct {
		name                                                     string
		reduce, disableNeighbor, redirect, watch, retire, locked bool
	}{
		{name: "replace"},
		{name: "disable neighbor", disableNeighbor: true, reduce: true},
		{name: "host moves focus", redirect: true},
		{name: "host binding moves focus", watch: true},
		{name: "retired", retire: true},
		{name: "all disabled", locked: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			items := ui.NewSignalFunc(sampleAnimatedItems()[:2], slices.Equal)
			selected := ui.NewSignalFunc([]string{"search", "terminal"}, slices.Equal)
			mounted := ui.NewSignal(true)
			var control, outside ui.Element
			tt := testkit.New(t, func() {
				ui.Show(mounted, func() {
					control = tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{
						OnChange: func(next []string) {
							if !slices.Equal(next, []string{"terminal"}) {
								t.Fatalf("unexpected transfer %v", next)
							}
							replacement := []tag.AnimatedItem{{ID: "fresh", Label: "Fresh", Disabled: tc.locked}}
							if tc.disableNeighbor {
								replacement = append([]tag.AnimatedItem{{ID: "terminal", Label: "Terminal", Disabled: true}}, replacement...)
							}
							items.Set(replacement)
							selected.Set([]string{"fresh"})
							if tc.redirect {
								outside.Focus()
							}
							if tc.retire {
								mounted.Set(false)
							}
						},
					})
				})
				outside = ui.Button("Outside")
				if tc.watch {
					ui.Watch(func() bool { return slices.Contains(selected.Get(), "fresh") }, func(fresh, _ bool) {
						if fresh {
							outside.Focus()
						}
					})
				}
			}, testkit.WithSize(440, 300), testkit.WithReduceMotion(tc.reduce))
			tt.SetLocale("en")
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Remove Code Search") {
				t.Fatal("missing initial focus")
			}
			tt.Key(0, ui.KeyDelete)
			if tc.retire {
				if _, ok := tt.AccessByRole(ui.RoleButton, "Remove Fresh"); ok {
					t.Fatal("retired control still present")
				}
				mounted.Set(true)
				tt.Frame()
			}
			fresh := tt.MustAccessByRole(ui.RoleButton, "Remove Fresh")
			if tc.locked {
				if !fresh.Disabled || control.FocusWithin() {
					t.Fatal("disabled catalog retained focus")
				}
				items.Set([]tag.AnimatedItem{{ID: "fresh", Label: "Fresh"}})
				tt.Frame()
			}
			external := tc.redirect || tc.watch
			wantFocus := !external && !tc.retire && !tc.locked
			check := func() {
				t.Helper()
				if tt.Focused("Remove Fresh") != wantFocus || control.FocusWithin() != wantFocus {
					t.Fatalf("replacement focus = %t, control focus = %t, want %t", tt.Focused("Remove Fresh"), control.FocusWithin(), wantFocus)
				}
				if external && !tt.Focused("Outside") {
					t.Fatal("host focus was taken back")
				}
			}
			check()
			tt.SettleMotion(time.Second)
			check()
		})
	}
}

func TestAnimatedTagsClearPressSurvivesUnrelatedUpdate(t *testing.T) {
	t.Run("unrelated_label_rename_pointer_and_space", func(t *testing.T) {
		items := ui.NewSignalFunc(sampleAnimatedItems()[:3], slices.Equal)
		selected := ui.NewSignalFunc([]string{"search"}, slices.Equal)
		changes := 0
		tt := testkit.New(t, func() {
			tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{
				ShowClear: true,
				OnChange:  func([]string) { changes++ },
			})
		}, testkit.WithSize(460, 300), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		clearPt := rectCenter(tt.MustAccessByRole(ui.RoleButton, "Clear").Bounds)
		tt.Press(clearPt, 0)
		renamed := slices.Clone(items.Peek())
		renamed[2].Label = "Git Renamed"
		items.Set(renamed)
		tt.Frame()
		tt.Release(clearPt)
		if changes != 1 || len(selected.Peek()) != 0 {
			t.Fatalf("pointer Clear swallowed after unrelated rename: changes=%d sel=%v", changes, selected.Peek())
		}

		// Repeat with keyboard Space while renaming unselected item.
		selected.Set([]string{"search"})
		tt.Frame()
		for range 6 {
			if tt.Focused("Clear") {
				break
			}
			tt.Key(0, ui.KeyTab)
		}
		if !tt.Focused("Clear") {
			t.Fatal("failed to focus Clear button")
		}
		tt.KeyPress(0, ui.KeySpace)
		renamed = slices.Clone(items.Peek())
		renamed[2].Label = "Git Renamed Again"
		items.Set(renamed)
		tt.Frame()
		tt.KeyRelease(0, ui.KeySpace)
		if changes != 2 || len(selected.Peek()) != 0 {
			t.Fatalf("Space Clear swallowed after unrelated rename: changes=%d sel=%v", changes, selected.Peek())
		}
	})

	t.Run("equal_selection_republish", func(t *testing.T) {
		items := ui.NewSignalFunc(sampleAnimatedItems()[:3], slices.Equal)
		selected := ui.NewSignalFunc([]string{"search"}, nil)
		changes := 0
		tt := testkit.New(t, func() {
			tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{
				ShowClear: true,
				OnChange:  func([]string) { changes++ },
			})
		}, testkit.WithSize(460, 300), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		clearPt := rectCenter(tt.MustAccessByRole(ui.RoleButton, "Clear").Bounds)
		tt.Press(clearPt, 0)
		selected.Set(slices.Clone(selected.Peek()))
		tt.Frame()
		tt.Release(clearPt)
		if changes != 1 || len(selected.Peek()) != 0 {
			t.Fatalf("Clear swallowed after equal selection republish: changes=%d sel=%v", changes, selected.Peek())
		}
	})

	t.Run("target_changed_or_locked_still_blocks", func(t *testing.T) {
		items := ui.NewSignalFunc(sampleAnimatedItems()[:3], slices.Equal)
		selected := ui.NewSignalFunc([]string{"search"}, slices.Equal)
		changes := 0
		tt := testkit.New(t, func() {
			tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{
				ShowClear: true,
				OnChange:  func([]string) { changes++ },
			})
		}, testkit.WithSize(460, 300), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		// A -> B during press blocks Clear.
		clearPt := rectCenter(tt.MustAccessByRole(ui.RoleButton, "Clear").Bounds)
		tt.Press(clearPt, 0)
		selected.Set([]string{"terminal"})
		tt.Frame()
		tt.Release(clearPt)
		if changes != 0 || !slices.Equal(selected.Peek(), []string{"terminal"}) {
			t.Fatalf("Clear did not block after target changed: changes=%d sel=%v", changes, selected.Peek())
		}

		// A -> B -> A during press still blocks Clear.
		tt.Press(clearPt, 0)
		selected.Set([]string{"search"})
		selected.Set([]string{"terminal"})
		tt.Frame()
		tt.Release(clearPt)
		if changes != 0 || !slices.Equal(selected.Peek(), []string{"terminal"}) {
			t.Fatalf("Clear did not block after A->B->A target flip: changes=%d sel=%v", changes, selected.Peek())
		}

		// Selected item becomes locked (and even unlocked again) during press blocks Clear.
		tt.Press(clearPt, 0)
		locked := slices.Clone(items.Peek())
		locked[1].Disabled = true
		items.Set(locked)
		unlocked := slices.Clone(items.Peek())
		unlocked[1].Disabled = false
		items.Set(unlocked)
		tt.Frame()
		tt.Release(clearPt)
		if changes != 0 || !slices.Equal(selected.Peek(), []string{"terminal"}) {
			t.Fatalf("Clear did not block after target lock toggle: changes=%d sel=%v", changes, selected.Peek())
		}
	})
}

func TestAnimatedTagsLabelUpdateReleasesPreviousPartition(t *testing.T) {
	oldIcon := new(ui.SVG)
	*oldIcon = *icons.Check()
	weakOld := weak.Make(oldIcon)
	items := ui.NewSignalFunc([]tag.AnimatedItem{
		{ID: "a", Label: "Old Label", Icon: oldIcon},
		{ID: "b", Label: "Second"},
	}, slices.Equal)
	oldIcon = nil
	selected := ui.NewSignalFunc([]string{"a"}, slices.Equal)
	tt := testkit.New(t, func() {
		tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{})
	}, testkit.WithSize(400, 240), testkit.WithReduceMotion(true))
	tt.Frame()

	// Keep IDs and order identical, replace icon and label.
	newIcon := new(ui.SVG)
	*newIcon = *icons.Sparkles()
	items.Set([]tag.AnimatedItem{
		{ID: "a", Label: "New Label", Icon: newIcon},
		{ID: "b", Label: "Second"},
	})
	tt.Frame()

	for range 6 {
		runtime.GC()
		if weakOld.Value() == nil {
			return
		}
	}
	t.Fatal("previous partition icon remained reachable after same-order label/icon update")
}

func TestAnimatedTagsDefaultClearCurrentAbsentIDBehavior(t *testing.T) {
	items := ui.NewSignalFunc([]tag.AnimatedItem{
		{ID: "search", Label: "Code Search"},
		{ID: "terminal", Label: "Terminal", Disabled: true},
	}, slices.Equal)
	selected := ui.NewSignalFunc([]string{"absent", "search", "terminal"}, slices.Equal)
	var lastChange []string
	changes := 0
	tt := testkit.New(t, func() {
		tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{
			ShowClear: true,
			OnChange: func(next []string) {
				changes++
				lastChange = slices.Clone(next)
			},
		})
	}, testkit.WithSize(440, 260), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	// Default Clear removes only unlocked catalog items, preserving both locked and absent IDs.
	tt.MustClick("Clear")
	if changes != 1 || !slices.Equal(selected.Peek(), []string{"absent", "terminal"}) || !slices.Equal(lastChange, []string{"absent", "terminal"}) {
		t.Fatalf("default Clear dropped absent or locked ID: changes=%d sel=%v onChange=%v", changes, selected.Peek(), lastChange)
	}

	// Single-item remove also retains absent IDs, and Clear hides when only absent IDs remain.
	selected.Set([]string{"absent", "search"})
	tt.Frame()
	tt.MustClick("Clear")
	if changes != 2 || !slices.Equal(selected.Peek(), []string{"absent"}) || !slices.Equal(lastChange, []string{"absent"}) {
		t.Fatalf("default Clear with absent+unlocked: changes=%d sel=%v onChange=%v", changes, selected.Peek(), lastChange)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Clear"); ok {
		t.Fatal("Clear appeared when only absent IDs remained selected")
	}
}

func TestAnimatedTagsCustomClearOutsideCatalog(t *testing.T) {
	items := ui.NewSignalFunc([]tag.AnimatedItem{{ID: "git", Label: "Git"}, {ID: "go", Label: "Go"}}, slices.Equal)
	selected := ui.NewSignalFunc([]string{"git"}, slices.Equal)
	calls := 0
	h := testkit.New(t, func() {
		tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{ShowClear: true, OnClear: func() { calls++ }})
	}, testkit.WithSize(440, 260), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	if _, ok := h.AccessByRole(ui.RoleButton, "Clear"); !ok {
		t.Fatal("missing initial Clear")
	}
	all := items.Peek()
	items.Set(all[1:])
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "Clear"); ok || !slices.Equal(selected.Peek(), []string{"git"}) {
		t.Fatal("filtering exposed Clear or lost the selection")
	}
	items.Set(all)
	h.Frame()
	h.MustClick("Clear")
	if calls != 1 {
		t.Fatalf("OnClear calls=%d", calls)
	}
}
