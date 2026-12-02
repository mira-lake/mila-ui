package theme_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filter"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/searchresults"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAppearanceColumns(t *testing.T) {
	root := theme.NewAppearance(theme.AppearanceOptions{})
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, Radius: theme.RadiusSharp})
	oled := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true})
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, root)
		ui.Row(c).Children(func() {
			for _, a := range []*theme.Appearance{root, dark, oled} {
				theme.WithAppearance(c, a, func() {
					if theme.TokensOf(c) != a.Tokens() {
						t.Fatal("column tokens")
					}
					ui.Box(c).Size(80, 50).Background(theme.TokensOf(c).Surface.Canvas)
				})
				if theme.AppearanceOf(c) != root {
					t.Fatal("column scope leaked")
				}
			}
		})
	}, 400, 150)
	for i, app := range []*theme.Appearance{root, dark, oled} {
		if got := tt.Image().RGBAAt(i*80+40, 25); got != rgbaOf(app.Tokens().Surface.Canvas) {
			t.Errorf("column %d: %v", i, got)
		}
	}
}

func BenchmarkEmptyAppearanceFrame(b *testing.B) {
	tt := ui.NewTester(func(c *ui.Context) {
		theme.WithAppearance(c, nil, func() { ui.Box(c) })
	}, 40, 40)
	b.ReportAllocs()
	for b.Loop() {
		tt.Frame()
	}
}

func TestAppearanceRecoveryPreservesSibling(t *testing.T) {
	root := theme.NewAppearance(theme.AppearanceOptions{})
	for _, tc := range []struct {
		name string
		app  *theme.Appearance
	}{{"nil", nil}, {"empty", &theme.Appearance{}}, {"themed", theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})}} {
		t.Run(tc.name, func(t *testing.T) {
			failure := new(int)
			var recovered any
			var id uint64
			var sentinel *int
			unwind := false
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, root)
				func() {
					defer func() { recovered = recover() }()
					theme.WithAppearance(c, tc.app, func() {
						if unwind {
							panic(failure)
						}
					})
				}()
				sibling := ui.Box(c.Key("sibling"))
				id = sibling.ID()
				sentinel = ui.Local(sibling, "value", func() int { return 0 })
				if c.Theme() != root.Theme || theme.AppearanceOf(c) != root {
					t.Fatal("sibling lost the parent appearance")
				}
			}, 160, 120)
			wantID := id
			*sentinel = 42
			unwind = true
			tt.Frame()
			if recovered != failure || id != wantID || *sentinel != 42 {
				t.Fatalf("recovered %v, sibling ID %x (want %x), local %d (want 42)", recovered, id, wantID, *sentinel)
			}
		})
	}
}

func TestScopedOverlayBodies(t *testing.T) {
	for _, kind := range []string{"dialog", "popover", "helptip", "hovercard"} {
		t.Run(kind, func(t *testing.T) {
			root := theme.NewAppearance(theme.AppearanceOptions{})
			sub := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, Radius: theme.RadiusSoft, Tint: theme.TintPercent(0)})
			open := true
			seen := false
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, root)
				theme.WithAppearance(c, sub, func() {
					body := func() {
						seen = true
						if theme.AppearanceOf(c) != sub || theme.TokensOf(c) != sub.Tokens() {
							t.Fatal("portal lost subtree appearance")
						}
						ui.Text(c, "Scoped")
					}
					switch kind {
					case "dialog":
						surface.Dialog(c, &open, surface.DialogOptions{Title: "Scoped"}, body, nil, nil)
					case "helptip":
						helptip.HelpTip(c, helptip.Options{Open: &open, Label: "Help", Sections: []helptip.Section{{Body: body}}})
					case "hovercard":
						anchor := ui.Button(c, "Hover")
						hovercard.HoverCard(c, anchor, hovercard.Options{Label: "Hover content", OpenDelay: -1}, body)
					default:
						anchor := ui.Button(c, "Open")
						surface.PopoverWith(c, anchor, &open, surface.PopoverOptions{}, body)
					}
				})
			}, 400, 300)
			if kind == "hovercard" {
				a, ok := tt.AccessByRole(ui.RoleButton, "Hover")
				if !ok {
					t.Fatal("hover trigger")
				}
				tt.Move(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
				tt.Advance(time.Second)
			}
			tt.Frame()
			if !seen {
				t.Fatal("overlay did not build")
			}
		})
	}
}

func TestScopeRecoveryAndPassReset(t *testing.T) {
	root := theme.NewAppearance(theme.AppearanceOptions{})
	var siblings [20]*theme.Appearance
	for i := range siblings {
		siblings[i] = theme.NewAppearance(theme.AppearanceOptions{Radius: theme.RadiusStyle(i % 3), Tint: theme.TintPercent(float32(i)), HighContrast: i%2 == 0})
		siblings[i].Theme.Background = root.Theme.Background
	}
	adopted := true
	tt := ui.NewTester(func(c *ui.Context) {
		if adopted {
			theme.Adopt(c, root)
			for _, a := range siblings {
				theme.WithAppearance(c, a, func() {
					if theme.AppearanceOf(c) != a || theme.TokensOf(c) != a.Tokens() {
						t.Fatal("same-canvas appearance mismatch")
					}
				})
			}
			func() {
				defer func() {
					if recover() != "unwind" {
						t.Fatal("lost panic")
					}
				}()
				theme.WithAppearance(c, siblings[0], func() { panic("unwind") })
			}()
			if theme.AppearanceOf(c) != root || c.Theme() != root.Theme {
				t.Fatal("panic leaked appearance")
			}
		} else {
			for _, a := range siblings {
				ui.Themed(c, a.Theme).Children(func() {
					if theme.AppearanceOf(c) != nil {
						t.Fatal("previous pass binding leaked")
					}
				})
			}
		}
	}, 200, 120)
	adopted = false
	tt.Frame()
}

func TestQuietShellInheritance(t *testing.T) {
	sub := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, DarkPreset: theme.PresetGraphiteEmber, Radius: theme.RadiusSoft, Tint: theme.TintPercent(100)})
	light := theme.NewAppearance(theme.AppearanceOptions{})
	for _, kind := range []string{"list", "search", "directory", "filter", "menu"} {
		t.Run(kind, func(t *testing.T) {
			render := func(root *theme.Appearance) []byte {
				var ls list.State
				var nav messagenav.State
				var search searchresults.State
				doc := searchresults.NewDocument("doc", "v", "Source", "src/main.go", "source")
				result, err := searchresults.NewResult("match", doc, searchresults.Range{End: 6})
				if err != nil {
					t.Fatal(err)
				}
				if !search.Apply(search.Begin("source"), searchresults.Batch{Results: []searchresults.Result{result}, Complete: true}) {
					t.Fatal("batch rejected")
				}
				var facets filter.State
				opened := false
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, root)
					theme.WithAppearance(c, sub, func() {
						ui.Column(c).Fill().Background(sub.Tokens().Surface.Canvas).Children(func() {
							switch kind {
							case "list":
								list.List(c, &ls, []list.Item{{ID: "a", Title: "Source", Trailing: func(c *ui.Context) {
									if theme.TokensOf(c) != sub.Tokens() {
										t.Fatal("row slot lost appearance")
									}
									ui.Text(c, "Info")
								}}}, list.Options{Bordered: true})
							case "search":
								searchresults.Panel(c, &search, searchresults.Options{Width: 800, Height: 300, Preview: func(c *ui.Context, _ searchresults.Preview) ui.Element {
									if theme.TokensOf(c) != sub.Tokens() {
										t.Fatal("preview lost appearance")
									}
									return ui.Text(c, "Preview")
								}})
							case "directory":
								messagenav.Directory(c, &nav, []messagenav.Entry{{ID: "a", Label: "Source", Round: 1}}, messagenav.DirectoryOptions{Options: messagenav.Options{ActiveID: "a"}})
							case "filter":
								filter.Editor(c, &facets, nil, []filter.Field{{ID: "kind", Label: "Kind", Kind: filter.Choice, Operators: []filter.Operator{{ID: "eq", Label: "Is"}}, Options: []filter.Option{{ID: "one", Label: "One"}}}}, filter.Options{Labels: filter.Labels{Add: "Options"}, OnChange: func([]filter.Condition) {}})
							case "menu":
								menu.DropdownMenu(c, &opened, []menu.MenuGroup{{Items: []menu.Entry{{ID: "a", Label: "Source"}}}}, menu.Options{Label: "Options"})
							}
						})
					}).Fill()
				}, 800, 360)
				if kind == "filter" || kind == "menu" {
					if err := tt.Click("Options"); err != nil {
						t.Fatal(err)
					}
					tt.Frame()
					if kind == "menu" && !opened || kind == "filter" && !tt.HasText("Kind") {
						t.Fatal("popup closed")
					}
				}
				tt.Advance(time.Second)
				return bytes.Clone(tt.Image().Pix)
			}
			if !bytes.Equal(render(sub), render(light)) {
				t.Fatal("subtree pixels changed with window appearance")
			}
		})
	}
}
