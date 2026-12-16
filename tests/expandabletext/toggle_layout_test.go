package expandabletext_test

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	varFontOnce sync.Once
	varFontErr  error
)

func ensureVariableFont(t *testing.T) string {
	t.Helper()
	const family = "ExpandableTextVariableWeightTest"
	varFontOnce.Do(func() {
		data, err := os.ReadFile(filepath.Join("..", "..", "internal", "galleryfont", "assets", "geist.ttf"))
		if err == nil {
			err = ui.RegisterFont(data, family)
		}
		varFontErr = err
	})
	if varFontErr != nil {
		t.Fatalf("register variable font: %v", varFontErr)
	}
	return family
}

func toggleRefStyle() s.Attr {
	return s.Dynamic(func() s.Attr {
		ts := theme.TokensOf().Get().Typography.Style(theme.TextLabel)
		ts.LineHeight = theme.LineHeightCompact
		return s.Of(ts.Attr(), s.LetterSpacing(0), s.SingleLine(true))
	})
}

func assertToggleSingleLine(t *testing.T, h *testkit.Harness, phase, btnLabel, innerLabel, refLabel string, minBtnW float32) (btn, inner ui.Rect) {
	t.Helper()
	btn, inner, ref := h.MustAccessByRole(ui.RoleButton, btnLabel).Bounds, h.MustFind(innerLabel), h.MustFind(refLabel)
	if inner.X <= btn.X || inner.X+inner.W >= btn.X+btn.W || inner.Y < btn.Y || inner.Y+inner.H > btn.Y+btn.H ||
		btn.H > 30 || inner.H > ref.H+0.5 || inner.H >= ref.H*1.5 || inner.W+0.5 < ref.W ||
		(minBtnW > 0 && btn.W+0.5 < minBtnW) || math.Abs(float64((inner.Y+inner.H*0.5)-(btn.Y+btn.H*0.5))) > 1.5 {
		t.Fatalf("%s: %q invalid toggle geometry: inner=%+v ref=%+v btn=%+v minBtnW=%.1f", phase, innerLabel, inner, ref, btn, minBtnW)
	}
	return btn, inner
}

func TestDisclosureToggleSingleLineAlignedAcrossLocalesAndFonts(t *testing.T) {
	body := strings.Repeat("Readable paragraph with enough sentences to overflow the preview lines cleanly. ", 10)
	varFamily := ensureVariableFont(t)
	for _, fc := range []struct{ name, font string }{{"system", ""}, {"variable", varFamily}} {
		for _, tc := range []struct{ name, locale, more, less string }{
			{"english", "en", "Read more", "Show less"},
			{"chinese", "zh-Hans", "展开更多", "收起"},
		} {
			t.Run(fc.name+"/"+tc.name, func(t *testing.T) {
				open := ui.NewSignal(false)
				opts := []testkit.Option{testkit.WithSize(600, 500), testkit.WithReduceMotion(true)}
				if fc.font != "" {
					opts = append(opts, testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight, Typography: theme.TypographyOptions{UIFont: fc.font}}))
				}
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(520), s.Padding(16), s.Align(s.Start)).Children(func() {
						expandabletext.Text(open, body, expandabletext.Options{Lines: 2})
						ui.Text(tc.more).Label("ref-more").Style(toggleRefStyle()).AccessHidden(true)
						ui.Text(tc.less).Label("ref-less").Style(toggleRefStyle()).AccessHidden(true)
					})
				}, opts...)
				h.SetLocale(tc.locale)
				h.Frame()

				minBtnW := max(h.MustFind("ref-more").W, h.MustFind("ref-less").W) + 25
				collapsed, _ := assertToggleSingleLine(t, h, "collapsed", tc.more, tc.less, "ref-less", minBtnW)
				h.MustClickRole(ui.RoleButton, tc.more)
				h.Frame()
				expanded, _ := assertToggleSingleLine(t, h, "expanded", tc.less, tc.more, "ref-more", minBtnW)
				h.MustClickRole(ui.RoleButton, tc.less)
				h.Frame()
				back, _ := assertToggleSingleLine(t, h, "recollapsed", tc.more, tc.less, "ref-less", minBtnW)
				if math.Abs(float64(collapsed.W-expanded.W)) > 0.5 || math.Abs(float64(collapsed.H-expanded.H)) > 0.5 || math.Abs(float64(back.W-collapsed.W)) > 0.5 {
					t.Fatalf("toggle size shifted across states: %+v -> %+v -> %+v", collapsed, expanded, back)
				}
			})
		}
	}
}

func TestDisclosureToggleRemeasuresDynamicLabelsAndClampsNarrowWidth(t *testing.T) {
	const body = "First line\nNext line\nLast line"
	open, colW := ui.NewSignal(false), ui.NewSignal[float32](420)
	more, less := ui.NewSignal("Read more"), ui.NewSignal("Show less")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Dynamic(func() s.Attr { return s.Width(colW.Get()) })).Children(func() {
			expandabletext.Text(open, body, expandabletext.Options{Lines: 2, MoreLabel: more.Get, LessLabel: less.Get})
		})
	}, testkit.WithSize(500, 420), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	shortBtn := h.MustAccessByRole(ui.RoleButton, "Read more").Bounds
	more.Set("Inspect full deployment notes")
	h.Frame()
	if longBtn := h.MustAccessByRole(ui.RoleButton, "Inspect full deployment notes").Bounds; longBtn.W <= shortBtn.W+40 || longBtn.H > 30 {
		t.Fatalf("dynamic label failed remeasure or wrapped: short=%+v long=%+v", shortBtn, longBtn)
	}
	colW.Set(120) // Content width 88 DIP; toggle must clamp without overflowing.
	less.Set("Hide full deployment notes")
	h.Frame()
	labels := [2]string{more.Peek(), less.Peek()}
	for i, label := range labels {
		btn := h.MustAccessByRole(ui.RoleButton, label).Bounds
		// The opposite label names only the text node, never the button.
		inner := h.MustFind(labels[1-i])
		if btn.W > 96 || btn.H > 30 || inner.W <= 0 || inner.Y < btn.Y || inner.Y+inner.H > btn.Y+btn.H ||
			inner.X+inner.W > btn.X+btn.W-12 {
			t.Fatalf("narrow %q: text %+v outside label space in %+v", label, inner, btn)
		}
		h.MustClickRole(ui.RoleButton, label)
		h.Frame()
		if open.Peek() != (i == 0) {
			t.Fatalf("narrow toggle %q: open=%v", label, open.Peek())
		}
	}
}

func TestDisclosureToggleIsolatesParentReadingStylesAndSupportsRTL(t *testing.T) {
	body := strings.Repeat("Long message content inside a styled reading surface. ", 10)
	variable := ensureVariableFont(t)
	for _, tc := range []struct {
		name, font string
		rtl        bool
	}{{"default", "", false}, {"inherited-styles", variable, false}, {"rtl", variable, true}} {
		t.Run(tc.name, func(t *testing.T) {
			const more, less = "View WWW", "Hide WWW"
			open := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(420), s.Padding(16), s.Align(s.Start)).Children(func() {
					host := ui.Column().Style(s.Width(s.Fill))
					if tc.rtl {
						host.Direction(ui.RightToLeft)
					} else {
						host.Style(s.Font("monospace"), s.LineHeight(2.0), s.LetterSpacing(2.5))
					}
					host.Children(func() {
						expandabletext.Text(open, body, expandabletext.Options{Lines: 2, MoreLabel: prop.Str(more), LessLabel: prop.Str(less)})
					})
					ui.Text(more).Label("ref-more").Style(toggleRefStyle()).AccessHidden(true)
					ui.Text(less).Label("ref-less").Style(toggleRefStyle()).AccessHidden(true)
				})
			}, testkit.WithSize(500, 420), testkit.WithReduceMotion(true),
				testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight, Typography: theme.TypographyOptions{UIFont: tc.font}}))
			h.SetLocale("en")
			h.Frame()
			if btn, inner := assertToggleSingleLine(t, h, "collapsed", more, less, "ref-less", 0); tc.rtl && inner.X <= btn.X+12 {
				t.Fatalf("RTL collapsed toggle missing leading chevron room: inner=%+v btn=%+v", inner, btn)
			}
			open.Set(true)
			h.Frame()
			if btn, inner := assertToggleSingleLine(t, h, "expanded", less, more, "ref-more", 0); tc.rtl && inner.X <= btn.X+12 {
				t.Fatalf("RTL expanded toggle missing leading chevron room: inner=%+v btn=%+v", inner, btn)
			}
		})
	}
}
