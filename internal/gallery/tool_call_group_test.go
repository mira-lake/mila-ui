package gallery

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestParallelCommandRowsKeepTheirRunningAppearance(t *testing.T) {
	d := executionGroupDemo{source: "parallel"}
	tt := newGalleryTester(t, func() { d.render(nil, true) }, 620, 540)
	tt.SetLocale("en")
	tt.Advance(3 * time.Second)
	first := tt.Image()
	before := bytes.Clone(first.Pix)
	tt.Advance(900 * time.Millisecond)
	after := tt.Image()
	changed := func(left, top, right, bottom int) bool {
		for y := top; y < bottom; y++ {
			begin, end := after.PixOffset(left, y), after.PixOffset(right, y)
			if !bytes.Equal(before[begin:end], after.Pix[begin:end]) {
				return true
			}
		}
		return false
	}
	for _, entry := range parallelCommands {
		entry = entry.runningCommand()
		o := entry.header("en")
		summary := prop.ReadText(o.Summary)
		row, ok := tt.Find(strings.Join([]string{prop.ReadText(o.Name), summary, prop.ReadText(o.Status)}, " "))
		if !ok {
			t.Fatalf("missing running command %q", summary)
		}
		// Sample the upper edge away from text, the spinner and the corners.
		right, top := int(row.X+row.W), int(row.Y)
		if !changed(int(row.X)+12, top-1, right-12, top+2) {
			t.Fatalf("running command %q lost its animated outline", summary)
		}
		middle := int(row.Y + row.H/2)
		if !changed(right-48, middle-7, right-22, middle+7) {
			t.Fatalf("running command %q lost its spinner", summary)
		}
	}
}

func TestExecutionGroupTracksEachParallelReceipt(t *testing.T) {
	var d executionGroupDemo
	var now func() time.Time
	tt := newGalleryTester(t, func() { now = ui.Current().Now; d.render(nil, true) }, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	mustClick(t, tt, "Parallel commands · 8×")
	for _, sample := range []struct {
		ms, shown, active int
	}{{0, 1, 1}, {2200, 3, 3}, {8500, 3, 2}, {10000, 3, 1}, {13000, 3, 0}} {
		tt.Advance(d.start.Add(time.Duration(sample.ms)*time.Millisecond).Sub(now()) - 16*time.Millisecond)
		want := fmt.Sprintf("Execution Calls · %d Done", sample.shown)
		if sample.active > 0 {
			want = fmt.Sprintf("Execution %d running · Calls · %d Running", sample.active, sample.shown)
		}
		if group, ok := tt.AccessByRole(ui.RoleDisclosure, want); !ok || !group.Expanded {
			t.Fatalf("at %dms expected open %q", sample.ms, want)
		}
		for i, entry := range parallelCommands[:sample.shown] {
			if i >= sample.shown-sample.active {
				entry = entry.runningCommand()
			}
			o := entry.header("en")
			status := prop.ReadText(o.Status)
			label := strings.TrimSpace(strings.Join([]string{prop.ReadText(o.Name), prop.ReadText(o.Summary), status, prop.ReadText(o.Elapsed)}, " "))
			if _, ok := tt.AccessByRole(ui.RoleDisclosure, label); !ok {
				t.Fatalf("at %dms missing command %d with status %s", sample.ms, i, status)
			}
		}
	}
	mustClick(t, tt, "Replay this stage")
	if d.source != "parallel" || len(d.rows) != 1 {
		t.Fatal("replay did not restart the parallel recording")
	}
}

func TestExecutionGroupShowsChronologicalChildrenAndPreservesReading(t *testing.T) {
	if len(groupRecording) != 7 || groupRecording[5].Item.Type != "Reasoning" {
		t.Fatal("the stage needs four consecutive calls, their public summary and both messages")
	}
	for _, keep := range []bool{false, true} {
		var d executionGroupDemo
		tt := newGalleryTester(t, func() { d.render(nil, true) }, 420, 1300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Execution Calls · 1 Recorded"); !ok {
			t.Fatal("waiting for the next recorded arrival must leave the group idle")
		}
		for i, line := range []int{1483, 1486, 1490, 1513} {
			if i > 0 {
				tt.Advance(1600 * time.Millisecond)
			}
			if len(d.rows) != i+1 || groupRecording[i+1].Line != line {
				t.Fatal("wrong receipt order", line, len(d.rows))
			}
			if keep && i == 1 {
				live := groupRecording[2].runningCommand()
				o := live.header("en")
				mustClick(t, tt, prop.ReadText(o.Name)+" "+prop.ReadText(o.Summary)+" "+prop.ReadText(o.Status))
				if tt.HasText("exit 1") || !tt.HasText("Waiting for output") {
					t.Fatal("running test leaked its final receipt")
				}
			}
		}
		tt.Advance(1600 * time.Millisecond)
		if !tt.HasText("Waiting for gallery tests") || len(d.rows) != 5 {
			t.Fatal("public summary became a prose boundary")
		}
		tt.Advance(1600 * time.Millisecond)
		const head = "Execution Calls · 4 · 1 failed Failed"
		mark, ok := tt.AccessByRole(ui.RoleDisclosure, head)
		if !ok || mark.Expanded != keep {
			t.Fatalf("following prose: group found=%v expanded=%v want %v", ok, mark.Expanded, keep)
		}
		if !keep {
			tt.ClickAt(ui.Point{X: mark.Bounds.X + 18, Y: mark.Bounds.Y + mark.Bounds.H/2})
		}
		if !tt.HasText("Waiting for gallery tests") {
			t.Fatal("lost captured children")
		}
		mustClick(t, tt, "Replay this stage")
		if len(d.rows) != 1 || tt.HasText("Waiting for gallery tests") {
			t.Fatal("replay did not reset")
		}
	}
}

func TestToolCallDirectoryRoutesAndExecutionEffects(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	for i, slug := range []string{"tool-call-states", "tool-call", "tool-call-groups", "tool-call-story", "tool-call-question-story", "tool-call-effects", "tool-call-icon-colors"} {
		e, ok := LookupCatalogID(slug)
		if !ok || e.Code != "ToolCall-0"+string(rune('1'+i)) {
			t.Fatal("wrong catalog position", slug, e.Code)
		}
		byPage, ok := LookupCatalogPage(e.Index)
		if !ok || byPage.ID != slug {
			t.Fatal("numeric alias lost", slug)
		}
		s.RestoreBrowserLocation("#components/" + slug)
		if s.BrowserLocation() != "#components/"+e.Code {
			t.Fatal("slug no longer resolves", slug, s.BrowserLocation())
		}
	}
	var d executionEffectsDemo
	tt := newGalleryTester(t, func() { d.render(nil, true) }, 400, 300)
	tt.SetLocale("en")
	groupLabel := galleryText("en", "callGroupName")
	mustClick(t, tt, groupLabel)
	tt.Advance(350 * time.Millisecond)
	if !tt.HasText("Play Compact context effect") || !tt.HasText("Play /recap effect") ||
		tt.HasText("Play Dispatch task effect") {
		t.Fatal("closing the execution group should leave only the context samples")
	}
	mustClick(t, tt, "Play /recap effect")
	if d.active != "callHeadRecapName" || d.until.IsZero() {
		t.Fatal("missing selected recap beam")
	}
	tt.Advance(7 * time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("effects index continued animating after playback")
	}
	mustClick(t, tt, groupLabel)
	tt.Advance(350 * time.Millisecond)
	for range 2 {
		mustClick(t, tt, "Play Dispatch task effect")
		if d.active != "callHeadTaskName" || d.until.IsZero() {
			t.Fatal("missing dispatch replay")
		}
		tt.Advance(7 * time.Second)
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatal("dispatch continued animating after delivery")
		}
	}
}

func TestExecutionGroupFiltersNavigationReview(t *testing.T) {
	var d executionGroupDemo
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { d.render(nil, true) })
	}, 385, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	mustClick(t, tt, "Navigation review")
	const head = "Execution Calls · 13 Done"
	mark, ok := tt.AccessByRole(ui.RoleDisclosure, head)
	if !ok || mark.Expanded {
		t.Fatal("expected the completed navigation review")
	}
	toggle, ok := tt.AccessByRole(ui.RoleToggleButton, "Thinking 11")
	if !ok {
		bar, _ := tt.AccessNamed("Filter by activity type")
		t.Fatalf("first category missing, bar=%+v head=%+v texts=%q", bar.Bounds, mark.Bounds, tt.Texts())
	}
	tt.ClickAt(ui.Point{X: toggle.Bounds.X + toggle.Bounds.W/2, Y: toggle.Bounds.Y + toggle.Bounds.H/2})
	if d.group.Filter() != "thought" || len(d.rows) != 11 {
		t.Fatalf("clicking the tag should show eleven public summaries, filter=%q rows=%d", d.group.Filter(), len(d.rows))
	}
	mustClick(t, tt, "More activity types")
	mustClick(t, tt, "MCP 1")
	chosen, ok := tt.AccessByRole(ui.RoleToggleButton, "MCP 1")
	if !ok || !chosen.Checked || d.group.Filter() != "mcp" {
		t.Fatalf("selection from overflow should return inline: %+v, filter=%q", chosen, d.group.Filter())
	}
	if !tt.HasText("catalog.search_components") || tt.HasText("Checking row-mask rendering") {
		t.Fatal("MCP filter leaked or lost rows")
	}
	mustClick(t, tt, "MCP 1")
	if d.group.Filter() != "" || len(d.rows) != len(navigationReview) || !tt.HasText("Checking row-mask rendering") {
		t.Fatal("second activation should restore chronological history")
	}
	mark, _ = tt.AccessByRole(ui.RoleDisclosure, head)
	tt.ClickAt(ui.Point{X: mark.Bounds.X + mark.Bounds.W - 10, Y: mark.Bounds.Y + mark.Bounds.H/2})
	if mark, _ = tt.AccessByRole(ui.RoleDisclosure, head); mark.Expanded {
		t.Fatalf("arrow did not fold group: %+v", mark)
	}
	tt.ClickAt(ui.Point{X: mark.Bounds.X + 18, Y: mark.Bounds.Y + mark.Bounds.H/2})
	if mark, _ = tt.AccessByRole(ui.RoleDisclosure, head); !mark.Expanded {
		t.Fatal("title did not reopen group")
	}
}

func TestExecutionGroupRequestsInsideThinking(t *testing.T) {
	for _, decision := range []string{"Allow once", "Deny"} {
		d := executionGroupDemo{source: "approval"}
		tt := newGalleryTester(t, func() {
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { d.render(nil, true) })
		}, 780, 1050, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		mustClick(t, tt, "Thinking 1")
		mustClick(t, tt, "Request approval")
		if d.group.Filter() != "thought" || !tt.HasText("Allow once") || !tt.HasText("Waiting for gallery tests") {
			t.Fatalf("arrival displaced the reader: %v", tt.Texts())
		}
		mustClick(t, tt, "Approvals 1")
		mustClick(t, tt, "Thinking 1")
		if tt.HasText("Allow once") {
			t.Fatal("pending request remained in Thinking after a deliberate switch")
		}
		mustClick(t, tt, "Thinking 1")
		if !tt.HasText("Allow once") {
			t.Fatal("pending request lost on return to the timeline")
		}
		mustClick(t, tt, decision)
		want := "approved"
		if decision == "Deny" {
			want = "denied"
		}
		if d.approval.outcome != want || tt.HasText("Allow once") {
			t.Fatal("decision was not settled")
		}
		m := inventoryMaterials["callHeadPermission"]
		o := m.Execution.header("en")
		label := strings.TrimSpace(strings.Join([]string{prop.ReadText(o.Name), m.headerSummary("en"), prop.ReadText(o.Status), prop.ReadText(o.Elapsed)}, " "))
		_, visible := tt.AccessByRole(ui.RoleDisclosure, label)
		if visible != (want == "approved") {
			t.Fatalf("separate execution after %s: %v", decision, tt.Texts())
		}
	}
}

func TestApprovalSettlesBesideThinkingWithoutRevealingItsCommand(t *testing.T) {
	d := executionGroupDemo{source: "approval"}
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { d.render(nil, true) })
	}, 780, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	mustClick(t, tt, "Thinking 1")
	mustClick(t, tt, "Request approval")
	mustClick(t, tt, "Allow once")
	m := inventoryMaterials["callHeadPermission"]
	request := galleryText("en", "callHeadPermissionName") + " " + m.headerSummary("en") + " " + galleryText("en", "callApprovalAllowedOnce")
	o := m.Execution.header("en")
	command := strings.TrimSpace(strings.Join([]string{prop.ReadText(o.Name), m.headerSummary("en"), prop.ReadText(o.Status), prop.ReadText(o.Elapsed)}, " "))
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, request); !ok || d.group.Filter() != "thought" {
		t.Fatal("the settled request displaced Thinking or vanished")
	}
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, command); ok {
		t.Fatal("approval revealed an unrelated command")
	}
	mustClick(t, tt, "Command 2")
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, command); !ok {
		t.Fatal("the new command did not land in its own category")
	}
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, request); ok {
		t.Fatal("settled approval followed the reader")
	}
}

func TestMenuFileHistoryKeepsRepeatedEditsAndTheirOriginalPatches(t *testing.T) {
	const path = "ui/menu/item.go"
	if menuFiles.readCalls != 30 || menuFiles.editCalls != 28 || len(menuFiles.paths) != 25 {
		t.Fatal("changed source scope")
	}
	var lines []int
	for _, n := range menuFiles.byPath[path] {
		e := menuFiles.events[n]
		if ch, ok := e.Changes[path]; ok {
			if ch.Body == "" || e.ID == "" || e.Turn == "" {
				t.Fatal("missing receipt")
			}
			lines = append(lines, e.Line)
		}
	}
	if !slices.Equal(lines, []int{252, 358, 515, 544, 990, 1374, 1384, 2057}) {
		t.Fatalf("unexpected history %v", lines)
	}
	var d fileHistoryReader
	tt := newGalleryTester(t, func() { d.render(nil) }, 720, 920, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	mustClick(t, tt, "Edit 8")
	if d.path.Peek() != path || d.group.Filter() != "edit" {
		t.Fatalf("wrong file or filter: %s %s", d.path.Peek(), d.group.Filter())
	}
	e := menuFiles.events[menuFiles.byPath[path][0]]
	for _, n := range menuFiles.byPath[path] {
		if menuFiles.events[n].Line == 990 {
			e = menuFiles.events[n]
			break
		}
	}
	summary := galleryText("en", "callFilePosition", map[string]any{"turn": e.TurnNumber, "line": strconv.Itoa(e.Line)})
	summary += " · " + e.Changes[path].preview()
	mustClick(t, tt, galleryText("en", "callHeadEditName")+" "+summary+" "+galleryText("en", "callDone"))
	state := d.rows[path+"/"+e.ID]
	if !state.open.Peek() || state.blocks["patch"] == nil {
		t.Fatal("missing patch reader")
	}
	selectFile := func(path string) {
		field, ok := tt.AccessByRole(ui.RoleComboBox, "Choose a file")
		if !ok {
			t.Fatal("file picker missing")
		}
		tt.ClickAt(ui.Point{X: field.Bounds.X + 12, Y: field.Bounds.Y + field.Bounds.H/2})
		tt.Type(path)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if d.path.Peek() != path {
			t.Fatalf("picker selected %q instead of %q", d.path.Peek(), path)
		}
	}
	selectFile("ui/menu/action.go")
	if tt.HasText(summary) || !tt.HasText("ui/menu/action.go") {
		t.Fatal("another file inherited the previous patch")
	}
	selectFile(path)
	if !state.open.Peek() || !tt.HasText(summary) {
		t.Fatal("return to file lost the open occurrence")
	}
}

func TestStoppedCommandReceiptsRetainStatusAndExit(t *testing.T) {
	if len(stoppedCommands) != 2 {
		t.Fatal("missing recorded terminal outcomes")
	}
	for _, e := range stoppedCommands {
		for _, locale := range []string{"zh-Hans", "en"} {
			key, _ := stoppedToolOutcome(e.Item.Status)
			want := galleryText(locale, key)
			o := e.header(locale)
			if prop.ReadText(o.Status) != want || prop.ReadBool(o.Failed) || prop.ReadBool(o.Busy) || prop.ReadBool(o.Succeeded) || o.StatusIcon == nil || prop.ReadText(o.Elapsed) == "" {
				t.Fatalf("bad captured receipt %s %+v", e.Item.Status, o)
			}
			code := 130
			e.Item.Exit = &code
			o = e.header(locale)
			if prop.ReadBool(o.Failed) || !strings.Contains(prop.ReadText(o.Status), want) || !strings.Contains(prop.ReadText(o.Status), "130") {
				t.Fatal("exit code overwrote the recorded terminal status")
			}
			e.Item.Exit = nil
		}
	}
	uk, _ := stoppedToolOutcome("cancelled")
	us, _ := stoppedToolOutcome("canceled")
	interrupted, _ := stoppedToolOutcome("interrupted")
	if uk != us || interrupted == uk {
		t.Fatal("terminal state mapping")
	}
}

func TestToolCallFormsKeepNativeHandlesAcrossModuleNavigation(t *testing.T) {
	for _, code := range []string{"ToolCall-01", "ToolCall-02", "ToolCall-03", "ToolCall-04", "ToolCall-05", "ToolCall-06", "ToolCall-07"} {
		t.Run(code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			e, _ := LookupCatalogCode(code)
			mod := browserModuleSlug(browserModuleKey(e.NavigationGroup, e.NavigationModule))
			s.RestoreBrowserLocation("#components/" + code)
			tt := newGalleryTester(t, s.View, 1440, 1000)
			s.RestoreBrowserLocation("#components/module/" + mod)
			tt.Frame()
			s.RestoreBrowserLocation("#components/" + code)
			tt.Frame()
		})
	}
}

func TestExecutionGroupApproval390pxPriorityAndCommandWrapping(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			d := executionGroupDemo{source: "approval"}
			tt := newGalleryTester(t, func() {
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() { d.render(nil, true) })
			}, 390, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)
			text := func(k string) string { return galleryText(locale, k) }

			mustClick(t, tt, text("callGroupRequest"))
			tt.Frame()

			if !tt.HasText(text("callApprovalDescription")) {
				t.Fatal("missing localized replay explanation on the incoming request")
			}
			// Approvals category must stay visible outside the overflow menu at 390px.
			approvalsLabel := text("callGroupFilter_approval") + " 1"
			if _, ok := tt.AccessByRole(ui.RoleToggleButton, approvalsLabel); !ok {
				t.Fatalf("Approvals category %q collapsed into overflow at 390px: texts=%v", approvalsLabel, tt.Texts())
			}
			// Pending approval status badge must appear unclipped inside the 390px viewport.
			waitStatus := text("callWaiting")
			waitRect, ok := tt.Find(waitStatus)
			if !ok || waitRect.X+waitRect.W > 390-16 {
				t.Fatalf("pending approval status %q missing or clipped at 390px: ok=%v rect=%+v texts=%v", waitStatus, ok, waitRect, tt.Texts())
			}
			// Approval command block must wrap by default so long arguments are never clipped off-screen.
			proposalBlock := d.approval.request.blocks["proposal"]
			if proposalBlock == nil || !proposalBlock.Wrap() {
				t.Fatalf("approval command block did not enable soft wrapping by default: %+v", proposalBlock)
			}

			// Allow once -> settled approval status badge stays unclipped too.
			mustClick(t, tt, text("callApprovalOnce"))
			tt.Frame()
			allowedStatus := text("callApprovalAllowedOnce")
			allowedRect, ok := tt.Find(allowedStatus)
			if !ok || allowedRect.X+allowedRect.W > 390-16 {
				t.Fatalf("settled approval status %q missing or clipped at 390px: ok=%v rect=%+v texts=%v", allowedStatus, ok, allowedRect, tt.Texts())
			}
		})
	}

	// Long chained destructive commands wrap cleanly inside approval cards at both narrow and desktop widths.
	for _, width := range []int{390, 780} {
		t.Run(fmt.Sprintf("wrap-long-command-%d", width), func(t *testing.T) {
			longCmd := "rm -f -- /tmp/mila-ui-preview/temporary-build-artifacts/chart-preview-snapshot-2026.tmp && ls -la /tmp/mila-ui-preview/temporary-build-artifacts"
			m := inventoryMaterials["callHeadPermission"]
			m.approval.Prompt = longCmd
			m.approval.Reason = "Review the temporary build artifacts."
			replay := commandApprovalReplay{outcome: "pending", request: sessionRowState{open: ui.NewSignal(true)}}
			tt := newGalleryTester(t, func() {
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
					replay.renderRequest(84, m, &replay.request, false, nil)
				})
			}, float32(width), 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()

			block := replay.request.blocks["proposal"]
			if !tt.HasText(m.approval.Reason) || tt.HasText(galleryText("en", "callApprovalDescription")) {
				t.Fatal("recorded explanation replaced a custom reason")
			}
			if block == nil || !block.Wrap() || block.Source() != longCmd {
				t.Fatalf("long approval command lost wrapping or source at width %d: %+v", width, block)
			}
			editorNode, ok := tt.AccessByRole(ui.RoleTextField, galleryText("en", "callApprovalCommandBlock"))
			if !ok {
				t.Fatalf("missing approval command editor at width %d", width)
			}
			// At 390px a single long line must wrap across multiple visual rows (height > single-line ~32 DIP).
			if width == 390 && editorNode.Bounds.H <= 36 {
				t.Fatalf("long approval command did not wrap vertically at 390px: bounds=%+v", editorNode.Bounds)
			}
		})
	}
}

func TestExecutionGroupStyleComparisonOpensCollapsedGroupAndSyncsPrefs(t *testing.T) {
	for _, tc := range []struct {
		name   string
		locale string
		mode   theme.AppearanceMode
	}{
		{"en-light", "en", theme.AppearanceLight},
		{"zh-dark", "zh-Hans", theme.AppearanceDark},
		{"en-black", "en", theme.AppearanceBlack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := executionGroupDemo{source: "navigation"}
			var prefs toolCallIconSettings
			prefs.ensureInit()
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			tt := newGalleryTester(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() {
					d.render(&prefs, true)
				})
			}, 780, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()

			text := func(key string) string { return galleryText(tc.locale, key) }
			head := text("callGroupName") + " " + galleryText(tc.locale, "callGroupCount", map[string]any{"count": 13}) + " " + text("callDone")
			mark, ok := tt.AccessByRole(ui.RoleDisclosure, head)
			if !ok || mark.Expanded {
				t.Fatalf("navigation group should start folded before style switching: ok=%v expanded=%v", ok, mark.Expanded)
			}
			if prefs.selectedCardStyle() != toolcall.Outlined || prefs.selectedGroupStyle() != toolcall.GroupContained {
				t.Fatalf("unexpected default style prefs: card=%v group=%v", prefs.selectedCardStyle(), prefs.selectedGroupStyle())
			}

			quiet, ok := tt.AccessByRole(ui.RoleRadio, text("callStyleQuiet"))
			if !ok {
				t.Fatal("missing Quiet style radio in execution group stage")
			}

			tt.ClickAt(quiet.Bounds.Center())
			if prefs.selectedCardStyle() != toolcall.Quiet {
				t.Fatalf("Quiet radio did not sync card style preference: got %v", prefs.selectedCardStyle())
			}
			if mark, ok = tt.AccessByRole(ui.RoleDisclosure, head); !ok || !mark.Expanded {
				t.Fatalf("switching card style did not expand collapsed execution group: ok=%v expanded=%v", ok, mark.Expanded)
			}
			if !tt.HasText("catalog.search_components") {
				t.Fatal("expanded long execution group missing its child rows")
			}
			preview := func() []byte { return galleryRegionPixels(tt, 12, int(mark.Bounds.Y), 768, int(mark.Bounds.Y)+340) }
			afterQuietPix := preview()
			mustClick(t, tt, text("callStyleOutlined"))
			beforePix := preview()
			mustClick(t, tt, text("callStyleQuiet"))
			if bytes.Equal(beforePix, afterQuietPix) {
				t.Fatal("switching to Quiet style produced no visual change")
			}

			separated, ok := tt.AccessByRole(ui.RoleRadio, text("callStyleSeparated"))
			if !ok {
				t.Fatal("missing Separated group style radio in execution group stage")
			}
			tt.ClickAt(separated.Bounds.Center())
			if prefs.selectedGroupStyle() != toolcall.GroupSeparated {
				t.Fatalf("Separated radio did not sync group style preference: got %v", prefs.selectedGroupStyle())
			}
			if mark, ok = tt.AccessByRole(ui.RoleDisclosure, head); !ok || !mark.Expanded || !tt.HasText("catalog.search_components") {
				t.Fatalf("switching group style lost open state or child rows: ok=%v expanded=%v", ok, mark.Expanded)
			}
			if bytes.Equal(afterQuietPix, preview()) {
				t.Fatal("switching to Separated style produced no visual change")
			}

			// Reader can still manually fold the group after comparing styles.
			tt.ClickAt(ui.Point{X: mark.Bounds.X + 18, Y: mark.Bounds.Y + mark.Bounds.H/2})
			if mark, _ = tt.AccessByRole(ui.RoleDisclosure, head); mark.Expanded {
				t.Fatal("manual header click did not fold group after style comparison")
			}
		})
	}
}

func TestExecutionGroupStyleChangeAnimatesOpening(t *testing.T) {
	d := executionGroupDemo{source: "navigation"}
	var prefs toolCallIconSettings
	prefs.ensureInit()
	var after ui.Element
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() { d.render(&prefs, true); after = ui.Text("After group") })
	}, 780, 1300)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	start := after.Bounds().Y
	mustClick(t, tt, galleryText("en", "callStyleSeparated"))
	tt.Frame()
	tt.Advance(65 * time.Millisecond)
	mid := after.Bounds().Y
	tt.Advance(time.Second)
	if end := after.Bounds().Y; mid <= start+1 || mid >= end-1 {
		t.Fatalf("group opening = %.1f -> %.1f -> %.1f", start, mid, end)
	}
}

func (s *toolCallIconSettings) selectedCardStyle() toolcall.Style {
	return readers.UntrackValue(s.readCardStyle)
}

func (s *toolCallIconSettings) selectedGroupStyle() toolcall.GroupStyle {
	return readers.UntrackValue(s.readGroupStyle)
}
