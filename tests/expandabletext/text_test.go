package expandabletext_test

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDisclosureLabelsFollowLocale(t *testing.T) {
	expanded := ui.NewSignal(false)
	more := ui.NewSignal("")
	less := ui.NewSignal("")
	h := testkit.New(t, func() {
		expandabletext.Text(expanded, "one\ntwo\nthree", expandabletext.Options{
			Lines:     1,
			MoreLabel: more.Get,
			LessLabel: less.Get,
		}).Style(s.Width(240))
	}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))
	h.Frame()

	for _, tc := range []struct{ locale, more, less string }{
		{"zh-Hans", "展开更多", "收起"},
		{"en", "Read more", "Show less"},
	} {
		h.SetLocale(tc.locale)
		h.Frame()
		for _, label := range []string{tc.more, tc.less} {
			h.MustClick(label)
		}
		if expanded.Peek() {
			t.Fatalf("%s: disclosure did not close", tc.locale)
		}
	}

	more.Set("Open transcript")
	less.Set("Fold transcript")
	h.SetLocale("zh-Hans")
	h.Frame()
	for _, label := range []string{"Open transcript", "Fold transcript"} {
		h.MustClick(label)
	}
}

func TestMeasuredOverflowAndHostState(t *testing.T) {
	open := ui.NewSignal(false)
	initial := strings.Repeat("中文 English text mixed with long instructions. ", 15) + "\n\nhttps://example.org/" + strings.Repeat("long", 60)
	value := ui.NewSignal(initial)
	width := ui.NewSignal[float32](300)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			expandabletext.Text(open, value, expandabletext.Options{
				Lines: 3,
			}).Style(s.Dynamic(func() s.Attr {
				return s.Width(width.Get())
			}))
		})
	}, testkit.WithSize(800, 1200), testkit.WithReduceMotion(true))
	h.Advance(time.Second)

	if _, ok := h.Find("展开更多"); !ok {
		t.Fatal("missing overflow trigger")
	}
	h.MustClick("展开更多")
	h.Advance(time.Second)
	if !open.Peek() {
		t.Fatal("click did not update host state")
	}
	if _, ok := h.Find(initial); !ok {
		t.Fatal("original text missing")
	}

	value.Set("Short text.")
	h.Frame()
	h.Advance(time.Second)
	if _, ok := h.Find("收起"); ok {
		t.Fatal("short content has toggle")
	}
	if !open.Peek() {
		t.Fatal("render overwrote host intent")
	}
}

func TestWidthTypographyAndIndependentIdentity(t *testing.T) {
	width := ui.NewSignal[float32](180)
	size := ui.NewSignal[float32](14)
	body := "中文 English words with a wrapping line and instructions."
	a := ui.NewSignal(false)
	b := ui.NewSignal(false)
	order := ui.NewSignalFunc([]string{"a", "b"}, slices.Equal)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			ui.For(order, func(id string) string { return id }, func(id string) {
				open := a
				if id == "b" {
					open = b
				}
				ui.DynamicOn(size.Get, func(sz float32) {
					expandabletext.Text(open, body, expandabletext.Options{
						Lines:    2,
						FontSize: sz,
					}).Style(s.Dynamic(func() s.Attr {
						return s.Width(width.Get())
					}))
				})
			})
		})
	}, testkit.WithSize(900, 1000), testkit.WithReduceMotion(true))
	h.Frame()
	if _, ok := h.Find("展开更多"); !ok {
		t.Fatal("narrow text should overflow")
	}
	a.Set(true)
	order.Set([]string{"b", "a"})
	h.Frame()
	if !a.Peek() || b.Peek() {
		t.Fatal("state crossed identity")
	}
	width.Set(800)
	h.Frame()
	h.Frame()
	if _, ok := h.Find("展开更多"); ok {
		t.Fatal("wide short content retained toggle")
	}
	size.Set(64)
	h.Frame()
	h.Frame()
	if _, ok := h.Find("展开更多"); !ok {
		t.Fatal("font change did not remeasure")
	}
}

func TestMotionReversalAndRemovalStop(t *testing.T) {
	open := ui.NewSignal(false)
	visible := ui.NewSignal(true)
	value := strings.Repeat("A readable paragraph with 中文 text. ", 25)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			ui.Show(visible, func() {
				expandabletext.Text(open, value, expandabletext.Options{}).Style(s.Width(300))
			})
		})
	}, testkit.WithSize(500, 1400))
	h.Frame()
	for range 5 {
		open.Set(!open.Peek())
		h.Frame()
		h.Advance(60 * time.Millisecond)
	}
	h.Advance(2 * time.Second)
	if h.FrameRequested() || h.Animating() {
		t.Fatal("resting motion keeps frames pending")
	}
	visible.Set(false)
	h.Frame()
	h.Advance(time.Second)
	if h.FrameRequested() || h.Animating() {
		t.Fatal("removed text keeps frames pending")
	}
}

func TestDisclosureMotionPreferences(t *testing.T) {
	const duration = 240 * time.Millisecond
	value := strings.Repeat("A paragraph with enough text to wrap. ", 12)
	for _, mode := range []struct {
		name           string
		scoped, system bool
	}{
		{name: "scoped", scoped: true},
		{name: "system", system: true},
		{name: "animated"},
	} {
		t.Run(mode.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			h := testkit.New(t, func() {
				mount := func() {
					expandabletext.Text(open, value, expandabletext.Options{
						Duration: duration,
						Ease:     ui.Linear,
					}).Style(s.Width(300))
				}
				if mode.scoped {
					theme.WithReducedMotion(ui.NewSignal(true), mount)
				} else {
					mount()
				}
			}, testkit.WithSize(500, 800), testkit.WithReduceMotion(mode.system))
			h.Frame()

			toggleY := func(label string) float32 {
				t.Helper()
				return h.MustFind(label).Y
			}
			check := func(label string, start float32, opening bool) float32 {
				t.Helper()
				h.Frame()
				first := toggleY(label)
				pending := h.FrameRequested() || h.Animating()
				h.Advance(duration / 2)
				mid := toggleY(label)
				h.Advance(duration)
				end := toggleY(label)
				if opening && end <= start || !opening && end >= start {
					t.Fatalf("%q did not move to the expected endpoint: %v -> %v", label, start, end)
				}
				if mode.scoped || mode.system {
					if first != end || mid != end || pending {
						t.Fatalf("%q did not jump to %v: first=%v, midpoint=%v, pending=%v", label, end, first, mid, pending)
					}
				} else if !pending || mid <= min(start, end) || mid >= max(start, end) {
					t.Fatalf("%q did not animate between %v and %v: midpoint=%v, pending=%v", label, start, end, mid, pending)
				}
				if h.FrameRequested() || h.Animating() {
					t.Fatalf("%q did not settle", label)
				}
				return end
			}
			folded := toggleY("展开更多")
			open.Set(true)
			expanded := check("收起", folded, true)
			open.Set(false)
			if got := check("展开更多", expanded, false); got != folded {
				t.Fatalf("collapsed toggle Y=%v, want %v", got, folded)
			}
		})
	}
}

func TestNativeSelectionAndKeyboard(t *testing.T) {
	value := strings.Repeat("Native selection 中文. ", 12)
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(12)).Children(func() {
			expandabletext.Text(open, value, expandabletext.Options{}).Style(s.Width(320))
		})
	}, testkit.WithSize(600, 800), testkit.WithReduceMotion(true))
	h.Frame()
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeySpace)
	if !open.Peek() {
		t.Fatal("keyboard did not open disclosure")
	}
	r := h.MustFind(value)
	h.ClickAt(ui.Point{X: r.X + 20, Y: r.Y + 10})
	h.Key(ui.Cmd, ui.KeyA)
	h.Key(ui.Cmd, ui.KeyC)
	if h.Clipboard() != value {
		t.Fatalf("selection changed original value: %q", h.Clipboard())
	}
	h.MustClick("收起")
	h.Key(0, ui.KeySpace)
	if !open.Peek() {
		t.Fatal("collapse lost trigger keyboard focus")
	}
}

func TestEmptyAndUncontrolledStayIdle(t *testing.T) {
	for _, value := range []string{"", "Short content", strings.Repeat("long words ", 100)} {
		h := testkit.New(t, func() {
			expandabletext.Text(nil, value, expandabletext.Options{}).Style(s.Width(280))
		}, testkit.WithSize(400, 900))
		h.Frame()
		h.Advance(time.Second)
		if _, ok := h.Find("展开更多"); ok {
			t.Fatal("nil state should display full content")
		}
		if h.FrameRequested() || h.Animating() {
			t.Fatal("uncontrolled content keeps requesting frames")
		}
	}
}

func TestFirstFoldedPaintBoundsText(t *testing.T) {
	value := strings.Repeat("Text wraps within a constrained column. ", 20)
	for _, initial := range []bool{false, true} {
		open := ui.NewSignal(initial)
		firstPaintY := float32(-1)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(260)).Children(func() {
				expandabletext.Text(open, value, expandabletext.Options{
					Lines: 2, FontSize: 20, LineHeight: 1.5,
				})
				ui.Box().Style(s.Size(5, 5)).Draw(func(_ *ui.Painter, r ui.Rect) {
					if firstPaintY < 0 {
						firstPaintY = r.Y
					}
				})
			})
		}, testkit.WithSize(500, 1500), testkit.WithReduceMotion(true))
		h.Frame()
		if initial && firstPaintY <= 60 || !initial && firstPaintY != 60 {
			t.Fatalf("open=%v: sibling first painted at Y=%v for a 60-DIP preview", initial, firstPaintY)
		}
		if h.FrameRequested() || h.Animating() {
			t.Fatal("initial layout did not settle")
		}
	}
}

func TestOpenTextUsesNativeHeight(t *testing.T) {
	value := strings.Repeat("A long line of native text. ", 8)
	open := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(250), s.LetterSpacing(3)).Children(func() {
			expandabletext.Text(nil, value, expandabletext.Options{Lines: 2})
			expandabletext.Text(open, value+" Expanded.", expandabletext.Options{Lines: 2})
			ui.Text(value).Label("Native uncontrolled reference").Style(s.LineHeight(1.6)).PreserveSpaces()
			ui.Text(value + " Expanded.").Label("Native expanded reference").Style(s.LineHeight(1.6)).PreserveSpaces()
		})
	}, testkit.WithSize(400, 1300))
	h.Frame()
	for _, tc := range []struct{ text, label string }{
		{value, "Native uncontrolled reference"},
		{value + " Expanded.", "Native expanded reference"},
	} {
		body, ok := h.Find(tc.text)
		native, hasReference := h.Find(tc.label)
		if !ok || !hasReference || math.Abs(float64(body.H-native.H)) > .01 {
			t.Errorf("%s: component height %v, native height %v", tc.label, body.H, native.H)
		}
	}
}

func TestFoldedTextExcludesInheritedSelection(t *testing.T) {
	value := "أهلاً 👩‍💻 中文\r\n\u00a0\r\n123 !؟\r\nThe last paragraph."
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320)).Selectable().Direction(ui.RightToLeft).Children(func() {
			expandabletext.Text(open, value, expandabletext.Options{
				Lines: 2, FontSize: 20, LineHeight: 1.5, Ease: ui.Linear,
			})
		})
	}, testkit.WithSize(400, 500))
	h.Frame()
	toggle, ok := h.Find("展开更多")
	if !ok || toggle.Y != 34 {
		t.Fatalf("CRLF and trailing Unicode whitespace should leave one visible preview row: %+v", toggle)
	}
	copyBody := func() string {
		t.Helper()
		r := h.MustFind(value)
		h.SetClipboard("")
		h.ClickAt(ui.Point{X: r.X + r.W - 20, Y: r.Y + 10})
		h.Key(ui.Cmd, ui.KeyA)
		h.Key(ui.Cmd, ui.KeyC)
		return h.Clipboard()
	}
	if got := copyBody(); got != "" {
		t.Fatalf("folded text inherited selection: %q", got)
	}
	open.Set(true)
	h.Frame()
	h.Advance(100 * time.Millisecond)
	if got := copyBody(); got != "" {
		t.Fatalf("opening text inherited selection: %q", got)
	}
	h.Advance(240 * time.Millisecond)
	if got := copyBody(); got != value {
		t.Fatalf("expanded native selection changed original value: %q", got)
	}
	open.Set(false)
	h.Frame()
	h.Advance(100 * time.Millisecond)
	if got := copyBody(); got != "" {
		t.Fatalf("closing text inherited selection: %q", got)
	}
	h.Advance(240 * time.Millisecond)
	if open.Peek() || h.FrameRequested() || h.Animating() {
		t.Fatal("host expansion intent changed or motion did not settle")
	}
}

func TestPreviewTrimsOnlyTrailingEmptyLineBoxes(t *testing.T) {
	value := "First 中文😀\n\nSecond paragraph\n\nThird paragraph\n\nFourth paragraph"
	for _, tc := range []struct {
		lines int
		wantY float32
	}{{2, 34}, {4, 94}} {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			expandabletext.Text(open, value, expandabletext.Options{
				Lines: tc.lines, FontSize: 20, LineHeight: 1.5,
			}).Style(s.Width(500))
		}, testkit.WithSize(600, 700), testkit.WithReduceMotion(true))
		h.Frame()
		toggle, ok := h.Find("展开更多")
		if !ok || toggle.Y != tc.wantY {
			t.Fatalf("%d-line budget: toggle at %+v, want Y=%v (preserving interior gaps)", tc.lines, toggle, tc.wantY)
		}
		if !h.HasText(value) {
			t.Fatal("clamp changed full original value")
		}
		h.MustClick("展开更多")
		r := h.MustFind(value)
		h.ClickAt(ui.Point{X: r.X + 10, Y: r.Y + 10})
		h.Key(ui.Cmd, ui.KeyA)
		h.Key(ui.Cmd, ui.KeyC)
		if h.Clipboard() != value {
			t.Fatal("full-value selection changed paragraph breaks")
		}
	}
}

func TestConfigurableTransitionDurationAndEasing(t *testing.T) {
	for _, tc := range []struct{ configured, expected time.Duration }{
		{0, 240 * time.Millisecond},
		{180 * time.Millisecond, 180 * time.Millisecond},
		{600 * time.Millisecond, 600 * time.Millisecond},
		{-time.Second, 240 * time.Millisecond},
	} {
		open := ui.NewSignal(false)
		value := strings.Repeat("Readable prose 中文 with a clear final line. ", 12)
		h := testkit.New(t, func() {
			expandabletext.Text(open, value, expandabletext.Options{
				Duration: tc.configured, Ease: ui.Linear,
			}).Style(s.Width(300))
		}, testkit.WithSize(500, 1000))
		h.Frame()
		closed := h.MustFind("展开更多")

		fullOpen := ui.NewSignal(true)
		fullH := testkit.New(t, func() {
			expandabletext.Text(fullOpen, value, expandabletext.Options{}).Style(s.Width(300))
		}, testkit.WithSize(500, 1000), testkit.WithReduceMotion(true))
		fullH.Frame()
		full := fullH.MustFind("收起")

		h.MustClick("展开更多")
		// Click runs a trailing 16ms Frame and Advance ends with another 16ms Frame.
		h.Advance(tc.expected/2 - 32*time.Millisecond)
		moving := h.MustFind("收起")
		want := (closed.Y + full.Y) / 2
		tolerance := (full.Y - closed.Y) * .04
		if delta := moving.Y - want; delta > tolerance || delta < -tolerance {
			t.Fatalf("duration=%v: half-time Y=%v, expected linear midpoint %v (closed=%v full=%v)", tc.configured, moving.Y, want, closed.Y, full.Y)
		}
		if !h.FrameRequested() && !h.Animating() {
			t.Fatalf("duration=%v stopped before completing", tc.configured)
		}
		h.Advance(tc.expected)
		if h.FrameRequested() || h.Animating() {
			t.Fatalf("duration=%v kept requesting frames", tc.configured)
		}
	}
}

func TestMeasuredLineBudgetForTallGlyphs(t *testing.T) {
	open := ui.NewSignal(false)
	value := "中文😀\nSecond line"
	h := testkit.New(t, func() {
		expandabletext.Text(open, value, expandabletext.Options{
			Lines: 2, FontSize: 32, LineHeight: .2,
		}).Style(s.Width(700))
	}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
	h.Frame()
	if _, ok := h.Find("展开更多"); ok {
		t.Fatal("exactly two measured rows must not expose a redundant disclosure with small leading")
	}
}

func TestUnicodeWhitespaceAndLeadingBlankPreview(t *testing.T) {
	open := ui.NewSignal(false)
	value := "\u2003\nFirst 😀\n\u00a0\nLast paragraph"
	h := testkit.New(t, func() {
		expandabletext.Text(open, value, expandabletext.Options{
			Lines: 3, FontSize: 20, LineHeight: 1.5,
		}).Style(s.Width(500))
	}, testkit.WithSize(600, 700), testkit.WithReduceMotion(true))
	h.Frame()
	toggle, ok := h.Find("展开更多")
	if !ok || toggle.Y != 64 {
		t.Fatalf("retain leading gap, omit trailing Unicode whitespace row: %+v", toggle)
	}
	if !h.HasText(value) {
		t.Fatal("original Unicode content disappeared")
	}
}

func TestDisclosureMountingPreservesSiblingFocus(t *testing.T) {
	value := ui.NewSignal("Short text")
	open := ui.NewSignal(false)
	var tail ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			expandabletext.Text(open, value, expandabletext.Options{}).Style(s.Width(300))
			tail = ui.Button("Tail action")
		})
	}, testkit.WithSize(500, 1000), testkit.WithReduceMotion(true))
	h.Frame()
	h.MustClick("Tail action")
	for _, next := range []string{strings.Repeat("Long 中文 content. ", 30), "Short text again"} {
		value.Set(next)
		h.Frame()
		h.Frame()
		if !ui.Untrack(tail.Focused) {
			t.Fatal("disclosure mount/unmount changed an unrelated sibling's identity/focus")
		}
	}
	if _, ok := h.Find("展开更多"); ok {
		t.Fatal("short text kept disclosure subtree")
	}
}

func TestWindowHideSettlesDisclosureHeight(t *testing.T) {
	for _, initial := range []bool{false, true} {
		open := ui.NewSignal(initial)
		value := strings.Repeat("A long line of native text. ", 20)
		h := testkit.New(t, func() {
			expandabletext.Text(open, value, expandabletext.Options{Duration: 5 * time.Second}).Style(s.Width(300))
			ui.Text("Below disclosure")
		}, testkit.WithSize(420, 900))
		h.Frame()
		before := h.MustFind("Below disclosure")
		open.Set(!initial)
		h.Frame()
		h.Advance(100 * time.Millisecond)
		if !h.FrameRequested() && !h.Animating() {
			t.Fatal("height did not start moving")
		}
		h.SetWindowHidden(true)
		h.SetWindowHidden(false)
		h.Advance(100 * time.Millisecond)
		now := h.MustFind("Below disclosure")
		if (now.Y > before.Y) != open.Peek() || h.FrameRequested() || h.Animating() {
			t.Fatalf("opening=%v: quick hide/show did not settle, before=%+v now=%+v pending=%v",
				open.Peek(), before, now, h.FrameRequested() || h.Animating())
		}
	}
}

func TestToggleReservesThemeFontWidth(t *testing.T) {
	open := ui.NewSignal(false)
	label := "iiiiiiiiiiiiii"
	var expected float32
	h := testkit.New(t, func() {
		c := ui.Current()
		host := *theme.Resolve(theme.AppearanceLight, false).Native
		host.Font = "monospace"
		c.SetTheme(&host)
		expected = c.ShapeText(label, s.Of(s.Font(host.Font), s.FontSize(theme.TokensFor(nil).Typography.Label)), 0).Width
		ui.Column().Style(s.Padding(12)).Children(func() {
			expandabletext.Text(open, "one\ntwo\nthree", expandabletext.Options{
				Lines: 1, MoreLabel: prop.Str(label), LessLabel: prop.Str("less"),
			})
		})
	}, testkit.WithSize(440, 240), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	h.Frame()
	btn := h.MustAccessByRole(ui.RoleButton, label)
	if math.Abs(float64(btn.Bounds.W-(expected+8+5+12))) > 2 {
		t.Fatalf("toggle width %.1f; label width %.1f", btn.Bounds.W, expected)
	}
}

func TestBodyTextMatchesToggleReadingEdge(t *testing.T) {
	value := "First line of body text\nSecond line of body text\nThird line of body text\nFourth line of body text"
	for _, tc := range []struct {
		name string
		opts theme.AppearanceOptions
	}{
		{name: "light", opts: theme.AppearanceOptions{Mode: theme.AppearanceLight}},
		{name: "dark", opts: theme.AppearanceOptions{Mode: theme.AppearanceDark}},
		{name: "black-hc", opts: theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
					expandabletext.Text(open, value, expandabletext.Options{
						Lines: 2,
					}).Style(s.Width(360))
				})
			}, testkit.WithSize(480, 320), testkit.WithAppearanceOptions(tc.opts), testkit.WithReduceMotion(true))
			h.Frame()

			body := h.MustFind(value)
			toggle := h.MustAccessByRole(ui.RoleButton, "展开更多")
			// While collapsed, the button's own label is "展开更多", so Find("收起")
			// resolves the inner stacked label text inside the button content box
			// (which shares InsetStart(0) with the visible "展开更多" text).
			innerCollapsedLabel := h.MustFind("收起")
			wantBorder := float32(0)
			if theme.TraitsFor(tc.opts.Mode, tc.opts.HighContrast).StrongBorders {
				wantBorder = theme.BorderWidthBase
			}
			wantLabelX := body.X + wantBorder
			if math.Abs(float64(innerCollapsedLabel.X-wantLabelX)) > 0.5 {
				t.Fatalf("collapsed toggle label left edge %.1f != want %.1f (body.X=%.1f, toggle=%+v)", innerCollapsedLabel.X, wantLabelX, body.X, toggle.Bounds)
			}
			if math.Abs(float64(innerCollapsedLabel.X-(toggle.Bounds.X+4+wantBorder))) > 0.5 {
				t.Fatalf("collapsed toggle label edge %.1f inconsistent with toggle=%+v and border=%.1f", innerCollapsedLabel.X, toggle.Bounds, wantBorder)
			}

			// Expanded: button label becomes "收起", so Find("展开更多") resolves
			// the inner label text and must stay aligned on the exact same X edge.
			open.Set(true)
			h.Frame()
			innerExpandedLabel := h.MustFind("展开更多")
			if math.Abs(float64(innerExpandedLabel.X-wantLabelX)) > 0.5 {
				t.Fatalf("expanded toggle label left edge %.1f != want %.1f (body.X=%.1f)", innerExpandedLabel.X, wantLabelX, body.X)
			}
		})
	}
}

func TestSubpixelWidthJitterDoesNotInvalidate(t *testing.T) {
	open := ui.NewSignal(false)
	value := strings.Repeat("Wrapping line content for deadband check. ", 12)
	width := ui.NewSignal[float32](280)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Dynamic(func() s.Attr {
			return s.Width(width.Get())
		})).Children(func() {
			expandabletext.Text(open, value, expandabletext.Options{Lines: 2})
		})
	}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))
	h.Frame()
	if h.FrameRequested() || h.Animating() {
		t.Fatal("initial layout did not settle")
	}

	// Sub-0.5 DIP jitter must not trigger a remeasurement pass or extra frame.
	h.AssertBudget("subpixel-jitter", testkit.Budget{Made: testkit.Zero}, func() {
		width.Set(280.25)
		h.Frame()
	})
	if h.FrameRequested() || h.Animating() {
		t.Fatal("sub-0.5 DIP width jitter scheduled a spurious frame")
	}

	// A meaningful width change remeasures and settles cleanly.
	width.Set(240)
	h.Frame()
	h.Frame()
	if h.FrameRequested() || h.Animating() {
		t.Fatal("layout did not settle after meaningful width change")
	}
}

func TestStaticNilAndTypedNilInputsStayClean(t *testing.T) {
	type customString string
	var nilFn func() string
	var nilSig *ui.Signal[string]
	var nilMemo *ui.Memo[string]
	var nilAsync *ui.Async[string]
	constClosure := func() string { return "fixed constant text" }

	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280), s.Gap(4)).Children(func() {
			expandabletext.Text(open, nilFn, expandabletext.Options{})
			expandabletext.Text(open, nilSig, expandabletext.Options{})
			expandabletext.Text(open, nilMemo, expandabletext.Options{})
			expandabletext.Text(open, nilAsync, expandabletext.Options{})
			expandabletext.Text(open, constClosure, expandabletext.Options{
				Lines: 2,
			})
			expandabletext.Text(nil, customString("named string"), expandabletext.Options{})
		})
	}, testkit.WithSize(400, 400), testkit.WithReduceMotion(true))
	h.Frame()
	if !h.HasText("fixed constant text") || !h.HasText("named string") {
		t.Fatalf("missing static/constant-closure texts: %v", h.Texts())
	}
}

func TestOffscreenAndLiveThemeSwitchAndNonClobberingRoot(t *testing.T) {
	open := ui.NewSignal(false)
	value := strings.Repeat("Offscreen disclosure text with multiple wrapped lines. ", 16)
	rootDrawn := false
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(320), s.Height(120)).Children(func() {
			ui.Box().Style(s.Height(600), s.NoShrink(true))
			expandabletext.Text(open, value, expandabletext.Options{
				Lines: 2, Duration: 500 * time.Millisecond,
			}).Draw(func(*ui.Painter, ui.Rect) {
				rootDrawn = true
			})
		})
	}, testkit.WithSize(400, 200))
	h.Frame()

	// Toggling while initially offscreen must snap with zero animation frames.
	open.Set(true)
	h.Frame()
	if h.FrameRequested() || h.Animating() {
		t.Fatal("offscreen toggle scheduled animation frames")
	}

	// Live theme switch across Light -> Dark -> Black OLED + HighContrast stays clean.
	h.SetMode(theme.AppearanceDark)
	h.SetMode(theme.AppearanceBlack)
	h.SetPreferences(ui.Preferences{HighContrast: true})
	h.SetMode(theme.AppearanceLight)

	// Verify caller Draw hook on returned root is preserved when visible.
	open2 := ui.NewSignal(false)
	h2 := testkit.New(t, func() {
		expandabletext.Text(open2, value, expandabletext.Options{Lines: 2}).
			Style(s.Width(300)).
			Draw(func(*ui.Painter, ui.Rect) { rootDrawn = true })
	}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))
	h2.Frame()
	if !rootDrawn {
		t.Fatal("caller Draw hook on returned root was clobbered")
	}
}

func TestExpandableTextDisabledContract(t *testing.T) {
	value := strings.Repeat("Long expandable paragraph designed to wrap past two lines cleanly. ", 8)
	var open *ui.Signal[bool]
	var fires int
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			open = ui.NewSignal(false)
			fires = 0
			ui.Watch(open.Get, func(next, prev bool) {
				if next != prev {
					fires++
				}
			})
			return expandabletext.Text(open, value, expandabletext.Options{
				Lines:     2,
				MoreLabel: prop.Str("Show more"),
				LessLabel: prop.Str("Show less"),
			}).Style(s.Width(280))
		},
		Trigger: func(h *testkit.Harness) {
			label := "Show more"
			if open.Peek() {
				label = "Show less"
			}
			h.MustClickAccess(label)
		},
		Fires: func() int { return fires },
	})
}

func TestExpandableTextRejectsSecondaryCaptureSteal(t *testing.T) {
	value := strings.Repeat("Long expandable paragraph designed to wrap past two lines cleanly. ", 8)
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280), s.Gap(8)).Children(func() {
			ui.Button("Other")
			expandabletext.Text(open, value, expandabletext.Options{
				Lines:     2,
				MoreLabel: prop.Str("Show more"),
				LessLabel: prop.Str("Show less"),
			}).Style(s.Width(s.Fill))
		})
	}, testkit.WithSize(320, 220), testkit.WithReduceMotion(true))
	h.Frame()

	other := h.MustAccessByRole(ui.RoleButton, "Other").Bounds.Center()
	toggle := h.MustAccessByRole(ui.RoleButton, "Show more").Bounds.Center()
	// Primary press starts on Other, secondary button steals capture onto toggle, primary releases over toggle.
	h.PressButton(other, 0, 1)
	h.PressButton(toggle, 1, 1)
	h.ReleaseButton(toggle, 0)
	h.ReleaseButton(toggle, 1)
	h.Frame()
	if open.Peek() {
		t.Fatal("toggle activated after secondary-button capture transfer")
	}
}
