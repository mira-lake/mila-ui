package speechbubble_test

import (
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/speechbubble"
)

func TestLongBubbleDisclosureToggleSingleLineAndClamped(t *testing.T) {
	body := "Put each piece of information where it belongs.\n\n" +
		strings.Repeat("This longer paragraph wraps cleanly across narrow widths. English, 中文, numbers 123 remain readable. ", 8)
	refStyle := s.Dynamic(func() s.Attr {
		ts := theme.TokensOf().Get().Typography.Style(theme.TextLabel)
		ts.LineHeight = theme.LineHeightCompact
		return s.Of(ts.Attr(), s.LetterSpacing(0), s.SingleLine(true))
	})
	for _, tc := range []struct{ name, locale, more, less string }{
		{"english", "en", "Read more", "Show less"},
		{"chinese", "zh-Hans", "展开全文", "收起"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expanded := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Align(s.Start)).Children(func() {
					speechbubble.Bubble(speechbubble.Options{Text: prop.Str(body), Metadata: prop.Str("Turn 73"), MaxWidth: 640, PreviewLines: 4, Expanded: expanded})
					ui.Text(tc.more).Label("ref-more").Style(refStyle).AccessHidden(true)
					ui.Text(tc.less).Label("ref-less").Style(refStyle).AccessHidden(true)
				})
			}, testkit.WithSize(800, 720), testkit.WithReduceMotion(true))
			h.SetLocale(tc.locale)
			h.Frame()

			check := func(phase, btnLabel, innerLabel, refLabel string) ui.Rect {
				t.Helper()
				btn, inner, ref := h.MustAccessByRole(ui.RoleButton, btnLabel).Bounds, h.MustFind(innerLabel), h.MustFind(refLabel)
				if inner.X <= btn.X || inner.X+inner.W >= btn.X+btn.W || inner.Y < btn.Y || inner.Y+inner.H > btn.Y+btn.H ||
					btn.H > 30 || inner.H > ref.H+0.5 || inner.H >= ref.H*1.5 || inner.W+0.5 < ref.W ||
					math.Abs(float64((inner.Y+inner.H*0.5)-(btn.Y+btn.H*0.5))) > 1.5 {
					t.Fatalf("%s: bubble %q invalid: inner=%+v ref=%+v btn=%+v", phase, innerLabel, inner, ref, btn)
				}
				return btn
			}
			collapsed := check("collapsed", tc.more, tc.less, "ref-less")
			h.MustClickRole(ui.RoleButton, tc.more)
			h.Frame()
			open := check("expanded", tc.less, tc.more, "ref-more")
			h.MustClickRole(ui.RoleButton, tc.less)
			h.Frame()
			if expanded.Peek() || math.Abs(float64(collapsed.W-open.W)) > 0.5 {
				t.Fatalf("bubble toggle failed or shifted width: open=%v %+v -> %+v", expanded.Peek(), collapsed, open)
			}
		})
	}

	t.Run("narrow", func(t *testing.T) {
		expanded := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12)).Children(func() {
				speechbubble.Bubble(speechbubble.Options{Text: prop.Str(strings.Repeat("Long message content inside a narrow bubble. ", 4)), MaxWidth: 100, PreviewLines: 2, Expanded: expanded})
			})
		}, testkit.WithSize(140, 900), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()
		labels := [2]string{"Read more", "Show less"}
		for i, label := range labels {
			btn := h.MustAccessByRole(ui.RoleButton, label).Bounds
			inner := h.MustFind(labels[1-i])
			if btn.H > 30 || btn.X < 12 || btn.X+btn.W > 128 || inner.W <= 0 ||
				inner.Y < btn.Y || inner.Y+inner.H > btn.Y+btn.H || inner.X+inner.W > btn.X+btn.W-12 {
				t.Fatalf("narrow bubble toggle %q: label %+v escaped button %+v", label, inner, btn)
			}
			h.MustClickRole(ui.RoleButton, label)
			h.Frame()
			if expanded.Peek() != (i == 0) {
				t.Fatalf("narrow bubble click %q: open=%v", label, expanded.Peek())
			}
		}
	})
}

func TestCompositeDisclosureFitsBody(t *testing.T) {
	for _, tc := range []struct{ locale, more, less string }{{"en", "Show all", "Show less"}, {"zh-Hans", "展开全部", "收起"}} {
		t.Run(tc.locale, func(t *testing.T) {
			h := testkit.New(t, func() {
				speechbubble.Bubble(speechbubble.Options{
					FullWidth: true, Text: prop.Str("Test"), PreviewLines: 1, AttachmentCount: 1,
					Attachments: func() { speechbubble.Attachment(speechbubble.AttachmentOptions{Name: prop.Str("file.pdf")}) },
				})
			}, testkit.WithSize(100, 500), testkit.WithReduceMotion(true))
			h.SetLocale(tc.locale)
			h.Frame()
			for _, label := range []string{tc.more, tc.less} {
				r := h.MustAccessByRole(ui.RoleButton, label).Bounds
				if r.X < 17 || r.X+r.W > 83 || r.H > 30 {
					t.Errorf("%q outside body: %+v", label, r)
				}
				h.MustClickRole(ui.RoleButton, label)
				h.Frame()
			}
		})
	}
}

func TestCompositeDisclosureCancelsPressOnHostStateChange(t *testing.T) {
	expanded := ui.NewSignal(false)
	h := testkit.New(t, func() {
		speechbubble.Bubble(speechbubble.Options{PreviewLines: 1, Expanded: expanded, Content: func() { ui.Text("one\ntwo") }})
	}, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.Key(0, ui.KeyTab)
	if !h.Focused("Read more") {
		t.Fatal("disclosure did not receive focus")
	}
	h.KeyPress(0, ui.KeySpace)
	expanded.Set(true)
	h.Frame()
	h.KeyRelease(0, ui.KeySpace)
	if !expanded.Peek() {
		t.Fatal("release undid host expansion")
	}
}
