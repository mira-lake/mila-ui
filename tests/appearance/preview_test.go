package appearance_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func assertPixel(t *testing.T, tt *testkit.Harness, pt ui.Point, want s.Color) {
	t.Helper()
	got := tt.Image().RGBAAt(int(pt.X), int(pt.Y))
	if got.R != want.R || got.G != want.G || got.B != want.B || got.A != want.A {
		t.Fatalf("pixel at %+v = %v, want %v", pt, got, want)
	}
}

func TestWorkbenchFollowsLocalValueWithoutAdoptingIt(t *testing.T) {
	v := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	hidden := ui.NewSignal(false)
	policy := ui.NewSignal(motion.Policy{})
	width := ui.NewSignal(appearance.ReadingWidthRegular)
	st := appearance.ThemePickerState{PreviewExpanded: ui.NewSignal(true)}
	var ctx *ui.Context
	tt := testkit.New(t, func() {
		ctx = ui.Current()
		ui.DynamicOn(hidden.Get, func(hide bool) {
			appearance.ThemePicker(&st, v, appearance.ThemePickerOptions{
				Motion:       policy.Get,
				ReadingWidth: width.Get,
				HidePreview:  hide,
				OnChange:     v.Set,
			})
		})
	}, testkit.WithMode(theme.AppearanceLight), testkit.WithSize(840, 960), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SettleMotion(time.Second)
	for _, next := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceLight, Accent: s.Hex("#a04842"), Radius: theme.RadiusSoft},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		v.Set(next)
		tt.Frame()
		btn := tt.MustAccessByRole(ui.RoleButton, "Primary")
		if btn.Offscreen {
			t.Fatalf("preview clipped for %v: %v", next, btn.Bounds)
		}
		assertPixel(t, tt, ui.Point{X: btn.Bounds.X + 5, Y: center(btn.Bounds).Y}, theme.ResolveOptions(next, false).Action.Primary)
		if tt.Tokens().Peek().Mode != theme.AppearanceLight {
			t.Fatal("local preview replaced the window appearance")
		}
	}
	checkLabels := func(sidebar, tool string) {
		t.Helper()
		typ := theme.ResolveOptions(v.Peek(), false).Typography
		measure := func(label string, attr s.Attr) ui.Rect {
			t.Helper()
			r := tt.MustFind(label)
			want := ctx.ShapeText(label, attr, 0).Width
			if r.W+.5 < want {
				t.Fatalf("%q truncated at %+v, needs %v", label, r, want)
			}
			return r
		}
		measure(sidebar, s.Of(s.Font(typ.UIFont), s.FontSize(typ.Micro), s.FontWeight(s.Semibold)))
		measure("18ms", s.Of(s.Font(typ.MonoFont), s.FontSize(typ.Micro)))
		name := measure(tool, s.Of(s.Font(typ.UIFont), s.FontSize(typ.Label), s.FontWeight(s.Semibold)))
		disc := tt.MustAccessByRole(ui.RoleDisclosure, tool)
		if disc.Offscreen || disc.Expanded {
			t.Fatalf("sample disclosure %q initial state = offscreen:%v expanded:%v", tool, disc.Offscreen, disc.Expanded)
		}
		tt.ClickRect(name)
		tt.SettleMotion(time.Second)
		if !tt.MustAccessByRole(ui.RoleDisclosure, tool).Expanded {
			t.Fatalf("sample disclosure %q did not report expanded state", tool)
		}
		if !tt.HasText("ui/theme/layout.go") {
			t.Fatal("expanding the sample did not reveal the file path")
		}
		tt.ClickRect(name)
		tt.SettleMotion(time.Second)
		if tt.MustAccessByRole(ui.RoleDisclosure, tool).Expanded {
			t.Fatalf("sample disclosure %q did not collapse back", tool)
		}
	}
	checkLabels("Home", "Scan")
	old := v.Peek()
	v.Set(theme.AppearanceOptions{Mode: theme.AppearanceDark, Typography: theme.TypographyOptions{BaseSize: 16}})
	tt.Resize(600, 1450)
	tt.SettleMotion(time.Second)
	checkLabels("Home", "Scan")
	tt.SetLocale("zh-Hans")
	tt.SettleMotion(time.Second)
	checkLabels("主页", "检索")
	tt.SetLocale("en")
	v.Set(old)
	tt.Resize(840, 960)
	tt.SettleMotion(time.Second)
	width.Set(appearance.ReadingWidthWide)
	policy.Set(motion.Policy{MaxFPS: motion.FPS30})
	tt.Frame()
	if !tt.HasText("960 / 960") || !tt.HasText("30 FPS") {
		t.Fatal("preview badges did not follow their sources")
	}
	tt.Resize(440, 1450)
	tt.SettleMotion(time.Second)
	if r := tt.MustFind("960 / 960"); r.X < 0 || r.X+r.W > 440 || r.Y < tt.MustFind("Primary").Y {
		t.Fatalf("narrow preview did not stack: %+v", r)
	}
	hidden.Set(true)
	tt.Frame()
	if tt.HasText("Live preview") || tt.HasText("Scan") {
		t.Fatal("hidden preview still present")
	}
	hidden.Set(false)
	tt.Frame()
	if !tt.HasText("Scan") || !st.PreviewExpanded.Peek() {
		t.Fatal("preview preference lost")
	}
}

func TestSwatchResolvesActiveNativeColor(t *testing.T) {
	native := ui.NewSignal(theme.Theme(false))
	val := ui.NewSignal(appearance.SettingsValue{})
	tt := testkit.New(t, func() {
		ui.Themed(native).Style(s.Width(s.Fill)).Children(func() {
			appearance.SettingsPanel(nil, val, appearance.SettingsOptions{
				HidePreview: true,
				Accents: func() []appearance.AccentChoice {
					return []appearance.AccentChoice{{ID: "active", Label: "Active", Color: s.Palette.Accent}}
				},
				OnThemeChange: acceptTheme(val),
			})
		})
	}, testkit.WithSize(850, 2400), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	for _, col := range []s.Color{s.Hex("#b25a43"), s.Hex("#4478bb"), s.Hex("#b25a43")} {
		next := theme.Theme(true)
		next.Accent = col
		native.Set(next)
		tt.Frame()
		swatch := tt.MustAccessByRole(ui.RoleToggleButton, "Primary accent · Active")
		assertPixel(t, tt, center(swatch.Bounds), col)
	}
	clickRole(t, tt, ui.RoleToggleButton, "Primary accent · Active")
	if val.Peek().Theme.Accent != s.Palette.Accent {
		t.Fatal("symbolic selection was flattened")
	}
}

func TestModeMiniatureTracksDirection(t *testing.T) {
	v := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := testkit.New(t, func() {
		appearance.ThemePicker(nil, v, appearance.ThemePickerOptions{HidePreview: true})
	}, testkit.WithSize(840, 760), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tokens := theme.Resolve(theme.AppearanceLight, false)
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft, ui.LeftToRight} {
		tt.SetDirection(dir)
		tt.Frame()
		r := tt.MustAccessByRole(ui.RoleRadio, "Moon bright").Bounds
		start, end := r.X+22, r.X+r.W-22
		if dir == ui.RightToLeft {
			start, end = end, start
		}
		assertPixel(t, tt, ui.Point{X: start, Y: r.Y + 82}, tokens.Surface.Base)
		assertPixel(t, tt, ui.Point{X: end, Y: r.Y + 82}, tokens.Surface.Canvas)
	}
}

func TestThemePickerSourceRetirementAndKeyboard(t *testing.T) {
	light := theme.AppearanceOptions{Mode: theme.AppearanceLight}
	a, b := ui.NewSignal(light), ui.NewSignal(light)
	source := ui.NewSignal(a)
	changes := 0
	tt := testkit.New(t, func() {
		ui.DynamicOn(source.Get, func(src *ui.Signal[theme.AppearanceOptions]) {
			var reader ui.Reader[theme.AppearanceOptions]
			if src != nil {
				reader = src
			}
			appearance.ThemePicker(nil, reader, appearance.ThemePickerOptions{
				OnChange: func(v theme.AppearanceOptions) {
					changes++
					if src != nil {
						src.Set(v)
					}
				},
			})
		})
	}, testkit.WithSize(816, 760), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	pt := center(tt.MustAccessByRole(ui.RoleRadio, "Moon dark").Bounds)
	tt.Press(pt, 0)
	source.Set(b)
	tt.Release(pt)
	if changes != 0 || b.Peek() != light {
		t.Fatal("press transferred to new picker")
	}
	tt.MustFocus("Moon bright")
	tt.Key(0, ui.KeyRight)
	if changes != 1 || b.Peek().Mode != theme.AppearanceDark || a.Peek() != light || !tt.MustAccessByRole(ui.RoleRadio, "Moon dark").Focused {
		t.Fatal("arrow navigation lost selection or focus")
	}
	tt.SetLocale("zh-Hans")
	if !tt.MustAccessByRole(ui.RoleRadio, "月之暗面").Focused {
		t.Fatal("language switch lost keyboard focus")
	}
	tt.SetLocale("en")
	tt.AssertBudget("tint only", testkit.Budget{Made: testkit.Zero}, func() {
		next := b.Peek()
		next.Tint = theme.TintPercent(70)
		b.Set(next)
		tt.Frame()
	})
	source.Set(nil)
	tt.Frame()
	if !tt.MustAccessByRole(ui.RoleRadio, "Moon dark").Disabled {
		t.Fatal("nil source should disable editing")
	}
	source.Set(a)
	tt.Frame()
	if !tt.MustAccessByRole(ui.RoleRadio, "Moon bright").Checked {
		t.Fatal("wrong restored selection")
	}
}

func TestPanelGuardedActionsAndKeyboardPreview(t *testing.T) {
	v := ui.NewSignal(appearance.SettingsValue{Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark, Radius: theme.RadiusSoft}})
	st := appearance.NewSettingsState()
	chained, ancestor := ui.NewSignal(false), ui.NewSignal(false)
	calls := 0
	tt := testkit.New(t, func() {
		ui.Column().Disabled(ancestor).Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
			appearance.SettingsPanel(&st, v, appearance.SettingsOptions{
				ViewportHeight: 750,
				OnThemeChange:  func(theme.AppearanceOptions) { calls++ },
				OnResetAll:     func() { calls++ },
			}).Disabled(chained)
		})
	}, testkit.WithSize(840, 1000), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	ptA := center(tt.MustAccessByRole(ui.RoleButton, "Show").Bounds)
	ptB := center(tt.MustAccessByRole(ui.RoleButton, "Restore defaults").Bounds)
	for _, btn := range []int{1, 2} {
		tt.Press(ptA, 0)
		tt.PressButton(ptB, btn, 1)
		tt.Release(ptB)
		tt.ReleaseButton(ptB, btn)
		if calls != 0 || st.PreviewExpanded.Peek() {
			t.Fatalf("button %d stole primary activation", btn)
		}
	}
	for _, dis := range []*ui.Signal[bool]{chained, ancestor} {
		tt.Press(ptB, 0)
		dis.Set(true)
		tt.Release(ptB)
		if calls != 0 {
			t.Fatal("late disable allowed reset")
		}
		tt.Frame()
		if !tt.MustAccessByRole(ui.RoleRadio, "Moon dark").Disabled {
			t.Fatal("inherited disable did not disable controls")
		}
		dis.Set(false)
		tt.Frame()
	}
	tt.MustFocus("Show")
	tt.Key(0, ui.KeySpace)
	tt.SettleMotion(time.Second)
	if !st.PreviewExpanded.Peek() || !tt.Focused("Hide") {
		t.Fatal("preview expand lost focus")
	}
	tt.Key(0, ui.KeyEnter)
	tt.SettleMotion(time.Second)
	if st.PreviewExpanded.Peek() || !tt.Focused("Show") {
		t.Fatal("preview collapse lost focus")
	}
}

func TestModeMiniatureTracksLiveSymbolicAccent(t *testing.T) {
	native := ui.NewSignal(theme.Theme(false))
	val := ui.NewSignal(theme.AppearanceOptions{
		Mode:   theme.AppearanceLight,
		Accent: s.Palette.Accent,
	})
	tt := testkit.New(t, func() {
		ui.Themed(native).Style(s.Width(s.Fill)).Children(func() {
			appearance.ThemePicker(nil, val, appearance.ThemePickerOptions{HidePreview: true})
		})
	}, testkit.WithSize(840, 760), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	containsColor := func(r ui.Rect, want s.Color) bool {
		img := tt.Image()
		x0, y0 := max(0, int(r.X)), max(0, int(r.Y))
		x1, y1 := min(img.Bounds().Max.X, int(r.X+r.W)), min(img.Bounds().Max.Y, int(r.Y+r.H))
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				p := img.RGBAAt(x, y)
				if p.R == want.R && p.G == want.G && p.B == want.B && p.A == want.A {
					return true
				}
			}
		}
		return false
	}

	for _, col := range []s.Color{s.Hex("#b25a43"), s.Hex("#4478bb"), s.Hex("#2f855a")} {
		next := theme.Theme(false)
		next.Accent = col
		native.Set(next)
		tt.Frame()
		resolved := theme.ResolveOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight, Accent: col}, false)
		card := tt.MustAccessByRole(ui.RoleRadio, "Moon bright").Bounds
		if !containsColor(card, resolved.Action.Primary) {
			t.Fatalf("mode miniature did not reflect live symbolic accent %v (want Action.Primary %v)", col, resolved.Action.Primary)
		}
	}
}
