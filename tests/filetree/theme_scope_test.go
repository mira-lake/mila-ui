package filetree_test

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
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
		siblingMode    theme.AppearanceMode
		siblingHC      bool
		trailingMode   theme.AppearanceMode
		trailingHC     bool
		trailingAccent s.Color
		trailingCalls  int
	)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
			theme.WithAppearance(darkB, func() {
				filetree.FileTree(&state, filetree.Options{
					HideHeader:    true,
					Height:        140,
					TrailingWidth: 64,
					Trailing: func(item filetree.Item) {
						trailingCalls++
						tok := theme.TokensOf().Peek()
						trailingMode = tok.Mode
						trailingHC = tok.HighContrast
						trailingAccent = tok.AccentSeed()
						badge.Badge(badge.Options{
							Label: prop.Str(item.ID),
							Tone:  func() badge.Tone { return badge.BadgeAccent },
						})
					},
				})
			})
			ui.Row().Style(s.Width(s.Fill), s.Height(28)).Children(func() {
				tok := theme.TokensOf().Peek()
				siblingMode = tok.Mode
				siblingHC = tok.HighContrast
				ui.Text("After tree")
			})
		})
	}, testkit.WithSize(420, 240), testkit.WithAppearanceOptions(lightA.Options))
	h.Frame()
	h.Frame()

	if trailingCalls == 0 {
		t.Fatal("expected FileTree Trailing callback to run for visible rows")
	}
	if siblingMode != theme.AppearanceLight || siblingHC {
		t.Fatalf("sibling tokens leaked darkB: mode=%v hc=%t", siblingMode, siblingHC)
	}
	if trailingMode != theme.AppearanceDark || !trailingHC {
		t.Fatalf("Trailing tokens lost nested darkB: mode=%v hc=%t", trailingMode, trailingHC)
	}
	if trailingAccent != wantDarkAccent {
		t.Fatalf("Trailing AccentSeed = %v, want darkB AccentSeed %v", trailingAccent, wantDarkAccent)
	}

	// Verify the window root background pixel remained lightA (not mutated to darkB).
	gotPixel := h.Image().RGBAAt(2, 2)
	wantPixel := color.RGBA{R: wantLightBg.R, G: wantLightBg.G, B: wantLightBg.B, A: 255}
	if gotPixel != wantPixel {
		t.Fatalf("root corner pixel = %v, want lightA background %v", gotPixel, wantPixel)
	}

	// Scroll to trigger deferred row construction and re-verify Trailing & sibling.
	trailingCalls = 0
	h.Scroll(ui.Point{X: 120, Y: 80}, 0, 260)
	h.Frame()
	if trailingCalls == 0 {
		t.Fatal("expected scrolled FileTree rows to invoke Trailing")
	}
	if trailingMode != theme.AppearanceDark || !trailingHC || trailingAccent != wantDarkAccent {
		t.Fatalf("after scroll: deferred Trailing lost nested appearance: mode=%v hc=%t accent=%v",
			trailingMode, trailingHC, trailingAccent)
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
				var gotAccent s.Color
				var gotMode theme.AppearanceMode
				h := testkit.New(t, func() {
					filetree.FileTree(&state, filetree.Options{
						HideHeader:    true,
						Height:        120,
						TrailingWidth: 48,
						Trailing: func(item filetree.Item) {
							tok := theme.TokensOf().Peek()
							gotAccent = tok.AccentSeed()
							gotMode = tok.Mode
							badge.Badge(badge.Options{Label: prop.Str(item.ID), Tone: func() badge.Tone { return badge.BadgeAccent }})
						},
					})
				}, testkit.WithSize(320, 160), testkit.WithMode(mode))
				h.Frame()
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
		var rootAccent, rootOverlay, trailingAccent, trailingOverlay s.Color
		h := testkit.New(t, func() {
			rootTok := theme.TokensOf().Peek()
			rootAccent = rootTok.AccentSeed()
			rootOverlay = rootTok.Surface.Overlay
			filetree.FileTree(&state, filetree.Options{
				HideHeader:    true,
				Height:        120,
				TrailingWidth: 48,
				Trailing: func(item filetree.Item) {
					tok := theme.TokensOf().Peek()
					trailingAccent = tok.AccentSeed()
					trailingOverlay = tok.Surface.Overlay
					ui.Text(item.ID)
				},
			})
		}, testkit.WithSize(320, 160), testkit.WithoutTheme())
		h.Frame()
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
				items := []int{0, 1, 2, 3, 4, 5}
				var (
					rootOverlay    s.Color
					siblingOverlay s.Color
					siblingCalls   int
				)
				h := testkit.New(t, func() {
					rootOverlay = theme.TokensOf().Peek().Surface.Overlay
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(func() {
						filetree.FileTree(&treeState, filetree.Options{
							HideHeader: true,
							Height:     90,
						})
						ui.List(items, func(i int) int { return i }, func(i int, _ ui.ListRow) {
							siblingCalls++
							siblingOverlay = theme.TokensOf().Peek().Surface.Overlay
							ui.Text(fmt.Sprintf("item-%d", i)).Style(s.Height(24))
						}).Style(s.Height(100), s.Width(s.Fill))
					})
				}, testkit.WithSize(320, 220), testkit.WithoutTheme(), testkit.WithPreferences(ui.Preferences{ReduceTransparency: reduceTransparency}))
				h.Frame()
				h.Frame()
				if siblingCalls == 0 {
					t.Fatal("expected deferred sibling list rows to build")
				}
				if siblingOverlay != rootOverlay {
					t.Fatalf("unadopted sibling list row Overlay = %v, want native %v", siblingOverlay, rootOverlay)
				}
			})
		}
	})
}
