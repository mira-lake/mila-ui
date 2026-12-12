package filter

import (
	"slices"
)

func onChangeOverride(staticVal func([]Condition), fn func() func([]Condition)) (read func() func([]Condition), dynamic bool) {
	if fn != nil {
		return fn, true
	}
	return func() func([]Condition) { return staticVal }, false
}

func cloneConditions(src []Condition) []Condition {
	if src == nil {
		return nil
	}
	out := make([]Condition, len(src))
	for i, v := range src {
		v.Values = slices.Clone(v.Values)
		out[i] = v
	}
	return out
}

func cloneFields(src []Field) []Field {
	if src == nil {
		return nil
	}
	out := make([]Field, len(src))
	for i, f := range src {
		f.Operators = slices.Clone(f.Operators)
		f.Options = slices.Clone(f.Options)
		out[i] = f
	}
	return out
}
