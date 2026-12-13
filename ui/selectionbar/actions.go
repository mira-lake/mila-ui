package selectionbar

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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

// actionButtons renders each host action as a keyed native button. Comparable
// string keys drive ui.For so non-nil OnClick closures never force spurious
// row remounts, while the visible label and callbacks update in place.
func actionButtons(
	snapSig *ui.Signal[barSnapshot],
	exitingSig *ui.Signal[bool],
	reduced ui.Reader[bool],
	probe *paintutil.HostProbe,
	readCount func() int,
	readActions func() []Action,
	o Options,
) {
	indexMemo := ui.NewMemoFunc(func() *actionIndex {
		actions := snapSig.Get().actions
		keys := make([]string, len(actions))
		byID := make(map[string]Action, len(actions))
		for i, a := range actions {
			k := selectionActionKey(i, a.ID)
			keys[i] = k
			byID[k] = a
		}
		return &actionIndex{keys: keys, byID: byID}
	}, nil)

	ui.For[string, string](func() []string { return indexMemo.Get().keys }, func(k string) string { return k }, func(key string) {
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

		guard := mount.GuardPress(b, probe, nil, nil)
		b.OnClick(func() {
			if !guard.AllowClick() || exitingSig.Peek() || ui.Untrack(readCount) <= 0 {
				return
			}
			a := peekAction()
			if o.ActionsFunc != nil {
				live := readers.UntrackValue(readActions)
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
	probe *paintutil.HostProbe,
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
		guard := mount.GuardPress(b, probe, nil, nil)
		b.OnClick(func() {
			if !guard.AllowClick() || exitingSig.Peek() || ui.Untrack(readCount) <= 0 {
				return
			}
			o.OnClear()
		})
	}
}
