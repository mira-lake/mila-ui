package gallery

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func questionStoryBounds(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	n, ok := tt.AccessNamed(name)
	if !ok || n.Bounds.Empty() {
		t.Fatalf("missing %q", name)
	}
	return n.Bounds
}

func TestToolCallQuestionStoryAnswerTargets(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, tc := range []struct {
		locale             string
		width              int
		separated, reduced bool
	}{
		{"en", 860, true, false},
		{"en", 640, false, false},
		{"en", 540, false, false},
		{"zh-Hans", 740, false, true},
	} {
		t.Run(fmt.Sprintf("%s/%d", tc.locale, tc.width), func(t *testing.T) {
			var d toolCallQuestionStoryDemo
			var prefs toolCallIconSettings
			tt := newQuestionStoryTester(t, &d, &prefs, tc.locale, tc.width, 2400, false, tc.reduced)
			text := func(k string) string { return galleryText(tc.locale, k) }
			click := func(k string) { t.Helper(); mustClick(t, tt, text(k)) }
			bounds := func(k string) ui.Rect { t.Helper(); return questionStoryBounds(t, tt, text(k)) }
			if tc.separated {
				click("callStyleSoft")
				click("callStyleSeparated")
			}
			click("callQuestionStoryInteractive")
			start := func() {
				t.Helper()
				advanceQuestionStory(t, tt, &d, qStoryBlockingAtMs)
				click("callAskSeriesTeam")
				click("callAskSend")
				advanceQuestionStory(t, tt, &d, qStoryInTurnAtMs+500)
				if !d.verifyGroup.Open() || d.qInTurn.phase != questionPending {
					t.Fatal("expected the verification row above the pending question")
				}
			}
			start()
			free := bounds("callAskFree")
			later := bounds("callAskLater")
			replay := bounds("callStoryReplay")
			// Aim near the end of the chip, where a moving footer can intercept the click.
			point := free.Center()
			point.X += free.W / 3
			tt.MoveTo(point)
			openDraft := func() {
				t.Helper()
				tt.ClickAt(point)
				if _, ok := tt.AccessByRole(ui.RoleTextField, text("callAskDraft")); !ok || d.qInTurn.phase != questionPending {
					t.Fatalf("click at %v at %dms did not open editor, phase=%v", point, d.elapsed, d.qInTurn.phase)
				}
			}
			check := func() {
				t.Helper()
				for key, want := range map[string]ui.Rect{"callAskFree": free, "callAskLater": later} {
					got := bounds(key)
					if math.Abs(float64(got.Y-want.Y)) > .5 || got.X != want.X {
						t.Errorf("%s moved at %dms: got %v, want %v", key, d.elapsed, got, want)
					}
				}
			}
			if err := tt.Focus(text("callStoryPause")); err != nil {
				t.Fatal(err)
			}
			advanceQuestionStory(t, tt, &d, qStorySkipAtMs+500)
			if !d.verifyGroup.Open() || d.optionalPendingCount() != 2 {
				t.Fatal("expected the second question before the automatic fold")
			}
			check()
			advanceQuestionStory(t, tt, &d, qStoryProse3Ms-200)
			check()
			if !tt.Focused(text("callStoryPause")) {
				t.Fatal("a changing question count replaced the focused playback action")
			}
			advanceQuestionStory(t, tt, &d, qStoryProse3Ms)
			if d.verifyGroup.Open() || !d.playing {
				t.Fatal("verification did not auto-fold during playback")
			}
			tt.Advance(40 * time.Millisecond)
			check()
			openDraft()
			if !tt.Focused(text("callAskDraft")) {
				t.Fatal("write-in activation did not reach the editor")
			}
			tt.Type("Dark")
			advanceQuestionStory(t, tt, &d, qStoryQueueAtMs+200)
			if !tt.Focused(text("callAskDraft")) {
				t.Fatal("draft lost focus as more questions arrived")
			}
			tt.Type(" and OLED")
			click("callAskSend")
			if d.qInTurn.phase != questionDelivered || d.qInTurn.submitted["inturn"].writeIn != "Dark and OLED" {
				t.Fatalf("write-in was not delivered: %+v", d.qInTurn.submitted)
			}

			click("callStoryReplay")
			start()
			advanceQuestionStory(t, tt, &d, qStoryProse3Ms+500)
			check()
			click("callStoryPause")
			check()
			click("callStoryResume")
			tt.MoveTo(point)
			advanceQuestionStory(t, tt, &d, qStoryTurn1EndMs-300)
			check()
			advanceQuestionStory(t, tt, &d, qStoryTurn1EndMs)
			if d.playing || !tt.HasText(text("callStoryReplayLive")) {
				t.Fatal("missing completed playback controls")
			}
			check()
			if live := bounds("callStoryReplayLive"); live != replay {
				t.Errorf("replay action moved at completion: got %v, want %v", live, replay)
			}
			openDraft()
			click("callAskLater")
			if d.qInTurn.phase != questionParked {
				t.Fatalf("explicit defer did not park question: %v", d.qInTurn.phase)
			}
		})
	}
}

func TestToolCallQuestionStoryPlaybackLayout(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	// Straddle the playback wrap in the normal gallery harness. Also constrain
	// just the component in a desktop window, where the actions can wrap too.
	for _, tc := range []struct {
		width          int
		panel, wrapped bool
	}{
		{600, false, false}, {599, false, true},
		{356, true, true}, {340, true, true}, {320, true, true},
	} {
		t.Run(fmt.Sprint(tc.width), func(t *testing.T) {
			var d toolCallQuestionStoryDemo
			var tt *ui.Tester
			if !tc.panel {
				tt = newQuestionStoryTester(t, &d, nil, "en", tc.width, 2400, false, false)
			} else {
				tt = newGalleryTester(t, func() {
					p := theme.Theme(false)
					p.Font = galleryfont.Family
					ui.Current().SetTheme(p)
					ui.Column().Style(style.Width(float32(tc.width)), style.Height(style.Fill)).Children(func() {
						renderToolCallQuestionStory(&d, nil, true)
					})
				}, 900, 2400, ui.TesterOptions{})
				tt.SetLocale("en")
			}
			text := func(k string) string { return galleryText("en", k) }
			click := func(k string) { t.Helper(); mustClick(t, tt, text(k)) }
			bounds := func(k string) ui.Rect { t.Helper(); return questionStoryBounds(t, tt, text(k)) }
			click("callQuestionStoryInteractive")
			lead, replay := bounds("callQuestionStoryUserTurn1"), bounds("callStoryReplay")
			pause := bounds("callStoryPause")
			if (pause.Y < replay.Y) != tc.wrapped {
				t.Fatalf("unexpected playback rows: pause %v, replay %v", pause, replay)
			}
			check := func() {
				t.Helper()
				if y := bounds("callQuestionStoryUserTurn1").Y; math.Abs(float64(y-lead.Y)) > .5 {
					t.Errorf("story moved from %.1f to %.1f at %dms", lead.Y, y, d.elapsed)
				}
				if got := bounds("callStoryReplay"); got != replay || bounds("callStorySkipToEnd").Y != replay.Y {
					t.Fatalf("playback actions moved at %dms: replay %v, want %v", d.elapsed, got, replay)
				}
			}
			advanceQuestionStory(t, tt, &d, qStoryBlockingAtMs)
			if wait := bounds("callStoryAwaitingInput"); wait.Center().Y != pause.Center().Y {
				t.Fatalf("waiting indicator %v left the playback row %v", wait, pause)
			}
			check()
			click("callAskSeriesTeam")
			click("callAskSend")
			advanceQuestionStory(t, tt, &d, qStoryInTurnAtMs+500)
			p := bounds("callAskFree").Center()
			count := bounds("callQuestionStoryRunningOptionalOne")
			check()
			tt.ClickAt(pause.Center())
			if !d.paused || !tt.Focused(text("callStoryResume")) {
				t.Fatal("pause did not keep focus on resume")
			}
			check()
			tt.ClickAt(pause.Center())
			for i, at := range []int64{qStorySkipAtMs, qStoryQueueAtMs} {
				advanceQuestionStory(t, tt, &d, at+500)
				label := galleryText("en", "callQuestionStoryRunningOptionalMany", map[string]any{"count": 2 + i})
				if n, ok := tt.AccessNamed(label); !ok || n.Bounds.H != count.H || !tt.Focused(text("callStoryPause")) {
					t.Fatalf("count %q changed row height or focus: %v, first %v", label, n.Bounds, count)
				}
				check()
			}
			advanceQuestionStory(t, tt, &d, qStoryTurn1EndMs)
			if bounds("callStoryReplayLive") != replay || math.Abs(float64(bounds("callAskFree").Center().Y-p.Y)) > .5 {
				t.Fatal("completion moved replay or the write-in choice")
			}
			tt.ClickAt(p)
			if _, ok := tt.AccessByRole(ui.RoleTextField, text("callAskDraft")); !ok {
				t.Fatal("missed write-in after replay")
			}
		})
	}
}

func TestToolCallQuestionStoryDisclosureLayout(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, tc := range []struct {
		name   string
		row    int
		reopen bool
	}{
		{"reopen", -1, true},
		{"read command", qStoryVerifyRow, false},
		{"read first file", 0, false},
		{"read second file", 1, false},
		{"resize", -1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d toolCallQuestionStoryDemo
			const width = 628
			tt := newQuestionStoryTester(t, &d, nil, "en", width, 2400, false, false)
			text := func(k string) string { return galleryText("en", k) }
			disclosure := func(label string, index int) ui.Rect {
				t.Helper()
				for _, n := range tt.AccessAll() {
					if n.Role == ui.RoleDisclosure && strings.Contains(n.Name, label) {
						if index == 0 && !n.Bounds.Empty() {
							return n.Bounds
						}
						index--
					}
				}
				t.Fatalf("missing disclosure %q at %dms", label, d.elapsed)
				return ui.Rect{}
			}
			group := func(count int) ui.Rect {
				return disclosure(galleryText("en", "callGroupCount", map[string]any{"count": count}), 0)
			}
			toggle := func(r ui.Rect) {
				tt.ClickAt(r.Center())
				tt.Advance(500 * time.Millisecond)
			}
			write := func() ui.Rect { return questionStoryBounds(t, tt, text("callAskFree")) }
			mustClick(t, tt, text("callQuestionStoryInteractive"))
			advanceQuestionStory(t, tt, &d, qStoryBlockingAtMs)
			mustClick(t, tt, text("callAskSeriesTeam"))
			mustClick(t, tt, text("callAskSend"))
			advanceQuestionStory(t, tt, &d, qStoryInTurnAtMs+500)
			if !d.verifyGroup.Open() || d.optionalPendingCount() != 1 {
				t.Fatal("expected verification above the first optional question")
			}

			row := tc.row
			if row >= 0 && row != qStoryVerifyRow {
				toggle(group(2))
				if !d.prepGroup.Open() {
					t.Fatal("preparation group did not open")
				}
			}
			head, free := group(1), write()
			closedY := float32(0)
			if tc.reopen {
				toggle(head)
				closedY = write().Y
				if d.verifyGroup.Open() || closedY >= free.Y {
					t.Fatal("first manual fold did not close up")
				}
				advanceQuestionStory(t, tt, &d, qStorySkipAtMs+500)
				if d.optionalPendingCount() != 2 {
					t.Fatal("missing second optional question")
				}
				toggle(group(1))
			}
			reader := func() ui.Rect {
				if row == qStoryVerifyRow {
					return disclosure(text("callCommand"), 0)
				}
				return disclosure(text("callTraceRead"), row)
			}
			if row >= 0 {
				toggle(reader())
				if !d.rowOpen[row].Peek() || write().Y <= free.Y {
					t.Fatal("reading did not expand the child")
				}
			}
			advanceQuestionStory(t, tt, &d, qStorySkipAtMs+500)
			if !d.verifyGroup.Open() || d.elapsed >= qStoryProse3Ms {
				t.Fatal("verification was not open before following prose")
			}
			point := write().Center()
			advanceQuestionStory(t, tt, &d, qStoryQueueAtMs+500)
			protected := tc.reopen || row == qStoryVerifyRow
			if d.optionalPendingCount() != 3 || d.verifyGroup.Open() != protected || row >= 0 && !d.rowOpen[row].Peek() {
				t.Fatalf("wrong disclosures after following prose: verification open=%v, pending=%d", d.verifyGroup.Open(), d.optionalPendingCount())
			}
			if math.Abs(float64(write().Center().Y-point.Y)) > .5 {
				t.Fatalf("write-in moved through automatic fold from %v to %v", point, write())
			}
			if row >= 0 {
				toggle(reader())
				if d.rowOpen[row].Peek() {
					t.Fatal("child stayed open")
				}
			}
			switch {
			case protected:
				advanceQuestionStory(t, tt, &d, qStoryTurn1EndMs)
				if d.playing || !d.verifyGroup.Open() {
					t.Fatal("expected protected group at playback end")
				}
				toggle(group(1))
			case row < 0:
				// Return to the same width to compare the natural layout.
				tt.Resize(width+100, 2400)
				tt.Frame()
				if group(1).W <= head.W {
					t.Fatal("width did not change")
				}
				tt.Resize(width, 2400)
				tt.Frame()
			}
			got, target := group(1), write()
			if d.verifyGroup.Open() || math.Abs(float64(got.Y-head.Y)) > .5 || target.Y >= free.Y {
				t.Errorf("disclosure left room above the answer: header %v -> %v, write-in %v -> %v", head, got, free, target)
			}
			if tc.reopen && math.Abs(float64(target.Y-closedY)) > .5 {
				t.Errorf("manual folds placed the write-in choice at %.1f and %.1f", closedY, target.Y)
			}
			tt.ClickAt(target.Center())
			if _, ok := tt.AccessByRole(ui.RoleTextField, text("callAskDraft")); !ok {
				t.Fatal("could not write after reflow")
			}
		})
	}
}

func TestToolCallQuestionWriteInVisibleOnFocus(t *testing.T) {
	m := questionStoryInTurnMaterial("en")
	r := questionReplay{phase: questionPending, open: ui.NewSignal(true)}
	var scroll ui.Element
	tt := newGalleryTester(t, func() {
		scroll = ui.ScrollView().Style(style.Size(style.Fill))
		scroll.Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Padding(160, 0, 0, 0)).Children(func() {
				r.render(80, &m, nil, new(toolReplayClock).toolFrame(true))
			})
		})
	}, 740, 300)
	tt.SetLocale("en")
	mustClick(t, tt, galleryText("en", "callAskFree"))
	tt.Frame()
	field, ok := tt.AccessByRole(ui.RoleTextField, galleryText("en", "callAskDraft"))
	if !ok || !field.Focused || field.UnclippedBounds.Y+field.UnclippedBounds.H > 300 {
		t.Fatalf("focused editor not fully visible: %v", field.UnclippedBounds)
	}

	tt.Type("one\ntwo\nthree\nfour")
	tt.Key(0, ui.KeyTab)
	scroll.ScrollTo(0, 14)
	tt.Frame()
	field, _ = tt.AccessByRole(ui.RoleTextField, galleryText("en", "callAskDraft"))
	b := field.UnclippedBounds
	if field.Focused || b.Y+24 > 300 || b.Y+b.H <= 300 {
		t.Fatalf("expected partially visible unfocused field, got %v", b)
	}
	tt.ClickAt(ui.Point{X: b.X + 14, Y: b.Y + 16})
	tt.Type("X")
	field, _ = tt.AccessByRole(ui.RoleTextField, galleryText("en", "callAskDraft"))
	if !strings.HasSuffix(field.Value, "\ntwo\nthree\nfour") || !strings.Contains(field.Value, "X") {
		t.Fatalf("click missed the first line: %q", field.Value)
	}
}
