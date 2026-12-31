package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func questionLabel(key string) string { return galleryText("zh-Hans", key) }

func questionHeader(t *testing.T, tt *ui.Tester, key string) ui.AccessInfo {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleDisclosure && strings.Contains(a.Name, questionLabel(key)) {
			return a
		}
	}
	t.Fatalf("missing disclosure for %s", key)
	return ui.AccessInfo{}
}

func interactiveQuestions(t *testing.T, d *toolCallQuestionStoryDemo) *ui.Tester {
	t.Helper()
	tt := newQuestionStoryTester(t, d, &toolCallIconSettings{}, "zh-Hans", 780, 2800, true, false)
	mustClick(t, tt, questionLabel("callQuestionStoryInteractive"))
	advanceQuestionStory(t, tt, d, qStoryBlockingAtMs)
	mustClick(t, tt, questionLabel("callAskSeriesTeam"))
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !questionHeader(t, tt, "callAskSeriesTeam").Focused {
		t.Error("keyboard answer lost focus")
	}
	advanceQuestionStory(t, tt, d, qStoryQueueAtMs+500)
	return tt
}

func TestToolCallQuestionWriteInFocus(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	tt := interactiveQuestions(t, new(toolCallQuestionStoryDemo))
	light, free, draft := questionLabel("callQuestionStoryInTurnOpt2"), questionLabel("callAskFree"), questionLabel("callAskDraft")
	mustClick(t, tt, light)
	mustClick(t, tt, free)
	if !tt.Focused(draft) {
		t.Error("click missed editor")
	}
	tt.Type("mila")
	tt.Key(0, ui.KeyLeft)
	tt.Type("x")
	tt.Key(0, ui.KeyRight)
	tt.Type("1")
	for _, k := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		mustClick(t, tt, light)
		tt.Key(0, ui.KeyRight)
		if !tt.Focused(free) {
			t.Fatal("navigation left the radio group")
		}
		tt.Key(0, k)
		if !tt.Focused(draft) {
			t.Errorf("%v missed editor", k)
		}
		tt.Type("2")
	}
	tt.Key(0, ui.KeyLeft)
	mustClick(t, tt, free)
	tt.Type("3")
	field, ok := tt.AccessByRole(ui.RoleTextField, draft)
	if !ok || field.Value != "milxa1223" {
		t.Errorf("edited draft = %q", field.Value)
	}
}

func TestToolCallQuestionWriteInActivation(t *testing.T) {
	for name, description := range map[string]string{"chip": "", "card": "Details"} {
		for _, mode := range []string{"finger", "rollover", "held", "click"} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				p := questionPrompt{id: "one", options: []questionOption{{Label: "Preset", Description: description}}, allowWriteIn: true}
				r := questionReplay{phase: questionPending, open: ui.NewSignal(true)}
				m := inventoryMaterial{Summary: "Where", question: &recordedQuestion{prompts: []questionPrompt{p}}}
				tt := newGalleryTester(t, func() {
					ui.Column().Children(func() {
						ui.TextInput(ui.NewSignal("")).Label("Before")
						r.render(80, &m, nil, new(toolReplayClock).toolFrame(true))
					})
				}, 720, 480)
				tt.SetLocale("en")
				free := galleryText("en", "callAskFree")
				switch mode {
				case "finger":
					if err := tt.Focus("Before"); err != nil {
						t.Fatal(err)
					}
					point := questionStoryBounds(t, tt, free).Center()
					tt.FingerDown(point)
					tt.FingerUp(point)
				case "click":
					mustClick(t, tt, free)
				default:
					mustClick(t, tt, "Preset")
					tt.KeyPress(0, ui.KeyRight)
					if !tt.Focused(free) {
						t.Fatal("navigation left radio group")
					}
					if mode == "rollover" {
						tt.Key(0, ui.KeySpace)
						tt.KeyRelease(0, ui.KeyRight)
					} else {
						tt.KeyRelease(0, ui.KeyRight)
						tt.KeyPress(0, ui.KeyEnter)
						tt.KeyRepeat(0, ui.KeyEnter)
						tt.KeyRelease(0, ui.KeyEnter)
					}
				}
				tt.Type("abc")
				tt.Key(0, ui.KeyLeft)
				tt.Type("1")
				if got := r.answer(p).writeIn; got != "ab1c" {
					t.Fatalf("write-in = %q", got)
				}
			})
		}
	}
}

func TestToolCallQuestionResumeFocus(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, mode := range []string{"card", "first", "draft", "chip", "empty"} {
		t.Run(mode, func(t *testing.T) {
			var d toolCallQuestionStoryDemo
			tt := interactiveQuestions(t, &d)
			click := func(key string) { t.Helper(); mustClick(t, tt, questionLabel(key)) }
			topic, want := "callQuestionStoryInTurnTopic", "callQuestionStoryInTurnOpt1"
			switch mode {
			case "card", "first":
				click("callQuestionStoryInTurnOpt2")
				click("callAskSend")
				topic, want = "callQuestionStorySkipTopic", "callQuestionStorySkipOpt1"
				if mode == "card" {
					want = "callQuestionStorySkipOpt2"
					click(want)
				}
			case "chip":
				want = "callQuestionStoryInTurnOpt2"
				click(want)
			case "draft":
				click("callAskFree")
				tt.Type("draft")
				want = "callAskDraft"
			}
			if mode == "card" {
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyEnter)
			} else {
				click("callAskLater")
			}
			h := questionHeader(t, tt, topic)
			if h.Expanded || !h.Focused {
				t.Error("parked disclosure did not take focus")
			}
			tt.ClickAt(h.Bounds.Center())
			tt.Advance(300 * time.Millisecond)
			if mode == "first" || mode == "chip" {
				click("callAskResume")
			} else {
				tt.Key(0, ui.KeyTab)
				if !tt.Focused(questionLabel("callAskResume")) {
					t.Fatal("expected resume button")
				}
				tt.Key(0, ui.KeyEnter)
			}
			if mode == "card" || mode == "first" {
				prompt, ok := tt.AccessNamed(questionLabel("callQuestionStorySkipPrompt"))
				if !ok || prompt.Focusable || prompt.Focused {
					t.Error("resume made the prompt focusable")
				}
				var onGroup bool
				for _, a := range tt.AccessAll() {
					if a.Role == ui.RoleRadioGroup && a.Focused {
						onGroup = true
					}
				}
				if !onGroup {
					t.Fatal("resume missed radio group")
				}
				tt.Key(0, ui.KeyEnter)
				if d.qParkSkip.phase != questionPending {
					t.Fatal("Enter parked question again")
				}
				tt.Key(0, ui.KeyTab)
			}
			if !tt.Focused(questionLabel(want)) {
				t.Errorf("expected focus on %s", want)
			}
			if mode == "draft" {
				tt.Type("!")
				field, _ := tt.AccessByRole(ui.RoleTextField, questionLabel(want))
				if field.Value != "draft!" {
					t.Errorf("resumed draft = %q", field.Value)
				}
			}
		})
	}
}

func TestToolCallQuestionExternalFocus(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	var d toolCallQuestionStoryDemo
	var prefs toolCallIconSettings
	tt := newGalleryTester(t, func() {
		ui.Column().Children(func() {
			ui.TextInput(ui.NewSignal("")).Label("Outside")
			renderToolCallQuestionStory(&d, &prefs, true)
		})
	}, 780, 2600)
	tt.SetLocale("en")
	if err := tt.Focus("Outside"); err != nil {
		t.Fatal(err)
	}
	check := func() {
		t.Helper()
		tt.Frame()
		if !tt.Focused("Outside") {
			t.Fatal("question took external focus")
		}
	}
	for _, at := range []int64{qStorySkipParkMs, qStorySkipResumeMs, qStoryEndMs} {
		advanceQuestionStory(t, tt, &d, at)
		check()
	}
	if d.qQueued.phase != questionDelivered {
		t.Fatal("playback did not finish")
	}
	d.qQueued.reset(questionParked)
	d.qQueued.publish()
	check()
	d.qQueued.phase = questionPending
	d.qQueued.publish()
	check()
	d.qQueued.open.Set(false)
	check()
}

func TestToolCallQuestionSkipKeepsFocus(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	var d toolCallQuestionStoryDemo
	tt := interactiveQuestions(t, &d)
	mustClick(t, tt, questionLabel("callQuestionStorySkipOpt1"))
	for range 3 {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused(questionLabel("callAskSkip")) {
		t.Fatal("missing skip button focus")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyTab)
	if d.qParkSkip.phase != questionSkipped || !questionHeader(t, tt, "callQuestionStoryQueueTopic").Focused {
		t.Fatal("Tab after skipping did not reach the next question")
	}
}

func TestToolCallQuestionDoubleClick(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, action := range []string{"callAskSend", "callAskLater"} {
		t.Run(action, func(t *testing.T) {
			var d toolCallQuestionStoryDemo
			tt := interactiveQuestions(t, &d)
			mustClick(t, tt, questionLabel("callQuestionStorySkipOpt1"))
			if action == "callAskSend" {
				mustClick(t, tt, questionLabel("callAskFree"))
				tt.Type("a\nb\nc\nd")
			}
			p := questionStoryBounds(t, tt, questionLabel(action)).Center()
			tt.ClickAt(p)
			tt.Advance(120 * time.Millisecond)
			if d.qInTurn.phase == questionPending {
				t.Fatal("first click missed")
			}
			tt.ClickCount(p, 2)
			if !questionHeader(t, tt, "callQuestionStoryInTurnTopic").Focused {
				t.Error("second click cleared focus from the answered question")
			}
			first, ok := tt.AccessNamed(questionLabel("callQuestionStorySkipOpt1"))
			if d.qParkSkip.phase != questionPending || !ok || !first.Checked {
				t.Fatalf("second click reached next question at %v, phase=%v, first checked=%v", p, d.qParkSkip.phase, first.Checked)
			}
			mustClick(t, tt, questionLabel("callAskSend"))
			if d.qParkSkip.phase != questionDelivered {
				t.Fatal("fresh click missed next question")
			}
		})
	}
}

func TestToolCallQuestionSkipSeriesFocus(t *testing.T) {
	m := questionStorySkipMaterial("en")
	first := m.question.steps()[0]
	second := first
	second.id, second.text = "second", "Second prompt?"
	m.question.prompts = []questionPrompt{first, second}
	r := questionReplay{phase: questionPending, step: 1, open: ui.NewSignal(true)}
	tt := newGalleryTester(t, func() {
		r.render(80, &m, nil, new(toolReplayClock).toolFrame(true))
	}, 780, 600)
	tt.SetLocale("en")
	if err := tt.Focus(galleryText("en", "callAskSkip")); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.Focused(first.text) {
		t.Error("skip did not return to the first prompt")
	}
	tt.Key(0, ui.KeyTab)
	for _, prompt := range []string{first.text, second.text} {
		tt.ClickAt(questionStoryBounds(t, tt, prompt).Center())
		if tt.Focused(prompt) {
			t.Errorf("click focused read-only prompt %q", prompt)
		}
	}
}
