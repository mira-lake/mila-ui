package gallery

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

var reducedMotionTesterOptions = ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}

func TestGalleryHiddenDetailPlayback(t *testing.T) {
	for _, detail := range []string{"ToolCall-02", "ToolCall-03", "ToolCall-04", "ToolCall-05", "AIInlineEdit-03"} {
		for _, destination := range []string{"#components?q=unmatched-component", "#components/module/badge"} {
			t.Run(detail+"/"+destination, func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				if _, ok := catalogLocator(detail); !ok {
					t.Fatalf("unknown fixture %q", detail)
				}
				s.RestoreBrowserLocation("#components/" + detail)
				if detail == "ToolCall-02" {
					s.toolCall.page, s.toolCall.selectedCase = "index", "practice"
				}
				var now func() time.Time
				builds := 0
				tt := newGalleryTester(t, func() {
					c := ui.Current()
					now = c.Now
					builds++
					s.View()
				}, 1440, 900, reducedMotionTesterOptions)
				var clock *toolReplayClock
				switch detail {
				case "ToolCall-02":
					clock = &s.toolCall.overviewClock
					doc := s.documentState()
					doc.jump("cases")
					tt.Frame()
					doc.Scroll.ScrollTo(0, doc.Scroll.MaxY())
					tt.Frame()
					mustClick(t, tt, galleryText("zh-Hans", "callCheckAction"))
				case "ToolCall-03":
					clock = &s.toolCall.group.clock
				}
				tt.Advance(100 * time.Millisecond)
				if clock != nil && (clock.mounted == nil || *clock.mounted == 0 || !clock.pausedAt.IsZero() || tt.Timers() == 0) {
					t.Fatal("visible replay did not start")
				}
				if detail == "ToolCall-02" && (len(s.toolCall.events) != 1 || s.toolCall.events[0].started.IsZero() || !tt.HasText("执行命令 go test 运行中 0.1 s")) {
					t.Fatalf("check was not running: %v", s.toolCall.events)
				}
				s.RestoreBrowserLocation(destination)
				tt.Frame()
				tt.Advance(150 * time.Millisecond) // Drain the previously requested frame and route layout.
				var paused, virtual time.Time
				if clock != nil {
					paused = clock.pausedAt
					virtual = paused.Add(-clock.offset)
					if paused.IsZero() {
						t.Fatal("hidden replay did not pause")
					}
				}
				before := builds
				storyElapsed := s.toolCall.story.elapsed
				qStoryElapsed := s.toolCall.questionStory.elapsed
				var inlineStep int
				if detail == "AIInlineEdit-03" {
					d := s.InlineEdits.Forms[2]
					if d == nil || d.Pending.Peek() == nil {
						t.Fatal("stream did not start")
					}
					inlineStep = d.Pending.Peek().Step
				}
				tt.Advance(2 * time.Second)
				if builds != before {
					t.Errorf("hidden detail rebuilt %d times", builds-before)
				}
				if s.toolCall.story.elapsed != storyElapsed {
					t.Error("hidden narrative advanced")
				}
				if s.toolCall.questionStory.elapsed != qStoryElapsed {
					t.Error("hidden question narrative advanced")
				}
				if detail == "AIInlineEdit-03" {
					if p := s.InlineEdits.Forms[2].Pending.Peek(); p == nil || p.Step != inlineStep {
						t.Error("hidden inline reply advanced")
					}
				}
				if clock != nil && (!clock.pausedAt.Equal(paused) || !clock.pausedAt.Add(-clock.offset).Equal(virtual)) {
					t.Fatal("hidden replay advanced")
				}
				// Routing restores the clock at the current instant. The next
				// tester frame adds its own visible interval.
				resumed := now()
				s.RestoreBrowserLocation("#components/" + detail)
				tt.Frame()
				if clock != nil && (!clock.pausedAt.IsZero() || !resumed.Add(-clock.offset).Equal(virtual)) {
					t.Fatalf("replay did not resume at its paused time: delta %v", resumed.Add(-clock.offset).Sub(virtual))
				}
				if s.toolCall.story.elapsed != storyElapsed {
					t.Error("narrative clock caught up across the hidden interval")
				}
				if s.toolCall.questionStory.elapsed != qStoryElapsed {
					t.Error("question narrative clock caught up across the hidden interval")
				}
				tt.Advance(time.Second)
				if clock != nil && (!clock.pausedAt.IsZero() || now().Add(-clock.offset).Sub(virtual) < time.Second) {
					t.Fatal("visible replay clock did not advance")
				}
				if detail == "ToolCall-02" && !tt.HasText("执行命令 go test ./tests/export 运行中 1.1 s") {
					t.Fatal("resumed check did not follow its visible time")
				}
				if detail == "ToolCall-04" && s.toolCall.story.elapsed <= storyElapsed {
					t.Fatal("the visible narrative did not resume")
				}
				if detail == "ToolCall-05" && s.toolCall.questionStory.elapsed <= qStoryElapsed {
					t.Fatal("the visible question narrative did not resume")
				}
			})
		}
	}
}

func TestGalleryModuleOwners(t *testing.T) {
	tests := []struct {
		id       string
		exercise func(*testing.T, *State, *ui.Tester) func()
	}{
		{"tool-call-story", func(t *testing.T, s *State, tt *ui.Tester) func() {
			s.toolCall.story.paused = true
			mustClick(t, tt, galleryText("zh-Hans", "callStorySkipToEnd"))
			return func() {
				if !s.toolCall.story.paused || s.toolCall.story.elapsed == narrativePlayback().endAt {
					t.Error("module narrative changed the original playback")
				}
			}
		}},
		{"tool-call-question-story", func(t *testing.T, s *State, tt *ui.Tester) func() {
			s.toolCall.questionStory.paused = true
			mustClick(t, tt, galleryText("zh-Hans", "callQuestionStoryInteractive"))
			return func() {
				if !s.toolCall.questionStory.paused || s.toolCall.questionStory.mode == qStoryModeInteractive {
					t.Error("module question narrative changed the original playback")
				}
			}
		}},
		{contextWindowID, func(t *testing.T, s *State, tt *ui.Tester) func() {
			s.ContextWindows.Form.init()
			s.ContextWindows.Form.Unknown.Set(true)
			tt.Frame()
			compact, ok := tt.AccessByRole(ui.RoleButton, "压缩上下文")
			if !ok || compact.Disabled {
				t.Fatal("module compaction inherited the detail's unknown context")
			}
			mustClick(t, tt, "压缩上下文")
			return func() {
				if !s.ContextWindows.Form.Unknown.Peek() || s.ContextWindows.Form.Compaction.Peek().Phase == meter.ContextCompactionRunning {
					t.Error("module compaction changed the original context window")
				}
			}
		}},
		{switchIDs[0], func(t *testing.T, s *State, tt *ui.Tester) func() {
			detail := &s.Switches.Forms[0]
			detail.Disabled.Set(true)
			tt.Frame()
			toggle, ok := tt.AccessByRole(ui.RoleSwitch, galleryText("zh-Hans", "switchLabel"))
			if !ok || toggle.Disabled {
				t.Fatal("module switch inherited the detail's disabled state")
			}
			r := toggle.Bounds
			tt.ClickAt(r.Center())
			if toggle, _ := tt.AccessByRole(ui.RoleSwitch, toggle.Name); toggle.Checked {
				t.Error("module switch did not change its own value")
			}
			return func() {
				if !detail.Disabled.Peek() || !detail.Values[0].Peek() {
					t.Error("module switch changed the original value")
				}
			}
		}},
		{selectIDs[0], func(t *testing.T, s *State, tt *ui.Tester) func() {
			detail := &s.Selects.Forms[0]
			detail.Single.Set("kimi")
			tt.Frame()
			trigger, ok := tt.AccessByRole(ui.RolePopUpButton, galleryText("zh-Hans", "selectLabel"))
			if !ok || trigger.Value != "Claude" {
				t.Fatalf("module selection inherited the detail choice: %+v", trigger)
			}
			r := trigger.Bounds
			tt.ClickAt(r.Center())
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			return func() {
				if detail.Single.Peek() != "kimi" {
					t.Error("module selection changed the original choice")
				}
			}
		}},
		{sliderIDs[0], func(t *testing.T, s *State, tt *ui.Tester) func() {
			detail := &s.Sliders.Forms[0]
			detail.Value.Set(19)
			tt.Frame()
			slider, ok := tt.AccessByRole(ui.RoleSlider, galleryText("zh-Hans", "sliderLabel"))
			if !ok || slider.Offscreen {
				t.Fatal("module slider is missing")
			}
			r := slider.Bounds
			tt.ClickAt(ui.Point{X: r.X + r.W*.75, Y: r.Y + r.H/2})
			return func() {
				if detail.Value.Peek() != 19 {
					t.Errorf("module slider changed the original value to %v", detail.Value.Peek())
				}
			}
		}},
		{tabsIDs[0], func(t *testing.T, s *State, tt *ui.Tester) func() {
			detail := &s.Tabs.Forms[0]
			detail.Selected.Set("notes")
			tt.Frame()
			mustClick(t, tt, tabsPageLabel((*detail.Pages.Peek())[1], "zh-Hans"))
			return func() {
				if detail.Selected.Peek() != "notes" {
					t.Errorf("module tab changed the original selection to %q", detail.Selected.Peek())
				}
			}
		}},
		{menuIDs[0], func(t *testing.T, s *State, tt *ui.Tester) func() {
			detail := &s.Menus.Forms[0]
			detail.Disabled.Set(true)
			tt.Frame()
			label := menuCopy("zh-Hans", "Trigger")
			trigger, ok := tt.AccessByRole(ui.RoleMenuButton, label)
			if !ok || trigger.Disabled {
				t.Fatal("module menu inherited the detail's disabled state")
			}
			r := trigger.Bounds
			tt.ClickAt(r.Center())
			if trigger, _ := tt.AccessByRole(ui.RoleMenuButton, label); !trigger.Expanded {
				t.Fatal("module menu did not open")
			}
			return func() {
				if !detail.Disabled.Peek() || detail.Open.Peek() {
					t.Error("module menu changed the original menu state")
				}
			}
		}},
		{resizableIDs[0], func(t *testing.T, s *State, tt *ui.Tester) func() {
			detail := &s.Layouts.Splits[0]
			detail.First.Set(220)
			tt.Frame()
			divider, ok := tt.AccessByRole(ui.RoleSplitter, "")
			if !ok || divider.Offscreen {
				t.Fatal("module splitter is missing")
			}
			r := divider.Bounds
			x, y := r.X+r.W/2, r.Y+r.H/2
			tt.Press(ui.Point{X: x, Y: y}, 0)
			tt.MoveTo(ui.Point{X: x + 32, Y: y})
			tt.Release(ui.Point{X: x + 32, Y: y})
			return func() {
				if detail.First.Peek() != 220 {
					t.Errorf("module splitter changed the original width to %v", detail.First.Peek())
				}
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.id, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			entry, ok := LookupCatalogID(test.id)
			if !ok {
				t.Fatal("missing component")
			}
			modKey := browserModuleKey(navigationGroup(entry), entry.NavigationModule)
			s.RestoreBrowserLocation("#components/" + test.id)
			tt := newGalleryTester(t, s.View, 1440, 1050, reducedMotionTesterOptions)
			s.browserNavigateModule(modKey)
			s.activeContentsState().jump(test.id)
			tt.Frame()
			check := test.exercise(t, s, tt)
			s.RestoreBrowserLocation("#components/" + test.id)
			tt.Frame()
			check()
		})
	}
}

func TestGalleryHeavyModuleMountBounds(t *testing.T) {
	for _, slug := range []string{"code-editor", "diff-viewer", "markdown-reader"} {
		t.Run(slug, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/module/" + slug)
			entries := browserModuleEntries(s.Browser.Module)
			constructed := func(e CatalogEntry) bool {
				switch slug {
				case "code-editor":
					return s.CodeEditors.Modules[codeEditorIndex(e.ID)] != nil
				case "diff-viewer":
					return s.DiffViewers.Modules[diffViewerIndex(e.ID)] != nil
				default:
					return s.MarkdownReaders.Modules[markdownReaderIndex(e.ID)] != nil
				}
			}
			tt := newGalleryTester(t, s.View, 1440, 780, reducedMotionTesterOptions)
			d := s.activeContentsState()
			first, last := entries[0], entries[len(entries)-1]
			if !constructed(first) || constructed(last) {
				t.Error("module eagerly constructed an offscreen native fixture")
			}
			for y := float32(0); y <= d.Scroll.MaxY(); y += 400 {
				d.Scroll.ScrollTo(0, y)
				tt.Frame()
				mounted := 0
				for _, e := range entries {
					if tt.HasText(e.Code) {
						mounted++
					}
				}
				if mounted < 1 || mounted > 5 {
					t.Errorf("scroll %.0f mounted %d forms, want 1–5", y, mounted)
					break
				}
			}
			d.jump(last.ID)
			tt.Frame()
			if !constructed(last) || !tt.HasText(last.Code) || tt.HasText(first.Code) {
				t.Error("contents jump did not materialize the target and unmount the untouched first form")
			}
		})
	}
}

func TestGalleryModuleRetainsInteractedNativeEditor(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/module/code-editor")
	tt := newGalleryTester(t, s.View, 1440, 850, reducedMotionTesterOptions)
	first := s.CodeEditors.Modules[0]
	focusGalleryEditor(t, tt, "greet.go")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("module draft")
	d := s.activeContentsState()
	d.Scroll.ScrollTo(0, d.Scroll.MaxY())
	tt.Frame()
	if tt.HasText("CodeEditor-01") {
		t.Error("edited owner kept its offscreen heading mounted")
	}
	d.Scroll.ScrollTo(0, 0)
	tt.Frame()
	focusGalleryEditor(t, tt, "greet.go")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if first.Views[0].Buffer.String() != codeBlockSamples["go"] {
		t.Fatal("native undo was lost across module windowing")
	}
}

func TestGalleryCatalogWrappedFilterGeometry(t *testing.T) {
	for _, width := range []int{320, 390} {
		t.Run(strconv.Itoa(width), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			// Repeated search terms preserve the projection while forcing a
			// filter bar taller than the catalog's overscan.
			query := strings.TrimSpace(strings.Repeat("Badge- ", 420))
			s.RestoreBrowserLocation("#components?q=" + url.QueryEscape(query))
			tt := newGalleryTester(t, s.View, float32(width), 540, reducedMotionTesterOptions)
			tt.Frame()
			label, ok := tt.Find(galleryText("zh-Hans", "searchQuery", map[string]any{"query": query}))
			if !ok || label.H < 250 {
				t.Fatalf("filter fixture did not wrap: %+v", label)
			}
			if got := s.Browser.LastFrameVisiblePreviews; got != 0 {
				t.Errorf("mounted %d cards before the tall filter entered the window", got)
			}
			s.Browser.CatalogScroll.ScrollTo(0, s.Browser.CatalogScroll.MaxY())
			tt.Frame()
			if got := s.Browser.LastFrameVisiblePreviews; got == 0 {
				t.Error("no cards mounted after scrolling past the filter")
			}
			s.Query = "Badge-01"
			s.routeChanged()
			s.Browser.CatalogScroll.ScrollTo(0, 0)
			tt.Frame()
			if !tt.HasText("Badge-01") {
				t.Error("short query did not restore its card to the initial viewport")
			}
		})
	}
}

func TestGalleryKeybindingResetResolvesOverlap(t *testing.T) {
	for _, replace := range []bool{false, true} {
		t.Run(fmt.Sprint(replace), func(t *testing.T) {
			d := newKeybindingsDemo()
			defer d.Panel.Close()
			d.ReplaceOnConflict.Set(replace)
			d.Panel.SetQuery("Command Palette: Toggle")
			palette := keybindingByID(t, d, "chat.palette")
			palette.Chord = shortcut.Chord{}
			donor := keybindingByID(t, d, "editor.find")
			donor.Chord = palette.Default
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				opts := d.panelOptions(c.Locale, 360)
				opts.OnResetAll = nil
				keybindings.Panel(&d.Panel, func() keybindings.Data { return d.panelData(c.Locale()) }, opts).Key("kb")
			}, 400, 800)
			tt.SetLocale("en")
			tt.Frame()
			clickKeybindingsControl(t, tt, ui.RoleButton, "Reset modified")
			if replace && (!palette.Chord.Equal(palette.Default) || !donor.Chord.IsZero()) {
				t.Error("restored default did not replace the overlap")
			}
			if !replace && (!palette.Chord.IsZero() || !donor.Chord.Equal(palette.Default)) {
				t.Error("reset created an overlap with replacement disabled")
			}
			d.resetAll()
			data := d.panelData("en")
			for _, item := range data.Items {
				if conflicts := keybindings.FindConflicts(data.Items, item.ID, item.Scope, item.Chord, keybindingsScopesOverlap); len(conflicts) > 0 {
					t.Errorf("defaults overlap: %s and %s", item.ID, conflicts[0].ID)
				}
			}
		})
	}
}

func TestGalleryCodexComparisonRetainsEffort(t *testing.T) {
	tt := newGalleryTester(t, func() { renderCodexStateMatrix("en", true) }, 780, 510, reducedMotionTesterOptions)
	slider, ok := tt.AccessByRole(ui.RoleSlider, "Standard · high")
	if !ok || slider.Offscreen {
		t.Fatal("comparison slider missing")
	}
	r := slider.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W*.85, Y: r.Y + r.H/2})
	tt.Frame()
	after, _ := tt.AccessByRole(ui.RoleSlider, slider.Name)
	if after.Now <= slider.Now {
		t.Fatalf("comparison did not retain the changed effort: %v -> %v", slider.Now, after.Now)
	}
}

func TestGallerySparklineClearsReceiptOnReplacement(t *testing.T) {
	var d sparklineDemo
	tt := newGalleryTester(t, func() { renderSparkline(2, &d, 760) }, 760, 430)
	point := d.samples[0].Points[0].ID
	d.record(d.Activated, "BarDaily", "k tok", false, 0)(point)
	tt.Frame()
	if receipt := *d.Activated.Peek(); receipt.PointID != point || receipt.MetricKey != "BarDaily" {
		t.Fatalf("receipt for %q changed on an unchanged snapshot: %+v", point, receipt)
	}
	d.DataState.Set(3)
	tt.Frame()
	if receipt := *d.Activated.Peek(); receipt.PointID != "" || receipt.MetricKey != "" {
		t.Fatalf("activation receipt survived an empty replacement: %+v", receipt)
	}
}

func TestGalleryCountsIndependentOverrides(t *testing.T) {
	d := settingsPrimitivesDemo{overrideTelemetry: ui.NewSignal(true), overrideFormat: ui.NewSignal(false)}
	if got := d.advancedModifiedCount(); got != 2 {
		t.Fatalf("modified count = %d, want 2", got)
	}
}

func TestGalleryComposerContextCategoriesSwitchLocale(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/" + composerToolbarID)
	tt := newGalleryTester(t, s.View, 1280, 950, reducedMotionTesterOptions)
	d := &s.Composers.ToolbarForm
	owner := d.Context
	before := owner.Snapshot()
	tt.SetLocale("en")
	tt.Frame()
	after := owner.Snapshot()
	if d.Context != owner || before.Ref != after.Ref || before.Used != after.Used {
		t.Fatal("language change reset context ownership or observations")
	}
	if got := after.Categories[0].Name; got == before.Categories[0].Name || got != composerToolbarCopy("en", "CatSystem") {
		t.Fatalf("category label stayed in the seed locale: %q", got)
	}
}

func copiedFields(t *testing.T, source, pkg, name string) []map[string]ast.Expr {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "snippet.go", "package example\nfunc example() {\n"+source+"\n}", 0)
	if err != nil {
		t.Fatal(err)
	}
	var matches []map[string]ast.Expr
	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		sel, ok := lit.Type.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != name {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || id.Name != pkg {
			return true
		}
		fields := make(map[string]ast.Expr)
		for _, element := range lit.Elts {
			if pair, ok := element.(*ast.KeyValueExpr); ok {
				fields[pair.Key.(*ast.Ident).Name] = pair.Value
			}
		}
		matches = append(matches, fields)
		return true
	})
	if len(matches) == 0 {
		t.Fatalf("missing %s.%s literal", pkg, name)
	}
	return matches
}

func copiedString(t *testing.T, fields map[string]ast.Expr, name string) string {
	t.Helper()
	expr := fields[name]
	if call, ok := expr.(*ast.CallExpr); ok && len(call.Args) == 1 {
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
			if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "prop" && sel.Sel.Name == "Str" {
				expr = call.Args[0]
			}
		}
	}
	value, ok := expr.(*ast.BasicLit)
	if !ok {
		t.Fatalf("field %s is missing a string literal", name)
	}
	s, err := strconv.Unquote(value.Value)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestGalleryCopiedSparklineMatchesFixture(t *testing.T) {
	for _, tc := range []struct {
		form, rangeIndex, step, state int
	}{
		{2, 0, 0, 1}, {2, 0, 0, 3}, {2, 0, 3, 0}, {0, 2, 3, 0}, {1, 0, 3, 0},
	} {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			var d sparklineDemo
			d.init()
			d.RangeIdx.Set(tc.rangeIndex)
			d.DataState.Set(tc.state)
			d.Step.Set(tc.step)
			d.IncludeZero.Set(true)
			var snapshot chart.SparklineSnapshot
			var change string
			switch tc.form {
			case 0:
				snapshot, change = sparklinePrimaryFixture(tc.rangeIndex, tc.step, tc.state, false)
			case 1:
				snapshot = sparklineSeriesPoints([]float64{54, 57, 55, 60, 62, 59, 64, 48, 52, 51}, "row0", 3,
					[]string{"14:15", "14:20", "14:25", "14:30", "14:35", "14:40", "14:45", "14:50", "14:55", "15:00"})
			case 2:
				snapshot, _, change, _ = sparklineBarFixtures(tc.step, tc.state, false)
			}
			source := d.source(tc.form, "en")
			points := copiedFields(t, source, "chart", "SparklineSnapshot")[0]["Points"].(*ast.CompositeLit)
			if len(points.Elts) != len(snapshot.Points) {
				t.Errorf("copied %d points, live %d", len(points.Elts), len(snapshot.Points))
			}
			for i, element := range points.Elts[:min(len(points.Elts), len(snapshot.Points))] {
				fields := make(map[string]ast.Expr)
				for _, pair := range element.(*ast.CompositeLit).Elts {
					kv := pair.(*ast.KeyValueExpr)
					fields[kv.Key.(*ast.Ident).Name] = kv.Value
				}
				point := snapshot.Points[i]
				value, err := strconv.ParseFloat(fields["Value"].(*ast.BasicLit).Value, 64)
				if err != nil || math.Abs(value-point.Value) > 1e-9 || copiedString(t, fields, "ID") != point.ID || copiedString(t, fields, "Label") != point.Label {
					t.Errorf("copied point %d differs from live %+v", i, point)
				}
			}
			options := copiedFields(t, source, "chart", "SparklineOptions")[0]
			if tc.form == 1 {
				if zero, ok := options["IncludeZero"].(*ast.Ident); !ok || zero.Name != "true" {
					t.Error("inline options dropped IncludeZero")
				}
			} else if got := copiedString(t, options, "Change"); got != change {
				t.Errorf("copied change %q, live %q", got, change)
			}
		})
	}
}

func TestGalleryCopiedImageOriginAndCaption(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		for _, selection := range []string{"tall", "wide", "compact"} {
			t.Run(locale+"/"+selection, func(t *testing.T) {
				var d imageViewerDemo
				d.ensureSeeded()
				d.Specimen.Set(selection)
				d.ShowCaption.Set(true)
				item, _, _ := d.specimenItem(1, locale, "window")
				src := imageViewerSource(1, locale, imageViewerCodeKey{Specimen: selection, ShowCaption: true})
				if origin := copiedFields(t, src, "imageviewer", "Origin")[0]; copiedString(t, origin, "Source") != item.Origin.Source {
					t.Error("copied origin disagrees with live viewer")
				}
				if fields := copiedFields(t, src, "imageviewer", "Item")[0]; copiedString(t, fields, "Caption") != item.Caption {
					t.Error("copied caption disagrees with live viewer")
				}
			})
		}
	}
}

func TestGalleryCopiedStateConditions(t *testing.T) {
	t.Run("context compaction", func(t *testing.T) {
		var demo contextWindowDemo
		demo.init()
		src := contextWindowSource(&demo, "en")
		expr := copiedFields(t, src, "meter", "ContextWindowOptions")[0]["CompactDisabledFunc"]
		if expr == nil {
			t.Fatal("copied context window is missing its compaction guard")
		}
		var disabled []string
		ast.Inspect(expr, func(node ast.Node) bool {
			if selector, ok := node.(*ast.SelectorExpr); ok {
				if receiver, ok := selector.X.(*ast.Ident); ok && receiver.Name == "model" {
					disabled = append(disabled, selector.Sel.Name)
				}
			}
			return true
		})
		slices.Sort(disabled)
		if !slices.Equal(disabled, []string{"Mismatch", "NoOlderMessages", "Unknown"}) {
			t.Errorf("copied compact guard checks %v", disabled)
		}
	})
	t.Run("quick note", func(t *testing.T) {
		panels := newFloatingPanelFamily()
		d := &panels.Forms[1]
		d.Backdrop.Set("blur")
		src := floatingPanelCode(1, "en", d)
		f := copiedFields(t, src, "floatingpanel", "TextPanelOptions")[0]
		action := f["Actions"].(*ast.FuncLit)
		var checksSuffix, addsNewline bool
		ast.Inspect(action, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.SelectorExpr:
				checksSuffix = checksSuffix || n.Sel.Name == "HasSuffix"
			case *ast.AssignStmt:
				if n.Tok == token.ADD_ASSIGN && len(n.Rhs) == 1 {
					lit, ok := n.Rhs[0].(*ast.BasicLit)
					addsNewline = addsNewline || (ok && lit.Value == `"\n"`)
				}
			}
			return true
		})
		if !checksSuffix || !addsNewline {
			t.Error("copied checklist action did not normalize the newline before insertion")
		}
	})
	t.Run("heatmap known zero", func(t *testing.T) {
		d := newHeatmapDemo()
		d.Status.Set(1)
		loaded := d.source(5, "en")
		d.zeroSnapshot.Set(true)
		d.adopt(5, "en")
		src := d.source(5, "en")
		if src == loaded {
			t.Fatal("copied loading state ignored the adopted zero snapshot")
		}
		record := copiedFields(t, src, "heatmap", "HeatmapDay")[0]
		if record["Value"].(*ast.BasicLit).Value != "0" || d.Chart.Summary().Total != 0 {
			t.Error("copied empty fixture did not supply known zeros")
		}
	})
	t.Run("terrain known zero", func(t *testing.T) {
		d := newTerrainDemo()
		d.Status.Set(3)
		d.adopt(3, "en")
		src := d.source(3, "en")
		record := copiedFields(t, src, "terrain", "TerrainHour")[0]
		if record["Value"].(*ast.BasicLit).Value != "0" || d.Chart.Summary().Total != 0 || !strings.Contains(src, "%11 == 0") {
			t.Error("copied zero fixture did not preserve known and omitted hours")
		}
	})
}

func TestGalleryExecutionSpeedCallbacksFollowModelCapabilities(t *testing.T) {
	var d composerExecutionSettings
	d.reset()
	change := ""
	opts := d.options("en", func(field, _, _ string) { change = field })
	opts.OnSpeedChange("ultrafast")
	opts.OnFastChange(true) // The native tier pill dispatches both callbacks.
	if d.Speed != "ultrafast" || !d.Fast || change != "speed" {
		t.Errorf("ultrafast selection became speed=%q fast=%t receipt=%q", d.Speed, d.Fast, change)
	}
	opts.OnModelChange("claude-sonnet-5-5")
	opts = d.options("en", nil)
	opts.OnFastChange(true)
	opts.OnSpeedChange("ultrafast")
	if d.Speed != "" || d.Fast {
		t.Errorf("unsupported model kept a GPT speed: speed=%q fast=%t", d.Speed, d.Fast)
	}
	opts.OnModelChange("claude-opus-5-5")
	opts.OnFastChange(true)
	if d.Speed != "" || !d.Fast {
		t.Errorf("binary Fast should have no GPT tier: speed=%q fast=%t", d.Speed, d.Fast)
	}
}
