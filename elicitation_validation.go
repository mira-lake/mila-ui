package mila

import (
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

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
