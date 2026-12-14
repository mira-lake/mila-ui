package architecture_test

import (
	"go/ast"
	"go/constant"
	"go/token"
	"maps"
	"path"
	"slices"
	"strings"
	"testing"
)

// A window-only reader belongs to the declaration that combines it with
// local state. An extra default in the same file must still be reviewed.
var ambientMotionDefaults = map[string]int{
	// Policy display and options-free meters.
	"ui/appearance/section_motion.go (*panel).motionSection": 1,

	// Scoped reduced-motion helpers.
	"ui/motion/tracked.go TrackedAnimated": 1,

	// Window state is shared across independently sampled options or cells.
	"ui/badge/badge.go buildIndicatorNode":                        1,
	"ui/pathpicker/interaction.go bind":                           1,
	"ui/table/valuebar.go mountValueBarCell":                      1,
	"ui/table/valuebar_entrance.go mountValueBarEntranceProgress": 1,
	"ui/tableofcontents/navigation.go mountNavigation":            1,
	"ui/working/motion.go bindPaint":                              1, // The draw callback applies the local veto.

	// Scoped reduced-motion widgets consume motion.Reduced(false) via theme.WithReducedMotion.
	"ui/actioncluster/cluster.go mountCluster":                        1,
	"ui/backdrop/hexagon.go Hexagon":                                  1,
	"ui/badge/box.go mountBadgeBox":                                   1,
	"ui/button/button.go styleButtonInternal":                         1,
	"ui/button/content.go buttonIcon":                                 1,
	"ui/button/copy.go mountCopyButton":                               1,
	"ui/button/expand.go mountExpandingIconButton":                    1,
	"ui/button/group.go mountToggleGroup":                             1,
	"ui/button/hold.go mountHoldButton":                               1,
	"ui/button/pixel.go SummaryField":                                 1,
	"ui/button/pixel.go mountPixelButton":                             1,
	"ui/button/pixel_retry.go RetryField":                             1,
	"ui/button/progress.go attachButtonProgress":                      1,
	"ui/button/send.go SendButton":                                    1,
	"ui/button/slide.go mountSlideConfirm":                            1,
	"ui/button/undo.go mountUndoButton":                               1,
	"ui/checkbox/checkbox.go buildCheckbox":                           1,
	"ui/checkboxcard/cards.go mountCards":                             1,
	"ui/codeblock/codeblock.go mountCodeBlock":                        1,
	"ui/compare/compare.go Compare":                                   1,
	"ui/compare/wipe.go mountWipe":                                    1,
	"ui/dropzone/view.go View":                                        1,
	"ui/expandabletext/text.go mountText":                             1,
	"ui/filetree/view.go FileTree":                                    1,
	"ui/gauge/gauge.go mountGauge":                                    1,
	"ui/icons/morph.go mountMorph":                                    1,
	"ui/input/autovalue.go AutoValue":                                 1,
	"ui/input/float.go FloatInput":                                    1,
	"ui/motion/blur.go mountBlurOutUp":                                1,
	"ui/motion/numeric.go applyNumeric":                               1,
	"ui/motion/numeric.go mountNumericText":                           1,
	"ui/motion/panel.go newPanelReveal":                               1,
	"ui/motion/shimmer.go mountTextShimmer":                           1,
	"ui/motion/swap.go newTextSwap":                                   1,
	"ui/notification/stack.go NotificationViewport":                   1,
	"ui/pagetransition/page.go mountRegion":                           1,
	"ui/progressring/ring.go mountRing":                               1,
	"ui/radiocard/radiocard.go mountCards":                            1,
	"ui/recorder/recorder.go Recorder":                                1,
	"ui/scrollprogress/bar.go Bar":                                    1,
	"ui/scrollprogress/ring.go Ring":                                  1,
	"ui/segmented/segmented.go mountSegmented":                        1,
	"ui/selectionbar/bar.go mountBar":                                 1,
	"ui/shortcut/recorder.go Recorder":                                1,
	"ui/skeleton/appearance.go newPlaceholderPaint":                   1,
	"ui/slider/elastic.go ElasticSlider":                              1,
	"ui/slider/range.go RangeSlider":                                  1,
	"ui/slider/reasoning.go mountReasoningSlider":                     1,
	"ui/slider/reasoning_basic.go mountBasicReasoningSlider":          1,
	"ui/slider/slider.go Slider":                                      1,
	"ui/spinner/spinner.go Spinner":                                   1,
	"ui/split/shell.go ShellLayout":                                   1,
	"ui/spoiler/text.go mountText":                                    1,
	"ui/table/pagination.go mountPageNav":                             1,
	"ui/table/table.go mountTable":                                    1,
	"ui/tag/animated.go mountAnimatedTags":                            1,
	"ui/tag/tag.go mountCheckableTag":                                 1,
	"ui/tag/tag.go mountLinkTag":                                      1,
	"ui/tag/tag.go mountTag":                                          1,
	"ui/taginput/input.go Input":                                      1,
	"ui/calendar/reel_card.go dateReelCard":                           1,
	"ui/chart/bar.go BarChart":                                        1,
	"ui/chart/line.go trendChart":                                     1,
	"ui/chart/pie.go PieChart":                                        1,
	"ui/chart/sparkline.go Sparkline":                                 1,
	"ui/colorpicker/colorpicker.go ColorPicker":                       1,
	"ui/floatingpanel/panel.go buildPanel":                            1,
	"ui/heatmap/heatmap.go ActivityHeatmap":                           1,
	"ui/hovercard/hovercard.go (*cardController).mount":               1,
	"ui/imageviewer/thumbnail.go mountThumbnail":                      1,
	"ui/imageviewer/viewer.go Viewer":                                 1,
	"ui/menu/action_popup.go newActionPopup":                          1,
	"ui/menu/menu.go buildPopupInternal":                              1,
	"ui/messagenav/directory.go mountDirectory":                       1,
	"ui/messagenav/navigator.go mountNavigator":                       1,
	"ui/messagenav/rail.go mountRail":                                 1,
	"ui/reorderlist/reorderlist.go renderList":                        1,
	"ui/searchresults/view.go mountFadePreview":                       1,
	"ui/speechbubble/attachment.go Attachment":                        1,
	"ui/speechbubble/disclosure.go (*message).composite":              1,
	"ui/status/bar.go mountBar":                                       1,
	"ui/status/bar_legend.go mountBarLegendWithTable":                 1,
	"ui/status/indicator.go Symbol":                                   1,
	"ui/status/marker.go TaskMarker":                                  1,
	"ui/status/session.go SessionStatusDot":                           1,
	"ui/surface/drawer.go Drawer":                                     1,
	"ui/terrain/terrain.go ActivityTerrain":                           1,
	"ui/treetable/treetable.go mountTreeTable":                        1,
	"ui/checklist/todo_rail.go mountTodoRail":                         1,
	"ui/filter/editor.go mountEditor":                                 1,
	"ui/inlineedit/view.go (*documentView).mount":                     1,
	"ui/machineview/view.go mountView":                                1,
	"ui/markdown/focus_rail.go FocusRail":                             1,
	"ui/markdown/reader.go mountMarkdownReader":                       1,
	"ui/notificationcenter/bell_button.go renderBellTrigger":          1,
	"ui/picker/picker.go resolveSelectOpts":                           1,
	"ui/sidebar/sidebar.go mountSidebar":                              1,
	"ui/sidebar/workspace_toolbar.go mountWorkspaceSectionBar":        1,
	"ui/sidebar/workspace_tree.go mountWorkspaceTree":                 1,
	"ui/tabs/tabs.go (*tabsState).bindInputs":                         1,
	"ui/taskmonitor/reactive.go newMonitor":                           1,
	"ui/toggle/toggle.go buildSwitchCore":                             1,
	"ui/toolbar/toolbar.go mountToolbar":                              1,
	"ui/card/expandable.go ExpandableCard":                            1,
	"ui/card/tool_call.go ToolCall":                                   1,
	"ui/card/tool_group.go ToolGroup":                                 1,
	"ui/settings/disclosure.go renderDisclosureRow":                   1,
	"ui/settings/subnav.go renderDefaultSubNav":                       1,
	"ui/meter/reactive.go observeAvailability":                        1,
	"ui/taskcard/sent.go sentCall":                                    1,
	"ui/quotapool/motion.go observeHost":                              1,
	"ui/composer/binding.go observeHostGate":                          1,
	"ui/threadpanel/chrome.go renderPromoteTabIconButton":             1,
	"ui/threadpanel/collaboration.go CollaborationPanel":              1,
	"ui/threadpanel/launch_canvas.go LaunchCanvas":                    1,
	"ui/threadpanel/overview_sections.go renderOverviewCollaboration": 1,
}

func reducedFunction(f productionFile, expr ast.Expr) bool {
	for range 16 {
		switch e := ast.Unparen(expr).(type) {
		case *ast.IndexExpr:
			expr = e.X
			continue
		case *ast.Ident:
			if value := syntaxBindingValue(e); value != nil {
				expr = value
				continue
			}
		}
		return gateMember(f, expr, milaUIPrefix+"motion") == "Reduced"
	}
	return false
}

func motionDefaults(f productionFile) int {
	return countMotionDefaults(f.file, f)
}

func countMotionDefaults(node ast.Node, f productionFile) int {
	count := 0
	for n := range ast.Preorder(node) {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 || !reducedFunction(f, call.Fun) {
			continue
		}
		arg := ast.Unparen(call.Args[0])
		if fn, ok := arg.(*ast.FuncLit); ok && len(fn.Body.List) == 1 {
			if ret, ok := fn.Body.List[0].(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
				arg = ret.Results[0]
			}
		}
		v := gateValue(f, arg)
		if v != nil && v.Kind() == constant.Bool && !constant.BoolVal(v) {
			count++
		}
	}
	return count
}

func motionField(name string) bool {
	return name == "ReduceMotion" || name == "ReduceMotionFunc" || name == "ReduceMotionReader"
}

func motionOverrideFields(f productionFile) map[any]string {
	fields := map[any]string{}
	for _, decl := range f.file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.TYPE {
			continue
		}
		for _, spec := range group.Specs {
			ty := spec.(*ast.TypeSpec)
			st, ok := ast.Unparen(ty.Type).(*ast.StructType)
			if !ok || !ty.Name.IsExported() {
				continue
			}
			for _, field := range st.Fields.List {
				for _, id := range field.Names {
					if !motionField(id.Name) || id.Name == "ReduceMotion" && !boolField(f, field.Type) {
						continue
					}
					name := ty.Name.Name
					if id.Name != "ReduceMotion" {
						name += "." + id.Name
					}
					fields[gateBinding(f, id)] = name
					if id.Obj != nil {
						fields[id.Obj] = name
					}
				}
			}
		}
	}
	return fields
}

func motionOverrideReads(f productionFile, index syntaxTypeIndex) map[any]bool {
	ignored := map[*ast.SelectorExpr]bool{}
	for n := range ast.Preorder(f.file) {
		s, ok := n.(*ast.AssignStmt)
		if !ok || (s.Tok != token.ASSIGN && s.Tok != token.DEFINE) {
			continue
		}
		for i, lhs := range s.Lhs {
			expr := ast.Unparen(lhs)
			if id, ok := expr.(*ast.Ident); ok && id.Name == "_" && len(s.Lhs) == len(s.Rhs) {
				expr = ast.Unparen(s.Rhs[i])
			}
			if sel, ok := expr.(*ast.SelectorExpr); ok && motionField(sel.Sel.Name) {
				ignored[sel] = true
			}
		}
	}
	got := map[any]bool{}
	for n := range ast.Preorder(f.file) {
		s, ok := n.(*ast.SelectorExpr)
		if !ok || !motionField(s.Sel.Name) || ignored[s] {
			continue
		}
		if f.info != nil {
			if selection := f.info.Selections[s]; selection != nil {
				got[selection.Obj()] = true
			}
		} else if field := index.structField(s, 0); field != nil {
			for _, id := range field.Names {
				if id.Name == s.Sel.Name {
					got[id.Obj] = true
				}
			}
		}
	}
	return got
}

func packageMotionOverrides(files []productionFile) map[string]bool {
	index := syntaxTypeIndex{}
	// Prefer active declarations for unresolved type names in inactive files.
	for _, typed := range []bool{false, true} {
		for _, f := range files {
			if (f.info != nil) != typed {
				continue
			}
			for name, obj := range f.file.Scope.Objects {
				if spec, ok := obj.Decl.(*ast.TypeSpec); ok {
					index[name] = spec
				}
			}
		}
	}
	declarations := map[any]string{}
	reads := map[any]bool{}
	for _, f := range files {
		maps.Copy(declarations, motionOverrideFields(f))
		maps.Copy(reads, motionOverrideReads(f, index))
	}
	consumed := map[string]bool{}
	for key, name := range declarations {
		consumed[name] = consumed[name] || reads[key]
	}
	return consumed
}

func TestComponentMotionOverride(t *testing.T) {
	defaults := map[string]int{}
	files := uiGateFiles(t)
	packages := map[string][]productionFile{}
	for _, filename := range slices.Sorted(maps.Keys(files)) {
		f := files[filename]
		declarationNodes(f.file, func(symbol string, d ast.Decl) {
			if n := countMotionDefaults(d, f); n > 0 {
				defaults[filename+" "+symbol] += n
			}
		})
		dir := path.Dir(filename)
		packages[dir] = append(packages[dir], f)
	}
	for dir, pkg := range packages {
		for name, read := range packageMotionOverrides(pkg) {
			if !read {
				if !strings.Contains(name, ".") {
					name += ".ReduceMotion"
				}
				t.Errorf("%s: %s is never read", dir, name)
			}
		}
	}
	checkGateBudget(t, defaults, ambientMotionDefaults)
}

// Check each override independently, including write-only siblings on a
// type whose static option is consumed.
func TestComponentMotionOverrideReaders(t *testing.T) {
	fixtureTracks(t, `import (
        sdk "github.com/egoist/mygo/ui"
        m "github.com/mira-lake/mila-ui/ui/motion"
    )
    type Options struct {
        ReduceMotion bool
        ReduceMotionFunc func() bool
        ReduceMotionReader sdk.Reader[bool]
    }
    type Other struct {
        ReduceMotion bool
        ReduceMotionFunc func() bool
        ReduceMotionReader sdk.Reader[bool]
    }
    func mount(o Options, x Other) {
        const off = !true
        read := m.Reduced[bool]
        _ = read(off)
        _ = m.Reduced[bool](false)
        _ = m.Reduced(func() bool { return false })
        _ = m.Reduced(true)
        _ = m.Reduced(o.ReduceMotion)
        _ = m.Reduced(x.ReduceMotionFunc)
        _ = m.Reduced(x.ReduceMotionReader.Get)
        o.ReduceMotionFunc, o.ReduceMotionReader = nil, nil
        x.ReduceMotion = true
        _, _ = x.ReduceMotion, o.ReduceMotionFunc
    }
    `, func(t *testing.T, f productionFile) {
		if got := motionDefaults(f); got != 3 {
			t.Errorf("window-only readers = %d, want 3", got)
		}
		checkGateBudget(t, packageMotionOverrides([]productionFile{f}), map[string]bool{
			"Options": true, "Options.ReduceMotionFunc": false, "Options.ReduceMotionReader": false,
			"Other": false, "Other.ReduceMotionFunc": true, "Other.ReduceMotionReader": true,
		})
	})
}
