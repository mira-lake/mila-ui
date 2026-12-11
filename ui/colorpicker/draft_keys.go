package colorpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func bindDraftKeys(
	ed *ui.TextInputElement,
	hub *overlay.InputHub,
	st *State,
	colorSig *ui.Signal[s.Color],
	bindGen uint64,
	tokens ui.Reader[*theme.Tokens],
	canAct func() bool,
	onEscapeClose func(),
) *overlay.PreeditTracker {
	preedit := overlay.TrackPreedit(ed, hub)
	ed.OnTextKey(func(k ui.TextKey) bool {
		if (k.Key == ui.KeyEscape || k.Key == ui.KeyEnter) && preedit.Composing(k) {
			return true
		}
		if k.Key == ui.KeyEscape && k.Mods == 0 {
			if st.bindGen != bindGen || !canAct() {
				return true
			}
			cur := s.Color{}
			if colorSig != nil {
				cur = colorSig.Peek()
			}
			if escapeDraftResolved(st, cur, nativeTheme(tokens.Peek())) && onEscapeClose != nil {
				onEscapeClose()
			}
			return true
		}
		return false
	})
	return preedit
}

// escapeDraftResolved handles two-step Escape: first resets an invalid or
// non-canonical draft while keeping the picker open; on a clean canonical
// draft returns true so the caller closes the popover and restores trigger
// focus.
func escapeDraftResolved(st *State, color s.Color, native *ui.Theme) (shouldClose bool) {
	if st == nil {
		return true
	}
	if st.invalid || st.draft != formatResolvedColor(native, color, st.format.normalized()) {
		st.ensureSignals()
		st.syncResolved(color, native, true)
		st.normalizeDraftResolved(color, native)
		st.bump()
		return false
	}
	return true
}
