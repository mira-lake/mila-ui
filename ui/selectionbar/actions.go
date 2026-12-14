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
		k := base
		if dup := seen[base]; dup > 0 {
			k = base + "#" + strconv.Itoa(dup)
		}
		seen[base]++
		keys[i] = k
		byID[k] = a
	}
	return &actionIndex{keys: keys, byID: byID}
}

// bindClickFocusCheck records whether a primary press acquired focus on b and
// rejects the matching release if a non-primary button stole capture or focus
// dropped mid-press (for example when an ancestor became disabled before the
// next layout pass).
func bindClickFocusCheck(b ui.Element) func() bool {
	c := ui.Current()
	alive := mount.Alive()
	var (
		pointerActive   bool
		primaryDown     bool
		pressedFocused  bool
		awaitingRelease bool
		clearPosted     bool
	)
	scheduleClear := func() {
		if clearPosted {
			return
		}
		clearPosted = true
		c.Post(func() {
			clearPosted = false
			if *alive && !awaitingRelease {
				pointerActive = false
				primaryDown = false
				pressedFocused = false
			}
		})
	}
	obsMounted := mount.ObserveRelease(b, func(ev ui.InputEvent) {
		if ev.Button == 0 {
			switch ev.Kind {
			case ui.InputPointerDown:
				awaitingRelease = true
			case ui.InputPointerUp:
				awaitingRelease = false
			}
		}
	})
	b.OnPress(func(down bool) {
		if !down && awaitingRelease {
			primaryDown = false
			awaitingRelease = false
			scheduleClear()
		}
	})
	b.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pointerActive = true
			primaryDown = ev.Button == 0
			pressedFocused = primaryDown && ui.Untrack(b.Focused)
		case ui.PointerCancel:
			pointerActive = false
			primaryDown = false
			pressedFocused = false
			awaitingRelease = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				primaryDown = false
			}
			scheduleClear()
		}
	})
	return func() bool {
		if !pointerActive {
			return true
		}
		pointerActive = false
		ok := primaryDown && (!obsMounted || !awaitingRelease) && (!pressedFocused || ui.Untrack(b.Focused))
		primaryDown = false
		pressedFocused = false
		awaitingRelease = false
		return ok
	}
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
			b := button.Button(func() string {
				return readAction().Label
			}, button.Options{
				Style: button.Style{
					Size:    button.Small,
					Variant: v,
					Busy: func() bool {
						return readAction().Busy
					},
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

			checkClick := bindClickFocusCheck(b)
			b.OnClick(func() {
				if !checkClick() || disabled.Peek() || exitingSig.Peek() || peekCount() <= 0 {
					return
				}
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
		checkClick := bindClickFocusCheck(b)
		b.OnClick(func() {
			if !checkClick() || disabled.Peek() || exitingSig.Peek() || peekCount() <= 0 {
				return
			}
			onClear()
		})
	}
}
