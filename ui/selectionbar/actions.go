package selectionbar

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func selectionActionKey(index int, id string) string {
	if id == "" {
		return "sb-act-i-" + strconv.Itoa(index)
	}
	return keyutil.SafeKey("sb-act-", id)
}

type actionIndex struct {
	keys       []string
	byID       map[string]Action
	indexByKey map[string]int
}

func buildActionIndex(actions []Action) *actionIndex {
	if len(actions) == 0 {
		return &actionIndex{}
	}
	keys := make([]string, len(actions))
	byID := make(map[string]Action, len(actions))
	indexByKey := make(map[string]int, len(actions))
	seen := make(map[string]int, len(actions))
	for i, a := range actions {
		base := selectionActionKey(i, a.ID)
		dup := seen[base]
		k := base
		if dup > 0 {
			k = "sb-act-d-" + strconv.Itoa(dup) + "-" + base
		}
		seen[base] = dup + 1
		keys[i] = k
		byID[k] = a
		indexByKey[k] = i
	}
	return &actionIndex{keys: keys, byID: byID, indexByKey: indexByKey}
}

// actionButtons renders each host action as a keyed native button. Comparable
// string keys drive ui.For so non-nil OnClick closures never force spurious
// row remounts, while the visible label and callbacks update in place.
func actionButtons(
	rt *barRuntime,
	disabled ui.Reader[bool],
	peekCount func() int,
	liveActions func() []Action,
) {
	snapSig, exitingSig := rt.snapSig, rt.exitingSig
	readKeys := func() []string {
		snap := snapSig.Get()
		if snap == nil || snap.actions == nil {
			return nil
		}
		return snap.actions.keys
	}
	ui.For[string, string](readKeys, func(k string) string { return k }, func(key string) {
		pos := 0
		readAction := func() Action {
			snap := snapSig.Get()
			if snap == nil || snap.actions == nil {
				return Action{}
			}
			if idx, ok := snap.actions.indexByKey[key]; ok {
				pos = idx
			}
			return snap.actions.byID[key]
		}
		peekAction := func() Action {
			snap := snapSig.Peek()
			if snap == nil || snap.actions == nil {
				return Action{}
			}
			return snap.actions.byID[key]
		}
		ui.DynamicOn(func() button.Variant {
			if readAction().Destructive {
				return button.Danger
			}
			return button.Quiet
		}, func(v button.Variant) {
			var b ui.Element
			busy := ui.NewMemo(func() bool { return readAction().Busy })
			isDisabled := ui.NewMemo(func() bool {
				a := readAction()
				return a.Disabled || a.OnClick == nil
			})
			isUnavailable := ui.NewMemo(func() bool {
				return !actionEligibleForFocus(readAction())
			})
			// Watch eligibility before button.Button installs Busy lockout and
			// before b.Disabled runs, so focus is captured before blur and
			// handoff runs in Post after all sibling bindings settle.
			ui.Watch(isUnavailable.Get, func(unavail, prev bool) {
				if !unavail || prev || !b.Valid() || !ui.Untrack(b.Focused) {
					return
				}
				rt.scheduleActionHandoff(key, pos, disabled, peekCount)
			})
			b = button.Button(func() string {
				return readAction().Label
			}, button.Options{
				Style: button.Style{
					Size:    button.Small,
					Variant: v,
					Busy:    busy.Get,
				},
				Icon: func() *ui.SVG {
					return readAction().Icon
				},
			}).Style(
				s.MaxWidth(actionMaxWidth),
				s.MinWidth(0),
				s.Shrink(1),
			)
			rt.actionEls[key] = b
			focused := ui.Untrack(b.Focused)
			b.OnFocus(func(on bool) { focused = on })
			ui.OnCleanup(func() {
				if rt.actionEls[key] == b {
					delete(rt.actionEls, key)
				}
				if focused {
					rt.scheduleActionHandoff("", pos, disabled, peekCount)
				}
			})
			b.Disabled(isDisabled.Get)
			b.OnKey(mount.RepeatActivation)
			mount.IgnoreInheritedRepeat(b)
			if v == button.Danger {
				b.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
					if busy.Get() {
						return s.Attr{}
					}
					edge := s.BorderColor(tok.Action.DangerText)
					return s.Of(s.Hover(edge), s.Pressed(edge))
				}))
			}

			mount.BindFocusedClick(b, func() bool {
				return !disabled.Peek() && !exitingSig.Peek() && peekCount() > 0
			}, func() {
				a := peekAction()
				if liveActions != nil {
					idx := buildActionIndex(readers.UntrackValue(liveActions))
					cur, ok := idx.byID[key]
					if !ok {
						return
					}
					a = cur
				}
				if a.Disabled || a.Busy || a.OnClick == nil {
					return
				}
				a.OnClick()
			})
		})
	})
}

// clearButton is the explicit selection-clearing entry. It reports one host
// callback and never changes the selection itself.
func clearButton(
	c *ui.Context,
	rt *barRuntime,
	disabled ui.Reader[bool],
	peekCount func() int,
) {
	exitingSig, onClear := rt.exitingSig, rt.o.OnClear
	b := button.IconButton(func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectionBarClear", nil)
	}, icons.X(), button.Style{
		Variant:  button.Quiet,
		Size:     button.Small,
		IconOnly: true,
	}).Disabled(onClear == nil)
	rt.clearEl = b
	ui.OnCleanup(func() {
		if rt.clearEl == b {
			rt.clearEl = ui.Element{}
		}
	})
	b.OnKey(mount.RepeatActivation)
	mount.IgnoreInheritedRepeat(b)
	if onClear != nil {
		mount.BindFocusedClick(b, func() bool {
			return !disabled.Peek() && !exitingSig.Peek() && peekCount() > 0
		}, onClear)
	}
}
