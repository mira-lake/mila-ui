package status

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SaveState is a caller-provided receipt state, not a persistence state machine.
type SaveState int

const (
	// Unchanged reports no pending draft edits.
	Unchanged SaveState = iota
	// Unsaved reports local draft edits not yet confirmed.
	Unsaved
	// Saving reports an in-flight host save operation.
	Saving
	// Confirmed reports an authoritative host confirmation for the current draft.
	Confirmed
	// SaveFailed reports a rejected or failed host save attempt.
	SaveFailed
	// SaveUnknown reports an indeterminate save outcome requiring host reconciliation.
	SaveUnknown
)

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
// A nil state getter defaults to [Unchanged].
func SaveFeedback[S ui.StringValue](state func() SaveState, detail S) ui.Element {
	readDetail, detailDyn, initDetail := readers.MemoString(detail)
	return mountSaveFeedback(state, readDetail, detailDyn, initDetail)
}

func mountSaveFeedback(state func() SaveState, readDetail func() string, detailDyn bool, initDetail string) ui.Element {
	c := ui.Current()
	readState := func() SaveState {
		if state == nil {
			return Unchanged
		}
		switch v := state(); v {
		case Unchanged, Unsaved, Saving, Confirmed, SaveFailed, SaveUnknown:
			return v
		default:
			return SaveUnknown
		}
	}
	labelFn := func() string {
		return saveStateLabel(i18n.ResolveLocaleIn(c), readState())
	}

	col := ui.Column().Style(s.Gap(theme.SpaceMicro)).Role(ui.RoleStatus).Label(labelFn)
	if state != nil {
		col.Busy(func() bool { return readState() == Saving })
	}
	tokens := paintutil.ObserveTheme(col)

	col.Children(func() {
		ui.Text(labelFn).Style(
			paintutil.CaptionSize(tokens),
			s.TextColor(func() s.Color { return saveStateColor(tokens.Get(), readState()) }),
		)
		if detailDyn {
			mount.OptionalText(readDetail, s.LineHeight(1.55), paintutil.MutedCaption(tokens))
		} else if initDetail != "" {
			ui.Text(initDetail).Style(s.LineHeight(1.55), paintutil.MutedCaption(tokens))
		}
	})
	return col
}
