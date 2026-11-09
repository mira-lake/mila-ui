package mila

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

// QuestionRef identifies a definition in its original session and window
// incarnation. Change Version when any question or option meaning changes.
type QuestionRef struct{ Session, Request, Version, Window string }

// QuestionOption has a stable ID independent of its visible label.
type QuestionOption struct{ ID, Label, Detail string }

// Question defines one native question. Multiple permits several option IDs;
// AllowText permits an independent free answer alongside any selected options.
type Question struct {
	ID, Title, Description      string
	Options                     []QuestionOption
	Multiple, AllowText, Secret bool
}

// QuestionValue is a current answer, not a delivery or completion receipt.
type QuestionValue struct {
	Selected []string
	Text     string
}

// QuestionDraft is initialized explicitly outside rendering and retained per
// Ref, including while hidden. Never reuse it for a changed definition version.
type QuestionDraft struct {
	Ref    QuestionRef
	Values map[string]*QuestionValue
}

// NewQuestionDraft creates empty values without preselecting any option.
func NewQuestionDraft(ref QuestionRef, questions []Question) QuestionDraft {
	d := QuestionDraft{Ref: ref, Values: make(map[string]*QuestionValue)}
	for _, q := range questions {
		d.Values[q.ID] = &QuestionValue{}
	}
	return d
}

// QuestionStatus distinguishes authoritative lifecycle facts.
type QuestionStatus int

const (
	QuestionWaiting QuestionStatus = iota
	QuestionAnswering
	QuestionResolved
	QuestionInvalid
	QuestionUnknown
)

// QuestionIntent distinguishes answering now from explicitly sending later.
type QuestionIntent int

const (
	QuestionAnswer QuestionIntent = iota
	QuestionLater
)

// QuestionSnapshot is a detached value snapshot. Action is local identity;
// callers map it to their durable intent identity and preserve that on retry.
type QuestionSnapshot struct {
	Ref    QuestionRef
	Action uint64
	Intent QuestionIntent
	Values map[string]QuestionValue
}

func questionClone(values map[string]QuestionValue) map[string]QuestionValue {
	out := make(map[string]QuestionValue, len(values))
	for k, v := range values {
		v.Selected = slices.Clone(v.Selected)
		out[k] = v
	}
	return out
}
func questionSnapshot(s QuestionSnapshot) QuestionSnapshot {
	s.Values = questionClone(s.Values)
	return s
}

// QuestionResult is caller evidence. Failed keeps the draft and must use
// Waiting; Retryable explicitly enables resending the same intent snapshot.
// Answers contains actual historical answers only; an absent key is unknown.
type QuestionResult struct {
	Status            QuestionStatus
	Detail            string
	Failed, Retryable bool
	Answers           map[string]QuestionValue
}

// QuestionState holds only local submission identity and provided results.
// Initialize Ref explicitly; retain this object per original request/window.
// Publish asynchronous results on the owning UI thread.
type QuestionState struct {
	Ref    QuestionRef
	Result QuestionResult
	serial uint64
	sent   QuestionSnapshot
}

// Begin captures an independent answer. No editing or rendering calls it.
func (s *QuestionState) Begin(d QuestionDraft, intent QuestionIntent) (QuestionSnapshot, bool) {
	if d.Ref != s.Ref || s.Result.Status != QuestionWaiting || s.Result.Failed {
		return QuestionSnapshot{}, false
	}
	s.serial++
	values := make(map[string]QuestionValue, len(d.Values))
	for k, v := range d.Values {
		if v != nil {
			values[k] = *v
		}
	}
	s.sent = questionSnapshot(QuestionSnapshot{Ref: s.Ref, Action: s.serial, Intent: intent, Values: values})
	s.Result = QuestionResult{Status: QuestionAnswering}
	return questionSnapshot(s.sent), true
}

// Retry returns the original intent and values, even if the current draft was
// edited. The caller is responsible for authorizing the retry against reality.
func (s *QuestionState) Retry() (QuestionSnapshot, bool) {
	if !s.Result.Failed || !s.Result.Retryable || s.Result.Status != QuestionWaiting || s.sent.Action == 0 {
		return QuestionSnapshot{}, false
	}
	s.Result = QuestionResult{Status: QuestionAnswering}
	return questionSnapshot(s.sent), true
}

// Pending returns a detached original operation for reconciliation.
func (s *QuestionState) Pending() QuestionSnapshot { return questionSnapshot(s.sent) }

// Accept rejects obsolete original requests, windows and action numbers. It
// never writes the current draft. Invalid and resolved are terminal locally.
// Unsolicited lifecycle changes belong to the caller's original-Ref model.
func (s *QuestionState) Accept(sent QuestionSnapshot, result QuestionResult) bool {
	if sent.Ref != s.Ref || sent.Ref != s.sent.Ref || sent.Action == 0 || sent.Action != s.sent.Action || sent.Intent != s.sent.Intent || s.Result.Status == QuestionResolved || s.Result.Status == QuestionInvalid {
		return false
	}
	if result.Status < QuestionWaiting || result.Status > QuestionUnknown || result.Failed && result.Status != QuestionWaiting {
		return false
	}
	result.Answers = questionClone(result.Answers)
	s.Result = result
	return true
}

// QuestionCardOptions contains caller copy, validation and actual capabilities.
// Nil callbacks hide unsupported intents. CanAnswer/CanLater must reflect the
// real original question's availability. Errors are keyed by question ID.
type QuestionCardOptions struct {
	Ref                        QuestionRef
	Title, Source, Description string
	Async                      bool
	Questions                  []Question
	CanAnswer, CanLater        bool
	Unavailable                string
	Errors                     map[string]string
	Answer, Later              func(QuestionSnapshot)
	Check                      func(QuestionRef, QuestionSnapshot)
	Locate                     func(QuestionRef)
}

// QuestionCard composes native choices/fields and shared surfaces. It never
// initializes or resets a draft, routes a message, or guesses a live round.
// Key the containing subtree by Ref and retain it when temporarily hidden.
func QuestionCard(c *ui.Context, draft *QuestionDraft, state *QuestionState, o QuestionCardOptions) ui.Element {
	matched := draft.Ref == o.Ref && state.Ref == o.Ref
	editable := matched && state.Result.Status == QuestionWaiting
	return ui.Column(c).Padding(20).Gap(SpaceControl).Radius(RadiusPanel).Background(c.Theme().Surface).Children(func() {
		ui.Text(c, o.Title).FontSize(FontSection).FontWeight(600)
		ui.Text(c, o.Source).Selectable().FontSize(FontCaption).TextColor(c.Theme().TextMuted)
		if o.Description != "" {
			ui.Text(c, o.Description).LineHeight(1.55)
		}
		mode := "同步问题 · 等待你的明确回答"
		if o.Async {
			mode = "异步问题 · 可稍后回答，工作可以继续"
		}
		ui.Text(c, mode).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
		labels := []string{"待回答", "正在处理回答 · 尚未确认完成", "已回答 · 历史记录", "问题已失效 · 不再回答", "结果未知 · 请核对原请求"}
		status := state.Result.Status
		text := "状态未知 · 请核对原请求"
		if status >= QuestionWaiting && status <= QuestionUnknown {
			text = labels[status]
		}
		ui.Text(c, text).FontWeight(500).Role(ui.RoleStatus)
		if !matched {
			ui.Text(c, "问题定义或窗口不匹配，请核对原请求").TextColor(c.Theme().Danger)
		}
		composing := false
		for _, q := range o.Questions {
			c.Key(q.ID)
			ui.Column(c).Gap(SpaceInline).Children(func() {
				ui.Text(c, q.Title).FontWeight(500).LineHeight(1.55)
				if q.Description != "" {
					ui.Text(c, q.Description).TextColor(c.Theme().TextMuted).LineHeight(1.55)
				}
				v := draft.Values[q.ID]
				if v == nil || !matched {
					ui.Text(c, "未初始化此题答稿")
					return
				}
				// Historical choices remain visible independently of the current draft.
				if status == QuestionResolved || status == QuestionInvalid || status == QuestionUnknown {
					for _, opt := range q.Options {
						label := opt.Label
						if opt.Detail != "" {
							label += " · " + opt.Detail
						}
						ui.Text(c, label).LineHeight(1.55).TextColor(c.Theme().TextMuted)
					}
					value, known := state.Result.Answers[q.ID]
					if status != QuestionResolved {
						value = *v
						known = true
					}
					answer := "未提供"
					if known {
						parts := []string{}
						for _, id := range value.Selected {
							label := "未知选项（" + id + "）"
							for _, opt := range q.Options {
								if opt.ID == id {
									label = opt.Label
									break
								}
							}
							parts = append(parts, label)
						}
						if value.Text != "" {
							parts = append(parts, value.Text)
						}
						answer = strings.Join(parts, "；")
						if answer == "" {
							answer = "（空答案）"
						}
						if q.Secret {
							answer = "••••••"
						}
					}
					prefix := "实际答案："
					if status != QuestionResolved {
						prefix = "保留答稿："
					}
					ui.Text(c, prefix+answer).Selectable().LineHeight(1.55)
				} else {
					ui.Column(c).Disabled(!editable).Gap(SpaceInline).Children(func() {
						if q.Multiple {
							ui.Column(c).Gap(SpaceInline).Role(ui.RoleGroup).Label(q.Title).Children(func() {
								for _, opt := range q.Options {
									selected := slices.Contains(v.Selected, opt.ID)
									c.Key(opt.ID)
									ui.Checkbox(c, &selected, opt.Label).OnClick(func() {
										if selected {
											if !slices.Contains(v.Selected, opt.ID) {
												v.Selected = append(v.Selected, opt.ID)
											}
										} else {
											v.Selected = slices.DeleteFunc(v.Selected, func(id string) bool { return id == opt.ID })
										}
									})
									if opt.Detail != "" {
										ui.Text(c, opt.Detail).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
									}
								}
							})
						} else if len(q.Options) > 0 {
							selected := ""
							if len(v.Selected) > 0 {
								selected = v.Selected[0]
							}
							ui.RadioGroup(c, func() {
								for _, opt := range q.Options {
									c.Key(opt.ID)
									ui.Radio(c, &selected, opt.ID, opt.Label).OnClick(func() { v.Selected = []string{selected} })
									if opt.Detail != "" {
										ui.Text(c, opt.Detail).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
									}
								}
							}).Label(q.Title).OnChange(func() {
								if selected != "" {
									v.Selected = []string{selected}
								}
							})
						}
						if q.AllowText {
							c.Key("text-row")
							SettingRow(c, FieldOptions{Label: q.Title + " · 自填", Stacked: true}, func() ui.Element {
								c.Key("text")
								in := StyleInput(c, ui.TextInput(c, &v.Text)).ReadOnly(!editable)
								if q.Secret {
									in.Password()
								}
								composing = composing || in.Composing()
								return in
							})
						}
					})
				}
				if err := o.Errors[q.ID]; err != "" {
					ui.Text(c, err).TextColor(c.Theme().Danger)
				}
			})
		}
		if state.Result.Detail != "" {
			ui.Text(c, state.Result.Detail).LineHeight(1.55)
		}
		if o.Unavailable != "" {
			ui.Text(c, o.Unavailable).TextColor(c.Theme().TextMuted)
		}
		ActionGroup(c).Children(func() {
			send := func(key, label string, kind QuestionIntent, allowed bool, run func(QuestionSnapshot)) {
				if run == nil || status != QuestionWaiting || state.Result.Failed {
					return
				}
				c.Key(key)
				StyleButton(c, ui.Button(c, label), ButtonStyle{Variant: Primary, Disabled: !editable || !allowed || len(o.Errors) > 0 || composing}).OnClick(func() {
					if snap, ok := state.Begin(*draft, kind); ok {
						run(snap)
					}
				})
			}
			send("answer", "回答", QuestionAnswer, o.CanAnswer, o.Answer)
			if o.Async {
				send("later", "稍后发送", QuestionLater, o.CanLater, o.Later)
			}
			if state.Result.Failed && state.Result.Retryable && matched {
				run := o.Answer
				allowed := o.CanAnswer
				if state.sent.Intent == QuestionLater {
					run = o.Later
					allowed = o.Async && o.CanLater
				}
				if run != nil {
					c.Key("retry")
					StyleButton(c, ui.Button(c, "重试原回答"), ButtonStyle{Disabled: !allowed || composing}).OnClick(func() {
						if snap, ok := state.Retry(); ok {
							run(snap)
						}
					})
				}
			}
			if o.Check != nil {
				c.Key("check")
				StyleButton(c, ui.Button(c, "核原请求"), ButtonStyle{Disabled: !matched}).OnClick(func() { o.Check(o.Ref, state.Pending()) })
			}
			if o.Locate != nil {
				c.Key("locate")
				StyleButton(c, ui.Button(c, "定位来源"), ButtonStyle{}).OnClick(func() { o.Locate(o.Ref) })
			}
		})
	})
}

// String provides a readable identity for synthetic displays and diagnostics.
func (r QuestionRef) String() string {
	return fmt.Sprintf("%s / %s / %s / %s", r.Session, r.Request, r.Version, r.Window)
}
