package markdown_test

import (
	"fmt"
	"image"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func countDiffPixels(a, b *image.RGBA, r ui.Rect) int {
	if a == nil || b == nil {
		return 0
	}
	bounds := a.Bounds().Intersect(b.Bounds())
	x0 := max(bounds.Min.X, int(math.Floor(float64(r.X))))
	y0 := max(bounds.Min.Y, int(math.Floor(float64(r.Y))))
	x1 := min(bounds.Max.X, int(math.Ceil(float64(r.X+r.W))))
	y1 := min(bounds.Max.Y, int(math.Ceil(float64(r.Y+r.H))))
	diff := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				diff++
			}
		}
	}
	return diff
}

func TestMarkdownDeepInlineNestingStaticStreamingHeadingAndFind(t *testing.T) {
	deepHeading := "# " + strings.Repeat("*", 500) + "DeepHeading" + strings.Repeat("*", 500)
	deepPara := strings.Repeat("*", 1200) + "DeepStarTarget" + strings.Repeat("*", 1200)
	deepBrackets := strings.Repeat("[", 800) + "DeepBracketTarget" + strings.Repeat("](https://example.com)", 800)
	fullDoc := deepHeading + "\n\nNormal paragraph.\n\n" + deepPara + "\n\n" + deepBrackets + "\n"

	var st markdownui.State
	srcSig := ui.NewSignal(deepHeading + "\n\n" + strings.Repeat("*", 600) + "StreamPart")
	streamingSig := ui.NewSignal(true)

	h := testkit.New(t, func() {
		markdownui.MarkdownReader(&st, srcSig, markdownui.MarkdownReaderOptions{
			StreamingFunc: streamingSig.Get,
			Find:          true,
			TrackHeadings: true,
			CopySource:    true,
			Height:        260,
			ReduceMotion:  true,
		})
	}, testkit.WithSize(560, 360), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	// Streaming update with deep nesting completes cleanly.
	srcSig.Set(fullDoc)
	streamingSig.Set(false)
	h.Frame()
	h.Frame()

	heads := ui.Untrack(st.Headings)
	if len(heads) != 1 || !strings.Contains(heads[0].Label, "DeepHeading") {
		t.Fatalf("expected deep heading outline entry, got %+v", heads)
	}

	// Find must locate visible text inside normal prose, deep emphasis, and deep brackets.
	st.SetFindOpen(true)
	for _, q := range []string{"Normal paragraph", "DeepStarTarget", "DeepBracketTarget"} {
		st.SetFindQuery(q)
		h.Frame()
		if ui.Untrack(st.FindCount) != 1 {
			t.Fatalf("query %q: FindCount = %d, want 1", q, ui.Untrack(st.FindCount))
		}
	}

	// CopySource must still copy 100% verbatim original source without guard escapes.
	h.SetClipboard("")
	h.MustClick("Copy original Markdown")
	if h.Clipboard() != fullDoc {
		t.Fatalf("CopySource altered original source: got len=%d want len=%d", len(h.Clipboard()), len(fullDoc))
	}
}

func TestImagePreviewZeroFrameAnchorDisableAndHijack(t *testing.T) {
	pic := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1024, 512)))

	// 1. Zero-frame ancestor disable across caller action slot (pointer + Enter + Space), Escape, and X.
	for _, trigger := range []string{"slot-pointer", "slot-enter", "slot-space", "escape", "close-x"} {
		t.Run("zero-frame-disable/"+trigger, func(t *testing.T) {
			var p markdownui.ImagePreview
			disSig := ui.NewSignal(false)
			slotCalls := 0
			item := markdownui.MediaItem{
				Ref:        markdownui.MediaRef{Position: "p1"},
				Name:       "Diagram",
				Picture:    pic,
				OnDownload: func(markdownui.MediaRef) {},
			}
			req := p.Open(item)

			h := testkit.New(t, func() {
				ui.Column().Disabled(disSig).Children(func() {
					markdownui.ImagePreviewSurface(&p, func() {
						ui.Button("Inspect asset").OnClick(func() { slotCalls++ })
					})
				})
			}, testkit.WithSize(900, 850), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			switch trigger {
			case "slot-pointer":
				pt := previewButtonCenter(t, h, "Inspect asset")
				h.Press(pt, 0)
				disSig.Set(true) // Zero frames before release.
				h.Release(pt)
			case "slot-enter":
				focusPreviewButton(t, h, "Inspect asset")
				disSig.Set(true)
				h.Key(0, ui.KeyEnter)
			case "slot-space":
				focusPreviewButton(t, h, "Inspect asset")
				disSig.Set(true)
				h.Key(0, ui.KeySpace)
			case "escape":
				disSig.Set(true)
				h.Key(0, ui.KeyEscape)
			case "close-x":
				pt := previewButtonCenter(t, h, "Close panel")
				h.Press(pt, 0)
				disSig.Set(true)
				h.Release(pt)
			}

			if slotCalls != 0 {
				t.Fatalf("%s: caller action fired %d times while anchor was zero-frame disabled", trigger, slotCalls)
			}
			if ui.Untrack(p.Request).Generation != req.Generation || !ui.Untrack(p.IsOpen) {
				t.Fatalf("%s: zero-frame ancestor disable allowed close/dismiss (open=%v gen=%d want=%d)",
					trigger, ui.Untrack(p.IsOpen), ui.Untrack(p.Request).Generation, req.Generation)
			}

			// Re-enable before probe retires the opening and confirm normal commit works again.
			disSig.Set(false)
			h.Frame()
			h.Frame()
			h.MustClick("Inspect asset")
			if slotCalls != 1 {
				t.Fatalf("%s: caller action did not work after re-enabling (calls=%d)", trigger, slotCalls)
			}
			if trigger == "escape" {
				h.Key(0, ui.KeyEscape)
			} else {
				h.MustClick("Close panel")
			}
			if ui.Untrack(p.IsOpen) {
				t.Fatalf("%s: preview did not close normally after re-enabling", trigger)
			}
		})
	}

	// 2. Sibling non-primary capture (button=1 and 2, A != B, non-primary released LAST)
	// across the entire preview control set: Fit, Actual size, Zoom in, Zoom out,
	// Back to top left, Download original, Close panel (X), and caller action slot.
	targets := []string{
		"Inspect asset",
		"Close panel",
		"Fit",
		"Actual size",
		"Zoom in",
		"Zoom out",
		"Back to top left",
		"Download original",
	}
	for _, btnCode := range []int{1, 2} {
		for _, target := range targets {
			t.Run(fmt.Sprintf("hijack-btn%d/%s", btnCode, target), func(t *testing.T) {
				var p markdownui.ImagePreview
				slotCalls := 0
				dlCalls := 0
				item := markdownui.MediaItem{
					Ref:        markdownui.MediaRef{Position: "p2"},
					Name:       "Diagram",
					Picture:    pic,
					OnDownload: func(markdownui.MediaRef) { dlCalls++ },
				}
				req := p.Open(item)

				h := testkit.New(t, func() {
					markdownui.ImagePreviewSurface(&p, func() {
						ui.Button("Inspect asset").OnClick(func() { slotCalls++ })
					})
				}, testkit.WithSize(900, 850), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				// Start at 100% and scrolled so Fit, Zoom in, Zoom out, Back to top left all have observable effects if wrongly triggered.
				if target == "Fit" || target == "Back to top left" {
					h.MustClick("Actual size")
					img := h.MustAccessByRole(ui.RoleImage, "Diagram")
					h.Scroll(ui.Point{X: img.Bounds.X + 20, Y: img.Bounds.Y + 20}, 40, 40)
					h.Frame()
				}
				sxBefore, syBefore := ui.Untrack(p.Scroll().X), ui.Untrack(p.Scroll().Y)

				siblingLabel := "Fit"
				if target == "Fit" {
					siblingLabel = "Actual size"
				}
				ptA := previewButtonCenter(t, h, siblingLabel)
				ptB := previewButtonCenter(t, h, target)

				h.PressButton(ptA, 0, 1)
				h.PressButton(ptB, btnCode, 1)
				h.ReleaseButton(ptB, 0)
				h.ReleaseButton(ptB, btnCode)
				h.Frame()

				if slotCalls != 0 || dlCalls != 0 || !ui.Untrack(p.IsOpen) || ui.Untrack(p.Request).Generation != req.Generation {
					t.Fatalf("hijack triggered %q: slot=%d dl=%d open=%v gen=%d",
						target, slotCalls, dlCalls, ui.Untrack(p.IsOpen), ui.Untrack(p.Request).Generation)
				}
				if target == "Fit" || target == "Back to top left" {
					if ui.Untrack(p.Scroll().X) != sxBefore || ui.Untrack(p.Scroll().Y) != syBefore {
						t.Fatalf("hijack reset scroll on %q", target)
					}
				} else {
					wantPreviewScale(t, h, "50%")
				}

				// Confirm a genuine fresh click still works cleanly afterward.
				h.MustClick(target)
				switch target {
				case "Inspect asset":
					if slotCalls != 1 {
						t.Fatalf("fresh click on caller slot failed: calls=%d", slotCalls)
					}
				case "Close panel":
					if ui.Untrack(p.IsOpen) {
						t.Fatal("fresh click on Close panel failed")
					}
				case "Download original":
					if dlCalls != 1 {
						t.Fatalf("fresh click on Download original failed: calls=%d", dlCalls)
					}
				}
			})
		}
	}
}

func TestMarkdownPressHoldSourceAndOwnerSwitchGuards(t *testing.T) {
	// 1. Hold CopySource on Doc A -> switch source to Doc B -> release: clipboard stays initial; fresh click copies Doc B.
	t.Run("copy-source-hold-switch", func(t *testing.T) {
		var st markdownui.State
		docA := "# Doc A\n\nAlpha content.\n"
		docB := "# Doc B\n\nBeta content.\n"
		srcSig := ui.NewSignal(docA)
		h := testkit.New(t, func() {
			markdownui.MarkdownReader(&st, srcSig, markdownui.MarkdownReaderOptions{CopySource: true})
		}, testkit.WithSize(520, 300))
		h.SetLocale("en")
		h.Frame()

		h.SetClipboard("initial")
		btn := h.MustAccessByRole(ui.RoleButton, "Copy original Markdown")
		pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
		h.Press(pt, 0)
		srcSig.Set(docB)
		h.Release(pt)
		if h.Clipboard() != "initial" {
			t.Fatalf("holding CopySource across source switch copied %q instead of keeping initial", h.Clipboard())
		}
		h.MustClick("Copy original Markdown")
		if h.Clipboard() != docB {
			t.Fatalf("fresh click did not copy Doc B: got %q", h.Clipboard())
		}
	})

	// 2. Hold Fence Copy on Code A -> switch source to Code B -> release: clipboard stays initial; fresh click copies Code B.
	t.Run("fence-copy-hold-switch", func(t *testing.T) {
		var st markdownui.State
		srcSig := ui.NewSignal("```go\nval := \"A\"\n```\n")
		h := testkit.New(t, func() {
			markdownui.MarkdownReader(&st, srcSig, markdownui.MarkdownReaderOptions{CopyCode: true})
		}, testkit.WithSize(520, 300))
		h.SetLocale("en")
		h.Frame()

		h.SetClipboard("initial")
		btn := h.MustAccessByRole(ui.RoleButton, "Copy code")
		pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
		h.Press(pt, 0)
		srcSig.Set("```go\nval := \"B\"\n```\n")
		h.Release(pt)
		if h.Clipboard() != "initial" {
			t.Fatalf("holding Fence Copy across source switch copied %q", h.Clipboard())
		}
		h.MustClick("Copy code")
		if h.Clipboard() != "val := \"B\"\n" {
			t.Fatalf("fresh click did not copy Code B: got %q", h.Clipboard())
		}
	})

	// 3. Hold Find Next -> switch source -> release: must not advance match on new doc.
	// Also test full source replacement collapses non-empty find selection, while same-doc append preserves it.
	t.Run("find-nav-hold-and-selection-collapse", func(t *testing.T) {
		var st markdownui.State
		srcSig := ui.NewSignal("hit one and hit two.")
		h := testkit.New(t, func() {
			markdownui.MarkdownReader(&st, srcSig, markdownui.MarkdownReaderOptions{Find: true, Height: 200})
		}, testkit.WithSize(520, 300))
		h.SetLocale("en")
		h.Frame()

		st.SetFindOpen(true)
		st.SetFindQuery("hit")
		h.Frame()
		h.Frame()
		if ui.Untrack(st.FindCurrent) != 1 || ui.Untrack(st.FindCount) != 2 {
			t.Fatalf("unexpected initial find state %d/%d", ui.Untrack(st.FindCurrent), ui.Untrack(st.FindCount))
		}

		nextBtn := h.MustAccessByRole(ui.RoleButton, "Next match")
		pt := ui.Point{X: nextBtn.Bounds.X + nextBtn.Bounds.W/2, Y: nextBtn.Bounds.Y + nextBtn.Bounds.H/2}
		h.Press(pt, 0)
		srcSig.Set("other hit alpha and hit beta and hit gamma.")
		h.Release(pt)
		h.Frame()
		if ui.Untrack(st.FindCurrent) != 1 || ui.Untrack(st.FindCount) != 3 {
			t.Fatalf("stale release advanced match on new doc: %d/%d", ui.Untrack(st.FindCurrent), ui.Untrack(st.FindCount))
		}

		// Select all in find field via Cmd+F, then append to same doc: typing replaces selection because selection survived append.
		h.Key(ui.Cmd, ui.KeyF)
		srcSig.Set(srcSig.Peek() + " extra hit.")
		h.Frame()
		h.Type("beta")
		h.Frame()
		if ui.Untrack(st.FindQuery) != "beta" {
			t.Fatalf("same-doc append unexpectedly collapsed find selection: query=%q", ui.Untrack(st.FindQuery))
		}

		// Select all in find field via Cmd+F, then replace with completely different doc: selection must collapse!
		h.Key(ui.Cmd, ui.KeyF)
		srcSig.Set("Brand new document beta2.")
		h.Frame()
		h.Type("2")
		h.Frame()
		if ui.Untrack(st.FindQuery) != "2beta" && ui.Untrack(st.FindQuery) != "beta2" {
			t.Fatalf("full doc replacement did not collapse non-empty selection: query=%q", ui.Untrack(st.FindQuery))
		}
	})

	// 4. Same-dispatch StateFunc switch (no frame between switch and action) blocks stale owner writes.
	t.Run("same-dispatch-statefunc-switch", func(t *testing.T) {
		var staticSt, ownerA, ownerB markdownui.State
		ownerSig := ui.NewSignal[*markdownui.State](&ownerA)
		h := testkit.New(t, func() {
			markdownui.MarkdownReader(&staticSt, "# A\n\nAlpha.\n", markdownui.MarkdownReaderOptions{
				StateFunc:  ownerSig.Get,
				CopySource: true,
				Controls:   true,
				Find:       true,
			})
		}, testkit.WithSize(520, 300))
		h.SetLocale("en")
		h.Frame()

		h.SetClipboard("initial")
		wrapBtn := h.MustAccessByRole(ui.RoleButton, "Wrap code lines")
		pt := ui.Point{X: wrapBtn.Bounds.X + wrapBtn.Bounds.W/2, Y: wrapBtn.Bounds.Y + wrapBtn.Bounds.H/2}
		h.Press(pt, 0)
		// Flip ownerSig to ownerB synchronously WITHOUT running a frame before release.
		ownerSig.Set(&ownerB)
		h.Release(pt)
		if ui.Untrack(ownerA.WrapCode) || ui.Untrack(ownerB.WrapCode) {
			t.Fatalf("same-dispatch StateFunc switch mutated wrap state: A=%v B=%v",
				ui.Untrack(ownerA.WrapCode), ui.Untrack(ownerB.WrapCode))
		}

		// Same-dispatch StateFunc switch while old find field is focused must not write to old or new state.
		ownerSig.Set(&ownerA)
		h.Frame()
		ownerA.SetFindOpen(true)
		ownerA.SetFindQuery("alpha")
		h.Frame()
		h.MustFocus("Find text")
		ownerSig.Set(&ownerB)
		h.Type("stale")
		h.Frame()
		if ui.Untrack(ownerA.FindQuery) != "alpha" {
			t.Fatalf("typing into old find field after same-dispatch owner switch mutated ownerA: got %q", ui.Untrack(ownerA.FindQuery))
		}
		if ui.Untrack(ownerB.FindQuery) != "" {
			t.Fatalf("typing into old find field leaked into ownerB: got %q", ui.Untrack(ownerB.FindQuery))
		}

		// Same-dispatch StateFunc -> nil without intervening Frame keeps staticSt isolated.
		h.Frame()
		wrapBtn = h.MustAccessByRole(ui.RoleButton, "Wrap code lines")
		pt = ui.Point{X: wrapBtn.Bounds.X + wrapBtn.Bounds.W/2, Y: wrapBtn.Bounds.Y + wrapBtn.Bounds.H/2}
		h.Press(pt, 0)
		ownerSig.Set(nil)
		h.Release(pt)
		if ui.Untrack(staticSt.WrapCode) || ui.Untrack(ownerB.WrapCode) {
			t.Fatalf("same-dispatch StateFunc -> nil leaked into static/old state: static=%v B=%v",
				ui.Untrack(staticSt.WrapCode), ui.Untrack(ownerB.WrapCode))
		}
	})
}

func TestMarkdownStateFuncRepeatedSwitchDoesNotAccumulateKeyHandlers(t *testing.T) {
	states := make([]markdownui.State, 60)
	ownerSig := ui.NewSignal(&states[0])

	h := testkit.New(t, func() {
		markdownui.MarkdownReader(nil, "Searchable alpha text.", markdownui.MarkdownReaderOptions{
			StateFunc: ownerSig.Get,
			Find:      true,
			Height:    180,
		})
	}, testkit.WithSize(460, 240))
	h.SetLocale("en")
	h.Frame()

	for i := 1; i < len(states); i++ {
		ownerSig.Set(&states[i])
		h.Frame()
	}

	// Focus the active reader body, send unrelated key, then Cmd+F and verify ONLY the final generation opens Find.
	prose := h.MustFind("Searchable alpha text.")
	h.ClickAt(ui.Point{X: prose.X + 8, Y: prose.Y + prose.H/2})
	h.Key(0, ui.KeyA)
	h.Key(ui.Cmd, ui.KeyF)
	h.Frame()

	last := len(states) - 1
	if !ui.Untrack(states[last].FindOpen) {
		t.Fatal("final StateFunc owner did not open Find on Cmd+F")
	}
	for i := 0; i < last; i++ {
		if ui.Untrack(states[i].FindOpen) {
			t.Fatalf("retired owner %d opened Find after StateFunc moved on", i)
		}
	}
}

func TestMarkdownDynamicFindEnableIndexesExistingAndNewBlocks(t *testing.T) {
	var st markdownui.State
	findSig := ui.NewSignal(false)
	srcSig := ui.NewSignal("# Intro\n\nExisting alpha paragraph here.\n\n```go\nalpha := 1\n```\n")

	h := testkit.New(t, func() {
		markdownui.MarkdownReader(&st, srcSig, markdownui.MarkdownReaderOptions{
			FindFunc: findSig.Get,
			Height:   240,
		})
	}, testkit.WithSize(500, 320))
	h.SetLocale("en")
	h.Frame()

	proseRect := h.MustFind("Existing alpha paragraph here.")
	beforeImg := cloneImage(h.Image())

	// Enable Find WITHOUT modifying document source.
	findSig.Set(true)
	h.Frame()
	st.SetFindOpen(true)
	st.SetFindQuery("alpha")
	h.Frame()
	h.Frame()

	if ui.Untrack(st.FindCount) != 2 || ui.Untrack(st.FindCurrent) != 1 {
		t.Fatalf("existing blocks were not indexed when FindFunc turned true: %d/%d",
			ui.Untrack(st.FindCurrent), ui.Untrack(st.FindCount))
	}
	if countDiffPixels(beforeImg, h.Image(), proseRect) == 0 {
		t.Fatal("existing paragraph did not paint highlight after FindFunc turned true")
	}

	// Append a new paragraph and verify it is indexed too.
	srcSig.Set(srcSig.Peek() + "\nAppended alpha line.\n")
	h.Frame()
	h.Frame()
	if ui.Untrack(st.FindCount) != 3 {
		t.Fatalf("newly appended paragraph was not indexed: FindCount=%d want 3", ui.Untrack(st.FindCount))
	}
}

func TestMarkdownPublicSetFindOpenPreAndPostMount(t *testing.T) {
	for _, timing := range []string{"pre-mount", "post-mount"} {
		t.Run(timing, func(t *testing.T) {
			var st markdownui.State
			if timing == "pre-mount" {
				st.SetFindOpen(true)
			}
			h := testkit.New(t, func() {
				markdownui.MarkdownReader(&st, "Alpha target beta target gamma.", markdownui.MarkdownReaderOptions{
					Find:   true,
					Height: 200,
				})
			}, testkit.WithSize(480, 280))
			h.SetLocale("en")
			h.Frame()

			if timing == "post-mount" {
				st.SetFindOpen(true)
				h.Frame()
			}

			if _, ok := h.AccessByRole(ui.RoleTextField, "Find text"); !ok {
				t.Fatalf("%s: SetFindOpen(true) did not render the find text input", timing)
			}
			h.MustFocus("Find text")
			h.Type("target")
			h.Frame()
			if ui.Untrack(st.FindCount) != 2 || ui.Untrack(st.FindCurrent) != 1 {
				t.Fatalf("%s: typing in find input yielded %d/%d", timing, ui.Untrack(st.FindCurrent), ui.Untrack(st.FindCount))
			}

			// Close via public setter and reopen.
			st.SetFindOpen(false)
			h.Frame()
			if _, ok := h.AccessByRole(ui.RoleTextField, "Find text"); ok {
				t.Fatalf("%s: SetFindOpen(false) kept find input mounted", timing)
			}
			if st.FindCurrent() != 0 || st.FindCount() != 0 {
				t.Fatalf("SetFindOpen(false) left results at %d/%d, want 0/0", st.FindCurrent(), st.FindCount())
			}
			st.SetFindOpen(true)
			h.Frame()
			if _, ok := h.AccessByRole(ui.RoleTextField, "Find text"); !ok {
				t.Fatalf("%s: reopening via SetFindOpen(true) did not render find input", timing)
			}
		})
	}
}

func TestMarkdownStreamingRevealStopCancelsTimerImmediately(t *testing.T) {
	for _, stopMode := range []string{"paused", "reduce-motion", "window-hidden"} {
		t.Run(stopMode, func(t *testing.T) {
			var st markdownui.State
			st.Native.Reveal = &nativemd.Reveal{Unit: nativemd.ByWord, CatchUp: time.Second, Fade: time.Second}
			pausedSig := ui.NewSignal(false)
			redSig := ui.NewSignal(false)
			src := "Selectable historical sentence here.\n\n" +
				strings.Repeat("Streaming word ", 25) +
				"\n\n```go\nopenFence := true\n"
			srcSig := ui.NewSignal(src)

			h := testkit.New(t, func() {
				markdownui.MarkdownReader(&st, srcSig, markdownui.MarkdownReaderOptions{
					Streaming:        true,
					PausedFunc:       pausedSig.Get,
					ReduceMotionFunc: redSig.Get,
					CopyCode:         true,
					Height:           260,
				})
			}, testkit.WithSize(560, 340))
			h.SetLocale("en")
			h.Frame()
			h.Advance(64 * time.Millisecond)

			if h.Timers() == 0 || ui.Untrack(st.Revealed) {
				t.Fatalf("%s: expected active reveal timer before stop (timers=%d revealed=%v)",
					stopMode, h.Timers(), ui.Untrack(st.Revealed))
			}

			// Drag-select visible historical text while reveal is still running.
			lineRect := h.MustFind("Selectable historical sentence here.")
			h.Drag(
				ui.Point{X: lineRect.X + 2, Y: lineRect.Y + lineRect.H/2},
				ui.Point{X: lineRect.X + lineRect.W - 2, Y: lineRect.Y + lineRect.H/2},
			)
			if v := ui.Untrack(st.View); v == nil || len(ui.Untrack(v.Element.SelectedTexts)) == 0 {
				t.Fatalf("%s: expected non-empty selection before stop", stopMode)
			}

			// Trigger stop condition WITHOUT changing source and WITHOUT advancing clock.
			switch stopMode {
			case "paused":
				pausedSig.Set(true)
			case "reduce-motion":
				redSig.Set(true)
			case "window-hidden":
				h.SetWindowHidden(true)
			}
			h.Frame()

			if h.Timers() != 0 {
				t.Fatalf("%s: active reveal timer was not cancelled synchronously (timers=%d)", stopMode, h.Timers())
			}
			if !ui.Untrack(st.Revealed) {
				t.Fatalf("%s: reader was not marked Revealed immediately on stop", stopMode)
			}
			// Streaming syntax must remain intact (open fence Copy button remains disabled).
			if copyBtn, ok := h.AccessByRole(ui.RoleButton, "Copy code"); ok && !copyBtn.Disabled {
				t.Fatalf("%s: stopping reveal prematurely closed streaming code fence", stopMode)
			}

			// Historical selection must remain copyable via Cmd+C.
			if stopMode == "window-hidden" {
				h.SetWindowHidden(false)
				h.Frame()
			}
			h.SetClipboard("")
			h.Key(ui.Cmd, ui.KeyC)
			if !strings.Contains(h.Clipboard(), "Selectable") {
				t.Fatalf("%s: historical selection was lost on reveal stop: clipboard=%q", stopMode, h.Clipboard())
			}
		})
	}
}

func TestMarkdownLiveThemeStyleAndBodySizeUpdatesNativeLayoutAndPixels(t *testing.T) {
	var st markdownui.State
	h1ScaleSig := ui.NewSignal[float32](1.6)
	bodySizeSig := ui.NewSignal[float32](14)
	styleSig := ui.NewSignal(codeblock.CodeStyleMila)

	h := testkit.New(t, func() {
		markdownui.MarkdownReader(&st, "# Resizable Heading\n\nBody paragraph text.\n\n```go\nfunc main() { return }\n```\n", markdownui.MarkdownReaderOptions{
			ThemeFunc: func() *nativemd.Theme {
				th := &nativemd.Theme{}
				th.Headings[0].Size = h1ScaleSig.Get()
				th.Headings[0].Weight = 600
				return th
			},
			BodySizeFunc: bodySizeSig.Get,
			StyleFunc:    styleSig.Get,
			Find:         true,
			Height:       300,
		})
	}, testkit.WithMode(theme.AppearanceLight), testkit.WithSize(540, 380))
	h.SetLocale("en")
	h.Frame()

	h1Before := h.MustFind("Resizable Heading")
	bodyBefore := h.MustFind("Body paragraph text.")
	fenceBefore := h.MustAccessByRole(ui.RoleGroup, "Code, go").Bounds
	codeImgBefore := cloneImage(h.Image())

	// 1. ThemeFunc heading size change must update native heading layout height.
	h1ScaleSig.Set(3.2)
	h.Frame()
	h1After := h.MustFind("Resizable Heading")
	if !(h1After.H > h1Before.H+8) {
		t.Fatalf("ThemeFunc H1 size change did not grow native heading height: before=%g after=%g", h1Before.H, h1After.H)
	}

	// 2. BodySizeFunc change must update native body text height.
	bodySizeSig.Set(22)
	h.Frame()
	bodyAfter := h.MustFind("Body paragraph text.")
	if !(bodyAfter.H > bodyBefore.H+4) {
		t.Fatalf("BodySizeFunc change did not grow native body height: before=%g after=%g", bodyBefore.H, bodyAfter.H)
	}

	// 3. Same-mode StyleFunc switch (Mila -> GitHub in Light mode) must change code block pixels.
	bodySizeSig.Set(14)
	h1ScaleSig.Set(1.6)
	h.Frame()
	codeImgBefore = cloneImage(h.Image())
	fenceBefore = h.MustAccessByRole(ui.RoleGroup, "Code, go").Bounds

	styleSig.Set(codeblock.CodeStyleGitHub)
	h.Frame()
	if countDiffPixels(codeImgBefore, h.Image(), fenceBefore) == 0 {
		t.Fatal("same-mode StyleFunc switch did not update code fence pixels")
	}
}

func TestMarkdownFrontmatterParityWithNativeView(t *testing.T) {
	const src = "---\ntitle: Spec\nauthor: Team\n---\n\n# Body\n\nVisible prose.\n"

	for _, enableUI := range []bool{false, true} {
		name := "extensions-only"
		if enableUI {
			name = "enable-frontmatter"
		}
		t.Run(name, func(t *testing.T) {
			// Reference native view (uses ui.NewTester directly because native frontmatter.go reads Direction directly).
			var nativeOpts nativemd.Options
			if enableUI {
				nativeOpts.EnableFrontmatter()
			} else {
				nativeOpts.Extensions = parser.Default | parser.ExtFrontmatter
			}
			nativeTT := ui.NewTester(func() {
				nativemd.View(src, &nativeOpts)
			}, 480, 300)
			nativeTT.Frame()
			_, nativeHasToggle := nativeTT.Find("Front matter")
			nativeHasYAML := strings.Contains(strings.Join(nativeTT.Texts(), "\n"), "Spec")
			nativeTT.Close()

			// MarkdownReader under test.
			var st markdownui.State
			if enableUI {
				st.Native.EnableFrontmatter()
			} else {
				st.Native.Extensions = parser.Default | parser.ExtFrontmatter
			}
			readerTT := ui.NewTester(func() {
				markdownui.MarkdownReader(&st, src, markdownui.MarkdownReaderOptions{HideHeader: true})
			}, 480, 300)
			defer readerTT.Close()
			readerTT.Frame()
			toggleRect, readerHasToggle := readerTT.Find("Front matter")
			readerHasYAML := strings.Contains(strings.Join(readerTT.Texts(), "\n"), "Spec")

			if readerHasToggle != nativeHasToggle || readerHasYAML != nativeHasYAML {
				t.Fatalf("%s mismatch with native View: reader=(toggle:%v yaml:%v) native=(toggle:%v yaml:%v)",
					name, readerHasToggle, readerHasYAML, nativeHasToggle, nativeHasYAML)
			}
			if enableUI {
				if !readerHasToggle {
					t.Fatalf("EnableFrontmatter() did not render collapsible front matter toggle: texts=%v", readerTT.Texts())
				}
				readerTT.ClickAt(toggleRect.Center())
				readerTT.Frame()
				if !strings.Contains(strings.Join(readerTT.Texts(), "\n"), "Spec") {
					t.Fatalf("expanding EnableFrontmatter() did not reveal front matter body: texts=%v", readerTT.Texts())
				}
			} else if readerHasToggle {
				t.Fatal("ExtFrontmatter without EnableFrontmatter() unexpectedly rendered collapsible toggle")
			}
		})
	}
}

func TestMarkdownExplicitCloseCancelsCopyReceipts(t *testing.T) {
	var st markdownui.State
	h := testkit.New(t, func() {
		markdownui.MarkdownReader(&st, "```go\nwork()\n```\n", markdownui.MarkdownReaderOptions{
			CopySource: true,
			CopyCode:   true,
		})
	}, testkit.WithSize(520, 300))
	h.SetLocale("en")
	h.Frame()

	h.MustClick("Copy original Markdown")
	h.MustClick("Copy code")
	if h.Timers() == 0 {
		t.Fatal("expected active 2s copy receipt timers before Close")
	}

	st.Close()
	if h.Timers() != 0 {
		t.Fatalf("explicit State.Close left %d active copy receipt timer(s)", h.Timers())
	}
}

func TestFormatJSONDeepValidOverLimitAndErrorVerbatim(t *testing.T) {
	deepOK := strings.Repeat("[", 200) + "1" + strings.Repeat("]", 200)
	formatted, err := markdownui.FormatJSON(deepOK)
	if err != nil || !strings.Contains(formatted, "\n") {
		t.Fatalf("deep valid JSON within limit failed: err=%v", err)
	}

	// 5000 nested arrays would expand to >50 MiB of indentation, far exceeding the 4 MiB limit.
	deepOver := strings.Repeat("[", 5000) + "1" + strings.Repeat("]", 5000)
	gotOver, err := markdownui.FormatJSON(deepOver)
	if err == nil {
		t.Fatal("expected FormatJSON to reject quadratic indentation explosion")
	}
	if gotOver != deepOver {
		t.Fatal("over-limit FormatJSON did not preserve exact input string")
	}

	invalid := `{"unterminated": [1, 2`
	gotInv, err := markdownui.FormatJSON(invalid)
	if err == nil || gotInv != invalid {
		t.Fatalf("invalid FormatJSON: got=%q err=%v", gotInv, err)
	}
}

func TestFocusRailTrackDistinctTypesUncomparableDuplicateAndReorder(t *testing.T) {
	type customKey struct{ ID int }
	type blockItem struct {
		key   any
		label string
	}
	itemsSig := ui.NewSignalFunc([]blockItem{
		{key: int64(1), label: "Block-int64-1"},
		{key: int64(2), label: "Block-int64-2"},
		{key: int(1), label: "Block-int-1"},
		{key: "1", label: "Block-str-1"},
		{key: customKey{ID: 1}, label: "Block-struct-1"},
		{key: customKey{ID: 2}, label: "Block-struct-2"},
		{key: []int{1, 2}, label: "Block-slice-1"},
		{key: []int{1, 3}, label: "Block-slice-2"},
		{key: "dup", label: "Block-dup-1"},
		{key: "dup", label: "Block-dup-2"},
	}, nil)
	var st markdownui.FocusRailState
	h := testkit.New(t, func() {
		markdownui.FocusRail(&st, markdownui.FocusRailOptions{
			Height:       180,
			Enabled:      true,
			ReduceMotion: true,
		}, func(sc *markdownui.FocusRailScope) {
			ui.Dynamic(func() {
				for _, it := range itemsSig.Get() {
					label := it.label
					sc.Track(it.key, func() {
						ui.Text(label).Style(s.Height(60))
					})
				}
			})
		})
	}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))
	h.Frame()
	h.Frame()

	for _, it := range itemsSig.Peek() {
		if _, ok := h.Find(it.label); !ok {
			t.Fatalf("missing tracked block %q", it.label)
		}
	}
	if blk, ok := untrack2(st.ActiveBlock); !ok || blk.Index != 0 {
		t.Fatalf("expected active block 0, got %+v ok=%v", blk, ok)
	}

	// Reorder and remove blocks; verify ActiveBlock tracks the updated layout cleanly.
	itemsSig.Set([]blockItem{
		{key: []int{1, 3}, label: "Block-slice-2"},
		{key: customKey{ID: 2}, label: "Block-struct-2"},
		{key: int64(2), label: "Block-int64-2"},
		{key: "dup", label: "Block-dup-1"},
		{key: "dup", label: "Block-dup-2"},
	})
	h.Frame()
	h.Frame()
	maxY := ui.Untrack(st.Scroll().MaxY)
	st.Scroll().ScrollTo(0, maxY)
	h.Frame()
	h.Frame()
	if blk, ok := untrack2(st.ActiveBlock); !ok || blk.Index != 4 {
		t.Fatalf("after reorder/removal expected last active block 4, got %+v ok=%v", blk, ok)
	}
}

func TestFindExactGeometryWrappedCodeTallTableAndShiftedEmphasis(t *testing.T) {
	// 1. Wrapped code block: long line 1 wrapping into multiple lines + short line 2 "needle".
	t.Run("wrapped-code-line", func(t *testing.T) {
		var st markdownui.State
		st.SetWrapCode(true)
		longFirst := strings.Repeat("long_identifier_segment_", 14)
		src := "```go\n" + longFirst + "\nneedle\n```\n"
		h := testkit.New(t, func() {
			markdownui.MarkdownReader(&st, src, markdownui.MarkdownReaderOptions{
				Find:   true,
				Height: 320,
			})
		}, testkit.WithSize(360, 380))
		h.SetLocale("en")
		h.Frame()

		st.SetFindOpen(true)
		h.Frame()
		before := cloneImage(h.Image())
		fence := h.MustAccessByRole(ui.RoleGroup, "Code, go").Bounds

		st.SetFindQuery("needle")
		h.Frame()
		if ui.Untrack(st.FindCount) != 1 {
			t.Fatalf("expected 1 match in wrapped code, got %d", ui.Untrack(st.FindCount))
		}
		after := h.Image()
		// Line 2 sits in the bottom third of the wrapped code fence, NOT in the middle!
		midBand := ui.Rect{X: fence.X, Y: fence.Y + fence.H*0.35, W: fence.W, H: fence.H * 0.25}
		bottomBand := ui.Rect{X: fence.X, Y: fence.Y + fence.H*0.65, W: fence.W, H: fence.H * 0.35}
		midDiff := countDiffPixels(before, after, midBand)
		botDiff := countDiffPixels(before, after, bottomBand)
		if botDiff == 0 || midDiff > 0 {
			t.Fatalf("wrapped code highlight landed in wrong vertical band: midDiff=%d botDiff=%d (fence=%+v)",
				midDiff, botDiff, fence)
		}
	})

	// 2. Variable-height table: tall wrapped row 0 + short row 1 containing "row1hit".
	t.Run("variable-height-table", func(t *testing.T) {
		var st markdownui.State
		tallCell := strings.Repeat("wrapping words ", 8)
		src := "| ColA | ColB |\n| --- | --- |\n| " + tallCell + " | side |\n| row1hit | ok |\n"
		h := testkit.New(t, func() {
			markdownui.MarkdownReader(&st, src, markdownui.MarkdownReaderOptions{
				Find:   true,
				Height: 380,
			})
		}, testkit.WithSize(460, 480))
		h.SetLocale("en")
		h.Frame()

		st.SetFindOpen(true)
		h.Frame()
		before := cloneImage(h.Image())
		row1Cell := h.MustAccessByRole(ui.RoleCell, "row1hit").Bounds
		tallCellRect := h.MustAccessByRole(ui.RoleCell, strings.TrimSpace(tallCell)).Bounds
		if row1Cell.W <= 0 || row1Cell.H <= 0 || tallCellRect.H <= row1Cell.H*1.5 {
			t.Fatalf("expected visible tall row 0 and short row 1, got tall=%+v row1=%+v", tallCellRect, row1Cell)
		}

		st.SetFindQuery("row1hit")
		h.Frame()
		if ui.Untrack(st.FindCount) != 1 {
			t.Fatalf("expected 1 table match, got %d", ui.Untrack(st.FindCount))
		}
		after := h.Image()
		tallDiff := countDiffPixels(before, after, tallCellRect)
		hitDiff := countDiffPixels(before, after, row1Cell)
		if hitDiff == 0 || tallDiff > 0 {
			t.Fatalf("table highlight misaligned on variable-height rows: hitDiff=%d tallRowDiff=%d (row1=%+v tall=%+v)",
				hitDiff, tallDiff, row1Cell, tallCellRect)
		}
	})

	// 3. Equal-length plain text with shifted inline code span updates shaped layout cache.
	t.Run("shifted-span-style-cache", func(t *testing.T) {
		var st markdownui.State
		srcSig := ui.NewSignal("`WWWWWWWWWWWW` iiii target")
		h := testkit.New(t, func() {
			markdownui.MarkdownReader(&st, srcSig, markdownui.MarkdownReaderOptions{
				Find:   true,
				Height: 160,
			})
		}, testkit.WithSize(480, 240))
		h.SetLocale("en")
		h.Frame()

		st.SetFindOpen(true)
		st.SetFindQuery("target")
		h.Frame()
		img1 := cloneImage(h.Image())
		prose1 := h.MustFind("WWWWWWWWWWWW iiii target")

		// Same visible plain text ("WWWWWWWWWWWW iiii target"), shifted inline code span!
		srcSig.Set("WWWWWWWWWWWW `iiii` target")
		h.Frame()
		img2 := h.Image()
		if countDiffPixels(img1, img2, prose1) == 0 {
			t.Fatal("shifting inline code span with identical plain text did not invalidate shaped highlight layout")
		}
	})
}

func TestOutlineSameFrameJumpCancelWheelOverrideAndAnchorLifecycle(t *testing.T) {
	var b strings.Builder
	b.WriteString("# Top Heading\n\n")
	for i := 0; i < 18; i++ {
		fmt.Fprintf(&b, "Filler paragraph %d for scroll range.\n\n", i)
	}
	b.WriteString("## Target Section\n\n")
	for i := 0; i < 18; i++ {
		fmt.Fprintf(&b, "Trailing paragraph %d.\n\n", i)
	}
	docA := b.String()

	// 1. Same-frame ScrollToHeading + stop condition (Paused / Source replace / TrackHeadings off) cancels uncommitted ScrollTo.
	for _, stopKind := range []string{"pause", "source-replace", "untrack"} {
		t.Run("same-frame-cancel/"+stopKind, func(t *testing.T) {
			var st markdownui.State
			pausedSig := ui.NewSignal(false)
			trackSig := ui.NewSignal(true)
			srcSig := ui.NewSignal(docA)
			h := testkit.New(t, func() {
				markdownui.MarkdownReader(&st, srcSig, markdownui.MarkdownReaderOptions{
					Height:            180,
					TrackHeadingsFunc: trackSig.Get,
					PausedFunc:        pausedSig.Get,
				})
			}, testkit.WithSize(460, 260))
			h.Frame()
			h.Frame()

			heads := ui.Untrack(st.Headings)
			if len(heads) < 2 {
				t.Fatalf("expected >=2 headings, got %+v", heads)
			}
			// Queue ScrollToHeading and immediately stop on the SAME frame (before layout consumes ScrollTo).
			if !st.ScrollToHeading(heads[1].ID, 0) {
				t.Fatal("ScrollToHeading returned false")
			}
			switch stopKind {
			case "pause":
				pausedSig.Set(true)
			case "source-replace":
				srcSig.Set("# Fresh Doc\n\n" + strings.Repeat("Other line.\n\n", 30))
			case "untrack":
				trackSig.Set(false)
			}
			h.Frame()
			h.Advance(time.Second)

			if y := ui.Untrack(st.Scroll().Y); y != 0 {
				t.Fatalf("%s: uncommitted ScrollToHeading still scrolled viewport to Y=%g", stopKind, y)
			}
			if nav := ui.Untrack(st.NavigationHeading); nav != "" {
				t.Fatalf("%s: NavigationHeading stayed %q after same-frame cancel", stopKind, nav)
			}
		})
	}

	// 2. Same-frame ScrollToHeading + wheel override: wheel wins and NavigationHeading clears.
	t.Run("same-frame-wheel-override", func(t *testing.T) {
		var st markdownui.State
		h := testkit.New(t, func() {
			markdownui.MarkdownReader(&st, docA, markdownui.MarkdownReaderOptions{
				Height:        180,
				TrackHeadings: true,
			})
		}, testkit.WithSize(460, 260))
		h.Frame()
		h.Frame()

		heads := ui.Untrack(st.Headings)
		if len(heads) < 2 {
			t.Fatalf("expected >=2 headings, got %+v", heads)
		}
		targetY := heads[1].Position
		if !st.ScrollToHeading(heads[1].ID, 0) {
			t.Fatal("ScrollToHeading returned false")
		}
		// Immediately send wheel scroll on the same frame before layout consumes ScrollTo.
		topRect := h.MustFind("Top Heading")
		h.Scroll(ui.Point{X: topRect.X + 20, Y: topRect.Y + 20}, 0, 55)
		h.Frame()
		h.Advance(time.Second)

		finalY := ui.Untrack(st.Scroll().Y)
		if finalY >= targetY-40 || finalY < 30 {
			t.Fatalf("same-frame wheel override did not take precedence over heading jump: finalY=%g headingY=%g", finalY, targetY)
		}
		if nav := ui.Untrack(st.NavigationHeading); nav != "" {
			t.Fatalf("NavigationHeading=%q after wheel override, want empty", nav)
		}
	})

	// 3. ScrollToAnchor lifecycle: static miss never jumps later replaced doc; streaming miss resolves on append but NOT on replacement.
	t.Run("anchor-lifecycle", func(t *testing.T) {
		var st markdownui.State
		srcSig := ui.NewSignal("# Start\n\n" + strings.Repeat("Para.\n\n", 20))
		streamingSig := ui.NewSignal(false)
		h := testkit.New(t, func() {
			markdownui.MarkdownReader(&st, srcSig, markdownui.MarkdownReaderOptions{
				Height:        180,
				StreamingFunc: streamingSig.Get,
				ReduceMotion:  true,
			})
		}, testkit.WithSize(460, 260), testkit.WithReduceMotion(true))
		h.Frame()

		// Static miss must not jump a later replaced document that happens to define the anchor.
		if st.ScrollToAnchor("late-anchor") {
			t.Fatal("missing anchor unexpectedly returned true")
		}
		srcSig.Set("# Replaced\n\n" + strings.Repeat("Other.\n\n", 25) + "## Late Anchor\n\nHere.\n")
		h.Frame()
		h.Frame()
		if y := ui.Untrack(st.Scroll().Y); y != 0 {
			t.Fatalf("static missed ScrollToAnchor leaked into replaced document: Y=%g", y)
		}

		// Streaming miss resolves when the SAME document appends the anchor.
		st.Scroll().ScrollTo(0, 0)
		streamingSig.Set(true)
		streamBase := "# Stream\n\n" + strings.Repeat("Chunk.\n\n", 25)
		srcSig.Set(streamBase)
		h.Frame()
		if st.ScrollToAnchor("stream-target") {
			t.Fatal("missing streaming anchor unexpectedly returned true")
		}
		srcSig.Set(streamBase + "## Stream Target\n\nArrived.\n")
		h.Frame()
		h.Frame()
		if y := ui.Untrack(st.Scroll().Y); y <= 0 {
			t.Fatalf("streaming ScrollToAnchor did not resolve when same document appended target: Y=%g", y)
		}

		// Streaming miss does NOT leak when replaced by an unrelated document.
		st.Scroll().ScrollTo(0, 0)
		h.Frame()
		if st.ScrollToAnchor("never-arrived") {
			t.Fatal("missing streaming anchor unexpectedly returned true")
		}
		srcSig.Set("# Completely Different\n\n" + strings.Repeat("Diff.\n\n", 25) + "## Never Arrived\n\nNo jump.\n")
		h.Frame()
		h.Frame()
		if y := ui.Untrack(st.Scroll().Y); y != 0 {
			t.Fatalf("streaming missed ScrollToAnchor leaked across document replacement: Y=%g", y)
		}
	})
}

func TestFenceCopyReceiptCancelsImmediatelyOnInactive(t *testing.T) {
	for _, stopCond := range []string{"ancestor-disabled", "window-hidden", "reduce-motion", "not-in-view"} {
		t.Run(stopCond, func(t *testing.T) {
			var st markdownui.State
			disSig := ui.NewSignal(false)
			redSig := ui.NewSignal(false)
			outerScroll := ui.NewScrollState()

			h := testkit.New(t, func() {
				ui.ScrollView().TrackScroll(outerScroll).Style(s.Width(s.Fill), s.Height(240)).Children(func() {
					ui.Column().Disabled(disSig).Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
						markdownui.MarkdownReader(&st, "```go\nwork()\n```\n", markdownui.MarkdownReaderOptions{
							CopyCode:         true,
							CopySource:       true,
							ReduceMotionFunc: redSig.Get,
						})
					})
					ui.Box().Style(s.Height(900), s.NoShrink(true))
				})
			}, testkit.WithSize(500, 240))
			h.SetLocale("en")
			h.Frame()

			h.MustClick("Copy code")
			if !h.HasText("Copied") || h.Timers() == 0 {
				t.Fatalf("%s: expected active fence copy receipt timer before stop", stopCond)
			}

			switch stopCond {
			case "ancestor-disabled":
				disSig.Set(true)
				h.Frame() // Paint samples disabled probe; next frame applies.
				h.Frame()
			case "window-hidden":
				h.SetWindowHidden(true)
				h.Frame()
			case "reduce-motion":
				redSig.Set(true)
				h.Frame()
			case "not-in-view":
				outerScroll.ScrollTo(0, 700)
				h.Frame()
				h.Frame()
			}

			// Without advancing the clock, timer must already be 0!
			if h.Timers() != 0 {
				t.Fatalf("%s: fence copy receipt timer remained active (%d)", stopCond, h.Timers())
			}

			// Re-enable and verify stale "Copied" receipt does NOT resurrect.
			switch stopCond {
			case "ancestor-disabled":
				disSig.Set(false)
			case "window-hidden":
				h.SetWindowHidden(false)
			case "reduce-motion":
				redSig.Set(false)
			case "not-in-view":
				outerScroll.ScrollTo(0, 0)
			}
			h.Frame()
			h.Frame()
			if h.HasText("Copied") {
				t.Fatalf("%s: stale fence copy receipt resurrected after re-enabling", stopCond)
			}
		})
	}
}

func TestFindEqualLengthHTMLCommentToggle(t *testing.T) {
	const (
		commentBlock = "<!-- findtoken -->"
		visibleBlock = "<p>  findtoken</p>"
	)
	if len(commentBlock) != len(visibleBlock) {
		t.Fatalf("fixture lengths must match: %d vs %d", len(commentBlock), len(visibleBlock))
	}

	var st markdownui.State
	srcSig := ui.NewSignal(commentBlock + "\n\nStatic paragraph.\n")
	h := testkit.New(t, func() {
		markdownui.MarkdownReader(&st, srcSig, markdownui.MarkdownReaderOptions{
			Find:   true,
			Height: 200,
		})
	}, testkit.WithSize(460, 260))
	h.SetLocale("en")
	h.Frame()

	st.SetFindOpen(true)
	st.SetFindQuery("findtoken")
	h.Frame()
	if ui.Untrack(st.FindCount) != 0 {
		t.Fatalf("HTML comment unexpectedly matched: count=%d", ui.Untrack(st.FindCount))
	}

	// Equal-length, same-start, same-kind HTMLBlock switch: comment -> visible HTML.
	srcSig.Set(visibleBlock + "\n\nStatic paragraph.\n")
	h.Frame()
	h.Frame()
	if ui.Untrack(st.FindCount) != 1 || ui.Untrack(st.FindCurrent) != 1 {
		t.Fatalf("equal-length HTML comment -> visible block did not refresh find index: %d/%d",
			ui.Untrack(st.FindCurrent), ui.Untrack(st.FindCount))
	}
	htmlRect := h.MustFind(visibleBlock)
	withHit := cloneImage(h.Image())

	// Switch back: visible HTML -> equal-length comment.
	srcSig.Set(commentBlock + "\n\nStatic paragraph.\n")
	h.Frame()
	h.Frame()
	if ui.Untrack(st.FindCount) != 0 || ui.Untrack(st.FindCurrent) != 0 {
		t.Fatalf("equal-length visible HTML -> comment did not clear find index: %d/%d",
			ui.Untrack(st.FindCurrent), ui.Untrack(st.FindCount))
	}
	if countDiffPixels(withHit, h.Image(), htmlRect) == 0 {
		t.Fatal("clearing equal-length HTML match did not remove rendered pixels")
	}
}

func TestMarkdownAdditionalSiblingNonPrimaryHijackCoverage(t *testing.T) {
	pic := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 64, 48)))

	// 1. Find navigation three buttons (Previous match, Next match, Close find).
	for _, btnCode := range []int{1, 2} {
		for _, target := range []string{"Previous match", "Next match", "Close find"} {
			t.Run(fmt.Sprintf("find-btn%d/%s", btnCode, target), func(t *testing.T) {
				var st markdownui.State
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.Button("Sibling A")
						markdownui.MarkdownReader(&st, "hit one and hit two.", markdownui.MarkdownReaderOptions{
							Find:   true,
							Height: 160,
						})
					})
				}, testkit.WithSize(480, 280))
				h.SetLocale("en")
				h.Frame()

				st.SetFindOpen(true)
				st.SetFindQuery("hit")
				h.Frame()
				h.Frame()

				sib := h.MustAccessByRole(ui.RoleButton, "Sibling A")
				tgt := h.MustAccessByRole(ui.RoleButton, target)
				ptA := ui.Point{X: sib.Bounds.X + sib.Bounds.W/2, Y: sib.Bounds.Y + sib.Bounds.H/2}
				ptB := ui.Point{X: tgt.Bounds.X + tgt.Bounds.W/2, Y: tgt.Bounds.Y + tgt.Bounds.H/2}

				h.PressButton(ptA, 0, 1)
				h.PressButton(ptB, btnCode, 1)
				h.ReleaseButton(ptB, 0)
				h.ReleaseButton(ptB, btnCode)

				if !ui.Untrack(st.FindOpen) || ui.Untrack(st.FindCurrent) != 1 {
					t.Fatalf("sibling button=%d capture triggered %q: open=%v cur=%d",
						btnCode, target, ui.Untrack(st.FindOpen), ui.Untrack(st.FindCurrent))
				}
			})
		}
	}

	// 2. MediaCard name popover button and thumbnail preview button.
	for _, btnCode := range []int{1, 2} {
		for _, target := range []string{"Preview thumbnail: Diagram.png", "Show full name: Diagram.png"} {
			t.Run(fmt.Sprintf("mediacard-btn%d/%s", btnCode, target), func(t *testing.T) {
				previewCalls := 0
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.Button("Sibling A")
						markdownui.MediaCard(markdownui.MediaItem{
							Name:    "Diagram.png",
							Picture: pic,
							Preview: func(markdownui.MediaRef) { previewCalls++ },
						})
					})
				}, testkit.WithSize(480, 300))
				h.SetLocale("en")
				h.Frame()

				sib := h.MustAccessByRole(ui.RoleButton, "Sibling A")
				tgt := h.MustAccessByRole(ui.RoleButton, target)
				ptA := ui.Point{X: sib.Bounds.X + sib.Bounds.W/2, Y: sib.Bounds.Y + sib.Bounds.H/2}
				ptB := ui.Point{X: tgt.Bounds.X + tgt.Bounds.W/2, Y: tgt.Bounds.Y + tgt.Bounds.H/2}

				h.PressButton(ptA, 0, 1)
				h.PressButton(ptB, btnCode, 1)
				h.ReleaseButton(ptB, 0)
				h.ReleaseButton(ptB, btnCode)

				if previewCalls != 0 {
					t.Fatalf("sibling button=%d capture triggered %q: previewCalls=%d", btnCode, target, previewCalls)
				}
				if target == "Show full name: Diagram.png" {
					// Name popover must not have opened.
					count := 0
					for _, tx := range h.Texts() {
						if tx == "Diagram.png" {
							count++
						}
					}
					if count > 1 {
						t.Fatalf("sibling button=%d capture opened name popover: texts=%v", btnCode, h.Texts())
					}
				}
			})
		}
	}
}

func TestFenceCopyAsyncCompletionWhileInactiveSchedulesZeroTimers(t *testing.T) {
	for _, cause := range []string{"ancestor-disabled", "window-hidden"} {
		t.Run(cause, func(t *testing.T) {
			var st markdownui.State
			disSig := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Disabled(disSig).Children(func() {
					markdownui.MarkdownReader(&st, "```go\nwork()\n```\n", markdownui.MarkdownReaderOptions{
						CopyCode: true,
					})
				})
			}, testkit.WithSize(460, 260))
			h.SetLocale("en")
			h.Frame()

			btn := h.MustAccessByRole(ui.RoleButton, "Copy code")
			pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
			// Press & Release triggers WriteClipboardThen which posts completion to next frame;
			// flip inactive synchronously right before the release completes the click so either
			// the click is blocked or the in-flight completion sees inactive and schedules 0 timers.
			h.PressButton(pt, 0, 1)
			h.ReleaseButton(pt, 0)
			if cause == "ancestor-disabled" {
				disSig.Set(true)
			} else {
				h.SetWindowHidden(true)
			}
			h.Frame()
			h.Frame()

			if h.Timers() != 0 {
				t.Fatalf("%s: async copy completion started/kept %d timer(s) while inactive", cause, h.Timers())
			}
			if cause == "ancestor-disabled" {
				disSig.Set(false)
			} else {
				h.SetWindowHidden(false)
			}
			h.Frame()
			h.Frame()
			if h.HasText("Copied") {
				t.Fatalf("%s: stale copy receipt appeared after re-enabling", cause)
			}
		})
	}
}
