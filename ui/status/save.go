package status

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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

func saveStateSource[V SaveStateSource](v V) (read func() SaveState, dynamic bool, initial SaveState) {
	switch x := any(v).(type) {
	case SaveState:
		return func() SaveState { return x }, false, x
	case func() SaveState:
		if x == nil {
			return func() SaveState { return Unchanged }, false, Unchanged
		}
		m := ui.NewMemo(x)
		return m.Get, true, m.Peek()
	case *ui.Signal[SaveState]:
		if x == nil {
			return func() SaveState { return Unchanged }, false, Unchanged
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[SaveState]:
		if x == nil {
			return func() SaveState { return Unchanged }, false, Unchanged
		}
		return x.Get, true, x.Peek()
	case *ui.Async[SaveState]:
		if x == nil {
			return func() SaveState { return Unchanged }, false, Unchanged
		}
		return x.Get, true, x.Peek()
	default:
		return func() SaveState { return Unchanged }, false, Unchanged
	}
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
	c := ui.Current()
	readState, stateDyn, initState := saveStateSource(state)
	readDetail, detailDyn, initDetail := stringSource(detail)

	labelFn := func() string {
		st := initState
		if stateDyn {
			st = readState()
		}
		return saveStateLabel(i18n.ResolveLocaleIn(c), st)
	}

	col := ui.Column().Style(s.Gap(theme.SpaceMicro)).Role(ui.RoleStatus).Label(labelFn)
	if stateDyn {
		col.Busy(func() bool { return readState() == Saving })
	} else {
		col.Busy(initState == Saving)
	}
	probe := attachHostProbe(col, false, nil, nil)
	tokens := probe.Tokens()

	col.Children(func() {
		ui.Text(labelFn).Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			st := initState
			if stateDyn {
				st = readState()
			}
			return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(saveStateColor(tok, st)))
		}))
		if detailDyn {
			hasDetail := ui.NewMemo(func() bool { return readDetail() != "" })
			ui.Show(hasDetail, func() {
				ui.Text(readDetail).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.LineHeight(1.55), s.TextColor(tok.Text.Muted))
				}))
			})
		} else if initDetail != "" {
			ui.Text(initDetail).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.LineHeight(1.55), s.TextColor(tok.Text.Muted))
			}))
		}
	})
	return col
}
