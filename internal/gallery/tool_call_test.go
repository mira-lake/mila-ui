package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolCallKeepsReaderOpenAndWaitsForApproval(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ToolCall-02")
	tt := newGalleryTester(t, s.View, 1100, 5200)
	mustClick(t, tt, galleryText("zh-Hans", "callCardIndex"))
	mustClick(t, tt, galleryText("zh-Hans", "callInventoryExercises"))
	head, found := tt.Find("执行命令 go test ./tests/export 已完成 2.4s")
	body, bodyFound := tt.Find(galleryText("zh-Hans", "callCheckIntro"))
	if !found || !bodyFound || body.H <= 0 || head.H+2 > 1.5*body.H {
		t.Fatalf("folded header plus border exceeds 1.5 body lines: head=%v body=%v", head, body)
	}
	t.Logf("folded card including border %.1f DIP, one line of assistant text %.1f DIP", head.H+2, body.H)
	shot(t, tt, "single-call")
	read := "读取文件 tests/export/order_test.go 已完成 0.1s"
	mustClick(t, tt, read)
	if !s.toolCall.history[1].open.Peek() || s.toolCall.history[0].open.Peek() || s.toolCall.initial.expanded.Peek() {
		t.Fatal("history row did not expand independently")
	}
	mustClick(t, tt, read)
	mustClick(t, tt, "复现失败")
	tt.Advance(800 * time.Millisecond)
	sameClockEdge := func(value string) {
		t.Helper()
		ref, ok := tt.Find("0.3s")
		r, found := tt.Find(value)
		if !ok || !found || ref.X+ref.W != r.X+r.W {
			t.Fatalf("duration %q moved across states: %v, reference %v", value, r, ref)
		}
	}
	sameClockEdge("0.8s")
	if r, visible := tt.Find("运行中"); visible && r.W > 16 {
		t.Fatal("generic running status is repeated beside the spinner")
	}
	shot(t, tt, "tool-call-running")
	mustClick(t, tt, "执行命令 go test ./tests/export 运行中 0.8s")
	tt.Advance(2 * time.Second)
	if !s.toolCall.events[0].expanded.Peek() || !tt.HasText("exit 1") {
		t.Fatal("running disclosure lost its expanded failure result")
	}
	sameClockEdge("2.4s")
	shot(t, tt, "single-call-failure")
	mustClick(t, tt, "请求写入")
	tt.Advance(4 * time.Second)
	if !tt.HasText("待许可") || !tt.HasText("拟追加") || tt.HasText("追加记录 notes/review.md") {
		t.Fatal("write ran without approval")
	}
	shot(t, tt, "permission-pending")
	mustClick(t, tt, "拒绝")
	if !tt.HasText("已拒绝") || tt.HasText("追加记录 notes/review.md") {
		t.Fatal("denied write was not preserved")
	}
	mustClick(t, tt, "请求写入")
	mustClick(t, tt, "允许一次")
	mustClick(t, tt, "写入授权 1 次调用 运行中")
	tt.Advance(3 * time.Second)
	groupLabel := "写入授权 1 次调用 已完成"
	if group, ok := tt.AccessByRole(ui.RoleDisclosure, groupLabel); !ok || group.Expanded || !tt.HasText("检查结论已追加到审阅记录。") {
		t.Fatal("the write should report completion while its approval group stays folded")
	}
	mustClick(t, tt, groupLabel)
	tt.Advance(350 * time.Millisecond)
	if !tt.HasText("写入授权 notes/review.md 已允许 · 仅本次") || !tt.HasText("写入授权 notes/review.md 已拒绝") || !tt.HasText("追加记录 notes/review.md 已完成") || !tt.HasText("检查结论已追加到审阅记录。") {
		t.Fatal("approved invocation did not complete")
	}
	mustClick(t, tt, "写入授权 notes/review.md 已允许 · 仅本次")
	if !tt.HasText("拟追加") || tt.HasText("允许一次") {
		t.Fatal("recorded approval lost the proposal or still accepts input")
	}
	shot(t, tt, "permission-recorded")
	mustClick(t, tt, "运行检查")
	tt.Advance(7 * time.Second)
	sameClockEdge("7.0s")
	tt.Advance(5 * time.Second)
	sameClockEdge("12.0s")
	if tt.HasText("运行中") {
		t.Fatal("activity continued after the replay finished")
	}
}

func TestToolCallReadingColumns(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, locale := range []string{"en", "zh-Hans"} {
		for _, viewport := range []struct {
			width int
			dark  bool
		}{{780, true}, {360, false}} {
			t.Run(fmt.Sprintf("%s/%d", locale, viewport.width), func(t *testing.T) {
				var d toolCallDemo
				tt := newGalleryTester(t, func() {
					c := ui.Current()
					palette := theme.Theme(viewport.dark)
					palette.Font = galleryfont.Family
					c.SetTheme(palette)
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(palette.Background)).Children(func() { d.renderExercise(true) })
				}, float32(viewport.width), 2400)
				tt.SetLocale(locale)
				first, ok := tt.Find("TestExportOrder")
				if !ok || first.W <= 0 {
					t.Fatal("missing first summary")
				}
				for _, summary := range []string{"tests/export/order_test.go", "go test -race ./tests/export", "go test -fuzz=FuzzExportOrder -fuzztime=26h ./tests/export", "go test ./tests/export"} {
					r, ok := tt.Find(summary)
					if !ok || r.X != first.X || r.W <= 0 {
						t.Fatalf("%q bounds %v, first summary %v", summary, r, first)
					}
				}
				short, ok := tt.Find("0.3s")
				if !ok {
					t.Fatal("missing subsecond duration")
				}
				for _, duration := range []string{"0.1s", "3m 07s", "26h 04m 12s", "2.4s"} {
					r, ok := tt.Find(duration)
					if !ok || r.X+r.W != short.X+short.W {
						t.Fatalf("duration %q at %v, expected trailing edge %v", duration, r, short.X+short.W)
					}
				}
				head, ok := tt.Find(galleryText(locale, "callTraceSearch") + " TestExportOrder " + galleryText(locale, "callDone") + " 0.3s")
				if !ok {
					t.Fatal("missing search disclosure")
				}
				x := int(head.X + head.W/2)
				img := tt.Image()
				if img.RGBAAt(x, int(head.Y)+2) != img.RGBAAt(x, int(head.Y)-4) {
					t.Fatal("idle card paints over the conversation background")
				}
				shot(t, tt, fmt.Sprintf("tool-call-%s-%d", locale, viewport.width))
			})
		}
	}
}

func TestToolCallInventoryStatusMarks(t *testing.T) {
	for _, tc := range []struct {
		width int
		dark  bool
	}{{780, true}, {360, false}} {
		t.Run(fmt.Sprint(tc.width), func(t *testing.T) {
			var d toolCallDemo
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				palette := theme.Theme(tc.dark)
				c.SetTheme(palette)
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(palette.Background)).Children(func() { d.renderInventory() })
			}, float32(tc.width), 2600)
			const locale = "zh-Hans"
			tt.SetLocale(locale)
			img := tt.Image()
			var settled [15 * 15]bool
			for _, h := range recordedToolHeads {
				m := inventoryMaterials[h.key]
				label := strings.Join([]string{galleryText(locale, h.nameKey()), m.headerSummary(locale), galleryText(locale, inventoryStatus(m))}, " ")
				r, ok := tt.Find(label)
				if !ok {
					t.Fatal("missing header", h.key)
				}
				// The status slot sits just inside the disclosure arrow and its gap.
				x := int(r.X+r.W) - 8 - 13 - 6 - 8
				y := int(r.Y + r.H/2)
				bg := img.RGBAAt(x, y-10)
				painted := 0
				var silhouette [15 * 15]bool
				for j := y - 7; j < y+8; j++ {
					for i := x - 7; i < x+8; i++ {
						if img.RGBAAt(i, j) != bg {
							silhouette[(j-y+7)*15+(i-x+7)] = true
							painted++
						}
					}
				}
				if painted == 0 {
					t.Fatalf("%s has an empty status slot", h.key)
				}
				center := img.RGBAAt(x, y)
				switch {
				case m.Plan != nil:
					if center != bg {
						t.Fatal("lost the segmented progress ring")
					}
				case m.Status == "submitted" || m.Status == "accepted":
					if center != bg {
						t.Fatal("submission lost its hollow center")
					}
				case m.Status == "recorded" || m.Status == "completed" || m.Status == "succeeded":
					if center == bg || painted > 64 {
						t.Fatalf("%s lost its small solid dot", h.key)
					}
					if settled == ([15 * 15]bool{}) {
						settled = silhouette
					}
					if silhouette != settled {
						t.Fatalf("%s uses a different mark from the settled dot", h.key)
					}
				case m.Status == "approved":
					if center.G <= center.R {
						t.Fatal("approval lost its solid green dot")
					}
				case m.Status == "failed":
					if center.R <= center.G {
						t.Fatalf("%s lost its solid red dot", h.key)
					}
				}
			}
			shot(t, tt, fmt.Sprintf("status-marks-%d", tc.width))
		})
	}
}

func TestToolCallElapsedPrecision(t *testing.T) {
	for _, tc := range []struct {
		elapsed time.Duration
		want    string
	}{
		{0, "0.0s"}, {100 * time.Millisecond, "0.1s"}, {59*time.Second + 999*time.Millisecond, "59.9s"},
		{time.Minute, "1m 00s"}, {9*time.Minute + 59*time.Second, "9m 59s"}, {10 * time.Minute, "10m 00s"},
		{time.Hour - time.Millisecond, "59m 59s"},
		{time.Hour, "1h 00m 00s"}, {26*time.Hour + 4*time.Minute + 12*time.Second, "26h 04m 12s"},
		{123 * time.Hour, "123h 00m 00s"},
	} {
		if got := toolCallElapsed(tc.elapsed); got != tc.want {
			t.Errorf("elapsed %v rendered as %q, want %q", tc.elapsed, got, tc.want)
		}
	}
}

func TestToolCallTodoUpdatesRemainInTheTranscript(t *testing.T) {
	var d toolCallDemo
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		d.renderExercise(true)
	}, 780, 2600)
	tt.SetLocale("zh-Hans")
	initial := "更新待办 2/5 · 进行中 · 检查并发问题 已更新"
	if _, found := tt.Find(initial); !found {
		t.Fatal("missing initial plan")
	}
	shot(t, tt, "todo-folded")
	mustClick(t, tt, initial)
	mustClick(t, tt, "更新清单")
	mustClick(t, tt, "更新待办 3/5 · 进行中 · 随机测试导出器 已更新")
	if !d.planOpen[0].Peek() || !d.planOpen[1].Peek() || !tt.HasText("检查并发问题 · 进行中") || !tt.HasText("检查并发问题 · 已完成") {
		t.Fatal("appending an update changed the earlier plan or its disclosure")
	}
	mustClick(t, tt, initial)
	if !d.planOpen[1].Peek() || !tt.HasText("执行命令 go test ./tests/export") {
		t.Fatal("lost another transcript entry")
	}
	shot(t, tt, "todo-expanded")
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("settled plan requested another frame")
	}
}

func TestToolCallPlanSummaryDescribesItsOwnUpdate(t *testing.T) {
	plan := inventoryMaterials["callPlanName"].Plan
	want := "4/4 · 最后完成 · Verify focus restoration"
	if got := inventoryMaterials["callPlanName"].headerSummary("zh-Hans"); got != want {
		t.Fatalf("recorded card: %q", got)
	}
	if got := plan.PreviousSteps.summary("zh-Hans", nil); got != "3/4 · 进行中 · Verify focus restoration" {
		t.Fatalf("preceding card: %q", got)
	}
	for _, tc := range []struct {
		name              string
		current, previous toolPlanSteps
		want              string
	}{
		{"unstarted", toolPlanSteps{{"Review", "pending"}, {"Publish", "pending"}}, nil, "0/2 · Up next · Review"},
		{"explicit active wins", toolPlanSteps{{"Review", "pending"}, {"Publish", "in_progress"}}, nil, "0/2 · In progress · Publish"},
		{"between tasks", toolPlanSteps{{"Review", "completed"}, {"Publish", "pending"}}, nil, "1/2 · Up next · Publish"},
		{"only final known", toolPlanSteps{{"Publish", "completed"}}, nil, "1/1 · All done"},
		{"batch closed", toolPlanSteps{{"Review", "completed"}, {"Publish", "completed"}}, toolPlanSteps{{"Review", "pending"}, {"Publish", "pending"}}, "2/2 · All done"},
		{"replaced step", toolPlanSteps{{"Publish", "completed"}}, toolPlanSteps{{"Review", "in_progress"}}, "1/1 · All done"},
		{"cleared plan", nil, plan.steps, "No todos"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.current.summary("en", tc.previous); got != tc.want {
				t.Errorf("summary %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRecordedToolHeadsAreIndependentlyReadable(t *testing.T) {
	if len(inventoryMaterials) != len(recordedToolHeads) {
		t.Fatalf("have %d materials for %d card types", len(inventoryMaterials), len(recordedToolHeads))
	}
	for _, lang := range []string{"zh-Hans", "en"} {
		var d toolCallDemo
		tt := newGalleryTester(t, d.renderInventory, 780, 3600)
		tt.SetLocale(lang)
		for _, head := range recordedToolHeads {
			m, ok := inventoryMaterials[head.key]
			if !ok {
				t.Fatalf("missing material for %s", head.key)
			}
			name, subject := galleryText(lang, head.nameKey()), m.headerSummary(lang)
			if m.Output == "" || m.Event == "" || m.Session == "" || m.Tool == "" || subject == "" {
				t.Fatal("incomplete recorded card", head.key)
			}
			status := galleryText(lang, inventoryStatus(m))
			label := name + " " + subject + " " + status
			opened := func() bool {
				if m.recap != nil {
					return d.indexRecap.IsExpanded()
				}
				row := d.replay["inventory/"+head.key]
				return row != nil && row.open.Peek()
			}
			if m.recap == nil {
				mustClick(t, tt, label)
			}
			row := d.replay["inventory/"+head.key]
			if row == nil || !opened() {
				t.Fatal("missing disclosure", head.key)
			}
			if m.Input != "" && row.blocks["in"].Source() != m.Input {
				t.Fatal("lost recorded input", head.key)
			}
			if head.key == "callHeadTask" && (!tt.HasText("JSON") || row.blocks["out"].Editor().Buffer.Language() != row.blocks["in"].Editor().Buffer.Language()) {
				t.Fatal("structured task invocation and receipt should both render as JSON")
			}
			if x := m.Related; x != nil && (x.Session == "" || x.Event == "" || x.Input == "" || x.Output == "" || row.blocks["related-in"].Source() != x.Input || row.blocks["related-out"].Source() != x.Output) {
				t.Fatal("lost alternate recording", head.key)
			}
			if head.key == "callHeadApproach" {
				if len([]rune(m.Output)) < 1000 || m.StartedAt == "" || m.CompletedAt == "" || !tt.HasText("Grow") {
					t.Fatal("long Markdown summary did not render")
				}
				shot(t, tt, "material-thought-"+lang)
			} else {
				if row.blocks["out"].Source() != m.Output {
					t.Fatal("lost captured result", head.key)
				}
				if head.key == "callHeadImageView" {
					w, h := ui.ImageSize(terrainPreviewImage())
					if w != 520 || h != 300 {
						t.Fatal("lost captured PNG", w, h)
					}
				}
			}
			mustClick(t, tt, label)
			if opened() {
				t.Fatal("disclosure did not close", head.key)
			}
		}
		shot(t, tt, "material-index-"+lang)
	}
}

func TestToolCallIndexKeepsContextReceiptsOutsideGroups(t *testing.T) {
	var d toolCallDemo
	tt := newGalleryTester(t, d.render, 780, 3800)
	tt.SetLocale("zh-Hans")
	mustClick(t, tt, galleryText("zh-Hans", "callCardIndex"))
	for _, h := range recordedToolHeads {
		if d.replay["inventory/"+h.key] == nil {
			t.Fatalf("index is missing %s", h.key)
		}
	}
	for _, family := range toolCallFamilies {
		if d.groups["index/"+family.id] == nil {
			t.Fatalf("index is missing the %s group", family.id)
		}
	}
	text := func(key string) string { return galleryText("zh-Hans", key) }
	indexGroup := text("callFamilySemantic") + " " + galleryText("zh-Hans", "callIndexCount", map[string]any{"count": 8})
	mustClick(t, tt, indexGroup)
	ask := inventoryMaterials["callHeadAsk"]
	askHead := text("callHeadAskName") + " " + ask.headerSummary("zh-Hans") + " " + text(inventoryStatus(ask))
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, askHead); !ok {
		t.Fatal("closing the semantic index group should leave the standalone question visible")
	}
	compact := inventoryMaterials["callHeadCompact"]
	recap := inventoryMaterials["callHeadRecap"]
	recapHead := text("callHeadRecapName") + " " + recap.recap.Summary + " " + text("callDone")
	if header, ok := tt.AccessByRole(ui.RoleDisclosure, recapHead); !ok || !header.Expanded {
		t.Fatal("closing the semantic index group should leave the recap open")
	}
	mustClick(t, tt, "压缩上下文 "+compact.headerSummary("zh-Hans")+" 已完成")
	if !tt.HasText("438,335 → 34,985 tokens") {
		t.Fatal("index did not show the recorded compaction counts")
	}
	shot(t, tt, "toolcall-index")
}

func TestToolCallIndexJumpsToCases(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ToolCall-02")
	const width, height = 420, 840
	tt := newGalleryTester(t, s.View, float32(width), float32(height))
	text := func(key string) string { return galleryText("zh-Hans", key) }
	mustClick(t, tt, text("callCardIndex"))
	jump, ok := tt.AccessByRole(ui.RoleButton, text("callSessionCases"))
	if !ok {
		t.Fatal("index has no shortcut to its conversation cases")
	}
	tt.ClickAt(ui.Point{X: jump.Bounds.X + jump.Bounds.W/2, Y: jump.Bounds.Y + jump.Bounds.H/2})
	tt.Advance(400 * time.Millisecond)
	menu, ok := tt.AccessByRole(ui.RoleRadio, text("callSessionHistory"))
	if !ok || !menu.Checked || menu.Bounds.Y < 0 || menu.Bounds.Y+menu.Bounds.H > height {
		t.Fatalf("conversation cases did not scroll into view: %+v", menu)
	}
	shot(t, tt, "toolcall-narrow-menu-case")
	mustClick(t, tt, text("callSessionDirectory"))
	tt.Advance(400 * time.Millisecond)
	count := galleryText("zh-Hans", "callGroupCount", map[string]any{"count": 5})
	failures := galleryText("zh-Hans", "callGroupFailures", map[string]any{"count": 1})
	group := strings.Join([]string{text("callGroupName"), count + " · " + failures, text("callSessionFailure")}, " ")
	if heading, ok := tt.AccessByRole(ui.RoleDisclosure, group); !ok || !heading.Expanded {
		t.Fatalf("directory regression lost its group failure summary: %q", group)
	}
	shot(t, tt, "toolcall-narrow-directory-case")
}

func TestToolCallOpensRecordedFileAndItsLaterPatch(t *testing.T) {
	const path = "x/messagenav/directory.go"
	byLine := make(map[int]sessionEntry)
	ids := map[string]bool{}
	last := 0
	for _, e := range directorySession {
		if e.Line <= last || e.Item.ID == "" || ids[e.Item.ID] || e.Turn == "" || e.Turn != directorySession[0].Turn {
			t.Fatalf("untraceable or reordered record at line %d", e.Line)
		}
		last = e.Line
		ids[e.Item.ID] = true
		byLine[e.Line] = e
	}
	read, edit, multi, fail := byLine[1422], byLine[1441], byLine[1456], byLine[1460]
	if len(read.Item.Parsed) != 1 || read.Item.Parsed[0].Path != path || !strings.HasPrefix(*read.Item.Output, "package messagenav\n") ||
		!strings.Contains(edit.Item.Changes[path].Diff, "@@") || len(multi.Item.Changes) != 3 || !strings.Contains(*fail.Item.Output, "--- FAIL:") {
		t.Fatal("lost the read, edit, multi-file patch, or failing test from the selected turn")
	}
	for _, locale := range []string{"zh-Hans", "en"} {
		t.Run(locale, func(t *testing.T) {
			var d toolCallDemo
			tt := newGalleryTester(t, func() { d.renderCases(true) }, 780, 2200)
			tt.SetLocale(locale)
			mustClick(t, tt, galleryText(locale, "callSessionDirectory"))
			open := func(e sessionEntry) *sessionRowState {
				t.Helper()
				o := e.header(locale)
				label := strings.TrimSpace(strings.Join([]string{prop.ReadText(o.Name), prop.ReadText(o.Summary), prop.ReadText(o.Status), prop.ReadText(o.Elapsed)}, " "))
				r, ok := tt.Find(label)
				if !ok {
					t.Fatalf("missing disclosure %q", label)
				}
				tt.ClickAt(ui.Point{X: r.X + 24, Y: r.Y + r.H/2})
				return d.replay[e.Item.ID]
			}
			shot(t, tt, "session-folded-"+locale)
			row := open(read)
			if !row.open.Peek() || row.blocks["out"].Source() != *read.Item.Output || row.blocks["cmd"].Source() != read.Item.shellCommand() {
				t.Fatal("read disclosure does not expose the recorded command and complete output")
			}
			open(read)
			one := open(edit)
			if one.blocks[path].Source() != edit.Item.Changes[path].Diff {
				t.Fatal("single-file patch lost its hunks")
			}
			open(edit)
			many := open(multi)
			for path, change := range multi.Item.Changes {
				if many.blocks[path].Source() != change.Diff {
					t.Fatalf("wrong patch for %s", path)
				}
			}
			if many.blocks["stdout"].Source() != multi.Item.Stdout || one.open.Peek() || row.open.Peek() {
				t.Fatal("file invocation lost its own receipt or disclosure")
			}
			shot(t, tt, "session-multifile-"+locale)
			open(multi)
			if got := open(fail); !got.open.Peek() || got.blocks["out"].Source() != *fail.Item.Output || got.blocks["out"].Editor().Buffer.Language() != nil || !prop.ReadBool(fail.header(locale).Failed) {
				t.Fatal("failed execution lost its exit or original output")
			}
			mustClick(t, tt, galleryText(locale, "callSessionHistory"))
			mustClick(t, tt, galleryText(locale, "callSessionDirectory"))
			if !d.replay[fail.Item.ID].open.Peek() || tt.HasText("TestExportOrder") {
				t.Fatal("switching sources blended their history")
			}
		})
	}
}

func TestMenuSessionKeepsBatchOutputAndAddedFileContent(t *testing.T) {
	const added = "internal/gallery/menu_descriptive.go"
	read, patch := menuSession[0], menuSession[7]
	if read.Line != 956 || patch.Line != 990 || read.Turn != patch.Turn || len(read.Item.Parsed) != 4 || len(patch.Item.Changes) != 7 {
		t.Fatal("missing native batch read and subsequent seven-file change")
	}
	if read.Item.Parsed[0].Path != "ui/menu/item.go" || patch.Item.Changes["ui/menu/item.go"].Diff == "" || patch.Item.Changes[added].Type != "add" {
		t.Fatal("lost read/edit relationship or new-file payload")
	}
	last := 0
	for _, e := range menuSession {
		if e.Turn != read.Turn || e.Line <= last || e.Item.ID == "" {
			t.Fatal("menu excerpt mixed turns or lost source order")
		}
		last = e.Line
	}
	for _, locale := range []string{"zh-Hans", "en"} {
		t.Run(locale, func(t *testing.T) {
			var d toolCallDemo
			tt := newGalleryTester(t, func() { d.renderCases(true) }, 780, 2400)
			tt.SetLocale(locale)
			if d.selectedCase != "session" || tt.HasText("x/messagenav/directory.go") {
				t.Fatal("menu session is not the default")
			}
			open := func(e sessionEntry) *sessionRowState {
				t.Helper()
				o := e.header(locale)
				mustClick(t, tt, strings.TrimSpace(strings.Join([]string{prop.ReadText(o.Name), prop.ReadText(o.Summary), prop.ReadText(o.Status), prop.ReadText(o.Elapsed)}, " ")))
				return d.replay[e.Item.ID]
			}
			shot(t, tt, "menu-session-"+locale)
			count := galleryText(locale, "callGroupCount", map[string]any{"count": 3})
			groupLabel := strings.Join([]string{galleryText(locale, "callGroupName"), count, galleryText(locale, "callDone")}, " ")
			trigger, found := tt.AccessByRole(ui.RoleDisclosure, groupLabel)
			if !found || !trigger.Expanded {
				t.Fatalf("first recorded stage has no open group: %q", groupLabel)
			}
			mustClick(t, tt, groupLabel)
			tt.Advance(300 * time.Millisecond)
			closed, found := tt.AccessByRole(ui.RoleDisclosure, groupLabel)
			if !found || closed.Expanded || tt.HasText(prop.ReadText(read.header(locale).Summary)) {
				t.Fatal("folding the stage should hide its recorded calls")
			}
			mustClick(t, tt, groupLabel)
			tt.Advance(300 * time.Millisecond)
			row := open(read)
			if !row.open.Peek() || len(row.blocks) != 2 || row.blocks["out"].Source() != *read.Item.Output {
				t.Fatal("batch read split or lost its single output")
			}
			open(read)
			row = open(patch)
			newFile := patch.Item.Changes[added]
			if !row.open.Peek() || !strings.HasPrefix(newFile.Content, "package gallery\n") || row.blocks[added].Source() != newFile.Content || len(row.blocks) != 8 {
				t.Fatal("missing created-file body, sibling changes or receipt")
			}
			if row.blocks[added].Editor().Buffer.Language().Name != "Go" || row.blocks["ui/menu/item.go"].Editor().Buffer.Language().Name != "Diff" {
				t.Fatal("new file and patch should use different native grammars")
			}
			for path, change := range patch.Item.Changes {
				if change.Type == "update" && row.blocks[path].Source() != change.Diff {
					t.Fatalf("lost patch for %s", path)
				}
			}
			open(patch)
			quiet := menuSession[12]
			head := quiet.header(locale)
			if quiet.Line != 1081 || !strings.HasPrefix(prop.ReadText(head.Summary), "go tool mygo vet") || quiet.Item.Output == nil || *quiet.Item.Output != "" {
				t.Fatal("expected a quiet vet invocation")
			}
			row = open(quiet)
			if !row.open.Peek() || !tt.HasText("exit 0") || row.blocks["cmd"].Source() != quiet.Item.shellCommand() || !tt.HasText(galleryText(locale, "callSessionEmptyOutput")) {
				t.Fatal("quiet invocation lost its command or empty output state")
			}
		})
	}
}

func TestToolCallStateReferenceAndNarrative(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	for _, locale := range []string{"zh-Hans", "en"} {
		for _, width := range []int{360, 780} {
			entry, ok := LookupCatalogCode("ToolCall-01")
			if !ok {
				t.Fatal("missing state reference")
			}
			tt := newGalleryTester(t, func() {
				s.renderDocumentStage(entry.sections(s).Stages[0], float32(width))
			}, float32(width), 1600)
			tt.SetLocale(locale)
			for _, group := range toolCallStateGroups {
				for _, row := range group.rows {
					label := galleryText(locale, row.meaning)
					r, found := tt.Find(label)
					if !found || r.X < 0 || r.X+r.W > float32(width)+1 {
						t.Fatalf("%s at %d: definition for %s outside the reading area: %v", locale, width, row.outcome, r)
					}
				}
			}
			shot(t, tt, fmt.Sprintf("state-reference-%s-%d", locale, width))
		}
		entry, ok := LookupCatalogCode("ToolCall-04")
		if !ok {
			t.Fatal("missing narrative definition")
		}
		tt := newGalleryTester(t, func() { s.renderDocumentStage(entry.sections(s).Stages[0], 450) }, 450, 1250)
		tt.SetLocale(locale)
		if !tt.HasText(galleryText(locale, "callStorySpeed")) || !tt.HasText(narrativePlayback().userText(0, locale)) {
			t.Fatalf("narrative missing live playback controls or opening turn in %s", locale)
		}
		shot(t, tt, "narrative-definition-"+locale)
	}
}

func TestToolCallFeedbackUsesIndependentOriginals(t *testing.T) {
	i := menuSession[0].Item
	var row sessionRowState
	source := ui.NewSignalFunc(i, nil)
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(6)).Children(func() { row.liveDetail(source.Get, nil) })
	}, 360, 800)
	for _, locale := range []string{"en", "zh-Hans"} {
		tt.SetLocale(locale)
		for _, title := range []string{"Input", "Output"} {
			if _, ok := tt.AccessByRole(ui.RoleTextField, title); !ok {
				t.Fatalf("missing visible %s reader in %s", title, locale)
			}
		}
		if _, ok := tt.AccessByRole(ui.RoleDisclosure, ""); ok || tt.HasText("收起代码") || tt.HasText("Collapse code") {
			t.Fatalf("nested disclosure in tool card details (%s)", locale)
		}
	}
	// Both standard toolbars use the same action labels. Locate the named
	// action's column and the reader title's row to operate the intended one.
	clickAction := func(title, action string) {
		t.Helper()
		heading, ok := tt.AccessByRole(ui.RoleText, title)
		button, found := tt.AccessByRole(ui.RoleButton, action)
		if !ok || !found {
			t.Fatalf("cannot locate %s in the %s toolbar", action, title)
		}
		tt.ClickAt(ui.Point{X: button.Bounds.X + button.Bounds.W/2, Y: heading.Bounds.Y + heading.Bounds.H/2})
	}
	input, output := row.blocks["cmd"], row.blocks["out"]
	if input.Editor().Buffer.Language().Name != "Shell" || output.Editor().Buffer.Language().Name != "Go" {
		t.Fatal("recorded command and combined Go source lost their native grammars")
	}
	if !output.LineNumbers() {
		t.Fatal("multiline result opened without line numbers")
	}
	before := input.LineNumbers()
	clickAction("Output", "显示行号")
	if output.LineNumbers() || input.LineNumbers() != before {
		t.Fatal("line number toggle changed the wrong reader")
	}
	clickAction("Output", "查找代码")
	tt.Type("package menu")
	if n, _ := output.Editor().FindMatches(); n != strings.Count(*i.Output, "package menu") || n == 0 {
		t.Fatalf("native result search returned %d matches", n)
	}
	tt.Key(0, ui.KeyEscape)
	if !row.blocks["cmd"].Wrap() || row.blocks["out"].Wrap() {
		t.Fatal("input should wrap by default and output should preserve its lines")
	}
	clickAction("Input", "自动换行")
	clickAction("Output", "自动换行")
	if !row.blocks["out"].Wrap() || row.blocks["cmd"].Wrap() {
		t.Fatal("wrap changed the other block")
	}
	clickAction("Input", "复制原文")
	if tt.Clipboard() != i.shellCommand() {
		t.Fatal("command copy changed the invocation")
	}
	next := *i.Output + "\r\ncompleted\r\n"
	i.Output = &next
	source.Set(i)
	tt.Frame()
	clickAction("Output", "复制原文")
	if tt.Clipboard() != next || !output.Wrap() || output.LineNumbers() {
		t.Fatal("new snapshot lost presentation state or exact copied content")
	}
	i.Output = nil
	source.Set(i)
	tt.Frame()
	if _, found := tt.AccessByRole(ui.RoleTextField, "Output"); found || !tt.HasText("未记录输出") {
		t.Fatal("missing output should be a one-line receipt")
	}
	i.Output = new(string)
	source.Set(i)
	tt.Frame()
	if !tt.HasText("已完成，无输出") || tt.HasText("未记录输出") {
		t.Fatal("empty output was confused with missing data")
	}
}

func TestToolCallFamiliesUseTheRecordedEventOwner(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		t.Run(locale, func(t *testing.T) {
			var d toolCallDemo
			tt := newGalleryTester(t, d.render, 360, 2300)
			tt.SetLocale(locale)
			text := func(key string) string { return galleryText(locale, key) }
			label := func(key string) string {
				m := inventoryMaterials[key]
				if m.Dispatch != nil {
					statusKey := "callTaskAccepted"
					if key == "callHeadDelegate" {
						statusKey = "tcRunning"
					}
					return strings.Join([]string{text((recordedToolHead{key: key}).nameKey()), m.Dispatch.Title, text(statusKey)}, " ")
				}
				if key == "callHeadRecap" {
					return text("callHeadRecapName") + " " + m.recap.Summary + " " + text("callDone") + " 4.3s"
				}
				if key == "callHeadCompact" {
					return text("callHeadCompactName") + " 438k → 35k " + text("callDone") + " 1m 41s"
				}
				return strings.Join([]string{text((recordedToolHead{key: key}).nameKey()), m.headerSummary(locale), text(inventoryStatus(m))}, " ")
			}
			for _, family := range []struct{ id, title string }{
				{"native", "callFamilyNative"}, {"semantic", "callFamilySemantic"}, {"host", "callFamilyHost"},
			} {
				mustClick(t, tt, text(family.title))
				for _, head := range recordedToolHeads {
					_, found := tt.AccessByRole(ui.RoleDisclosure, label(head.key))
					if found != (head.family() == family.id) {
						t.Fatalf("%s visible=%t in %s", head.key, found, family.id)
					}
				}
				switch family.id {
				case "native":
					if r, ok := tt.Find(text("callInventorySubmitted")); ok && r.W > 16 {
						t.Fatal("generic submission text takes a header slot")
					}

				case "semantic":
					groupLabel := text("callSectionSession") + " " + galleryText(locale, "callIndexCount", map[string]any{"count": 4})
					group, ok := tt.AccessByRole(ui.RoleDisclosure, groupLabel)
					if !ok || !group.Expanded {
						t.Fatal("missing the plan and context group")
					}
					mustClick(t, tt, groupLabel)
					tt.Advance(350 * time.Millisecond)
					if folded, ok := tt.AccessByRole(ui.RoleDisclosure, groupLabel); !ok || folded.Expanded {
						t.Fatal("the plan group should be folded")
					}
					compact, compactFound := tt.AccessByRole(ui.RoleDisclosure, label("callHeadCompact"))
					recapHeader, recapFound := tt.AccessByRole(ui.RoleDisclosure, label("callHeadRecap"))
					recap := inventoryMaterials["callHeadRecap"].recap
					if !compactFound || compact.Expanded || !recapFound || !recapHeader.Expanded || !tt.HasText(recap.Next) {
						t.Fatal("the plan group must fold independently of the context receipts")
					}
					if compact.Bounds.X != group.Bounds.X || recapHeader.Bounds.X != group.Bounds.X ||
						compact.Bounds.Y <= group.Bounds.Y || recapHeader.Bounds.Y <= compact.Bounds.Y {
						t.Fatalf("the receipts must be peers immediately below the group: group=%+v compact=%+v recap=%+v",
							group.Bounds, compact.Bounds, recapHeader.Bounds)
					}
					decisionsLabel := text("callSectionDecisions") + " " + galleryText(locale, "callIndexCount", map[string]any{"count": 2})
					decisionsGroup, ok := tt.AccessByRole(ui.RoleDisclosure, decisionsLabel)
					if !ok || !decisionsGroup.Expanded {
						t.Fatal("missing the decisions and input group")
					}
					mustClick(t, tt, decisionsLabel)
					tt.Advance(350 * time.Millisecond)
					if folded, ok := tt.AccessByRole(ui.RoleDisclosure, decisionsLabel); !ok || folded.Expanded {
						t.Fatal("the decisions group should be folded")
					}
					askHeader, askFound := tt.AccessByRole(ui.RoleDisclosure, label("callHeadAsk"))
					if !askFound || askHeader.Expanded {
						t.Fatal("the decisions group must fold independently of the standalone question cards")
					}
					if askHeader.Bounds.X != decisionsGroup.Bounds.X || askHeader.Bounds.Y <= decisionsGroup.Bounds.Y {
						t.Fatalf("standalone question must be a top-level peer below decisions group: group=%+v ask=%+v",
							decisionsGroup.Bounds, askHeader.Bounds)
					}
					mustClick(t, tt, decisionsLabel)
					tt.Advance(350 * time.Millisecond)
					for key, receipt := range map[string]string{
						"callHeadNotify":      `Menu keyboard checks finished`,
						"callHeadServerError": "Selected model is at capacity. Please try a different model.",
					} {
						want := text((recordedToolHead{key: key}).nameKey()) + " " + receipt + " " + text(inventoryStatus(inventoryMaterials[key]))
						if _, ok := tt.AccessByRole(ui.RoleDisclosure, want); !ok {
							t.Fatal("folded event lost its source message", key)
						}
					}
					mustClick(t, tt, label("callHeadNotify"))
					mustClick(t, tt, label("callHeadServerError"))
					if !tt.HasText("HTTP 503") {
						t.Fatal("missing server error code")
					}
					for _, source := range []string{"Editor", "Chart service"} {
						if !tt.HasText(source) {
							t.Fatal("missing expanded event source", source)
						}
					}
					shot(t, tt, "expanded-events-"+locale)
					mustClick(t, tt, label("callHeadNotify"))
					mustClick(t, tt, label("callHeadServerError"))
					mustClick(t, tt, label("callHeadAsk"))
					if a, ok := tt.AccessByRole(ui.RoleTextField, text("callAnswerLabel")); !ok || !a.ReadOnly || a.Value != inventoryMaterials["callHeadAsk"].question.Answer {
						t.Fatal("missing captured answer")
					}
					if _, ok := tt.AccessByRole(ui.RoleTextField, "Output"); ok {
						t.Fatal("question used a raw result reader")
					}
					mustClick(t, tt, label("callHeadAsk"))
					for _, key := range []string{"callInventoryRecorded", "callDone"} {
						// Tester also indexes the accessible name of the 16-DIP status mark.
						if r, ok := tt.Find(text(key)); ok && r.W > 16 {
							t.Fatal("routine status visible", key, r)
						}
					}
				case "host":
					if r, ok := tt.Find(text("callTaskAccepted")); !ok || r.W <= 16 {
						t.Fatal("lost explicit asynchronous acceptance")
					}
					mustClick(t, tt, label("callHeadRetry"))
					if _, ok := tt.AccessByRole(ui.RoleText, text("callRetrySent")); !ok || !tt.HasText("HTTP 503") || !tt.HasText(inventoryMaterials["callHeadServerError"].eventMessage) {
						t.Fatal("missing retry cause or recorded dispatch receipt")
					}
					shot(t, tt, "retry-cause-"+locale)
				}
			}
		})
	}
}

func TestToolCallCommandApprovalReplay(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	m := inventoryMaterials["callHeadPermission"]
	entry := m.Execution
	if entry == nil || entry.Item.ID != m.Event || entry.Item.shellCommand() != m.approval.Prompt || entry.Line != 2433 {
		t.Fatal("proposal and execution must identify the same captured command")
	}
	lines := strings.Split(m.approval.Prompt, "\n")
	if len(lines) != 6 || !strings.HasPrefix(lines[5], "rm -f -- ") || entry.Item.Exit == nil || *entry.Item.Exit != 0 {
		t.Fatal("incomplete captured cleanup or execution receipt")
	}
	for _, tc := range []struct {
		locale string
		width  int
	}{{"zh-Hans", 780}, {"en", 360}} {
		t.Run(tc.locale, func(t *testing.T) {
			var d toolCallDemo
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				palette := theme.Theme(tc.width > 360)
				palette.Font = galleryfont.Family
				c.SetTheme(palette)
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(palette.Background)).Children(func() { d.render() })
			}, float32(tc.width), 1000)
			tt.SetLocale(tc.locale)
			text := func(k string) string { return galleryText(tc.locale, k) }
			header := func(status string) string {
				return strings.Join([]string{text("callHeadPermissionName"), m.headerSummary(tc.locale), text(status)}, " ")
			}
			execution := entry.header(tc.locale)
			executionLabel := strings.Join([]string{text("callCommand"), m.headerSummary(tc.locale), prop.ReadText(execution.Status), prop.ReadText(execution.Elapsed)}, " ")
			mustClick(t, tt, text("callFamilySemantic"))
			mustClick(t, tt, header("callApprovalAllowedOnce"))
			if !tt.HasText(text("callApprovalDescription")) {
				t.Fatal("missing localized replay explanation on the recorded request")
			}
			mustClick(t, tt, text("callApprovalReplay"))
			replay := &d.commandApproval
			if !tt.HasText(text("callApprovalDescription")) {
				t.Fatal("replaying the request lost its explanation")
			}
			if !replay.request.blocks["proposal"].Wrap() || replay.request.blocks["proposal"].Source() != m.approval.Prompt || !tt.HasText(entry.Item.Cwd) || tt.HasText(executionLabel) {
				t.Fatal("pending approval lost its payload, disabled command wrapping, or exposed an execution")
			}
			allow, ok := tt.Find(text("callApprovalOnce"))
			deny, found := tt.Find(text("callDeny"))
			head, visible := tt.Find(header("callWaiting"))
			if !ok || !found || !visible || deny.X >= allow.X || deny.Y != allow.Y || head.X+head.W-allow.X-allow.W > 18 {
				t.Fatalf("expected trailing approval actions: header %v deny %v allow %v", head, deny, allow)
			}
			shot(t, tt, "command-approval-"+tc.locale)
			mustClick(t, tt, text("callDeny"))
			if replay.request.open.Peek() || tt.HasText(executionLabel) {
				t.Fatal("denial must end this replay")
			}
			mustClick(t, tt, header("callDenied"))
			mustClick(t, tt, text("callApprovalReplay"))
			mustClick(t, tt, text("callApprovalOnce"))
			if replay.request.open.Peek() || tt.HasText(text("callApprovalOnce")) {
				t.Fatal("approval still accepts input")
			}
			mustClick(t, tt, executionLabel)
			if replay.execution.blocks["out"].Source() != *entry.Item.Output || !tt.HasText("exit 0") {
				t.Fatal("missing execution receipt")
			}
			mustClick(t, tt, text("callCardIndex"))
			if !tt.HasText(header("callApprovalAllowedOnce")) || tt.HasText(text("callApprovalReplay")) {
				t.Fatal("reference must remain the historical decision")
			}
		})
	}
}

func TestToolCallRecordedSummaryPlayback(t *testing.T) {
	for _, width := range []int{360, 780} {
		var d toolCallDemo
		var now func() time.Time
		tt := newGalleryTester(t, func() { now = ui.Current().Now; d.render() }, float32(width), 1400)
		tt.SetLocale("zh-Hans")
		mustClick(t, tt, galleryText("zh-Hans", "callFamilySemantic"))
		entry := sessionEntry{Item: sessionItem{Type: "Reasoning", Status: "completed", Summary: summaryStream.Summary}}
		o := entry.header("zh-Hans")
		header := strings.Join([]string{prop.ReadText(o.Name), prop.ReadText(o.Summary), prop.ReadText(o.Status), toolCallElapsed(time.Duration(summaryStream.DurationMS) * time.Millisecond)}, " ")
		mustClick(t, tt, header)
		replay := galleryText("zh-Hans", "callReplaySummary")
		bodyLine := func(n int) string { return strings.Trim(summaryStream.Summary[n], "*") }
		if !tt.HasText(bodyLine(2)) || tt.HasText(summaryStream.Summary[2]) {
			t.Fatal("completed summary did not open as formatted Markdown")
		}
		tt.Advance(time.Minute)
		mustClick(t, tt, replay)
		if d.summary.applied != 1 || tt.HasText(bodyLine(1)) || tt.HasText(replay) {
			t.Fatal("replay should begin at the first received part, even after idling")
		}
		tt.Advance(5200 * time.Millisecond)
		if d.summary.applied != 2 || !tt.HasText(bodyLine(1)) || tt.HasText(bodyLine(2)) {
			t.Fatal("missing recorded interval between the second and third parts")
		}
		shot(t, tt, fmt.Sprintf("summary-stream-%d", width))
		// Use the actual disclosure while the original completion is still pending.
		runHeader := strings.Join([]string{prop.ReadText(o.Name), prop.ReadText(o.Summary), galleryText("zh-Hans", "callBusy"), toolCallElapsed(now().Sub(d.summary.started))}, " ")
		mustClick(t, tt, runHeader)
		tt.Advance(3 * time.Second)
		if d.summary.row.open.Peek() || !d.summary.started.IsZero() {
			t.Fatal("folding should preserve the disclosure choice and allow completion")
		}
		mustClick(t, tt, header)
		if !tt.HasText(bodyLine(1)) || !tt.HasText(bodyLine(2)) || !tt.HasText(replay) {
			t.Fatal("reopened card lost its completion snapshot")
		}
	}
}

func TestToolCallSummaryKeepsMarkdownAcrossUpdates(t *testing.T) {
	var r summaryReplay
	for _, d := range []summaryDelta{{Part: 0, Text: "Check **"}, {Part: 0, Text: "layout**."}, {Part: 1, Text: "- 窄屏"}} {
		r.appendDelta(d)
	}
	item := sessionItem{Type: "Reasoning", Status: "inProgress", Summary: r.parts}
	source := ui.NewSignalFunc(item, nil)
	tt := newGalleryTester(t, func() { r.row.liveDetail(source.Get, nil) }, 360, 240)
	tt.Advance(time.Second)
	if !tt.HasText("Check layout.") || !tt.HasText("窄屏") {
		t.Fatal("Markdown formatting was lost at a delta or part boundary")
	}
	item.Status = "interrupted"
	source.Set(item)
	tt.Frame()
	if !tt.HasText("Check layout.") || !tt.HasText("窄屏") {
		t.Fatal("interruption discarded received summary text")
	}
	item.Status, item.Summary = "completed", []string{"Final `receipt`"}
	source.Set(item)
	tt.Frame()
	if tt.HasText("Check layout.") || !tt.HasText("Final receipt") {
		t.Fatal("final snapshot should replace provisional content once")
	}
}

func TestToolCallPlanModeReceipt(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		var d toolCallDemo
		tt := newGalleryTester(t, d.render, 360, 1000)
		tt.SetLocale(locale)
		text := func(k string) string { return galleryText(locale, k) }
		mustClick(t, tt, text("callFamilySemantic"))
		label := text("callHeadPlanModeName") + " OpenCode " + text("callInventoryRecorded")
		mustClick(t, tt, label)
		if !tt.HasText("plan") || !tt.HasText(time.UnixMilli(1735732800000).UTC().Format("2006-01-02 15:04 UTC")) {
			t.Fatal("missing plan-mode receipt", locale)
		}
		shot(t, tt, "plan-mode-"+locale)
		mustClick(t, tt, label)
		if tt.HasText("2025-01-01 12:00 UTC") {
			t.Fatal("detail remained visible after folding")
		}
		exit := text("callHeadModeName") + " Kimi CLI " + text("callInventoryRecorded")
		mustClick(t, tt, exit)
		if !tt.HasText("plan · off") || !tt.HasText("2025-01-01 12:05 UTC") || tt.HasText("planMode → false") {
			t.Fatal("missing normalized Kimi exit receipt", locale)
		}
		shot(t, tt, "kimi-plan-exit-"+locale)
		mustClick(t, tt, exit)
		if tt.HasText("plan · off") {
			t.Fatal("exit receipt remained open")
		}
		if planModeReceipt(*inventoryMaterials["callHeadPlanMode"].Related) != nil {
			t.Fatal("a status snapshot was treated as a transition")
		}
	}
}

func TestToolCallCompactionReplay(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		var d toolCallDemo
		tt := newGalleryTester(t, d.render, 360, 1100)
		tt.SetLocale(locale)
		text := func(k string) string { return galleryText(locale, k) }
		mustClick(t, tt, text("callFamilySemantic"))
		header := text("callHeadCompactName") + " 438k → 35k " + text("callDone") + " 1m 41s"
		checkReceipt := func() {
			t.Helper()
			if !tt.HasText("438,335") || !tt.HasText("34,985") || !tt.HasText("−92%") {
				t.Fatal("missing compaction readings or reduction percentage")
			}
		}
		checkFolded := func() {
			t.Helper()
			row, ok := tt.AccessByRole(ui.RoleDisclosure, header)
			if !ok || row.Expanded || tt.HasText("34,985") || tt.HasText(text("callCompactReplay")) {
				t.Fatal("completed compaction should read as one folded line")
			}
		}
		checkFolded()
		mustClick(t, tt, header)
		checkReceipt()
		shot(t, tt, "compaction-"+locale)
		mustClick(t, tt, text("callCompactReplay"))
		tt.Advance(time.Second)
		if !tt.HasText("438,335") || tt.HasText("34,985") || !tt.HasText(text("callCompactActive")) {
			t.Fatal("running disclosure did not keep just the known usage")
		}
		if locale == "en" {
			mustClick(t, tt, text("callHeadCompactName")+" "+text("callCompactActive")+" "+text("callBusy")+" 8.0s")
		}
		tt.Advance(12 * time.Second)
		checkFolded()
		mustClick(t, tt, header)
		tt.Frame()
		checkReceipt()
	}
}

func TestToolCallRetryOnlyLinksTheOriginalTurn(t *testing.T) {
	m := inventoryMaterials["callHeadRetry"]
	cause := inventoryMaterials["callHeadServerError"]
	for _, changed := range []string{"session", "turn"} {
		other := cause
		if changed == "session" {
			other.Session += "-unrelated"
		} else {
			other.Event += "-unrelated"
		}
		tt := newGalleryTester(t, func() { m.retry.render(m.Session, other, nil) }, 360, 200)
		if tt.HasText(cause.eventMessage) || tt.HasText("HTTP 503") {
			t.Fatal("attached an unrelated error", changed)
		}
	}
}

func TestToolCallUnconfirmedCommandKeepsUnknownState(t *testing.T) {
	for _, raw := range []string{"", "unrecognized"} {
		e := sessionEntry{Item: sessionItem{Type: "CommandExecution", Status: raw}}
		head := e.header("en")
		if prop.ReadText(head.Status) != "" || prop.ReadBool(head.Succeeded) || prop.ReadBool(head.Failed) || prop.ReadBool(head.Busy) {
			t.Fatal("unconfirmed command was assigned an outcome", raw, prop.ReadText(head.Status))
		}
	}
}

func TestToolCallOverviewContentsFollowTheVisibleFamily(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	e, found := LookupCatalogCode("ToolCall-02")
	if !found {
		t.Fatal("missing overview")
	}
	for _, tc := range []struct {
		page string
		ids  []string
	}{
		{"native", []string{"invocation", "callSectionFiles", "callSectionRuntime", "callSectionAgents", "callSectionWeb", "callSectionDelivery"}},
		{"semantic", []string{"invocation", "callSectionDecisions", "callSectionSession", "callSectionEvents"}},
		{"host", []string{"invocation", "callSectionDispatch", "callSectionHost"}},
		{"index", []string{"invocation", "index", "cases"}},
	} {
		s.toolCall.page = tc.page
		detail := e.sections(s)
		if len(detail.Stages) != len(tc.ids) {
			t.Fatal("unexpected contents for", tc.page, len(detail.Stages))
		}
		for i, id := range tc.ids {
			if detail.Stages[i].ID != id || detail.Stages[i].Title == "" {
				t.Fatal("missing section", tc.page, id)
			}
		}
	}
}

func TestToolCallWaitingReceiptDistinguishesWhoCanAct(t *testing.T) {
	for tool, want := range map[string]string{"exec_command": "callAwaitingTool", "approval_request": "callWaiting", "elicitation": "callNeedsAnswer", "secret_request": "callNeedsInput"} {
		m := inventoryMaterial{Tool: tool, Status: "waiting"}
		if got := inventoryStatus(m); got != want {
			t.Fatalf("%s: got %s, want %s", tool, got, want)
		}
	}
}

func TestCapacityRetryFollowsHostReceipts(t *testing.T) {
	m := inventoryMaterials["callHeadRetry"]
	output := m.Output
	m.Status, m.Output = "waiting", ""
	if !readCapacityRetry(m).waiting {
		t.Fatal("host wait missing before a receipt")
	}
	m.Output = strings.Replace(output, m.retry.TurnID, "other-turn", 1)
	if !readCapacityRetry(m).waiting {
		t.Fatal("another turn stopped the orbit")
	}
	for _, receipt := range []string{output, strings.Replace(output, "true", "false", 1), strings.Replace(output, "capacity_retry_finished", "capacity_retry_failed", 1)} {
		m.Output = receipt
		if r := readCapacityRetry(m); r.waiting || r.sent != (receipt == output) {
			t.Fatal("terminal receipt misread", receipt)
		}
	}
	m.Status, m.Output = "canceled", ""
	if readCapacityRetry(m).waiting {
		t.Fatal("canceled retry still active")
	}
	m.Status, m.Input = "running", strings.Replace(m.Input, "capacity_wait_started", "turn/completed", 1)
	if readCapacityRetry(m).waiting {
		t.Fatal("provider error alone started retry activity")
	}
}

func TestRecordedRetryReplaysWithoutChangingTheReceipt(t *testing.T) {
	m := inventoryMaterials["callHeadRetry"]
	var d toolCallDemo
	d.page = "host"
	tt := newGalleryTester(t, d.render, 580, 680)
	tt.SetLocale("en")
	label := galleryText("en", "callHeadRetryName") + " " + m.retry.summary("en") + " " + galleryText("en", "callDone")
	mustClick(t, tt, label)
	mustClick(t, tt, galleryText("en", "callRetryReplay"))
	waitLabel := galleryText("en", "callHeadRetryName") + " " + m.retry.schedule("en") + " " + galleryText("en", "callRetryActive")
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, waitLabel); !ok || tt.HasText(galleryText("en", "callRetrySent")) {
		t.Fatal("receipt arrived before the recorded wait")
	}
	mustClick(t, tt, waitLabel)
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, waitLabel); !ok {
		t.Fatal("closing stopped the active retry")
	}
	tt.Advance(7 * time.Second)
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, label); !ok || !m.retry.sent {
		t.Fatal("recorded delivery did not settle the same row")
	}
	mustClick(t, tt, label)
	if !tt.HasText("HTTP 503") || !tt.HasText(galleryText("en", "callRetrySent")) {
		t.Fatal("lost historical cause or receipt")
	}
}

func TestSnapshotLanguageDetectsUnifiedAndApplyPatchDiffs(t *testing.T) {
	for _, tc := range []struct {
		name, body, want string
	}{
		{"git-diff", "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n-a\n+b\n", "diff"},
		{"apply-patch", "*** Begin Patch\n*** Update File: a.go\n@@\n-old\n+new\n*** End Patch\n", "diff"},
		{"bare-hunk", "@@ -10,3 +10,3 @@\n context\n-old\n+new\n", "diff"},
		{"plain-log", "ok  github.com/mira-lake/mila-ui/tests/card 0.4s\n", ""},
		{"json-obj", `{"status":"ok"}`, "json"},
	} {
		if got := snapshotLanguage(tc.body); got != tc.want {
			t.Errorf("%s: snapshotLanguage = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestToolCall02Head12OutputHasExact12Lines(t *testing.T) {
	mat, ok := inventoryMaterials["callTraceRead"]
	if !ok {
		t.Fatal("missing callTraceRead recording")
	}
	if strings.HasSuffix(mat.Output, "\n") {
		t.Fatalf("callTraceRead output has trailing newline producing blank line 13: %q", mat.Output)
	}
	if lines := strings.Split(mat.Output, "\n"); len(lines) != 12 {
		t.Fatalf("callTraceRead output has %d lines, want 12", len(lines))
	}
}

func TestToolCallExerciseKeepsApprovedWriteWhileFolded(t *testing.T) {
	var d toolCallDemo
	tt := newGalleryTester(t, func() { d.renderExercise(true) }, 780, 2400)
	tt.SetLocale("zh-Hans")
	mustClick(t, tt, "请求写入")
	mustClick(t, tt, "拒绝")
	if tt.Timers() != 0 || d.events[0].result != nil || !tt.HasText("已拒绝") {
		t.Fatal("denial left a pending write")
	}
	mustClick(t, tt, "请求写入")
	mustClick(t, tt, "允许一次")
	mustClick(t, tt, "写入授权 1 次调用 运行中")
	tt.Advance(3 * time.Second)
	header := "写入授权 1 次调用 已完成"
	if group, ok := tt.AccessByRole(ui.RoleDisclosure, header); !ok || group.Expanded || !tt.HasText("检查结论已追加到审阅记录。") {
		t.Fatal("the folded group lost its completion")
	}
	mustClick(t, tt, header)
	tt.Advance(time.Second)
	if !tt.HasText("追加记录 notes/review.md 已完成") || !tt.HasText("写入授权 notes/review.md 已拒绝") || tt.Timers() != 0 {
		t.Fatal("the approval changed an earlier receipt or kept running after completion")
	}
}

func TestToolCallSummaryPublishesOnlyRecordedChanges(t *testing.T) {
	r := summaryReplay{restart: true}
	reads := 0
	var elapsed ui.Reader[time.Duration]
	var clock toolReplayClock
	tt := newGalleryTester(t, func() {
		item, duration, _ := r.playback(clock.toolFrame(true))
		elapsed = duration
		r.row.liveDetail(func() sessionItem {
			reads++
			return item.Get()
		}, nil)
	}, 460, 280)
	tt.SetLocale("en")
	tt.Frame()
	start, first := elapsed.Peek(), reads
	tt.Advance(4 * time.Second)
	t.Logf("elapsed %v to %v triggered %d extra detail reads", start, elapsed.Peek(), reads-first)
	if elapsed.Peek()-start < 3900*time.Millisecond || reads != first {
		t.Errorf("elapsed %v to %v triggered %d extra detail reads", start, elapsed.Peek(), reads-first)
	}
	if !tt.HasText(strings.Trim(summaryStream.Summary[0], "*")) {
		t.Fatalf("missing first summary part: %v", tt.Texts())
	}
	tt.Advance(1200 * time.Millisecond)
	if reads == first || !tt.HasText(strings.Trim(summaryStream.Summary[1], "*")) {
		t.Fatal("next recorded summary part did not reach the reader")
	}
}

func TestToolCall08RunningThinkingElapsedTicksAndStopsWhenSettled(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ToolCall-08")
	tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if !tt.HasText("18.0s") {
		t.Fatalf("expected running thinking card initial elapsed 18.0s, texts=%v", tt.Texts())
	}

	tt.Advance(3100 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("21.0s") {
		t.Fatalf("running thinking card elapsed did not tick to 21.0s after 3s, texts=%v", tt.Texts())
	}
	// Settled sibling cards stay stationary.
	for _, want := range []string{"0.4s", "1m 24s", "1.2s", "0.3s", "42.0s"} {
		if !tt.HasText(want) {
			t.Fatalf("settled card elapsed %q changed unexpectedly", want)
		}
	}

	// Inactive window pauses the running thinking clock without catch-up.
	tt.SetWindowActive(false)
	tt.Frame()
	tt.Advance(3 * time.Second)
	tt.Frame()
	if tt.Timers() != 0 || !tt.HasText("21.0s") {
		t.Fatalf("inactive window kept running thinking clock active: timers=%d texts=%v", tt.Timers(), tt.Texts())
	}
	tt.SetWindowActive(true)
	tt.Frame()
	if !tt.HasText("21.0s") {
		t.Fatalf("reactivating window caught up paused elapsed time: texts=%v", tt.Texts())
	}

	// Settling the thinking card freezes its elapsed readout and cancels timers.
	mustClick(t, tt, galleryText("zh-Hans", "thinkingDemoFinishTranslation"))
	tt.Frame()
	tt.Advance(3 * time.Second)
	tt.Frame()
	if tt.Timers() != 0 || !tt.HasText("21.0s") {
		t.Fatalf("settled thinking card kept ticking: timers=%d texts=%v", tt.Timers(), tt.Texts())
	}

	// Resetting back to waiting restarts from 18.0s and ticks again.
	mustClick(t, tt, galleryText("zh-Hans", "thinkingDemoResetWaiting"))
	tt.Frame()
	if !tt.HasText("18.0s") {
		t.Fatalf("reset waiting did not restore initial 18.0s: texts=%v", tt.Texts())
	}
	tt.Advance(2100 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("20.0s") {
		t.Fatalf("restarted running thinking card did not tick to 20.0s: texts=%v", tt.Texts())
	}
}
