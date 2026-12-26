package list_test

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSelectionActivationAndIndependentActions(t *testing.T) {
	var state list.State
	selectedSig := ui.NewSignal("a")
	activated, actions := []string{}, 0
	items := []list.Item{
		{ID: "a", Title: "Alpha", Context: "collection/alpha"},
		{
			ID: "b", Title: "Beta", Context: "collection/beta",
			Actions: func() {
				button.IconButton("Pin Beta", icons.Pin(), button.Style{Size: button.Small}).OnClick(func() { actions++ })
			},
		},
		{ID: "c", Title: "Unavailable", Disabled: true},
	}
	h := testkit.New(t, func() {
		list.List(&state, items, list.Options{
			Label:      prop.Str("Records"),
			SelectedID: selectedSig.Get,
			OnSelect:   func(id string) { selectedSig.Set(id) },
			OnActivate: func(id string) { activated = append(activated, id) },
		}).Style(s.Width(330))
	}, testkit.WithSize(350, 180))
	// Click the row's context area, outside the title button.
	r := h.MustFind("collection/alpha")
	h.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	h.Key(0, ui.KeyDown)
	if selectedSig.Peek() != "b" || len(activated) != 0 {
		t.Fatalf("native navigation: %s %v", selectedSig.Peek(), activated)
	}
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(activated, []string{"b"}) {
		t.Fatalf("Enter: %v", activated)
	}
	h.MustClick("Pin Beta")
	if actions != 1 || selectedSig.Peek() != "b" || len(activated) != 1 {
		t.Fatal("action leaked into selection or activation")
	}
	title := h.MustAccessByRole(ui.RoleButton, "Alpha")
	h.ClickAt(ui.Point{X: title.Bounds.X + title.Bounds.W/2, Y: title.Bounds.Y + title.Bounds.H/2})
	if selectedSig.Peek() != "b" || !slices.Equal(activated, []string{"b", "a"}) {
		t.Fatalf("title click: %s %v", selectedSig.Peek(), activated)
	}
	h.MustClick("Unavailable")
	if len(activated) != 2 {
		t.Fatal("disabled title activated")
	}
	// Inspection may select a disabled item, but submission cannot activate it.
	row := h.MustAccessByRole(ui.RoleListItem, "Beta")
	h.ClickAt(ui.Point{X: row.Bounds.X + row.Bounds.W - 36, Y: row.Bounds.Y + row.Bounds.H/2})
	h.Key(0, ui.KeyDown)
	if selectedSig.Peek() != "c" {
		t.Fatal("disabled object cannot be inspected")
	}
	h.Key(0, ui.KeyEnter)
	if len(activated) != 2 {
		t.Fatal("disabled native submission activated")
	}
}

func TestControlledSelectionAndRetainedActionFocus(t *testing.T) {
	var state list.State
	selectedSig := ui.NewSignal("a")
	items := []list.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}
	for i := range items {
		label := "Action " + items[i].Title
		items[i].Actions = func() { button.IconButton(label, icons.Pin(), button.Style{Size: button.Small}) }
	}
	itemsSig := ui.NewSignalFunc(items, nil)
	h := testkit.New(t, func() {
		list.List(&state, itemsSig, list.Options{
			Label:      prop.Str("Items"),
			SelectedID: selectedSig.Get,
			OnSelect:   func(id string) { selectedSig.Set(id) },
		}).Style(s.Width(300))
	}, testkit.WithSize(320, 100))
	h.MustClick("Action Alpha")
	rev := append([]list.Item(nil), itemsSig.Peek()...)
	slices.Reverse(rev)
	itemsSig.Set(rev)
	selectedSig.Set("b") // New ID occupies the same numeric index after the sort.
	h.Frame()
	a, ok := h.AccessByRole(ui.RoleListItem, "Beta")
	if !ok || !a.Selected {
		t.Fatalf("caller selection did not win over old native index: %+v", a)
	}
	if !h.Focused("Action Alpha") {
		t.Fatal("original-key action focus lost after reorder")
	}
	h.SetDirection(ui.RightToLeft)
	a, ok = h.AccessByRole(ui.RoleButton, "Action Alpha")
	if !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > 300 {
		t.Fatalf("RTL action outside viewport: %+v", a)
	}
}

func TestShortTitleWinsSpaceBeforeContext(t *testing.T) {
	var state list.State
	var measured float32
	h := testkit.New(t, func() {
		c := ui.Current()
		tok := theme.TokensOf()
		t0 := tok.Peek()
		measured = c.ShapeText("设计文档", s.Of(s.Font(t0.Typography.UIFont), s.FontSize(t0.Typography.Label), s.FontWeight(s.Medium)), 0).Width
		list.List(&state, []list.Item{{
			ID:      "notes",
			Title:   "设计文档",
			Context: "workspace/long-collection/reference",
			Time:    "12m",
			Icon:    icons.FileText(),
		}}, list.Options{OnActivate: func(string) {}}).Style(s.Width(274))
	}, testkit.WithSize(300, 60))
	a, ok := h.AccessByRole(ui.RoleButton, "设计文档")
	if !ok || a.Bounds.W < measured {
		t.Fatalf("context took space from short title: title=%+v measured=%g", a, measured)
	}
	if !strings.Contains(a.Description, "workspace/long-collection/reference") {
		t.Fatal("hidden context was not exposed by the primary control")
	}
}

func TestTitleFocusSurvivesLeadingChanges(t *testing.T) {
	var state list.State
	itemsSig := ui.NewSignalFunc([]list.Item{{ID: "a", Title: "Alpha"}}, nil)
	h := testkit.New(t, func() {
		list.List(&state, itemsSig, list.Options{
			OnActivate: func(string) {},
		}).Style(s.Width(300))
	}, testkit.WithSize(320, 60))
	a := h.MustAccessByRole(ui.RoleButton, "Alpha")
	h.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	itemsSig.Set([]list.Item{{ID: "a", Title: "Alpha", Icon: icons.FileText()}})
	h.Frame()
	a = h.MustAccessByRole(ui.RoleButton, "Alpha")
	if !a.Focused {
		t.Fatal("adding leading icon lost title focus")
	}
	itemsSig.Set([]list.Item{{ID: "a", Title: "Alpha", Leading: func() { ui.Text("L") }}})
	h.Frame()
	a = h.MustAccessByRole(ui.RoleButton, "Alpha")
	if !a.Focused {
		t.Fatal("custom leading appearance lost title focus")
	}
	itemsSig.Set([]list.Item{{ID: "a", Title: "Alpha"}})
	h.Frame()
	a = h.MustAccessByRole(ui.RoleButton, "Alpha")
	if !a.Focused {
		t.Fatal("removing leading decoration lost title focus")
	}
}

func TestStableIdentityWindowRemovalAndOwners(t *testing.T) {
	var a, b list.State
	itemsSig := ui.NewSignalFunc(numberedItems(8), nil)
	selectedSig := ui.NewSignal("6")
	expandedSig := ui.NewSignal(false)
	showSig := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Column().Hidden(func() bool { return !showSig.Get() }).Children(func() {
				list.List(&a, itemsSig, list.Options{
					Label:            prop.Str("First"),
					SelectedID:       selectedSig.Get,
					Limit:            func() int { return 5 },
					Expanded:         expandedSig.Get,
					MoreLabel:        prop.Str("More"),
					LessLabel:        prop.Str("Less"),
					OnExpandedChange: func(v bool) { expandedSig.Set(v) },
					OnSelect:         func(id string) { selectedSig.Set(id) },
				}).Style(s.Width(300), s.Height(160))
			})
			list.List(&b, []list.Item{{ID: "0", Title: "Other owner"}}, list.Options{Label: prop.Str("Second")}).
				Style(s.Width(300))
		})
	}, testkit.WithSize(320, 240))
	if _, ok := h.Find("Record 6"); ok {
		t.Fatal("window exposed hidden record")
	}
	h.MustClick("More")
	if !expandedSig.Peek() {
		t.Fatal("more failed")
	}
	a.Reveal("6")
	h.Frame()
	before, ok := h.AccessByRole(ui.RoleListItem, "Record 6")
	if !ok {
		t.Fatal("reveal failed")
	}
	rev := append([]list.Item(nil), itemsSig.Peek()...)
	slices.Reverse(rev)
	itemsSig.Set(rev)
	h.Frame()
	a.Reveal("6")
	h.Frame()
	after, ok := h.AccessByRole(ui.RoleListItem, "Record 6")
	if !ok || !before.Selected || !after.Selected {
		t.Fatalf("identity lost on reorder: %+v %+v", before, after)
	}
	if selectedSig.Peek() != "6" {
		t.Fatal("sort rewrote caller selection")
	}
	showSig.Set(false)
	h.SettleFrames(2)
	showSig.Set(true)
	h.SettleFrames(2)
	filtered := slices.DeleteFunc(append([]list.Item(nil), itemsSig.Peek()...), func(item list.Item) bool { return item.ID == "6" })
	itemsSig.Set(filtered)
	h.Frame()
	if selectedSig.Peek() != "6" {
		t.Fatal("removal silently rewrote caller data")
	}
	if _, ok := h.AccessByRole(ui.RoleListItem, "Record 6"); ok {
		t.Fatal("removed object remained actionable")
	}
	if _, ok := h.AccessByRole(ui.RoleListItem, "Other owner"); !ok {
		t.Fatal("second instance disturbed")
	}
}

func TestLayoutThemesLongTextAndDisabled(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, width := range []int{300, 640} {
			for _, timeline := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%t", mode, width, timeline), func(t *testing.T) {
					var state list.State
					calls := 0
					initItems := []list.Item{
						{
							ID:      "long",
							Title:   "为多语言阅读整理紧凑面板中的名称与上下文呈现方式 / Refine multilingual compact panel names",
							Context: "documents/very-long-collection/design/reference-notes.md",
							Time:    "12 min",
							Icon:    icons.FileText(),
							Actions: func() {
								button.IconButton("Pin record", icons.Pin(), button.Style{Size: button.Small}).OnClick(func() { calls++ })
							},
						},
						{ID: "last", Title: "Summary", Time: "18 min"},
					}
					itemsSig := ui.NewSignalFunc(initItems, nil)
					h := testkit.New(t, func() {
						tok := theme.TokensOf()
						ui.Column().Style(
							s.Width(s.Fill),
							s.Height(s.Fill),
							s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
						).Children(func() {
							list.List(&state, itemsSig, list.Options{
								Label:      prop.Str("History"),
								Timeline:   timeline,
								OnActivate: func(string) { calls++ },
							}).Style(s.Width(float32(width)))
						})
					}, testkit.WithSize(float32(width), 100), testkit.WithMode(mode))
					a, ok := h.AccessByRole(ui.RoleButton, "Pin record")
					if !ok || a.Bounds.X+a.Bounds.W > float32(width)+1 {
						t.Fatalf("action clipped: %+v", a)
					}
					name, ok := h.AccessByRole(ui.RoleButton, initItems[0].Title)
					if !ok || name.Bounds.W < 70 || name.Bounds.X < 0 {
						t.Fatalf("title lost priority: %+v", name)
					}
					before := name.Bounds
					h.MoveTo(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
					name, _ = h.AccessByRole(ui.RoleButton, initItems[0].Title)
					if name.Bounds != before {
						t.Fatal("hover shifted title")
					}
					next := append([]list.Item(nil), itemsSig.Peek()...)
					next[0].Disabled = true
					itemsSig.Set(next)
					h.Frame()
					h.MustClick("Pin record")
					if calls != 0 {
						t.Fatal("disabled action ran")
					}
					h.Advance(time.Second)
					if h.FrameRequested() || h.Animating() {
						t.Fatal("static list kept scheduling frames")
					}
				})
			}
		}
	}
}

func TestEmptyAndWholeListDisabled(t *testing.T) {
	var state list.State
	itemsSig := ui.NewSignalFunc([]list.Item{}, nil)
	calls := 0
	h := testkit.New(t, func() {
		list.List(&state, itemsSig, list.Options{
			Label:        prop.Str("Items"),
			EmptyMessage: prop.Str("Nothing loaded"),
			OnActivate:   func(string) { calls++ },
		}).Style(s.Width(300)).Disabled(true)
	}, testkit.WithSize(320, 100))
	if !h.HasText("Nothing loaded") {
		t.Fatal("missing empty state")
	}
	itemsSig.Set([]list.Item{{ID: "a", Title: "Alpha"}})
	h.Frame()
	h.MustClick("Alpha")
	h.Key(0, ui.KeyEnter)
	if calls != 0 {
		t.Fatal("disabled list activated")
	}
}

func TestDefaultDisclosureCountsAndReadingEdge(t *testing.T) {
	var state list.State
	initItems := numberedItems(8)
	initItems[0].Icon = icons.FileText()
	itemsSig := ui.NewSignalFunc(initItems, nil)
	expandedSig := ui.NewSignal(false)
	disabledSig := ui.NewSignal(false)
	selected, activated := "", ""
	h := testkit.New(t, func() {
		list.List(&state, itemsSig, list.Options{
			Limit:            func() int { return 5 },
			Expanded:         expandedSig.Get,
			OnExpandedChange: func(v bool) { expandedSig.Set(v) },
			OnSelect:         func(id string) { selected = id },
			OnActivate:       func(id string) { activated = id },
		}).Style(s.Width(300)).Disabled(disabledSig)
	}, testkit.WithSize(320, 320))
	h.SetLocale("en")
	a, ok := h.AccessByRole(ui.RoleButton, "3 more")
	if !ok || a.Expanded {
		t.Fatalf("missing true hidden count: %+v", a)
	}
	first := h.MustAccessByRole(ui.RoleButton, "Record 0")
	second := h.MustAccessByRole(ui.RoleButton, "Record 1")
	if first.Bounds.X != second.Bounds.X || first.Bounds.X != 26 {
		t.Fatalf("mixed icons lost reading edge: %+v %+v", first, second)
	}
	h.MustClick("3 more")
	if !expandedSig.Peek() || selected != "" || activated != "" {
		t.Fatal("disclosure leaked into row intent")
	}
	a, ok = h.AccessByRole(ui.RoleButton, "Show less")
	if !ok || !a.Expanded {
		t.Fatal("missing expanded state")
	}
	h.MustClick("Show less")
	h.Key(0, ui.KeyEnter)
	if !expandedSig.Peek() {
		t.Fatal("keyboard did not expand disclosure")
	}
	h.Key(0, ui.KeySpace)
	if expandedSig.Peek() {
		t.Fatal("keyboard did not collapse disclosure")
	}
	itemsSig.Set(initItems[:7])
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "2 more"); !ok {
		t.Fatal("count stale after data update")
	}
	h.SetLocale("zh-Hans")
	if _, ok := h.AccessByRole(ui.RoleButton, "还有 2 项"); !ok {
		t.Fatal("missing localized hidden count")
	}
	itemsSig.Set(initItems[:6])
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "还有 1 项"); !ok {
		t.Fatal("explicit limit was replaced by a count threshold")
	}
	disabledSig.Set(true)
	h.Frame()
	h.MustClick("还有 1 项")
	if expandedSig.Peek() {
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
			innerApp := theme.NewAppearance(options)
			outerMode := theme.AppearanceLight
			if options.Mode == theme.AppearanceLight {
				outerMode = theme.AppearanceDark
			}
			tok := innerApp.Tokens()
			selectedSig := ui.NewSignal("a")
			scopeCorrect := true
			items := []list.Item{
				{
					ID: "a", Title: "Alpha",
					Trailing: func() {
						scopeCorrect = scopeCorrect && ui.Untrack(ui.Current().Theme).Dark == innerApp.Theme.Dark
						ui.Text("Ready")
					},
				},
				{ID: "b", Title: "Beta"},
			}
			h := testkit.New(t, func() {
				theme.WithAppearance(innerApp, func() {
					ui.Column().Style(s.Width(300), s.Background(tok.Surface.Canvas)).Children(func() {
						list.List(&state, items, list.Options{
							Label:      prop.Str("Records"),
							SelectedID: selectedSig.Get,
							OnSelect:   func(id string) { selectedSig.Set(id) },
						})
					})
				})
			}, testkit.WithSize(320, 90), testkit.WithMode(outerMode))
			h.MoveTo(ui.Point{X: 315, Y: 85})
			if !scopeCorrect {
				t.Fatal("list theme leaked into slots or surrounding appearance")
			}
			pixel := h.Image().RGBAAt(220, 14)
			bg := s.RGB(pixel.R, pixel.G, pixel.B)
			want := theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
			if max(absChannel(bg.R, want.R), absChannel(bg.G, want.G), absChannel(bg.B, want.B)) > 1 {
				t.Fatalf("selected surface = %v, want %v", bg, want)
			}
			if colorContrast(bg, tok.Selection.Text) < theme.ContrastNormalText {
				t.Fatalf("unreadable selected surface: %+v", bg)
			}
		})
	}
}

func absChannel(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }

func TestTimelineRailContinuityAndHollowMarker(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(string(mode), func(t *testing.T) {
			var state list.State
			items := []list.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Unavailable", Disabled: true}, {ID: "c", Title: "Gamma"}}
			h := testkit.New(t, func() {
				list.List(&state, items, list.Options{Timeline: true}).Style(s.Width(300))
			}, testkit.WithSize(320, 110), testkit.WithMode(mode))
			h.MoveTo(ui.Point{X: 315, Y: 105})
			img := h.Image()
			if img.RGBAAt(13, 24) != img.RGBAAt(13, 30) {
				t.Fatal("disabled item dimmed the continuous rail")
			}
			if img.RGBAAt(13, 42) != img.RGBAAt(20, 42) {
				t.Fatal("timeline marker is filled instead of hollow")
			}
		})
	}
}

func TestAppearanceBlackBorderedAndDisabledHover(t *testing.T) {
	var state list.State
	items := []list.Item{
		{ID: "a", Title: "Alpha", Context: "docs/alpha", Icon: icons.FileText()},
		{ID: "b", Title: "Beta", Context: "docs/beta", Icon: icons.Globe()},
		{ID: "c", Title: "Archived", Context: "docs/archive", Icon: icons.Package(), Disabled: true},
	}
	flush := ui.NewSignal(false)
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
		).Children(func() {
			ui.DynamicOn(flush.Get, func(isFlush bool) {
				list.List(&state, items, list.Options{
					Label:            prop.Str("Records"),
					SelectedID:       prop.Str("a"),
					Bordered:         true,
					Flush:            isFlush,
					Limit:            func() int { return 3 },
					OnExpandedChange: func(bool) {},
					OnActivate:       func(string) {},
				}).Style(s.Width(300))
			})
		})
	}, testkit.WithSize(320, 140), testkit.WithMode(theme.AppearanceBlack))
	first, ok := h.AccessByRole(ui.RoleButton, "Alpha")
	if !ok || first.Bounds.X != 31 {
		t.Fatalf("bordered inset reading edge: %+v", first)
	}
	second := h.MustAccessByRole(ui.RoleListItem, "Beta")
	h.MoveTo(ui.Point{X: second.Bounds.X + second.Bounds.W/2, Y: second.Bounds.Y + second.Bounds.H/2})
	img := h.Image()
	// Selected row uses Selection.Surface while unselected hovered row uses Surface.Hover
	// (strictly distinct from both Canvas and Selection.Surface, with zero hover border).
	tok := h.Tokens().Peek()
	wantSelected := color.RGBA{R: tok.Selection.Surface.R, G: tok.Selection.Surface.G, B: tok.Selection.Surface.B, A: 255}
	wantHover := color.RGBA{R: tok.Surface.Hover.R, G: tok.Surface.Hover.G, B: tok.Surface.Hover.B, A: 255}
	if px := img.RGBAAt(240, int(first.Bounds.Y+first.Bounds.H/2)); px != wantSelected {
		t.Fatalf("OLED selected row interior = %+v, want %+v", px, wantSelected)
	}
	if px := img.RGBAAt(240, int(second.Bounds.Y+second.Bounds.H/2)); px != wantHover {
		t.Fatalf("OLED unselected hovered row interior = %+v, want Surface.Hover %+v", px, wantHover)
	}
	if px := img.RGBAAt(240, int(second.Bounds.Y)); px != wantHover {
		t.Fatalf("OLED standard unselected hovered row painted unexpected border = %+v, want %+v", px, wantHover)
	}
	// Disabled item must not acquire a hover outline in black or a hover fill in dark.
	third := h.MustAccessByRole(ui.RoleListItem, "Archived")
	h.MoveTo(ui.Point{X: 315, Y: 135})
	restBorder := h.Image().RGBAAt(int(third.Bounds.X+third.Bounds.W/2), int(third.Bounds.Y))
	h.MoveTo(ui.Point{X: third.Bounds.X + third.Bounds.W/2, Y: third.Bounds.Y + third.Bounds.H/2})
	hoverBorder := h.Image().RGBAAt(int(third.Bounds.X+third.Bounds.W/2), int(third.Bounds.Y))
	if hoverBorder != restBorder {
		t.Fatalf("disabled item painted a black-mode hover outline: rest=%+v hover=%+v", restBorder, hoverBorder)
	}
	flush.Set(true)
	h.Frame()
	flushed := h.MustAccessByRole(ui.RoleButton, "Alpha")
	if flushed.Bounds.X != 20 {
		t.Fatalf("flush did not override bordered container padding: %+v", flushed)
	}

	var darkState list.State
	hDark := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
		).Children(func() {
			list.List(&darkState, items[2:], list.Options{Label: prop.Str("Disabled")}).Style(s.Width(300))
		})
	}, testkit.WithSize(320, 60), testkit.WithMode(theme.AppearanceDark))
	hDark.MoveTo(ui.Point{X: 315, Y: 55})
	restFill := hDark.Image().RGBAAt(240, 14)
	hDark.MoveTo(ui.Point{X: 150, Y: 14})
	hoverFill := hDark.Image().RGBAAt(240, 14)
	if hoverFill != restFill {
		t.Fatalf("disabled item painted a dark-mode hover fill: rest=%+v hover=%+v", restFill, hoverFill)
	}
}

func colorContrast(a, b s.Color) float64 {
	luminance := func(c s.Color) float64 {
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

func TestExpansionLabelMirrorsWithinButton(t *testing.T) {
	var state list.State
	h := testkit.New(t, func() {
		list.List(&state, []list.Item{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}}, list.Options{
			Limit:            func() int { return 1 },
			MoreLabel:        prop.Str("Expand"),
			OnExpandedChange: func(bool) {},
		})
	}, testkit.WithSize(320, 180))
	offset := func(rtl bool) float32 {
		control := h.MustAccessByRole(ui.RoleButton, "Expand")
		label := h.MustFind("Expand")
		if rtl {
			return control.Bounds.X + control.Bounds.W - label.X - label.W
		}
		return label.X - control.Bounds.X
	}
	left := offset(false)
	h.SetDirection(ui.RightToLeft)
	right := offset(true)
	if math.Abs(float64(left-right)) > 1 {
		t.Fatalf("label start offsets %.1f, %.1f", left, right)
	}
}

// Paths differ only at the far end. The default title elision hides the
// change, while a middle cut must show it without changing the source name.
func TestPathTitleElision(t *testing.T) {
	const prefix = "src/components/settings/appearance/themes/"
	for _, activate := range []bool{false, true} {
		for _, middle := range []bool{false, true} {
			t.Run(fmt.Sprintf("clickable=%t/middle=%t", activate, middle), func(t *testing.T) {
				var st list.State
				items := ui.NewSignalFunc([]list.Item{{ID: "item", Title: prefix + "old.go"}}, nil)
				opts := list.Options{TruncateMiddle: middle}
				if activate {
					opts.OnActivate = func(string) {}
				}
				h := testkit.New(t, func() { list.List(&st, items, opts).Style(s.Width(168)) }, testkit.WithSize(180, 48), testkit.WithReduceMotion(true))
				h.SettleFrames(3)
				before := slices.Clone(h.Image().Pix)
				items.Set([]list.Item{{ID: "item", Title: prefix + "new.go"}})
				h.SettleFrames(3)
				if changed := !bytes.Equal(before, h.Image().Pix); changed != middle {
					t.Fatalf("file name change visible = %v, want %v", changed, middle)
				}
				if _, ok := h.AccessByRole(ui.RoleListItem, prefix+"new.go"); !ok {
					t.Fatal("accessibility lost the full name")
				}
			})
		}
	}
}

func TestTooltipOnlyWhenTruncated(t *testing.T) {
	var state list.State
	items := []list.Item{
		{ID: "short", Title: "Alpha", Context: "docs/a", Time: "3m"},
		{ID: "long", Title: "A very long title that must definitely truncate inside a compact row", Context: "workspace/very-deep-nested-folder/subpath/notes.md", Time: "999999m"},
	}
	h := testkit.New(t, func() {
		list.List(&state, items, list.Options{Label: prop.Str("Records"), OnActivate: func(string) {}}).Style(s.Width(280))
	}, testkit.WithSize(320, 120))

	// Hovering untruncated title, context, and time must not pop any tooltip.
	for _, target := range []string{"Alpha", "docs/a", "3m"} {
		r := h.MustFind(target)
		h.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		h.Advance(800 * time.Millisecond)
		for _, node := range h.AccessAll() {
			if node.Role == ui.RoleTooltip {
				t.Fatalf("untruncated %q unexpectedly showed tooltip: %+v", target, node)
			}
		}
		h.MoveTo(ui.Point{X: 315, Y: 115})
		h.Advance(500 * time.Millisecond)
	}

	// Hovering truncated title and truncated time must show tooltips.
	longTitle := h.MustAccessByRole(ui.RoleButton, items[1].Title)
	h.MoveTo(ui.Point{X: longTitle.Bounds.X + longTitle.Bounds.W/2, Y: longTitle.Bounds.Y + longTitle.Bounds.H/2})
	h.Advance(800 * time.Millisecond)
	if !hasVisibleTooltip(h) {
		t.Fatal("truncated title did not show a tooltip on hover")
	}

	h.MoveTo(ui.Point{X: 315, Y: 115})
	h.Advance(500 * time.Millisecond)
	longTime := h.MustFind(items[1].Time)
	h.MoveTo(ui.Point{X: longTime.X + longTime.W/2, Y: longTime.Y + longTime.H/2})
	h.Advance(800 * time.Millisecond)
	if !hasVisibleTooltip(h) {
		t.Fatal("truncated time did not show a tooltip on hover")
	}
}

func TestTimelineTitleClickSelectsAndEmphasizesActiveNode(t *testing.T) {
	var state list.State
	selectedSig := ui.NewSignal("")
	activated := ""
	items := []list.Item{
		{ID: "a", Title: "Alpha", Context: "docs/a", Time: "3m"},
		{ID: "b", Title: "Beta", Context: "docs/b", Time: "6m"},
		{ID: "c", Title: "Gamma", Context: "docs/c", Time: "9m"},
	}
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
		).Children(func() {
			list.List(&state, items, list.Options{
				Label:      prop.Str("History"),
				Timeline:   true,
				SelectedID: selectedSig.Get,
				OnSelect:   func(id string) { selectedSig.Set(id) },
				OnActivate: func(id string) { activated = id },
			}).Style(s.Width(300))
		})
	}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceDark))

	// Clicking the title button of a timeline item must select it too (not swallow selection).
	betaTitle := h.MustAccessByRole(ui.RoleButton, "Beta")
	h.ClickAt(ui.Point{X: betaTitle.Bounds.X + betaTitle.Bounds.W/2, Y: betaTitle.Bounds.Y + betaTitle.Bounds.H/2})
	h.Frame()
	if selectedSig.Peek() != "b" || activated != "b" {
		t.Fatalf("timeline title click did not select and activate: selected=%q activated=%q", selectedSig.Peek(), activated)
	}
	h.MoveTo(ui.Point{X: 315, Y: 115})
	h.Frame()
	img := h.Image()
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

func hasVisibleTooltip(h *testkit.Harness) bool {
	for _, node := range h.AccessAll() {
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
			if tc.withAction {
				item.Actions = func() {
					button.IconButton("Pin", icons.Pin(), button.Style{Size: button.Small})
				}
			}
			opts := list.Options{Label: prop.Str("Records")}
			if tc.onActivate {
				opts.OnActivate = func(string) {}
			}
			h := testkit.New(t, func() {
				list.List(&state, []list.Item{item}, opts).Style(s.Width(420))
			}, testkit.WithSize(460, 100))

			for _, label := range []string{"A\nB", "c1\rc2", "1m\n2m"} {
				r := h.MustFind(label)
				h.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				h.Advance(800 * time.Millisecond)
				if !hasVisibleTooltip(h) {
					t.Fatalf("embedded-newline field %q did not show tooltip", label)
				}
				h.MoveTo(ui.Point{X: 450, Y: 95})
				h.Advance(500 * time.Millisecond)
			}
		})
	}

	// 2. Dynamic shrink -> grow under the same row identity must toggle tooltip visibility.
	t.Run("dynamic-shrink-grow", func(t *testing.T) {
		var state list.State
		rowW := ui.NewSignal(float32(360))
		items := []list.Item{{ID: "same", Title: "Workspace appearance settings"}}
		h := testkit.New(t, func() {
			list.List(&state, items, list.Options{Label: prop.Str("Records"), OnActivate: func(string) {}}).
				Style(s.Dynamic(func() s.Attr { return s.Width(rowW.Get()) }))
		}, testkit.WithSize(400, 100))

		hoverTitle := func() bool {
			t.Helper()
			title := h.MustAccessByRole(ui.RoleButton, items[0].Title)
			h.MoveTo(ui.Point{X: title.Bounds.X + title.Bounds.W/2, Y: title.Bounds.Y + title.Bounds.H/2})
			h.Advance(800 * time.Millisecond)
			shown := hasVisibleTooltip(h)
			h.MoveTo(ui.Point{X: 395, Y: 95})
			h.Advance(500 * time.Millisecond)
			return shown
		}

		if hoverTitle() {
			t.Fatal("wide row should not show tooltip")
		}
		rowW.Set(110)
		h.SettleFrames(2)
		if !hoverTitle() {
			t.Fatal("shrunk row did not start showing tooltip")
		}
		rowW.Set(360)
		h.SettleFrames(2)
		if hoverTitle() {
			t.Fatal("regrown row did not stop showing tooltip")
		}
	})
}

func TestSelectedRowHasNoPerimeterBorderAndLiveThemeSwitch(t *testing.T) {
	modes := []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	}
	for _, timeline := range []bool{false, true} {
		t.Run(fmt.Sprintf("timeline-%t", timeline), func(t *testing.T) {
			var state list.State
			items := []list.Item{
				{ID: "a", Title: "Alpha", Time: "2m"},
				{ID: "b", Title: "Beta", Time: "5m"},
			}
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
				).Children(func() {
					list.List(&state, items, list.Options{
						Label:      prop.Str("Records"),
						SelectedID: prop.Str("a"),
						Timeline:   timeline,
					}).Style(s.Width(300))
				})
			}, testkit.WithSize(320, 90), testkit.WithAppearanceOptions(modes[0]))
			h.MoveTo(ui.Point{X: 315, Y: 85})
			for _, m := range modes {
				h.SetAppearanceOptions(m)
				row := h.MustAccessByRole(ui.RoleListItem, "Alpha")
				img := h.Image()
				interior := img.RGBAAt(200, int(row.Bounds.Y+row.Bounds.H/2))
				topEdge := img.RGBAAt(200, int(row.Bounds.Y))
				bottomEdge := img.RGBAAt(200, int(row.Bounds.Y+row.Bounds.H-1))
				if topEdge != interior || bottomEdge != interior {
					t.Fatalf("mode %v: selected row painted perimeter border: top=%+v bottom=%+v interior=%+v", m, topEdge, bottomEdge, interior)
				}
				startBar := img.RGBAAt(int(row.Bounds.X+2), int(row.Bounds.Y+row.Bounds.H/2))
				if !timeline && startBar == interior {
					t.Fatalf("mode %v: standard selected row missing start-side selection bar: bar=%+v interior=%+v", m, startBar, interior)
				}
				if timeline && startBar != interior {
					t.Fatalf("mode %v: timeline selected row should not add a duplicate start bar beside the rail: px=%+v interior=%+v", m, startBar, interior)
				}
			}
		})
	}
}

func TestNilTypedNilStaticClosuresAndNonClobberingRoot(t *testing.T) {
	var state list.State
	var nilSig *ui.Signal[[]list.Item]
	rootDraws := 0
	rowDraws := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			list.List(&state, nilSig, list.Options{
				Label:        prop.Str("Empty"),
				EmptyMessage: prop.Str("No items"),
				SelectedID:   prop.Str(""),
				Timeline:     false,
				Bordered:     true,
				Flush:        false,
				Limit:        func() int { return 5 },
				Expanded:     prop.False,
				MoreLabel:    prop.Str("More"),
				LessLabel:    prop.Str("Less"),
			}).Disabled(false).Draw(func(*ui.Painter, ui.Rect) { rootDraws++ })
			list.Row(list.Item{ID: "standalone", Title: "Standalone"}, list.RowOptions{
				Selected: prop.True,
			}).Disabled(false).Draw(func(*ui.Painter, ui.Rect) { rowDraws++ })
		})
	}, testkit.WithSize(340, 140))
	if !h.HasText("No items") || !h.HasText("Standalone") {
		t.Fatal("nil signal list or standalone row failed to render")
	}
	if rootDraws == 0 || rowDraws == 0 {
		t.Fatalf("caller Draw clobbered: rootDraws=%d rowDraws=%d", rootDraws, rowDraws)
	}
}

func TestListAndRowDisabledContract(t *testing.T) {
	t.Run("List", func(t *testing.T) {
		var st list.State
		itemsSig := ui.NewSignalFunc([]list.Item{{ID: "a", Title: "Alpha"}}, nil)
		selectedSig := ui.NewSignal("a")
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return list.List(&st, itemsSig, list.Options{
					Label:      prop.Str("Records"),
					SelectedID: selectedSig.Get,
					OnActivate: func(string) { fires++ },
				}).Style(s.Width(280))
			},
			ChurnInternal: func(*testkit.Harness) {
				itemsSig.Set([]list.Item{{ID: "a", Title: "Alpha"}})
			},
			Trigger: func(h *testkit.Harness) {
				btn := h.MustAccessByRole(ui.RoleButton, "Alpha")
				h.ClickAt(btn.Bounds.Center())
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("Row", func(t *testing.T) {
		selectedSig := ui.NewSignal(false)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return list.Row(list.Item{ID: "r1", Title: "Deploy"}, list.RowOptions{
					Selected:   selectedSig.Get,
					OnActivate: func() { fires++ },
				}).Style(s.Width(280))
			},
			ChurnInternal: func(*testkit.Harness) {
				selectedSig.Set(!selectedSig.Peek())
			},
			Trigger: func(h *testkit.Harness) {
				btn := h.MustAccessByRole(ui.RoleButton, "Deploy")
				h.ClickAt(btn.Bounds.Center())
			},
			Fires: func() int { return fires },
		})
	})
}

func countSeparatorDots(h *testkit.Harness) int {
	n := 0
	for _, txt := range h.Texts() {
		if txt == "·" {
			n++
		}
	}
	return n
}

func TestRowHidesOrphanedContextSeparatorWhenContextCannotFit(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	}
	for _, m := range modes {
		t.Run(m.name, func(t *testing.T) {
			var st list.State
			rowW := ui.NewSignal(float32(520))
			items := []list.Item{
				{
					ID:      "tight",
					Title:   "Keyboard navigation report",
					Context: "Check keyboard controls and focus order",
					Time:    "18m",
					Icon:    icons.FileText(),
					Actions: func() {
						button.IconButton("Open tight", icons.ArrowUpRight(), button.Style{Variant: button.Quiet, Size: button.Mini})
					},
				},
				{
					ID:      "readable",
					Title:   "Review specification",
					Context: "Review revision ownership of read markers",
					Time:    "12m",
					Icon:    icons.FileText(),
					Actions: func() {
						button.IconButton("Open readable", icons.ArrowUpRight(), button.Style{Variant: button.Quiet, Size: button.Mini})
					},
				},
			}
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
				).Children(func() {
					list.List(&st, items, list.Options{
						Label:         prop.Str("Artifacts"),
						TrailingWidth: 88,
						ActionsWidth:  44,
						RevealActions: true,
						OnActivate:    func(string) {},
					}).Style(s.Dynamic(func() s.Attr { return s.Width(rowW.Get()) }))
				})
			}, testkit.WithSize(560, 120), testkit.WithMode(m.mode))

			// Content overhead: row padding 12 + leading 14 + gaps 3*6 (18) + trailing 88 + actions 44 = 176.
			// Give tight row ~14 DIP after its title (enough for bare dot, not enough for readable context),
			// while the shorter readable row gets plenty of room for truncated context.
			tightTitle := h.MustAccessByRole(ui.RoleButton, items[0].Title)
			readableTitle := h.MustAccessByRole(ui.RoleButton, items[1].Title)
			tightRowW := tightTitle.Bounds.W + 176 + 14
			rowW.Set(tightRowW)
			h.SettleFrames(3)
			h.MoveTo(ui.Point{X: 550, Y: 115})
			h.Frame()

			if dots := countSeparatorDots(h); dots != 1 {
				t.Fatalf("expected 1 visible separator dot (readable row only), got %d; tightW=%.1f readableW=%.1f rowW=%.1f texts=%v",
					dots, tightTitle.Bounds.W, readableTitle.Bounds.W, tightRowW, h.Texts())
			}

			// Verify no orphaned dot pixels are painted immediately after the tight row's title.
			tightTitle = h.MustAccessByRole(ui.RoleButton, items[0].Title)
			tightTime := h.MustFind("18m")
			img := h.Image()
			canvas := theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode}).Tokens().Surface.Canvas
			xStart := int(tightTitle.Bounds.X + tightTitle.Bounds.W + 2)
			xEnd := int(tightTime.X - 2)
			y0 := int(tightTitle.Bounds.Y + 4)
			y1 := int(tightTitle.Bounds.Y + tightTitle.Bounds.H - 4)
			for y := y0; y < y1; y++ {
				for x := xStart; x < xEnd; x++ {
					px := img.RGBAAt(x, y)
					if px.R != canvas.R || px.G != canvas.G || px.B != canvas.B {
						t.Fatalf("orphaned separator ink painted at (%d,%d): got %+v want canvas %+v (titleEnd=%d timeX=%d)",
							x, y, px, canvas, xStart, xEnd)
					}
				}
			}

			// Hidden context remains accessible via Description and title hover tooltip.
			if !strings.Contains(tightTitle.Description, items[0].Context) {
				t.Fatalf("hidden context missing from title Description: %q", tightTitle.Description)
			}
			h.MoveTo(ui.Point{X: tightTitle.Bounds.X + tightTitle.Bounds.W/2, Y: tightTitle.Bounds.Y + tightTitle.Bounds.H/2})
			h.Advance(800 * time.Millisecond)
			if !hasVisibleTooltip(h) {
				t.Fatal("title with hidden context did not show detail tooltip on hover")
			}
			h.MoveTo(ui.Point{X: 550, Y: 115})
			h.Advance(500 * time.Millisecond)

			// A width leaving only enough space for a bare ellipsis after the separator must still hide the dot.
			rowW.Set(tightTitle.Bounds.W + 176 + 22)
			h.SettleFrames(3)
			if dots := countSeparatorDots(h); dots != 1 {
				t.Fatalf("bare-ellipsis context slot should still hide separator dot on tight row, got %d", dots)
			}

			// Widening the row enough for readable context restores both separator dots dynamically.
			rowW.Set(520)
			h.SettleFrames(3)
			if dots := countSeparatorDots(h); dots != 2 {
				t.Fatalf("widening row should restore separator dot on both rows, got %d", dots)
			}
		})
	}
}

func TestRowContextShapingEdgesGapAndLetterSpacing(t *testing.T) {
	// 1. SDK single-line shaping edge cases + same-ID replacement + hover/selection stability.
	t.Run("shaping-edges-and-replacement", func(t *testing.T) {
		var st list.State
		rowW := ui.NewSignal(float32(360))
		selectedSig := ui.NewSignal("")
		itemsSig := ui.NewSignalFunc([]list.Item{{ID: "row", Title: "Title", Context: "i\nnext"}}, nil)
		var measure func(string) float32
		var titleW, dotW float32

		h := testkit.New(t, func() {
			c := ui.Current()
			tok := theme.TokensOf().Peek()
			capAttr := s.Of(s.Font(tok.Typography.UIFont), s.FontSize(tok.Typography.Caption))
			measure = func(str string) float32 { return c.ShapeText(str, capAttr, 0).Width }
			titleW = c.ShapeText("Title", s.Of(s.Font(tok.Typography.UIFont), s.FontSize(tok.Typography.Label), s.FontWeight(s.Medium)), 0).Width
			dotW = measure("·")
			list.List(&st, itemsSig, list.Options{
				Label:      prop.Str("Edges"),
				SelectedID: selectedSig.Get,
				OnSelect:   selectedSig.Set,
				OnActivate: func(string) {},
			}).Style(s.Dynamic(func() s.Attr { return s.Width(rowW.Get()) }))
		}, testkit.WithSize(420, 80))

		// Overhead for single item without leading/trailing/actions: row horizontal padding 12.
		// Context slot starts after titleW + 6 (dot MarginStart) + dotW + 5 (ctxRow Gap).
		setAvail := func(avail float32) {
			rowW.Set(12 + titleW + 6 + dotW + 5 + avail)
			h.SettleFrames(3)
		}

		// "i\nnext": enough room for "i" alone but NOT "i…" must hide dot; enough for "i…" shows dot.
		iW := measure("i")
		iEllW := measure("i…")
		setAvail((iW + iEllW) / 2)
		if dots := countSeparatorDots(h); dots != 0 {
			t.Fatalf("\"i\\nnext\" at width between \"i\" (%.1f) and \"i…\" (%.1f) showed %d dot(s)", iW, iEllW, dots)
		}
		// Same-ID replacement from "i\nnext" to "i" (untruncated) at the same width reveals dot.
		itemsSig.Set([]list.Item{{ID: "row", Title: "Title", Context: "i"}})
		h.SettleFrames(3)
		if dots := countSeparatorDots(h); dots != 1 {
			t.Fatalf("same-ID replacement to untruncated \"i\" should show dot, got %d", dots)
		}
		itemsSig.Set([]list.Item{{ID: "row", Title: "Title", Context: "i\nnext"}})
		setAvail(iEllW + 1.5)
		if dots := countSeparatorDots(h); dots != 1 {
			t.Fatalf("\"i\\nnext\" at width fitting \"i…\" (%.1f) should show dot, got %d", iEllW, dots)
		}

		// Leading zero-width space: fitting only "\u200b…" must hide dot; fitting "\u200bh…" shows dot.
		ellW := measure("…")
		hEllW := measure("h…")
		itemsSig.Set([]list.Item{{ID: "row", Title: "Title", Context: "\u200bhello"}})
		setAvail(ellW + 0.5)
		if dots := countSeparatorDots(h); dots != 0 {
			t.Fatalf("leading ZWSP fitting only ellipsis showed %d dot(s)", dots)
		}
		setAvail(hEllW + 2)
		if dots := countSeparatorDots(h); dots != 1 {
			t.Fatalf("leading ZWSP with room for \"h…\" should show dot, got %d", dots)
		}

		// Regional-indicator flag & skin-tone emoji graphemes must not split or leak an orphaned dot.
		for _, tc := range []struct {
			name, ctx, grapheme string
		}{
			{"flag", "🇺🇸 hello", "🇺🇸"},
			{"skin-tone", "👍🏽 hello", "👍🏽"},
		} {
			gEllW := measure(tc.grapheme + "…")
			itemsSig.Set([]list.Item{{ID: "row", Title: "Title", Context: tc.ctx}})
			setAvail((ellW + gEllW) / 2)
			if dots := countSeparatorDots(h); dots != 0 {
				t.Fatalf("%s at width between ellipsis and full grapheme+ellipsis showed %d dot(s)", tc.name, dots)
			}
			setAvail(gEllW + 2)
			if dots := countSeparatorDots(h); dots != 1 {
				t.Fatalf("%s with room for grapheme+ellipsis should show dot, got %d", tc.name, dots)
			}
		}

		// Blank, invisible-only, and leading-newline contexts hide dot even at wide widths.
		rowW.Set(360)
		for _, blank := range []string{"   ", "\nsecond", "\r\nsecond", "\u200b\u200c\ufeff"} {
			itemsSig.Set([]list.Item{{ID: "row", Title: "Title", Context: blank}})
			h.SettleFrames(3)
			if dots := countSeparatorDots(h); dots != 0 {
				t.Fatalf("invisible first-line context %q showed %d dot(s) at wide width", blank, dots)
			}
		}

		// Same-ID replacement clearing context -> restoring readable context + hover/selection stability.
		itemsSig.Set([]list.Item{{ID: "row", Title: "Title", Context: ""}})
		h.SettleFrames(3)
		if dots := countSeparatorDots(h); dots != 0 {
			t.Fatalf("empty context after same-ID replacement showed %d dot(s)", dots)
		}
		itemsSig.Set([]list.Item{{ID: "row", Title: "Title", Context: "Readable"}})
		h.SettleFrames(3)
		if dots := countSeparatorDots(h); dots != 1 {
			t.Fatalf("restored readable context after same-ID replacement should show dot, got %d", dots)
		}
		btn := h.MustAccessByRole(ui.RoleButton, "Title")
		h.MoveTo(btn.Bounds.Center())
		selectedSig.Set("row")
		h.Frame()
		if dots := countSeparatorDots(h); dots != 1 {
			t.Fatalf("hover/selection disturbed dot visibility, got %d", dots)
		}
		testkit.AssertZeroIdleRepaints(t, h, 80)
	})

	// 2. Hidden context must not steal a 6-DIP flex gap from a long title.
	t.Run("hidden-context-no-extra-gap", func(t *testing.T) {
		var st list.State
		const longTitle = "Very long title that fills the entire narrow content slot without room for context"
		items := []list.Item{
			{ID: "plain", Title: longTitle + " A"},
			{ID: "with-ctx", Title: longTitle + " B", Context: "Hidden secondary metadata"},
		}
		h := testkit.New(t, func() {
			list.List(&st, items, list.Options{
				Label:      prop.Str("Gap check"),
				OnActivate: func(string) {},
			}).Style(s.Width(200))
		}, testkit.WithSize(220, 80))
		h.SettleFrames(3)

		plainBtn := h.MustAccessByRole(ui.RoleButton, items[0].Title)
		ctxBtn := h.MustAccessByRole(ui.RoleButton, items[1].Title)
		if math.Abs(float64(plainBtn.Bounds.W-ctxBtn.Bounds.W)) > 0.5 {
			t.Fatalf("hidden context stole title width: plain=%.1f withCtx=%.1f", plainBtn.Bounds.W, ctxBtn.Bounds.W)
		}
		if dots := countSeparatorDots(h); dots != 0 {
			t.Fatalf("expected 0 dots when context hidden, got %d", dots)
		}
	})

	// 3. Ancestor LetterSpacing must not desynchronize row text rendering from measurement.
	t.Run("parent-typography", func(t *testing.T) {
		parentFont := ui.NewSignal("")
		var st list.State
		var measuredTitle, dotW, cEllW float32
		rowW := ui.NewSignal(float32(260))
		items := []list.Item{
			{ID: "a", Title: "Alpha beta", Context: "Check controls"},
		}
		h := testkit.New(t, func() {
			c := ui.Current()
			tok := theme.TokensOf().Peek()
			capAttr := s.Of(s.Font(tok.Typography.UIFont), s.FontSize(tok.Typography.Caption))
			measuredTitle = c.ShapeText(items[0].Title, s.Of(
				s.Font(tok.Typography.UIFont),
				s.FontSize(tok.Typography.Label),
				s.FontWeight(s.Medium),
			), 0).Width
			dotW = c.ShapeText("·", capAttr, 0).Width
			cEllW = c.ShapeText("C…", capAttr, 0).Width
			ui.Column().Style(s.Width(280), s.Font(parentFont.Get), s.LetterSpacing(4)).Children(func() {
				list.List(&st, items, list.Options{
					Label:      prop.Str("Tracked"),
					OnActivate: func(string) {},
				}).Style(s.Dynamic(func() s.Attr { return s.Width(rowW.Get()) }))
			})
		}, testkit.WithSize(300, 60))

		// Tight width: fits title + bare separator, not "C…" -> dot hides, title stays untruncated.
		rowW.Set(12 + measuredTitle + 6 + dotW + 5 + cEllW*0.5)
		h.SettleFrames(3)
		if dots := countSeparatorDots(h); dots != 0 {
			t.Fatalf("expected tight row under ancestor LetterSpacing to hide dot, got %d", dots)
		}
		titleBtn := h.MustAccessByRole(ui.RoleButton, items[0].Title)
		if math.Abs(float64(titleBtn.Bounds.W-measuredTitle)) > 1 {
			t.Fatalf("title width %.1f drifted from measured width %.1f under ancestor LetterSpacing", titleBtn.Bounds.W, measuredTitle)
		}
		if strings.Contains(titleBtn.Description, items[0].Title) || !strings.Contains(titleBtn.Description, items[0].Context) {
			t.Fatalf("unexpected description for untruncated title with hidden context: %q", titleBtn.Description)
		}
		// Widening just enough for "C…" restores the dot and context cleanly.
		rowW.Set(12 + measuredTitle + 6 + dotW + 5 + cEllW + 2)
		h.SettleFrames(3)
		if dots := countSeparatorDots(h); dots != 1 {
			t.Fatalf("expected row fitting \"C…\" under ancestor LetterSpacing to show dot, got %d", dots)
		}
		before := bytes.Clone(h.Image().Pix)
		parentFont.Set("monospace")
		h.SettleFrames(3)
		if !bytes.Equal(before, h.Image().Pix) {
			t.Fatal("parent font changed the measured title or context")
		}
	})
}
