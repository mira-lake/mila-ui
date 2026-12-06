package radiocard_test

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRadioCardsNativeSelectionIdentityAndDisabled(t *testing.T) {
	selected := "b"
	changes := []string{}
	options := []radiocard.RadioCardOption{
		{ID: "a", Label: "First", Description: "Long description", Icon: icons.Sun()},
		{ID: "b", Label: "Second", Meta: "Recommended"},
		{ID: "c", Label: "Blocked", DisabledReason: "Not available here"},
		{ID: "d", Label: "Last"},
	}
	disabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
			ui.Button(c, "Before")
			c.Key("cards")
			radiocard.RadioCards(c, &selected, options, radiocard.RadioCardsOptions{Label: "Plan", Disabled: disabled, OnChange: func(id string) { changes = append(changes, id) }})
			ui.Button(c, "After")
		})
	}, 720, 700)
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, "Plan"); !ok {
		t.Fatal("missing named native radio group")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Second") {
		t.Fatal("Tab did not enter selected item")
	}
	tt.Key(0, ui.KeyRight)
	if selected != "d" || !tt.Focused("Last") {
		t.Fatalf("arrow did not skip disabled: %s", selected)
	}
	tt.Key(0, ui.KeyHome)
	if selected != "a" || !tt.Focused("First") {
		t.Fatal("Home did not select first")
	}
	tt.Key(0, ui.KeyEnd)
	if selected != "d" {
		t.Fatal("End did not select last")
	}
	before := len(changes)
	if err := tt.Click("Last"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if len(changes) != before {
		t.Fatal("same selection or rebuild emitted callback")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("group has more than one Tab stop")
	}
	if err := tt.Click("Blocked"); err != nil {
		t.Fatal(err)
	}
	if selected != "d" {
		t.Fatal("blocked card selected")
	}
	if !tt.HasText("Not available here") {
		t.Fatal("disabled reason hidden")
	}
	// Reordering retains native identity/focus by original ID.
	if err := tt.Click("Second"); err != nil {
		t.Fatal(err)
	}
	options[0], options[1] = options[1], options[0]
	tt.Frame()
	if selected != "b" || !tt.Focused("Second") {
		t.Fatal("reorder changed original selection/focus")
	}
	// Host values stay intact through missing/disabled options and group changes.
	selected = "missing"
	tt.Frame()
	if selected != "missing" {
		t.Fatal("unknown ID auto-selected a replacement")
	}
	selected = "c"
	tt.Frame()
	if selected != "c" {
		t.Fatal("disabled current ID erased")
	}
	disabled = true
	tt.Frame()
	before = len(changes)
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	if selected != "c" || len(changes) != before {
		t.Fatal("disabled group accepted input")
	}
	disabled = false
	selected = ""
	tt.Frame()
	if selected != "" {
		t.Fatal("empty selection overwritten")
	}
}

func TestRadioCardsParentWidthLongContentAndSemantics(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{210, 390, 780} {
			for _, layout := range []radiocard.RadioCardsLayout{radiocard.RadioCardsGrid, radiocard.RadioCardsList} {
				t.Run(fmt.Sprint(dark, width, layout), func(t *testing.T) {
					selected := "a"
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(dark))
						ui.Column(c).Width(float32(width)).Padding(12).Children(func() {
							radiocard.RadioCards(c, &selected, []radiocard.RadioCardOption{
								{ID: "a", Label: "非常长的中文选项名称需要自然换行", Description: "这是足够长的说明，用来检查实际父容器宽度与文字换行。", Meta: "附加说明可以换行"},
								{ID: "b", Label: "Other", DisabledReason: "当前区域不可用"},
							}, radiocard.RadioCardsOptions{Label: "Sizing", Layout: layout})
						})
					}, 1000, 900)
					first, ok := tt.AccessByRole(ui.RoleRadio, "非常长的中文选项名称需要自然换行")
					if !ok {
						t.Fatal("missing native radio")
					}
					second, ok := tt.AccessByRole(ui.RoleRadio, "Other")
					if !ok {
						t.Fatal("missing disabled native radio")
					}
					for _, b := range []ui.Rect{first.Bounds, second.Bounds} {
						if b.X < 12 || b.X+b.W > float32(width)-11 || b.W <= 0 {
							t.Fatalf("card outside actual parent: %+v width %d", b, width)
						}
					}
					if width == 210 && second.Bounds.Y <= first.Bounds.Y {
						t.Fatal("narrow grid failed to wrap")
					}
				})
			}
		}
	}
}

func TestAppearanceCardsDirectBindingAndHostAdoption(t *testing.T) {
	mode := theme.AppearanceDark
	calls := 0
	adopted := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(adopted.Theme)
		ui.Column(c).Fill().Padding(20).Children(func() {
			radiocard.AppearanceCards(c, &mode, radiocard.AppearanceCardsOptions{
				Label: "Appearance", LightLabel: "Light", DarkLabel: "Dark", BlackLabel: "Black",
				OnChange: func(value theme.AppearanceMode) {
					calls++
					adopted = theme.NewAppearance(theme.AppearanceOptions{Mode: value})
				},
			})
		})
	}, 720, 400)
	if calls != 0 {
		t.Fatal("render caused adoption")
	}
	if err := tt.Click("Light"); err != nil {
		t.Fatal(err)
	}
	if mode != theme.AppearanceLight || adopted.Theme.Dark || calls != 1 {
		t.Fatal("direct named-string binding or adoption failed")
	}
	tt.Key(0, ui.KeyEnd)
	if mode != theme.AppearanceBlack || adopted.Theme.Background != ui.Hex("#000000") || calls != 2 {
		t.Fatal("black mode did not adopt")
	}
	tt.Frame()
	tt.Frame()
	if calls != 2 {
		t.Fatal("adoption repeated during rendering")
	}
	selFace := adopted.Tokens().Selection.Surface
	wantSelected := color.RGBA{R: selFace.R, G: selFace.G, B: selFace.B, A: 255}
	for _, tc := range []struct {
		label string
		want  color.RGBA
	}{
		{"Black", wantSelected},
		{"Dark", color.RGBA{A: 255}},
	} {
		row, ok := tt.AccessByRole(ui.RoleRadio, tc.label)
		if !ok {
			t.Fatalf("missing appearance option %q", tc.label)
		}
		b := row.Bounds
		x, y := int(b.X+b.W/2), int(b.Y+8)
		if face := tt.Image().RGBAAt(x, y); face != tc.want {
			t.Errorf("option %q interior = %v, want %v", tc.label, face, tc.want)
		}
	}
}

func TestRadioCardsRejectsNonFiniteGeometryOptions(t *testing.T) {
	measure := func(minWidth, descSize float32) (ui.Rect, ui.Rect) {
		selected := "a"
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Width(420).Padding(16).Children(func() {
				radiocard.RadioCards(c, &selected, []radiocard.RadioCardOption{
					{ID: "a", Label: "Alpha", Description: "First description line"},
					{ID: "b", Label: "Beta", Description: "Second description line"},
				}, radiocard.RadioCardsOptions{
					Label:           "Choices",
					MinCardWidth:    minWidth,
					DescriptionSize: descSize,
					ReduceMotion:    true,
				})
			})
		}, 460, 260)
		a, okA := tt.AccessByRole(ui.RoleRadio, "Alpha")
		b, okB := tt.AccessByRole(ui.RoleRadio, "Beta")
		if !okA || !okB {
			t.Fatalf("missing radio cards: okA=%t okB=%t", okA, okB)
		}
		return a.Bounds, b.Bounds
	}
	wantA, wantB := measure(0, 0)
	if wantA.W <= 0 || wantA.H <= 0 || wantB.W <= 0 || wantB.H <= 0 {
		t.Fatalf("degenerate default bounds: %+v %+v", wantA, wantB)
	}
	badVals := []float32{
		float32(math.NaN()),
		float32(math.Inf(1)),
		float32(math.Inf(-1)),
		0,
		-10,
	}
	for _, bad := range badVals {
		t.Run(fmt.Sprintf("MinCardWidth=%v", bad), func(t *testing.T) {
			gotA, gotB := measure(bad, 0)
			if gotA != wantA || gotB != wantB {
				t.Fatalf("MinCardWidth=%v produced (%+v, %+v), want default (%+v, %+v)", bad, gotA, gotB, wantA, wantB)
			}
		})
		t.Run(fmt.Sprintf("DescriptionSize=%v", bad), func(t *testing.T) {
			gotA, gotB := measure(0, bad)
			if gotA != wantA || gotB != wantB {
				t.Fatalf("DescriptionSize=%v produced (%+v, %+v), want default (%+v, %+v)", bad, gotA, gotB, wantA, wantB)
			}
		})
	}
}

func TestQueuedReleaseAfterGroupDisabled(t *testing.T) {
	selected, disabled, changes := "a", false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		radiocard.RadioCards(c, &selected, []radiocard.RadioCardOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, radiocard.RadioCardsOptions{Disabled: disabled, OnChange: func(string) { changes++ }})
	}, 500, 200)
	beta, ok := tt.AccessByRole(ui.RoleRadio, "Beta")
	if !ok {
		t.Fatal("missing Beta")
	}
	b := beta.Bounds
	x, y := b.X+b.W/2, b.Y+b.H/2
	tt.Press(x, y)
	disabled = true
	tt.Release(x, y)
	if selected != "a" || changes != 0 {
		t.Fatalf("disabled release selected %q, callbacks %d", selected, changes)
	}
}

func TestQueuedReleaseAfterAncestorDisabled(t *testing.T) {
	selected, disabled, changes := "a", false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Disabled(disabled).Children(func() {
			radiocard.RadioCards(c, &selected, []radiocard.RadioCardOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, radiocard.RadioCardsOptions{OnChange: func(string) { changes++ }})
		})
	}, 500, 200)
	beta, ok := tt.AccessByRole(ui.RoleRadio, "Beta")
	if !ok {
		t.Fatal("missing Beta")
	}
	b := beta.Bounds
	x, y := b.X+b.W/2, b.Y+b.H/2
	tt.Press(x, y)
	disabled = true
	tt.Release(x, y)
	if selected != "a" || changes != 0 {
		t.Fatalf("disabled release selected %q, callbacks %d", selected, changes)
	}
}

func TestRadioCardsCompactMode(t *testing.T) {
	options := []radiocard.RadioCardOption{
		{ID: "moon", Label: "Moon"},
		{ID: "slate", Label: "Paper Slate"},
		{ID: "mist", Label: "Mist Slate"},
		{ID: "ink", Label: "Paper Ink"},
	}
	measure := func(compact bool) (float32, string, []string) {
		selected := "moon"
		var changes []string
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			c.Key("preset-cards")
			radiocard.RadioCards(c, &selected, options, radiocard.RadioCardsOptions{
				Label:        "Theme preset",
				Compact:      compact,
				MinCardWidth: 140,
				ReduceMotion: true,
				Preview: func(c *ui.Context, _ string) {
					ui.Box(c).FillWidth().Height(40)
				},
				OnChange: func(id string) { changes = append(changes, id) },
			})
		}, 720, 240)
		first, ok := tt.AccessByRole(ui.RoleRadio, "Moon")
		if !ok {
			t.Fatalf("compact=%v: missing Moon radio", compact)
		}
		if err := tt.Click("Paper Slate"); err != nil {
			t.Fatalf("compact=%v: click Paper Slate: %v", compact, err)
		}
		tt.Key(0, ui.KeyRight)
		return first.Bounds.H, selected, changes
	}
	stdH, _, _ := measure(false)
	cmpH, selected, changes := measure(true)
	if !(cmpH < stdH) {
		t.Fatalf("compact card height %.1f should be smaller than standard %.1f", cmpH, stdH)
	}
	if selected != "mist" || len(changes) != 2 || changes[0] != "slate" || changes[1] != "mist" {
		t.Fatalf("compact selection/changes = %q / %v, want mist / [slate mist]", selected, changes)
	}
}
