package composer_test

import (
	"bytes"
	"fmt"
	"image"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestInlinePillUpdatesGeometryWhenFontSizeChanges(t *testing.T) {
	small := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 12}})
	large := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 16}})
	newComposer := func(app *ui.Signal[*theme.Appearance]) *testkit.Harness {
		state := composer.NewState()
		t.Cleanup(state.Close)
		const token = "@example.go"
		state.ReplaceDraftWithReferences(token, []composer.Reference{{
			ID: "example", Trigger: composer.TriggerMention, Category: "file",
			Label: "example.go", Token: token, FullToken: "@src/example.go", RuneEnd: len(token),
		}})
		tt := testkit.NewDeferred(t, func() {
			theme.AdoptAppearance(app)
			composer.Composer(state, composer.Options{})
		}, 720, 300, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		return tt
	}
	editorPixels := func(tt *testkit.Harness) []byte {
		t.Helper()
		r, ok := tt.Find("Message composer")
		if !ok || r.W < 150 || r.H < 20 {
			t.Fatalf("missing or clipped editor: %+v", r)
		}
		// Compare the region containing the inline pill, independently of the
		// editor's total height and the surrounding controls.
		box := image.Rect(int(r.X), int(r.Y), int(r.X)+150, int(r.Y)+20)
		img := tt.Image()
		var pixels []byte
		for y := box.Min.Y; y < box.Max.Y; y++ {
			offset := img.PixOffset(box.Min.X, y)
			pixels = append(pixels, img.Pix[offset:offset+4*box.Dx()]...)
		}
		return pixels
	}
	app := ui.NewSignal(small)
	warm := newComposer(app)
	before := editorPixels(warm)
	app.Set(large)
	warm.Frame()
	after := editorPixels(warm)
	want := editorPixels(newComposer(ui.NewSignal(large)))
	if bytes.Equal(before, after) || !bytes.Equal(after, want) {
		t.Fatal("inline pill pixels after changing the font size differ from a fresh composer")
	}
}

func TestInlinePillViewportFollowsNativeParagraphs(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(dir), func(t *testing.T) {
			const count = 256
			var s composer.State
			t.Cleanup(s.Close)
			refs := make([]composer.Reference, count)
			for i := range refs {
				label := fmt.Sprintf("Reference %d", i)
				refs[i] = composer.Reference{ID: label, Trigger: composer.TriggerMention, Token: "@x", Label: label, RuneStart: i * 3, RuneEnd: i*3 + 2}
			}
			s.ReplaceDraftWithReferences(strings.TrimSuffix(strings.Repeat("@x\n", count), "\n"), refs)
			var lines ui.TextLines
			tt := testkit.NewToolbar(t, 420, 320, false, func() {
				testkit.WithReducedMotion(func() {
					composer.Composer(&s, composer.Options{MaxLines: 3, OnEditor: func(e *ui.TextAreaElement) {
						lineSource := e.TrackLines()
						ui.WatchFunc(lineSource.Get, func(v, _ ui.TextLines) { lines = v }, nil)
					}})
				})
			})
			tt.SetDirection(dir)
			ed, ok := tt.Find("Message composer")
			if !ok || lines.Count() != count {
				t.Fatal("multiline editor was not measured")
			}
			scrollTo := func(idx int) {
				tt.Scroll(ui.Point{X: ed.X + ed.W/2, Y: ed.Y + ed.H/2}, 0, lines.Top(idx)-s.EditorScroll().Y)
				tt.Frame()
			}
			for _, idx := range []int{0, 1, count / 2, count/2 + 1, count - 1, 0} {
				scrollTo(idx)
				y := ed.Y + (lines.Top(idx)+lines.Top(idx+1))/2 - s.EditorScroll().Y
				if y < ed.Y || y > ed.Y+ed.H {
					t.Fatalf("paragraph %d fell outside the editor: y=%.1f rect=%+v", idx, y, ed)
				}
				hoverPill(t, tt, ed, y, refs[idx].Label, dir)
			}
			// Both round trips scroll the same field twice. Adjacent lines reuse the
			// shaped paragraph window, while distant lines need fresh geometry.
			tt.MoveTo(ui.Point{X: 0, Y: 0})
			scrollTo(80)
			roundTripAllocs := func(to int) float64 {
				return testing.AllocsPerRun(5, func() {
					scrollTo(to)
					scrollTo(80)
				})
			}
			near, far := roundTripAllocs(81), roundTripAllocs(144)
			if near >= far {
				t.Fatalf("adjacent and distant scroll allocations = %.0f and %.0f", near, far)
			}
		})
	}
}

func hoverPill(t *testing.T, tt *testkit.Harness, ed ui.Rect, y float32, label string, dir ui.Direction) float32 {
	t.Helper()
	for dx := float32(3); dx < ed.W; dx += 7 {
		x := ed.X + dx
		if dir == ui.RightToLeft {
			x = ed.X + ed.W - dx
		}
		tt.MoveTo(ui.Point{X: x, Y: y})
		tt.Frame()
		if n, ok := tt.AccessByRole(ui.RoleTooltip, label); ok && !n.Offscreen {
			return x
		}
	}
	t.Fatalf("no hover hit for %q at y=%.1f", label, y)
	return 0
}

func TestWrappedAndMarkedInlinePill(t *testing.T) {
	// The same paragraph occupies many rows inside the short editor.
	prefix := strings.Repeat("wrapped words ", 40)
	text := prefix + "@tail\n@next"
	var s composer.State
	t.Cleanup(s.Close)
	s.ReplaceDraftWithReferences(text, []composer.Reference{
		{ID: "tail", Label: "Wrapped reference", Token: "@tail", Trigger: composer.TriggerMention, RuneStart: len(prefix), RuneEnd: len(prefix) + 5},
		{ID: "next", Label: "Second reference", Token: "@next", Trigger: composer.TriggerMention, RuneStart: len(prefix) + 6, RuneEnd: len(text)},
	})
	var lines ui.TextLines
	tt := testkit.NewToolbar(t, 380, 320, false, func() {
		testkit.WithReducedMotion(func() {
			composer.Composer(&s, composer.Options{MaxLines: 3, OnEditor: func(e *ui.TextAreaElement) {
				lineSource := e.TrackLines()
				ui.WatchFunc(lineSource.Get, func(v, _ ui.TextLines) { lines = v }, nil)
			}})
		})
	})
	click(t, tt, "Message composer")
	tt.Key(ui.Cmd, ui.KeyEnd)
	ed, _ := tt.Find("Message composer")
	rows := lines.Rows(0)
	if len(rows) < 4 {
		t.Fatalf("expected soft wraps, got %d rows", len(rows))
	}
	rowHeight := lines.Top(1) / float32(len(rows))
	y := ed.Y + lines.Top(1) - rowHeight/2 - s.EditorScroll().Y
	x := hoverPill(t, tt, ed, y, "Wrapped reference", ui.LeftToRight)
	tt.Compose("候", 1)
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "Wrapped reference"); ok {
		t.Fatal("hover remained during marked input")
	}
	tt.Compose("", 0)
	tt.Key(ui.Cmd, ui.KeyEnd)
	tt.Frame()
	y = ed.Y + (lines.Top(1)+lines.Top(2))/2 - s.EditorScroll().Y
	hoverPill(t, tt, ed, y, "Second reference", ui.LeftToRight)
}

func TestInlinePillSingleLongWrappedParagraphScroll(t *testing.T) {
	// One continuous soft-wrapped paragraph (no newlines) with 120 pills spanning many visual rows.
	const count = 120
	var b strings.Builder
	refs := make([]composer.Reference, 0, count)
	runePos := 0
	for i := range count {
		tok := fmt.Sprintf("@p%03d", i)
		label := fmt.Sprintf("Long para ref %03d", i)
		refs = append(refs, composer.Reference{
			ID:        fmt.Sprintf("p%03d", i),
			Trigger:   composer.TriggerMention,
			Token:     tok,
			Label:     label,
			RuneStart: runePos,
			RuneEnd:   runePos + len(tok),
		})
		b.WriteString(tok)
		b.WriteString(" filler ")
		runePos += len(tok) + len(" filler ")
	}
	var s composer.State
	t.Cleanup(s.Close)
	s.ReplaceDraftWithReferences(b.String(), refs)

	var lines ui.TextLines
	tt := testkit.NewToolbar(t, 380, 320, false, func() {
		testkit.WithReducedMotion(func() {
			composer.Composer(&s, composer.Options{
				MaxLines: 3,
				OnEditor: func(e *ui.TextAreaElement) {
					lineSource := e.TrackLines()
					ui.WatchFunc(lineSource.Get, func(v, _ ui.TextLines) { lines = v }, nil)
				},
			})
		})
	})
	ed, ok := tt.Find("Message composer")
	if !ok || lines.Count() != 1 {
		t.Fatalf("expected single paragraph, got ok=%v count=%d", ok, lines.Count())
	}
	rows := lines.Rows(0)
	if len(rows) < 20 {
		t.Fatalf("expected many wrapped rows in single paragraph, got %d", len(rows))
	}
	totalH := lines.Height()
	rowH := totalH / float32(len(rows))

	scrollToY := func(targetY float32) {
		tt.Scroll(ui.Point{X: ed.X + ed.W/2, Y: ed.Y + ed.H/2}, 0, targetY-s.EditorScroll().Y)
		tt.Frame()
	}
	hoverVisibleAny := func(wantLabel string) (float32, float32) {
		t.Helper()
		for dy := float32(6); dy < ed.H-4; dy += 8 {
			y := ed.Y + dy
			for dx := float32(4); dx < ed.W-4; dx += 8 {
				x := ed.X + dx
				tt.MoveTo(ui.Point{X: x, Y: y})
				tt.Frame()
				if n, ok := tt.AccessByRole(ui.RoleTooltip, wantLabel); ok && !n.Offscreen {
					return x, y
				}
			}
		}
		t.Fatalf("pill %q was not visible or hit-testable in viewport (scrollY=%.1f)", wantLabel, s.EditorScroll().Y)
		return 0, 0
	}

	// 1. Scroll to top and verify top pill is visible and hit-testable.
	scrollToY(0)
	hoverVisibleAny(refs[0].Label)

	// 2. Scroll deep into the middle of the SAME paragraph so previously offscreen pills enter view.
	midRow := len(rows) / 2
	scrollToY(float32(midRow) * rowH)
	// Hovering after scrolling must NOT retain stale top pill tooltip.
	if _, ok := tt.AccessByRole(ui.RoleTooltip, refs[0].Label); ok {
		t.Fatal("stale hover tooltip from top pill persisted after scrolling to middle")
	}
	// Verify a pill located on the middle wrapped row (display text adds 2 inner NBSP pads per pill) is painted and hit-testable.
	const dispStride = len("@p000") + 2 + len(" filler ")
	midRefIdx := -1
	for i := range refs {
		if i*dispStride >= rows[midRow] {
			midRefIdx = i
			break
		}
	}
	if midRefIdx < 0 {
		t.Fatal("could not locate middle ref")
	}
	hoverVisibleAny(refs[midRefIdx].Label)

	// 3. Scroll all the way to the bottom of the paragraph and verify the final pill renders and hits.
	scrollToY(totalH)
	hoverVisibleAny(refs[count-1].Label)
}

func TestInlinePillMixedRTLEmojiCrossWrapWidthAndIME(t *testing.T) {
	t.Run("mixed_rtl_and_emoji_hover", func(t *testing.T) {
		text := "שלום 🚀 @alpha مرحبا 🎉 @beta"
		var s composer.State
		t.Cleanup(s.Close)
		alphaStart := len([]rune("שלום 🚀 "))
		betaStart := len([]rune("שלום 🚀 @alpha مرحبا 🎉 "))
		s.ReplaceDraftWithReferences(text, []composer.Reference{
			{ID: "a", Trigger: composer.TriggerMention, Token: "@alpha", Label: "Alpha RTL", RuneStart: alphaStart, RuneEnd: alphaStart + 6},
			{ID: "b", Trigger: composer.TriggerMention, Token: "@beta", Label: "Beta RTL", RuneStart: betaStart, RuneEnd: betaStart + 5},
		})
		tt := testkit.NewToolbar(t, 420, 260, false, func() {
			testkit.WithReducedMotion(func() {
				composer.Composer(&s, composer.Options{MaxLines: 4})
			})
		})
		tt.SetDirection(ui.RightToLeft)
		ed, ok := tt.Find("Message composer")
		if !ok {
			t.Fatal("missing editor")
		}
		hoverPill(t, tt, ed, ed.Y+10, "Alpha RTL", ui.RightToLeft)
		hoverPill(t, tt, ed, ed.Y+10, "Beta RTL", ui.RightToLeft)
	})

	t.Run("cross_wrap_pill_and_width_threshold", func(t *testing.T) {
		longTok := "@very-long-wrapped-reference-token-spanning-lines.go"
		prefix := "lead words "
		text := prefix + longTok
		var s composer.State
		t.Cleanup(s.Close)
		s.ReplaceDraftWithReferences(text, []composer.Reference{{
			ID:        "wrap",
			Trigger:   composer.TriggerMention,
			Token:     longTok,
			Label:     "Cross wrap ref",
			RuneStart: len(prefix),
			RuneEnd:   len(text),
		}})
		maxW := float32(680)
		var lines ui.TextLines
		rev := ui.NewSignal(0)
		tt := testkit.NewToolbar(t, 720, 300, false, func() {
			testkit.WithReducedMotion(func() {
				ui.DynamicOn(rev.Get, func(_ int) {
					composer.Composer(&s, composer.Options{
						MaxLines: 4,
						MaxWidth: maxW,
						OnEditor: func(e *ui.TextAreaElement) {
							lineSource := e.TrackLines()
							ui.WatchFunc(lineSource.Get, func(v, _ ui.TextLines) { lines = v }, nil)
						},
					})
				})
			})
		})
		edWide, _ := tt.Find("Message composer")
		if len(lines.Rows(0)) != 1 {
			t.Fatalf("expected 1 row at wide width, got %d", len(lines.Rows(0)))
		}
		hoverPill(t, tt, edWide, edWide.Y+10, "Cross wrap ref", ui.LeftToRight)

		// Narrow width past wrap threshold so the pill wraps onto line 2+.
		maxW = 220
		rev.Set(rev.Peek() + 1)
		tt.Frame()
		tt.Frame()
		edNarrow, _ := tt.Find("Message composer")
		rows := lines.Rows(0)
		if len(rows) < 2 {
			t.Fatalf("expected pill to wrap at narrow width, got %d rows", len(rows))
		}
		rowH := lines.Height() / float32(len(rows))
		// Verify hit test succeeds on the second wrapped row.
		x := hoverPill(t, tt, edNarrow, edNarrow.Y+rowH*1.5, "Cross wrap ref", ui.LeftToRight)

		// Verify IME composition suppresses pill hover in the same paragraph.
		click(t, tt, "Message composer")
		tt.Key(0, ui.KeyHome)
		tt.Compose("拼", 1)
		tt.MoveTo(ui.Point{X: x, Y: edNarrow.Y + rowH*1.5})
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleTooltip, "Cross wrap ref"); ok {
			t.Fatal("hover tooltip stayed visible during IME composition")
		}
		tt.Compose("", 0)
		tt.Frame()
		hoverPill(t, tt, edNarrow, edNarrow.Y+rowH*1.5, "Cross wrap ref", ui.LeftToRight)
	})

	t.Run("sub_half_dip_wrap_threshold_updates_geometry", func(t *testing.T) {
		const tok = "@threshold-token.go"
		const prefix = "prefix words "
		text := prefix + tok
		var s composer.State
		t.Cleanup(s.Close)
		s.ReplaceDraftWithReferences(text, []composer.Reference{{
			ID:        "thr",
			Trigger:   composer.TriggerMention,
			Token:     tok,
			Label:     "Threshold ref",
			RuneStart: len(prefix),
			RuneEnd:   len(text),
		}})
		var maxW float32 = 340
		var lines ui.TextLines
		rev := ui.NewSignal(0)
		tt := testkit.NewToolbar(t, 400, 260, false, func() {
			testkit.WithReducedMotion(func() {
				ui.DynamicOn(rev.Get, func(_ int) {
					composer.Composer(&s, composer.Options{
						MaxLines: 4,
						MaxWidth: maxW,
						OnEditor: func(e *ui.TextAreaElement) {
							lineSource := e.TrackLines()
							ui.WatchFunc(lineSource.Get, func(v, _ ui.TextLines) { lines = v }, nil)
						},
					})
				})
			})
		})
		// Binary search the exact wrap threshold width to <= 0.25 DIP precision.
		lo, hi := float32(160), float32(340)
		for range 12 {
			mid := (lo + hi) / 2
			maxW = mid
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			tt.Frame()
			if len(lines.Rows(0)) > 1 {
				lo = mid
			} else {
				hi = mid
			}
		}
		// Pick two widths separated by <= 0.25 DIP that straddle the wrap boundary.
		singleW := hi + 0.05
		wrapW := lo - 0.05
		if singleW-wrapW > 0.45 {
			t.Fatalf("failed to bracket wrap threshold within half-DIP: wrapW=%.3f singleW=%.3f", wrapW, singleW)
		}
		maxW = singleW
		rev.Set(rev.Peek() + 1)
		tt.Frame()
		tt.Frame()
		if len(lines.Rows(0)) != 1 {
			t.Fatalf("expected 1 row at singleW=%.3f, got %d", singleW, len(lines.Rows(0)))
		}
		ed1, _ := tt.Find("Message composer")
		hoverPill(t, tt, ed1, ed1.Y+10, "Threshold ref", ui.LeftToRight)

		maxW = wrapW
		rev.Set(rev.Peek() + 1)
		tt.Frame()
		tt.Frame()
		rows := lines.Rows(0)
		if len(rows) < 2 {
			t.Fatalf("expected wrap at wrapW=%.3f, got %d rows", wrapW, len(rows))
		}
		ed2, _ := tt.Find("Message composer")
		rowH := lines.Height() / float32(len(rows))
		// First row no longer holds the wrapped token; second row must hit.
		hoverPill(t, tt, ed2, ed2.Y+rowH*1.5, "Threshold ref", ui.LeftToRight)
	})

	t.Run("fixed_pointer_font_switch_invalidates_stale_hover", func(t *testing.T) {
		small := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 12}})
		large := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 18}})
		app := ui.NewSignal(small)
		var s composer.State
		t.Cleanup(s.Close)
		const tok = "@alpha.go"
		s.ReplaceDraftWithReferences("lead "+tok, []composer.Reference{{
			ID: "a", Trigger: composer.TriggerMention, Token: tok, Label: "Alpha Font Ref",
			RuneStart: 5, RuneEnd: 5 + len(tok),
		}})
		tt := testkit.NewDeferred(t, func() {
			theme.AdoptAppearance(app)
			composer.Composer(&s, composer.Options{MaxLines: 4})
		}, 480, 260, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		ed, _ := tt.Find("Message composer")
		x := hoverPill(t, tt, ed, ed.Y+10, "Alpha Font Ref", ui.LeftToRight)

		// Switch font size without moving the pointer: first frame must invalidate stale hit boxes.
		app.Set(large)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleTooltip, "Alpha Font Ref"); ok {
			t.Fatal("stale hover tooltip remained on the first frame after font size switch")
		}
		// After Draw populates fresh large-font geometry, hovering the new pill rect succeeds.
		edLarge, _ := tt.Find("Message composer")
		_ = x
		hoverPill(t, tt, edLarge, edLarge.Y+14, "Alpha Font Ref", ui.LeftToRight)
	})

	t.Run("edge_partial_visibility_and_viewport_height_shrink", func(t *testing.T) {
		const count = 20
		var s composer.State
		t.Cleanup(s.Close)
		refs := make([]composer.Reference, count)
		for i := range refs {
			refs[i] = composer.Reference{
				ID:        fmt.Sprintf("r%d", i),
				Trigger:   composer.TriggerMention,
				Token:     "@x",
				Label:     fmt.Sprintf("Edge Ref %d", i),
				RuneStart: i * 3,
				RuneEnd:   i*3 + 2,
			}
		}
		s.ReplaceDraftWithReferences(strings.TrimSuffix(strings.Repeat("@x\n", count), "\n"), refs)
		var lines ui.TextLines
		var edElem *ui.TextAreaElement
		tt := testkit.NewToolbar(t, 420, 340, false, func() {
			testkit.WithReducedMotion(func() {
				composer.Composer(&s, composer.Options{
					MaxLines: 6,
					OnEditor: func(e *ui.TextAreaElement) {
						edElem = e
						lineSource := e.TrackLines()
						ui.WatchFunc(lineSource.Get, func(v, _ ui.TextLines) { lines = v }, nil)
					},
				})
			})
		})
		ed, ok := tt.Find("Message composer")
		if !ok || lines.Count() != count {
			t.Fatal("editor not measured")
		}
		lineH := lines.Top(1) - lines.Top(0)
		if lineH <= 4 {
			t.Fatalf("unexpected lineH=%.2f", lineH)
		}

		// Scroll so row 0 has only ~2px visible at the top edge (partial top visibility).
		tt.Scroll(ui.Point{X: ed.X + ed.W/2, Y: ed.Y + ed.H/2}, 0, -s.EditorScroll().Y)
		tt.Frame()
		targetTop := lines.Top(1) - 3
		tt.Scroll(ui.Point{X: ed.X + ed.W/2, Y: ed.Y + ed.H/2}, 0, targetTop-s.EditorScroll().Y)
		tt.Frame()
		// Verify row 0 is still painted and hit-testable at its 1-2px visible top sliver.
		topX := hoverPill(t, tt, ed, ed.Y+1, refs[0].Label, ui.LeftToRight)
		img := tt.Image()
		pillPx := img.RGBAAt(int(topX), int(ed.Y+1))
		bgPx := img.RGBAAt(int(ed.X+ed.W-4), int(ed.Y+1))
		if pillPx == bgPx {
			t.Fatalf("top 1px sliver did not paint pill pixels at (%.0f, %.0f): got %+v == bg %+v", topX, ed.Y+1, pillPx, bgPx)
		}

		// Also hover a lower visible pill (row 4), then abruptly shrink MaxLines to 2 so row 4 leaves viewport.
		yRow4 := ed.Y + (lines.Top(4)+lines.Top(5))/2 - s.EditorScroll().Y
		if yRow4 > ed.Y && yRow4 < ed.Y+ed.H {
			hoverPill(t, tt, ed, yRow4, refs[4].Label, ui.LeftToRight)
		}
		edElem.Lines(1, 2)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleTooltip, refs[4].Label); ok {
			t.Fatal("stale hover tooltip remained after viewport height shrank past hovered pill")
		}
		edShrunk, _ := tt.Find("Message composer")
		if edShrunk.H >= ed.H {
			t.Fatalf("expected editor height to shrink: before=%.1f after=%.1f", ed.H, edShrunk.H)
		}
		// Verify bottom partial edge of the shrunk viewport still paints & hits.
		bottomIdx := lines.At(s.EditorScroll().Y + edShrunk.H - 1)
		hoverPill(t, tt, edShrunk, edShrunk.Y+edShrunk.H-1, refs[bottomIdx].Label, ui.LeftToRight)
	})
}

func TestExpandLeavesScrollbarDraggable(t *testing.T) {
	f := newCompletionInputTest(t)
	f.opts.MaxLines = 5
	f.state.ReplaceDraft(strings.Repeat("line\n", 25))
	f.remount()
	f.MustFocus("Message composer")
	f.Key(ui.Cmd, ui.KeyHome)
	f.Frame()
	r := f.editor.Bounds()
	p := ui.Point{X: r.X + r.W - 5, Y: r.Y + 8}
	f.MoveTo(p)
	f.Frame()
	f.Drag(p, ui.Point{X: p.X, Y: p.Y + 40})
	f.Frame()
	if f.editor.TrackLines().Get().ScrollY <= 0 || f.state.Expanded {
		t.Fatalf("drag at %v in %v did not scroll the collapsed editor", p, r)
	}
}

func TestAttachmentWrapAtLineEnd(t *testing.T) {
	f := newCompletionInputTest(t)
	files := mountAttachmentFiles(t, f)
	f.MustFocus("Message composer")
	f.Type("check the attachment ")
	dropHistoryFile(t, f, files, "notes.txt")
	f.Frame()
	text := f.MustAccessByRole(ui.RoleTextField, "Message composer").Value
	token := strings.Index(text, "[File")
	if token < 0 {
		t.Fatalf("missing file label in %q", text)
	}
	start := len([]rune(text[:token]))
	attr := style.FontSize(14)
	width := ui.ShapeText(text[:token+5], attr, 0).Width + 2
	layout := ui.ShapeText(text, attr, width)
	if len(layout.Lines) != 2 || layout.Lines[1].Start > start {
		t.Fatalf("attachment split at line end: %q, %d lines, first ends at %d", text, len(layout.Lines), layout.Lines[0].End)
	}
}
