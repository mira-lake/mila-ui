package selectionbar

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func selectionActionKey(index int, id string) string {
	if id == "" {
		return "sb-act-i-" + strconv.Itoa(index)
	}
	return keyutil.SafeKey("sb-act-", id)
}

type actionIndex struct {
	keys []string
	byID map[string]Action
}

// attachReleaseGuard protects a focusable control when an ancestor becomes
// disabled between primary PointerPress and PointerRelease with no intervening
// frame. Disabling an ancestor synchronously clears focus; an off-button
// release never leaks into a later keyboard activation because the flag resets
// on post-release cleanup and whenever focus returns to the control.
func attachReleaseGuard(c *ui.Context, el ui.Element) func() bool {
	var pointerPressed bool
	var hadFocus bool
	var rejectActive bool
	var rejectSeq uint64
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pointerPressed = true
				hadFocus = ui.Untrack(el.Focused)
				rejectActive = false
			}
		case ui.PointerRelease:
			if ev.Button == 0 {
				lostFocus := pointerPressed && hadFocus && !ui.Untrack(el.Focused)
				pointerPressed = false
				hadFocus = false
				if lostFocus {
					rejectActive = true
					rejectSeq++
					seq := rejectSeq
					c.Post(func() {
						if rejectSeq == seq {
							rejectActive = false
						}
					})
				}
			}
		case ui.PointerCancel:
			pointerPressed = false
			hadFocus = false
			rejectActive = false
		}
	})
	return func() bool {
		if !rejectActive {
			return false
		}
		if ui.Untrack(el.Focused) {
			rejectActive = false
			return false
		}
		rejectActive = false
		return true
	}
}

// actionButtons renders each host action as a keyed native button. Comparable
// string keys drive ui.For so non-nil OnClick closures never force spurious
// row remounts, while the visible label and callbacks update in place.
func actionButtons(
	c *ui.Context,
	snapSig *ui.Signal[barSnapshot],
	exitingSig *ui.Signal[bool],
	reduced ui.Reader[bool],
	probe *scopeProbe,
	readCount func() int,
	readActions func() []Action,
	o Options,
) {
	indexMemo := ui.NewMemoFunc(func() actionIndex {
		actions := snapSig.Get().actions
		keys := make([]string, len(actions))
		byID := make(map[string]Action, len(actions))
		for i, a := range actions {
			k := selectionActionKey(i, a.ID)
			keys[i] = k
			byID[k] = a
		}
		return actionIndex{keys: keys, byID: byID}
	}, nil)

	keysMemo := ui.NewMemoFunc(func() []string {
		return indexMemo.Get().keys
	}, slices.Equal)

	ui.For(keysMemo.Get, func(k string) string { return k }, func(key string) {
		readAction := func() Action {
			return indexMemo.Get().byID[key]
		}
		peekAction := func() Action {
			return indexMemo.Peek().byID[key]
		}
		b := button.Button(func() string {
			return readAction().Label
		}, button.Options{
			Style: button.Style{
				Size: button.Small,
				VariantFunc: func() button.Variant {
					if readAction().Destructive {
						return button.Danger
					}
					return button.Quiet
				},
				DisabledFunc: func() bool {
					a := readAction()
					return a.Disabled || a.OnClick == nil
				},
				BusyFunc: func() bool {
					return readAction().Busy
				},
				ReduceMotion:     o.ReduceMotion,
				ReduceMotionFunc: reduced.Get,
			},
			IconFunc: func() *ui.SVG {
				return readAction().Icon
			},
		}).Style(
			s.MaxWidth(actionMaxWidth),
			s.MinWidth(0),
			s.Shrink(1),
		)

		blocked := attachReleaseGuard(c, b)
		b.OnClick(func() {
			if blocked() || probe.peekDisabled() || exitingSig.Peek() || ui.Untrack(readCount) <= 0 {
				return
			}
			a := peekAction()
			if o.ActionsFunc != nil {
				live := ui.Untrack(readActions)
				found := false
				for i, cand := range live {
					if selectionActionKey(i, cand.ID) == key {
						a = cand
						found = true
						break
					}
				}
				if !found {
					return
				}
			}
			if a.Disabled || a.Busy || a.OnClick == nil {
				return
			}
			a.OnClick()
		})
	})
}

// clearButton is the explicit selection-clearing entry. It reports one host
// callback and never changes the selection itself.
func clearButton(
	c *ui.Context,
	exitingSig *ui.Signal[bool],
	reduced ui.Reader[bool],
	probe *scopeProbe,
	readCount func() int,
	o Options,
) {
	b := button.IconButton(func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectionBarClear", nil)
	}, icons.X(), button.Style{
		Variant:          button.Quiet,
		Size:             button.Small,
		IconOnly:         true,
		Disabled:         o.OnClear == nil,
		ReduceMotion:     o.ReduceMotion,
		ReduceMotionFunc: reduced.Get,
	})
	if o.OnClear != nil {
		blocked := attachReleaseGuard(c, b)
		b.OnClick(func() {
			if blocked() || probe.peekDisabled() || exitingSig.Peek() || ui.Untrack(readCount) <= 0 {
				return
			}
			o.OnClear()
		})
	}
}
