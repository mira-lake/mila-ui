package composer_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"image"
	"image/color"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/goal"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

var composerRecipeNames = map[string]bool{
	"ApplyControl":         true,
	"ApplyDisabled":        true,
	"ApplyFloating":        true,
	"ApplyInset":           true,
	"ApplyInteractive":     true,
	"ApplyPanel":           true,
	"ApplyToneInteractive": true,
	"ApplyToneSurface":     true,
}

var allowedComposerRadiusRoles = map[string]bool{
	"Micro": true, "Small": true, "Control": true, "Card": true, "Panel": true, "Pill": true,
}

var (
	composerPrepFormatOnce sync.Once
	composerPrepProbe      atomic.Pointer[composerDecodeProbe]
)

type composerDecodeProbe struct {
	started chan struct{}
	release chan struct{}
}

func blockComposerPreparation(t *testing.T) *composerDecodeProbe {
	t.Helper()
	composerPrepFormatOnce.Do(func() {
		image.RegisterFormat("mila-composer-prep", "mila-comp-prep", func(io.Reader) (image.Image, error) {
			return image.NewRGBA(image.Rect(0, 0, 2, 2)), nil
		}, func(io.Reader) (image.Config, error) {
			if p := composerPrepProbe.Load(); p != nil {
				p.started <- struct{}{}
				<-p.release
			}
			return image.Config{ColorModel: color.RGBAModel, Width: 2, Height: 2}, nil
		})
	})
	p := &composerDecodeProbe{
		started: make(chan struct{}, 8),
		release: make(chan struct{}),
	}
	composerPrepProbe.Store(p)
	t.Cleanup(func() { composerPrepProbe.Store(nil) })
	return p
}

func TestComposerShapeAndTokenSourceContracts(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "x", "composer", "*.go"))
	if err != nil {
		t.Fatalf("glob x/composer: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("expected x/composer source files")
	}

	fset := token.NewFileSet()
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		baseName := filepath.Base(path)

		var checkBlock func(stmts []ast.Stmt, funcName string)
		checkExpr := func(expr ast.Expr, funcName string) {
			ast.Inspect(expr, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				pos := fset.Position(call.Pos())

				switch sel.Sel.Name {
				case "ApplyFloating":
					if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "theme" {
						t.Errorf("%s:%d: use the resolved tokens to apply the floating recipe", baseName, pos.Line)
					}
				case "Radius":
					// 1. Forbid chained post-recipe .Radius(...) overrides.
					if inner, ok := sel.X.(*ast.CallExpr); ok {
						if innerSel, ok := inner.Fun.(*ast.SelectorExpr); ok && composerRecipeNames[innerSel.Sel.Name] {
							t.Errorf("%s:%d: post-recipe .Radius(...) override after %s", baseName, pos.Line, innerSel.Sel.Name)
						}
					}
					// 2. Every .Radius(...) argument must come from the theme radius
					// scale or a named geometry value.
					for _, arg := range call.Args {
						if !isAllowedThemeRadiusArg(arg) {
							t.Errorf("%s:%d: non-theme radius argument in .Radius(...)", baseName, pos.Line)
						}
					}
				case "TokensFor":
					// 3. Preserve resolved adopted Appearance tokens everywhere
					// outside appearance.go:composerTokens.
					if !(baseName == "appearance.go" && funcName == "composerTokens") {
						t.Errorf("%s:%d: direct %s(...) in %s bypasses adopted Appearance tokens", baseName, pos.Line, sel.Sel.Name, funcName)
					}
				case "Theme":
					if !(baseName == "appearance.go" && funcName == "composerTokens") {
						t.Errorf("%s:%d: direct Theme() access in %s bypasses adopted Appearance tokens", baseName, pos.Line, funcName)
					}
				}
				return true
			})
		}

		checkBlock = func(stmts []ast.Stmt, funcName string) {
			styledIdents := map[string]string{}
			for _, stmt := range stmts {
				if es, ok := stmt.(*ast.ExprStmt); ok {
					if call, ok := es.X.(*ast.CallExpr); ok {
						if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
							if composerRecipeNames[sel.Sel.Name] && len(call.Args) > 0 {
								if id, ok := call.Args[0].(*ast.Ident); ok {
									styledIdents[id.Name] = sel.Sel.Name
								}
							} else if sel.Sel.Name == "Radius" {
								if id, ok := sel.X.(*ast.Ident); ok {
									if recipe, exists := styledIdents[id.Name]; exists {
										pos := fset.Position(call.Pos())
										t.Errorf("%s:%d: sequential .Radius(...) override on %s after %s", baseName, pos.Line, id.Name, recipe)
									}
								}
							}
						}
					}
				}
				ast.Inspect(stmt, func(n ast.Node) bool {
					switch node := n.(type) {
					case *ast.BlockStmt:
						if node != nil {
							checkBlock(node.List, funcName)
						}
						return false
					case ast.Expr:
						checkExpr(node, funcName)
						return false
					}
					return true
				})
			}
		}

		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				if d.Tok != token.CONST {
					continue
				}
				for _, spec := range d.Specs {
					vs, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for i, name := range vs.Names {
						if !strings.Contains(strings.ToLower(name.Name), "radius") {
							continue
						}
						if i < len(vs.Values) && !isAllowedThemeRadiusArg(vs.Values[i]) {
							pos := fset.Position(vs.Values[i].Pos())
							t.Errorf("%s:%d: non-theme radius constant %s", baseName, pos.Line, name.Name)
						}
					}
				}
			case *ast.FuncDecl:
				if d.Body != nil {
					checkBlock(d.Body.List, d.Name.Name)
				}
			}
		}
	}
}

func isAllowedThemeRadiusArg(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.SelectorExpr:
		switch x := e.X.(type) {
		case *ast.Ident:
			return x.Name == "theme" && e.Sel.Name == "RadiusPill"
		case *ast.SelectorExpr:
			return x.Sel.Name == "Radius" && allowedComposerRadiusRoles[e.Sel.Name]
		default:
			return false
		}
	case *ast.CallExpr:
		sel, ok := e.Fun.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		id, ok := sel.X.(*ast.Ident)
		return ok && id.Name == "theme" && (sel.Sel.Name == "NestedRadius" || sel.Sel.Name == "OuterRadius")
	case *ast.Ident:
		return true
	default:
		return false
	}
}

func TestComposerChooserFilterInputUsesThemeControlRadius(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"Light", theme.AppearanceLight},
		{"OLED", theme.AppearanceBlack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			tok := app.Tokens()
			state := composer.NewState()

			var refControlBounds, refLegacyBounds ui.Rect
			tt := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16), s.Justify(s.SpaceBetween)).Children(func() {
					// Reference swatches rendered on the exact same popover overlay
					// surface so top-right corner pixels compare 1:1 against theme
					// RadiusControl (4) vs a Radius(6) override.
					ui.Row().Style(s.Background(tok.Surface.Overlay), s.Padding(8), s.Gap(12)).Children(func() {
						focusW := max(theme.BorderWidthStrong, tok.Focus.Width)
						ref4 := ui.Row().Style(s.Width(136), s.Height(24))
						ref4.Style(tok.ControlStyle())
						ref4.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Border(r, tok.Focus.Ring, focusW, tok.Radius.Control) })
						ui.Watch(ref4.Size().Get, func(_, _ ui.Size) { refControlBounds = ref4.Bounds() })

						ref6 := ui.Row().Style(s.Width(136), s.Height(24))
						ref6.Style(tok.ControlStyle(), s.Radius(6))
						ref6.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Border(r, tok.Focus.Ring, focusW, 6) })
						ui.Watch(ref6.Size().Get, func(_, _ ui.Size) { refLegacyBounds = ref6.Bounds() })
					})

					composer.Composer(state, composer.Options{
						Completion: composer.CompletionOptions{
							Items: itemsVal([]composer.CompletionItem{
								{ID: "f1", Trigger: composer.TriggerMention, Label: "notes.md", ShortToken: "notes.md"},
							}),
						},
						Toolbar: composer.ToolbarOptions{
							Actions: actionsVal([]composer.ToolbarAction{
								{ID: "mentions", Label: "References", Completion: composer.TriggerMention},
							}),
						},
					})
				})
			}, 520, 420, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			click(t, tt, "More actions")
			click(t, tt, "References")
			tt.Frame()
			tt.Frame()

			inpBounds, ok := tt.Find("Filter…")
			if !ok {
				t.Fatal("chooser filter input did not open")
			}
			if refControlBounds.W <= 0 || refLegacyBounds.W <= 0 {
				t.Fatalf("missing reference bounds: ref4=%+v ref6=%+v", refControlBounds, refLegacyBounds)
			}

			img := tt.Image()
			// Locate the focused row's single-ring focus perimeter above and to the right of the input.
			wantBorder := tok.Focus.Ring
			midX := int(inpBounds.X + inpBounds.W/2)
			topY := -1
			for y := int(inpBounds.Y); y >= max(0, int(inpBounds.Y)-10); y-- {
				if testkit.ColorNear(img.RGBAAt(midX, y), wantBorder) {
					topY = y
				}
			}
			if topY < 0 {
				t.Fatalf("could not locate chooser filter top border above %+v (want %v)", inpBounds, wantBorder)
			}
			midY := int(inpBounds.Y + inpBounds.H/2)
			rightX := -1
			for x := int(inpBounds.X + inpBounds.W); x <= min(img.Bounds().Max.X-1, int(inpBounds.X+inpBounds.W)+16); x++ {
				if testkit.ColorNear(img.RGBAAt(x, midY), wantBorder) {
					rightX = x
				}
			}
			if rightX < 0 {
				t.Fatalf("could not locate chooser filter right border beyond %+v (want %v)", inpBounds, wantBorder)
			}

			// Inspect the outer 6x6 top-right corner of the search row.
			const patch = 6
			patchDiff := func(ax, ay, bx, by int) int {
				diff := 0
				for dy := 0; dy < patch; dy++ {
					for dx := 0; dx < patch; dx++ {
						pa := img.RGBAAt(ax-patch+1+dx, ay+dy)
						pb := img.RGBAAt(bx-patch+1+dx, by+dy)
						if math.Abs(float64(pa.R)-float64(pb.R)) > 2 ||
							math.Abs(float64(pa.G)-float64(pb.G)) > 2 ||
							math.Abs(float64(pa.B)-float64(pb.B)) > 2 {
							diff++
						}
					}
				}
				return diff
			}

			ref4Right := int(math.Round(float64(refControlBounds.X+refControlBounds.W))) - 1
			ref4Top := int(math.Round(float64(refControlBounds.Y)))
			ref6Right := int(math.Round(float64(refLegacyBounds.X+refLegacyBounds.W))) - 1
			ref6Top := int(math.Round(float64(refLegacyBounds.Y)))

			diff4 := patchDiff(rightX, topY, ref4Right, ref4Top)
			diff6 := patchDiff(rightX, topY, ref6Right, ref6Top)
			if diff4 >= diff6 || tc.mode != theme.AppearanceBlack && diff4 != 0 {
				t.Fatalf("chooser filter corner mismatch: diff vs RadiusControl(4)=%d, diff vs Radius(6)=%d (chooser top-right=(%d,%d), ref4=(%d,%d), ref6=(%d,%d))",
					diff4, diff6, rightX, topY, ref4Right, ref4Top, ref6Right, ref6Top)
			}
		})
	}
}

func TestComposerAdoptedHighContrastAppearancePropagation(t *testing.T) {
	base := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	// Give the shared window theme a blue focus ring so the high-contrast
	// appearance’s white ring is distinguishable in the rendered control.
	base.Theme.Focus = s.Hex("#3875b8")
	hc := *base
	hc.Options.HighContrast = true

	baseTok := theme.TokensFor(base.Theme)
	hcTok := hc.Tokens()
	if baseTok.HighContrast || !hcTok.HighContrast {
		t.Fatalf("precondition failed: baseTok.HC=%v hcTok.HC=%v", baseTok.HighContrast, hcTok.HighContrast)
	}
	if hcTok.Focus.Ring == baseTok.Focus.Ring || hcTok.Border.Subtle == baseTok.Border.Subtle || hcTok.Text.Muted == baseTok.Text.Muted {
		t.Fatalf("precondition failed: expected distinct OLED HC tokens vs default tokens")
	}

	// Scan straight up along x from yStart..yEnd (inclusive, clear of text) for
	// the first non-black horizontal border pixel.
	scanVerticalForBorder := func(img *image.RGBA, x, yFrom, yTo int) (color.RGBA, bool) {
		step := -1
		if yTo > yFrom {
			step = 1
		}
		for y := yFrom; y != yTo+step; y += step {
			if y < 0 || y >= img.Bounds().Max.Y || x < 0 || x >= img.Bounds().Max.X {
				continue
			}
			p := img.RGBAAt(x, y)
			if p.R > 0 || p.G > 0 || p.B > 0 {
				return p, true
			}
		}
		return color.RGBA{}, false
	}

	// Find the brightest pixel along the top perimeter band of bounds (clear of text).
	topPerimeterBrightest := func(img *image.RGBA, bounds ui.Rect, yMinOff, yMaxOff int) color.RGBA {
		x := int(bounds.X + bounds.W/2)
		var best color.RGBA
		for off := yMinOff; off <= yMaxOff; off++ {
			y := int(bounds.Y) + off
			if y < 0 || y >= img.Bounds().Max.Y {
				continue
			}
			p := img.RGBAAt(x, y)
			if int(p.R)+int(p.G)+int(p.B) > int(best.R)+int(best.G)+int(best.B) {
				best = p
			}
		}
		return best
	}

	maxGrayInRect := func(img *image.RGBA, r ui.Rect) uint8 {
		x0, y0 := max(0, int(r.X)), max(0, int(r.Y))
		x1, y1 := min(img.Bounds().Max.X-1, int(r.X+r.W)), min(img.Bounds().Max.Y-1, int(r.Y+r.H))
		var best uint8
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				p := img.RGBAAt(x, y)
				if p.R == p.G && p.G == p.B && p.R > best {
					best = p.R
				}
			}
		}
		return best
	}

	t.Run("dock-chip-and-icon-button", func(t *testing.T) {
		state := composer.NewState()
		state.AddDraftAttachment(composer.QueuedAttachment{ID: "doc", Kind: "file", Name: "draft.md"})
		tt := testkit.NewDeferred(t, func() {
			theme.AdoptAppearance(&hc)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(hcTok.Surface.Canvas), s.Padding(16), s.Justify(s.End)).Children(func() {
				composer.Composer(state, composer.Options{})
			})
		}, 760, 420, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		for _, tc := range []struct {
			label   string
			yMinOff int
			yMaxOff int
		}{
			{"draft.md", -4, 1},        // focus highlights outer chip border 2px above body
			{"Remove draft.md", -1, 2}, // focus highlights icon button's own top edge
		} {
			var btnBounds ui.Rect
			focused := false
			for i := 0; i < 30; i++ {
				if item, ok := tt.AccessByRole(ui.RoleButton, tc.label); ok && item.Focused {
					btnBounds = item.Bounds
					focused = true
					break
				}
				tt.Key(0, ui.KeyTab)
			}
			if !focused {
				t.Fatalf("Tab did not reach %q", tc.label)
			}
			got := topPerimeterBrightest(tt.Image(), btnBounds, tc.yMinOff, tc.yMaxOff)
			// Adopted OLED HC Focus.Ring is pure white (neutral R==G==B, bright),
			// whereas base Focus.Ring is blue (#3875b8, B >> R).
			if got.R < 220 || got.G < 220 || got.B < 220 || math.Abs(float64(got.R)-float64(got.B)) > 4 {
				t.Errorf("%q top focus edge = %v, want neutral white adopted HC Focus.Ring (%v) rather than blue base (%v)",
					tc.label, got, hcTok.Focus.Ring, baseTok.Focus.Ring)
			}
		}
	})

	t.Run("preparing-attachment-chip", func(t *testing.T) {
		probe := blockComposerPreparation(t)
		path := filepath.Join(t.TempDir(), "pending.png")
		if err := os.WriteFile(path, []byte("mila-comp-prep-payload"), 0o600); err != nil {
			t.Fatalf("write temp image: %v", err)
		}
		state := composer.NewState()
		files := dropzone.NewState()
		defer func() {
			close(probe.release)
			files.FlushAsync()
			files.Close()
		}()
		var svc *ui.Context
		tt := testkit.NewDeferred(t, func() {
			c := ui.Current()
			svc = c
			theme.AdoptAppearance(&hc)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(hcTok.Surface.Canvas), s.Padding(16), s.Justify(s.End)).Children(func() {
				composer.Composer(state, composer.Options{
					SendLabel: func() string { return "Deliver" },
					SendHint:  func() string { return "Go" },
					OnSubmit:  func(composer.SubmitEvent) {},
					Attachments: composer.AttachmentOptions{
						Enabled: prop.True,
						Files:   files,
					},
				})
			})
		}, 760, 420, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		if !files.EnqueuePaths(svc, []string{path}, dropzone.BatchOptions{}) {
			t.Fatal("EnqueuePaths returned false")
		}
		<-probe.started
		state.Refresh()
		tt.Frame()

		tt.MustAccessByRole(ui.RoleButton, "Preparing attachments…")
		if tt.HasText("Go") {
			t.Fatal("send hint visible while preparing attachments")
		}
		chip, ok := tt.AccessByRole(ui.RoleStatus, "Preparing attachments…")
		if !ok {
			t.Fatal("missing preparing attachments chip while preparation is blocked")
		}
		brightest := maxGrayInRect(tt.Image(), chip.Bounds)
		if brightest < hcTok.Text.Muted.R-8 {
			t.Fatalf("preparing chip muted ink max gray = %d, want near HC Text.Muted (%d) rather than base (%d)",
				brightest, hcTok.Text.Muted.R, baseTok.Text.Muted.R)
		}
	})

	t.Run("queue-preview-attachment-and-micro-action", func(t *testing.T) {
		state := composer.NewState()
		state.EnqueueBlock("check queue preview", nil, []composer.QueuedAttachment{
			{ID: "att1", Kind: "file", Name: "spec.md"},
		})
		tt := testkit.NewDeferred(t, func() {
			theme.AdoptAppearance(&hc)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(hcTok.Surface.Canvas), s.Padding(16), s.Justify(s.End)).Children(func() {
				composer.Composer(state, composer.Options{
					Orchestration: composer.OrchestrationOptions{
						Enabled: true,
					},
				})
			})
		}, 760, 480, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		pill, ok := tt.AccessByRole(ui.RoleGroup, "#1 check queue preview")
		if !ok {
			t.Fatal("missing queue block pill")
		}
		tt.MoveTo(ui.Point{X: pill.Bounds.X + pill.Bounds.W/2, Y: pill.Bounds.Y + pill.Bounds.H/2})
		tt.Frame()
		tt.Frame()

		// 1. Preview attachment pill border uses adopted HC Border.Subtle (#888888),
		// not default non-HC Border.Subtle (#4A4A4A).
		attRect, ok := tt.Find("spec.md")
		if !ok {
			t.Fatal("missing spec.md attachment pill inside queue hover preview")
		}
		edge, found := scanVerticalForBorder(tt.Image(), int(attRect.X+attRect.W/2), int(attRect.Y)-1, int(attRect.Y)-10)
		if !found || !testkit.ColorNear(edge, hcTok.Border.Subtle) {
			t.Errorf("queue preview attachment pill top border = %v (found=%v), want adopted HC Border.Subtle (%v) rather than base (%v)",
				edge, found, hcTok.Border.Subtle, baseTok.Border.Subtle)
		}

		// 2. Keyboard-focused queue micro-action uses adopted HC Focus.Ring (#ffffff),
		// not base Focus.Ring (#3875b8).
		tt.MoveTo(ui.Point{X: 1, Y: 1})
		var rmBounds ui.Rect
		focused := false
		for i := 0; i < 30; i++ {
			if item, ok := tt.AccessByRole(ui.RoleButton, "Remove block"); ok && item.Focused {
				rmBounds = item.Bounds
				focused = true
				break
			}
			tt.Key(0, ui.KeyTab)
		}
		if !focused {
			t.Fatal("Tab did not reach Remove block micro-action")
		}
		rmEdge := topPerimeterBrightest(tt.Image(), rmBounds, -2, 3)
		if rmEdge.R < 220 || rmEdge.G < 220 || rmEdge.B < 220 || math.Abs(float64(rmEdge.R)-float64(rmEdge.B)) > 4 {
			t.Errorf("queue micro-action top focus edge = %v (bounds=%+v), want neutral white adopted HC Focus.Ring (%v) rather than blue base (%v)",
				rmEdge, rmBounds, hcTok.Focus.Ring, baseTok.Focus.Ring)
		}
	})

	t.Run("execution-automatic-reasoning-default-and-group", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			group bool
		}{
			{"default", false},
			{"group", true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				execState := &modelpicker.State{}
				tt := testkit.NewDeferred(t, func() {
					theme.AdoptAppearance(&hc)
					var renderer modelpicker.LevelRenderer
					if tc.group {
						renderer = modelpicker.ReasoningLevelRenderer()
					}
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(hcTok.Surface.Canvas), s.Padding(16)).Children(func() {
						modelpicker.Panel(execState, modelpicker.Options{
							RenderLevel: renderer,
							Models: testkit.Fixed([]modelpicker.Model{
								{ID: "auto", Label: "Auto Model"},
							}),
							ModelID: prop.Str("auto"),
						}, 520)
					})
				}, 600, 360, testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				tt.Frame()
				tt.Frame()

				lbl, ok := tt.Find("This model adjusts reasoning automatically")
				if !ok {
					t.Fatal("missing automatic reasoning fallback label")
				}
				edge, found := scanVerticalForBorder(tt.Image(), int(lbl.X+lbl.W/2), int(lbl.Y)-2, int(lbl.Y)-34)
				if !found || !testkit.ColorNear(edge, hcTok.Border.Subtle) {
					t.Errorf("%s automatic reasoning card top border = %v (found=%v), want adopted HC Border.Subtle (%v) rather than base (%v)",
						tc.name, edge, found, hcTok.Border.Subtle, baseTok.Border.Subtle)
				}
			})
		}
	})

	t.Run("goal-metrics", func(t *testing.T) {
		goalState := goal.State{Open: true}
		tt := testkit.NewDeferred(t, func() {
			theme.AdoptAppearance(&hc)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(hcTok.Surface.Canvas), s.Padding(24), s.Justify(s.End)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					goal.Popover(&goalState, goal.Options{
						Status:  testkit.Fixed(goal.Active),
						Title:   prop.Str("HC Metric Check"),
						Elapsed: prop.Str("4m 18s"),
					})
				})
			})
		}, 640, 480, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		lbl, ok := tt.Find("Elapsed")
		if !ok {
			t.Fatal("missing Elapsed metric label in open goal.Popover")
		}
		brightest := maxGrayInRect(tt.Image(), lbl)
		if brightest < hcTok.Text.Muted.R-8 {
			t.Fatalf("goal metric label max gray = %d, want near HC Text.Muted (%d) rather than base (%d)",
				brightest, hcTok.Text.Muted.R, baseTok.Text.Muted.R)
		}
	})

	t.Run("armed-escape-hint", func(t *testing.T) {
		state := composer.NewState()
		tt := testkit.NewDeferred(t, func() {
			theme.AdoptAppearance(&hc)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(hcTok.Surface.Canvas), s.Padding(16), s.Justify(s.End)).Children(func() {
				composer.Composer(state, composer.Options{
					Status:     statusVal(composer.StatusStreaming),
					EscapeStop: composer.EscapeStopDouble,
					OnStop:     func() {},
				})
			})
		}, 760, 320, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		click(t, tt, "Message composer")
		tt.Key(0, ui.KeyEscape)
		tt.Frame()

		hint, ok := tt.AccessByRole(ui.RoleStatus, "Press Esc again to stop generating")
		if !ok {
			t.Fatal("missing armed double-Escape status hint")
		}
		img := tt.Image()
		x0, y0 := max(0, int(hint.Bounds.X)), max(0, int(hint.Bounds.Y))
		x1, y1 := min(img.Bounds().Max.X-1, int(hint.Bounds.X+hint.Bounds.W)), min(img.Bounds().Max.Y-1, int(hint.Bounds.Y+hint.Bounds.H))
		var foundWarm bool
		for y := y0; y <= y1 && !foundWarm; y++ {
			for x := x0; x <= x1; x++ {
				p := img.RGBAAt(x, y)
				if p.R > 160 && p.G > 120 && p.R > p.B+40 {
					foundWarm = true
					break
				}
			}
		}
		if !foundWarm {
			t.Fatalf("armed double-Escape hint did not render adopted Amber text (%v)", hcTok.Accent.Amber.Text)
		}
	})
}
