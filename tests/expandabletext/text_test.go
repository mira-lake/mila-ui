package expandabletext_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDisclosureLabelsFollowLocale(t *testing.T) {
	var expanded bool
	var options expandabletext.Options
	options.Lines = 1
	options.ReduceMotion = true
	tt := ui.NewTester(func(c *ui.Context) {
		expandabletext.Text(c, &expanded, "one\ntwo\nthree", options).Width(240)
	}, 400, 300)

	for _, tc := range []struct{ locale, more, less string }{
		{"zh-Hans", "展开更多", "收起"},
		{"en", "Read more", "Show less"},
	} {
		tt.SetLocale(tc.locale)
		for _, label := range []string{tc.more, tc.less} {
			if err := tt.Click(label); err != nil {
				t.Fatalf("%s: %v", tc.locale, err)
			}
		}
		if expanded {
			t.Fatalf("%s: disclosure did not close", tc.locale)
		}
	}

	options.MoreLabel, options.LessLabel = "Open transcript", "Fold transcript"
	tt.SetLocale("zh-Hans")
	for _, label := range []string{options.MoreLabel, options.LessLabel} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMeasuredOverflowAndHostState(t *testing.T) {
	open := false
	value := strings.Repeat("中文 English text mixed with long instructions. ", 15) + "\n\nhttps://example.org/" + strings.Repeat("long", 60)
	width := float32(300)
	var root ui.Handle
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			c.Key("message-id")
			expandabletext.Text(c, &open, value, expandabletext.Options{Lines: 3, ReduceMotion: true}).Width(width).Bind(&root)
		})
	}, 800, 1200)
	tt.Advance(time.Second)
	if _, ok := tt.Find("展开更多"); !ok {
		t.Fatal("missing overflow trigger")
	}
	if err := tt.Click("展开更多"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !open {
		t.Fatal("click did not update host state")
	}
	if _, ok := tt.Find(value); !ok {
		t.Fatal("original text missing")
	}
	value = "Short text."
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := tt.Find("收起"); ok {
		t.Fatal("short content has toggle")
	}
	if !open {
		t.Fatal("render overwrote host intent")
	}
}

func TestWidthTypographyAndIndependentIdentity(t *testing.T) {
	width := float32(180)
	size := float32(14)
	body := "中文 English words with a wrapping line and instructions."
	a, b := false, false
	reverse := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			build := func(id string, open *bool) {
				c.Key(id)
				expandabletext.Text(c, open, body, expandabletext.Options{Lines: 2, FontSize: size, ReduceMotion: true}).Width(width)
			}
			if reverse {
				build("b", &b)
				build("a", &a)
			} else {
				build("a", &a)
				build("b", &b)
			}
		})
	}, 900, 1000)
	tt.Frame()
	if _, ok := tt.Find("展开更多"); !ok {
		t.Fatal("narrow text should overflow")
	}
	a = true
	reverse = true
	tt.Frame()
	if !a || b {
		t.Fatal("state crossed identity")
	}
	width = 800
	tt.Frame()
	if _, ok := tt.Find("展开更多"); ok {
		t.Fatal("wide short content retained toggle")
	}
	size = 64
	tt.Frame()
	if _, ok := tt.Find("展开更多"); !ok {
		t.Fatal("font change did not remeasure")
	}
}

func TestMotionReversalAndRemovalStop(t *testing.T) {
	open, visible := false, true
	value := strings.Repeat("A readable paragraph with 中文 text. ", 25)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			if visible {
				c.Key("stable")
				expandabletext.Text(c, &open, value, expandabletext.Options{}).Width(300)
			}
		})
	}, 500, 1400)
	tt.Frame()
	for i := 0; i < 5; i++ {
		open = !open
		tt.Frame()
		tt.Advance(60 * time.Millisecond)
	}
	tt.Advance(2 * time.Second)
	if tt.FramePending() {
		t.Fatal("resting motion keeps frames pending")
	}
	visible = false
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("removed text keeps frames pending")
	}
}

func TestDisclosureMotionPreferences(t *testing.T) {
	const duration = 240 * time.Millisecond
	value := strings.Repeat("A paragraph with enough text to wrap. ", 12)
	for _, mode := range []struct {
		name           string
		option, system bool
	}{
		{name: "option", option: true},
		{name: "system", system: true},
		{name: "animated"},
	} {
		t.Run(mode.name, func(t *testing.T) {
			open := false
			tt := ui.NewTesterWith(func(c *ui.Context) {
				expandabletext.Text(c, &open, value, expandabletext.Options{
					ReduceMotion: mode.option, Duration: duration, Ease: ui.Linear,
				}).Width(300)
			}, 500, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: mode.system}})
			toggleY := func(label string) float32 {
				t.Helper()
				r, ok := tt.Find(label)
				if !ok {
					t.Fatalf("missing %q toggle", label)
				}
				return r.Y
			}
			check := func(label string, start float32, opening bool) float32 {
				t.Helper()
				tt.Frame()
				first := toggleY(label)
				pending := tt.FramePending()
				tt.Advance(duration / 2)
				mid := toggleY(label)
				tt.Advance(duration)
				end := toggleY(label)
				if opening && end <= start || !opening && end >= start {
					t.Fatalf("%q did not move to the expected endpoint: %v -> %v", label, start, end)
				}
				if mode.option || mode.system {
					if first != end || mid != end || pending {
						t.Fatalf("%q did not jump to %v: first=%v, midpoint=%v, frame pending=%v", label, end, first, mid, pending)
					}
				} else if !pending || mid <= min(start, end) || mid >= max(start, end) {
					t.Fatalf("%q did not animate between %v and %v: midpoint=%v, frame pending=%v", label, start, end, mid, pending)
				}
				if tt.FramePending() {
					t.Fatalf("%q did not settle", label)
				}
				return end
			}
			folded := toggleY("展开更多")
			open = true
			expanded := check("收起", folded, true)
			open = false
			if got := check("展开更多", expanded, false); got != folded {
				t.Fatalf("collapsed toggle Y=%v, want %v", got, folded)
			}
		})
	}
}

func TestNativeSelectionAndKeyboard(t *testing.T) {
	value := strings.Repeat("Native selection 中文. ", 12)
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Children(func() {
			c.Key("message")
			expandabletext.Text(c, &open, value, expandabletext.Options{ReduceMotion: true}).Width(320)
		})
	}, 600, 800)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if !open {
		t.Fatal("keyboard did not open disclosure")
	}
	r, ok := tt.Find(value)
	if !ok {
		t.Fatal("missing full value")
	}
	tt.ClickAt(r.X+20, r.Y+10)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != value {
		t.Fatalf("selection changed original value: %q", tt.Clipboard())
	}
	if err := tt.Click("收起"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	if !open {
		t.Fatal("collapse lost trigger keyboard focus")
	}
}

func TestEmptyAndUncontrolledStayIdle(t *testing.T) {
	for _, value := range []string{"", "Short content", strings.Repeat("long words ", 100)} {
		tt := ui.NewTester(func(c *ui.Context) { expandabletext.Text(c, nil, value, expandabletext.Options{}).Width(280) }, 400, 900)
		tt.Frame()
		tt.Advance(time.Second)
		if _, ok := tt.Find("展开更多"); ok {
			t.Fatal("nil state should display full content")
		}
		if tt.FramePending() {
			t.Fatal("uncontrolled content keeps requesting frames")
		}
	}
}

func TestFirstFoldedPaintBoundsText(t *testing.T) {
	value := strings.Repeat("Text wraps within a constrained column. ", 20)
	for _, open := range []bool{false, true} {
		firstPaintY := float32(-1)
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Width(260).Children(func() {
				expandabletext.Text(c, &open, value, expandabletext.Options{
					Lines: 2, FontSize: 20, LineHeight: 1.5, ReduceMotion: true,
				})
				ui.Box(c).Size(5, 5).Draw(func(_ *ui.Painter, r ui.Rect) {
					if firstPaintY < 0 {
						firstPaintY = r.Y
					}
				})
			})
		}, 500, 1500)
		if open && firstPaintY <= 60 || !open && firstPaintY != 60 {
			t.Fatalf("open=%v: sibling first painted at Y=%v for a 60-DIP preview", open, firstPaintY)
		}
		if tt.FramePending() {
			t.Fatal("initial layout did not settle")
		}
	}
}

func TestOpenTextUsesNativeHeight(t *testing.T) {
	value := strings.Repeat("A long line of native text. ", 8)
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(250).LetterSpacing(3).Children(func() {
			expandabletext.Text(c, nil, value, expandabletext.Options{Lines: 2})
			expandabletext.Text(c, &open, value+" Expanded.", expandabletext.Options{Lines: 2})
			ui.Text(c, value).Label("Native uncontrolled reference").LineHeight(1.6).PreserveSpaces()
			ui.Text(c, value+" Expanded.").Label("Native expanded reference").LineHeight(1.6).PreserveSpaces()
		})
	}, 400, 1300)
	for _, tc := range []struct{ text, label string }{
		{value, "Native uncontrolled reference"},
		{value + " Expanded.", "Native expanded reference"},
	} {
		body, ok := tt.Find(tc.text)
		native, hasReference := tt.Find(tc.label)
		if !ok || !hasReference || math.Abs(float64(body.H-native.H)) > .01 {
			t.Errorf("%s: component height %v, native height %v", tc.label, body.H, native.H)
		}
	}
}

func TestFoldedTextExcludesInheritedSelection(t *testing.T) {
	value := "أهلاً 👩‍💻 中文\r\n\u00a0\r\n123 !؟\r\nThe last paragraph."
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(320).Selectable().Direction(ui.RightToLeft).Children(func() {
			expandabletext.Text(c, &open, value, expandabletext.Options{
				Lines: 2, FontSize: 20, LineHeight: 1.5, Ease: ui.Linear,
			})
		})
	}, 400, 500)
	toggle, ok := tt.Find("展开更多")
	if !ok || toggle.Y != 34 {
		t.Fatalf("CRLF and trailing Unicode whitespace should leave one visible preview row: %+v", toggle)
	}
	copyBody := func() string {
		t.Helper()
		r, ok := tt.Find(value)
		if !ok {
			t.Fatal("missing original text")
		}
		tt.SetClipboard("")
		tt.ClickAt(r.X+r.W-20, r.Y+10)
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Key(ui.Cmd, ui.KeyC)
		return tt.Clipboard()
	}
	if got := copyBody(); got != "" {
		t.Fatalf("folded text inherited selection: %q", got)
	}
	open = true
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if got := copyBody(); got != "" {
		t.Fatalf("opening text inherited selection: %q", got)
	}
	tt.Advance(240 * time.Millisecond)
	if got := copyBody(); got != value {
		t.Fatalf("expanded native selection changed original value: %q", got)
	}
	open = false
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if got := copyBody(); got != "" {
		t.Fatalf("closing text inherited selection: %q", got)
	}
	tt.Advance(240 * time.Millisecond)
	if open || tt.FramePending() {
		t.Fatal("host expansion intent changed or motion did not settle")
	}
}

func TestPreviewTrimsOnlyTrailingEmptyLineBoxes(t *testing.T) {
	value := "First 中文😀\n\nSecond paragraph\n\nThird paragraph\n\nFourth paragraph"
	for _, tc := range []struct {
		lines int
		wantY float32
	}{{2, 34}, {4, 94}} {
		open := false
		tt := ui.NewTester(func(c *ui.Context) {
			expandabletext.Text(c, &open, value, expandabletext.Options{Lines: tc.lines, FontSize: 20, LineHeight: 1.5, ReduceMotion: true}).Width(500)
		}, 600, 700)
		tt.Frame()
		toggle, ok := tt.Find("展开更多")
		if !ok || toggle.Y != tc.wantY {
			t.Fatalf("%d-line budget: toggle at %+v, want Y=%v (preserving interior gaps)", tc.lines, toggle, tc.wantY)
		}
		if !tt.HasText(value) {
			t.Fatal("clamp changed full original value")
		}
		if err := tt.Click("展开更多"); err != nil {
			t.Fatal(err)
		}
		r, _ := tt.Find(value)
		tt.ClickAt(r.X+10, r.Y+10)
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Key(ui.Cmd, ui.KeyC)
		if tt.Clipboard() != value {
			t.Fatal("full-value selection changed paragraph breaks")
		}
	}
}

func TestConfigurableTransitionDurationAndEasing(t *testing.T) {
	for _, tc := range []struct{ configured, expected time.Duration }{
		{0, 240 * time.Millisecond}, {180 * time.Millisecond, 180 * time.Millisecond},
		{600 * time.Millisecond, 600 * time.Millisecond}, {-time.Second, 240 * time.Millisecond},
	} {
		open := false
		value := strings.Repeat("Readable prose 中文 with a clear final line. ", 12)
		tt := ui.NewTester(func(c *ui.Context) {
			expandabletext.Text(c, &open, value, expandabletext.Options{Duration: tc.configured, Ease: ui.Linear}).Width(300)
		}, 500, 1000)
		tt.Frame()
		closed, _ := tt.Find("展开更多")
		fullOpen := true
		fullTester := ui.NewTester(func(c *ui.Context) {
			expandabletext.Text(c, &fullOpen, value, expandabletext.Options{ReduceMotion: true}).Width(300)
		}, 500, 1000)
		fullTester.Frame()
		full, _ := fullTester.Find("收起")
		if err := tt.Click("展开更多"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(tc.expected / 2)
		moving, _ := tt.Find("收起")
		want := (closed.Y + full.Y) / 2
		// Native frames quantize sampling; distinguish linear from ease-out
		// without asserting a sub-frame timestamp.
		tolerance := (full.Y - closed.Y) * .04
		if delta := moving.Y - want; delta > tolerance || delta < -tolerance {
			t.Fatalf("duration=%v: half-time Y=%v, expected linear midpoint %v", tc.configured, moving.Y, want)
		}
		if !tt.FramePending() {
			t.Fatalf("duration=%v stopped before completing", tc.configured)
		}
		tt.Advance(tc.expected)
		if tt.FramePending() {
			t.Fatalf("duration=%v kept requesting frames", tc.configured)
		}
	}
}

func TestMeasuredLineBudgetForTallGlyphs(t *testing.T) {
	open := false
	value := "中文😀\nSecond line"
	tt := ui.NewTester(func(c *ui.Context) {
		expandabletext.Text(c, &open, value, expandabletext.Options{Lines: 2, FontSize: 32, LineHeight: .2, ReduceMotion: true}).Width(700)
	}, 800, 600)
	tt.Frame()
	if _, ok := tt.Find("展开更多"); ok {
		t.Fatal("exactly two measured rows must not expose a redundant disclosure with small leading")
	}
}

func TestUnicodeWhitespaceAndLeadingBlankPreview(t *testing.T) {
	open := false
	value := "\u2003\nFirst 😀\n\u00a0\nLast paragraph"
	tt := ui.NewTester(func(c *ui.Context) {
		expandabletext.Text(c, &open, value, expandabletext.Options{Lines: 3, FontSize: 20, LineHeight: 1.5, ReduceMotion: true}).Width(500)
	}, 600, 700)
	tt.Frame()
	toggle, ok := tt.Find("展开更多")
	if !ok || toggle.Y != 64 {
		t.Fatalf("retain leading gap, omit trailing Unicode whitespace row: %+v", toggle)
	}
	if !tt.HasText(value) {
		t.Fatal("original Unicode content disappeared")
	}
}

func TestDisclosureMountingPreservesSiblingFocus(t *testing.T) {
	value := "Short text"
	open := false
	var tail ui.Handle
	focused := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			c.Key("message")
			expandabletext.Text(c, &open, value, expandabletext.Options{ReduceMotion: true}).Width(300)
			ui.Button(c, "Tail action").Bind(&tail)
			focused = tail.Focused(c)
		})
	}, 500, 1000)
	if err := tt.Click("Tail action"); err != nil {
		t.Fatal(err)
	}
	for _, next := range []string{strings.Repeat("Long 中文 content. ", 30), "Short text again"} {
		value = next
		tt.Frame()
		if !focused {
			t.Fatal("disclosure mount/unmount changed an unrelated sibling's identity/focus")
		}
	}
	if _, ok := tt.Find("展开更多"); ok {
		t.Fatal("short text kept disclosure subtree")
	}
}

func TestWindowHideSettlesDisclosureHeight(t *testing.T) {
	for _, initial := range []bool{false, true} {
		open := initial
		value := strings.Repeat("A long line of native text. ", 20)
		tt := ui.NewTester(func(c *ui.Context) {
			expandabletext.Text(c, &open, value, expandabletext.Options{Duration: 5 * time.Second}).Width(300)
			ui.Text(c, "Below disclosure")
		}, 420, 900)
		before, _ := tt.Find("Below disclosure")
		open = !initial
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		if !tt.FramePending() {
			t.Fatal("height did not start moving")
		}
		tt.SetWindowHidden(true)
		tt.SetWindowHidden(false)
		tt.Advance(100 * time.Millisecond)
		now, ok := tt.Find("Below disclosure")
		if !ok || (now.Y > before.Y) != open || tt.FramePending() {
			t.Fatalf("opening=%v: quick hide/show did not settle, before=%+v now=%+v pending=%v", open, before, now, tt.FramePending())
		}
	}
}

func TestToggleReservesThemeFontWidth(t *testing.T) {
	host := theme.Theme(false)
	host.Font = "monospace"
	open := false
	label := "iiiiiiiiiiiiii"
	var expected float32
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(host)
		expected, _ = c.MeasureText(0, ui.Span{Font: host.Font, Text: label, Size: theme.TokensFor(nil).Typography.Label})
		expandabletext.Text(c, &open, "one\ntwo\nthree", expandabletext.Options{Lines: 1, MoreLabel: label, LessLabel: "less", ReduceMotion: true})
	}, 440, 240)
	button, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || math.Abs(float64(button.Bounds.W-(expected+8+5+12))) > 2 {
		t.Fatalf("toggle width %.1f; label width %.1f", button.Bounds.W, expected)
	}
}

func TestBodyTextMatchesToggleReadingEdge(t *testing.T) {
	open := false
	value := "First line of body text\nSecond line of body text\nThird line of body text\nFourth line of body text"
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Children(func() {
			c.Key("aligned")
			expandabletext.Text(c, &open, value, expandabletext.Options{
				Lines:        2,
				ReduceMotion: true,
			}).Width(360)
		})
	}, 480, 320)
	tt.Frame()
	body, ok := tt.Find(value)
	if !ok {
		t.Fatal("body text not found")
	}
	toggle, ok := tt.AccessByRole(ui.RoleButton, "展开更多")
	if !ok {
		t.Fatal("toggle button not found")
	}
	// Toggle button has 4 DIP horizontal padding so its visible text starts at
	// toggle.Bounds.X + 4, matching body.X.
	if math.Abs(float64(body.X-(toggle.Bounds.X+4))) > 0.5 {
		t.Fatalf("body left edge %.1f differs from toggle text edge %.1f (toggle=%+v)", body.X, toggle.Bounds.X+4, toggle.Bounds)
	}
}

func TestSubpixelWidthJitterDoesNotInvalidate(t *testing.T) {
	open := false
	value := strings.Repeat("Wrapping line content for deadband check. ", 12)
	width := float32(280)
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Width(width).Children(func() {
			expandabletext.Text(c.Key("deadband"), &open, value, expandabletext.Options{Lines: 2, ReduceMotion: true})
		})
	}, 400, 300)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("initial layout did not settle")
	}
	beforeJitter := builds
	width = 280.25
	tt.Frame()
	if got := builds - beforeJitter; got != 1 || tt.FramePending() {
		t.Fatalf("sub-0.5 DIP width jitter scheduled a spurious invalidation: builds=%d pending=%v", got, tt.FramePending())
	}
	beforeResize := builds
	width = 240
	tt.Frame()
	if got := builds - beforeResize; got < 2 {
		t.Fatalf("meaningful 40 DIP width change did not trigger remeasurement invalidation: builds=%d", got)
	}
	if tt.FramePending() {
		t.Fatal("layout did not settle after meaningful width change")
	}
}
