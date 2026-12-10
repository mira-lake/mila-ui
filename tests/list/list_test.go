package list_test

import (
	"fmt"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSelectionActivationAndIndependentActions(t *testing.T) {
	var state list.State
	selected, activated, actions := "a", []string{}, 0
	items := []list.Item{{ID: "a", Title: "Alpha", Context: "collection/alpha"}, {ID: "b", Title: "Beta", Context: "collection/beta"}, {ID: "c", Title: "Unavailable", Disabled: true}}
	tt := ui.NewTester(func(c *ui.Context) {
		items[1].Actions = func() {
			button.IconButton(c, "Pin Beta", icons.Pin(), button.Style{Size: button.Small}).OnClick(func() { actions++ })
		}
		list.List(c, &state, items, list.Options{Label: "Records", SelectedID: selected, OnSelect: func(id string) { selected = id }, OnActivate: func(id string) { activated = append(activated, id) }}).Width(330)
	}, 350, 180)
	// Click the row's context area, outside the title button.
	r, ok := tt.Find("collection/alpha")
	if !ok {
		t.Fatal("missing context")
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	tt.Key(0, ui.KeyDown)
	if selected != "b" || len(activated) != 0 {
		t.Fatalf("native navigation: %s %v", selected, activated)
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(activated, []string{"b"}) {
		t.Fatalf("Enter: %v", activated)
	}
	if err := tt.Click("Pin Beta"); err != nil {
		t.Fatal(err)
	}
	if actions != 1 || selected != "b" || len(activated) != 1 {
		t.Fatal("action leaked into selection or activation")
	}
	title, ok := tt.AccessByRole(ui.RoleButton, "Alpha")
	if !ok {
		t.Fatal("missing title button")
	}
	tt.ClickAt(title.Bounds.X+title.Bounds.W/2, title.Bounds.Y+title.Bounds.H/2)
	if selected != "b" || !slices.Equal(activated, []string{"b", "a"}) {
		t.Fatalf("title click: %s %v", selected, activated)
	}
	if err := tt.Click("Unavailable"); err != nil {
		t.Fatal(err)
	}
	if len(activated) != 2 {
		t.Fatal("disabled title activated")
	}
	// Inspection may select a disabled item, but submission cannot activate it.
	row, _ := tt.AccessByRole(ui.RoleListItem, "Beta")
	tt.ClickAt(row.Bounds.X+row.Bounds.W-36, row.Bounds.Y+row.Bounds.H/2)
	tt.Key(0, ui.KeyDown)
	if selected != "c" {
		t.Fatal("disabled object cannot be inspected")
	}
	tt.Key(0, ui.KeyEnter)
	if len(activated) != 2 {
		t.Fatal("disabled native submission activated")
	}
}

func TestControlledSelectionAndRetainedActionFocus(t *testing.T) {
	var state list.State
	selected := "a"
	items := []list.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}
	tt := ui.NewTester(func(c *ui.Context) {
		for i := range items {
			label := "Action " + items[i].Title
			items[i].Actions = func() { button.IconButton(c, label, icons.Pin(), button.Style{Size: button.Small}) }
		}
		list.List(c, &state, items, list.Options{Label: "Items", SelectedID: selected, OnSelect: func(id string) { selected = id }}).Width(300)
	}, 320, 100)
	if err := tt.Click("Action Alpha"); err != nil {
		t.Fatal(err)
	}
	slices.Reverse(items)
	selected = "b" // New ID occupies the same numeric index after the sort.
	tt.Frame()
	a, ok := tt.AccessByRole(ui.RoleListItem, "Beta")
	if !ok || !a.Selected {
		t.Fatalf("caller selection did not win over old native index: %+v", a)
	}
	if !tt.Focused("Action Alpha") {
		t.Fatal("original-key action focus lost after reorder")
	}
	tt.SetDirection(ui.RightToLeft)
	a, ok = tt.AccessByRole(ui.RoleButton, "Action Alpha")
	if !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > 300 {
		t.Fatalf("RTL action outside viewport: %+v", a)
	}
}

func TestShortTitleWinsSpaceBeforeContext(t *testing.T) {
	var state list.State
	var measured float32
	tt := ui.NewTester(func(c *ui.Context) {
		measured, _ = c.MeasureText(0, ui.Span{Text: "设计文档", Font: c.Theme().Font, Size: 13, Weight: 500})
		list.List(c, &state, []list.Item{{ID: "notes", Title: "设计文档", Context: "workspace/long-collection/reference", Time: "12m", Icon: icons.FileText()}}, list.Options{OnActivate: func(string) {}}).Width(274)
	}, 300, 60)
	a, ok := tt.AccessByRole(ui.RoleButton, "设计文档")
	if !ok || a.Bounds.W < measured {
		t.Fatalf("context took space from short title: title=%+v measured=%g", a, measured)
	}
	if !strings.Contains(a.Description, "workspace/long-collection/reference") {
		t.Fatal("hidden context was not exposed by the primary control")
	}
}

func TestTitleFocusSurvivesLeadingChanges(t *testing.T) {
	var state list.State
	items := []list.Item{{ID: "a", Title: "Alpha"}}
	timeline := false
	tt := ui.NewTester(func(c *ui.Context) {
		list.List(c, &state, items, list.Options{Timeline: timeline, OnActivate: func(string) {}}).Width(300)
	}, 320, 60)
	a, _ := tt.AccessByRole(ui.RoleButton, "Alpha")
	tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
	items[0].Icon = icons.FileText()
	tt.Frame()
	a, _ = tt.AccessByRole(ui.RoleButton, "Alpha")
	if !a.Focused {
		t.Fatal("adding leading icon lost title focus")
	}
	timeline = true
	tt.Frame()
	a, _ = tt.AccessByRole(ui.RoleButton, "Alpha")
	if !a.Focused {
		t.Fatal("timeline appearance lost title focus")
	}
	items[0].Icon = nil
	timeline = false
	tt.Frame()
	a, _ = tt.AccessByRole(ui.RoleButton, "Alpha")
	if !a.Focused {
		t.Fatal("removing leading decoration lost title focus")
	}
}

func TestStableIdentityWindowRemovalAndOwners(t *testing.T) {
	var a, b list.State
	items := []list.Item{}
	for n := range 8 {
		items = append(items, list.Item{ID: fmt.Sprint(n), Title: fmt.Sprintf("Record %d", n)})
	}
	selected, expanded, show := "6", false, true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			c.Key("a")
			ui.Column(c).Hidden(!show).Children(func() {
				list.List(c, &a, items, list.Options{Label: "First", SelectedID: selected, Limit: 5, Expanded: expanded, MoreLabel: "More", LessLabel: "Less", OnExpandedChange: func(v bool) { expanded = v }, OnSelect: func(id string) { selected = id }}).Width(300).Height(160)
			})
			c.Key("b")
			list.List(c, &b, []list.Item{{ID: "0", Title: "Other owner"}}, list.Options{Label: "Second"}).Width(300)
		})
	}, 320, 240)
	if _, ok := tt.Find("Record 6"); ok {
		t.Fatal("window exposed hidden record")
	}
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	if !expanded {
		t.Fatal("more failed")
	}
	a.Reveal("6")
	tt.Frame()
	before, ok := tt.AccessByRole(ui.RoleListItem, "Record 6")
	if !ok {
		t.Fatal("reveal failed")
	}
	slices.Reverse(items)
	tt.Frame()
	a.Reveal("6")
	tt.Frame()
	after, ok := tt.AccessByRole(ui.RoleListItem, "Record 6")
	if !ok || !before.Selected || !after.Selected {
		t.Fatalf("identity lost on reorder: %+v %+v", before, after)
	}
	if selected != "6" {
		t.Fatal("sort rewrote caller selection")
	}
	show = false
	tt.Frame()
	tt.Frame()
	show = true
	tt.Frame()
	tt.Frame()
	items = slices.DeleteFunc(items, func(item list.Item) bool { return item.ID == "6" })
	tt.Frame()
	if selected != "6" {
		t.Fatal("removal silently rewrote caller data")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Record 6"); ok {
		t.Fatal("removed object remained actionable")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Other owner"); !ok {
		t.Fatal("second instance disturbed")
	}
}

func TestLayoutThemesLongTextAndDisabled(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{300, 640} {
			for _, timeline := range []bool{false, true} {
				t.Run(fmt.Sprintf("%t/%d/%t", dark, width, timeline), func(t *testing.T) {
					var state list.State
					calls := 0
					items := []list.Item{{ID: "long", Title: "为多语言阅读整理紧凑面板中的名称与上下文呈现方式 / Refine multilingual compact panel names", Context: "documents/very-long-collection/design/reference-notes.md", Time: "12 min", Icon: icons.FileText()}, {ID: "last", Title: "Summary", Time: "18 min"}}
					tt := ui.NewTester(func(c *ui.Context) {
						items[0].Actions = func() {
							button.IconButton(c, "Pin record", icons.Pin(), button.Style{Size: button.Small}).OnClick(func() { calls++ })
						}
						c.SetTheme(theme.Theme(dark))
						ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
							list.List(c, &state, items, list.Options{Label: "History", Timeline: timeline, OnActivate: func(string) { calls++ }}).Width(float32(width))
						})
					}, width, 100)
					a, ok := tt.AccessByRole(ui.RoleButton, "Pin record")
					if !ok || a.Bounds.X+a.Bounds.W > float32(width)+1 {
						t.Fatalf("action clipped: %+v", a)
					}
					name, ok := tt.AccessByRole(ui.RoleButton, items[0].Title)
					if !ok || name.Bounds.W < 70 || name.Bounds.X < 0 {
						t.Fatalf("title lost priority: %+v", name)
					}
					before := name.Bounds
					tt.Move(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
					name, _ = tt.AccessByRole(ui.RoleButton, items[0].Title)
					if name.Bounds != before {
						t.Fatal("hover shifted title")
					}
					if dir := os.Getenv("MILA_EVIDENCE"); dir != "" {
						if err := os.MkdirAll(dir, 0755); err != nil {
							t.Fatal(err)
						}
						f, err := os.Create(filepath.Join(dir, fmt.Sprintf("list-%d-dark-%t-timeline-%t.png", width, dark, timeline)))
						if err != nil {
							t.Fatal(err)
						}
						err = png.Encode(f, tt.Image())
						f.Close()
						if err != nil {
							t.Fatal(err)
						}
					}
					items[0].Disabled = true
					tt.Frame()
					if err := tt.Click("Pin record"); err != nil {
						t.Fatal(err)
					}
					if calls != 0 {
						t.Fatal("disabled action ran")
					}
					tt.Advance(time.Second)
					if tt.FramePending() {
						t.Fatal("static list kept scheduling frames")
					}
				})
			}
		}
	}
}

func TestEmptyAndWholeListDisabled(t *testing.T) {
	var state list.State
	items := []list.Item{}
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		list.List(c, &state, items, list.Options{Label: "Items", EmptyMessage: "Nothing loaded", Disabled: true, OnActivate: func(string) { calls++ }}).Width(300)
	}, 320, 100)
	if !tt.HasText("Nothing loaded") {
		t.Fatal("missing empty state")
	}
	items = []list.Item{{ID: "a", Title: "Alpha"}}
	tt.Frame()
	if err := tt.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 0 {
		t.Fatal("disabled list activated")
	}
}

func TestDefaultDisclosureCountsAndReadingEdge(t *testing.T) {
	var state list.State
	items := []list.Item{}
	for n := range 8 {
		items = append(items, list.Item{ID: fmt.Sprint(n), Title: fmt.Sprintf("Record %d", n)})
	}
	items[0].Icon = icons.FileText()
	expanded, disabled := false, false
	selected, activated := "", ""
	tt := ui.NewTester(func(c *ui.Context) {
		list.List(c, &state, items, list.Options{Limit: 5, Expanded: expanded, Disabled: disabled, OnExpandedChange: func(v bool) { expanded = v }, OnSelect: func(id string) { selected = id }, OnActivate: func(id string) { activated = id }}).Width(300)
	}, 320, 320)
	tt.SetLocale("en")
	a, ok := tt.AccessByRole(ui.RoleButton, "3 more")
	if !ok || a.Expanded {
		t.Fatalf("missing true hidden count: %+v", a)
	}
	first, _ := tt.AccessByRole(ui.RoleButton, "Record 0")
	second, _ := tt.AccessByRole(ui.RoleButton, "Record 1")
	if first.Bounds.X != second.Bounds.X || first.Bounds.X != 26 {
		t.Fatalf("mixed icons lost reading edge: %+v %+v", first, second)
	}
	if err := tt.Click("3 more"); err != nil {
		t.Fatal(err)
	}
	if !expanded || selected != "" || activated != "" {
		t.Fatal("disclosure leaked into row intent")
	}
	a, ok = tt.AccessByRole(ui.RoleButton, "Show less")
	if !ok || !a.Expanded {
		t.Fatal("missing expanded state")
	}
	if err := tt.Click("Show less"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if !expanded {
		t.Fatal("keyboard did not expand disclosure")
	}
	tt.Key(0, ui.KeySpace)
	if expanded {
		t.Fatal("keyboard did not collapse disclosure")
	}
	items = items[:7]
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "2 more"); !ok {
		t.Fatal("count stale after data update")
	}
	tt.SetLocale("zh-Hans")
	if _, ok := tt.AccessByRole(ui.RoleButton, "还有 2 项"); !ok {
		t.Fatal("missing localized hidden count")
	}
	items = items[:6]
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "还有 1 项"); !ok {
		t.Fatal("explicit limit was replaced by a count threshold")
	}
	disabled = true
	tt.Frame()
	if err := tt.Click("还有 1 项"); err != nil {
		t.Fatal(err)
	}
	if expanded {
		t.Fatal("disabled disclosure expanded")
	}
}

func TestSelectionSurfaceAndNestedThemeIsolation(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark}, {Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceDark, HighContrast: true}, {Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", options.Mode, options.HighContrast), func(t *testing.T) {
			var state list.State
			original, outer := theme.NewAppearance(options).Theme, theme.Theme(options.Mode == theme.AppearanceLight)
			tok := theme.TokensFor(original)
			selected := "a"
			scopeCorrect := true
			items := []list.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}
			tt := ui.NewTester(func(c *ui.Context) {
				items[0].Trailing = func() { scopeCorrect = scopeCorrect && c.Theme() == original; ui.Text(c, "Ready") }
				c.SetTheme(outer)
				ui.Themed(c, original).Width(300).Children(func() {
					list.List(c, &state, items, list.Options{Label: "Records", SelectedID: selected, OnSelect: func(id string) { selected = id }})
					scopeCorrect = scopeCorrect && c.Theme() == original
				})
				scopeCorrect = scopeCorrect && c.Theme() == outer
			}, 320, 90)
			tt.Move(315, 85)
			if !scopeCorrect {
				t.Fatal("list theme leaked into slots or surrounding appearance")
			}
			pixel := tt.Image().RGBAAt(220, 14)
			bg := ui.RGB(pixel.R, pixel.G, pixel.B)
			want := theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
			if max(absChannel(bg.R, want.R), absChannel(bg.G, want.G), absChannel(bg.B, want.B)) > 1 {
				t.Fatalf("selected surface = %v, want %v", bg, want)
			}
			if colorContrast(bg, tok.Selection.Text) < theme.ContrastNormalText {
				t.Fatalf("unreadable selected surface: %+v", bg)
			}
			if dir := os.Getenv("MILA_EVIDENCE"); dir != "" {
				saveListImage(t, tt, fmt.Sprintf("list-selected-%s-hc-%t", options.Mode, options.HighContrast))
			}
		})
	}
}

func absChannel(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }

func TestTimelineRailContinuityAndHollowMarker(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			var state list.State
			items := []list.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Unavailable", Disabled: true}, {ID: "c", Title: "Gamma"}}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				list.List(c, &state, items, list.Options{Timeline: true}).Width(300)
			}, 320, 110)
			tt.Move(315, 105)
			img := tt.Image()
			if img.RGBAAt(13, 24) != img.RGBAAt(13, 30) {
				t.Fatal("disabled item dimmed the continuous rail")
			}
			if img.RGBAAt(13, 42) != img.RGBAAt(20, 42) {
				t.Fatal("timeline marker is filled instead of hollow")
			}
			if dir := os.Getenv("MILA_EVIDENCE"); dir != "" {
				saveListImage(t, tt, fmt.Sprintf("timeline-disabled-dark-%t", dark))
			}
		})
	}
}

func TestAppearanceBlackBorderedAndDisabledHover(t *testing.T) {
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	var state list.State
	items := []list.Item{
		{ID: "a", Title: "Alpha", Context: "docs/alpha", Icon: icons.FileText()},
		{ID: "b", Title: "Beta", Context: "docs/beta", Icon: icons.Globe()},
		{ID: "c", Title: "Archived", Context: "docs/archive", Icon: icons.Package(), Disabled: true},
	}
	bordered, flush := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(black)
		ui.Column(c).Fill().Background(black.Background).Children(func() {
			list.List(c, &state, items, list.Options{
				Label: "Records", SelectedID: "a", Bordered: bordered, Flush: flush,
				Limit: 3, OnExpandedChange: func(bool) {}, OnActivate: func(string) {},
			}).Width(300)
		})
	}, 320, 140)
	first, ok := tt.AccessByRole(ui.RoleButton, "Alpha")
	if !ok || first.Bounds.X != 31 {
		t.Fatalf("bordered inset reading edge: %+v", first)
	}
	second, _ := tt.AccessByRole(ui.RoleListItem, "Beta")
	tt.Move(second.Bounds.X+second.Bounds.W/2, second.Bounds.Y+second.Bounds.H/2)
	img := tt.Image()
	// Selected row uses Selection.Surface while unselected hovered row remains pure OLED black (#000000).
	tok := theme.TokensFor(black)
	wantSelected := color.RGBA{R: tok.Selection.Surface.R, G: tok.Selection.Surface.G, B: tok.Selection.Surface.B, A: 255}
	if px := img.RGBAAt(240, int(first.Bounds.Y+first.Bounds.H/2)); px != wantSelected {
		t.Fatalf("OLED selected row interior = %+v, want %+v", px, wantSelected)
	}
	if px := img.RGBAAt(240, int(second.Bounds.Y+second.Bounds.H/2)); px.R != 0 || px.G != 0 || px.B != 0 {
		t.Fatalf("OLED unselected hovered row interior washed out: %+v", px)
	}
	// Disabled item must not acquire a hover outline in black or a hover fill in dark.
	third, _ := tt.AccessByRole(ui.RoleListItem, "Archived")
	tt.Move(315, 135)
	restBorder := tt.Image().RGBAAt(int(third.Bounds.X+third.Bounds.W/2), int(third.Bounds.Y))
	tt.Move(third.Bounds.X+third.Bounds.W/2, third.Bounds.Y+third.Bounds.H/2)
	hoverBorder := tt.Image().RGBAAt(int(third.Bounds.X+third.Bounds.W/2), int(third.Bounds.Y))
	if hoverBorder != restBorder {
		t.Fatalf("disabled item painted a black-mode hover outline: rest=%+v hover=%+v", restBorder, hoverBorder)
	}
	flush = true
	tt.Frame()
	flushed, _ := tt.AccessByRole(ui.RoleButton, "Alpha")
	if flushed.Bounds.X != 20 {
		t.Fatalf("flush did not override bordered container padding: %+v", flushed)
	}

	var darkState list.State
	darkTheme := theme.Theme(true)
	ttDark := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(darkTheme)
		ui.Column(c).Fill().Background(darkTheme.Background).Children(func() {
			list.List(c, &darkState, items[2:], list.Options{Label: "Disabled"}).Width(300)
		})
	}, 320, 60)
	ttDark.Move(315, 55)
	restFill := ttDark.Image().RGBAAt(240, 14)
	ttDark.Move(150, 14)
	hoverFill := ttDark.Image().RGBAAt(240, 14)
	if hoverFill != restFill {
		t.Fatalf("disabled item painted a dark-mode hover fill: rest=%+v hover=%+v", restFill, hoverFill)
	}
}

func colorContrast(a, b ui.Color) float64 {
	luminance := func(c ui.Color) float64 {
		linear := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= .04045 {
				return x / 12.92
			}
			return math.Pow((x+.055)/1.055, 2.4)
		}
		return .2126*linear(c.R) + .7152*linear(c.G) + .0722*linear(c.B)
	}
	x, y := luminance(a), luminance(b)
	return (max(x, y) + .05) / (min(x, y) + .05)
}

func saveListImage(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("MILA_EVIDENCE")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, tt.Image())
	closeErr := f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
}

func TestExpansionLabelMirrorsWithinButton(t *testing.T) {
	var state list.State
	tt := ui.NewTester(func(c *ui.Context) {
		list.List(c, &state, []list.Item{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}}, list.Options{Limit: 1, MoreLabel: "Expand", OnExpandedChange: func(bool) {}})
	}, 320, 180)
	offset := func(rtl bool) float32 {
		control, ok := tt.AccessByRole(ui.RoleButton, "Expand")
		if !ok {
			t.Fatal("missing button")
		}
		label, ok := tt.Find("Expand")
		if !ok {
			t.Fatal("missing label")
		}
		if rtl {
			return control.Bounds.X + control.Bounds.W - label.X - label.W
		}
		return label.X - control.Bounds.X
	}
	left := offset(false)
	tt.SetDirection(ui.RightToLeft)
	right := offset(true)
	if math.Abs(float64(left-right)) > 1 {
		t.Fatalf("label start offsets %.1f, %.1f", left, right)
	}
}

func TestTooltipOnlyWhenTruncated(t *testing.T) {
	var state list.State
	items := []list.Item{
		{ID: "short", Title: "Alpha", Context: "docs/a", Time: "3m"},
		{ID: "long", Title: "A very long title that must definitely truncate inside a compact row", Context: "workspace/very-deep-nested-folder/subpath/notes.md", Time: "999999m"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		list.List(c, &state, items, list.Options{Label: "Records", OnActivate: func(string) {}}).Width(280)
	}, 320, 120)

	// Hovering untruncated title, context, and time must not pop any tooltip.
	for _, target := range []string{"Alpha", "docs/a", "3m"} {
		r, ok := tt.Find(target)
		if !ok {
			t.Fatalf("missing %q", target)
		}
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		tt.Advance(800 * time.Millisecond)
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleTooltip {
				t.Fatalf("untruncated %q unexpectedly showed tooltip: %+v", target, node)
			}
		}
		tt.Move(315, 115)
		tt.Advance(500 * time.Millisecond)
	}

	// Hovering truncated title and truncated time must show tooltips.
	longTitle, ok := tt.AccessByRole(ui.RoleButton, items[1].Title)
	if !ok {
		t.Fatal("missing truncated title button")
	}
	tt.Move(longTitle.Bounds.X+longTitle.Bounds.W/2, longTitle.Bounds.Y+longTitle.Bounds.H/2)
	tt.Advance(800 * time.Millisecond)
	sawTitleTip := false
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleTooltip {
			sawTitleTip = true
			break
		}
	}
	if !sawTitleTip {
		t.Fatal("truncated title did not show a tooltip on hover")
	}

	tt.Move(315, 115)
	tt.Advance(500 * time.Millisecond)
	longTime, ok := tt.Find(items[1].Time)
	if !ok {
		t.Fatal("missing truncated time")
	}
	tt.Move(longTime.X+longTime.W/2, longTime.Y+longTime.H/2)
	tt.Advance(800 * time.Millisecond)
	sawTimeTip := false
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleTooltip {
			sawTimeTip = true
			break
		}
	}
	if !sawTimeTip {
		t.Fatal("truncated time did not show a tooltip on hover")
	}
}

func TestTimelineTitleClickSelectsAndEmphasizesActiveNode(t *testing.T) {
	var state list.State
	selected, activated := "", ""
	items := []list.Item{
		{ID: "a", Title: "Alpha", Context: "docs/a", Time: "3m"},
		{ID: "b", Title: "Beta", Context: "docs/b", Time: "6m"},
		{ID: "c", Title: "Gamma", Context: "docs/c", Time: "9m"},
	}
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := dark.Tokens()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, dark)
		ui.Column(c).Fill().Background(tok.Surface.Canvas).Children(func() {
			list.List(c, &state, items, list.Options{
				Label:      "History",
				Timeline:   true,
				SelectedID: selected,
				OnSelect:   func(id string) { selected = id },
				OnActivate: func(id string) { activated = id },
			}).Width(300)
		})
	}, 320, 120)

	// Clicking the title button of a timeline item must select it too (not swallow selection).
	betaTitle, ok := tt.AccessByRole(ui.RoleButton, "Beta")
	if !ok {
		t.Fatal("missing Beta title button")
	}
	tt.ClickAt(betaTitle.Bounds.X+betaTitle.Bounds.W/2, betaTitle.Bounds.Y+betaTitle.Bounds.H/2)
	tt.Frame()
	if selected != "b" || activated != "b" {
		t.Fatalf("timeline title click did not select and activate: selected=%q activated=%q", selected, activated)
	}
	tt.Move(315, 115)
	tt.Frame()
	img := tt.Image()
	// Selected row B (center y=42) has a filled active marker, while unselected row C (center y=70) stays hollow.
	rowBSelected := img.RGBAAt(220, 42)
	nodeBCenter := img.RGBAAt(13, 42)
	if nodeBCenter == rowBSelected {
		t.Fatalf("selected timeline node center (%v) should be filled, not match row background (%v)", nodeBCenter, rowBSelected)
	}
	if img.RGBAAt(13, 70) != img.RGBAAt(20, 70) {
		t.Fatal("unselected timeline node should remain hollow")
	}
	// Rail pixel at (13, 24) must have clear contrast over dark canvas.
	railPx := img.RGBAAt(13, 24)
	canvasPx := img.RGBAAt(220, 14)
	if railPx == canvasPx {
		t.Fatalf("dark-mode timeline rail blended into canvas: %v", railPx)
	}
}

func hasVisibleTooltip(tt *ui.Tester) bool {
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleTooltip {
			return true
		}
	}
	return false
}

func TestTooltipOnEmbeddedNewlinesAndDynamicResize(t *testing.T) {
	// 1. Embedded hard newlines (\n / \r) must be treated as truncated even when
	//    each line fits comfortably, both with and without OnActivate/Actions.
	for _, tc := range []struct {
		name       string
		onActivate bool
		withAction bool
	}{
		{"plain-no-actions", false, false},
		{"activatable-with-actions", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state list.State
			item := list.Item{
				ID:      "nl",
				Title:   "A\nB",
				Context: "c1\rc2",
				Time:    "1m\n2m",
			}
			opts := list.Options{Label: "Records"}
			if tc.onActivate {
				opts.OnActivate = func(string) {}
			}
			tt := ui.NewTester(func(c *ui.Context) {
				if tc.withAction {
					item.Actions = func() {
						button.IconButton(c, "Pin", icons.Pin(), button.Style{Size: button.Small})
					}
				}
				list.List(c, &state, []list.Item{item}, opts).Width(420)
			}, 460, 100)

			for _, label := range []string{"A\nB", "c1\rc2", "1m\n2m"} {
				r, ok := tt.Find(label)
				if !ok {
					t.Fatalf("missing %q", label)
				}
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
				tt.Advance(800 * time.Millisecond)
				if !hasVisibleTooltip(tt) {
					t.Fatalf("embedded-newline field %q did not show tooltip", label)
				}
				tt.Move(450, 95)
				tt.Advance(500 * time.Millisecond)
			}
		})
	}

	// 2. Dynamic shrink -> grow under the same row identity must toggle tooltip visibility.
	t.Run("dynamic-shrink-grow", func(t *testing.T) {
		var state list.State
		rowW := float32(360)
		items := []list.Item{{ID: "same", Title: "Workspace appearance settings"}}
		tt := ui.NewTester(func(c *ui.Context) {
			list.List(c, &state, items, list.Options{Label: "Records", OnActivate: func(string) {}}).Width(rowW)
		}, 400, 100)

		hoverTitle := func() bool {
			t.Helper()
			title, ok := tt.AccessByRole(ui.RoleButton, items[0].Title)
			if !ok {
				t.Fatal("missing title button")
			}
			tt.Move(title.Bounds.X+title.Bounds.W/2, title.Bounds.Y+title.Bounds.H/2)
			tt.Advance(800 * time.Millisecond)
			shown := hasVisibleTooltip(tt)
			tt.Move(395, 95)
			tt.Advance(500 * time.Millisecond)
			return shown
		}

		if hoverTitle() {
			t.Fatal("wide row should not show tooltip")
		}
		rowW = 110
		tt.Frame()
		tt.Frame()
		if !hoverTitle() {
			t.Fatal("shrunk row did not start showing tooltip")
		}
		rowW = 360
		tt.Frame()
		tt.Frame()
		if hoverTitle() {
			t.Fatal("regrown row did not stop showing tooltip")
		}
	})
}

func TestSelectedRowHasNoPerimeterBorder(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	}
	for _, m := range modes {
		for _, timeline := range []bool{false, true} {
			name := fmt.Sprintf("%s-timeline-%t", m.name, timeline)
			t.Run(name, func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode})
				tok := app.Tokens()
				var state list.State
				items := []list.Item{
					{ID: "a", Title: "Alpha", Time: "2m"},
					{ID: "b", Title: "Beta", Time: "5m"},
				}
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, app)
					ui.Column(c).Fill().Background(tok.Surface.Canvas).Children(func() {
						list.List(c, &state, items, list.Options{
							Label:      "Records",
							SelectedID: "a",
							Timeline:   timeline,
						}).Width(300)
					})
				}, 320, 90)
				tt.Move(315, 85)
				tt.Frame()
				row, ok := tt.AccessByRole(ui.RoleListItem, "Alpha")
				if !ok {
					t.Fatal("missing selected list item Alpha")
				}
				img := tt.Image()
				interior := img.RGBAAt(200, int(row.Bounds.Y+row.Bounds.H/2))
				topEdge := img.RGBAAt(200, int(row.Bounds.Y))
				bottomEdge := img.RGBAAt(200, int(row.Bounds.Y+row.Bounds.H-1))
				if topEdge != interior || bottomEdge != interior {
					t.Fatalf("selected row painted perimeter border: top=%+v bottom=%+v interior=%+v", topEdge, bottomEdge, interior)
				}
				startBar := img.RGBAAt(int(row.Bounds.X+2), int(row.Bounds.Y+row.Bounds.H/2))
				if !timeline && startBar == interior {
					t.Fatalf("standard selected row missing start-side selection bar: bar=%+v interior=%+v", startBar, interior)
				}
				if timeline && startBar != interior {
					t.Fatalf("timeline selected row should not add a duplicate start bar beside the rail: px=%+v interior=%+v", startBar, interior)
				}
			})
		}
	}
}
