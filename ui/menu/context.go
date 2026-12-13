package menu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// ContextMenuOptions describes the shared menu beside an existing target. Native
// context placement follows the pointer, or the target for keyboard entry;
// there is no hover trigger or requested side. Disabled suppresses the menu
// without disabling the target's other interactions. Optional *Func fields
// override their static counterparts reactively when non-nil.
type ContextMenuOptions struct {
	Label            string
	LabelFunc        func() string
	Title            string
	TitleFunc        func() string
	Detail           string
	DetailFunc       func() string
	HeaderIcon       *ui.SVG
	HeaderIconFunc   func() *ui.SVG
	Width            float32
	WidthFunc        func() float32
	MaxHeight        float32
	MaxHeightFunc    func() float32
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	// TrailingIconMode configures how Entry.TrailingIcon renders at rest and on highlight.
	TrailingIconMode     TrailingIconMode
	TrailingIconModeFunc func() TrailingIconMode
	// TargetFunc optionally swaps the context target element reactively while mounted.
	TargetFunc func() ui.Element
	// OpenFunc optionally swaps the bound *ui.Signal[bool] reactively while mounted.
	OpenFunc func() *ui.Signal[bool]
	// OnDismiss runs when user interaction dismisses an open context menu
	// (Escape or outside press). Programmatic open.Set(false), unavailability
	// retirement, and leaf item activation do not invoke OnDismiss.
	OnDismiss func()
	OnAction  func(string)
}

// ContextMenu attaches the shared action menu to target. Right click, the
// platform context-menu key, and Shift+F10 open it natively. Opening does not
// invoke an action or change host selection. Make target focusable for keyboard
// entry. The host retains open and any check signals; it owns commands and
// execution.
func ContextMenu[V ui.ListValue[MenuGroup]](target ui.Element, open *ui.Signal[bool], groups V, o ContextMenuOptions) {
	mountContextMenu(target, open, readers.SplitList[MenuGroup](groups), o)
}

func mountContextMenu(target ui.Element, open *ui.Signal[bool], source readers.List[MenuGroup], o ContextMenuOptions) {
	if open == nil && o.OpenFunc == nil {
		return
	}
	readOpen, openDyn := readers.Option(open, o.OpenFunc)
	readTarget, targetDyn := readers.Option(target, o.TargetFunc)
	readGroups := readers.Replacement(source.Static, source.Live)

	if !openDyn && !targetDyn {
		mountContextMenuInstance(target, open, readGroups, o)
		return
	}

	var prevOpen *ui.Signal[bool]
	var tracker menucore.TargetTracker
	readers.WatchSnapshot(func() struct {
		op *ui.Signal[bool]
		tg ui.Element
	} {
		return struct {
			op *ui.Signal[bool]
			tg ui.Element
		}{op: readOpen(), tg: readTarget()}
	}, func(cur, prev struct {
		op *ui.Signal[bool]
		tg ui.Element
	}) {
		if prev.op != nil && prev.op != cur.op && prev.op.Peek() {
			prev.op.Set(false)
		}
		if tracker.Sync(cur.tg.ID()) && cur.op != nil && cur.op.Peek() {
			cur.op.Set(false)
		}
		prevOpen = cur.op
	})
	ui.OnCleanup(func() {
		if prevOpen != nil && prevOpen.Peek() {
			prevOpen.Set(false)
		}
	})

	ui.Dynamic(func() {
		curOpen := readOpen()
		curTarget := readTarget()
		if curOpen == nil || !curTarget.Valid() {
			return
		}
		mountContextMenuInstance(curTarget, curOpen, readGroups, o)
	})
}

func mountContextMenuInstance(
	target ui.Element,
	open *ui.Signal[bool],
	readGroups func() []MenuGroup,
	o ContextMenuOptions,
) {
	if open == nil {
		return
	}
	c := ui.Current()
	winHidden := c.WindowHidden()
	readDis, _ := readers.Option(o.Disabled, o.DisabledFunc)

	if !target.Valid() {
		if open.Peek() {
			open.Set(false)
		}
		return
	}

	targetProbe := observeMenuHost(target, true)
	dirReader := mount.WatchDirection(c, target)

	unavailMemo := ui.NewMemo(func() bool {
		return !target.Valid() || readDis() || winHidden.Get() || targetProbe.Get()
	})

	popupOpen := ui.NewSignal(false).OwnedWrite()
	alive := true
	desiredPopupOpen := false
	closedByAction := false

	setPopupOpen := func(v bool) {
		desiredPopupOpen = v
		if popupOpen.Peek() != v {
			popupOpen.Set(v)
		}
	}

	anchorAvail := func() bool {
		if !alive || !target.Valid() {
			return false
		}
		if winHidden.Peek() || ui.Untrack(readDis) {
			return false
		}
		if targetProbe.IsDisabledSync() || unavailMemo.Peek() {
			return false
		}
		return true
	}

	retireAnchor := func() {
		if !alive {
			return
		}
		desiredPopupOpen = false
		if open.Peek() {
			open.Set(false)
		}
		setPopupOpen(false)
	}

	ui.OnCleanup(func() {
		alive = false
		if open.Peek() {
			open.Set(false)
		}
		if popupOpen.Peek() {
			popupOpen.Set(false)
		}
	})

	catcher, ok := tryMountDisposableCatcher(target, unavailMemo)
	if !ok {
		if open.Peek() {
			open.Set(false)
		}
		return
	}

	m := ui.ContextMenuBase(catcher, popupOpen)
	buildPopupInternal(c, m, readGroups, Options{
		Label:                o.Label,
		LabelFunc:            o.LabelFunc,
		Title:                o.Title,
		TitleFunc:            o.TitleFunc,
		Detail:               o.Detail,
		DetailFunc:           o.DetailFunc,
		HeaderIcon:           o.HeaderIcon,
		HeaderIconFunc:       o.HeaderIconFunc,
		Width:                o.Width,
		WidthFunc:            o.WidthFunc,
		MaxHeight:            o.MaxHeight,
		MaxHeightFunc:        o.MaxHeightFunc,
		ReduceMotion:         o.ReduceMotion,
		ReduceMotionFunc:     o.ReduceMotionFunc,
		TrailingIconMode:     o.TrailingIconMode,
		TrailingIconModeFunc: o.TrailingIconModeFunc,
		OnAction:             o.OnAction,
	}, false, nil, nil, dirReader, func() {
		closedByAction = true
	}, anchorAvail, retireAnchor)

	ui.Show(func() bool {
		return alive && target.Valid() && target.FocusWithin() && !unavailMemo.Get()
	}, func() {
		openByKey := func() {
			if !anchorAvail() {
				return
			}
			if !popupOpen.Peek() {
				popupOpen.Set(true)
			}
		}
		ui.Shortcut(0, ui.KeyContextMenu, openByKey)
		ui.Shortcut(ui.Shift, ui.KeyF10, openByKey)
	})

	ui.Show(popupOpen, func() {
		overlay.WatchAnchorWith(target, overlay.WatchAnchorOptions{
			Open:     popupOpen,
			Disabled: unavailMemo,
			Discard: func() {
				if !alive {
					return
				}
				desiredPopupOpen = false
				if open.Peek() {
					open.Set(false)
				}
			},
		})
	})

	readers.WatchSnapshot(func() [2]bool {
		return [2]bool{open.Get(), unavailMemo.Get()}
	}, func(next, _ [2]bool) {
		if !alive {
			return
		}
		if next[1] {
			if open.Peek() {
				open.Set(false)
			}
			setPopupOpen(false)
			return
		}
		setPopupOpen(next[0])
	})

	ui.Watch(popupOpen.Get, func(cur, prev bool) {
		if !alive || cur == desiredPopupOpen {
			return
		}
		if cur && !prev {
			if !anchorAvail() {
				setPopupOpen(false)
				return
			}
			desiredPopupOpen = true
			if !open.Peek() {
				open.Set(true)
			}
			return
		}
		if prev && !cur {
			desiredPopupOpen = false
			wasAction := closedByAction
			closedByAction = false
			if open.Peek() {
				open.Set(false)
			}
			if !wasAction && o.OnDismiss != nil && anchorAvail() {
				o.OnDismiss()
			}
			if open.Peek() && anchorAvail() {
				setPopupOpen(true)
			}
		}
	})
}
