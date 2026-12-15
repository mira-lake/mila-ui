package numberinput

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
)

func toCoreDisplayKeyEvent(ev ui.KeyEvent) (inputcore.DisplayEvent, bool) {
	if ev.Mods != 0 && !(ev.Mods == ui.Shift && (ev.Key == ui.KeyUp || ev.Key == ui.KeyDown)) {
		return inputcore.DisplayEvent{}, false
	}
	shift := ev.Mods == ui.Shift
	switch ev.Key {
	case ui.KeyUp:
		return inputcore.DisplayEvent{Kind: inputcore.DisplayKeyUp, Shift: shift}, true
	case ui.KeyDown:
		return inputcore.DisplayEvent{Kind: inputcore.DisplayKeyDown, Shift: shift}, true
	case ui.KeyPageUp:
		return inputcore.DisplayEvent{Kind: inputcore.DisplayKeyPageUp, Shift: shift}, true
	case ui.KeyPageDown:
		return inputcore.DisplayEvent{Kind: inputcore.DisplayKeyPageDown, Shift: shift}, true
	case ui.KeyHome:
		return inputcore.DisplayEvent{Kind: inputcore.DisplayKeyHome, Shift: shift}, true
	case ui.KeyEnd:
		return inputcore.DisplayEvent{Kind: inputcore.DisplayKeyEnd, Shift: shift}, true
	case ui.KeyEnter:
		return inputcore.DisplayEvent{Kind: inputcore.DisplayKeyEnter, Shift: shift}, true
	case ui.KeySpace:
		return inputcore.DisplayEvent{Kind: inputcore.DisplayKeySpace, Shift: shift}, true
	default:
		return inputcore.DisplayEvent{}, false
	}
}

func projectLocalX(el ui.Element, ev ui.PointerEvent) float32 {
	if el.Valid() {
		if lx, _, ok := el.WindowToLocal(ev.Window.X, ev.Window.Y); ok {
			return lx
		}
	}
	return ev.X
}
