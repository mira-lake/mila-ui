package composer_test

import (
	"bytes"
	"fmt"
	"image"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestInlinePillUpdatesGeometryWhenFontSizeChanges(t *testing.T) {
	small := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 12}})
	large := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 16}})
	newComposer := func(app **theme.Appearance) *ui.Tester {
		state := composer.NewState()
		t.Cleanup(state.Close)
		const token = "@example.go"
		state.ReplaceDraftWithReferences(token, []composer.Reference{{
			ID: "example", Trigger: composer.TriggerMention, Category: "file",
			Label: "example.go", Token: token, FullToken: "@src/example.go", RuneEnd: len(token),
		}})
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, *app)
			composer.Composer(c, state, composer.Options{ReduceMotion: true})
		}, 720, 300)
		tt.SetLocale("en")
		tt.Frame()
		return tt
	}
	editorPixels := func(tt *ui.Tester) []byte {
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
	app := small
	warm := newComposer(&app)
	before := editorPixels(warm)
	app = large
	warm.Frame()
	after := editorPixels(warm)
	want := editorPixels(newComposer(&large))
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
			tt := newComposerTester(420, 320, false, func(c *ui.Context) {
				composer.Composer(c, &s, composer.Options{MaxLines: 3, ReduceMotion: true, OnEditor: func(e ui.Element) { e.TrackLines(&lines) }})
			})
			tt.SetDirection(dir)
			ed, ok := tt.Find("Message composer")
			if !ok || lines.Count() != count {
				t.Fatal("multiline editor was not measured")
			}
			scrollTo := func(idx int) {
				tt.Scroll(ed.X+ed.W/2, ed.Y+ed.H/2, 0, lines.Top(idx)-s.EditorScroll().Y)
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
			tt.Move(0, 0)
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

func hoverPill(t *testing.T, tt *ui.Tester, ed ui.Rect, y float32, label string, dir ui.Direction) float32 {
	t.Helper()
	for dx := float32(3); dx < ed.W; dx += 7 {
		x := ed.X + dx
		if dir == ui.RightToLeft {
			x = ed.X + ed.W - dx
		}
		tt.Move(x, y)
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
	tt := newComposerTester(380, 320, false, func(c *ui.Context) {
		composer.Composer(c, &s, composer.Options{MaxLines: 3, ReduceMotion: true, OnEditor: func(e ui.Element) { e.TrackLines(&lines) }})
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
	tt.Move(x, y)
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
