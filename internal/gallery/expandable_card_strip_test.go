package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSummaryStripGalleryInspectionAndUpdate(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ExpandableCard-08")
	tt := newGalleryTester(t, s.View, 1280, 1000)
	d := &s.ExpandableCards.Forms[7]
	o := stripCardUsage(d, "zh-Hans")
	segment := fmt.Sprintf("%s, %.1f GB", o.Segments[0].Label, o.Segments[0].Value)
	title := cardCopy("zh-Hans", "Heading7")
	mustClick(t, tt, segment)
	if !d.Open.Peek() {
		t.Fatal("summary inspection changed disclosure")
	}
	tt.Key(0, ui.KeyEscape)
	span, ok := tt.AccessByRole(ui.RoleToggleButton, segment)
	if !d.Open.Peek() || !ok || span.Checked || !span.Focused {
		t.Fatal("first Escape did not clear the pinned summary and preserve its focus")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	header, ok := tt.AccessByRole(ui.RoleDisclosure, title)
	if d.Open.Peek() || !ok || header.Expanded || !header.Focused {
		t.Fatal("second Escape did not fold details and focus the disclosure")
	}
	mustClick(t, tt, segment)
	if d.Open.Peek() {
		t.Fatal("folded summary stopped receiving independent input")
	}
	mustClick(t, tt, cardCopy("zh-Hans", "StripMore"))
	s.ExpandableCards.Previews[7].init(7)
	updated := stripCardUsage(d, "zh-Hans")
	if !d.More.Peek() || d.Open.Peek() || updated.Used != 16.4 || len(updated.Segments) < 2 || updated.Segments[1].Label != cardCopy("zh-Hans", "StripMedia") || updated.Segments[1].Value != 10.1 || s.ExpandableCards.Previews[7].More.Peek() {
		t.Fatalf("usage update lost disclosure, mismatched media segment, or crossed preview identity: %+v", updated)
	}
	s.RestoreBrowserLocation("#components/ExpandableCard-02")
	tt.Frame()
	s.RestoreBrowserLocation("#components/ExpandableCard-08")
	tt.Frame()
	if d.Open.Peek() || !d.More.Peek() {
		t.Fatal("returning to the same form reset its locally retained disclosure or data")
	}
	header, ok = tt.AccessByRole(ui.RoleDisclosure, title)
	if !ok || header.Expanded {
		t.Fatal("remounted disclosure did not expose the retained folded state")
	}
}

func TestSummaryStripCopiedUsage(t *testing.T) {
	s := New()
	defer s.Close()
	want := compiledExample("ExpandableCard-08")
	for _, lang := range []string{"zh-Hans", "en"} {
		s.locale = lang
		detail := s.expandableCardSections(7)
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("ExpandableCard-08 (%s): expected static compiled example, dynamic=%v", lang, detail.BuildCode != nil)
		}
	}
	for _, needle := range []string{"OverviewStyle: card.OverviewStrip", "meter.UsageMeter(used, 20.0, options)"} {
		if !strings.Contains(want, needle) {
			t.Fatalf("ExpandableCard-08 missing %q:\n%s", needle, want)
		}
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "strip.go", "package example\nfunc view() {\n"+want+"\n}\n", 0); err != nil {
		t.Fatalf("ExpandableCard-08 snippet failed syntax check: %v", err)
	}
}

func TestSummaryStripLegendSingleRowWithoutTruncation(t *testing.T) {
	if got := usageCopy("en", "Photos"); got != "Images and media" {
		t.Fatalf("shared usagePhotos locale altered: got %q, want %q", got, "Images and media")
	}
	for _, tc := range []struct {
		locale string
		labels []string
	}{
		{"en", []string{"Documents", "Media", "Backups", "Free"}},
		{"zh-Hans", []string{"文档", "图片与媒体", "备份", "剩余额度"}},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.locale = tc.locale
			s.RestoreBrowserLocation("#components/ExpandableCard-08")
			var fontFamily string
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				fontFamily = ui.Untrack(c.Theme).Font
				s.View()
			}, 1280, 1000)
			tt.SetLocale(tc.locale)
			tt.Frame()

			font := style.Of(style.Font(fontFamily), style.FontSize(theme.TokensFor(nil).Typography.Caption), style.FontWeight(style.Regular))
			var rowY float32
			for i, label := range tc.labels {
				bounds, ok := tt.Find(label)
				if !ok {
					t.Fatalf("missing legend label %q", label)
				}

				wantW := ui.ShapeText(label, font, 0).Width
				if bounds.W+0.5 < wantW {
					t.Fatalf("legend label %q truncated: renderedW=%.2f < measuredW=%.2f (bounds=%+v)", label, bounds.W, wantW, bounds)
				}
				if i == 0 {
					rowY = bounds.Y
				} else if diff := bounds.Y - rowY; diff < -1 || diff > 1 {
					t.Fatalf("legend label %q wrapped onto another row: bounds=%+v (rowY=%v)", label, bounds, rowY)
				}
			}
		})
	}
}
