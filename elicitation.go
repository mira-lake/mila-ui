package mila

import (
	"fmt"
	"math/big"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

// ElicitationRef identifies the original definition and window. Round is optional:
// thread-level native requests must retain their absence of a turn identity.
type ElicitationRef struct{ Session, Thread, Round, Request, Version, Window string }

func (r ElicitationRef) valid() bool {
	return r.Session != "" && r.Thread != "" && r.Request != "" && r.Version != "" && r.Window != ""
}

// ElicitationKind selects presentation, independently of native protocol values.
type ElicitationKind uint8

const (
	ElicitationForm ElicitationKind = iota
	ElicitationURL
	ElicitationUnsupported
)

// FormKind enumerates the deliberately flat supported field subset.
type FormKind uint8

const (
	FormText FormKind = iota
	FormMulti
	FormBool
	FormNumber
	FormInteger
)

// FormOption uses stable IDs for selection; Value is the original string value.
type FormOption struct{ ID, Label, Value string }

// FormField declares constraints. Empty bounds/pattern mean absent; length and
// item counts use zero for no bound. Unsupported schemas need Limitation on the
// request, never a guessed conversion to these types. Secret fields are excluded.
type FormField struct {
	ID, Label, Help                          string
	Kind                                     FormKind
	Required                                 bool
	MinLength, MaxLength, MinItems, MaxItems int
	Pattern, Minimum, Maximum                string
	Options                                  []FormOption
}

// ElicitationAction maps an explicit action to the exact native decision.
// Answer includes form values; reject/cancel must leave Answer false.
type ElicitationAction struct {
	ID, Label, Decision string
	Answer              bool
}

// ElicitationRequest is caller evidence, including lossless stored original data.
// Limitation blocks answering an unsupported schema, while retaining raw details.
type ElicitationRequest struct {
	Ref                                                      ElicitationRef
	Kind                                                     ElicitationKind
	NativeType, Title, Server, Message, URL, Limitation, Raw string
	Fields                                                   []FormField
	Actions                                                  []ElicitationAction
}

func cloneElicitation(r ElicitationRequest) ElicitationRequest {
	r.Fields = slices.Clone(r.Fields)
	for i := range r.Fields {
		r.Fields[i].Options = slices.Clone(r.Fields[i].Options)
	}
	r.Actions = slices.Clone(r.Actions)
	return r
}

// FormValue keeps absence distinct from false, zero and an empty text value.
// Number stores the original JSON number lexeme without a float64 round trip.
type FormValue struct {
	Present      bool
	Text, Number string
	Bool         bool
	Selected     []string
}

func cloneFormValues(v map[string]FormValue) map[string]FormValue {
	out := make(map[string]FormValue, len(v))
	for k, x := range v {
		x.Selected = slices.Clone(x.Selected)
		out[k] = x
	}
	return out
}

// ElicitationStatus describes request evidence, never external authorization.
type ElicitationStatus uint8

const (
	ElicitationWaiting ElicitationStatus = iota
	ElicitationSending
	ElicitationDone
	ElicitationExpired
	ElicitationUnknown
	ElicitationNotSent
)

// ElicitationResult holds only authoritative history. Missing answers stay absent.
type ElicitationResult struct {
	Status                 ElicitationStatus
	Detail, Decision       string
	HasDecision, Retryable bool
	Values                 map[string]FormValue
}

// ElicitationSnapshot is detached from draft and definition; return it unchanged.
type ElicitationSnapshot struct {
	Request            ElicitationRequest
	Intent             uint64
	ActionID, Decision string
	Values             map[string]FormValue
}

func cloneElicitationSnapshot(s ElicitationSnapshot) ElicitationSnapshot {
	s.Request = cloneElicitation(s.Request)
	s.Values = cloneFormValues(s.Values)
	return s
}

// ElicitationState belongs to one original request/window. Methods run on the UI
// thread; publish asynchronous receipts using the original Window.Update.
// Retain while hidden, Close on disposal, and create a new state for a new version.
type ElicitationState struct {
	request              ElicitationRequest
	result               ElicitationResult
	sent                 ElicitationSnapshot
	serial               uint64
	closed               bool
	Draft                map[string]FormValue
	Errors               map[string]string
	DetailsOpen, RawOpen bool
	rawScroll            ui.ScrollState
}

// NewElicitationState detaches caller definitions without selecting defaults.
func NewElicitationState(r ElicitationRequest) *ElicitationState {
	return &ElicitationState{request: cloneElicitation(r), Draft: map[string]FormValue{}, Errors: map[string]string{}}
}

// Request returns a detached definition.
func (s *ElicitationState) Request() ElicitationRequest { return cloneElicitation(s.request) }

// Result returns detached evidence, including actual historical values.
func (s *ElicitationState) Result() ElicitationResult {
	r := s.result
	r.Values = cloneFormValues(r.Values)
	return r
}

// Pending returns the original immutable-intent snapshot for reconciliation.
func (s *ElicitationState) Pending() ElicitationSnapshot { return cloneElicitationSnapshot(s.sent) }

var jsonNumber = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)

func exactNumber(v string) (*big.Rat, bool) {
	if len(v) > 4096 || !jsonNumber.MatchString(v) {
		return nil, false
	}
	if i := strings.IndexAny(v, "eE"); i >= 0 {
		e, err := strconv.Atoi(v[i+1:])
		if err != nil || e < -4096 || e > 4096 {
			return nil, false
		}
	}
	r, ok := new(big.Rat).SetString(v)
	return r, ok
}
func fieldDefinition(f FormField) bool {
	if f.ID == "" || f.Label == "" || f.Kind > FormInteger || f.MinLength < 0 || f.MaxLength < 0 || f.MinItems < 0 || f.MaxItems < 0 {
		return false
	}
	if f.MaxLength > 0 && f.MinLength > f.MaxLength || f.MaxItems > 0 && f.MinItems > f.MaxItems {
		return false
	}
	if f.Kind != FormText && (f.Pattern != "" || f.MinLength != 0 || f.MaxLength != 0) {
		return false
	}
	if f.Kind != FormMulti && (len(f.Options) > 0 || f.MinItems != 0 || f.MaxItems != 0) {
		return false
	}
	if f.Kind != FormNumber && f.Kind != FormInteger && (f.Minimum != "" || f.Maximum != "") {
		return false
	}
	if f.Pattern != "" {
		if _, e := regexp.Compile(f.Pattern); e != nil {
			return false
		}
	}
	var low, high *big.Rat
	if f.Minimum != "" {
		var ok bool
		low, ok = exactNumber(f.Minimum)
		if !ok {
			return false
		}
	}
	if f.Maximum != "" {
		var ok bool
		high, ok = exactNumber(f.Maximum)
		if !ok {
			return false
		}
	}
	if low != nil && high != nil && low.Cmp(high) > 0 {
		return false
	}
	ids := map[string]bool{}
	values := map[string]bool{}
	for _, o := range f.Options {
		if o.ID == "" || ids[o.ID] || values[o.Value] {
			return false
		}
		ids[o.ID] = true
		values[o.Value] = true
	}
	return f.Kind != FormMulti || len(f.Options) > 0
}
func (s *ElicitationState) definitionValid() bool {
	r := s.request
	if !r.Ref.valid() || r.NativeType == "" || r.Kind > ElicitationUnsupported {
		return false
	}
	ids := map[string]bool{}
	for _, f := range r.Fields {
		if ids[f.ID] || !fieldDefinition(f) {
			return false
		}
		ids[f.ID] = true
	}
	ids = map[string]bool{}
	for _, a := range r.Actions {
		if a.ID == "" || a.Decision == "" || ids[a.ID] {
			return false
		}
		ids[a.ID] = true
	}
	return true
}
func validateFormValue(f FormField, v FormValue) string {
	if !v.Present {
		if f.Required {
			return "必填"
		}
		return ""
	}
	switch f.Kind {
	case FormText:
		n := utf8.RuneCountInString(v.Text)
		if f.Required && n == 0 {
			return "必填"
		}
		if n < f.MinLength || f.MaxLength > 0 && n > f.MaxLength {
			return "文字长度超出声明范围"
		}
		if f.Pattern != "" && !regexp.MustCompile(f.Pattern).MatchString(v.Text) {
			return "格式不符合声明"
		}
	case FormMulti:
		n := len(v.Selected)
		if f.Required && n == 0 {
			return "至少选择一项"
		}
		if n < f.MinItems || f.MaxItems > 0 && n > f.MaxItems {
			return "选择数量超出声明范围"
		}
		seen := map[string]bool{}
		for _, id := range v.Selected {
			if seen[id] || !slices.ContainsFunc(f.Options, func(o FormOption) bool { return o.ID == id }) {
				return "选项已不可用"
			}
			seen[id] = true
		}
	case FormNumber, FormInteger:
		n, ok := exactNumber(v.Number)
		if !ok || f.Kind == FormInteger && !n.IsInt() {
			return "请输入有效数字"
		}
		if f.Minimum != "" {
			b, _ := exactNumber(f.Minimum)
			if n.Cmp(b) < 0 {
				return "低于声明下限"
			}
		}
		if f.Maximum != "" {
			b, _ := exactNumber(f.Maximum)
			if n.Cmp(b) > 0 {
				return "高于声明上限"
			}
		}
	}
	return ""
}

// Begin validates and captures an explicit native response. Editing never calls it.
func (s *ElicitationState) Begin(ref ElicitationRef, id string) (ElicitationSnapshot, bool) {
	if s.closed || ref != s.request.Ref || !s.definitionValid() || s.request.Kind == ElicitationUnsupported || s.result.Status != ElicitationWaiting {
		return ElicitationSnapshot{}, false
	}
	for _, a := range s.request.Actions {
		if a.ID != id {
			continue
		}
		values := map[string]FormValue{}
		if a.Answer && s.request.Kind == ElicitationForm {
			if len(s.request.Fields) == 0 || s.request.Limitation != "" {
				return ElicitationSnapshot{}, false
			}
			s.Errors = map[string]string{}
			for _, f := range s.request.Fields {
				v := s.Draft[f.ID]
				if e := validateFormValue(f, v); e != "" {
					s.Errors[f.ID] = e
				}
				if v.Present {
					values[f.ID] = v
				}
			}
			if len(s.Errors) > 0 {
				return ElicitationSnapshot{}, false
			}
		}
		s.serial++
		s.sent = cloneElicitationSnapshot(ElicitationSnapshot{s.request, s.serial, a.ID, a.Decision, values})
		s.result = ElicitationResult{Status: ElicitationSending}
		return s.Pending(), true
	}
	return ElicitationSnapshot{}, false
}

// Retry keeps the original intent/values, only after confirmed non-submission.
func (s *ElicitationState) Retry() (ElicitationSnapshot, bool) {
	if s.closed || s.result.Status != ElicitationNotSent || !s.result.Retryable || s.sent.Intent == 0 {
		return ElicitationSnapshot{}, false
	}
	s.result = ElicitationResult{Status: ElicitationSending}
	return s.Pending(), true
}

// Observe applies original-request lifecycle evidence, including another endpoint.
func (s *ElicitationState) Observe(ref ElicitationRef, r ElicitationResult) bool {
	if s.closed || ref != s.request.Ref || r.Status > ElicitationNotSent || s.result.Status == ElicitationDone || s.result.Status == ElicitationExpired {
		return false
	}
	if r.Status == ElicitationWaiting && s.sent.Intent != 0 || r.Status == ElicitationNotSent && s.sent.Intent == 0 {
		return false
	}
	r.Values = cloneFormValues(r.Values)
	s.result = r
	return true
}

// Accept rejects stale, altered, duplicate and wrong-window receipts.
func (s *ElicitationState) Accept(sent ElicitationSnapshot, r ElicitationResult) bool {
	if sent.Intent == 0 || !reflect.DeepEqual(sent, s.sent) || s.result.Status != ElicitationSending && s.result.Status != ElicitationUnknown {
		return false
	}
	return s.Observe(sent.Request.Ref, r)
}

// Close disposes local acceptance only; it never cancels the native request.
func (s *ElicitationState) Close() { s.closed = true }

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
	return InfoCard(c).FillWidth().MinWidth(0).Padding(20).Gap(SpaceControl).Children(func() {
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
