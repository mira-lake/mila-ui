package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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

			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(s.Appearance.Theme)
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background)).Children(func() {
					s.componentBody(820, 24, false)
				})
			}, 880, 640)
			tt.SetLocale(locale)
			tt.Advance(time.Second)

			if galleryPending(tt) {
				t.Fatalf("locale=%s index=%d requested idle frames at rest", locale, index)
			}

			if index == 0 {
				btn, ok := tt.AccessByRole(ui.RoleButton, "internal/http/router.go")
				if !ok {
					t.Fatalf("locale=%s missing inline file chip", locale)
				}
				cx, cy := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
				tt.MoveTo(ui.Point{X: cx, Y: cy})
				tt.Advance(hovercard.DefaultOpenDelay + 15*time.Millisecond)
				if !s.HoverCards.Forms[0].Scope.IsOpen() {
					t.Fatalf("locale=%s inline hover card did not open", locale)
				}
				tt.ClickAt(ui.Point{X: cx, Y: cy})
				if s.HoverCards.Forms[0].LastOpened.Peek() != "internal/http/router.go" || s.HoverCards.Forms[0].Activations.Peek() != 1 {
					t.Fatalf("locale=%s primary click did not record activation: %+v", locale, s.HoverCards.Forms[0])
				}
			}

			if index == 1 {
				b0, ok0 := tt.AccessByRole(ui.RoleButton, hoverCardCopy(locale, "Row0Title"))
				b1, ok1 := tt.AccessByRole(ui.RoleButton, hoverCardCopy(locale, "Row1Title"))
				if !ok0 || !ok1 {
					t.Fatalf("locale=%s missing list rows: ok0=%v ok1=%v", locale, ok0, ok1)
				}
				tt.MoveTo(ui.Point{X: b0.Bounds.X + 24, Y: b0.Bounds.Y + b0.Bounds.H/2})
				tt.Advance(hovercard.DefaultOpenDelay + 15*time.Millisecond)
				if s.HoverCards.Forms[1].Scope.ActiveID() != "overlay-timing-audit" {
					t.Fatalf("locale=%s expected row 0 active, got %q", locale, s.HoverCards.Forms[1].Scope.ActiveID())
				}
				tt.MoveTo(ui.Point{X: b1.Bounds.X + 24, Y: b1.Bounds.Y + b1.Bounds.H/2})
				tt.Advance(hovercard.DefaultWarmDelay + 15*time.Millisecond)
				if s.HoverCards.Forms[1].Scope.ActiveID() != "wasm-bundle-trim" {
					t.Fatalf("locale=%s expected warm handoff to wasm-bundle-trim, got %q", locale, s.HoverCards.Forms[1].Scope.ActiveID())
				}
			}

			if detail := s.hoverCardSections(index); detail.BuildCode != nil || detail.resolveCode() != compiledExample(fmt.Sprintf("HoverCard-%02d", index+1)) {
				t.Fatalf("locale=%s HoverCard-%02d expected static compiled example, dynamic=%v", locale, index+1, detail.BuildCode != nil)
			}

			s.Close()
		}
	}
}

func TestHoverCardCopiedSnippetsCompileAndRun(t *testing.T) {
	s := New()
	defer s.Close()
	for index := range 3 {
		code := fmt.Sprintf("HoverCard-%02d", index+1)
		want := compiledExample(code)
		d := &s.HoverCards.Forms[index]
		d.ensureSeeded()
		for _, locale := range []string{"en", "zh-Hans"} {
			s.locale = locale
			d.Placement.Set("top")
			d.Disabled.Set(locale == "en")
			d.Reduced.Set(locale == "en")
			detail := s.hoverCardSections(index)
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("%s (%s): expected static compiled example, dynamic=%v", code, locale, detail.BuildCode != nil)
			}
		}
		if _, err := parser.ParseFile(token.NewFileSet(), code+".go", "package example\nfunc view() {\n"+want+"\n}\n", 0); err != nil {
			t.Fatalf("%s compiled snippet failed syntax check: %v", code, err)
		}
	}
}

func TestHoverCardBrowserDetailRemountAndIdle(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.locale = "en"
	s.RestoreBrowserLocation("#components/HoverCard-03")
	s.HoverCards.Forms[2].ensureSeeded()
	s.HoverCards.Forms[2].Placement.Set("end")
	s.HoverCards.Forms[2].Reduced.Set(true)

	tt := newGalleryTester(t, s.View, 560, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	scope := &s.HoverCards.Forms[2].Scope
	openLog := func() {
		t.Helper()
		log, ok := tt.AccessByRole(ui.RoleButton, hoverCardCopy("en", "LogTrigger"))
		if !ok {
			t.Fatal("missing log trigger in placement detail")
		}
		tt.MoveTo(ui.Point{X: log.Bounds.X + log.Bounds.W/2, Y: log.Bounds.Y + log.Bounds.H/2})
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
		before := tt.Stats().Frames
		tt.Advance(time.Second)
		if tt.Stats().Frames != before || galleryPending(tt) {
			t.Fatalf("placement detail kept scheduling work: frames %d -> %d, pending=%v", before, tt.Stats().Frames, galleryPending(tt))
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
	tt.MoveTo(ui.Point{X: 1, Y: 1})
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
	// Find searches overlays first. Read the actual row text elements,
	// which share their strings with the open preview.
	type rowLabels struct{ title, meta ui.Element }
	capture := func(t *testing.T, tt *ui.Tester, locale string, labels [4]rowLabels) [4]rowSnapshot {
		t.Helper()
		var out [4]rowSnapshot
		for i := range 4 {
			titleText := hoverCardCopy(locale, fmt.Sprintf("Row%dTitle", i))
			metaText := hoverCardCopy(locale, fmt.Sprintf("Row%dMeta", i))
			btn, ok := tt.AccessByRole(ui.RoleButton, titleText)
			if !ok {
				t.Fatalf("missing handoff row %d button %q", i, titleText)
			}
			if !labels[i].title.Valid() || !labels[i].meta.Valid() {
				t.Fatalf("missing row %d title %q or timestamp %q", i, titleText, metaText)
			}
			tr, mr := labels[i].title.Bounds(), labels[i].meta.Bounds()
			if tr.W <= 0 || mr.W <= 0 {
				t.Fatalf("missing row %d labels: title=%+v meta=%+v", i, tr, mr)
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
					var labels [4]rowLabels
					s.HoverCards.Forms[1].bindRowLabels = func(i int, title, meta ui.Element) { labels[i] = rowLabels{title, meta} }

					tt := newGalleryTester(t, s.View, float32(width), 820)
					tt.SetLocale(locale)
					tt.Advance(time.Second)

					scope := &s.HoverCards.Forms[1].Scope
					base := capture(t, tt, locale, labels)

					// Open row 0 preview.
					tt.MoveTo(ui.Point{X: base[0].row.X + 24, Y: base[0].row.Y + base[0].row.H/2})
					tt.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
					if scope.ActiveID() != "overlay-timing-audit" {
						t.Fatalf("expected row 0 active, got %q", scope.ActiveID())
					}
					assertStable(t, "open-row0", base, capture(t, tt, locale, labels))

					// Both 760 and 1440 DIP keep the preview beside the list so adjacent row
					// titles remain uncovered and directly hoverable/clickable.
					tt.MoveTo(ui.Point{X: base[1].title.X + 24, Y: base[1].row.Y + base[1].row.H/2})
					tt.Advance(hovercard.DefaultWarmDelay + 20*time.Millisecond)
					if scope.ActiveID() != "wasm-bundle-trim" {
						t.Fatalf("expected warm handoff via row 1 title, got %q", scope.ActiveID())
					}
					assertStable(t, "handoff-row1", base, capture(t, tt, locale, labels))

					tt.MoveTo(ui.Point{X: base[2].title.X + 24, Y: base[2].row.Y + base[2].row.H/2})
					tt.Advance(hovercard.DefaultWarmDelay + 20*time.Millisecond)
					if scope.ActiveID() != "internal/http/router.go" {
						t.Fatalf("expected warm handoff via row 2 title, got %q", scope.ActiveID())
					}
					assertStable(t, "handoff-row2", base, capture(t, tt, locale, labels))

					tt.ClickAt(ui.Point{X: base[2].title.X + 24, Y: base[2].row.Y + base[2].row.H/2})
					if s.HoverCards.Forms[1].Selected.Peek() != "internal/http/router.go" {
						t.Fatalf("row 2 title click did not update selection: %q", s.HoverCards.Forms[1].Selected.Peek())
					}

					// OLED Tab focus must render on the single row border without an outer focus ring.
					if mode == theme.AppearanceBlack {
						tt.MoveTo(ui.Point{X: 8, Y: 8})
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
					tt.MoveTo(ui.Point{X: 8, Y: 8})
					tt.Advance(hovercard.DefaultCloseDelay + 250*time.Millisecond)
					if scope.IsOpen() {
						t.Fatalf("preview remained open after leaving list: active=%q", scope.ActiveID())
					}
					assertStable(t, "closed-idle", base, capture(t, tt, locale, labels))
				})
			}
		}
	}
}

func TestHoverCardInvalidatesPendingAndActiveTrigger(t *testing.T) {
	var d hoverCardDemo
	visible := ui.NewSignal(true)
	tt := newGalleryTester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Show(visible, func() { renderHoverCardInline(&d) })
	}, 880, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	hover := func() {
		t.Helper()
		b, ok := tt.AccessByRole(ui.RoleButton, "internal/http/router.go")
		if !ok {
			t.Fatal("missing trigger")
		}
		tt.MoveTo(ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2})
	}
	hover()
	if tt.Timers() == 0 {
		t.Fatal("hover did not schedule a preview")
	}
	d.Disabled.Set(true)
	tt.Frame()
	if tt.Timers() != 0 || d.Scope.IsOpen() {
		t.Fatal("disabled preview kept its pending hover")
	}
	tt.Advance(hovercard.DefaultOpenDelay + time.Second)
	if d.Scope.IsOpen() {
		t.Fatal("a stale hover opened the preview")
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	d.Disabled.Set(false)
	tt.Frame()
	hover()
	tt.Advance(hovercard.DefaultOpenDelay + time.Second)
	if !d.Scope.IsOpen() {
		t.Fatal("re-enabled trigger did not open")
	}
	visible.Set(false)
	tt.Frame()
	if d.Scope.IsOpen() || tt.Timers() != 0 {
		t.Fatal("unmounted preview retained an active scope or timer")
	}
}

func TestHoverCardPlacementTracksAnchorAcrossResize(t *testing.T) {
	var d hoverCardDemo
	tt := newGalleryTester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			renderHoverCardPlacement(&d)
		})
	}, 1000, 920, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	label := hoverCardCopy("en", "ManifestTrigger")
	if err := tt.Focus(label); err != nil {
		t.Fatal(err)
	}
	check := func(top bool) ui.Rect {
		t.Helper()
		tt.Advance(hovercard.DefaultOpenDelay + time.Second)
		trigger, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok || !trigger.Focused {
			t.Fatalf("trigger lost focus: %+v", trigger)
		}
		tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
		if !ok || d.Scope.ActiveID() != "manifest" {
			t.Fatal("manifest preview not open")
		}
		if top && tip.Bounds.Y+tip.Bounds.H > trigger.Bounds.Y || !top && tip.Bounds.Y < trigger.Bounds.Y+trigger.Bounds.H {
			t.Fatalf("top=%v, panel=%+v trigger=%+v", top, tip.Bounds, trigger.Bounds)
		}
		return tip.Bounds
	}
	check(false)
	d.Placement.Set("top")
	before := check(true)
	tt.Resize(984, 920)
	after := check(true)
	if before == after {
		t.Fatal("placement kept the pre-resize anchor")
	}
	tt.Key(0, ui.KeyEscape)
	if d.Scope.IsOpen() || !tt.Focused(label) {
		t.Fatal("Escape should close the preview without moving trigger focus")
	}
	// Crossing the breakpoint changes the rail layout. Open again from the
	// new trigger location and verify the panel above it.
	tt.Resize(560, 920)
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Shift, ui.KeyTab)
	if next := check(true); next == after {
		t.Fatal("narrow placement reused the old anchor")
	}
	tt.Key(0, ui.KeyEscape)
	if d.Scope.IsOpen() || !tt.Focused(label) {
		t.Fatal("Escape should close the preview without moving trigger focus")
	}
}

func TestHoverCardFileDiffStatsAndLogLineCount(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run("handoff-files/"+locale, func(t *testing.T) {
			var d hoverCardDemo
			tt := newGalleryTester(t, func() {
				ui.Current().SetTheme(theme.Theme(true))
				renderHoverCardHandoff(&d)
			}, 1080, 680, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)

			cases := []struct {
				rowTitle  string
				added     string
				deleted   string
				footerKey string
			}{
				{"internal/http/router.go", "+48", "−11", "hoverCardRefFileFooter"},
				{"cmd/gallery/main.go", "+14", "−3", "hoverCardRow3Footer"},
			}
			for _, tc := range cases {
				btn, ok := tt.AccessByRole(ui.RoleButton, tc.rowTitle)
				if !ok {
					t.Fatalf("missing list row %q", tc.rowTitle)
				}
				tt.MoveTo(btn.Bounds.Center())
				tt.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
				tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
				if !ok || d.Scope.ActiveID() != tc.rowTitle {
					t.Fatalf("card for %q did not open: active=%q", tc.rowTitle, d.Scope.ActiveID())
				}
				addRect, okAdd := tt.Find(tc.added)
				delRect, okDel := tt.Find(tc.deleted)
				footRect, okFoot := tt.Find(galleryText(locale, tc.footerKey))
				if !okAdd || !okDel || !okFoot {
					t.Fatalf("%s missing diff stats or time footer: add=%v del=%v foot=%v", tc.rowTitle, okAdd, okDel, okFoot)
				}
				// Diff stats belong in the header above the time footer inside the card.
				if addRect.X < tip.Bounds.X || addRect.Y >= footRect.Y || delRect.Y >= footRect.Y {
					t.Fatalf("%s diff stats should sit above time footer inside card: tip=%+v add=%+v del=%+v foot=%+v", tc.rowTitle, tip.Bounds, addRect, delRect, footRect)
				}
			}
		})

		t.Run("log-line-count/"+locale, func(t *testing.T) {
			var d hoverCardDemo
			tt := newGalleryTester(t, func() {
				ui.Current().SetTheme(theme.Theme(true))
				renderHoverCardPlacement(&d)
			}, 1000, 720, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)

			logBtn, ok := tt.AccessByRole(ui.RoleButton, hoverCardCopy(locale, "LogTrigger"))
			if !ok {
				t.Fatal("missing verification.log trigger")
			}
			tt.MoveTo(logBtn.Bounds.Center())
			tt.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
			tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
			if !ok || d.Scope.ActiveID() != "verification-log" {
				t.Fatalf("verification log preview did not open: active=%q", d.Scope.ActiveID())
			}
			if tt.HasText(hoverCardCopy(locale, "LogSub")) {
				t.Fatal("log preview still renders truncated verbose subtitle")
			}
			pathRect, okPath := tt.Find("logs/verification.log")
			wantCount := i18n.TextFor(locale, "codeEditorLineCount", map[string]any{"count": 8})
			countRect, okCount := tt.Find(wantCount)
			if !okPath || !okCount {
				t.Fatalf("log header missing path or line count: path=%v count=%v (%q)", okPath, okCount, wantCount)
			}
			if pathRect.X+pathRect.W > countRect.X || countRect.X+countRect.W > tip.Bounds.X+tip.Bounds.W {
				t.Fatalf("log path and line count overlap or overflow card: tip=%+v path=%+v count=%+v", tip.Bounds, pathRect, countRect)
			}
		})
	}
}
