package gallery

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDividerConsumerActionsAndIsolation(t *testing.T) {
	s := New()
	defer s.Close()
	d := s.Dividers.demo(3, false, false)
	tt := newGalleryTester(t, func() { renderDivider(3, d, false) }, 400, 300)
	tt.SetLocale("en")
	mustClick(t, tt, "Show earlier activity")
	if !d.Expanded.Peek() {
		t.Fatal("history did not expand")
	}
	if trigger, ok := tt.AccessByRole(ui.RoleButton, "Hide earlier activity"); !ok || !trigger.Expanded {
		t.Fatal("active history disclosure did not report its expanded state")
	}
	if s.Dividers.demo(3, true, false).Expanded.Peek() || s.Dividers.demo(3, false, true).Expanded.Peek() {
		t.Fatal("action escaped its instance")
	}
	mustClick(t, tt, "Hide earlier activity")
	if d.Expanded.Peek() {
		t.Fatal("history did not collapse")
	}
	d.Align.Set("end")
	if detail := s.dividerSections(3); detail.BuildCode != nil || detail.resolveCode() != compiledExample("Divider-04") {
		t.Fatalf("Divider-04 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	for i := range dividerIDs {
		entry, ok := lookupCatalogKeyForTest(dividerIDs[i])
		if !ok || entry.Code != fmt.Sprintf("Divider-%02d", i+1) || entry.NavigationModule != "分隔线" || browserUsage()[entry.Topic] == "" {
			t.Fatalf("missing form %d", i)
		}
	}
}

func TestDividerEventsExpandTheirOwnSummary(t *testing.T) {
	for _, index := range []int{4} {
		t.Run(dividerIDs[index], func(t *testing.T) {
			var family dividerFamily
			d := family.demo(index, false, false)
			tt := newGalleryTester(t, func() { renderDivider(index, d, false) }, 360, 360)
			tt.SetLocale("en")
			mustClick(t, tt, "View summary")
			if !d.Expanded.Peek() || family.demo(index, true, false).Expanded.Peek() || family.demo(index, false, true).Expanded.Peek() {
				t.Fatal("summary action did not stay in its own example")
			}
			if trigger, ok := tt.AccessByRole(ui.RoleButton, "Hide summary"); !ok || !trigger.Expanded {
				t.Fatal("active inline disclosure did not report its expanded state")
			}
			if _, ok := tt.AccessByRole(ui.RoleText, dividerCopy("en", "Summary")); !ok {
				t.Fatal("expanded summary is missing")
			}
			mustClick(t, tt, "Hide summary")
			if d.Expanded.Peek() {
				t.Fatal("summary did not collapse")
			}
			d.Align.Set("end")
			tt.Frame()
			usage := compiledExample(fmt.Sprintf("Divider-%02d", index+1))
			if !strings.Contains(usage, "Variant: button.Quiet") {
				t.Fatal("compiled source does not include the quiet summary action")
			}
		})
	}
}

func TestDividerSummaryKeepsAlignmentTargets(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Divider-05")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	end, ok := tt.AccessByRole(ui.RoleRadio, "End")
	if !ok {
		t.Fatal("missing end alignment")
	}
	textY := func(key string) float32 {
		t.Helper()
		node, ok := tt.AccessByRole(ui.RoleText, dividerCopy("en", key))
		if !ok {
			t.Fatalf("missing %s", key)
		}
		return node.Bounds.Y
	}
	after := textY("EventAfter")
	for range 2 {
		mustClick(t, tt, "View summary")
		note, summary := textY("NoteReady"), textY("Summary")
		if textY("EventBefore") >= note || note >= summary || summary != after || summary >= textY("EventAfter") {
			t.Fatal("summary should open between the notice and the following event")
		}
		tt.ClickAt(end.Bounds.Center())
		if current, ok := tt.AccessByRole(ui.RoleRadio, "End"); !ok || !current.Checked {
			t.Fatalf("end alignment missed its original center: before=%v after=%v", end.Bounds, current.Bounds)
		}
		mustClick(t, tt, "Hide summary")
		if _, shown := tt.AccessByRole(ui.RoleText, dividerCopy("en", "Summary")); shown || textY("EventAfter") != after {
			t.Fatal("the following event should return directly beneath the notice")
		}
		mustClick(t, tt, "Center")
	}
}

func TestDividerInsetSummaryPopover(t *testing.T) {
	for _, width := range []int{360, 640} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			var family dividerFamily
			d := family.demo(5, false, false)
			tt := newGalleryTester(t, func() { renderDivider(5, d, false) }, float32(width), 360)
			tt.SetLocale("en")
			trigger, ok := tt.AccessByRole(ui.RoleButton, "View summary")
			if !ok || trigger.HasPopup != ui.PopupDialog || trigger.Expanded {
				t.Fatalf("closed summary trigger semantics: %+v", trigger)
			}
			before, ok := tt.AccessByRole(ui.RoleText, dividerCopy("en", "EventAfter"))
			if !ok {
				t.Fatal("missing transcript after the divider")
			}
			mustClick(t, tt, "View summary")
			popup, ok := tt.AccessByRole(ui.RoleDialog, "Review summary")
			if !ok || d.Expanded.Peek() {
				t.Fatal("summary did not open in its anchored popup")
			}
			trigger, ok = tt.AccessByRole(ui.RoleButton, "View summary")
			if !ok || trigger.HasPopup != ui.PopupDialog || !trigger.Expanded {
				t.Fatalf("open summary trigger semantics: %+v", trigger)
			}
			if popup.Bounds.X < 0 || popup.Bounds.Y < 0 || popup.Bounds.X+popup.Bounds.W > float32(width) || popup.Bounds.Y+popup.Bounds.H > 360 {
				t.Fatalf("popup escaped the viewport: %+v", popup.Bounds)
			}
			after, ok := tt.AccessByRole(ui.RoleText, dividerCopy("en", "EventAfter"))
			if !ok || before.Bounds != after.Bounds {
				t.Fatal("opening the popup moved the transcript")
			}
			d.Align.Set("end")
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleDialog, "Review summary"); !ok {
				t.Fatal("alignment change replaced the popup anchor")
			}
			tt.Key(0, ui.KeyEscape)
			if _, open := tt.AccessByRole(ui.RoleDialog, "Review summary"); open || !tt.Focused("View summary") {
				t.Fatal("Escape did not close the popup and return trigger focus")
			}
			trigger, ok = tt.AccessByRole(ui.RoleButton, "View summary")
			if !ok || trigger.Expanded {
				t.Fatal("dismissed summary trigger remained expanded")
			}
			mustClick(t, tt, "View summary")
			mustClick(t, tt, "Close summary")
			if _, open := tt.AccessByRole(ui.RoleDialog, "Review summary"); open || !tt.Focused("View summary") {
				t.Fatal("close action did not return trigger focus")
			}
			mustClick(t, tt, "View summary")
			popup, ok = tt.AccessByRole(ui.RoleDialog, "Review summary")
			if !ok {
				t.Fatal("missing open Review summary popup")
			}
			outsideY := popup.Bounds.Y - 12
			if outsideY < 1 {
				outsideY = popup.Bounds.Y + popup.Bounds.H + 12
			}
			tt.ClickAt(ui.Point{X: max(float32(1), popup.Bounds.X-12), Y: outsideY})
			if _, open := tt.AccessByRole(ui.RoleDialog, "Review summary"); open {
				t.Fatal("outside press left the popup open")
			}
			usage := compiledExample("Divider-06")
			if !strings.Contains(usage, "surface.PopoverWith(anchor, open") ||
				!strings.Contains(usage, "open := ui.NewSignal(false)") || !strings.Contains(usage, "anchor.InView(ui.InViewOptions{})") {
				t.Fatal("compiled source does not match the mounted popup lifecycle")
			}
		})
	}
}

func TestDividerGallerySummaryClosesOnScrollAndNavigation(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Divider-06")
	*s.documentState().collapsed("go-code") = false
	tt := newGalleryTester(t, s.View, 390, 560)
	tt.SetLocale("en")

	mustClick(t, tt, "View summary")
	before, ok := tt.AccessByRole(ui.RoleDialog, "Review summary")
	if !ok {
		t.Fatal("summary did not open in the detail route")
	}
	doc := s.documentState()
	tt.Scroll(ui.Point{X: 180, Y: 200}, 0, 40)
	if after, ok := tt.AccessByRole(ui.RoleDialog, "Review summary"); !ok || after.Bounds.Y >= before.Bounds.Y {
		t.Fatal("a visible trigger did not carry its popup along while scrolling")
	}
	tt.Scroll(ui.Point{X: 180, Y: 200}, 0, doc.Scroll.MaxY())
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Review summary"); ok {
		t.Fatal("summary stayed open while its trigger was scrolled out of view")
	}
	if doc.Scroll.Y() != doc.Scroll.MaxY() {
		t.Error("dismissing an offscreen popup moved the document scroll")
	}
	tt.Scroll(ui.Point{X: 180, Y: 200}, 0, -doc.Scroll.MaxY())
	if trigger, ok := tt.AccessByRole(ui.RoleButton, "View summary"); !ok || trigger.Expanded {
		t.Error("returning to the trigger should show a closed disclosure")
	}

	mustClick(t, tt, "View summary")
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Review summary"); !ok {
		t.Fatal("summary did not reopen on explicit activation")
	}
	s.RestoreBrowserLocation("#components/Divider-05")
	tt.Frame()
	s.RestoreBrowserLocation("#components/Divider-06")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Review summary"); ok {
		t.Error("returning to the detail route reopened its previous summary")
	}
}

func TestDividerGalleryAlignmentAndCopiedUsage(t *testing.T) {
	for i := range dividerIDs {
		code := fmt.Sprintf("Divider-%02d", i+1)
		t.Run(code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + code)
			*s.documentState().collapsed("usage") = true
			tt := newGalleryTester(t, s.View, 390, 900)
			tt.SetLocale("en")

			role, key := ui.RoleText, "Today"
			switch i {
			case 3:
				role, key = ui.RoleButton, "ShowEarlier"
			case 4:
				key = "NoteReady"
			case 5:
				key = "ReviewPoint"
			}
			label := dividerCopy("en", key)
			mustClick(t, tt, "Start")
			start, startOK := tt.AccessByRole(role, label)
			mustClick(t, tt, "End")
			end, endOK := tt.AccessByRole(role, label)
			if !startOK || !endOK || start.Bounds.X >= end.Bounds.X || end.Bounds.X+end.Bounds.W > 390 {
				t.Fatalf("form did not reflow inside the narrow gallery: start=%+v end=%+v", start.Bounds, end.Bounds)
			}
			copyLabel := galleryText("en", "codeAction", map[string]any{
				"action": galleryText("en", "documentCodeCopy"), "example": code + " · Go",
			})
			s.documentState().Scroll.ScrollTo(0, s.documentState().Scroll.MaxY())
			tt.Frame()
			mustClick(t, tt, copyLabel)
			if detail := s.dividerSections(i); detail.BuildCode != nil || tt.Clipboard() != compiledExample(code) {
				t.Fatalf("clipboard did not match compiled %s (dynamic=%v): %q", code, detail.BuildCode != nil, tt.Clipboard())
			}
		})
	}
}

func TestDividerTriggerVisibilityRetiresOpenRequest(t *testing.T) {
	var family dividerFamily
	d := family.demo(5, false, false)
	scroll := ui.NewScrollState()
	tt := newGalleryTester(t, func() {
		ui.ScrollView().TrackScroll(scroll).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			renderDivider(5, d, false)
			ui.Spacer().Style(style.Height(600), style.NoShrink(true))
		})
	}, 480, 320)
	tt.SetLocale("en")
	mustClick(t, tt, "View summary")
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Review summary"); !ok {
		t.Fatal("missing popup")
	}
	scroll.ScrollTo(0, scroll.MaxY())
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Review summary"); ok {
		t.Fatal("hidden trigger left its summary open")
	}
	scroll.ScrollTo(0, 0)
	tt.Frame()
	if trigger, ok := tt.AccessByRole(ui.RoleButton, "View summary"); !ok || trigger.Expanded {
		t.Fatal("scrolling back revived the dismissed summary")
	}
}

func measureCompactLeadingChevronDirection(t *testing.T, img *image.RGBA, bounds ui.Rect, bg color.RGBA) int {
	t.Helper()
	// Compact button has 1px border + 6px leading padding + 12px icon + 4px gap.
	// Stay inside the 2px focus ring and strictly left of the label text.
	x0 := int(math.Round(float64(bounds.X))) + 6
	x1 := x0 + 14
	y0 := int(math.Round(float64(bounds.Y))) + 5
	y1 := y0 + 14

	var totalW, sumX float64
	inkCount := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			delta := maxColorDelta(img.RGBAAt(x, y), bg)
			if delta < 20 {
				continue
			}
			w := float64(delta)
			totalW += w
			sumX += w * float64(x)
			inkCount++
		}
	}
	if inkCount < 6 || totalW == 0 {
		t.Fatalf("disclosure chevron had too few visible pixels (%d) in [%d..%d, %d..%d]", inkCount, x0, x1, y0, y1)
	}
	midX := sumX / totalW
	var centerW, centerY, wingW, wingY float64
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			delta := maxColorDelta(img.RGBAAt(x, y), bg)
			if delta < 20 {
				continue
			}
			w := float64(delta)
			dx := math.Abs(float64(x) - midX)
			switch {
			case dx <= 1.25:
				centerW += w
				centerY += w * float64(y)
			case dx >= 2.0:
				wingW += w
				wingY += w * float64(y)
			}
		}
	}
	if centerW == 0 || wingW == 0 {
		t.Fatalf("disclosure chevron geometry incomplete in [%d..%d, %d..%d]: centerW=%v wingW=%v", x0, x1, y0, y1, centerW, wingW)
	}
	diff := centerY/centerW - wingY/wingW
	switch {
	case diff > 0.5:
		return 1 // pointing down (v)
	case diff < -0.5:
		return -1 // pointing up (^)
	default:
		t.Fatalf("ambiguous chevron orientation diff=%v (centerMeanY=%v wingMeanY=%v)", diff, centerY/centerW, wingY/wingW)
		return 0
	}
}

func TestDividerNoticeActionRestingAffordanceAndGeometry(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, locale := range []string{"en", "zh-Hans"} {
			t.Run(string(mode)+"/"+locale, func(t *testing.T) {
				var family dividerFamily
				d := family.demo(4, false, false)
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				viewLabel := dividerCopy(locale, "ViewSummary")
				hideLabel := dividerCopy(locale, "HideSummary")
				summaryText := dividerCopy(locale, "Summary")
				tt := newGalleryTester(t, func() {
					theme.AdoptAppearance(app)
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background), style.Padding(16), style.Gap(12)).Children(func() {
						renderDivider(4, d, false)
					})
				}, 480, 260, ui.TesterOptions{ReduceMotion: true})
				tt.SetLocale(locale)
				tt.MoveTo(ui.Point{X: 1, Y: 1})
				tt.Frame()

				note, ok := tt.AccessByRole(ui.RoleText, dividerCopy(locale, "NoteReady"))
				if !ok {
					t.Fatal("missing event divider note text")
				}
				trigger, ok := tt.AccessByRole(ui.RoleButton, viewLabel)
				if !ok || trigger.Expanded {
					t.Fatalf("unexpected resting summary trigger: ok=%v node=%+v", ok, trigger)
				}
				if trigger.Bounds.H != theme.ControlCompact.Height() {
					t.Fatalf("summary trigger height = %v, want %v", trigger.Bounds.H, theme.ControlCompact.Height())
				}
				if trigger.Bounds.X < note.Bounds.X+note.Bounds.W || trigger.Bounds.X+trigger.Bounds.W > 480 {
					t.Fatalf("summary trigger overlapped note or escaped bounds: note=%+v trigger=%+v", note.Bounds, trigger.Bounds)
				}

				restingImg := tt.Image()
				bg := restingImg.RGBAAt(2, 2)
				if dir := measureCompactLeadingChevronDirection(t, restingImg, trigger.Bounds, bg); dir != 1 {
					t.Fatalf("resting disclosure chevron direction = %d, want +1 (down)", dir)
				}

				// Keyboard Tab focuses the summary trigger; Enter expands it, preserves focus, and flips chevron up.
				tt.Key(0, ui.KeyTab)
				if !tt.Focused(viewLabel) {
					t.Fatalf("Tab did not focus summary trigger %q", viewLabel)
				}
				tt.Key(0, ui.KeyEnter)
				expanded, ok := tt.AccessByRole(ui.RoleButton, hideLabel)
				if !ok || !expanded.Expanded || !d.Expanded.Peek() {
					t.Fatalf("Enter did not expand summary trigger: ok=%v node=%+v", ok, expanded)
				}
				if !tt.Focused(hideLabel) {
					t.Fatalf("expanding summary did not keep keyboard focus on %q", hideLabel)
				}
				if _, ok := tt.AccessByRole(ui.RoleText, summaryText); !ok {
					t.Fatal("expanded summary text missing after Enter")
				}
				expandedImg := tt.Image()
				if dir := measureCompactLeadingChevronDirection(t, expandedImg, expanded.Bounds, expandedImg.RGBAAt(2, 2)); dir != -1 {
					t.Fatalf("expanded disclosure chevron direction = %d, want -1 (up)", dir)
				}

				// Space collapses the summary, preserves keyboard focus, and flips chevron back down.
				tt.Key(0, ui.KeySpace)
				collapsed, ok := tt.AccessByRole(ui.RoleButton, viewLabel)
				if !ok || collapsed.Expanded || d.Expanded.Peek() {
					t.Fatalf("Space did not collapse summary trigger: ok=%v node=%+v", ok, collapsed)
				}
				if !tt.Focused(viewLabel) {
					t.Fatalf("collapsing summary did not keep keyboard focus on %q", viewLabel)
				}
				if _, ok := tt.AccessByRole(ui.RoleText, summaryText); ok {
					t.Fatal("summary text stayed visible after Space collapse")
				}
				collapsedImg := tt.Image()
				if dir := measureCompactLeadingChevronDirection(t, collapsedImg, collapsed.Bounds, collapsedImg.RGBAAt(2, 2)); dir != 1 {
					t.Fatalf("collapsed disclosure chevron direction = %d, want +1 (down)", dir)
				}

				tt.Advance(time.Second)
				if galleryPending(tt) {
					t.Fatalf("divider notice left pending frames/timers after settling")
				}
			})
		}
	}
}

func TestDivider04UnreadBadgeDistinctFromInteractiveButton(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, locale := range []string{"en", "zh-Hans"} {
			t.Run(string(mode)+"/"+locale, func(t *testing.T) {
				var family dividerFamily
				d := family.demo(3, false, false)
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				tt := newGalleryTester(t, func() {
					theme.AdoptAppearance(app)
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background), style.Padding(16)).Children(func() {
						renderDivider(3, d, false)
					})
				}, 560, 320, ui.TesterOptions{ReduceMotion: true})
				tt.SetLocale(locale)
				tt.MoveTo(ui.Point{X: 2, Y: 2})
				tt.Frame()

				btn, ok := tt.AccessByRole(ui.RoleButton, dividerCopy(locale, "ShowEarlier"))
				if !ok {
					t.Fatal("missing Show earlier activity button")
				}
				unread, ok := tt.AccessByRole(ui.RoleText, dividerCopy(locale, "Unread"))
				if !ok {
					t.Fatal("missing static unread label")
				}
				if _, isBtn := tt.AccessByRole(ui.RoleButton, dividerCopy(locale, "Unread")); isBtn {
					t.Fatal("static unread badge should not expose RoleButton")
				}
				// Compact micro pill height stays visibly smaller than the 28-DIP Small button.
				if unread.Bounds.H >= btn.Bounds.H-6 {
					t.Fatalf("unread label height (%.1f) not compact compared to button (%.1f)", unread.Bounds.H, btn.Bounds.H)
				}

				// Leading status dot & brand tint distinguish the badge from neutral quiet buttons even on OLED black.
				img := tt.Image()
				tok := app.Tokens()
				wantMark := color.RGBA{R: tok.Accent.Brand.Mark.R, G: tok.Accent.Brand.Mark.G, B: tok.Accent.Brand.Mark.B, A: 255}
				foundDot := false
				y0 := max(0, int(unread.Bounds.Y)-4)
				y1 := int(unread.Bounds.Y+unread.Bounds.H) + 4
				x0 := max(0, int(unread.Bounds.X)-18)
				x1 := int(unread.Bounds.X) + 2
				for y := y0; y <= y1; y++ {
					for x := x0; x <= x1; x++ {
						if maxColorDelta(img.RGBAAt(x, y), wantMark) <= 18 {
							foundDot = true
							break
						}
					}
					if foundDot {
						break
					}
				}
				if !foundDot {
					t.Fatalf("unread badge missing leading brand status dot near %+v (want near %v)", unread.Bounds, wantMark)
				}
			})
		}
	}
}
