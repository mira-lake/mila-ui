package readers

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// textReader adapts an optional prop.Text to a non-nil ui.Reader[string] without
// allocating a memo. A nil v substitutes Empty.
func textReader(v prop.Text) ui.Reader[string] {
	if v == nil {
		return Func[string](Empty)
	}
	return Func[string](v)
}

// FlagOf adapts an optional prop.Bool to a non-nil ui.Reader[bool] without
// allocating a memo. A nil v substitutes prop.False.
func FlagOf(v prop.Bool) ui.Reader[bool] {
	if v == nil {
		return Func[bool](prop.False)
	}
	return Func[bool](v)
}

// PeekText reads v without subscribing to reactive dependencies, returning ""
// when v is nil.
func PeekText(v prop.Text) string {
	if v == nil {
		return ""
	}
	return ui.Untrack(v)
}

// PeekBool reads v without subscribing to reactive dependencies, returning
// false when v is nil.
func PeekBool(v prop.Bool) bool {
	if v == nil {
		return false
	}
	return ui.Untrack(v)
}
