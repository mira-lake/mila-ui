package breadcrumb_test

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBreadcrumbMenuTargetsInVeryNarrowHost(t *testing.T) {
	const destination = "https://example.com/a%2Fb?q=c%20d"
	longLabel := strings.Repeat("Long location name ", 20)
	items := []breadcrumb.Item{
		{ID: "home", Label: "Home", Icon: icons.House()},
		{ID: "branch", Label: longLabel, Icon: icons.BookOpen(), Children: []breadcrumb.Item{
			{ID: "destination", Label: "Destination", URL: destination},
		}},
		{ID: "plain", Label: "Plain"},
		{ID: "current", Label: "Current", Icon: icons.BookOpen()},
	}
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, width := range []float32{12, 28, 42} {
			for _, folded := range []bool{false, true} {
				t.Run(fmt.Sprintf("%v/%g/folded=%t", direction, width, folded), func(t *testing.T) {
					options := breadcrumb.Options{}
					label := longLabel
					if folded {
						options.MaxItems = 3
						label = "更多层级"
					}
					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(width), s.MarginX(20)).Children(func() {
							breadcrumb.Breadcrumb(items, options)
						})
					}, testkit.WithSize(640, 480))
					h.SetDirection(direction)
					nav := h.MustAccessByRole(ui.RoleNavigation, "")
					trigger := h.MustAccessByRole(ui.RoleMenuButton, label)
					const tolerance = .01
					b := trigger.Bounds
					if b.H != 28 || b.W <= 0 || b.X < nav.Bounds.X-tolerance ||
						b.X+b.W > nav.Bounds.X+width+tolerance || (folded && b.W != min(width, 28)) {
						t.Fatalf("menu target %+v extends beyond navigation %v or lost its target size", b, nav.Bounds)
					}
					if err := h.Click(label); err != nil {
						t.Fatal(err)
					}
					if folded {
						if err := h.Click(longLabel); err != nil {
							t.Fatal(err)
						}
					}
					if err := h.Click("Destination"); err != nil {
						t.Fatal(err)
					}
					if got := h.OpenedURLs(); len(got) != 1 || got[0] != destination {
						t.Fatalf("narrow path dispatched %v", got)
					}
				})
			}
		}
	}
}

func TestBreadcrumbFocusRingClearsSeparator(t *testing.T) {
	items := []breadcrumb.Item{
		{ID: "home", Label: "Home", URL: "https://example.com/home"},
		{ID: "docs", Label: "Docs", URL: "https://example.com/docs"},
		{ID: "current", Label: "Current"},
	}
	for _, tc := range []struct {
		name    string
		sep     string
		minSpan float32 // minimum total gap between prev item right edge and next item left edge
	}{
		{"dot-separator", "·", 18},    // 8 DIP left + ~4 DIP dot + 8 DIP right >= 18 DIP (ring outset is 4 DIP each side)
		{"chevron-separator", "", 28}, // 8 DIP left + 14 DIP chevron + 8 DIP right >= 28 DIP
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(20)).Children(func() {
					breadcrumb.Breadcrumb(items, breadcrumb.Options{Separator: tc.sep})
				})
			}, testkit.WithSize(640, 160), testkit.WithMode(theme.AppearanceDark))
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyTab)
			home := h.MustAccessByRole(ui.RoleLink, "Home")
			docs := h.MustAccessByRole(ui.RoleLink, "Docs")
			if !docs.Focused {
				t.Fatalf("expected Docs focused after two Tabs, got %+v", docs)
			}
			span := docs.Bounds.X - (home.Bounds.X + home.Bounds.W)
			if span < tc.minSpan {
				t.Fatalf("%s separator span between Home and Docs = %.1f DIP < %.1f DIP (focus ring crowds separator)", tc.name, span, tc.minSpan)
			}
		})
	}
}
