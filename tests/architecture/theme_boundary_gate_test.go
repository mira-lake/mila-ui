package architecture_test

import (
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"path"
	"strconv"
	"strings"
	"testing"
)

// fromCoreRGBA copies an eight-bit native color across the color-model boundary.
var directAlphaWriteBudget = map[string]int{"ui/colorpicker/state.go fromCoreRGBA": 1}

// Native theme reads are limited to scoped appearance resolution, native
// widget bridges, and metrics that follow the native control layout.
var legacyThemeReads = map[string]int{
	"internal/uishared/codechrome/chrome.go FindSurface":            1,
	"internal/uishared/codechrome/chrome.go OverlayFindBar":         1,
	"internal/uishared/codechrome/chrome.go StyleActiveTool":        1,
	"internal/uishared/codechrome/chrome.go buildFindBar":           1,
	"internal/uishared/codechrome/input.go panelField":              1,
	"internal/uishared/codechrome/line.go GoToLine":                 1,
	"internal/uishared/codechrome/line.go ReaderGoToLine":           1,
	"internal/uishared/overlay/timing.go HoverDelay":                2,
	"internal/uishared/seamdivider/seamdivider.go Render":           1,
	"internal/uishared/textmeasure/textmeasure.go contextEnv":       1,
	"ui/actioncluster/cluster.go attachClusterTooltip":              1,
	"ui/button/button.go sizeButton":                                1,
	"ui/button/choice.go ModeButton":                                2,
	"ui/button/copy.go CopyButton":                                  1,
	"ui/button/expand.go buttonLabelWidth":                          1,
	"ui/button/expand.go expandingButtonContent":                    1,
	"ui/button/undo.go UndoButton":                                  1,
	"ui/calendar/datepicker.go dateField":                           1,
	"ui/calendar/reel_picker.go DateReelPicker":                     1,
	"ui/checkbox/checkbox.go iconCheckboxTooltip":                   1,
	"ui/codeblock/theme.go (*AppearanceState).Resolve":              1,
	"ui/diffviewer/viewer.go diffSeparator":                         1,
	"ui/diffviewer/viewer.go diffSeparatorWithScope":                1,
	"ui/filetree/outline.go (*treeView).outline":                    1,
	"ui/filter/click_menu.go renderClickMenu":                       1,
	"ui/heatmap/heatmap.go ActivityHeatmap":                         1,
	"ui/input/autovalue.go buildAutoValueFrame":                     2,
	"ui/input/group.go DecimalInput":                                1,
	"ui/input/number.go buildNumberFrame":                           1,
	"ui/list/list.go List":                                          1,
	"ui/markdown/preview_scroll.go (*previewViewport).bind":         1,
	"ui/markdown/reader.go (*State).presentation":                   1,
	"ui/messagenav/directory.go Directory":                          1,
	"ui/messagenav/rail.go rail":                                    1,
	"ui/motion/blur_enhanced.go (*blurMotionState).rebuildSegments": 2,
	"ui/motion/shimmer.go TextShimmer":                              1,
	"ui/searchresults/view.go Panel":                                1,
	"ui/segmented/segmented.go Segmented":                           1,
	"ui/slider/range.go RangeSlider":                                4,
	"ui/slider/slider.go Slider":                                    4,
	"ui/slider/slider.go sliderMarks":                               1,
	"ui/split/shell.go ShellLayout":                                 1,
	"ui/split/split.go SplitLayout":                                 1,
	"ui/split/split.go nativeDivider":                               1,
	"ui/split/workbench.go WorkbenchLayout":                         1,
	"ui/table/table.go EmptyState":                                  1,
	"ui/table/table.go Table":                                       1,
	"ui/theme/scope.go AppearanceOf":                                1,
	"ui/theme/scope.go TokensPtrOf":                                 1,
	"ui/toggle/toggle.go switchWidth":                               1,
	"ui/toolbar/filter.go measureTrailingBadge":                     1,
	"ui/toolbar/fit.go measureInlineItemWidth":                      1,
	"ui/toolbar/fit.go measureSmallBadgeWidth":                      1,
	"ui/toolbar/items.go renderInlineSwitch":                        1,
	"ui/toolbar/overflow.go childMenuDimensions":                    1,
	"ui/toolbar/overflow.go measureOverflowPanelWidth":              1,
	"ui/treetable/treetable.go TreeTable":                           3,
	"ui/treetable/treetable.go treeTableGuides":                     1,
	"ui/working/details.go metricDetails":                           1,
}

func directAlphaWrites(f productionFile, root ast.Node) int {
	imports := f.importNames()
	total := 0
	check := func(expr ast.Expr) {
		if s := gateSelector(expr, "A"); s != nil {
			if f.info != nil && sdkType(f.info.TypeOf(s.X), "Color") || f.info == nil && syntaxSDKType(s.X, imports, "Color", 0) {
				total++
			}
		}
	}
	for n := range ast.Preorder(root) {
		switch s := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range s.Lhs {
				check(lhs)
			}
		case *ast.IncDecStmt:
			check(s.X)
		}
	}
	return total
}

func contextThemeReads(f productionFile, root ast.Node) int {
	return contextThemeReadsInPackage(f, nil, root)
}

func contextThemeReadsInPackage(f productionFile, indexes []*syntaxPackageIndex, root ast.Node) int {
	count := 0
	for n := range ast.Preorder(root) {
		if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "Theme" && sdkMethodInPackage(f, indexes, sel, "Context") {
			count++
		}
	}
	return count
}

func contextSetThemeCalls(f productionFile, root ast.Node) int {
	return contextSetThemeCallsInPackage(f, nil, root)
}

func contextSetThemeCallsInPackage(f productionFile, indexes []*syntaxPackageIndex, root ast.Node) int {
	count := 0
	for n := range ast.Preorder(root) {
		if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "SetTheme" && sdkMethodInPackage(f, indexes, sel, "Context") {
			count++
		}
	}
	return count
}

func TestThemeColorAndNativeThemeBoundaries(t *testing.T) {
	files := libraryFiles(t)
	packages := map[string][]productionFile{}
	for name, f := range files {
		dir := path.Dir(name)
		packages[dir] = append(packages[dir], f)
	}

	alpha, legacy, setTheme := map[string]int{}, map[string]int{}, map[string]int{}
	for name, f := range files {
		var indexes []*syntaxPackageIndex
		if f.info == nil {
			indexes = syntaxPackageIndexesForFile(f, packages[path.Dir(name)])
		}
		declarationNodes(f.file, func(symbol string, d ast.Decl) {
			key := name + " " + symbol
			if !strings.HasPrefix(name, "ui/theme/") {
				if n := directAlphaWrites(f, d); n > 0 {
					alpha[key] += n
				}
			}
			if name != "ui/theme/scope.go" {
				if n := contextSetThemeCallsInPackage(f, indexes, d); n > 0 {
					setTheme[key] += n
				}
			}
			if n := contextThemeReadsInPackage(f, indexes, d); n > 0 {
				legacy[key] += n
			}
		})
	}
	t.Run("alpha", func(t *testing.T) { checkGateBudget(t, alpha, directAlphaWriteBudget) })
	t.Run("theme", func(t *testing.T) { checkGateBudget(t, legacy, legacyThemeReads) })
	t.Run("setTheme", func(t *testing.T) { checkGateBudget(t, setTheme, map[string]int{}) })
}

func alphaByteConstant(v constant.Value) bool {
	if v == nil {
		return false
	}
	i, ok := constant.Int64Val(constant.ToInt(v))
	return ok && i > 0 && i < 255
}

func alphaByteReferences(f productionFile) map[any]bool {
	refs := map[any]bool{}
	gatePairs(f.file, func(lhs, rhs ast.Expr) {
		if gateMember(f, rhs, milaThemeImportPath) == "WithAlpha8" {
			if key := gateBinding(f, lhs); key != nil {
				refs[key] = true
			}
		}
	})
	return refs
}

func withStaticAlphaByte(f productionFile, call *ast.CallExpr, refs, constVars map[any]bool) bool {
	if len(call.Args) != 2 || gateMember(f, call.Fun, milaThemeImportPath) != "WithAlpha8" && !refs[gateBinding(f, call.Fun)] {
		return false
	}
	arg := call.Args[1]
	return alphaByteConstant(gateValue(f, arg)) || constVars[gateBinding(f, arg)]

}

func TestThemeBoundaryFixtures(t *testing.T) {
	fixtureTracks(t, `import (sdk "github.com/egoist/mygo/ui"; th "github.com/mira-lake/mila-ui/ui/theme")
 type ink = sdk.Color
 type other struct{A uint8}
 func (other) Theme(){}
 func (other) SetTheme(*sdk.Theme){}
 func (o other) Key(any) other {return o}
 func f(c *sdk.Context, col *ink, custom other, dynamic uint8, dark bool){
  (*col).A += 1
  col.A--
  _,col.A = 0,200
  _=col.A==0
  custom.A++
  custom.Theme()
  custom.SetTheme(nil)
  custom.Key("tree").SetTheme(nil)
  shadow:=c
  _=shadow.Theme
  _=(*sdk.Context).Theme(c)
  shadow.SetTheme(nil)
  (*sdk.Context).SetTheme(c,nil)
  c.Key("tree").SetTheme(nil)
  keyed:=c.Key("a").Key("b")
  keyed.SetTheme(nil)
  const half=127
  _=th.WithAlpha8(*col,half)
  bytes:=th.WithAlpha8
  _=bytes(*col,254)
  _=th.WithAlpha8(*col,0)
  _=th.WithAlpha8(*col,255)
  _=th.WithAlpha8(*col,dynamic)
  a:=uint8(128)
  if dark {a=180}
  _=th.WithAlpha8(*col,a)
  mixed:=uint8(42)
  if dark {mixed=dynamic}
  _=th.WithAlpha8(*col,mixed)
  endpoint:=uint8(42)
  if dark {endpoint=255}
  _=th.WithAlpha8(*col,endpoint)
  mutated:=uint8(42)
  mutated++
  _=th.WithAlpha8(*col,mutated)
 }`, func(t *testing.T, f productionFile) {
		if got := directAlphaWrites(f, f.file); got != 3 {
			t.Errorf("direct alpha writes = %d, want 3", got)
		}
		if got := contextThemeReads(f, f.file); got != 2 {
			t.Errorf("theme reads = %d, want 2", got)
		}
		if got := contextSetThemeCalls(f, f.file); got != 4 {
			t.Errorf("SetTheme calls = %d, want 4", got)
		}
		if got := tokenCounter(f)(f.file).staticAlpha; got != 3 {
			t.Errorf("static alpha bytes = %d, want 3", got)
		}
	})
}

func TestPromotedContextThemeFixture(t *testing.T) {
	fixtureTracks(t, `import . "github.com/egoist/mygo/ui"
 type wrapper struct {*Context}
 func f(w wrapper){_=w.Theme;_=wrapper.Theme;w.SetTheme(nil);_=wrapper.SetTheme;w.Key("tree").SetTheme(nil)}
 `, func(t *testing.T, f productionFile) {
		if got := contextThemeReads(f, f.file); got != 2 {
			t.Errorf("promoted theme reads = %d, want 2", got)
		}
		if got := contextSetThemeCalls(f, f.file); got != 3 {
			t.Errorf("promoted SetTheme calls = %d, want 3", got)
		}
	})
}

func TestCrossFileWrapperSetThemeFixture(t *testing.T) {
	typed := packageFixture(t,
		`import sdk "github.com/egoist/mygo/ui"
 type shadowed struct {*sdk.Context}
 type exposed struct {*sdk.Context}`,
		`import sdk "github.com/egoist/mygo/ui"
 func (shadowed) SetTheme(*sdk.Theme) {}
 func f(s shadowed, e exposed, c *sdk.Context) {
  s.SetTheme(nil)
  shadowed.SetTheme(s, nil)
  e.SetTheme(nil)
  exposed.SetTheme(e, nil)
  c.Key("tree").SetTheme(nil)
  e.Key("tree").SetTheme(nil)
 }`,
	)
	syntax := make([]productionFile, len(typed))
	for i, f := range typed {
		syntax[i] = newProductionFile(f.file, nil)
	}
	for _, track := range []struct {
		name  string
		files []productionFile
	}{
		{"typed", typed},
		{"syntax", syntax},
	} {
		t.Run(track.name, func(t *testing.T) {
			got := 0
			for _, f := range track.files {
				indexes := syntaxPackageIndexesForFile(f, track.files)
				got += contextSetThemeCallsInPackage(f, indexes, f.file)
			}
			if got != 4 {
				t.Errorf("cross-file SetTheme calls = %d, want 4", got)
			}
		})
	}
}

func parseSyntaxPackageFixtures(t *testing.T, sources ...string) []productionFile {
	t.Helper()
	fset := token.NewFileSet()
	out := make([]productionFile, 0, len(sources))
	for i, src := range sources {
		f, err := parser.ParseFile(fset, "track"+strconv.Itoa(i)+".go", src, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, newProductionFile(f, nil))
	}
	return out
}

func TestMutuallyExclusiveBuildTrackSetThemeFixture(t *testing.T) {
	files := parseSyntaxPackageFixtures(t,
		`package fixture
import sdk "github.com/egoist/mygo/ui"
type W struct { *sdk.Context }`,
		`//go:build !mila_enhanced

package fixture
import sdk "github.com/egoist/mygo/ui"
func (W) SetTheme(*sdk.Theme) {}
func officialCall(w W) { w.SetTheme(nil) }`,
		`//go:build mila_enhanced

package fixture
func enhancedCall(w W) { w.SetTheme(nil) }`,
	)
	official := files[1]
	enhanced := files[2]

	// On the !mila_enhanced track, W.SetTheme shadows (*ui.Context).SetTheme.
	if got := contextSetThemeCallsInPackage(official, syntaxPackageIndexesForFile(official, files), official.file); got != 0 {
		t.Errorf("!mila_enhanced track SetTheme calls = %d, want 0", got)
	}
	// On the mutually exclusive mila_enhanced track, the !mila_enhanced method
	// does not exist, so w.SetTheme(nil) invokes (*ui.Context).SetTheme.
	if got := contextSetThemeCallsInPackage(enhanced, syntaxPackageIndexesForFile(enhanced, files), enhanced.file); got != 1 {
		t.Errorf("mila_enhanced track SetTheme calls = %d, want 1", got)
	}
}

func TestCrossFileTypeAliasImportSetThemeFixture(t *testing.T) {
	typed := packageFixture(t,
		`import native "github.com/egoist/mygo/ui"
 type C = native.Context`,
		`type W struct { *C }
 func f(w W) { w.Key("t").SetTheme(nil) }`,
	)
	syntax := make([]productionFile, len(typed))
	for i, f := range typed {
		syntax[i] = newProductionFile(f.file, nil)
	}
	for _, track := range []struct {
		name  string
		files []productionFile
	}{
		{"typed", typed},
		{"syntax", syntax},
	} {
		t.Run(track.name, func(t *testing.T) {
			got := 0
			for _, f := range track.files {
				indexes := syntaxPackageIndexesForFile(f, track.files)
				got += contextSetThemeCallsInPackage(f, indexes, f.file)
			}
			if got != 1 {
				t.Errorf("cross-file type alias SetTheme calls = %d, want 1", got)
			}
		})
	}
}

func TestCrossFileShallowEmbeddingShadowSetThemeFixture(t *testing.T) {
	typed := packageFixture(t,
		`import sdk "github.com/egoist/mygo/ui"
 type S struct{}
 func (S) SetTheme(*sdk.Theme) {}
 type Plain struct{}
 type Wrapper struct { *sdk.Context }
 type OuterShadowed struct { S; Wrapper }
 type OuterPromoted struct { Plain; Wrapper }`,
		`func f(shadowed OuterShadowed, promoted OuterPromoted) {
  shadowed.SetTheme(nil)
  promoted.SetTheme(nil)
 }`,
	)
	syntax := make([]productionFile, len(typed))
	for i, f := range typed {
		syntax[i] = newProductionFile(f.file, nil)
	}
	for _, track := range []struct {
		name  string
		files []productionFile
	}{
		{"typed", typed},
		{"syntax", syntax},
	} {
		t.Run(track.name, func(t *testing.T) {
			got := 0
			for _, f := range track.files {
				indexes := syntaxPackageIndexesForFile(f, track.files)
				got += contextSetThemeCallsInPackage(f, indexes, f.file)
			}
			if got != 1 {
				t.Errorf("shallow embedding shadow SetTheme calls = %d, want 1", got)
			}
		})
	}

	// Same-depth conflict between a local method and an embedded SDK type must
	// not be reported as an SDK promotion on the syntax track.
	conflictFiles := parseSyntaxPackageFixtures(t,
		`package fixture
import sdk "github.com/egoist/mygo/ui"
type S struct{}
func (S) SetTheme(*sdk.Theme) {}
type Conflict struct { S; *sdk.Context }
func f(c Conflict) { c.SetTheme(nil) }`,
	)
	if got := contextSetThemeCallsInPackage(conflictFiles[0], syntaxPackageIndexesForFile(conflictFiles[0], conflictFiles), conflictFiles[0].file); got != 0 {
		t.Errorf("same-depth conflict SetTheme calls = %d, want 0", got)
	}
}
