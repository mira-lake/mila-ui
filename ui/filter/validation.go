package filter

import "github.com/mira-lake/mila-ui/internal/uikernel/filtercore"

// Problem describes an incomplete or unavailable predicate and its position.
// Message contains the English validation text.
type Problem struct {
	// Index is the zero-based position of the invalid condition in the input slice.
	Index int
	// Message is the English description of the validation failure.
	Message string
}

// Validate reports every invalid condition. An empty result indicates a valid
// AND set. Callers must reject the whole set if problems exist.
func Validate(fields []Field, conditions []Condition) []Problem {
	fc := fieldCatalog(fields)
	cc := conditionCatalog(conditions)
	var out []Problem
	filtercore.ValidateConditions(&fc, &cc, nil, func(index int, issue *filtercore.Issue) {
		out = append(out, Problem{Index: index, Message: issue.English})
	})
	return out
}
