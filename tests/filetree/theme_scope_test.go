package filetree_test

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFileTreeNestedWithAppearanceIsolatesWindowAndRestoresTrailing(t *testing.T) {
	lightA := theme.NewAppearance(theme.AppearanceOptions{
		Mode:        theme.AppearanceLight,
		LightPreset: theme.PresetPaperSlate,
	})
	darkB := theme.NewAppearance(theme.AppearanceOptions{
		Mode:         theme.AppearanceDark,
		DarkPreset:   theme.PresetMidnightSlate,
		HighContrast: true,
	})
	wantDarkAccent := darkB.Tokens().AccentSeed()
	wantLightBg := lightA.Theme.Background

	nodes := make([]*filetree.FileNode, 0, 24)
	for i := range 24 {
		id := fmt.Sprintf("f-%02d", i)
		nodes = append(nodes, &filetree.FileNode{
			ID:   id,
			Name: fmt.Sprintf("file_%02d.go", i),
			Path: "/workspace/" + id + ".go",
		})
	}
	state := filetree.State{
		Selected: "f-00",
		Nodes:    nodes,
	}

	var (
		siblingApp      *theme.Appearance
		siblingTheme    *ui.Theme
		siblingMode     theme.AppearanceMode
		trailingApp     *theme.Appearance
		trailingAccent  ui.Color
		trailingOptions theme.AppearanceOptions
		trailingCalls   int
	)

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, lightA)
		ui.Column(c).Fill().Padding(16).Gap(8).Children(func() {
			theme.WithAppearance(c, darkB, func() {
				filetree.FileTree(c, &state, filetree.Options{
					HideHeader:    true,
					Height:        140,
					TrailingWidth: 64,
					Trailing: func(item filetree.Item) {
						trailingCalls++
						trailingApp = theme.AppearanceOf(c)
						trailingAccent = theme.TokensOf(c).AccentSeed()
						if trailingApp != nil {
							trailingOptions = trailingApp.Options
						}
						badge.Badge(c, badge.Options{
							Label: item.ID,
							Tone:  badge.BadgeAccent,
						})
					},
				})
			})
			ui.Row(c).FillWidth().Height(28).Children(func() {
				siblingApp = theme.AppearanceOf(c)
				siblingTheme = c.Theme()
				siblingMode = theme.TokensOf(c).Mode
				ui.Text(c, "After tree")
			})
		})
	}, 420, 240)
	tt.Frame()
	tt.Frame()

	if trailingCalls == 0 {
		t.Fatal("expected FileTree Trailing callback to run for visible rows")
	}
	if siblingApp != lightA {
		t.Fatalf("sibling AppearanceOf = %p, want root lightA %p", siblingApp, lightA)
	}
	if siblingTheme != lightA.Theme {
		t.Fatalf("sibling c.Theme() = %p, want root lightA.Theme %p", siblingTheme, lightA.Theme)
	}
	if siblingMode != theme.AppearanceLight {
		t.Fatalf("sibling theme mode = %v, want %v", siblingMode, theme.AppearanceLight)
	}
	if trailingApp != darkB {
		t.Fatalf("Trailing AppearanceOf = %p, want nested darkB %p", trailingApp, darkB)
	}
	if trailingOptions != darkB.Options {
		t.Fatalf("Trailing Appearance.Options = %+v, want %+v", trailingOptions, darkB.Options)
	}
	if trailingAccent != wantDarkAccent {
		t.Fatalf("Trailing AccentSeed = %v, want darkB AccentSeed %v", trailingAccent, wantDarkAccent)
	}

	// Verify the window root background pixel remained lightA (not mutated to darkB).
	gotPixel := tt.Image().RGBAAt(2, 2)
	wantPixel := color.RGBA{R: wantLightBg.R, G: wantLightBg.G, B: wantLightBg.B, A: 255}
	if gotPixel != wantPixel {
		t.Fatalf("root corner pixel = %v, want lightA background %v", gotPixel, wantPixel)
	}

	// Scroll to trigger late/deferred row construction and re-verify Trailing & sibling.
	trailingCalls = 0
	tt.Wheel(120, 80, 0, 260)
	tt.Frame()
	if trailingCalls == 0 {
		t.Fatal("expected scrolled FileTree rows to invoke Trailing")
	}
	if siblingApp != lightA || siblingTheme != lightA.Theme {
		t.Fatalf("after scroll: sibling leaked theme app=%p theme=%p", siblingApp, siblingTheme)
	}
	if trailingApp != darkB || trailingAccent != wantDarkAccent || trailingOptions != darkB.Options {
		t.Fatalf("after scroll: deferred Trailing lost nested appearance: app=%p accent=%v opts=%+v",
			trailingApp, trailingAccent, trailingOptions)
	}
}

func TestFileTreeRootLevelTrailingPreservesAccentAndOverlay(t *testing.T) {
	t.Run("adopted", func(t *testing.T) {
		for _, mode := range []theme.AppearanceMode{
			theme.AppearanceLight,
			theme.AppearanceDark,
			theme.AppearanceBlack,
		} {
			t.Run(string(mode), func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				wantAccent := app.Tokens().AccentSeed()
				state := filetree.State{
					Selected: "a",
					Nodes: []*filetree.FileNode{
						{ID: "a", Name: "alpha.go", Path: "/alpha.go"},
						{ID: "b", Name: "beta.go", Path: "/beta.go"},
					},
				}
				var gotApp *theme.Appearance
				var gotAccent ui.Color
				var gotMode theme.AppearanceMode
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, app)
					filetree.FileTree(c, &state, filetree.Options{
						HideHeader:    true,
						Height:        120,
						TrailingWidth: 48,
						Trailing: func(item filetree.Item) {
							gotApp = theme.AppearanceOf(c)
							tok := theme.TokensOf(c)
							gotAccent = tok.AccentSeed()
							gotMode = tok.Mode
							badge.Badge(c, badge.Options{Label: item.ID, Tone: badge.BadgeAccent})
						},
					})
				}, 320, 160)
				tt.Frame()
				if gotApp != app {
					t.Fatalf("root Trailing AppearanceOf = %p, want %p", gotApp, app)
				}
				if gotAccent != wantAccent {
					t.Fatalf("root Trailing AccentSeed = %v, want %v", gotAccent, wantAccent)
				}
				if gotMode != mode {
					t.Fatalf("root Trailing Mode = %v, want %v", gotMode, mode)
				}
			})
		}
	})

	t.Run("unadopted", func(t *testing.T) {
		state := filetree.State{
			Selected: "a",
			Nodes: []*filetree.FileNode{
				{ID: "a", Name: "alpha.go", Path: "/alpha.go"},
			},
		}
		var rootAccent, rootOverlay, trailingAccent, trailingOverlay ui.Color
		tt := ui.NewTester(func(c *ui.Context) {
			rootTok := theme.TokensOf(c)
			rootAccent = rootTok.AccentSeed()
			rootOverlay = rootTok.Surface.Overlay
			filetree.FileTree(c, &state, filetree.Options{
				HideHeader:    true,
				Height:        120,
				TrailingWidth: 48,
				Trailing: func(item filetree.Item) {
					tok := theme.TokensOf(c)
					trailingAccent = tok.AccentSeed()
					trailingOverlay = tok.Surface.Overlay
					ui.Text(c, item.ID)
				},
			})
		}, 320, 160)
		tt.Frame()
		if trailingAccent != rootAccent {
			t.Fatalf("unadopted Trailing AccentSeed = %v, want root %v", trailingAccent, rootAccent)
		}
		if trailingOverlay != rootOverlay {
			t.Fatalf("unadopted Trailing Overlay = %v, want root %v", trailingOverlay, rootOverlay)
		}
	})

	t.Run("unadopted-deferred-sibling-isolation", func(t *testing.T) {
		for _, reduceTransparency := range []bool{false, true} {
			t.Run(fmt.Sprintf("reduceTransparency=%t", reduceTransparency), func(t *testing.T) {
				treeState := filetree.State{
					Selected: "a",
					Nodes: []*filetree.FileNode{
						{ID: "a", Name: "alpha.go", Path: "/alpha.go"},
						{ID: "b", Name: "beta.go", Path: "/beta.go"},
					},
				}
				var listState ui.ListState
				var (
					rootOverlay    ui.Color
					siblingApp     *theme.Appearance
					siblingOverlay ui.Color
					siblingCalls   int
				)
				tt := ui.NewTesterWith(func(c *ui.Context) {
					rootOverlay = theme.TokensOf(c).Surface.Overlay
					ui.Column(c).Fill().Gap(8).Children(func() {
						filetree.FileTree(c, &treeState, filetree.Options{
							HideHeader: true,
							Height:     90,
						})
						// Build a native List after FileTree so its deferred rows lay
						// out in the same pass after FileTree's own rows.
						ui.List(c, &listState, 6, func(i int) {
							siblingCalls++
							siblingApp = theme.AppearanceOf(c)
							siblingOverlay = theme.TokensOf(c).Surface.Overlay
							ui.Text(c, fmt.Sprintf("item-%d", i)).Height(24)
						}).Height(100).FillWidth()
					})
				}, 320, 220, ui.TesterOptions{
					Preferences: ui.Preferences{ReduceTransparency: reduceTransparency},
				})
				tt.Frame()
				tt.Frame()
				if siblingCalls == 0 {
					t.Fatal("expected deferred sibling list rows to build")
				}
				if siblingApp != nil {
					t.Fatalf("unadopted sibling list row leaked AppearanceOf = %p, want nil", siblingApp)
				}
				if siblingOverlay != rootOverlay {
					t.Fatalf("unadopted sibling list row Overlay = %v, want native %v", siblingOverlay, rootOverlay)
				}
			})
		}
	})
}
