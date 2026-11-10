package mila

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"slices"
	"strings"
)

// ElicitationOptions supplies current capabilities and a local-only detail slot.
// Open is an explicit caller intent, independent from Submit. Check must query
// only this original ref/intent. Details must be read-only stored content.
type ElicitationOptions struct {
	Ref       ElicitationRef
	CanSubmit bool
	Submit    func(ElicitationSnapshot)
	Open      func(ElicitationRef, string)
	Check     func(ElicitationRef, ElicitationSnapshot)
	Details   func(*ui.Context)
}

// ElicitationCard composes native fields and local reading primitives. Key the
// entire subtree by Ref and retain each request's state across navigation.
func ElicitationCard(c *ui.Context, s *ElicitationState, o ElicitationOptions) ui.Element {
	r := s.request
	matched := !s.closed && o.Ref == r.Ref && s.definitionValid()
	edit := matched && o.CanSubmit && o.Submit != nil && s.result.Status == ElicitationWaiting
	return card(c, cardRequest).FillWidth().MinWidth(0).Children(func() {
		title := r.Title
		if title == "" {
			title = "待处理请求"
		}
		ui.Text(c, title).FontSize(FontSection).FontWeight(600)
		labels := []string{"待回答", "正在提交 · 尚未确认", "已处理 · 只读记录", "原请求已失效", "结果未知 · 核对原请求", "明确未提交 · 保留原值"}
		ui.Text(c, labels[s.result.Status]).Role(ui.RoleStatus).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
		if r.Server != "" {
			ui.Text(c, r.Server).TextColor(c.Theme().TextMuted).Selectable()
		}
		if r.Message != "" {
			ui.Text(c, r.Message).Selectable().LineHeight(1.55)
		}
		if !matched {
			ui.Text(c, "请求定义或窗口不匹配；仅可阅读原文").TextColor(c.Theme().Danger)
		}
		if r.Limitation != "" {
			ui.Text(c, r.Limitation).Selectable().LineHeight(1.55)
		}
		switch r.Kind {
		case ElicitationForm:
			if matched {
				if s.result.Status == ElicitationDone {
					ui.Text(c, "实际答案").FontWeight(500)
					for _, f := range r.Fields {
						c.Key(f.ID)
						value, known := s.result.Values[f.ID]
						answer := elicitationAnswer(f, value, known)
						SettingRow(c, FieldOptions{Label: f.Label, Help: f.Help, Stacked: true}, func() ui.Element {
							return ui.Column(c).FillWidth().MinWidth(0).Children(func() {
								if f.Kind == FormMulti {
									ui.Text(c, "原选项").FontSize(FontCaption).TextColor(c.Theme().TextMuted)
									for _, option := range f.Options {
										ui.Text(c, option.Label).Selectable().LineHeight(1.55).TextColor(c.Theme().TextMuted)
									}
									ui.Text(c, "实际选择").FontSize(FontCaption).TextColor(c.Theme().TextMuted)
								}
								ui.Text(c, answer).Selectable().LineHeight(1.55)
							})
						})
					}
				} else {
					for _, f := range r.Fields {
						c.Key(f.ID)
						elicitationField(c, s, f, !edit)
					}
				}
			}
			if len(r.Fields) == 0 {
				ui.Text(c, "没有可回答的受支持字段，请查看请求详情。")
			}
		case ElicitationURL:
			ui.Text(c, r.URL).Selectable().LineHeight(1.55)
			if o.Open != nil && r.URL != "" {
				c.Key("elicitation-open")
				StyleButton(c, ui.Button(c, "打开原链接"), ButtonStyle{Disabled: !matched || s.result.Status != ElicitationWaiting}).OnClick(func() { o.Open(r.Ref, r.URL) })
			}
		case ElicitationUnsupported:
			ui.Text(c, "此请求暂不支持在这里回答，可展开查看原始内容。").LineHeight(1.55)
		}
		if s.result.Detail != "" {
			ui.Text(c, s.result.Detail).Selectable()
		}
		if s.result.Status == ElicitationDone {
			actual := "未提供实际决定"
			if s.result.HasDecision {
				actual = s.result.Decision
			}
			ui.Text(c, "实际决定："+actual).Selectable()
		}
		ActionGroup(c).Children(func() {
			if r.Kind != ElicitationUnsupported && o.Submit != nil && s.result.Status == ElicitationWaiting {
				for _, a := range r.Actions {
					c.Key(a.ID)
					variant := Neutral
					if a.Answer {
						variant = Primary
					}
					StyleButton(c, ui.Button(c, a.Label), ButtonStyle{Variant: variant, Disabled: !edit || a.Answer && r.Kind == ElicitationForm && (r.Limitation != "" || len(r.Fields) == 0)}).OnClick(func() {
						if snap, ok := s.Begin(o.Ref, a.ID); ok {
							o.Submit(snap)
						}
					})
				}
			}
			if r.Kind != ElicitationUnsupported && matched && o.Submit != nil && s.result.Status == ElicitationNotSent && s.result.Retryable {
				c.Key("elicitation-retry")
				StyleButton(c, ui.Button(c, "重试原回答"), ButtonStyle{Disabled: !o.CanSubmit}).OnClick(func() {
					if snap, ok := s.Retry(); ok {
						o.Submit(snap)
					}
				})
			}
			if o.Check != nil && s.result.Status == ElicitationUnknown {
				c.Key("elicitation-check")
				StyleButton(c, ui.Button(c, "核原请求"), ButtonStyle{Disabled: !matched}).OnClick(func() { o.Check(r.Ref, s.Pending()) })
			}
		})
		c.Key("elicitation-details")
		ui.Collapsible(c, "请求详情", &s.DetailsOpen, func() {
			ui.Text(c, fmt.Sprintf("类型 %s\nSession %s\nThread %s\nRequest %s\nVersion %s · Window %s", r.NativeType, r.Ref.Session, r.Ref.Thread, r.Ref.Request, r.Ref.Version, r.Ref.Window)).Selectable().LineHeight(1.5)
			if r.Ref.Round != "" {
				ui.Text(c, "Round "+r.Ref.Round).Selectable()
			}
			if o.Details != nil {
				o.Details(c)
			}
			if r.Raw == "" {
				ui.Text(c, "未提供已存原文")
			} else {
				formatted, err := FormatJSON(r.Raw)
				if err != nil || s.RawOpen {
					formatted = r.Raw
				}
				c.Key("raw-toggle")
				ui.Checkbox(c, &s.RawOpen, "精确原文")
				c.Key("raw-content")
				RawBlock(c, formatted, &s.rawScroll, 180)
			}
		})
	})
}

func elicitationAnswer(f FormField, v FormValue, known bool) string {
	if !known || !v.Present {
		return "未提供实际答案"
	}
	switch f.Kind {
	case FormText:
		if v.Text == "" {
			return "（空文本）"
		}
		return v.Text
	case FormBool:
		if v.Bool {
			return "是"
		}
		return "否"
	case FormNumber, FormInteger:
		if v.Number == "" {
			return "（空值）"
		}
		return v.Number
	case FormMulti:
		if len(v.Selected) == 0 {
			return "（未选择）"
		}
		labels := make([]string, 0, len(v.Selected))
		for _, id := range v.Selected {
			label := "未识别选项：" + id
			for _, option := range f.Options {
				if option.ID == id {
					label = option.Label
					break
				}
			}
			labels = append(labels, label)
		}
		return strings.Join(labels, "；")
	}
	return "未提供受支持的答案类型"
}

func elicitationField(c *ui.Context, s *ElicitationState, f FormField, disabled bool) {
	label := f.Label
	if f.Required {
		label += " · 必填"
	}
	SettingRow(c, FieldOptions{Label: label, Help: f.Help, Error: s.Errors[f.ID], Stacked: true}, func() ui.Element {
		v := s.Draft[f.ID]
		c.Key("input")
		switch f.Kind {
		case FormText, FormNumber, FormInteger:
			text := v.Text
			if f.Kind != FormText {
				text = v.Number
			}
			return StyleInput(c, ui.TextInput(c, &text)).ReadOnly(disabled).OnChange(func() {
				v.Present = text != ""
				if f.Kind == FormText {
					v.Text = text
				} else {
					v.Number = text
				}
				s.Draft[f.ID] = v
			})
		case FormBool:
			selected := ""
			if v.Present {
				selected = "false"
				if v.Bool {
					selected = "true"
				}
			}
			return ui.RadioGroup(c, func() {
				for _, x := range []struct{ id, label string }{{"", "未选择"}, {"true", "是"}, {"false", "否"}} {
					c.Key(x.id)
					ui.Radio(c, &selected, x.id, x.label).Disabled(disabled).OnChange(func() { v.Present = selected != ""; v.Bool = selected == "true"; s.Draft[f.ID] = v })
				}
			})
		default:
			return ui.Column(c).Role(ui.RoleGroup).Gap(SpaceInline).Children(func() {
				for _, o := range f.Options {
					selected := slices.Contains(v.Selected, o.ID)
					c.Key(o.ID)
					ui.Checkbox(c, &selected, o.Label).Disabled(disabled).OnChange(func() {
						v.Selected = slices.DeleteFunc(v.Selected, func(id string) bool { return id == o.ID })
						if selected {
							v.Selected = append(v.Selected, o.ID)
						}
						v.Present = len(v.Selected) > 0
						s.Draft[f.ID] = v
					})
				}
			})
		}
	})
}
