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
	keys []string
	byID map[string]Action
}

func buildActionIndex(actions []Action) *actionIndex {
	if len(actions) == 0 {
		return &actionIndex{}
	}
	keys := make([]string, len(actions))
	byID := make(map[string]Action, len(actions))
	seen := make(map[string]int, len(actions))
	for i, a := range actions {
		base := selectionActionKey(i, a.ID)
		dup := seen[base]
		k := base
		if dup > 0 {
			k = base + "#" + strconv.Itoa(dup)
		}
		for _, used := byID[k]; used; _, used = byID[k] {
			dup++
			k = base + "#" + strconv.Itoa(dup)
		}
		seen[base] = dup + 1
		keys[i] = k
		byID[k] = a
	}
	return &actionIndex{keys: keys, byID: byID}
}

// actionButtons renders each host action as a keyed native button. Comparable
// string keys drive ui.For so non-nil OnClick closures never force spurious
// row remounts, while the visible label and callbacks update in place.
func actionButtons(
	snapSig *ui.Signal[*barSnapshot],
	exitingSig *ui.Signal[bool],
	disabled ui.Reader[bool],
	peekCount func() int,
	liveActions func() []Action,
) {
	readKeys := func() []string {
		snap := snapSig.Get()
		if snap == nil || snap.actions == nil {
			return nil
		}
		return snap.actions.keys
	}
	ui.For[string, string](readKeys, func(k string) string { return k }, func(key string) {
		readAction := func() Action {
			snap := snapSig.Get()
			if snap == nil || snap.actions == nil {
				return Action{}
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
			busy := ui.NewMemo(func() bool { return readAction().Busy })
			b := button.Button(func() string {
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
			}).Disabled(func() bool {
				a := readAction()
				return a.Disabled || a.OnClick == nil
			}).Style(
				s.MaxWidth(actionMaxWidth),
				s.MinWidth(0),
				s.Shrink(1),
			)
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
	exitingSig *ui.Signal[bool],
	disabled ui.Reader[bool],
	peekCount func() int,
	onClear func(),
) {
	b := button.IconButton(func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectionBarClear", nil)
	}, icons.X(), button.Style{
		Variant:  button.Quiet,
		Size:     button.Small,
		IconOnly: true,
	}).Disabled(onClear == nil)
	if onClear != nil {
		mount.BindFocusedClick(b, func() bool {
			return !disabled.Peek() && !exitingSig.Peek() && peekCount() > 0
		}, onClear)
	}
}
