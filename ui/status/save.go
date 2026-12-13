package status

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SaveState is a caller-provided receipt state, not a persistence state machine.
type SaveState int

const (
	Unchanged SaveState = iota
	Unsaved
	Saving
	Confirmed
	SaveFailed
	SaveUnknown
)

// SaveStateSource is any static or reactive source of a [SaveState].
type SaveStateSource interface {
	SaveState | func() SaveState | *ui.Signal[SaveState] | *ui.Memo[SaveState] | *ui.Async[SaveState]
}

func saveStateLabel(loc string, state SaveState) string {
	switch state {
	case Unsaved:
		return i18n.TextFor(loc, "saveUnsaved", nil)
	case Saving:
		return i18n.TextFor(loc, "saveSaving", nil)
	case Confirmed:
		return i18n.TextFor(loc, "saveConfirmed", nil)
	case SaveFailed:
		return i18n.TextFor(loc, "saveFailed", nil)
	case SaveUnknown:
		return i18n.TextFor(loc, "saveUnknown", nil)
	default:
		return i18n.TextFor(loc, "saveUnchanged", nil)
	}
}

func saveStateColor(tok *theme.Tokens, state SaveState) s.Color {
	switch state {
	case Confirmed:
		return tok.Status.Success.Text
	case SaveFailed:
		return tok.Status.Danger.Text
	case SaveUnknown:
		return tok.Status.Warning.Text
	default:
		return tok.Text.Muted
	}
}

// SaveFeedback presents a local save receipt. Detail should identify the scope,
// error or reconciliation action, never a secret. A caller must only supply
// Confirmed after its authoritative reply; starting an action proves nothing.
// It does not disable other controls or clear drafts. Use Saving with
// button.Style.Busy on the corresponding action to block duplicate activation.
func SaveFeedback[V SaveStateSource, S ui.StringValue](state V, detail S) ui.Element {
	readDetail, detailDyn, initDetail := readers.MemoString(detail)
	return mountSaveFeedback(state, readDetail, detailDyn, initDetail)
}

func mountSaveFeedback(state any, readDetail func() string, detailDyn bool, initDetail string) ui.Element {
	c := ui.Current()
	readState, stateDyn, initState := readers.ComparableSource[SaveState](state)

	labelFn := func() string {
		st := readState()
		return saveStateLabel(i18n.ResolveLocaleIn(c), st)
	}

	col := ui.Column().Style(s.Gap(theme.SpaceMicro)).Role(ui.RoleStatus).Label(labelFn)
	if stateDyn {
		col.Busy(func() bool { return readState() == Saving })
	} else {
		col.Busy(initState == Saving)
	}
	tokens := paintutil.ObserveTheme(col)

	col.Children(func() {
		ui.Text(labelFn).Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			st := readState()
			return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(saveStateColor(tok, st)))
		}))
		optionalText(readDetail, detailDyn, initDetail, detailStyle(tokens, true), false)
	})
	return col
}
