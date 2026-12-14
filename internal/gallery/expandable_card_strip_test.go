package gallery

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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
	if !d.More.Peek() || d.Open.Peek() || stripCardUsage(d, "zh-Hans").Used != 16.4 || s.ExpandableCards.Previews[7].More.Peek() {
		t.Fatal("usage update lost disclosure or crossed the preview's identity")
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
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	replacements := map[string]string{}
	for i, locale := range []string{"zh-Hans", "en"} {
		source := fmt.Sprintf(`package card_test
import (
 "testing"
 "time"
 "github.com/egoist/mygo/style"
 "github.com/egoist/mygo/ui"
 "github.com/mira-lake/mila-ui/ui/card"
 "github.com/mira-lake/mila-ui/ui/icons"
 "github.com/mira-lake/mila-ui/ui/meter"
 "github.com/mira-lake/mila-ui/ui/prop"
 "github.com/mira-lake/mila-ui/ui/theme"
)
func TestStripCopiedConsumer%d(t *testing.T) {
 model := struct { Open, More *ui.Signal[bool] }{ui.NewSignal(true),ui.NewSignal(false)}
 ui.TakeTurn(t)
 tt := ui.NewTester(func() { %s }, 390, 500)
 defer tt.Close()
 if err := tt.Click(%q); err != nil { t.Fatal(err) }
 tt.Advance(time.Second)
 if model.Open.Peek() { t.Fatal("copied header did not fold details") }
 if err := tt.Click(%q); err != nil { t.Fatal(err) }
 if model.Open.Peek() { t.Fatal("copied summary also toggled disclosure") }
 model.More.Set(true)
 tt.Frame()
 if err := tt.Click(%q); err != nil { t.Fatal(err) }
 if model.Open.Peek() { t.Fatal("updated summary also toggled disclosure") }
}
`, i, stripCardSource(locale), cardCopy(locale, "Heading7"), usageCopy(locale, "Documents")+", 4.2 GB", cardCopy(locale, "StripMedia")+", 10.1 GB")
		name := fmt.Sprintf("strip_copy_%d_test.go", i)
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		replacements[filepath.Join(root, "tests/card", name)] = path
	}
	data, err := json.Marshal(map[string]any{"Replace": replacements})
	if err != nil {
		t.Fatal(err)
	}
	overlay := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(overlay, data, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-overlay="+overlay, "-count=1", "./tests/card", "-run", "^TestStripCopiedConsumer")
	cmd.Dir = root
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("copied summary-strip consumers: %v\n%s", err, output)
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
