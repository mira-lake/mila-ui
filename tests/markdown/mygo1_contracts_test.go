package markdown_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func untrack2[A, B any](fn func() (A, B)) (A, B) {
	type pair struct {
		a A
		b B
	}
	res := ui.Untrack(func() pair {
		a, b := fn()
		return pair{a: a, b: b}
	})
	return res.a, res.b
}

func untrack3[A, B, C any](fn func() (A, B, C)) (A, B, C) {
	type triple struct {
		a A
		b B
		c C
	}
	res := ui.Untrack(func() triple {
		a, b, c := fn()
		return triple{a: a, b: b, c: c}
	})
	return res.a, res.b, res.c
}

// TestMarkdownOffWindowSafetyAndFirstReadReactivity verifies that State,
// FocusRailState, ImagePreview, ReadingMarkdown, and FormatJSON can be
// constructed and inspected outside a window without panicking, and that first
// tracked reads inside a reactive scope establish live subscriptions.
func TestMarkdownOffWindowSafetyAndFirstReadReactivity(t *testing.T) {

	// Nil receiver safety off-window.
	var nilState *markdownui.State
	if nilState.Scroll() != nil || nilState.WrapCode() || nilState.Revealed() ||
		nilState.View() != nil || nilState.ResolvedTheme() != nil ||
		len(nilState.Headings()) != 0 || nilState.ScrollToHeading("id", 0) ||
		nilState.NavigationHeading() != "" || nilState.FindOpen() ||
		nilState.FindQuery() != "" || nilState.FindCount() != 0 ||
		nilState.FindCurrent() != 0 || nilState.ScrollToAnchor("x") {
		t.Fatal("nil *State returned non-zero values")
	}
	nilState.SetWrapCode(true)
	nilState.SetFindOpen(true)
	nilState.SetFindQuery("x")
	nilState.Refresh()
	nilState.Close()

	var nilRail *markdownui.FocusRailState
	if nilRail.Scroll() != nil {
		t.Fatal("nil *FocusRailState returned non-nil Scroll")
	}
	if _, ok := nilRail.ActiveBlock(); ok {
		t.Fatal("nil *FocusRailState reported active block")
	}
	if _, _, ok := nilRail.Range(); ok {
		t.Fatal("nil *FocusRailState reported range")
	}
	nilRail.Close()

	var nilPrev *markdownui.ImagePreview
	if nilPrev.Scroll() != nil || nilPrev.IsOpen() || nilPrev.Apply(markdownui.MediaRequest{}, markdownui.MediaItem{}) {
		t.Fatal("nil *ImagePreview behaved as live")
	}
	nilPrev.Open(markdownui.MediaItem{})
	nilPrev.Close()
	nilPrev.Invalidate(markdownui.MediaRef{})

	// Zero-value off-window safety.
	var st markdownui.State
	if st.Scroll() == nil || st.WrapCode() || st.Revealed() || st.FindOpen() || st.FindCount() != 0 {
		t.Fatal("zero-value State off-window check failed")
	}
	var fr markdownui.FocusRailState
	if fr.Scroll() == nil {
		t.Fatal("zero-value FocusRailState off-window Scroll was nil")
	}
	var ip markdownui.ImagePreview
	if ip.Scroll() == nil || ip.IsOpen() {
		t.Fatal("zero-value ImagePreview off-window check failed")
	}
	_ = markdownui.ReadingMarkdown()

	// First tracked read inside a window must subscribe immediately.
	var wrapObserved, findOpenObserved, previewOpenObserved []bool
	var queryObserved []string
	h := testkit.New(t, func() {
		ui.Watch(st.WrapCode, func(v, _ bool) { wrapObserved = append(wrapObserved, v) })
		ui.Watch(st.FindOpen, func(v, _ bool) { findOpenObserved = append(findOpenObserved, v) })
		ui.Watch(st.FindQuery, func(v, _ string) { queryObserved = append(queryObserved, v) })
		ui.Watch(ip.IsOpen, func(v, _ bool) { previewOpenObserved = append(previewOpenObserved, v) })
		markdownui.MarkdownReader(&st, "# First\n\nBody text.", markdownui.MarkdownReaderOptions{Find: true, Controls: true})
		markdownui.ImagePreviewSurface(&ip)
	}, testkit.WithSize(480, 320))
	h.Frame()

	st.SetWrapCode(true)
	st.SetFindOpen(true)
	st.SetFindQuery("Body")
	ip.Open(markdownui.MediaItem{Name: "Chart"})
	h.Frame()

	if len(wrapObserved) < 2 || !wrapObserved[len(wrapObserved)-1] {
		t.Fatalf("first read of WrapCode did not subscribe: %v", wrapObserved)
	}
	if len(findOpenObserved) < 2 || !findOpenObserved[len(findOpenObserved)-1] {
		t.Fatalf("first read of FindOpen did not subscribe: %v", findOpenObserved)
	}
	if len(queryObserved) < 2 || queryObserved[len(queryObserved)-1] != "Body" {
		t.Fatalf("first read of FindQuery did not subscribe: %v", queryObserved)
	}
	if len(previewOpenObserved) < 2 || !previewOpenObserved[len(previewOpenObserved)-1] {
		t.Fatalf("first read of ImagePreview.IsOpen did not subscribe: %v", previewOpenObserved)
	}
}

// TestMarkdownCallerChainedDisabledPreserved verifies that internal dynamic
// DisabledFunc transitions (true -> false) never clear caller-chained .Disabled(true)
// on the returned root element.
func TestMarkdownCallerChainedDisabledPreserved(t *testing.T) {
	var st markdownui.State
	optDis := ui.NewSignal(true)
	h := testkit.New(t, func() {
		markdownui.MarkdownReader(&st, "# Title\n\n```go\nx := 1\n```\n", markdownui.MarkdownReaderOptions{
			CopySource:   true,
			CopyCode:     true,
			Controls:     true,
			Find:         true,
			DisabledFunc: optDis.Get,
		}).Disabled(true)
	}, testkit.WithSize(520, 360))
	h.SetLocale("en")
	h.Frame()

	optDis.Set(false)
	h.Frame()

	h.SetClipboard("keep")
	for _, label := range []string{"Copy original Markdown", "Wrap code lines", "Copy code"} {
		if btn, ok := h.AccessByRole(ui.RoleButton, label); ok {
			if !btn.Disabled {
				t.Errorf("caller-chained .Disabled(true) was cleared on %q after DisabledFunc true->false", label)
			}
			h.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
		}
	}
	if h.Clipboard() != "keep" || ui.Untrack(st.WrapCode) || ui.Untrack(st.FindOpen) {
		t.Fatalf("disabled reader mutated state: clip=%q wrap=%v find=%v",
			h.Clipboard(), ui.Untrack(st.WrapCode), ui.Untrack(st.FindOpen))
	}
}

// TestMarkdownZeroFrameAncestorDisableGuard verifies that disabling an ancestor
// in the same dispatch before pointer release synchronously blocks interactive
// actions on MarkdownReader controls and MediaCard buttons without waiting a frame.
func TestMarkdownZeroFrameAncestorDisableGuard(t *testing.T) {
	var st markdownui.State
	ancDis := ui.NewSignal(false)
	previewCalls := 0
	downloadCalls := 0

	h := testkit.New(t, func() {
		ui.Column().Disabled(ancDis).Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			markdownui.MarkdownReader(&st, "# Head\n\nBody.\n\n```go\nwork()\n```\n", markdownui.MarkdownReaderOptions{
				CopySource: true,
				CopyCode:   true,
				Controls:   true,
				Find:       true,
			})
			markdownui.MediaCard(markdownui.MediaItem{
				Name:       "pic.png",
				Preview:    func(markdownui.MediaRef) { previewCalls++ },
				OnDownload: func(markdownui.MediaRef) { downloadCalls++ },
			})
		})
	}, testkit.WithSize(560, 620))
	h.SetLocale("en")
	h.Frame()

	for _, label := range []string{"Copy original Markdown", "Wrap code lines", "Find in document", "Copy code", "Preview", "Download"} {
		t.Run(label, func(t *testing.T) {
			ancDis.Set(false)
			h.Frame()
			h.Frame()
			h.SetClipboard("keep")
			btn := h.MustAccessByRole(ui.RoleButton, label)
			pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
			h.Press(pt, 0)
			// Flip ancestor disabled synchronously WITHOUT running a frame before release.
			ancDis.Set(true)
			h.Release(pt)
			if h.Clipboard() != "keep" || ui.Untrack(st.WrapCode) || ui.Untrack(st.FindOpen) || previewCalls != 0 || downloadCalls != 0 {
				t.Fatalf("zero-frame ancestor disable failed to block %q: clip=%q wrap=%v find=%v prev=%d dl=%d",
					label, h.Clipboard(), ui.Untrack(st.WrapCode), ui.Untrack(st.FindOpen), previewCalls, downloadCalls)
			}
		})
	}
}

// TestMarkdownSiblingNonPrimaryButtonDoesNotStealClick verifies that pressing a
// primary button on sibling A, then pressing secondary/middle button (1 or 2) on
// control B, and releasing the non-primary button LAST never triggers B's action.
func TestMarkdownSiblingNonPrimaryButtonDoesNotStealClick(t *testing.T) {
	for _, btnCode := range []int{1, 2} {
		for _, targetLabel := range []string{"Copy original Markdown", "Wrap code lines", "Find in document", "Copy code", "Preview", "Download"} {
			t.Run(fmt.Sprintf("button=%d/%s", btnCode, targetLabel), func(t *testing.T) {
				var st markdownui.State
				sibClicks := 0
				previewCalls := 0
				downloadCalls := 0

				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.Button("Sibling A").OnClick(func() { sibClicks++ })
						markdownui.MarkdownReader(&st, "# Head\n\nBody.\n\n```go\nwork()\n```\n", markdownui.MarkdownReaderOptions{
							CopySource: true,
							CopyCode:   true,
							Controls:   true,
							Find:       true,
						})
						markdownui.MediaCard(markdownui.MediaItem{
							Name:       "pic.png",
							Preview:    func(markdownui.MediaRef) { previewCalls++ },
							OnDownload: func(markdownui.MediaRef) { downloadCalls++ },
						})
					})
				}, testkit.WithSize(560, 620))
				h.SetLocale("en")
				h.Frame()

				h.SetClipboard("keep")
				sib := h.MustAccessByRole(ui.RoleButton, "Sibling A")
				tgt := h.MustAccessByRole(ui.RoleButton, targetLabel)
				ptA := ui.Point{X: sib.Bounds.X + sib.Bounds.W/2, Y: sib.Bounds.Y + sib.Bounds.H/2}
				ptB := ui.Point{X: tgt.Bounds.X + tgt.Bounds.W/2, Y: tgt.Bounds.Y + tgt.Bounds.H/2}

				// Authentic sequence: primary press on A, non-primary press on B, primary release on B, non-primary release LAST on B.
				h.PressButton(ptA, 0, 1)
				h.PressButton(ptB, btnCode, 1)
				h.ReleaseButton(ptB, 0)
				h.ReleaseButton(ptB, btnCode)

				if h.Clipboard() != "keep" || ui.Untrack(st.WrapCode) || ui.Untrack(st.FindOpen) || previewCalls != 0 || downloadCalls != 0 {
					t.Fatalf("sibling button=%d capture triggered %q: clip=%q wrap=%v find=%v prev=%d dl=%d (sib=%d)",
						btnCode, targetLabel, h.Clipboard(), ui.Untrack(st.WrapCode), ui.Untrack(st.FindOpen), previewCalls, downloadCalls, sibClicks)
				}
			})
		}
	}
}

// TestMarkdownStateFuncDynamicNilIsolation verifies that when StateFunc returns
// nil it allocates an isolated local State rather than falling back to the static
// state argument, and swapping owners retires find/receipt state cleanly.
func TestMarkdownStateFuncDynamicNilIsolation(t *testing.T) {
	var staticSt, ownerA, ownerB markdownui.State
	ownerSig := ui.NewSignal[*markdownui.State](&ownerA)
	sourceSig := ui.NewSignal("Alpha match beta.\n\n```go\ncode()\n```\n")

	h := testkit.New(t, func() {
		markdownui.MarkdownReader(&staticSt, sourceSig, markdownui.MarkdownReaderOptions{
			StateFunc: ownerSig.Get,
			Find:      true,
			Controls:  true,
			CopyCode:  true,
		})
	}, testkit.WithSize(500, 320))
	h.SetLocale("en")
	h.Frame()

	h.MustClick("Wrap code lines")
	h.MustClick("Find in document")
	h.Type("match")
	h.Frame()
	if !ui.Untrack(ownerA.WrapCode) || !ui.Untrack(ownerA.FindOpen) || ui.Untrack(staticSt.WrapCode) {
		t.Fatal("ownerA mutation did not isolate from staticSt")
	}

	// Switch StateFunc to nil: must NOT fall back to staticSt.
	ownerSig.Set(nil)
	h.Frame()
	if ui.Untrack(ownerA.FindOpen) {
		t.Fatal("swapping away from ownerA did not retire its find session")
	}
	h.MustClick("Wrap code lines")
	if ui.Untrack(staticSt.WrapCode) {
		t.Fatal("dynamic StateFunc() == nil fell back to static state parameter")
	}
	if ui.Untrack(staticSt.View) != nil {
		t.Fatal("dynamic StateFunc() == nil mounted into static state parameter")
	}

	// Switch to ownerB: fresh clean state.
	ownerSig.Set(&ownerB)
	h.Frame()
	if ui.Untrack(ownerB.WrapCode) || ui.Untrack(ownerB.FindOpen) {
		t.Fatal("ownerB inherited state from nil fallback")
	}
}

// TestMarkdownFocusRailImmediateStopConditions verifies that FocusRail animation
// stops immediately with zero pending timers on every stop condition: !InView,
// !WindowActive, WindowHidden, Disabled, and ReduceMotion.
func TestMarkdownFocusRailImmediateStopConditions(t *testing.T) {
	for _, cond := range []string{"not-in-view", "window-inactive", "window-hidden", "disabled", "reduce-motion"} {
		t.Run(cond, func(t *testing.T) {
			var state markdownui.State
			outerScroll := ui.NewScrollState()
			disSig := ui.NewSignal(false)
			redSig := ui.NewSignal(false)

			h := testkit.New(t, func() {
				ui.ScrollView().TrackScroll(outerScroll).Style(s.Width(s.Fill), s.Height(260)).Children(func() {
					ui.Column().Disabled(disSig).Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
						markdownui.MarkdownReader(&state, focusRailTestDoc, markdownui.MarkdownReaderOptions{
							Height:           200,
							FocusRail:        true,
							ReduceMotionFunc: redSig.Get,
						})
					})
					ui.Box().Style(s.Height(900), s.NoShrink(true))
				})
			}, testkit.WithSize(480, 260))
			h.Frame()
			h.Frame()

			// Kick off focus-rail glide animation and verify the loop is genuinely active before stopping.
			maxY := ui.Untrack(state.Scroll().MaxY)
			state.Scroll().ScrollTo(0, min(maxY*0.4, maxY-20))
			h.Frame()
			h.Advance(16 * time.Millisecond)
			if !h.FrameRequested() {
				t.Fatalf("%s: expected active focus-rail animation loop before stop condition", cond)
			}

			switch cond {
			case "not-in-view":
				outerScroll.ScrollTo(0, 700)
			case "window-inactive":
				h.SetWindowActive(false)
			case "window-hidden":
				h.SetWindowHidden(true)
			case "disabled":
				disSig.Set(true)
				// Ancestor disable is sampled via host probe on paint then applied on next frame.
				h.Frame()
			case "reduce-motion":
				redSig.Set(true)
			}
			// First observation point right after the stop transition (no clock advance).
			h.Frame()

			if h.Timers() != 0 {
				t.Fatalf("%s left %d active timer(s) at first observation", cond, h.Timers())
			}
			if h.FrameRequested() {
				t.Fatalf("%s kept requesting frames at first observation", cond)
			}
			h.Advance(200 * time.Millisecond)
			if h.Timers() != 0 || h.FrameRequested() {
				t.Fatalf("%s resumed timers/frames after advancing: timers=%d frameReq=%v", cond, h.Timers(), h.FrameRequested())
			}
		})
	}
}

// TestMarkdownDynamicRawThemedUpdatesSurfaces verifies that bare ui.Themed(sig)
// renders dark and pure-black surfaces on Frame 0 and updates actual canvas and
// code pixels on live theme switches without losing state.
func TestMarkdownDynamicRawThemedUpdatesSurfaces(t *testing.T) {
	light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme

	// Frame-0 dark and pure-black verification directly under bare ui.Themed.
	for _, tc := range []struct {
		name string
		th   *ui.Theme
		want bool
	}{
		{"frame0-dark", dark, true},
		{"frame0-black", black, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st markdownui.State
			h := testkit.New(t, func() {
				ui.Themed(tc.th).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tc.th.Background)).Children(func() {
					markdownui.MarkdownReader(&st, "# Theme\n\nAlpha `inline`.\n\n```go\nconst x = 1\n```\n", markdownui.MarkdownReaderOptions{
						Find:   true,
						Height: 200,
					})
				})
			}, testkit.WithoutTheme(), testkit.WithSize(480, 260))
			h.SetLocale("en")
			h.Frame()
			if ui.Untrack(st.ResolvedTheme) == nil || ui.Untrack(st.ResolvedTheme).Dark != tc.want {
				t.Fatalf("%s: Frame-0 ResolvedTheme.Dark=%v, want %v", tc.name, ui.Untrack(st.ResolvedTheme), tc.want)
			}
			fence := h.MustAccessByRole(ui.RoleGroup, "Code, go")
			img := h.Image()
			cx := int(fence.Bounds.X + 8)
			cy := int(fence.Bounds.Y + fence.Bounds.H - 8)
			px := img.RGBAAt(cx, cy)
			if px.R > 80 || px.G > 80 || px.B > 80 {
				t.Fatalf("%s: Frame-0 code fence pixel (%d,%d) was bright %+v (expected dark surface)", tc.name, cx, cy, px)
			}
			if tc.name == "frame0-black" {
				blackTok := theme.TokensFor(black)
				mCol, _ := untrack2(st.FindColors)
				if mCol != blackTok.Accent.Blue.SurfacePressed {
					t.Fatalf("frame0-black MatchColor = %v, want %v", mCol, blackTok.Accent.Blue.SurfacePressed)
				}
			}
		})
	}

	themeSig := ui.NewSignal(light)
	var st markdownui.State
	h := testkit.New(t, func() {
		ui.Themed(themeSig).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			markdownui.MarkdownReader(&st, "# Theme\n\nAlpha `inline`.\n\n```go\nconst x = 1\n```\n", markdownui.MarkdownReaderOptions{
				Find:   true,
				Height: 200,
			})
		})
	}, testkit.WithoutTheme(), testkit.WithSize(480, 260))
	h.SetLocale("en")
	h.Frame()
	if ui.Untrack(st.ResolvedTheme).Dark {
		t.Fatal("initial light bare ui.Themed resolved as dark")
	}
	lightImg := cloneImage(h.Image())
	fenceRect := h.MustAccessByRole(ui.RoleGroup, "Code, go").Bounds

	themeSig.Set(dark)
	h.Frame()
	h.Frame()
	if !ui.Untrack(st.ResolvedTheme).Dark {
		t.Fatal("switching bare ui.Themed to dark did not update ResolvedTheme")
	}
	darkImg := cloneImage(h.Image())
	if countDiffPixels(lightImg, darkImg, fenceRect) == 0 {
		t.Fatal("switching bare ui.Themed from light to dark did not update code fence pixels")
	}

	themeSig.Set(black)
	h.Frame()
	h.Frame()
	blackTok := theme.TokensFor(black)
	mCol, _ := untrack2(st.FindColors)
	if mCol != blackTok.Accent.Blue.SurfacePressed {
		t.Fatalf("OLED bare ui.Themed MatchColor = %v, want %v", mCol, blackTok.Accent.Blue.SurfacePressed)
	}
}

// TestMarkdownShortcutAvoidsOtherTextInputs verifies that pressing Cmd+F while
// focused inside an unrelated text input mounted INSIDE the reader's Actions
// slot (so key events genuinely bubble to the reader root) does not hijack
// focus into the reader's find bar.
func TestMarkdownShortcutAvoidsOtherTextInputs(t *testing.T) {
	var st markdownui.State
	otherSig := ui.NewSignal("")

	h := testkit.New(t, func() {
		markdownui.MarkdownReader(&st, "Some prose text.", markdownui.MarkdownReaderOptions{
			Find:   true,
			Height: 160,
			Actions: func() {
				ui.TextInput(otherSig).Label("Other field").Style(s.Width(120))
			},
		})
	}, testkit.WithSize(460, 260))
	h.SetLocale("en")
	h.Frame()

	h.MustFocus("Other field")
	h.Key(ui.Cmd, ui.KeyF)
	if ui.Untrack(st.FindOpen) {
		t.Fatal("Cmd+F while focused in reader-descendant text input opened MarkdownReader find")
	}
	if !h.Focused("Other field") {
		t.Fatal("Cmd+F stole focus from reader-descendant text input")
	}
}

// TestMarkdownRTLAndLiveLocaleSwitching verifies that FocusRail and MarkdownReader
// mirror insets cleanly in RTL and update labels reactively on locale switches.
func TestMarkdownRTLAndLiveLocaleSwitching(t *testing.T) {
	var st markdownui.State
	source := "# Section\n\n" + strings.Repeat("Reading line for RTL layout.\n\n", 14) + "```go\nrun()\n```\n"
	h := testkit.New(t, func() {
		markdownui.MarkdownReader(&st, source, markdownui.MarkdownReaderOptions{
			Title:        "Doc",
			Height:       180,
			FocusRail:    true,
			CopySource:   true,
			CopyCode:     true,
			Controls:     true,
			Find:         true,
			ReduceMotion: true,
			Style:        codeblock.CodeStyleMila,
		})
	}, testkit.WithSize(480, 280), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.Frame()

	if _, ok := h.AccessByRole(ui.RoleButton, "Copy original Markdown"); !ok {
		t.Fatal("missing English CopySource label")
	}
	ltrFence := h.MustAccessByRole(ui.RoleGroup, "Code, go")

	h.SetDirection(ui.RightToLeft)
	h.SetLocale("zh-Hans")
	h.Frame()
	h.Frame()

	if _, ok := h.AccessByRole(ui.RoleButton, "复制原始Markdown"); !ok {
		t.Fatal("live locale switch did not update CopySource label to zh-Hans")
	}
	rtlFence := h.MustAccessByRole(ui.RoleGroup, "代码，go")
	if !(rtlFence.Bounds.X < ltrFence.Bounds.X) {
		t.Fatalf("RTL did not mirror FocusRail gutter from left to right: ltrX=%g rtlX=%g", ltrFence.Bounds.X, rtlFence.Bounds.X)
	}
}

func TestReaderRebuildKeepsNewViewAndRetiresOldOwner(t *testing.T) {
	var st markdownui.State
	version := ui.NewSignal(1)
	h := testkit.New(t, func() {
		ui.DynamicOn(version.Get, func(n int) {
			if n == 0 {
				return
			}
			markdownui.MarkdownReader(&st, fmt.Sprintf("# Report %d\n\nBody", n), markdownui.MarkdownReaderOptions{
				CopySource: true, ReduceMotion: true, TrackHeadings: true,
			})
		})
	}, testkit.WithSize(520, 300))
	h.SetLocale("en")
	h.Frame()
	for i := 1; i <= 3; i++ {
		view := st.View()
		title := fmt.Sprintf("Report %d", i)
		if view == nil || !view.Element.Valid() || st.ResolvedTheme() == nil || !h.HasText(title) {
			t.Fatalf("lost mounted reader for %q, visible=%t", title, h.HasText(title))
		}
		h.MustClick("Copy original Markdown")
		if !strings.Contains(h.Clipboard(), title) || h.Timers() == 0 {
			t.Fatalf("copy feedback for %q did not start", title)
		}
		h.MoveTo(ui.Point{X: 12, Y: 220})
		if i == 3 {
			version.Set(0)
		} else {
			version.Set(i + 1)
		}
		h.Frame()
		h.Frame()
		if view.Element.Valid() || h.Timers() != 0 {
			t.Errorf("old reader %d survived replacement, valid=%t, timers=%d", i, view.Element.Valid(), h.Timers())
		}
	}
	if st.View() != nil || st.ResolvedTheme() != nil {
		t.Fatal("unmount retained the reader")
	}
}

func TestFocusRailRebuildKeepsNewGeometry(t *testing.T) {
	var rail markdownui.FocusRailState
	height := ui.NewSignal(52)
	h := testkit.New(t, func() {
		ui.DynamicOn(height.Get, func(n int) {
			if n == 0 {
				return
			}
			markdownui.FocusRail(&rail, markdownui.FocusRailOptions{
				Enabled: true, ReduceMotion: true, Height: 140,
			}, func(sc *markdownui.FocusRailScope) {
				sc.Track("row", func() { ui.Box().Style(s.Width(s.Fill), s.Height(float32(n))) })
			})
		})
	}, testkit.WithSize(350, 180))
	for _, n := range []int{52, 75, 60, 0} {
		height.Set(n)
		h.Frame()
		h.Frame()
		b, ok := untrack2(rail.ActiveBlock)
		if ok != (n > 0) || ok && b.Bottom-b.Top != float32(n) {
			t.Fatalf("height %d, active block %+v, ok %t", n, b, ok)
		}
	}
}
