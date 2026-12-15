package architecture_test

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"testing"
)

func durationConstants(files map[string]productionFile) map[types.Object]ast.Expr {
	out := map[types.Object]ast.Expr{}
	for _, f := range files {
		if f.info == nil {
			continue
		}
		gatePairs(f.file, func(lhs, rhs ast.Expr) {
			if id, ok := lhs.(*ast.Ident); ok {
				if c, ok := f.info.Defs[id].(*types.Const); ok {
					out[c] = rhs
				}
			}
		})
	}
	return out
}

func durationArithmetic(f productionFile, aliases map[types.Object]ast.Expr) []ast.Expr {
	imports := f.importNames()
	var provenance func(ast.Expr, int) (usesDuration, isConstant bool)
	provenance = func(expr ast.Expr, depth int) (bool, bool) {
		if expr == nil || depth > 32 {
			return false, false
		}
		expr = ast.Unparen(expr)
		if f.info != nil {
			if f.info.Types[expr].Value == nil {
				return false, false
			}
			if c, ok := calledObject(expr, f.info).(*types.Const); ok {
				if c.Pkg() != nil && c.Pkg().Path() == milaThemeImportPath && strings.HasPrefix(c.Name(), "Duration") {
					return true, true
				}
				if rhs := aliases[c]; rhs != nil {
					return provenance(rhs, depth+1)
				}
			}
		} else {
			if strings.HasPrefix(syntaxImportMember(expr, imports, milaThemeImportPath), "Duration") {
				return true, true
			}
			switch syntaxImportMember(expr, imports, "time") {
			case "Nanosecond", "Microsecond", "Millisecond", "Second", "Minute", "Hour":
				return false, true
			}
		}
		switch v := expr.(type) {
		case *ast.Ident:
			if f.info == nil && v.Obj != nil && v.Obj.Kind == ast.Con {
				return provenance(syntaxBindingValue(v), depth+1)
			}
		case *ast.UnaryExpr:
			return provenance(v.X, depth+1)
		case *ast.BinaryExpr:
			a, ac := provenance(v.X, depth+1)
			b, bc := provenance(v.Y, depth+1)
			return a || b, ac && bc
		case *ast.CallExpr:
			if id, ok := ast.Unparen(v.Fun).(*ast.Ident); ok && id.Obj == nil && (id.Name == "min" || id.Name == "max") {
				uses := false
				for _, arg := range v.Args {
					found, constant := provenance(arg, depth+1)
					if !constant {
						return false, false
					}
					uses = uses || found
				}
				return uses, true
			}
			if len(v.Args) == 1 && (f.info != nil || syntaxGateConstant(&ast.CallExpr{Fun: v.Fun, Args: []ast.Expr{&ast.BasicLit{Kind: token.INT, Value: "1"}}}, imports, -1, 0) != nil) {
				return provenance(v.Args[0], depth+1)
			}
		}
		if f.info != nil {
			return false, true
		}
		return false, syntaxGateConstant(expr, imports, -1, 0) != nil
	}
	var bad []ast.Expr
	ast.Inspect(f.file, func(n ast.Node) bool {
		var expr ast.Expr
		switch e := n.(type) {
		case *ast.UnaryExpr:
			if e.Op == token.SUB {
				expr = e
			}
		case *ast.BinaryExpr:
			switch e.Op {
			case token.ADD, token.SUB, token.MUL, token.QUO, token.SHL, token.SHR, token.REM:
				expr = e
			}
		}
		if uses, folds := provenance(expr, 0); uses && folds {
			bad = append(bad, expr)
			return false
		}
		return true
	})
	return bad
}

func TestSemanticDurationArithmetic(t *testing.T) {
	files := libraryFiles(t)
	aliases := durationConstants(files)
	for name, f := range files {
		if strings.HasPrefix(name, "ui/theme/") || strings.HasPrefix(name, "ui/motion/") {
			continue
		}
		for _, bad := range durationArithmetic(f, aliases) {
			t.Errorf("%s: use a named timing value instead of %s", name, types.ExprString(bad))
		}
	}
}

type millisCategory string

const (
	ambientPeriod    millisCategory = "ambientPeriod"
	domainTiming     millisCategory = "domainTiming"
	interactionDelay millisCategory = "interactionDelay"
	physicsWindow    millisCategory = "physicsWindow"
	transitionTiming millisCategory = "transitionTiming"
)

type millisBudget struct {
	count    int
	category millisCategory
}

func (b millisBudget) valid() bool {
	// A declaration can share one category or list one per reference in source order.
	categories := strings.Split(string(b.category), ",")
	if b.count <= 0 || len(categories) != 1 && len(categories) != b.count {
		return false
	}
	for _, category := range categories {
		switch millisCategory(category) {
		case ambientPeriod, domainTiming, interactionDelay, physicsWindow, transitionTiming:
		default:
			return false
		}
	}
	return true
}

var rawMillisBudgets = map[string]millisBudget{
	"ui/button/content.go buttonIcon":                                  {1, transitionTiming},
	"ui/button/copy.go copyButtonIcon":                                 {1, transitionTiming},
	"ui/button/group.go toggleEnterFadeDur":                            {1, transitionTiming},
	"ui/button/group.go toggleEnterScaleDur":                           {1, transitionTiming},
	"ui/button/group.go toggleExitFadeDur":                             {1, transitionTiming},
	"ui/button/group.go toggleExitScaleDur":                            {1, transitionTiming},
	"ui/button/group.go toggleJoinDur":                                 {1, transitionTiming},
	"ui/button/group.go toggleSplitDur":                                {1, transitionTiming},
	"ui/button/hold.go holdConfirmSettleDuration":                      {1, transitionTiming},
	"ui/button/pixel.go summaryGlyph":                                  {1, ambientPeriod},
	"ui/button/pixel_field.go (*pixelField).animateFold":               {3, physicsWindow},
	"ui/button/pixel_field.go pixelDecay":                              {1, physicsWindow},
	"ui/button/pixel_field.go pixelRippleLife":                         {1, physicsWindow},
	"ui/button/progress.go attachButtonProgress":                       {1, ambientPeriod},
	"ui/button/send.go sendButtonTransition":                           {1, transitionTiming},
	"ui/button/undo.go mountUndoButton":                                {2, domainTiming},
	"ui/button/undo.go undoDrainBaseDuration":                          {1, domainTiming},
	"ui/button/undo.go undoDrainExtraDuration":                         {1, domainTiming},
	"ui/calendar/reel_keys.go bindReelDrumInput":                       {2, interactionDelay + "," + physicsWindow},
	"ui/card/tool_call.go toolCallDetailMotion":                        {1, transitionTiming},
	"ui/card/tool_call_activity.go mountToolCallActivityOutline":       {1, ambientPeriod},
	"ui/card/tool_call_activity.go mountToolCallRecapBeam":             {1, ambientPeriod},
	"ui/card/tool_call_transition.go toolCallCheckHandoffDuration":     {1, transitionTiming},
	"ui/card/tool_call_transition.go toolCallDirectHandoffDuration":    {1, transitionTiming},
	"ui/card/tool_group.go groupCloseMotion":                           {1, transitionTiming},
	"ui/card/tool_group.go groupOpenMotion":                            {1, transitionTiming},
	"ui/chart/line_motion.go lineMotionDuration":                       {1, transitionTiming},
	"ui/chart/sparkline_motion.go sparklineMotionDuration":             {1, transitionTiming},
	"ui/checklist/todo_rail.go todoRailBreathPeriod":                   {1, ambientPeriod},
	"ui/codeblock/highlights.go locatePulseFadeDuration":               {1, transitionTiming},
	"ui/codeblock/highlights.go locatePulseReducedHoldDuration":        {1, transitionTiming},
	"ui/colorpicker/colorpicker.go panelExpandSpring":                  {1, transitionTiming},
	"ui/colorpicker/spectrum.go thumbScaleAnimSpec":                    {1, transitionTiming},
	"ui/colorpicker/swatches.go swatchHoverAnimSpec":                   {1, transitionTiming},
	"ui/colorpicker/swatches.go swatchItemSpring":                      {1, transitionTiming},
	"ui/composer/draftbox.go draftPreviewHoldDuration":                 {1, interactionDelay},
	"ui/composer/orchestration.go orchRemovalDuration":                 {1, transitionTiming},
	"ui/composer/orchestration.go renderOrchestrationRail":             {1, transitionTiming},
	"ui/composer/orchestration_pill.go renderOrchBlockPill":            {1, transitionTiming},
	"ui/composer/queue_preview_panel.go renderOrchHoverPreviewOverlay": {3, transitionTiming},
	"ui/composer/state.go escapeStopDoubleWindow":                      {1, interactionDelay},
	"ui/composer/toolbar.go toolbar":                                   {1, transitionTiming},
	"ui/dropzone/motion.go smoothSpring":                               {1, transitionTiming},
	"ui/dropzone/motion.go snappySpring":                               {1, transitionTiming},
	"ui/expandabletext/text.go mountText":                              {1, transitionTiming},
	"ui/filetree/drag.go (*treeRuntime).scheduleHoverExpand":           {1, interactionDelay},
	"ui/floatingpanel/panel.go backdropEnterAnim":                      {1, transitionTiming},
	"ui/floatingpanel/panel.go cardEnterAnim":                          {1, transitionTiming},
	"ui/heatmap/heatmap.go heatmapProgress":                            {2, transitionTiming},
	"ui/heatmap/heatmap.go heatmapSweep":                               {1, transitionTiming},
	"ui/heatmap/heatmap.go renderHeatmapHeader":                        {1, transitionTiming},
	"ui/icons/animated.go (*Animated).SettleDuration":                  {2, transitionTiming},
	"ui/icons/animated.go animatedSettleDefault":                       {1, transitionTiming},
	"ui/icons/animated.go animatedSpinSettleMax":                       {1, transitionTiming},
	"ui/icons/animated_recipes.go animatedRegistry":                    {26, transitionTiming},
	"ui/icons/morph.go morphDefaultDuration":                           {1, transitionTiming},
	"ui/imageviewer/flight.go flightExitDuration":                      {1, transitionTiming},
	"ui/imageviewer/flight.go openFlightDuration":                      {1, transitionTiming},
	"ui/imageviewer/flight.go scrimEnterDuration":                      {1, transitionTiming},
	"ui/imageviewer/flight.go scrimExitDuration":                       {1, transitionTiming},
	"ui/imageviewer/thumbnail.go thumbColorTransition":                 {1, transitionTiming},
	"ui/inlineedit/bar.go (*documentView).bindPanel":                   {2, transitionTiming},
	"ui/markdown/reveal.go defaultReaderReveal":                        {1, transitionTiming},
	"ui/messagenav/directory.go rowHoverAnim":                          {1, transitionTiming},
	"ui/messagenav/navigator.go directoryEnterAnim":                    {1, transitionTiming},
	"ui/messagenav/rail.go alphaFollow":                                {1, transitionTiming},
	"ui/messagenav/rail.go alphaRest":                                  {1, transitionTiming},
	"ui/messagenav/rail.go inkAnim":                                    {1, transitionTiming},
	"ui/messagenav/rail.go previewAnim":                                {1, transitionTiming},
	"ui/messagenav/rail.go previewOpenDelay":                           {1, interactionDelay},
	"ui/messagenav/rail.go thickFollow":                                {1, transitionTiming},
	"ui/messagenav/rail.go thickRest":                                  {1, transitionTiming},
	"ui/messagenav/rail.go waveFollow":                                 {1, transitionTiming},
	"ui/messagenav/rail.go waveRest":                                   {1, transitionTiming},
	"ui/meter/capacity.go mountContextCapacityPopover":                 {1, transitionTiming},
	"ui/meter/context_ring.go buildContextRing":                        {2, ambientPeriod},
	"ui/meter/context_ring.go ringColorAnim":                           {1, ambientPeriod},
	"ui/meter/context_ring.go ringRatioAnim":                           {1, ambientPeriod},
	"ui/meter/reading.go capacityFillAnim":                             {1, transitionTiming},
	"ui/meter/view.go mountUsageTrack":                                 {1, transitionTiming},
	"ui/meter/view.go usageHoverDuration":                              {1, transitionTiming},
	"ui/meter/window.go contextWindowSnapAnim":                         {1, transitionTiming},
	"ui/meter/window.go newCompactionController":                       {1, domainTiming},
	"ui/meter/window_legend.go windowCategoriesOpenAnim":               {1, transitionTiming},
	"ui/notification/notification.go defaultDuration":                  {1, domainTiming},
	"ui/notificationcenter/bell.go notificationBellRingDuration":       {1, transitionTiming},
	"ui/notificationcenter/row.go rowTransition":                       {1, transitionTiming},
	"ui/pagetransition/motion.go fadeEnter":                            {1, transitionTiming},
	"ui/pagetransition/motion.go fadeExit":                             {1, transitionTiming},
	"ui/pagetransition/motion.go riseExit":                             {1, transitionTiming},
	"ui/pagetransition/motion.go slideEnter":                           {1, transitionTiming},
	"ui/pagetransition/motion.go slideExit":                            {1, transitionTiming},
	"ui/progressring/ring.go arcDuration":                              {1, transitionTiming},
	"ui/progressring/ring.go breathPeriod":                             {1, ambientPeriod},
	"ui/quotapool/pool.go levelAnimDuration":                           {1, transitionTiming},
	"ui/quotapool/pool.go rippleDuration":                              {1, transitionTiming},
	"ui/quotapool/rail.go hoverRefreshDelay":                           {1, interactionDelay},
	"ui/quotapool/rail_popover.go (*railItem).panelMotion":             {1, transitionTiming},
	"ui/quotapool/refresh.go (*detail).refreshButton":                  {1, ambientPeriod},
	"ui/quotapool/refresh.go (*detail).sweep":                          {1, ambientPeriod},
	"ui/recorder/inplace.go inPlacePulsePeriod":                        {1, ambientPeriod},
	"ui/recorder/inplace_paint.go inPlaceEqBars":                       {4, ambientPeriod},
	"ui/recorder/recorder.go recorderExpandAnim":                       {1, transitionTiming},
	"ui/recorder/waveform.go waveformTiming":                           {3, physicsWindow},
	"ui/reorderlist/drag.go autoScrollInitDT":                          {1, physicsWindow},
	"ui/reorderlist/drag.go ordinalSpring":                             {1, transitionTiming},
	"ui/reorderlist/row.go gripColorTransition":                        {1, transitionTiming},
	"ui/searchresults/view.go FadePreview":                             {1, transitionTiming},
	"ui/selectionbar/bar.go exitDuration":                              {1, transitionTiming},
	"ui/selectionbar/bar.go reducedEnterDuration":                      {1, transitionTiming},
	"ui/shortcut/recorder_view.go renderRecorderTriggerBody":           {1, transitionTiming},
	"ui/sidebar/workspace_reorder.go workspaceDragAutoScrollStep":      {1, physicsWindow},
	"ui/skeleton/appearance.go cycle":                                  {1, ambientPeriod},
	"ui/slider/bubble.go sliderBubbleIdlePollInterval":                 {1, interactionDelay},
	"ui/slider/bubble.go sliderBubbleKeyStepHold":                      {1, interactionDelay},
	"ui/slider/elastic.go elasticPullSpring":                           {1, transitionTiming},
	"ui/slider/elastic.go elasticWaveFollow":                           {1, transitionTiming},
	"ui/slider/elastic.go elasticWaveRest":                             {1, transitionTiming},
	"ui/slider/reasoning.go reasoningFadeAnim":                         {1, transitionTiming},
	"ui/slider/reasoning_basic.go basicReasoningHandleAnim":            {1, transitionTiming},
	"ui/speechbubble/attachment.go Attachment":                         {1, transitionTiming},
	"ui/spoiler/text.go mountText":                                     {4, transitionTiming},
	"ui/status/indicator.go symbolRevealDuration":                      {1, ambientPeriod},
	"ui/status/session.go sessionPulsePeriod":                          {1, ambientPeriod},
	"ui/surface/drawer.go drawerSpring":                                {1, transitionTiming},
	"ui/table/pagination.go pageNavBeltSpring":                         {1, transitionTiming},
	"ui/table/valuebar.go valueBarUpdateDuration":                      {1, transitionTiming},
	"ui/table/valuebar_entrance.go valueBarEntranceDuration":           {1, transitionTiming},
	"ui/table/valuebar_entrance.go valueBarStaggerStep":                {1, transitionTiming},
	"ui/tabs/plucked.go pluckedCloseDuration":                          {1, transitionTiming},
	"ui/tabs/plucked.go pluckedOpenDuration":                           {1, transitionTiming},
	"ui/tabs/plucked.go pluckedVelWindow":                              {1, physicsWindow},
	"ui/tabs/reorder.go (*tabDragHost).stepAutoScroll":                 {1, physicsWindow},
	"ui/tabs/reorder.go tabAutoScrollStep":                             {1, physicsWindow},
	"ui/tabs/reorder.go tabNeighborSpring":                             {1, transitionTiming},
	"ui/tabs/reorder.go tabSettleSpring":                               {1, transitionTiming},
	"ui/tag/style.go tagLeadingIcon":                                   {1, transitionTiming},
	"ui/taskcard/sent.go dispatchTraceDuration":                        {1, transitionTiming},
	"ui/terrain/geometry.go terrainRise":                               {2, ambientPeriod},
	"ui/terrain/geometry.go terrainRiseDuration":                       {1, transitionTiming},
	"ui/terrain/stage.go (*terrainMotion).stage":                       {1, transitionTiming},
	"ui/terrain/summary.go terrainSummary":                             {1, transitionTiming},
	"ui/threadpanel/files_types.go filesAutoSaveDelay":                 {1, domainTiming},
	"ui/working/activity.go activity":                                  {1, ambientPeriod},
	"ui/working/activity.go drawWorkingActivity":                       {2, ambientPeriod},
	"ui/working/face.go (*workingFaceTransition).sample":               {1, transitionTiming},
	"ui/working/moon.go workingMoonPeriod":                             {1, ambientPeriod},
	"ui/working/motion.go (*workingBarClock).step":                     {2, physicsWindow},
	"ui/working/motion.go thinkingRipplePeriod":                        {1, ambientPeriod},
	"ui/working/motion.go workingRipplePeriod":                         {1, ambientPeriod},
	"ui/working/text.go (*workingStatusMotion).paint":                  {4, physicsWindow},
	"ui/working/text.go workingWordEnter":                              {1, transitionTiming},
	"ui/working/text.go workingWordExit":                               {1, transitionTiming},
	"ui/working/text.go workingWordReveal":                             {1, transitionTiming},
	"ui/working/text.go workingWordStagger":                            {1, transitionTiming},
}

func rawMillisReferences(f productionFile, root ast.Node) int {
	total := 0
	if f.info != nil {
		for n := range ast.Preorder(root) {
			id, ok := n.(*ast.Ident)
			if !ok {
				continue
			}
			if c, ok := f.info.Uses[id].(*types.Const); ok && c.Pkg() != nil && c.Pkg().Path() == "time" && c.Name() == "Millisecond" {
				total++
			}
		}
	} else {
		imports := f.importNames()
		for e := range referenceExpressions(root) {
			if syntaxImportMember(e, imports, "time") == "Millisecond" {
				total++
			}
		}
	}
	return total
}

func millisDeclarations(files map[string]productionFile, allowed map[string]millisBudget) map[string]millisBudget {
	out := map[string]millisBudget{}
	for filename, f := range files {
		if strings.HasPrefix(filename, "ui/theme/") || strings.HasPrefix(filename, "ui/motion/") {
			continue
		}
		declarationNodes(f.file, func(name string, d ast.Decl) {
			if n := rawMillisReferences(f, d); n > 0 {
				key := filename + " " + name
				out[key] = millisBudget{out[key].count + n, allowed[key].category}
			}
		})
	}
	return out
}

func TestRawMillisDeclarationBudget(t *testing.T) {
	for name, budget := range rawMillisBudgets {
		if !budget.valid() {
			t.Errorf("%s: invalid timing budget %+v", name, budget)
		}
	}
	checkGateBudget(t, millisDeclarations(publicGateFiles(t), rawMillisBudgets), rawMillisBudgets)
}

func testAnimationDurations(t *testing.T) {
	fixtureTracks(t, `import (
		clock "time"
		"github.com/egoist/mygo/ui"
		th "github.com/mira-lake/mila-ui/ui/theme"
	)
	const (
		base = th.DurationNormal
		period = 10 * base
		hold, settle = 750 * clock.Millisecond, 260 * clock.Millisecond
	)
	func bind(c *ui.Context, start clock.Time, delay clock.Duration) {
		_ = ui.NewAnimated(0, ui.Animation{Duration: th.DurationFast})
		_ = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: base / 2}})
		c.After(max(delay, base-c.Now().Sub(start)), func(){})
		c.After(min(base, delay)*2, func(){})
		c.After(max(base, th.DurationFast)*2, func(){})
		c.After(min(base, th.DurationFast)/2, func(){})
		c.After(hold, func(){
			c.After(settle + base, func(){})
			c.After(16 * clock.Millisecond, func(){})
			c.After(max(delay, clock.Millisecond), func(){})
		})
	}`, func(t *testing.T, f productionFile) {
		const path = "ui/example/animation.go"
		files := map[string]productionFile{path: f}
		var got []string
		for _, expr := range durationArithmetic(f, durationConstants(files)) {
			got = append(got, types.ExprString(expr))
		}
		want := []string{"10 * base", "base / 2", "max(base, th.DurationFast) * 2", "min(base, th.DurationFast) / 2", "settle + base"}
		if !slices.Equal(got, want) {
			t.Errorf("duration expressions = %q, want %q", got, want)
		}
		budgets := map[string]millisBudget{
			path + " hold":   {1, interactionDelay},
			path + " settle": {1, physicsWindow},
			path + " bind":   {2, interactionDelay + "," + physicsWindow},
		}
		checkSymbolFixtures(t, budgets, path+" bind", millisBudget{1, interactionDelay}, func(b map[string]millisBudget) []string {
			return symbolDifferences(millisDeclarations(files, b), b)
		})
	})
}

func TestDurationGateFixtures(t *testing.T) {
	t.Run("animation", testAnimationDurations)
	t.Run("categories", func(t *testing.T) {
		const mixed = interactionDelay + "," + physicsWindow
		for _, b := range []millisBudget{{2, mixed}, {2, transitionTiming}} {
			if !b.valid() {
				t.Errorf("rejected timing budget %+v", b)
			}
		}
		for _, b := range []millisBudget{{0, domainTiming}, {1, mixed}, {3, mixed}, {2, interactionDelay + ",unknown"}} {
			if b.valid() {
				t.Errorf("accepted invalid timing budget %+v", b)
			}
		}
	})
	fixtureTracks(t, `import ("time"; th "github.com/mira-lake/mila-ui/ui/theme"; clock "time"; . "time")
 const alias = th.DurationFast
 const raw = 20 * (clock.Millisecond)
 func f(now,start time.Time) {
  _ = alias+th.DurationNormal
  _ = -alias
  _ = time.Duration(float64(alias)*0.5)
  _ = th.DurationNormal-now.Sub(start)
  _ = alias.Seconds()
  _ = alias
  local:=struct{Millisecond int}{1}
  _=local.Millisecond
  _=struct{Millisecond int}{Millisecond:1}
  _=Millisecond
  _=(alias+th.DurationNormal)>>1
  _=alias<<1
  _=th.DurationSlow%alias
 }`, func(t *testing.T, f productionFile) {
		files := map[string]productionFile{"ui/example/timing.go": f}
		if got := len(durationArithmetic(f, durationConstants(files))); got != 6 {
			t.Errorf("duration expressions = %d, want 6", got)
		}
		if got := rawMillisReferences(f, f.file); got != 2 {
			t.Errorf("millisecond references = %d, want 2", got)
		}
		const key = "ui/example/timing.go raw"
		checkSymbolFixtures(t, map[string]millisBudget{key: {1, domainTiming}, "ui/example/timing.go f": {1, domainTiming}}, key, millisBudget{0, domainTiming}, func(b map[string]millisBudget) []string { return symbolDifferences(millisDeclarations(files, b), b) })
	})
}
