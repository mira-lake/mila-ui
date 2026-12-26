package gallery

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFoundationTryOnResponsiveWall(t *testing.T) {
	for _, route := range []string{"#components/DesignFoundation-02", "#components/module/design-foundations"} {
		t.Run(route, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation(route)
			tt := newGalleryTester(t, s.View, 600, 1320, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale("en")
			tt.Frame()
			if s.Mode == "module" {
				mustClick(t, tt, galleryText("en", "shellContents"))
				e, _ := LookupCatalogCode("DesignFoundation-02")
				title := sidebarLabel("en", e)
				if badge := sidebarBadge(e); badge != "" {
					title = badge + " · " + title
				}
				mustClick(t, tt, galleryText("en", "browserContents01", map[string]any{"section": title}))
				tt.Frame()
			}
			panorama := foundationCopy("en", "TryOnLayout4Up")
			check := func(cols int, canPanorama bool) {
				t.Helper()
				tt.Frame()
				deck, ok := foundationBounds(tt, ui.RoleGroup, foundationCopy("en", "TryOnSwitcherTitle"))
				if !ok || deck.W <= 0 {
					t.Fatal("missing control deck")
				}
				if _, ok := tt.AccessByRole(ui.RoleRadio, panorama); ok != canPanorama {
					t.Fatalf("panorama availability = %v at deck width %g, want %v", ok, deck.W, canPanorama)
				}
				var prev ui.Rect
				for i, key := range []string{"PresetMoonLight", "PresetPaperSlate", "PresetMistSlate", "PresetPaperInk"} {
					r, ok := foundationBounds(tt, ui.RoleGroup, foundationCopy("en", key))
					if !ok || r.W <= 0 || r.H <= 0 || r.X < deck.X-1 || r.X+r.W > deck.X+deck.W+1 {
						t.Fatalf("%s outside deck width: card=%v deck=%v", key, r, deck)
					}
					if i%cols == 0 {
						if math.Abs(float64(r.X-deck.X)) > 1 || i > 0 && r.Y < prev.Y+prev.H-1 {
							t.Fatalf("expected a new row for %s with %d columns: %v then %v", key, cols, prev, r)
						}
					} else if math.Abs(float64(r.Y-prev.Y)) > 1 || r.X < prev.X+prev.W-1 {
						t.Fatalf("expected %s on same row with %d columns: %v then %v", key, cols, prev, r)
					}
					prev = r
				}
			}
			check(1, false)
			tt.Resize(1440, 1320)
			check(2, true)
			// Reflow of earlier sections can move the module controls
			// above the viewport. Scroll the document, keeping the wall mounted.
			if s.Mode == "module" {
				viewport := s.activeContentsState().viewport.Bounds()
				target, ok := foundationBounds(tt, ui.RoleRadio, panorama)
				if !ok || target.H <= 0 {
					t.Fatalf("missing panorama control: %v", target)
				}
				tt.Scroll(ui.Point{X: viewport.X + 8, Y: viewport.Center().Y}, 0, target.Center().Y-viewport.Y-200)
			}
			mustClick(t, tt, panorama)
			check(4, true)
			input := foundationCopy("en", "PresetMoonLight") + " · " + foundationCopy("en", "TryOnInputLabel")
			mustClick(t, tt, input)
			tt.Type("ra")
			tt.Key(ui.Shift, ui.KeyLeft)
			tt.Resize(390, 1320)
			check(1, false)
			tt.Resize(1440, 1320)
			check(4, true)
			tt.Key(ui.Cmd, ui.KeyEqual)
			check(2, false)
			tt.Key(ui.Cmd, ui.KeyEqual)
			tt.Key(ui.Cmd, ui.KeyEqual)
			if s.effectiveZoom() != 1.5 {
				t.Fatalf("zoom shortcuts reached %g, want 1.5", s.effectiveZoom())
			}
			check(1, false)
			tt.Key(ui.Cmd, ui.Key0)
			check(4, true)
			if ed := tt.TextInputState(); !tt.Focused(input) || ed.Text != "ra" || ed.Start != 1 || ed.End != 2 {
				t.Fatalf("resizing or zoom changed the focused filter: text=%q selection=%d..%d", ed.Text, ed.Start, ed.End)
			}
		})
	}
}

func TestFoundationReadingReflowsOnResize(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/DesignFoundation-01")
	tt := newGalleryTester(t, s.View, 390, 900, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	heading := strings.TrimPrefix(strings.SplitN(foundationCopy("en", "ReadingSource"), "\n", 2)[0], "## ")
	check := func(cols int) float32 {
		t.Helper()
		tt.Frame()
		tok := s.Appearance.Tokens().Native
		var first ui.Rect
		for i, swatch := range []struct {
			key, name string
			color     style.Color
		}{
			{"TokenBackground", "t.Background", tok.Background},
			{"TokenSurface", "t.Surface", tok.Surface},
			{"TokenSurfaceHover", "t.SurfaceHover", tok.SurfaceHover},
		} {
			label := foundationCopy("en", swatch.key) + " " + swatch.name + " " + theme.FormatHex(swatch.color)
			r, ok := foundationBounds(tt, ui.RoleButton, label)
			if !ok || r.W <= 0 || r.H <= 0 {
				t.Fatalf("missing swatch %q", label)
			}
			if i == 0 {
				first = r
			} else if (i < cols) != (r.Y == first.Y) {
				t.Errorf("wanted %d columns, first=%v swatch %d=%v", cols, first, i, r)
			}
		}
		r, ok := foundationBounds(tt, ui.RoleHeading, heading)
		if !ok || r.W <= 0 {
			t.Fatalf("missing reading heading %q", heading)
		}
		return r.W
	}
	narrow := check(1)
	tt.Resize(600, 900)
	mid := check(3)
	tt.Resize(1440, 900)
	wide := check(3)
	tt.Resize(510, 900)
	if back := check(2); narrow >= back || back >= mid || mid >= wide || wide > 760 {
		t.Fatalf("reading widths after resizing: 390=%g 510=%g 600=%g 1440=%g", narrow, back, mid, wide)
	}
}

func TestFoundationLocalePreservesNativeSelection(t *testing.T) {
	for _, id := range []string{"filter", "small", "medium", "large"} {
		t.Run(id, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			if id == "filter" {
				s.RestoreBrowserLocation("#components/DesignFoundation-02")
			} else {
				s.RestoreBrowserLocation("#components/DesignFoundation-03")
			}
			tt := newGalleryTester(t, s.View, 1440, 1320, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale("en")
			tt.Frame()
			label := func(locale string) string {
				if id == "filter" {
					return foundationCopy(locale, "PresetMoonLight") + " · " + foundationCopy(locale, "TryOnInputLabel")
				}
				return id
			}
			if id != "filter" {
				mustClick(t, tt, galleryText("en", "browserContents01", map[string]any{"section": foundationCopy("en", "ControlAlignmentTitle")}))
				tt.Frame()
			}
			field, ok := tt.AccessByRole(ui.RoleTextField, label("en"))
			if !ok || field.Offscreen {
				t.Fatalf("missing editor %q: %v", id, field)
			}
			tt.ClickAt(field.Bounds.Center())
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("ra")
			tt.Key(ui.Shift, ui.KeyLeft)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			if !tt.Focused(label("zh-Hans")) || id != "filter" && !tt.HasExactText(foundationCopy("zh-Hans", "MainAction")) {
				t.Fatal("language change lost native focus or did not translate the controls")
			}
			ed := tt.TextInputState()
			tt.Type("x")
			if got := tt.TextInputState().Text; ed.Text != "ra" || ed.Start != 1 || ed.End != 2 || got != "rx" {
				t.Fatalf("after language change text=%q selection=%d..%d replacement=%q, want ra 1..2 rx", ed.Text, ed.Start, ed.End, got)
			}
			tt.Key(0, ui.KeyLeft)
			tt.SetLocale("en")
			tt.Frame()
			tt.Type("字")
			if got := tt.TextInputState().Text; !tt.Focused(label("en")) || got != "r字x" {
				t.Fatalf("returning to English moved the caret or lost focus: %q", got)
			}
		})
	}
}

func TestFoundationTryOnKeepsInputAndSelectionAcrossSettings(t *testing.T) {
	info := theme.PresetInfo{Mode: theme.AppearanceDark, ID: theme.PresetQuietNoir}
	card := newFoundationTryOnCard()
	width := ui.NewSignal(float32(540))
	visible := ui.NewSignal(true)
	host := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
	options := theme.AppearanceOptions{Mode: info.Mode, DarkPreset: info.ID}
	candidate := ui.NewSignal(theme.NewAppearance(options))
	tt := newGalleryTester(t, func() {
		theme.AdoptAppearance(host)
		ui.Show(visible.Get, func() {
			renderTryOnPresetCard(card, info, candidate.Get, width.Get, false, func() { host.Set(candidate.Peek()) })
		})
	}, 580, 740, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	tt.Frame()
	name := foundationPresetLabel("en", info)
	label := func(key string) string { return name + " · " + foundationCopy("en", key) }
	input := label("TryOnInputLabel")
	listName := label("TryOnDeferredListTitle")
	if _, ok := tt.AccessByRole(ui.RoleButton, label("TryOnUsePreset")); !ok {
		t.Fatal("the candidate claimed to be active before the window adopted it")
	}
	before, ok := tt.AccessByRole(ui.RoleList, listName)
	if !ok {
		t.Fatal("missing scoped list")
	}
	tt.Scroll(before.Bounds.Center(), 0, 120)
	tt.Frame()
	tt.Frame()
	if !foundationTextInRect(tt, before.Bounds, theme.FormatHex(candidate.Peek().Tokens().Action.Primary)) {
		t.Fatal("scroll did not reveal the primary action color inside the scoped list")
	}
	mustClick(t, tt, input)
	tt.Type("ra")
	tt.Frame()
	if !tt.HasText("2/6") || !tt.Focused(input) {
		t.Fatalf("filter did not retain focus or match Raised and Brand: %v", tt.Texts())
	}
	tt.Key(ui.Shift, ui.KeyLeft)

	width.Set(308)
	options.HighContrast = true
	options.Typography.BaseSize = 16
	candidate.Set(theme.NewAppearance(options))
	tt.Frame()
	if !tt.Focused(input) || !tt.HasText("2/6") {
		t.Fatal("compact layout or new scoped theme interrupted editing")
	}
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != "a" {
		t.Fatalf("filter selection after changing layout and theme = %q, want a", got)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("focus")
	tt.Frame()
	want := theme.FormatHex(candidate.Peek().Tokens().Focus.Ring)
	list, ok := tt.AccessByRole(ui.RoleList, listName)
	if !ok || list.Offscreen {
		t.Fatal("missing filtered token list")
	}
	focus, ok := tt.AccessByRole(ui.RoleListItem, "Focus")
	if !ok || !focus.Selected || !foundationTextInRect(tt, list.Bounds, want) || !tt.HasText("1/6") {
		t.Fatalf("new scoped focus ring %s not selected: %+v, texts %v", want, focus, tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Canvas"); ok {
		t.Fatal("unmatched row still accessible")
	}
	mustClick(t, tt, label("TryOnUsePreset"))
	if _, ok := tt.AccessByRole(ui.RoleButton, label("TryOnActivePreset")); !ok || host.Peek() != candidate.Peek() {
		t.Fatal("apply did not update the live card action")
	}
	mustClick(t, tt, label("TryOnMenuTrigger"))
	if !tt.HasText(foundationCopy("en", "TryOnMenuInspect")) {
		t.Fatal("scoped actions did not open")
	}
	visible.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasText(foundationCopy("en", "TryOnMenuInspect")) || tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("hidden card retained a menu or animation")
	}
	visible.Set(true)
	tt.Frame()
	if !tt.HasText("1/6") || !tt.HasText(want) || tt.HasText(foundationCopy("en", "TryOnMenuInspect")) {
		t.Fatal("reopened card lost the filter or reopened its menu")
	}
}

func TestFoundationTryOnRowPressedColor(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	card := newFoundationTryOnCard()
	tt := newGalleryTester(t, func() {
		theme.AdoptAppearance(app)
		renderTryOnDeferredList(card, func() string { return "OLED" }, nil)
	}, 320, 160, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleListItem, "Canvas")
	if !ok || !row.Selected || row.Offscreen {
		t.Fatalf("expected selected canvas row: %+v", row)
	}
	p := row.Bounds.Center()
	check := func(state string, want style.Color) {
		t.Helper()
		tt.Frame()
		got := tt.Image().RGBAAt(int(p.X), int(p.Y))
		if got.R != want.R || got.G != want.G || got.B != want.B {
			t.Errorf("%s canvas row color = %v, want %v", state, got, want)
		}
	}
	selection := app.Tokens().Selection
	tt.MoveTo(p)
	check("hover", selection.SurfaceHover)
	tt.Press(p, 0)
	check("pressed", selection.SurfacePressed)
	tt.Release(p)
	check("released", selection.SurfaceHover)
}

func TestFoundationTryOnReceiptFollowsLocale(t *testing.T) {
	info := theme.PresetInfo{Mode: theme.AppearanceDark, ID: theme.PresetQuietNoir}
	card := newFoundationTryOnCard()
	host := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
	candidate := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{Mode: info.Mode, DarkPreset: info.ID}))
	tt := newGalleryTester(t, func() {
		theme.AdoptAppearance(host)
		renderTryOnPresetCard(card, info, candidate.Get, func() float32 { return 540 }, false, func() { host.Set(candidate.Peek()) })
	}, 580, 740, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	tt.Frame()
	overlay := theme.FormatHex(candidate.Peek().Tokens().Surface.Overlay)
	mustClick(t, tt, foundationPresetLabel("en", info)+" · "+foundationCopy("en", "TryOnMenuTrigger"))
	mustClick(t, tt, foundationCopy("en", "TryOnMenuInspect"))
	receipt := func(locale string) string { return "· " + foundationCopy(locale, "TryOnMenuInspect") + " " + overlay }
	if !tt.HasExactText(receipt("en")) {
		t.Fatalf("inspection did not record %q", receipt("en"))
	}
	candidate.Set(theme.NewAppearance(theme.AppearanceOptions{Mode: info.Mode, DarkPreset: theme.PresetMoon}))
	if theme.FormatHex(candidate.Peek().Tokens().Surface.Overlay) == overlay {
		t.Fatal("the replacement appearance must have a different overlay color")
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasExactText(receipt("zh-Hans")) || tt.HasExactText(receipt("en")) {
		t.Errorf("inspection must translate while keeping the captured color: want %q", receipt("zh-Hans"))
	}
	mustClick(t, tt, foundationPresetLabel("zh-Hans", info)+" · "+foundationCopy("zh-Hans", "TryOnBtnPrimary"))
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasExactText("· "+foundationCopy("en", "TryOnBtnPrimary")) || tt.HasExactText(receipt("en")) {
		t.Error("the latest button action did not replace and translate the inspection receipt")
	}
	mustClick(t, tt, foundationPresetLabel("en", info)+" · "+foundationCopy("en", "TryOnMenuTrigger"))
	mustClick(t, tt, foundationCopy("en", "TryOnMenuReset"))
	if tt.HasExactText("· " + foundationCopy("en", "TryOnBtnPrimary")) {
		t.Error("reset left the previous action visible")
	}
}

func TestFoundationCatalogCopyTracksFilterAndAppearance(t *testing.T) {
	group := ui.NewSignal(string(theme.GroupSurface))
	options := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	var copies foundationClipboard
	tt := newGalleryTester(t, func() {
		theme.AdoptOptions(options)
		bind, feedback := copies.section(true)
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			feedback()
			foundationCatalog(group, options, func(v bool) {
				next := options.Peek()
				next.HighContrast = v
				options.Set(next)
			}, func(v bool) {
				next := options.Peek()
				next.HighContrastDiff = v
				options.Set(next)
			}, bind)
		})
	}, 1190, 860, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	tt.Frame()
	contrast := foundationCopy("en", "HighContrast")
	mustClick(t, tt, contrast)
	if !options.Peek().HighContrast {
		t.Fatal("contrast setting did not reach the window")
	}
	border := foundationCopy("en", "GroupBorder")
	mustClick(t, tt, border)
	mustClick(t, tt, border)
	if node, ok := tt.AccessByRole(ui.RoleToggleButton, border); !ok || !node.Checked || group.Peek() != string(theme.GroupBorder) {
		t.Fatal("clicking the active filter cleared the group")
	}
	// Keep hover timers out of the receipt timer count.
	tt.MoveTo(ui.Point{})
	baseline := tt.Timers()
	copied := galleryText("en", "documentCodeCopied")
	failed := galleryText("en", "documentCodeCopyFailed")
	checkCleared := func() {
		t.Helper()
		if copies.current != nil || !tt.HasExactText(foundationCopy("en", "CopyHint")) {
			t.Fatal("catalog kept the previous copy receipt")
		}
		if got := tt.Timers(); got != baseline {
			t.Fatalf("receipt left %d timers, want baseline %d", got, baseline)
		}
		for _, row := range tt.AccessAll() {
			if row.Role == ui.RoleButton && (strings.Contains(row.Description, copied) || strings.Contains(row.Description, failed)) {
				t.Fatalf("stale row receipt: %+v", row)
			}
		}
	}
	copyFirst := func(fail bool) string {
		t.Helper()
		for _, spec := range theme.NewAppearance(options.Peek()).Tokens().Catalog() {
			if spec.Group != theme.GroupBorder {
				continue
			}
			hex := theme.FormatHex(spec.Color)
			name := spec.Name + " " + spec.GoExpr + " " + hex
			mustClick(t, tt, name)
			tt.MoveTo(ui.Point{})
			tt.Frame()
			if tt.Timers() != baseline+1 {
				t.Fatalf("expected one receipt timer above %d, got %d", baseline, tt.Timers())
			}
			row, _ := tt.AccessByRole(ui.RoleButton, name)
			if fail {
				if !tt.HasText(foundationCopy("en", "CopyFailed")) || !strings.Contains(row.Description, failed) {
					t.Fatal("missing failure feedback")
				}
				return ""
			}
			if !strings.Contains(row.Description, copied) {
				t.Fatalf("missing row receipt: %+v", row)
			}
			value := spec.GoExpr + " // " + hex
			if tt.Clipboard() != value || !tt.HasText(foundationCopy("en", "CopiedToken")+": "+value) {
				t.Fatalf("wanted current token %q in clipboard and feedback, copied %q", value, tt.Clipboard())
			}
			return value
		}
		t.Fatal("no border token")
		return ""
	}
	before := copyFirst(false)
	options.Set(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tt.Frame()
	checkCleared()
	if node, ok := tt.AccessByRole(ui.RoleToggleButton, contrast); !ok || node.Checked {
		t.Fatal("external window change did not reach contrast toggle")
	}
	if after := copyFirst(false); before == after {
		t.Fatalf("border token unchanged across appearances: %q", after)
	}
	tt.FailClipboard(errors.New("denied"))
	copyFirst(true)
	group.Set(string(theme.GroupSurface))
	tt.Frame()
	checkCleared()

	group.Set(string(theme.GroupBorder))
	tt.Frame()
	copyFirst(true)
	late := copies.current.begin(tt.Clipboard())
	group.Set(string(theme.GroupSurface))
	tt.Frame()
	late(nil)
	tt.Frame()
	checkCleared()
}

func TestFoundationMarkersTrackDirectionAndTheme(t *testing.T) {
	current := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
	bar, check := ui.NewSignal("overview"), ui.NewSignal("standard")
	tt := newGalleryTester(t, func() {
		theme.AdoptAppearance(current)
		ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
			ui.Column().Direction(ui.RightToLeft).Role(ui.RoleListBox).Label("Navigation").Style(style.Width(style.Fill)).Children(func() {
				foundationOption(bar, "overview", "Overview", false)
				foundationOption(bar, "tokens", "Tokens", false)
			})
			ui.Column().Role(ui.RoleListBox).Label("Size").Style(style.Width(style.Fill)).Children(func() {
				foundationOption(check, "standard", "Standard", true)
				foundationOption(check, "compact", "Compact", true)
			})
		})
	}, 320, 240, ui.TesterOptions{ReduceMotion: true})
	tt.Frame()
	assertMark := func(name string) {
		t.Helper()
		row, ok := tt.AccessByRole(ui.RoleListItem, name)
		if !ok || !row.Selected || row.Offscreen {
			t.Fatalf("missing selected option %s: %+v", name, row)
		}
		r := row.Bounds
		c := tt.Image().RGBAAt(int(r.X+r.W-5), int(r.Y+r.H/2))
		want := current.Peek().Tokens().Selection.Mark
		if c.R != want.R || c.G != want.G || c.B != want.B {
			t.Fatalf("right-to-left selection marker at %s = %v, want %v", name, c, want)
		}
	}
	assertMark("Overview")
	mustClick(t, tt, "Tokens")
	mustClick(t, tt, "Compact")
	current.Set(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
	tt.Frame()
	assertMark("Tokens")
	if row, ok := tt.AccessByRole(ui.RoleListItem, "Compact"); !ok || !row.Selected {
		t.Fatal("changing appearance disturbed independent checkmark selection")
	}
}

func TestFoundationTypeAndAlignmentFollowSettings(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	options := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	font := ui.NewSignal("")
	updated := theme.AppearanceOptions{Mode: theme.AppearanceBlack, Typography: theme.TypographyOptions{BaseSize: 16}}
	title := theme.NewAppearance(updated).TokensPtr().Typography.Style(theme.TextTitle)
	title.Font = galleryfont.Family
	var form designFoundationDemo
	bench := form.ensureAlignBench()
	tt := newGalleryTester(t, func() {
		theme.AdoptAppearance(func() *theme.Appearance {
			app := theme.NewAppearance(options.Get())
			app.Theme.Font = font.Get()
			return app
		})
		ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceGroup)).Children(func() {
			foundationControlAlignment(bench)
			foundationTypeRamp()
		})
	}, 1024, 1560, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	tt.Frame()
	sample := func() ui.Rect {
		t.Helper()
		title := theme.NewAppearance(options.Peek()).Tokens().Typography.Style(theme.TextTitle)
		label := foundationCopy("en", "RampSampleTitle")
		if font.Peek() == "" {
			label = fmt.Sprintf("%g · %s", title.Size, label)
		} else {
			spec := fmt.Sprintf("%g DIP · lh %g · w%d · %s", title.Size, title.LineHeight, title.Weight, font.Peek())
			if !tt.HasText(spec) {
				t.Fatalf("missing registered font metrics %q: %v", spec, tt.Texts())
			}
		}
		r, ok := tt.Find(label)
		if !ok || r.H <= 0 {
			t.Fatalf("missing measured type sample %q", label)
		}
		return r
	}
	before := sample()
	if !tt.HasExactText("System default") {
		t.Error("the specimen did not identify the system interface font")
	}
	mustClick(t, tt, "Light")
	mustClick(t, tt, "B")
	field, ok := tt.AccessByRole(ui.RoleTextField, "medium")
	if !ok || field.Offscreen {
		t.Fatal("alignment input is missing")
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("new value")
	font.Set(galleryfont.Family)
	options.Set(updated)
	tt.Frame()
	// A tall native face can set the minimum line height.
	wantHeight := ui.ShapeText(foundationCopy("en", "RampSampleTitle"), title.Attr(), 0).Height
	if after := sample(); after.H <= before.H || after.W != before.W || math.Abs(float64(after.H-wantHeight)) > .1 {
		t.Fatalf("live type sample did not resize: before=%v after=%v", before, after)
	}
	if !tt.HasExactText("Geist + Noto Sans SC") {
		t.Error("missing bundled typeface heading")
	}
	tt.Type("!")
	if bench.mediumText.Peek() != "new value!" || bench.largeText.Peek() != "Mila UI" || bench.smallText.Peek() != "tokens.go" {
		t.Fatal("changing typography reset the editor or changed a sibling input")
	}
	for _, label := range []string{"Light", "B", "OLED"} {
		if segment, ok := tt.AccessByRole(ui.RoleRadio, label); !ok || !segment.Checked {
			t.Fatalf("size row lost selected segment %q: %+v", label, segment)
		}
	}
	font.Set("Inter, " + galleryfont.Family)
	tt.Frame()
	if !tt.HasExactText(font.Peek()) || tt.HasExactText("Geist + Noto Sans SC") {
		t.Errorf("the specimen heading did not follow the interface font %q", font.Peek())
	}
	font.Set("")
	tt.Frame()
	if !tt.HasExactText("System default") || tt.HasExactText("Geist + Noto Sans SC") {
		t.Error("clearing the interface font did not restore the system font heading")
	}
}
