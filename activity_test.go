package mila

import (
	"image"
	"image/color"
	"image/draw"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func activityFixture() (*ActivityState, ActivityOptions) {
	ref := ActivityRef{"session", "turn", "call", "window"}
	s := &ActivityState{Ref: ref, Source: "source/original", Open: true, Detail: ActivityDetail{Result: ActivityText{Label: "结果", Text: strings.Repeat("original\t精确 **raw** \\n\r\n", 60), Coverage: ActivityPartial, Range: "1–60", Saved: "未知"}}}
	return s, ActivityOptions{Ref: ref, Source: s.Source, Name: "same.tool", Title: "原调用", Status: "运行中"}
}
func TestActivityReadIsolation(t *testing.T) {
	s, _ := activityFixture()
	r, ok := s.BeginRead()
	if !ok {
		t.Fatal("no read")
	}
	if _, ok := s.BeginRead(); ok {
		t.Fatal("duplicate")
	}
	for _, bad := range []ActivityRead{{Ref: ActivityRef{"other", "turn", "call", "window"}, Source: r.Source, Generation: r.Generation}, {Ref: ActivityRef{"session", "turn", "call", "other"}, Source: r.Source, Generation: r.Generation}, {Ref: r.Ref, Source: "source/v2", Generation: r.Generation}, {Ref: r.Ref, Source: r.Source, Generation: r.Generation + 1}} {
		if s.Apply(bad, ActivityDetail{Complete: true}, "") {
			t.Fatal("accepted wrong target/window/source/generation")
		}
	}
	original := s.Detail.Result.Text
	if !s.Apply(r, ActivityDetail{}, "failed") || s.Detail.Result.Text != original {
		t.Fatal("failure erased content")
	}
	newer, _ := s.BeginRead()
	if s.Apply(r, ActivityDetail{Complete: true}, "") {
		t.Fatal("late failure request accepted")
	}
	s.Close()
	s.Open = true
	if s.Apply(newer, ActivityDetail{Complete: true}, "") {
		t.Fatal("closed read revived")
	}
	empty, _ := s.BeginRead()
	if !s.Apply(empty, ActivityDetail{Complete: true, Result: ActivityText{Coverage: ActivityEmpty}}, "") || s.Detail.Result.Text != "" || s.Detail.Result.Coverage != ActivityEmpty {
		t.Fatal("empty did not replace")
	}
	if _, ok := s.BeginRead(); ok {
		t.Fatal("complete read repeated")
	}
}
func TestActivityPointerKeyboardScrollAndUpdates(t *testing.T) {
	s, o := activityFixture()
	s.Open = false
	var got []ActivityRead
	o.Read = func(r ActivityRead) { got = append(got, r) }
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(true))
		ui.Column(c).Fill().Children(func() { c.Key(s.Ref); ActivityCard(c, s, o) })
	}, 600, 700)
	if len(got) != 0 {
		t.Fatal("build read")
	}
	if err := tt.Click("原调用"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	if !s.Open {
		t.Fatal("pointer disclosure")
	}
	tt.Key(0, ui.KeySpace)
	tt.Advance(250 * time.Millisecond)
	if s.Open {
		t.Fatal("keyboard disclosure")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(250 * time.Millisecond)
	if !s.Open {
		t.Fatal("keyboard reopen")
	}
	if err := tt.Click("继续读取"); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Ref != s.Ref {
		t.Fatal("original callback")
	}
	if !s.Apply(got[0], ActivityDetail{}, "synthetic read error") {
		t.Fatal("failure rejected")
	}
	tt.Frame()
	if !tt.HasText("original") || !tt.HasText("重试读取") {
		t.Fatal("failed read lost original")
	}
	tt.Scroll(300, 220, 0, 260)
	tt.Frame()
	y := s.readers[2].Raw.Y
	if y <= 0 {
		t.Fatal("local raw scroll did not move")
	}
	s.Detail.Result.Text += "appended\n"
	o.Status = "工具失败"
	tt.Frame()
	if !s.Open || s.readers[2].Raw.Y != y {
		t.Fatal("update reset disclosure/scroll")
	}
	if err := tt.Click("重试读取"); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatal("retry missing")
	}
	if err := tt.Click("原调用"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	if s.Apply(got[1], ActivityDetail{Complete: true}, "") {
		t.Fatal("closed pointer reply")
	}
}
func TestActivityJSONAndNoImplicitMarkdown(t *testing.T) {
	s, o := activityFixture()
	s.Detail = ActivityDetail{Complete: true, Result: ActivityText{Coverage: ActivityComplete, Language: "json", Text: `{"same":1,"same":2,"big":900719925474099312345,"n":1.23000,"x":"\n"}`}}
	tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(Theme(false)); ActivityCard(c, s, o) }, 600, 650)
	if err := tt.Click("格式化 · 结果"); err != nil {
		t.Fatal(err)
	}
	if !s.readers[2].Formatted || !tt.HasText("900719925474099312345") || !tt.HasText("1.23000") {
		t.Fatal("lossy JSON")
	}
	original := s.Detail.Result.Text
	s.Detail.Result.Coverage = ActivityPartial
	tt.Frame()
	if tt.HasText("格式化 · 结果") || s.Detail.Result.Text != original {
		t.Fatal("partial formatted")
	}
	s.Detail.Result = ActivityText{Coverage: ActivityComplete, Text: "**literal**\r\n\\n\t"}
	tt.Frame()
	if !tt.HasText("**literal**") || s.readers[2].ready {
		t.Fatal("arbitrary output became Markdown")
	}
}

func TestActivityDeclaredCodeSummaryAndMedia(t *testing.T) {
	s, o := activityFixture()
	s.Detail = ActivityDetail{Complete: true, Result: ActivityText{Coverage: ActivityComplete, Language: "go", Text: "package sample\n// original\n"}, Media: []MediaItem{{Ref: MediaRef{Window: s.Ref.Window, Target: s.Ref.Call, Message: s.Ref.Turn, Position: "media-0"}, Name: "supplied.txt", Detail: "caller provided", Availability: MediaReady}}}
	tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(Theme(true)); ActivityCard(c, s, o) }, 600, 850)
	if err := tt.Click("格式化 · 结果"); err != nil {
		t.Fatal(err)
	}
	if s.readers[2].Code.Buffer.Language() == nil || !tt.HasText("supplied.txt") {
		t.Fatal("declared code/media missing")
	}
	s.Detail.Result.Text += "// update\n"
	o.Status = "已完成"
	tt.Frame()
	if !s.readers[2].Formatted || !strings.HasSuffix(s.readers[2].Code.Buffer.String(), "// update\n") {
		t.Fatal("code update reset mode or source")
	}
	s.Close()
	s.Open = true
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	if !s.readers[2].Formatted {
		t.Fatal("reopen reset mode")
	}
	o.PublicSummary = true
	s.Detail = ActivityDetail{Complete: true, Summary: ActivityText{Coverage: ActivityEmpty}}
	tt.Frame()
	if !tt.HasText("明确为空") || tt.HasText("// update") {
		t.Fatal("empty summary fabricated text")
	}
}

func TestActivityOrderedTextAndRepeatedMedia(t *testing.T) {
	s, o := activityFixture()
	img := image.NewRGBA(image.Rect(0, 0, 24, 24))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{217, 119, 87, 255}), image.Point{}, draw.Src)
	first := MediaItem{Ref: MediaRef{Window: s.Ref.Window, Target: s.Ref.Call, Message: s.Ref.Turn, Position: "first"}, Name: "same.png", Source: "原位置一", Picture: ui.NewBitmap(img)}
	repeat := first
	repeat.Ref.Position, repeat.Source = "repeat", "原位置二"
	s.Detail = ActivityDetail{
		Complete: true, Result: ActivityText{Coverage: ActivityComplete, Text: "STALE-SIMPLE-FIELD"},
		Parts: []ActivityPart{
			{ID: "before", Text: ActivityText{Label: "前段", Text: "BEFORE-original", Coverage: ActivityComplete}},
			{ID: "first", Media: &first},
			{ID: "after", Text: ActivityText{Label: "后段", Text: `{"marker":"AFTER-original"}`, Language: "json", Coverage: ActivityComplete}},
			{ID: "repeat", Media: &repeat},
			{ID: "end", Text: ActivityText{Label: "末段", Text: "END-original", Coverage: ActivityComplete}},
		},
	}
	tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(Theme(false)); ActivityCard(c, s, o) }, 700, 1500)
	previousY := float32(-1)
	for _, label := range []string{"BEFORE-original", "原位置一", `{"marker":"AFTER-original"}`, "原位置二", "END-original"} {
		box, ok := tt.Find(label)
		if !ok || box.Y <= previousY {
			t.Fatalf("original text/media order lost at %q: %+v", label, box)
		}
		previousY = box.Y
	}
	if tt.HasText("STALE-SIMPLE-FIELD") {
		t.Fatal("ordered content also rendered stale simple fields")
	}
	if err := tt.Click("格式化 · 后段"); err != nil {
		t.Fatal(err)
	}
	reader := s.partReaders["after"]
	s.Detail.Parts = append([]ActivityPart{{ID: "intro", Text: ActivityText{Text: "new original prefix", Coverage: ActivityComplete}}}, s.Detail.Parts...)
	tt.Frame()
	if s.partReaders["after"] != reader || !reader.Formatted {
		t.Fatal("inserted source part reset another part's reader")
	}
	s.Detail.Parts = []ActivityPart{}
	tt.Frame()
	if tt.HasText("BEFORE-original") || tt.HasText("原位置一") || tt.HasText("STALE-SIMPLE-FIELD") {
		t.Fatal("explicit empty ordered content revived old fields")
	}
	s.Detail.Complete = false
	o.Read = func(ActivityRead) {}
	tt.Frame()
	if !tt.HasText("读取详情") || tt.HasText("继续读取") {
		t.Fatal("ordered empty content reused stale simple-field coverage")
	}
}

func TestActivityNewBodyRetainsOriginalCardAndReaders(t *testing.T) {
	s, o := activityFixture()
	s.Detail.Parameters = ActivityText{Language: "json", Text: `{"version":1}`, Coverage: ActivityComplete}
	var reads []ActivityRead
	o.Read = func(r ActivityRead) { reads = append(reads, r) }
	var output ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(false))
		ActivityCard(c, s, o)
		output = s.readers[2].Raw.Handle.Bounds(c)
	}, 700, 1000)
	if err := tt.Click("格式化 · 参数"); err != nil {
		t.Fatal(err)
	}
	tt.Scroll(output.X+output.W/2, output.Y+output.H/2, 0, 120)
	tt.Frame()
	y := s.readers[2].Raw.Y
	if y <= 0 {
		t.Fatal("reader did not scroll")
	}
	old, ok := s.BeginRead()
	if !ok {
		t.Fatal("cannot start old read")
	}
	s.InvalidateRead()
	if s.Apply(old, ActivityDetail{Complete: true}, "") {
		t.Fatal("obsolete body read accepted")
	}
	tt.Frame()
	if !s.Open || !s.readers[1].Formatted || s.readers[2].Raw.Y != y {
		t.Fatal("revision reset original presentation")
	}
	if err := tt.Click("继续读取"); err != nil {
		t.Fatal(err)
	}
	if len(reads) != 1 || reads[0].Generation == old.Generation {
		t.Fatal("new read reused obsolete request")
	}
	updated := s.Detail
	updated.Parameters.Text = `{"version":2}`
	updated.Result.Text += "\nNEW-BODY-TAIL"
	updated.Result.Coverage = ActivityComplete
	updated.Complete = true
	if !s.Apply(reads[0], updated, "") {
		t.Fatal("new body rejected")
	}
	tt.Frame()
	if !s.Open || !s.readers[1].Formatted || s.readers[2].Raw.Y != y || !tt.HasText("NEW-BODY-TAIL") {
		t.Fatal("replacement body remounted or lost the reader")
	}
}

func TestActivityJSONReplacementAndAvailability(t *testing.T) {
	s, o := activityFixture()
	s.Detail = ActivityDetail{Complete: true, Result: ActivityText{Coverage: ActivityComplete, Language: "json", Text: `{"n":111111111111111111111,"x":1,"x":2}`}}
	tt := ui.NewTester(func(c *ui.Context) { ActivityCard(c, s, o) }, 600, 700)
	if err := tt.Click("格式化 · 结果"); err != nil {
		t.Fatal(err)
	}
	s.Detail.Result.Text = `{"n":222222222222222222222,"x":3,"x":4}`
	tt.Frame()
	if !tt.HasText("222222222222222222222") || tt.HasText("111111111111111111111") {
		t.Fatal("same reader displayed an obsolete JSON transformation")
	}
	s.Detail.Result.Text = "BROKEN-NEW-SOURCE"
	tt.Frame()
	if !tt.HasText("BROKEN-NEW-SOURCE") || tt.HasText("格式化 · 结果") || tt.HasText("222222222222222222222") {
		t.Fatal("invalid replacement failed to return to its exact raw source")
	}
	s.Detail.Result.Text = `{"fresh":123.45000}`
	tt.Frame()
	if !tt.HasText("123.45000") || !s.readers[2].Formatted {
		t.Fatal("valid replacement lost exact bytes or retained format preference")
	}
	for _, coverage := range []ActivityCoverage{ActivityPartial, ActivityMissing, ActivityEmpty} {
		s.Detail.Result.Coverage = coverage
		tt.Frame()
		if s.readers[2].json.source != "" || tt.HasText("格式化 · 结果") {
			t.Fatal("unavailable/partial JSON retained a complete-source presentation")
		}
	}
}

func TestActivityForgetOnlyPermanentlyRemovedParts(t *testing.T) {
	s, o := activityFixture()
	s.Detail = ActivityDetail{Complete: true, Parts: []ActivityPart{
		{ID: "removed", Text: ActivityText{Label: "旧段", Text: `{"old":1}`, Language: "json", Coverage: ActivityComplete}},
		{ID: "retained", Text: ActivityText{Text: "Current original part", Coverage: ActivityComplete}},
	}}
	tt := ui.NewTester(func(c *ui.Context) { ActivityCard(c, s, o) }, 600, 900)
	if err := tt.Click("格式化 · 旧段"); err != nil {
		t.Fatal(err)
	}
	removed, retained := s.partReaders["removed"], s.partReaders["retained"]
	s.Close()
	s.Open = true
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	if s.partReaders["removed"] != removed || !removed.Formatted {
		t.Fatal("temporary closing discarded reading state")
	}
	s.Detail.Parts = s.Detail.Parts[1:]
	tt.Frame()
	if len(s.partReaders) != 2 {
		t.Fatal("a partial/changed reading window implicitly discarded a reader")
	}
	s.ForgetParts("removed", "retained", "unknown")
	tt.Frame()
	if len(s.partReaders) != 1 || s.partReaders["retained"] != retained || !tt.HasText("Current original part") || tt.HasText(`"old"`) {
		t.Fatal("permanent removal cleared an active neighbor or retained the old reader")
	}
}
