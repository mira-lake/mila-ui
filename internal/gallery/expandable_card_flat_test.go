package gallery

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFlatSectionsGalleryLayoutsAndEvidence(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		for _, width := range []int{240, 390, 1280} {
			for _, dark := range []bool{false, true} {
				for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
					d := expandableCardDemo{}
					d.init(6)
					d.Long.Set(true)
					d.EmptyOpen.Set(true)
					tt := newGalleryTester(t, func() {
						c := ui.Current()
						c.SetTheme(theme.Theme(dark))
						ui.Column().Style(style.Width(style.Fill), style.Padding(16)).Direction(direction).Children(func() { renderExpandableCard(6, &d) })
					}, float32(width), 600)
					tt.SetLocale(locale)
					tt.Frame()
					tt.Advance(time.Second)
					title := flatCardTitle(locale, true)
					for _, name := range []string{title, flatCardCopy(locale, "Refresh"), flatCardCopy(locale, "Activity"), flatCardCopy(locale, "Saved")} {
						b, ok := tt.Find(name)
						if !ok || b.W <= 0 || b.X < 16 || b.X+b.W > float32(width)-16 {
							t.Fatalf("%s escaped host %s/%d/%t/%v: %+v", name, locale, width, dark, direction, b)
						}
					}
					trigger, _ := tt.Find(title)
					action, _ := tt.Find(flatCardCopy(locale, "Refresh"))
					count, _ := tt.Find("3")
					// Preserve readable title space before the count. Testing the
					// trigger's outer bounds alone misses a zero-width text column.
					if direction == ui.LeftToRight && count.X-trigger.X < 48 ||
						direction == ui.RightToLeft && trigger.X+trigger.W-count.X-count.W < 48 {
						t.Fatalf("title lost its reading space before the count: trigger=%+v count=%+v", trigger, count)
					}
					if action.X < trigger.X || action.X+action.W > trigger.X+trigger.W || action.Y < trigger.Y || action.Y+action.H > trigger.Y+trigger.H || count.X < action.X+action.W && count.X+count.W > action.X {
						t.Fatalf("invalid action bounds: trigger=%v count=%v action=%v", trigger, count, action)
					}
					mustClick(t, tt, flatCardCopy(locale, "Refresh"))
					if d.Version.Peek() != 2 || !d.Open.Peek() || !d.More.Peek() || !d.EmptyOpen.Peek() {
						t.Fatal("refresh crossed independent section state")
					}
					mustClick(t, tt, title)
					tt.MoveTo(ui.Point{X: 0, Y: 0})
					tt.Advance(time.Second)
					if d.Open.Peek() || !d.More.Peek() || !tt.HasText(flatCardCopy(locale, "Empty")) {
						t.Fatal("folding documents changed another section")
					}
					mustClick(t, tt, title)
					tt.MoveTo(ui.Point{X: 0, Y: 0})
					tt.Advance(time.Second)
					if direction == ui.LeftToRight {
						saveExpandableCardEvidence(t, tt, fmt.Sprintf("flat-stack-%s-%d-dark%t", locale, width, dark))
						tt.MoveTo(ui.Point{X: trigger.X + 18, Y: trigger.Y + trigger.H/2})
						tt.Advance(time.Second)
						saveExpandableCardEvidence(t, tt, fmt.Sprintf("flat-hover-%s-%d-dark%t", locale, width, dark))
						tt.MoveTo(ui.Point{X: 0, Y: 0})
						tt.Advance(time.Second)
					}
					if galleryPending(tt) {
						t.Fatal("flat stack did not settle")
					}
				}
			}
		}
	}
}

func TestFlatSectionsCopiedUsage(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	replacements := map[string]string{}
	for _, locale := range []string{"en", "zh-Hans"} {
		for _, long := range []bool{false, true} {
			for index := 5; index <= 6; index++ {
				d := expandableCardDemo{}
				d.init(index)
				d.Long.Set(long)
				number := len(replacements)
				source := fmt.Sprintf(`package card_test
import (
 "testing"
 "time"
 "github.com/egoist/mygo/style"
 "github.com/egoist/mygo/ui"
 "github.com/mira-lake/mila-ui/ui/button"
 "github.com/mira-lake/mila-ui/ui/card"
 "github.com/mira-lake/mila-ui/ui/icons"
 "github.com/mira-lake/mila-ui/ui/prop"
 "github.com/mira-lake/mila-ui/ui/theme"
)
func TestFlatCopiedUsage%d(t *testing.T) {
 model := struct { Open, More, EmptyOpen *ui.Signal[bool]; Version *ui.Signal[int] }{ui.NewSignal(true),ui.NewSignal(true),ui.NewSignal(false),ui.NewSignal(1)}
 ui.TakeTurn(t)
 tt := ui.NewTester(func() {
 %s
 }, 390, 600)
 defer tt.Close()
 tt.SetLocale(%q)
 if err := tt.Click(%q); err != nil { t.Fatal(err) }
 if model.Version.Peek() != 2 || !model.Open.Peek() { t.Fatal("copied action changed expansion or missed its callback") }
 if err := tt.Click(%q); err != nil { t.Fatal(err) }
 tt.Advance(time.Second)
 if model.Open.Peek() { t.Fatal("copied disclosure did not fold") }
}
`, number, expandableCardSource(index, &d, locale), locale, flatCardCopy(locale, "Refresh"), flatCardTitle(locale, long))
				name := fmt.Sprintf("flat_copy_%02d_test.go", number)
				path := filepath.Join(dir, name)
				if err := os.WriteFile(path, []byte(source), 0600); err != nil {
					t.Fatal(err)
				}
				replacements[filepath.Join(root, "tests/card", name)] = path
			}
		}
	}
	data, err := json.Marshal(map[string]any{"Replace": replacements})
	if err != nil {
		t.Fatal(err)
	}
	overlay := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(overlay, data, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-overlay="+overlay, "-count=1", "./tests/card", "-run", "^TestFlatCopiedUsage")
	cmd.Dir = root
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("copied flat-section consumers: %v\n%s", err, output)
	}
}

func TestFlatSectionsGallerySourceAndMountIsolation(t *testing.T) {
	for index := 5; index <= 6; index++ {
		e, ok := LookupCatalogCode(fmt.Sprintf("ExpandableCard-%02d", index+1))
		if !ok || e.Index != 520+index-5 {
			t.Fatalf("flat form changed reserved numeric identity: %+v", e)
		}
		d := expandableCardDemo{}
		d.init(index)
		before := expandableCardSource(index, &d, "en")
		d.Long.Set(true)
		after := expandableCardSource(index, &d, "en")
		if before == after || !strings.Contains(after, "Flat: true") || !strings.Contains(after, flatCardTitle("en", true)) {
			t.Fatal("source does not match long-title flat configuration")
		}
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ExpandableCard-07")
	tt := newGalleryTester(t, s.View, 1280, 1000)
	mustClick(t, tt, flatCardCopy("zh-Hans", "Refresh"))
	s.ExpandableCards.Previews[6].init(6)
	if s.ExpandableCards.Forms[6].Version.Peek() != 2 || s.ExpandableCards.Previews[6].Version.Peek() > 1 || s.ExpandableCards.Forms[5].Open != nil {
		t.Fatal("detail refresh crossed form or preview identity")
	}
}
