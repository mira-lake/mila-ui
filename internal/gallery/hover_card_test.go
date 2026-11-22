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

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHoverCardCatalogIdentitiesAndRoutes(t *testing.T) {
	codes := []string{"HoverCard-01", "HoverCard-02", "HoverCard-03"}
	names := []string{
		"Inline Reference Hover Card",
		"Scoped List Hover Card",
		"Placement and Scroll Hover Card",
	}
	for i, code := range codes {
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.ID != hoverCardIDs[i] || entry.Index != hoverCardBasePage+i || entry.EnglishName != names[i] || entry.NavigationModule != "悬浮卡片" {
			t.Fatalf("unexpected catalog registration for %s: ok=%v entry=%+v", code, ok, entry)
		}
		s := New()
		for _, route := range []string{"#components/" + code, "#components/" + hoverCardIDs[i]} {
			s.RestoreBrowserLocation(route)
			if s.Page != hoverCardBasePage+i || s.Mode != "" {
				t.Fatalf("route %s resolved to page=%d mode=%q", route, s.Page, s.Mode)
			}
		}
		s.Close()
	}

	s := New()
	defer s.Close()
	s.RestoreBrowserLocation("#components/module/hover-card")
	if s.Mode != "module" {
		t.Fatalf("expected module mode for #components/module/hover-card, got %q", s.Mode)
	}
}

func TestHoverCardGalleryFormsBilingualAndIdleLifecycle(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		for index := range 3 {
			s := New()
			s.locale = locale
			s.Page = hoverCardBasePage + index
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))

			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(s.Appearance.Theme)
				ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
					s.componentBody(c, 820, 24, false)
				})
			}, 880, 640)
			tt.SetLocale(locale)
			tt.Advance(time.Second)

			if tt.FramePending() {
				t.Fatalf("locale=%s index=%d requested idle frames at rest", locale, index)
			}

			if index == 0 {
				btn, ok := tt.AccessByRole(ui.RoleButton, "internal/http/router.go")
				if !ok {
					t.Fatalf("locale=%s missing inline file chip", locale)
				}
				cx, cy := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
				tt.Move(cx, cy)
				tt.Advance(hovercard.DefaultOpenDelay + 15*time.Millisecond)
				if !s.HoverCards.Forms[0].Scope.IsOpen() {
					t.Fatalf("locale=%s inline hover card did not open", locale)
				}
				tt.ClickAt(cx, cy)
				if s.HoverCards.Forms[0].LastOpened != "internal/http/router.go" || s.HoverCards.Forms[0].Activations != 1 {
					t.Fatalf("locale=%s primary click did not record activation: %+v", locale, s.HoverCards.Forms[0])
				}
			}

			if index == 1 {
				b0, ok0 := tt.AccessByRole(ui.RoleButton, hoverCardCopy(locale, "Row0Title"))
				b1, ok1 := tt.AccessByRole(ui.RoleButton, hoverCardCopy(locale, "Row1Title"))
				if !ok0 || !ok1 {
					t.Fatalf("locale=%s missing list rows: ok0=%v ok1=%v", locale, ok0, ok1)
				}
				tt.Move(b0.Bounds.X+24, b0.Bounds.Y+b0.Bounds.H/2)
				tt.Advance(hovercard.DefaultOpenDelay + 15*time.Millisecond)
				if s.HoverCards.Forms[1].Scope.ActiveID() != "overlay-timing-audit" {
					t.Fatalf("locale=%s expected row 0 active, got %q", locale, s.HoverCards.Forms[1].Scope.ActiveID())
				}
				tt.Move(b1.Bounds.X+24, b1.Bounds.Y+b1.Bounds.H/2)
				tt.Advance(hovercard.DefaultWarmDelay + 15*time.Millisecond)
				if s.HoverCards.Forms[1].Scope.ActiveID() != "wasm-bundle-trim" {
					t.Fatalf("locale=%s expected warm handoff to wasm-bundle-trim, got %q", locale, s.HoverCards.Forms[1].Scope.ActiveID())
				}
			}

			if index == 2 {
				code0 := hoverCardSource(2, locale, hoverCardCodeKey{Placement: "bottom"})
				code1 := hoverCardSource(2, locale, hoverCardCodeKey{Placement: "top", Reduced: true})
				if !strings.Contains(code0, "hovercard.BottomStart") || !strings.Contains(code1, "hovercard.Top") || !strings.Contains(code1, "ReduceMotion: true") {
					t.Fatalf("locale=%s placement snippet did not track settings:\n%s\n---\n%s", locale, code0, code1)
				}
			}

			s.Close()
		}
	}
}

func TestHoverCardCopiedSnippetsCompileAndRun(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	replacements := map[string]string{}
	for _, locale := range []string{"en", "zh-Hans"} {
		for index := range 3 {
			num := len(replacements)
			snippet := hoverCardSource(index, locale, hoverCardCodeKey{Locale: locale, Placement: "top", Reduced: true})
			var imports string
			if index != 1 {
				imports = "\t\"github.com/mira-lake/mila-ui/ui/icons\"\n"
			}
			src := fmt.Sprintf(`package hovercard_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
%s	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCopiedHoverCardSnippet%d(t *testing.T) {
	type demoItem struct {
		ID, Title, Subtitle, Summary, Updated string
		Icon                                  *ui.SVG
	}
	var scope hovercard.Scope
	var app *theme.Appearance
	selected := ""
	openFile := func(string) {}
	items := []demoItem{{ID: "a", Title: "router.go", Subtitle: "internal/http/router.go", Summary: "Read-only preview", Updated: "2m ago"}}
	logLines := []string{"ok 1", "ok 2"}
	_ = scope
	_ = selected
	_ = openFile
	_ = items
	_ = logLines

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
%s
	}, 640, 420)
	tt.Frame()
}
`, imports, num, snippet)
			file := filepath.Join(dir, fmt.Sprintf("copied_hovercard_%d_test.go", num))
			if err := os.WriteFile(file, []byte(src), 0600); err != nil {
				t.Fatal(err)
			}
			replacements[filepath.Join(root, "tests", "hovercard", filepath.Base(file))] = file
		}
	}
	overlay, err := json.Marshal(map[string]any{"Replace": replacements})
	if err != nil {
		t.Fatal(err)
	}
	overlayPath := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(overlayPath, overlay, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-overlay="+overlayPath, "./tests/hovercard", "-run", "^TestCopiedHoverCardSnippet", "-count=1")
	cmd.Dir = root
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("copied hovercard snippets failed: %v\n%s", err, output)
	}
}

func TestHoverCardBrowserDetailRemountAndIdle(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.locale = "en"
	s.RestoreBrowserLocation("#components/HoverCard-03")
	s.HoverCards.Forms[2].ensureSeeded()
	s.HoverCards.Forms[2].Placement = "end"
	s.HoverCards.Forms[2].Reduced = true
	builds := 0
	tt := ui.NewTesterWith(func(c *ui.Context) {
		builds++
		s.View(c)
	}, 560, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	scope := &s.HoverCards.Forms[2].Scope
	openLog := func() {
		t.Helper()
		log, ok := tt.AccessByRole(ui.RoleButton, hoverCardCopy("en", "LogTrigger"))
		if !ok {
			t.Fatal("missing log trigger in placement detail")
		}
		tt.Move(log.Bounds.X+log.Bounds.W/2, log.Bounds.Y+log.Bounds.H/2)
		tt.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
		tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
		if !ok || scope.ActiveID() != "verification-log" {
			t.Fatalf("placement detail did not open log preview: active=%q bounds=%+v", scope.ActiveID(), tip.Bounds)
		}
		if tip.Bounds.X < 11.5 || tip.Bounds.X+tip.Bounds.W > 548.5 ||
			tip.Bounds.Y < 11.5 || tip.Bounds.Y+tip.Bounds.H > 788.5 {
			t.Fatalf("log preview escaped narrow window margins: %+v", tip.Bounds)
		}
	}
	assertIdle := func() {
		t.Helper()
		before := builds
		tt.Advance(time.Second)
		if builds != before || tt.FramePending() {
			t.Fatalf("placement detail kept scheduling work: builds %d -> %d, pending=%v", before, builds, tt.FramePending())
		}
	}

	openLog()
	assertIdle()
	s.RestoreBrowserLocation("#components")
	tt.Frame()
	if scope.IsOpen() {
		t.Fatal("hidden placement detail retained an open hover card")
	}
	assertIdle()

	s.RestoreBrowserLocation("#components/HoverCard-03")
	tt.Move(1, 1)
	tt.Frame()
	openLog()
	assertIdle()
}

func TestHoverCardHandoffRowLayoutStableAcrossStates(t *testing.T) {
	type rowSnapshot struct {
		row   ui.Rect
		title ui.Rect
		meta  ui.Rect
	}
	capture := func(t *testing.T, tt *ui.Tester, locale string) [4]rowSnapshot {
		t.Helper()
		var out [4]rowSnapshot
		for i := range 4 {
			titleText := hoverCardCopy(locale, fmt.Sprintf("Row%dTitle", i))
			metaText := hoverCardCopy(locale, fmt.Sprintf("Row%dMeta", i))
			btn, ok := tt.AccessByRole(ui.RoleButton, titleText)
			if !ok {
				t.Fatalf("missing handoff row %d button %q", i, titleText)
			}
			tr, ok := tt.Find(titleText)
			if !ok {
				t.Fatalf("missing handoff row %d title %q", i, titleText)
			}
			mr, ok := tt.Find(metaText)
			if !ok {
				t.Fatalf("missing handoff row %d meta %q", i, metaText)
			}
			out[i] = rowSnapshot{row: btn.Bounds, title: tr, meta: mr}
		}
		return out
	}
	assertStable := func(t *testing.T, phase string, want, got [4]rowSnapshot) {
		t.Helper()
		for i := range 4 {
			if got[i].row != want[i].row {
				t.Errorf("%s row %d bounds shifted: got %+v, want %+v", phase, i, got[i].row, want[i].row)
			}
			if got[i].title != want[i].title {
				t.Errorf("%s row %d title bounds shifted: got %+v, want %+v", phase, i, got[i].title, want[i].title)
			}
			if got[i].meta != want[i].meta {
				t.Errorf("%s row %d meta bounds shifted: got %+v, want %+v", phase, i, got[i].meta, want[i].meta)
			}
		}
	}

	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	widths := []int{760, 1440}
	for _, locale := range []string{"zh-Hans", "en"} {
		for _, mode := range modes {
			for _, width := range widths {
				t.Run(fmt.Sprintf("%s/%s/%d", locale, mode, width), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly = true
					s.locale = locale
					s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
					s.RestoreBrowserLocation("#components/HoverCard-02")

					tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, width, 820)
					tt.SetLocale(locale)
					tt.Advance(time.Second)

					scope := &s.HoverCards.Forms[1].Scope
					base := capture(t, tt, locale)

					// Open row 0 preview.
					tt.Move(base[0].row.X+24, base[0].row.Y+base[0].row.H/2)
					tt.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
					if scope.ActiveID() != "overlay-timing-audit" {
						t.Fatalf("expected row 0 active, got %q", scope.ActiveID())
					}
					assertStable(t, "open-row0", base, capture(t, tt, locale))

					// Both 760 and 1440 DIP keep the preview beside the list so adjacent row
					// titles remain uncovered and directly hoverable/clickable.
					tt.Move(base[1].title.X+24, base[1].row.Y+base[1].row.H/2)
					tt.Advance(hovercard.DefaultWarmDelay + 20*time.Millisecond)
					if scope.ActiveID() != "wasm-bundle-trim" {
						t.Fatalf("expected warm handoff via row 1 title, got %q", scope.ActiveID())
					}
					assertStable(t, "handoff-row1", base, capture(t, tt, locale))

					tt.Move(base[2].title.X+24, base[2].row.Y+base[2].row.H/2)
					tt.Advance(hovercard.DefaultWarmDelay + 20*time.Millisecond)
					if scope.ActiveID() != "internal/http/router.go" {
						t.Fatalf("expected warm handoff via row 2 title, got %q", scope.ActiveID())
					}
					assertStable(t, "handoff-row2", base, capture(t, tt, locale))

					tt.ClickAt(base[2].title.X+24, base[2].row.Y+base[2].row.H/2)
					if s.HoverCards.Forms[1].Selected != "internal/http/router.go" {
						t.Fatalf("row 2 title click did not update selection: %q", s.HoverCards.Forms[1].Selected)
					}

					// OLED Tab focus must render on the single row border without an outer focus ring.
					if mode == theme.AppearanceBlack {
						tt.Move(8, 8)
						tt.Key(0, ui.KeyTab)
						tt.Frame()
						img := tt.Image()
						r3 := base[3].row
						outsideTop := img.At(int(r3.X+r3.W/2), int(r3.Y)-2)
						r0, g0, b0, _ := outsideTop.RGBA()
						if r0 > 0x1000 || g0 > 0x1000 || b0 > 0x1000 {
							t.Fatalf("OLED focused row drew outer focus ring above border: rgba=(%x,%x,%x)", r0, g0, b0)
						}
						tt.Key(0, ui.KeyEscape)
					}

					// Leave list and close preview back to idle.
					tt.Move(8, 8)
					tt.Advance(hovercard.DefaultCloseDelay + 250*time.Millisecond)
					if scope.IsOpen() {
						t.Fatalf("preview remained open after leaving list: active=%q", scope.ActiveID())
					}
					assertStable(t, "closed-idle", base, capture(t, tt, locale))
				})
			}
		}
	}
}
