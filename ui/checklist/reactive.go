package checklist

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// itemKey produces an injective per-occurrence key even when caller IDs are
// empty, duplicated, or contain NUL bytes.
func itemKey(counts map[string]int, id string) string {
	n := counts[id]
	counts[id] = n + 1
	return strconv.Itoa(n) + "\x00" + id
}

func taskTitleStyle(tok *theme.Tokens, st status.State) s.Attr {
	switch st {
	case status.StatusDone:
		return s.Of(
			s.FontSize(tok.Typography.Body),
			s.FontWeight(400),
			s.TextColor(tok.Text.Muted),
			s.Strikethrough(true),
		)
	case status.StatusRunning:
		return s.Of(
			s.FontSize(tok.Typography.Body),
			s.FontWeight(500),
			s.TextColor(tok.Text.Primary),
			s.Strikethrough(false),
		)
	case status.StatusFailed:
		return s.Of(
			s.FontSize(tok.Typography.Body),
			s.FontWeight(400),
			s.TextColor(tok.Status.Danger.Text),
			s.Strikethrough(false),
		)
	default:
		return s.Of(
			s.FontSize(tok.Typography.Body),
			s.FontWeight(400),
			s.TextColor(tok.Text.Muted),
			s.Strikethrough(false),
		)
	}
}
