package gallery

import (
	"strings"
	"testing"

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
