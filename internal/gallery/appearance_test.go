package gallery

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestGalleryAppearanceSegmentsAdoptAndRetainAllThreeModes(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	modes := []struct {
		mode theme.AppearanceMode
		key  string
		face color.RGBA
	}{
		{theme.AppearanceLight, "shellLight", color.RGBA{247, 246, 242, 255}},
		{theme.AppearanceDark, "shellDark", color.RGBA{30, 30, 28, 255}},
		{theme.AppearanceBlack, "shellBlack", color.RGBA{0, 0, 0, 255}},
	}
	for _, width := range []int{360, 900, 1280, 1440} {
		for _, locale := range []string{"zh-Hans", "en"} {
			t.Run(fmt.Sprintf("%d/%s", width, locale), func(t *testing.T) {
				s := New()
				t.Cleanup(s.Close)
				s.ComponentsOnly, s.PreviewVersion = true, "build-123"
				s.RadioCards.ensure(s.appearanceSelection)
				s.ConfigureTypeface(galleryfont.Family)
				s.ConfigureLanguage(func(string) {})
				s.RestoreBrowserLocation("#components")
				tt := newGalleryTester(t, s.View, float32(width), 900)
				tt.SetLocale(locale)
				label := func(key string) string { return galleryText(locale, key) }
				radio := func(i int) ui.AccessInfo {
					t.Helper()
					info, ok := tt.AccessByRole(ui.RoleRadio, label(modes[i].key))
					if !ok {
						t.Fatalf("missing theme segment %q", label(modes[i].key))
					}
					return info
				}
				assertMode := func(selected int) {
					t.Helper()
					want := modes[selected]
					group, ok := tt.AccessByRole(ui.RoleRadioGroup, label("shellAppearance"))
					if !ok || !group.Horizontal || group.Bounds.Y+group.Bounds.H > browserToolbarHeight {
						t.Fatalf("missing horizontal appearance group in toolbar: %+v", group)
					}
					previousRight := float32(0)
					if width >= 350 {
						language, ok := tt.AccessByRole(ui.RolePopUpButton, label("shellLanguage"))
						if !ok || language.Bounds.X < 0 || language.Bounds.X+language.Bounds.W > group.Bounds.X {
							t.Fatalf("language selector overlaps appearance: %+v", language)
						}
						previousRight = language.Bounds.X + language.Bounds.W
					}
					for i := range modes {
						item := radio(i)
						b := item.Bounds
						if item.Checked != (i == selected) || b.X < previousRight ||
							b.X+b.W > float32(width) || b.Y+b.H > browserToolbarHeight ||
							b.W < 28 || b.H < 28 || b.H > 32 || b.Y != radio(0).Bounds.Y {
							t.Fatalf("theme segment %q at %d: %+v", item.Name, width, item)
						}
						previousRight = b.X + b.W
					}
					if theme.ModeOf(s.Appearance.Theme) != want.mode || s.RadioCards.Forms[6].Mode != want.mode ||
						s.Dark != (want.mode != theme.AppearanceLight) {
						t.Fatalf("window and Appearance Cards disagree with %s", want.mode)
					}
					if got := tt.Image().RGBAAt(width-2, 2); got != want.face {
						t.Errorf("%s painted canvas = %v, want %v", want.mode, got, want.face)
					}
				}
				if width == 360 {
					menu, ok := tt.AccessByRole(ui.RoleButton, label("shellDirectory"))
					if !ok || menu.Bounds.W < 28 || menu.Bounds.X+menu.Bounds.W > radio(0).Bounds.X {
						t.Fatalf("clipped or overlapping navigation menu: %+v", menu)
					}
				} else {
					search, ok := tt.AccessByRole(ui.RoleTextField, label("shellSearchLabel"))
					if !ok || search.Bounds.W < 180 {
						t.Fatalf("sidebar directory filter lacks room: %+v", search)
					}
				}

				assertMode(1)
				for _, i := range []int{0, 2, 1} {
					b := radio(i).Bounds
					tt.ClickAt(b.Center())
					assertMode(i)
				}
				tt.Key(ui.Shift, ui.KeyTab)
				prevFocusLabel := label("shellLanguage")
				if width < 350 {
					prevFocusLabel = label("shellAppearanceSettings")
				}
				if !tt.Focused(prevFocusLabel) {
					t.Fatalf("Shift+Tab did not leave the appearance group to %q", prevFocusLabel)
				}
				tt.Key(0, ui.KeyTab)
				if !radio(1).Focused {
					t.Fatal("Tab did not enter at the active appearance")
				}
				tt.Key(0, ui.KeyRight)
				assertMode(2)
				if !radio(2).Focused {
					t.Fatal("Right did not focus the newly selected appearance")
				}
				tt.Key(0, ui.KeyTab)
				if radio(0).Focused || radio(1).Focused || radio(2).Focused {
					t.Fatal("Tab did not leave the appearance group")
				}

				entry, _ := LookupCatalogCode("Appearance-01")
				s.browserNavigate(entry.Code, "~")
				tt.Frame()
				assertMode(2)
				// Tab to the selected Pure Black OLED mode card inside Appearance-01.
				oledCardLabel := "纯黑 OLED"
				if locale == "en" {
					oledCardLabel = "Pure Black OLED"
				}
				for range 40 {
					tt.Key(0, ui.KeyTab)
					if tt.Focused(oledCardLabel) {
						break
					}
				}
				if !tt.Focused(oledCardLabel) {
					t.Fatal("Appearance Cards did not offer a Tab stop on the adopted mode")
				}
				tt.Key(0, ui.KeyHome)
				assertMode(0)
				s.BrowserBack()
				tt.Frame()
				if s.BrowserLocation() != "#components" {
					t.Fatalf("Back returned to %s", s.BrowserLocation())
				}
				assertMode(0)
			})
		}
	}
}

func TestGalleryBlackAppearancePaintsVisibleControlBoundaries(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
	s.RestoreBrowserLocation("#components/Input-01")
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.SetLocale("en")
	field, ok := tt.AccessByRole(ui.RoleTextField, "Project name")
	if !ok {
		t.Fatal("missing actual input example")
	}
	assertPixel := func(x, y int, want color.RGBA) {
		t.Helper()
		if got := tt.Image().RGBAAt(x, y); got != want {
			t.Errorf("pixel (%d,%d) = %v, want %v", x, y, got, want)
		}
	}
	tok := s.Appearance.Tokens()
	pixel := func(c style.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A} }
	oledFloatingEdge := pixel(tok.Border.Floating)
	black := color.RGBA{0, 0, 0, 255}
	control := pixel(tok.Border.Control)
	fieldX, fieldY := int(field.Bounds.X+field.Bounds.W/2), galleryPixel(field.Bounds.Y)
	assertPixel(fieldX, fieldY-1, control)
	assertPixel(fieldX, fieldY+3, black)
	tt.ClickAt(field.Bounds.Center())
	if !tt.Focused("Project name") {
		t.Fatal("project name did not receive focus")
	}
	// Single-ring focus replaces the input's own border in place without an outer gapped ring.
	assertPixel(fieldX, fieldY-1, pixel(tok.Focus.Ring))
	assertPixel(fieldX, fieldY-1-int(tok.Focus.Offset+tok.Focus.Width), black)

	s.RestoreBrowserLocation("#components/Dialog-01")
	tt.MoveTo(ui.Point{X: 0, Y: 0})
	tt.Frame()
	open := dialogCopy("en", "Open")
	trigger, ok := tt.AccessByRole(ui.RoleButton, open)
	if !ok {
		t.Fatal("missing actual dialog opener")
	}
	triggerX, triggerY := int(trigger.Bounds.X+trigger.Bounds.W/2), galleryPixel(trigger.Bounds.Y)
	assertPixel(triggerX, triggerY, control)
	assertPixel(triggerX, triggerY+3, black)
	mustClick(t, tt, open)
	dialog, ok := tt.AccessByRole(ui.RoleDialog, dialogCopy("en", "Heading0"))
	if !ok {
		t.Fatal("missing actual dialog")
	}
	x, y := int(dialog.Bounds.X+dialog.Bounds.W/2), galleryPixel(dialog.Bounds.Y)
	assertPixel(x, y, oledFloatingEdge)
	assertPixel(x, y+4, black)
	tt.Key(0, ui.KeyEscape)

	tt.Advance(time.Second)
	selected, ok := tt.AccessByRole(ui.RoleRadio, "Pure Black OLED")
	if !ok || !selected.Checked {
		t.Fatal("missing selected OLED segment")
	}
	resting, ok := tt.AccessByRole(ui.RoleRadio, "Moon bright")
	if !ok || resting.Checked {
		t.Fatal("missing unselected light segment")
	}
	tok = theme.TokensFor(s.Appearance.Theme)
	selSurface := color.RGBA{tok.Selection.Surface.R, tok.Selection.Surface.G, tok.Selection.Surface.B, tok.Selection.Surface.A}
	for _, item := range []ui.AccessInfo{selected, resting} {
		b := item.Bounds
		x, y := int(b.X+b.W/2), int(math.Round(float64(b.Y)))
		fill := black
		edge := black
		if item.Checked {
			fill = selSurface
			muted := s.Appearance.Theme.TextMuted
			edge = color.RGBA{muted.R, muted.G, muted.B, muted.A}
		}
		assertPixel(x, y+3, fill)
		assertPixel(x, y, edge)
	}

	s.RestoreBrowserLocation("#components/Menu-01")
	tt.Frame()
	mustClick(t, tt, menuCopy("en", "Trigger"))
	menu, ok := tt.AccessByRole(ui.RoleMenu, "")
	if !ok {
		t.Fatal("missing actual dropdown menu")
	}
	x, y = int(menu.Bounds.X+menu.Bounds.W/2), galleryPixel(menu.Bounds.Y)
	assertPixel(x, y, oledFloatingEdge)
	assertPixel(x, y+3, black)
}

func TestGalleryMenuHighlightFollowsKeyboardAndPointer(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			s.AdoptAppearance(a)
			s.RestoreBrowserLocation("#components/Menu-01")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale("en")

			black := mode == theme.AppearanceBlack
			checkRow := func(role ui.AccessRole, label string, pointed bool) ui.AccessInfo {
				t.Helper()
				row, ok := tt.AccessByRole(role, label)
				if !ok {
					t.Fatalf("missing popup row %q", label)
				}
				b := row.Bounds
				want := a.Overlay
				if pointed {
					want = a.Theme.SurfaceHover
					if mode == theme.AppearanceDark {
						tok := a.Tokens()
						want = tok.MenuRowSurface(false, true, false)
					}
				}
				img := tt.Image()
				pixel := img.RGBAAt(int(b.X+b.W-34), int(b.Y+b.H/2))
				if pixel != (color.RGBA{want.R, want.G, want.B, want.A}) {
					t.Errorf("%s row %q: painted %v, want %v", mode, label, pixel, want)
				}
				if black {
					edge := img.RGBAAt(int(b.X+b.W/2), int(math.Round(float64(b.Y))))
					if edge != (color.RGBA{want.R, want.G, want.B, want.A}) {
						t.Errorf("OLED row %q at %v: top edge = %v, want borderless %v", label, b, edge, want)
					}
				}
				return row
			}

			mustClick(t, tt, menuCopy("en", "Trigger"))
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyDown)
			if !tt.Focused("Rename") {
				t.Fatal("Down did not move menu focus to Rename")
			}
			checkRow(ui.RoleMenuItem, "Rename", true)
			export := checkRow(ui.RoleMenuItem, "Export session", false).Bounds
			tt.MoveTo(ui.Point{X: export.X + export.W - 34, Y: export.Y + export.H/2})
			checkRow(ui.RoleMenuItem, "Export session", true)
			checkRow(ui.RoleMenuItem, "Rename", false)
			tt.Key(0, ui.KeyEscape)
		})
	}
}

func TestCompatibilityModeSwitchRetainsAppearanceOptions(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	opts := theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: true, HighContrastDiff: true, PanelMaterial: theme.PanelTranslucent}
	s.AdoptAppearance(theme.NewAppearance(opts))
	s.Dark = false
	newGalleryTester(t, s.View, 900, 600)
	opts.Mode = theme.AppearanceLight
	if got := s.Appearance.Options; got != opts {
		t.Fatalf("adopted %+v, want %+v", got, opts)
	}
}

func TestGalleryShellSurfacesFollowSemanticPresetTokens(t *testing.T) {
	cases := []struct {
		name string
		opts theme.AppearanceOptions
	}{
		{"light-paper-slate", theme.AppearanceOptions{Mode: theme.AppearanceLight, LightPreset: theme.PresetPaperSlate}},
		{"light-mist-slate", theme.AppearanceOptions{Mode: theme.AppearanceLight, LightPreset: theme.PresetMistSlate}},
		{"dark-quiet-noir", theme.AppearanceOptions{Mode: theme.AppearanceDark, DarkPreset: theme.PresetQuietNoir}},
		{"dark-midnight-slate", theme.AppearanceOptions{Mode: theme.AppearanceDark, DarkPreset: theme.PresetMidnightSlate}},
		{"black-oled", theme.AppearanceOptions{Mode: theme.AppearanceBlack}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			app := theme.NewAppearance(tc.opts)
			s.AdoptAppearance(app)
			tok := app.Tokens()
			s.RestoreBrowserLocation("#components?q=DesignFoundation-01")
			tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()

			toRGBA := func(c style.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A} }
			// Top-right toolbar sits on Surface.Canvas.
			if got := tt.Image().RGBAAt(1278, 2); got != toRGBA(tok.Surface.Canvas) {
				t.Errorf("canvas pixel = %v, want %v", got, toRGBA(tok.Surface.Canvas))
			}
			// Left sidebar sits on navigationBackground (Light=Subtle, Dark=Inset, Black=Canvas).
			wantSidebar := tok.Surface.Subtle
			switch tok.Mode {
			case theme.AppearanceBlack:
				wantSidebar = tok.Surface.Canvas
			case theme.AppearanceDark:
				wantSidebar = tok.Surface.Inset
			}
			if got := tt.Image().RGBAAt(8, 860); got != toRGBA(wantSidebar) {
				t.Errorf("sidebar pixel = %v, want %v", got, toRGBA(wantSidebar))
			}
			// Catalog card backing sits on browserCatalogSurface (Light=Raised, Dark=Subtle, Black=Canvas).
			wantCard := tok.Surface.Raised
			switch tok.Mode {
			case theme.AppearanceBlack:
				wantCard = tok.Surface.Canvas
			case theme.AppearanceDark:
				wantCard = tok.Surface.Subtle
			}
			entry, _ := LookupCatalogCode("DesignFoundation-01")
			var cardRect ui.Rect
			if h := s.Browser.CatalogCardHandles[entry.Code]; h != nil {
				cardRect = h.card.Bounds()
			}
			if cardRect.W <= 0 || cardRect.H <= 0 {
				t.Fatalf("missing catalog card bounds: %+v", cardRect)
			}
			if got := tt.Image().RGBAAt(int(cardRect.X+4), int(cardRect.Y+4)); got != toRGBA(wantCard) {
				t.Errorf("catalog card pixel = %v, want %v", got, toRGBA(wantCard))
			}
		})
	}
}

func TestAppearanceSettingsSingleNotificationOnTooltipDelayAndReset(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Appearance-02")
	tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	var settingsWrites int
	s.window.settings = ui.NewSignalFunc(s.window.settings.Peek(), func(a, b *appearance.SettingsValue) bool {
		settingsWrites++
		return *a == *b
	})

	s.setTooltipDelay(300 * time.Millisecond)
	if settingsWrites != 1 {
		t.Fatalf("setTooltipDelay published settings %d times, want 1", settingsWrites)
	}
	if s.Appearance.Theme.TooltipDelay != 300*time.Millisecond || s.window.settings.Peek().TooltipDelay != 300*time.Millisecond {
		t.Fatalf("setTooltipDelay did not apply 300ms: theme=%v settings=%v", s.Appearance.Theme.TooltipDelay, s.window.settings.Peek().TooltipDelay)
	}

	s.setCodeStyle(codeblock.CodeStyleGitHub)
	s.setReadingWidth("wide")
	s.setZoom(1.25)
	settingsWrites = 0
	s.resetAllAppearanceSettings()
	if settingsWrites != 1 {
		t.Fatalf("resetAllAppearanceSettings published settings %d times, want 1", settingsWrites)
	}
	if s.codeStyle != codeblock.CodeStyleAuto || s.effectiveReadingWidth() != "regular" || s.tooltipDelay != 0 || s.effectiveZoom() != 1 {
		t.Fatalf("resetAllAppearanceSettings left stale values: code=%v rw=%q delay=%v zoom=%v",
			s.codeStyle, s.effectiveReadingWidth(), s.tooltipDelay, s.effectiveZoom())
	}

	// Nil-appearance fallback still publishes once.
	saved := s.Appearance
	s.Appearance = nil
	settingsWrites = 0
	s.setTooltipDelay(500 * time.Millisecond)
	s.Appearance = saved
	if settingsWrites != 1 || s.tooltipDelay != 500*time.Millisecond {
		t.Fatalf("nil-appearance setTooltipDelay writes=%d delay=%v, want 1 and 500ms", settingsWrites, s.tooltipDelay)
	}
}

func TestStandaloneAppearanceSegmentsAvoidRedundantOuterRemake(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = false
	s.Mode = "catalog"
	tt := newGalleryTester(t, s.View, 1400, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	assertSingleInnerRemake := func(dir string, before int) {
		t.Helper()
		remade := 0
		sawAppearance := false
		for _, r := range tt.Remakes()[before:] {
			if strings.Contains(r.At, "/showcase.go:") && r.Remade() {
				t.Fatalf("crossing appearanceTextWidth %s remade redundant outer showcase DynamicOn: %+v", dir, r)
			}
			if r.Remade() {
				remade += max(r.Runs, 1)
				if strings.Contains(r.At, "/appearance.go:") && r.Inside == "" {
					sawAppearance = true
				}
			}
		}
		if remade != 1 || !sawAppearance {
			t.Fatalf("crossing appearanceTextWidth %s triggered %d remakes (sawAppearance=%v), want 1 in appearance.go: %+v",
				dir, remade, sawAppearance, tt.Remakes()[before:])
		}
	}

	oled, ok := tt.AccessByRole(ui.RoleRadio, "Pure Black OLED")
	if !ok {
		t.Fatal("missing Pure Black OLED segment in standalone toolbar")
	}
	tt.ClickAt(oled.Bounds.Center())
	tt.Frame()
	if theme.ModeOf(s.Appearance.Theme) != theme.AppearanceBlack {
		t.Fatalf("standalone click did not adopt OLED mode: %v", theme.ModeOf(s.Appearance.Theme))
	}

	before := len(tt.Remakes())
	tt.Resize(900, 900)
	tt.Frame()
	assertSingleInnerRemake("downward", before)

	light, ok := tt.AccessByRole(ui.RoleRadio, "Moon bright")
	if !ok {
		t.Fatal("missing compact Moon bright segment after resize")
	}
	tt.ClickAt(light.Bounds.Center())
	tt.Frame()
	if theme.ModeOf(s.Appearance.Theme) != theme.AppearanceLight {
		t.Fatalf("compact standalone click did not adopt Light mode: %v", theme.ModeOf(s.Appearance.Theme))
	}

	before = len(tt.Remakes())
	tt.Resize(1400, 900)
	tt.Frame()
	assertSingleInnerRemake("upward", before)
	if light, ok := tt.AccessByRole(ui.RoleRadio, "Moon bright"); !ok || !light.Checked {
		t.Fatalf("Moon bright segment lost selection after resize back: ok=%v node=%+v", ok, light)
	}
}
