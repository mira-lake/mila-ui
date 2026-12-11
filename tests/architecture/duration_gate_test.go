package architecture_test

import (
	"go/ast"
	"go/token"
	"go/types"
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
		} else if strings.HasPrefix(syntaxImportMember(expr, imports, milaThemeImportPath), "Duration") {
			return true, true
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

var rawMillisBudgets = map[string]millisBudget{
	"ui/actioncluster/paint.go actionClusterPulsePeriod":                     {1, ambientPeriod},
	"ui/badge/box.go BadgeBox":                                               {2, transitionTiming},
	"ui/button/content.go buttonIcon":                                        {1, transitionTiming},
	"ui/button/copy.go copyButtonIcon":                                       {1, transitionTiming},
	"ui/button/group.go toggleEnterFadeDur":                                  {1, transitionTiming},
	"ui/button/group.go toggleEnterScaleDur":                                 {1, transitionTiming},
	"ui/button/group.go toggleExitFadeDur":                                   {1, transitionTiming},
	"ui/button/group.go toggleExitScaleDur":                                  {1, transitionTiming},
	"ui/button/group.go toggleJoinDur":                                       {1, transitionTiming},
	"ui/button/group.go toggleSplitDur":                                      {1, transitionTiming},
	"ui/button/hold.go holdConfirmSettleDuration":                            {1, transitionTiming},
	"ui/button/pixel.go summaryGlyph":                                        {1, ambientPeriod},
	"ui/button/pixel_field.go (*pixelField).animateFold":                     {3, physicsWindow},
	"ui/button/pixel_field.go pixelDecay":                                    {1, physicsWindow},
	"ui/button/pixel_field.go pixelRippleLife":                               {1, physicsWindow},
	"ui/button/progress.go buttonProgressRadii":                              {1, ambientPeriod},
	"ui/button/send.go sendButtonTransition":                                 {1, transitionTiming},
	"ui/button/slide_motion.go slideBusyPeriod":                              {1, ambientPeriod},
	"ui/button/slide_motion.go slideDetentDuration":                          {1, transitionTiming},
	"ui/button/slide_motion.go slideSweepDuration":                           {1, transitionTiming},
	"ui/button/undo.go UndoButton":                                           {2, domainTiming},
	"ui/button/undo.go undoDrainBaseDuration":                                {1, domainTiming},
	"ui/button/undo.go undoDrainExtraDuration":                               {1, domainTiming},
	"ui/calendar/reel_gesture.go (reelDrum).scroll":                          {1, physicsWindow},
	"ui/calendar/reel_keys.go (reelDrum).typeText":                           {1, interactionDelay},
	"ui/card/tool_call.go ToolCall":                                          {1, transitionTiming},
	"ui/card/tool_call_activity.go toolCallActivity":                         {1, ambientPeriod},
	"ui/card/tool_call_activity.go toolCallRecapBeam":                        {1, ambientPeriod},
	"ui/card/tool_call_transition.go toolCallCheckHandoffDuration":           {1, transitionTiming},
	"ui/card/tool_call_transition.go toolCallDirectHandoffDuration":          {1, transitionTiming},
	"ui/card/tool_group.go groupCloseMotion":                                 {1, transitionTiming},
	"ui/card/tool_group.go groupOpenMotion":                                  {1, transitionTiming},
	"ui/chart/bar.go renderBarMarksAndFootprints":                            {2, transitionTiming},
	"ui/chart/line_motion.go lineMotionDuration":                             {1, transitionTiming},
	"ui/chart/sparkline_motion.go sparklineMotionDuration":                   {1, transitionTiming},
	"ui/checklist/todo.go todoRail":                                          {1, transitionTiming},
	"ui/codeblock/highlights.go locatePulseFadeDuration":                     {1, transitionTiming},
	"ui/codeblock/highlights.go locatePulseReducedHoldDuration":              {1, transitionTiming},
	"ui/colorpicker/colorpicker.go panelExpandSpring":                        {1, transitionTiming},
	"ui/colorpicker/spectrum.go sampleScale":                                 {1, transitionTiming},
	"ui/colorpicker/swatches.go swatchItemSpring":                            {1, transitionTiming},
	"ui/colorpicker/swatches.go swatchesStrip":                               {1, transitionTiming},
	"ui/composer/draftbox.go draftPreviewHoldDuration":                       {1, interactionDelay},
	"ui/composer/orchestration.go orchRemovalDuration":                       {1, transitionTiming},
	"ui/composer/orchestration.go renderOrchestrationRail":                   {1, transitionTiming},
	"ui/composer/orchestration_drag.go stepOrchDrag":                         {1, physicsWindow},
	"ui/composer/orchestration_pill.go renderOrchBlockPill":                  {1, transitionTiming},
	"ui/composer/queue_preview_panel.go renderOrchHoverPreviewOverlay":       {3, transitionTiming},
	"ui/composer/state.go escapeStopDoubleWindow":                            {1, interactionDelay},
	"ui/composer/toolbar.go buildToolbar":                                    {2, transitionTiming},
	"ui/dropzone/motion.go smoothSpring":                                     {1, transitionTiming},
	"ui/dropzone/motion.go snappySpring":                                     {1, transitionTiming},
	"ui/expandabletext/text.go Text":                                         {1, transitionTiming},
	"ui/filetree/drag.go (*treeView).dropTarget":                             {1, interactionDelay},
	"ui/floatingpanel/panel.go buildPanel":                                   {2, transitionTiming},
	"ui/heatmap/heatmap.go heatmapProgress":                                  {2, transitionTiming},
	"ui/heatmap/heatmap.go heatmapSweep":                                     {1, transitionTiming},
	"ui/heatmap/heatmap.go renderHeatmapHeader":                              {1, transitionTiming},
	"ui/icons/animated.go (*Animated).SettleDuration":                        {2, transitionTiming},
	"ui/icons/animated.go animatedSettleDefault":                             {1, transitionTiming},
	"ui/icons/animated.go animatedSpinSettleMax":                             {1, transitionTiming},
	"ui/icons/animated_recipes.go animatedRegistry":                          {26, transitionTiming},
	"ui/icons/morph.go morphDefaultDuration":                                 {1, transitionTiming},
	"ui/imageviewer/thumbnail.go Thumbnail":                                  {1, transitionTiming},
	"ui/imageviewer/viewer.go Viewer":                                        {2, transitionTiming},
	"ui/imageviewer/viewer.go flightExitDuration":                            {1, transitionTiming},
	"ui/imageviewer/viewer.go renderViewerFlightLayer":                       {1, transitionTiming},
	"ui/inlineedit/view.go barTransition":                                    {2, transitionTiming},
	"ui/markdown/reveal.go defaultReaderReveal":                              {1, transitionTiming},
	"ui/messagenav/directory.go rowHoverAnim":                                {1, transitionTiming},
	"ui/messagenav/navigator.go directoryEnterAnim":                          {1, transitionTiming},
	"ui/messagenav/rail.go alphaFollow":                                      {1, transitionTiming},
	"ui/messagenav/rail.go alphaRest":                                        {1, transitionTiming},
	"ui/messagenav/rail.go inkAnim":                                          {1, transitionTiming},
	"ui/messagenav/rail.go previewAnim":                                      {1, transitionTiming},
	"ui/messagenav/rail.go previewOpenDelay":                                 {1, interactionDelay},
	"ui/messagenav/rail.go thickFollow":                                      {1, transitionTiming},
	"ui/messagenav/rail.go thickRest":                                        {1, transitionTiming},
	"ui/messagenav/rail.go waveFollow":                                       {1, transitionTiming},
	"ui/messagenav/rail.go waveRest":                                         {1, transitionTiming},
	"ui/meter/capacity.go renderCapacityPopoverTrack":                        {1, transitionTiming},
	"ui/meter/context_ring.go contextRingRender":                             {4, ambientPeriod},
	"ui/meter/reading.go capacityBar":                                        {1, transitionTiming},
	"ui/meter/view.go usageHoverDuration":                                    {1, transitionTiming},
	"ui/meter/view.go usageInspectionHeadline":                               {1, transitionTiming},
	"ui/meter/view.go usageTrack":                                            {1, transitionTiming},
	"ui/meter/window.go (*contextCompactionStatus).button":                   {1, domainTiming},
	"ui/meter/window.go ContextWindow":                                       {1, transitionTiming},
	"ui/meter/window_legend.go contextWindowCategories":                      {1, transitionTiming},
	"ui/notification/notification.go (*State).Show":                          {1, domainTiming},
	"ui/notificationcenter/bell.go notificationBellRingDuration":             {1, transitionTiming},
	"ui/notificationcenter/row.go renderRow":                                 {1, transitionTiming},
	"ui/pagetransition/motion.go fadeEnter":                                  {1, transitionTiming},
	"ui/pagetransition/motion.go fadeExit":                                   {1, transitionTiming},
	"ui/pagetransition/motion.go riseExit":                                   {1, transitionTiming},
	"ui/pagetransition/motion.go slideEnter":                                 {1, transitionTiming},
	"ui/pagetransition/motion.go slideExit":                                  {1, transitionTiming},
	"ui/progressring/ring.go arcDuration":                                    {1, transitionTiming},
	"ui/progressring/ring.go breathPeriod":                                   {1, ambientPeriod},
	"ui/quotapool/card.go DetailCard":                                        {1, ambientPeriod},
	"ui/quotapool/card.go renderCardRefreshButton":                           {1, ambientPeriod},
	"ui/quotapool/pool.go levelAnimDuration":                                 {1, transitionTiming},
	"ui/quotapool/pool.go rippleDuration":                                    {1, transitionTiming},
	"ui/quotapool/rail.go hoverRefreshDelay":                                 {1, interactionDelay},
	"ui/quotapool/rail_popover.go renderRailPopover":                         {1, transitionTiming},
	"ui/recorder/inplace.go inPlacePulsePeriod":                              {1, ambientPeriod},
	"ui/recorder/inplace_paint.go inPlaceEqBars":                             {4, ambientPeriod},
	"ui/recorder/recorder.go Recorder":                                       {1, transitionTiming},
	"ui/recorder/waveform.go (*waveformMotion).update":                       {3, physicsWindow},
	"ui/reorderlist/drag.go autoScrollInitDT":                                {1, physicsWindow},
	"ui/reorderlist/drag.go ordinalSpring":                                   {1, transitionTiming},
	"ui/reorderlist/row.go gripAnimation":                                    {1, transitionTiming},
	"ui/searchresults/view.go FadePreview":                                   {1, transitionTiming},
	"ui/selectionbar/bar.go exitDuration":                                    {1, transitionTiming},
	"ui/selectionbar/bar.go reducedEnterDuration":                            {1, transitionTiming},
	"ui/shortcut/recorder_view.go renderRecorderTriggerBody":                 {1, transitionTiming},
	"ui/sidebar/motion.go sidebarChangeTransition":                           {1, transitionTiming},
	"ui/sidebar/workspace_reorder.go workspaceDragAutoScrollStep":            {1, physicsWindow},
	"ui/skeleton/appearance.go cycle":                                        {1, ambientPeriod},
	"ui/slider/bubble.go sliderBubbleIdlePollInterval":                       {1, interactionDelay},
	"ui/slider/bubble.go sliderBubbleKeyStepHold":                            {1, interactionDelay},
	"ui/slider/elastic.go elasticPullSpring":                                 {1, transitionTiming},
	"ui/slider/elastic.go elasticWaveFollow":                                 {1, transitionTiming},
	"ui/slider/elastic.go elasticWaveRest":                                   {1, transitionTiming},
	"ui/slider/reasoning.go reasoningFadeAnim":                               {1, transitionTiming},
	"ui/slider/reasoning_basic.go basicReasoningHandleAnim":                  {1, transitionTiming},
	"ui/slider/reasoning_basic_pixel.go (*basicReasoningPixelField).prepare": {3, physicsWindow},
	"ui/slider/reasoning_basic_pixel.go basicPixelDecayActive":               {1, physicsWindow},
	"ui/slider/reasoning_basic_pixel.go basicPixelDecayExit":                 {1, physicsWindow},
	"ui/slider/reasoning_basic_pixel.go basicPixelEchoDur":                   {1, transitionTiming},
	"ui/slider/reasoning_basic_pixel.go basicPixelFadeIn":                    {1, transitionTiming},
	"ui/slider/reasoning_basic_pixel.go basicPixelFadeOut":                   {1, transitionTiming},
	"ui/slider/reasoning_basic_pixel.go basicPixelImpactDur":                 {1, transitionTiming},
	"ui/slider/reasoning_basic_pixel.go basicPixelRestDuration":              {1, transitionTiming},
	"ui/slider/reasoning_basic_pixel.go basicPixelSurgeDur":                  {1, transitionTiming},
	"ui/slider/reasoning_basic_pixel.go basicPixelSweepDur":                  {1, transitionTiming},
	"ui/speechbubble/attachment.go Attachment":                               {1, transitionTiming},
	"ui/spoiler/text.go Text":                                                {4, transitionTiming},
	"ui/status/indicator.go Symbol":                                          {1, ambientPeriod},
	"ui/status/session.go sessionPulsePeriod":                                {1, ambientPeriod},
	"ui/surface/drawer.go Drawer":                                            {1, transitionTiming},
	"ui/table/pagination.go pageNavBeltSpring":                               {1, transitionTiming},
	"ui/table/valuebar.go valueBarUpdateDuration":                            {1, transitionTiming},
	"ui/table/valuebar_entrance.go valueBarEntranceDuration":                 {1, transitionTiming},
	"ui/table/valuebar_entrance.go valueBarStaggerStep":                      {1, transitionTiming},
	"ui/tabs/plucked.go pluckedCloseDuration":                                {1, transitionTiming},
	"ui/tabs/plucked.go pluckedOpenDuration":                                 {1, transitionTiming},
	"ui/tabs/plucked.go pluckedVelWindow":                                    {1, physicsWindow},
	"ui/tabs/reorder.go autoScrollStripOnDrag":                               {1, physicsWindow},
	"ui/tabs/reorder.go tabAutoScrollStep":                                   {1, physicsWindow},
	"ui/tabs/reorder.go tabNeighborSpring":                                   {1, transitionTiming},
	"ui/tabs/reorder.go tabSettleSpring":                                     {1, transitionTiming},
	"ui/tag/tag.go tagLeadingIcon":                                           {1, transitionTiming},
	"ui/taskcard/sent.go (*dispatchSignal).paint":                            {1, transitionTiming},
	"ui/terrain/geometry.go terrainWave":                                     {2, ambientPeriod},
	"ui/terrain/geometry.go terrainWaveDuration":                             {1, transitionTiming},
	"ui/terrain/terrain.go terrainStage":                                     {1, transitionTiming},
	"ui/terrain/terrain.go terrainSummary":                                   {1, transitionTiming},
	"ui/threadpanel/files_types.go filesAutoSaveDelay":                       {1, domainTiming},
	"ui/working/activity.go drawWorkingActivity":                             {3, ambientPeriod},
	"ui/working/activity.go workingActivityInBar":                            {1, ambientPeriod},
	"ui/working/face.go (*workingFaceTransition).sample":                     {1, transitionTiming},
	"ui/working/moon.go workingMoonPeriod":                                   {1, ambientPeriod},
	"ui/working/motion.go (*workingBarClock).step":                           {2, physicsWindow},
	"ui/working/motion.go thinkingWavePeriod":                                {1, ambientPeriod},
	"ui/working/motion.go workingWavePeriod":                                 {1, ambientPeriod},
	"ui/working/text_enhanced.go (*workingStatusMotion).paint":               {5, physicsWindow},
	"ui/working/text_enhanced.go workingWordEnter":                           {1, transitionTiming},
	"ui/working/text_enhanced.go workingWordExit":                            {1, transitionTiming},
	"ui/working/text_enhanced.go workingWordReveal":                          {1, transitionTiming},
	"ui/working/text_enhanced.go workingWordStagger":                         {1, transitionTiming},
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
		switch budget.category {
		case ambientPeriod, domainTiming, interactionDelay, physicsWindow, transitionTiming:
		default:
			t.Errorf("%s: timing budget needs a category", name)
		}
	}
	checkGateBudget(t, millisDeclarations(uiGateFiles(t), rawMillisBudgets), rawMillisBudgets)
}

func TestDurationGateFixtures(t *testing.T) {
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
