package tag_test

import (
	"context"
	"image"
	"image/color"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func rectCenter(r ui.Rect) ui.Point {
	return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

func TestTagReleaseGuardAncestorDisabledKeepFocusAndFocusShift(t *testing.T) {
	for _, keepFocus := range []bool{false, true} {
		name := "normal"
		if keepFocus {
			name = "keep-focus"
		}
		t.Run(name, func(t *testing.T) {
			router := ui.NewRouter("/start")
			ancestorDis := ui.NewSignal(false)
			checked := ui.NewSignal(false)
			selected := ui.NewSignalFunc([]string{"go", "rust"}, slices.Equal)
			items := []tag.AnimatedItem{
				{ID: "go", Label: "Go"},
				{ID: "rust", Label: "Rust"},
				{ID: "zig", Label: "Zig"},
			}
			closeCount := 0
			checkChanges := 0
			customClearCount := 0
			useCustomClear := ui.NewSignal(false)

			var otherBtn ui.Element
			tt := testkit.New(t, func() {
				router.View(func(route *ui.Route) {
					ui.Column().Style(s.Padding(12), s.Gap(8), s.Width(420)).Children(func() {
						otherBtn = ui.Button("Other")
						if route.Path() == "/dest" {
							ui.Text("Routed Dest")
						}
						host := ui.Column().Style(s.Gap(8)).Disabled(ancestorDis)
						if keepFocus {
							host.KeepFocus()
						}
						host.Children(func() {
							ui.Row().Style(s.Gap(8)).Children(func() {
								tag.LinkTag("RouteLink", "/dest", tag.LinkTagOptions{})
								tag.LinkTag("ExtLink", "https://example.com/guard", tag.LinkTagOptions{External: true})
								tag.Tag("CloseMe", tag.Options{
									CloseLabel: prop.Str("Close CloseMe"),
									OnClose:    func() { closeCount++ },
								})
								tag.CheckableTag(checked, "Filter", tag.Options{}).OnChange(func() {
									checkChanges++
								})
							})
							ui.Show(useCustomClear, func() {
								tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{
									ShowClear: true,
									OnClear:   func() { customClearCount++ },
								})
							}, func() {
								tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{
									ShowClear: true,
								})
							})
						})
					})
				})
			}, testkit.WithSize(460, 360), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			if keepFocus {
				otherBtn.Focus()
				tt.Frame()
			}

			// 1. Pre-frame ancestor disable between Press and Release blocks every control.
			routePt := rectCenter(tt.MustAccessByRole(ui.RoleLink, "RouteLink").Bounds)
			tt.Press(routePt, 0)
			ancestorDis.Set(true)
			tt.Release(routePt)
			if tt.HasText("Routed Dest") {
				t.Fatal("ancestor-disabled relative LinkTag navigated on release")
			}
			ancestorDis.Set(false)
			tt.Frame()

			extPt := rectCenter(tt.MustAccessByRole(ui.RoleLink, "ExtLink").Bounds)
			tt.Press(extPt, 0)
			ancestorDis.Set(true)
			tt.Release(extPt)
			if len(tt.OpenedURLs()) != 0 {
				t.Fatalf("ancestor-disabled external LinkTag opened URLs: %v", tt.OpenedURLs())
			}
			ancestorDis.Set(false)
			tt.Frame()

			closePt := rectCenter(tt.MustAccessByRole(ui.RoleButton, "Close CloseMe").Bounds)
			tt.Press(closePt, 0)
			ancestorDis.Set(true)
			tt.Release(closePt)
			if closeCount != 0 {
				t.Fatalf("ancestor-disabled Tag close fired %d times", closeCount)
			}
			ancestorDis.Set(false)
			tt.Frame()

			checkPt := rectCenter(tt.MustAccessByRole(ui.RoleCheckBox, "Filter").Bounds)
			tt.Press(checkPt, 0)
			ancestorDis.Set(true)
			tt.Release(checkPt)
			if checked.Peek() || checkChanges != 0 {
				t.Fatalf("ancestor-disabled CheckableTag mutated: checked=%v changes=%d", checked.Peek(), checkChanges)
			}
			ancestorDis.Set(false)
			tt.Frame()

			clearPt := rectCenter(tt.MustAccessByRole(ui.RoleButton, "Clear").Bounds)
			tt.Press(clearPt, 0)
			ancestorDis.Set(true)
			tt.Release(clearPt)
			if !slices.Equal(selected.Peek(), []string{"go", "rust"}) {
				t.Fatalf("ancestor-disabled AnimatedTags default Clear mutated selected: %v", selected.Peek())
			}
			ancestorDis.Set(false)
			tt.Frame()

			useCustomClear.Set(true)
			tt.Frame()
			clearPt = rectCenter(tt.MustAccessByRole(ui.RoleButton, "Clear").Bounds)
			tt.Press(clearPt, 0)
			ancestorDis.Set(true)
			tt.Release(clearPt)
			if customClearCount != 0 {
				t.Fatalf("ancestor-disabled AnimatedTags OnClear fired %d times", customClearCount)
			}
			ancestorDis.Set(false)
			useCustomClear.Set(false)
			tt.Frame()

			addZigPt := rectCenter(tt.MustAccessByRole(ui.RoleButton, "Add Zig").Bounds)
			tt.Press(addZigPt, 0)
			ancestorDis.Set(true)
			tt.Release(addZigPt)
			if slices.Contains(selected.Peek(), "zig") {
				t.Fatalf("ancestor-disabled AnimatedTags available pill mutated selected: %v", selected.Peek())
			}
			ancestorDis.Set(false)
			tt.Frame()

			remGoPt := rectCenter(tt.MustAccessByRole(ui.RoleButton, "Remove Go").Bounds)
			tt.Press(remGoPt, 0)
			ancestorDis.Set(true)
			tt.Release(remGoPt)
			if !slices.Contains(selected.Peek(), "go") {
				t.Fatalf("ancestor-disabled AnimatedTags selected pill mutated selected: %v", selected.Peek())
			}
			ancestorDis.Set(false)
			tt.Frame()

			// 2. Legitimate programmatic focus shift mid-press while enabled must NOT block activation.
			tt.Press(checkPt, 0)
			otherBtn.Focus()
			tt.Release(checkPt)
			if !checked.Peek() || checkChanges != 1 {
				t.Fatalf("CheckableTag blocked after legitimate focus shift: checked=%v changes=%d", checked.Peek(), checkChanges)
			}

			tt.Press(closePt, 0)
			otherBtn.Focus()
			tt.Release(closePt)
			if closeCount != 1 {
				t.Fatalf("Tag close blocked after legitimate focus shift: count=%d", closeCount)
			}

			tt.Press(extPt, 0)
			otherBtn.Focus()
			tt.Release(extPt)
			if len(tt.OpenedURLs()) != 1 {
				t.Fatalf("external LinkTag blocked after legitimate focus shift: urls=%v", tt.OpenedURLs())
			}

			tt.Press(addZigPt, 0)
			otherBtn.Focus()
			tt.Release(addZigPt)
			if !slices.Contains(selected.Peek(), "zig") {
				t.Fatalf("AnimatedTags pill blocked after legitimate focus shift: selected=%v", selected.Peek())
			}

			clearPt = rectCenter(tt.MustAccessByRole(ui.RoleButton, "Clear").Bounds)
			tt.Press(clearPt, 0)
			otherBtn.Focus()
			tt.Release(clearPt)
			if len(selected.Peek()) != 0 {
				t.Fatalf("AnimatedTags Clear blocked after legitimate focus shift: selected=%v", selected.Peek())
			}

			tt.Press(routePt, 0)
			otherBtn.Focus()
			tt.Release(routePt)
			if !tt.HasText("Routed Dest") {
				t.Fatal("relative LinkTag blocked after legitimate focus shift")
			}
		})
	}
}

func TestTagOffElementReleaseDoesNotSwallowKeyboardWithoutPostDrain(t *testing.T) {
	t.Run("immediate-keyboard-before-post-drain", func(t *testing.T) {
		checked := ui.NewSignal(false)
		changes := 0
		armRehover := false
		rehoverFired := false

		var outsideEl ui.Element
		var tt *testkit.Harness
		tt = testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Gap(16)).Children(func() {
				tag.CheckableTag(checked, "OptIn", tag.Options{}).OnChange(func() {
					changes++
				})
				outsideEl = ui.Box().Style(s.Size(80, 28)).OnHover(func(in bool) {
					if !in || !armRehover {
						return
					}
					armRehover = false
					rehoverFired = true
					// Runs inside PointerUp's rehover strictly BEFORE Release's Frame drains c.Post.
					tt.Key(0, ui.KeySpace)
				})
			})
		}, testkit.WithSize(240, 140), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

		cbPt := rectCenter(tt.MustAccessByRole(ui.RoleCheckBox, "OptIn").Bounds)
		outBounds := outsideEl.LayoutBounds()
		outPt := ui.Point{X: outBounds.X + outBounds.W/2, Y: outBounds.Y + outBounds.H/2}

		tt.Press(cbPt, 0)
		armRehover = true
		tt.Release(outPt)
		if !rehoverFired {
			t.Fatal("pre-Post rehover hook did not fire")
		}
		if !checked.Peek() || changes != 1 {
			t.Fatalf("Space activation before Post drain failed: checked=%v changes=%d", checked.Peek(), changes)
		}
	})

	t.Run("disabled-off-element-release-then-reenable-keyboard", func(t *testing.T) {
		ancestorDis := ui.NewSignal(false)
		checked := ui.NewSignal(false)
		changes := 0
		closed := 0
		var cbEl, closeTag ui.Element

		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Gap(12)).Disabled(ancestorDis).Children(func() {
				cbEl = tag.CheckableTag(checked, "OptIn", tag.Options{}).OnChange(func() {
					changes++
				})
				closeTag = tag.Tag("Removable", tag.Options{
					CloseLabel: prop.Str("Remove Removable"),
					OnClose:    func() { closed++ },
				})
			})
		}, testkit.WithSize(240, 140), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		_ = closeTag

		cbPt := rectCenter(tt.MustAccessByRole(ui.RoleCheckBox, "OptIn").Bounds)
		outPt := ui.Point{X: 2, Y: 2}

		tt.Press(cbPt, 0)
		ancestorDis.Set(true)
		tt.Release(outPt)
		ancestorDis.Set(false)
		tt.Frame()
		cbEl.Focus()
		tt.Frame()
		tt.Key(0, ui.KeySpace)
		if !checked.Peek() || changes != 1 {
			t.Fatalf("Space activation after disabled off-element release failed: checked=%v changes=%d", checked.Peek(), changes)
		}

		closePt := rectCenter(tt.MustAccessByRole(ui.RoleButton, "Remove Removable").Bounds)
		tt.Press(closePt, 0)
		ancestorDis.Set(true)
		tt.Release(outPt)
		ancestorDis.Set(false)
		tt.Frame()
		tt.MustFocus("Remove Removable")
		tt.Key(0, ui.KeyEnter)
		if closed != 1 {
			t.Fatalf("Enter activation on Tag close after disabled off-element release failed: closed=%d", closed)
		}
	})
}

func TestTagSymbolicPaletteColorSeedResolvesBeforeToneDerivation(t *testing.T) {
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	subTheme := ui.NewSignal(dark.Theme)
	checked := ui.NewSignal(true)
	selectedSym := ui.NewSignalFunc([]string{"danger"}, slices.Equal)
	selectedLit := ui.NewSignalFunc([]string{"danger"}, slices.Equal)

	tt := testkit.New(t, func() {
		ui.Themed(subTheme).Style(s.Size(s.Fill, s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			litDanger := func() s.Color { return subTheme.Get().Resolve(s.Palette.Danger) }
			litSuccess := func() s.Color { return subTheme.Get().Resolve(s.Palette.Success) }

			ui.Row().Style(s.Gap(8)).Children(func() {
				tag.Tag("SymTag", tag.Options{Color: tagColor(s.Palette.Danger), Variant: tag.Solid}).Label("SymTag")
				tag.Tag("LitTag", tag.Options{Color: litDanger, Variant: tag.Solid}).Label("LitTag")
				tag.CheckableTag(checked, "SymCheck", tag.Options{Color: tagColor(s.Palette.Success), Variant: tag.Solid}).Label("SymCheck")
				tag.CheckableTag(checked, "LitCheck", tag.Options{Color: litSuccess, Variant: tag.Solid}).Label("LitCheck")
				tag.LinkTag("SymLink", "/a", tag.LinkTagOptions{Color: tagColor(s.Palette.Danger), Variant: tag.Solid}).Label("SymLink")
				tag.LinkTag("LitLink", "/b", tag.LinkTagOptions{Color: litDanger, Variant: tag.Solid}).Label("LitLink")
			})
			ui.Row().Style(s.Gap(8)).Children(func() {
				tag.AnimatedTags(selectedSym, []tag.AnimatedItem{{ID: "danger", Label: "SymAnim", Color: s.Palette.Danger}}, tag.AnimatedTagsOptions{
					Variant: tag.Solid,
				})
				tag.AnimatedTags(selectedLit, func() []tag.AnimatedItem {
					return []tag.AnimatedItem{{ID: "danger", Label: "LitAnim", Color: litDanger()}}
				}, tag.AnimatedTagsOptions{
					Variant: tag.Solid,
				})
			})
		})
	}, testkit.WithSize(560, 220), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	checkMatch := func(phase string) {
		t.Helper()
		tt.SettleFrames(2)
		img := tt.Image()
		sample := func(r ui.Rect) color.RGBA {
			return img.RGBAAt(int(r.X+r.W/2), int(r.Y+2))
		}
		pairs := [][2]string{
			{"SymTag", "LitTag"},
			{"SymCheck", "LitCheck"},
			{"SymLink", "LitLink"},
		}
		for _, pair := range pairs {
			symPx := sample(tt.MustFind(pair[0]))
			litPx := sample(tt.MustFind(pair[1]))
			if symPx != litPx {
				t.Fatalf("%s %s (%v) != %s (%v)", phase, pair[0], symPx, pair[1], litPx)
			}
			// Symbolic Danger/Success must retain hue, never collapse to neutral black seed.
			if symPx.R == symPx.G && symPx.G == symPx.B {
				t.Fatalf("%s %s collapsed to achromatic seed pixel %v", phase, pair[0], symPx)
			}
		}
		symAnim := sample(tt.MustAccessByRole(ui.RoleButton, "Remove SymAnim").Bounds)
		litAnim := sample(tt.MustAccessByRole(ui.RoleButton, "Remove LitAnim").Bounds)
		if symAnim != litAnim {
			t.Fatalf("%s AnimatedTags symbolic (%v) != literal (%v)", phase, symAnim, litAnim)
		}
		if symAnim.R == symAnim.G && symAnim.G == symAnim.B {
			t.Fatalf("%s AnimatedTags symbolic seed collapsed to achromatic pixel %v", phase, symAnim)
		}
	}

	checkMatch("dark-subtree")
	subTheme.Set(light.Theme)
	checkMatch("light-subtree")
}

func TestAnimatedTagsInitiallyOffscreenDoesNotRunTransitions(t *testing.T) {
	selected := ui.NewSignalFunc([]string{"search"}, slices.Equal)
	items := ui.NewSignalFunc([]tag.AnimatedItem{
		{ID: "search", Label: "Code Search"},
		{ID: "term", Label: "Terminal"},
		{ID: "git", Label: "Git Worktree"},
	}, slices.Equal)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(400, 220), s.Overflow(s.Scroll)).Children(func() {
			ui.Column().Style(s.Width(360), s.Padding(12), s.Gap(8), s.NoShrink(true)).Children(func() {
				ui.Box().Style(s.Height(600), s.NoShrink(true))
				tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{ShowClear: true})
			})
		})
	}, testkit.WithSize(400, 220), testkit.WithMode(theme.AppearanceDark))
	tt.SetLocale("en")
	tt.SettleFrames(2)

	if tt.Animating() || tt.FrameRequested() {
		t.Fatalf("offscreen AnimatedTags left frames pending at rest: animating=%v frameReq=%v", tt.Animating(), tt.FrameRequested())
	}

	// Mutate both items and selected while confirmed offscreen: zero transitions should start.
	statsBefore := tt.Stats()
	items.Set([]tag.AnimatedItem{
		{ID: "search", Label: "Code Search"},
		{ID: "term", Label: "Terminal"},
		{ID: "git", Label: "Git Worktree"},
		{ID: "sql", Label: "SQL Query"},
	})
	selected.Set([]string{"search", "term", "sql"})
	tt.Frame()
	if tt.Animating() {
		t.Fatal("offscreen AnimatedTags started animation on mutation")
	}
	tt.Advance(200 * time.Millisecond)
	statsAfter := tt.Stats()
	if tt.Animating() || tt.FrameRequested() || statsAfter.Moved != statsBefore.Moved {
		t.Fatalf("offscreen AnimatedTags ran transitions on mutation: animating=%v frameReq=%v moved=%d->%d frames=%d->%d",
			tt.Animating(), tt.FrameRequested(), statsBefore.Moved, statsAfter.Moved, statsBefore.Frames, statsAfter.Frames)
	}
	if statsAfter.Frames-statsBefore.Frames > 2 {
		t.Fatalf("offscreen AnimatedTags scheduled animation frames across 200ms: frames %d -> %d",
			statsBefore.Frames, statsAfter.Frames)
	}

	// Scroll AnimatedTags into view: settled state renders without spurious animation,
	// and the next visible transfer animates normally.
	tt.Scroll(ui.Point{X: 180, Y: 110}, 0, 700)
	tt.SettleFrames(2)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Remove SQL Query"); !ok {
		t.Fatal("newly selected offscreen tag not visible after scrolling into view")
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Fatalf("scrolling AnimatedTags into view left spurious animation: animating=%v frameReq=%v", tt.Animating(), tt.FrameRequested())
	}

	tt.MustClick("Remove Terminal")
	if !tt.Animating() && !tt.FrameRequested() {
		t.Fatal("visible AnimatedTags transfer after scroll-in did not animate")
	}
	tt.SettleMotion(2 * time.Second)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("visible AnimatedTags transfer did not settle")
	}
}

func TestLinkTagDynamicSubtreeThemeSyncsSurfaceTextIconAndFocusRing(t *testing.T) {
	glyph, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path fill="currentColor" d="M0 0H16V16H0Z"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	subTheme := ui.NewSignal(dark.Theme)

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Size(s.Fill, s.Fill), s.Padding(12), s.Gap(16)).Children(func() {
			ui.Themed(subTheme).Style(s.Padding(12)).Children(func() {
				tag.LinkTag("Dynamic", "https://example.com/dyn", tag.LinkTagOptions{
					Tone:     tagTone(tag.Neutral),
					Variant:  tag.Subtle,
					Icon:     tagIcon(glyph),
					External: true,
				})
			})
			ui.Themed(black.Theme).Style(s.Padding(12)).Children(func() {
				tag.LinkTag("StaticOLED", "https://example.com/ref", tag.LinkTagOptions{
					Tone:     tagTone(tag.Neutral),
					Variant:  tag.Subtle,
					Icon:     tagIcon(glyph),
					External: true,
				})
			})
		})
	}, testkit.WithSize(420, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	tt.SettleFrames(2)
	dynBounds := tt.MustAccessByRole(ui.RoleLink, "Dynamic").Bounds
	darkBg := tt.Image().RGBAAt(int(dynBounds.X+22), int(dynBounds.Y+dynBounds.H/2))

	// Switch unregistered dynamic ui.Themed(subTheme) from Dark to OLED Black.
	subTheme.Set(black.Theme)
	tt.SettleFrames(2)

	dynBounds = tt.MustAccessByRole(ui.RoleLink, "Dynamic").Bounds
	refBounds := tt.MustAccessByRole(ui.RoleLink, "StaticOLED").Bounds
	img := tt.Image()

	dynBg := img.RGBAAt(int(dynBounds.X+22), int(dynBounds.Y+dynBounds.H/2))
	refBg := img.RGBAAt(int(refBounds.X+22), int(refBounds.Y+refBounds.H/2))
	if dynBg != refBg || dynBg == darkBg {
		t.Fatalf("LinkTag dynamic subtree bg mismatch: dark=%v dyn=%v refOLED=%v", darkBg, dynBg, refBg)
	}

	dynIcon := img.RGBAAt(int(dynBounds.X+12), int(dynBounds.Y+dynBounds.H/2))
	refIcon := img.RGBAAt(int(refBounds.X+12), int(refBounds.Y+refBounds.H/2))
	if dynIcon != refIcon {
		t.Fatalf("LinkTag dynamic subtree icon mismatch: dyn=%v refOLED=%v", dynIcon, refIcon)
	}

	dynBorder := img.RGBAAt(int(dynBounds.X+dynBounds.W/2), int(dynBounds.Y))
	refBorder := img.RGBAAt(int(refBounds.X+refBounds.W/2), int(refBounds.Y))
	if dynBorder != refBorder {
		t.Fatalf("LinkTag dynamic subtree border mismatch: dyn=%v refOLED=%v", dynBorder, refBorder)
	}

	// Verify keyboard focus ring syncs to the switched OLED theme too.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Dynamic") {
		t.Fatal("Tab did not focus Dynamic LinkTag")
	}
	dynFocusRing := tt.Image().RGBAAt(int(dynBounds.X+dynBounds.W/2), int(dynBounds.Y-2))

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("StaticOLED") {
		t.Fatal("Tab did not focus StaticOLED LinkTag")
	}
	refFocusRing := tt.Image().RGBAAt(int(refBounds.X+refBounds.W/2), int(refBounds.Y-2))

	if dynFocusRing != refFocusRing {
		t.Fatalf("LinkTag dynamic subtree focus ring mismatch: dyn=%v refOLED=%v", dynFocusRing, refFocusRing)
	}

	// Verify native LinkTag Enter activation still works after subtree theme switch.
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if got := tt.OpenedURLs(); len(got) != 1 || got[0] != "https://example.com/dyn" {
		t.Fatalf("OpenedURLs after subtree theme switch = %v, want [https://example.com/dyn]", got)
	}
}

func TestAnimatedTagsListValueConsumerForms(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		selected := ui.NewSignalFunc([]string{"a"}, slices.Equal)
		sliceItems := []tag.AnimatedItem{{ID: "a", Label: "SliceA"}, {ID: "b", Label: "SliceB"}}
		var readerItems ui.Reader[[]tag.AnimatedItem] = ui.NewSignalFunc([]tag.AnimatedItem{
			{ID: "a", Label: "ReaderA"},
			{ID: "b", Label: "ReaderB"},
		}, slices.Equal)
		keySig := ui.NewSignal(1)

		tt := testkit.New(t, func() {
			asyncItems := ui.NewAsync(keySig.Get, func(_ context.Context, _ int) ([]tag.AnimatedItem, error) {
				return []tag.AnimatedItem{{ID: "a", Label: "AsyncA"}, {ID: "b", Label: "AsyncB"}}, nil
			})
			ui.Column().Style(s.Padding(12), s.Gap(8), s.Width(360)).Children(func() {
				tag.AnimatedTags(selected, sliceItems, tag.AnimatedTagsOptions{})
				tag.AnimatedTags(selected, readerItems.Get, tag.AnimatedTagsOptions{})
				tag.AnimatedTags(selected, asyncItems, tag.AnimatedTagsOptions{})
			})
		}, testkit.WithSize(400, 640), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		synctest.Wait()
		tt.Frame()
		tt.MustAccessByRole(ui.RoleButton, "Add SliceB")
		tt.MustAccessByRole(ui.RoleButton, "Add ReaderB")
		tt.MustClick("Add AsyncB")
		if !slices.Contains(selected.Peek(), "b") {
			t.Fatalf("clicking Async-backed AnimatedTags item did not select b: %v", selected.Peek())
		}
	})
}

func TestTagSwappingNonNilIconsRepaints(t *testing.T) {
	iconSig := ui.NewSignal(icons.BookOpen())
	closeSig := ui.NewSignal(icons.X())
	var linkEl, tagEl ui.Element

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(12), s.Align(s.Start)).Children(func() {
			linkEl = tag.LinkTag("Docs", "https://example.com/docs", tag.LinkTagOptions{
				Icon: iconSig.Get,
			})
			tagEl = tag.Tag("Filter", tag.Options{
				Icon:      iconSig.Get,
				CloseIcon: closeSig.Get,
				OnClose:   func() {},
			})
		})
	}, testkit.WithSize(260, 120), testkit.WithMode(theme.AppearanceDark))

	diffPixels := func(a, b *image.RGBA, r ui.Rect) int {
		x0, y0 := max(0, int(r.X)), max(0, int(r.Y))
		x1, y1 := min(a.Bounds().Max.X, int(r.X+r.W)), min(a.Bounds().Max.Y, int(r.Y+r.H))
		n := 0
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
					n++
				}
			}
		}
		return n
	}

	before := image.NewRGBA(tt.Image().Bounds())
	copy(before.Pix, tt.Image().Pix)
	lb := linkEl.Bounds()
	tb := tagEl.Bounds()

	iconSig.Set(icons.TriangleAlert())
	closeSig.Set(icons.Check())
	tt.Frame()
	after := tt.Image()

	linkIconRect := ui.Rect{X: lb.X, Y: lb.Y, W: 24, H: lb.H}
	tagIconRect := ui.Rect{X: tb.X, Y: tb.Y, W: 24, H: tb.H}
	tagCloseRect := ui.Rect{X: tb.X + tb.W - 24, Y: tb.Y, W: 24, H: tb.H}

	if d := diffPixels(before, after, linkIconRect); d == 0 {
		t.Fatal("swapping LinkTag Icon between two non-nil SVGs produced zero pixel change (skipped repaint)")
	}
	if d := diffPixels(before, after, tagIconRect); d == 0 {
		t.Fatal("swapping Tag Icon between two non-nil SVGs produced zero pixel change")
	}
	if d := diffPixels(before, after, tagCloseRect); d == 0 {
		t.Fatal("swapping Tag CloseIcon between two non-nil SVGs produced zero pixel change")
	}
	tt.AssertClean()
}

func TestTagCloseKeyRepeatFiresOnce(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  ui.Key
	}{
		{"delete", ui.KeyDelete},
		{"backspace", ui.KeyBackspace},
		{"enter", ui.KeyEnter},
		{"space", ui.KeySpace},
	} {
		t.Run(tc.name, func(t *testing.T) {
			closes := 0
			tt := testkit.New(t, func() {
				ui.Box().Style(s.Padding(12)).Children(func() {
					tag.Tag("Keep", tag.Options{
						OnClose: func() { closes++ },
					})
				})
			}, testkit.WithSize(240, 80))
			tt.SetLocale("en")

			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Remove Keep") {
				t.Fatal("Tab did not focus close button")
			}

			// Single hold with repeats must fire OnClose once.
			tt.KeyPress(0, tc.key)
			tt.KeyRepeat(0, tc.key)
			tt.KeyRepeat(0, tc.key)
			tt.KeyRelease(0, tc.key)
			if closes != 1 {
				t.Fatalf("%s press+2 repeats+release triggered %d OnClose calls, want 1", tc.name, closes)
			}

			// A second independent press must fire a second time (no time debounce).
			tt.KeyPress(0, tc.key)
			tt.KeyRelease(0, tc.key)
			if closes != 2 {
				t.Fatalf("second independent %s press resulted in %d OnClose calls, want 2", tc.name, closes)
			}
		})
	}
}

func TestTagSecondaryButtonStealDoesNotActivateOnPrimaryRelease(t *testing.T) {
	closeA, closeB := 0, 0
	checkA, checkB := ui.NewSignal(false), ui.NewSignal(false)
	router := ui.NewRouter("/")

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Gap(8)).Children(func() {
				tag.Tag("TagA", tag.Options{OnClose: func() { closeA++ }})
				tag.Tag("TagB", tag.Options{OnClose: func() { closeB++ }})
			})
			ui.Row().Style(s.Gap(8)).Children(func() {
				tag.CheckableTag(checkA, "CheckA", tag.Options{})
				tag.CheckableTag(checkB, "CheckB", tag.Options{})
			})
			router.View(func(r *ui.Route) {
				switch r.Path() {
				case "/a":
					ui.Text("PageA")
				case "/b":
					ui.Text("PageB")
				default:
					ui.Row().Style(s.Gap(8)).Children(func() {
						tag.LinkTag("LinkA", "/a", tag.LinkTagOptions{})
						tag.LinkTag("LinkB", "/b", tag.LinkTagOptions{})
					})
				}
			})
		})
	}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	closeAPt := rectCenter(tt.MustAccessByRole(ui.RoleButton, "Remove TagA").Bounds)
	closeBPt := rectCenter(tt.MustAccessByRole(ui.RoleButton, "Remove TagB").Bounds)
	checkAPt := rectCenter(tt.MustAccessByRole(ui.RoleCheckBox, "CheckA").Bounds)
	checkBPt := rectCenter(tt.MustAccessByRole(ui.RoleCheckBox, "CheckB").Bounds)
	linkAPt := rectCenter(tt.MustAccessByRole(ui.RoleLink, "LinkA").Bounds)
	linkBPt := rectCenter(tt.MustAccessByRole(ui.RoleLink, "LinkB").Bounds)

	for _, btn := range []int{1, 2} {
		// Cross-target and same-target secondary press followed by primary release on closable tags.
		for _, pair := range [][2]ui.Point{{closeAPt, closeBPt}, {closeBPt, closeBPt}} {
			tt.PressButton(pair[0], 0, 1)
			tt.PressButton(pair[1], btn, 1)
			tt.ReleaseButton(pair[1], 0)
			tt.ReleaseButton(pair[1], btn)
			tt.Frame()
			if closeA != 0 || closeB != 0 {
				t.Fatalf("button %d steal triggered OnClose: closeA=%d closeB=%d", btn, closeA, closeB)
			}
		}

		// Cross-target and same-target on CheckableTag.
		for _, pair := range [][2]ui.Point{{checkAPt, checkBPt}, {checkBPt, checkBPt}} {
			tt.PressButton(pair[0], 0, 1)
			tt.PressButton(pair[1], btn, 1)
			tt.ReleaseButton(pair[1], 0)
			tt.ReleaseButton(pair[1], btn)
			tt.Frame()
			if checkA.Peek() || checkB.Peek() {
				t.Fatalf("button %d steal toggled CheckableTag: checkA=%v checkB=%v", btn, checkA.Peek(), checkB.Peek())
			}
		}

		// Cross-target and same-target on LinkTag.
		for _, pair := range [][2]ui.Point{{linkAPt, linkBPt}, {linkBPt, linkBPt}} {
			tt.PressButton(pair[0], 0, 1)
			tt.PressButton(pair[1], btn, 1)
			tt.ReleaseButton(pair[1], 0)
			tt.ReleaseButton(pair[1], btn)
			tt.Frame()
			if tt.HasText("PageA") || tt.HasText("PageB") {
				t.Fatalf("button %d steal navigated LinkTag: texts=%v", btn, tt.Texts())
			}
		}
	}

	// Normal primary clicks must still work afterward.
	tt.ClickAt(closeBPt)
	tt.Frame()
	if closeB != 1 {
		t.Fatalf("normal close click after steal: closeB=%d, want 1", closeB)
	}
	tt.ClickAt(checkBPt)
	tt.Frame()
	if !checkB.Peek() {
		t.Fatal("normal CheckableTag click after steal did not toggle")
	}
	tt.ClickAt(linkBPt)
	tt.Frame()
	if !tt.HasText("PageB") {
		t.Fatalf("normal LinkTag click after steal did not navigate: texts=%v", tt.Texts())
	}
}
