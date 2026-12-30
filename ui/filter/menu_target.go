package filter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filtercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

// A zero key opens the field picker. A chip owns a single value stage.
type menuTarget struct {
	anchor ui.Element
	shown  ui.Reader[bool]
	key    filtercore.ConditionKey
}

func (t menuTarget) chip() bool { return t.key.Occurrence > 0 }

// MenuBase may open on the same pointer press that dismisses a chip.
// Observe the owner so switching still starts a new session when Open stays true.
func (env *filterEnv) menuOwner() menuTarget {
	if env.addOpen.Get() {
		return menuTarget{anchor: env.addSlot.Peek()}
	}
	return env.edit.Get()
}

func (env *filterEnv) menuOpenNow() bool {
	return env.addOpen.Peek() || env.edit.Peek().chip()
}

func (env *filterEnv) clearOpen() {
	env.addOpen.Set(false)
	env.edit.Set(menuTarget{})
}

func (env *filterEnv) focusTrigger(key filtercore.ConditionKey) {
	if env.isAddDisabledNow() || !env.gate.Peek().CanAct() {
		return
	}
	if chip := env.chips[key]; chip != nil && chip.body.Valid() {
		if _, ok := env.editableField(key); ok {
			chip.body.Focus()
			return
		}
	}
	if add := env.addSlot.Peek(); add.Valid() {
		add.Focus()
	}
}

func (env *filterEnv) editableField(key filtercore.ConditionKey) (string, bool) {
	fc := fieldCatalog(env.fieldsSnap)
	cc := conditionCatalog(env.condsSnap)
	return key.EditableField(&fc, &cc)
}

// Source watchers run before Show disposes the old button.
func (env *filterEnv) recoverChipFocus() {
	key := env.focusedChip
	if chip := env.chips[key]; chip == nil || !ui.Untrack(chip.body.Focused) {
		return
	}
	if _, ok := env.editableField(key); !ok {
		env.focusTrigger(filtercore.ConditionKey{})
	}
}

func (env *filterEnv) bindChip(target menuTarget, body ui.Element, expanded func() bool) {
	key := target.key
	buttons := env.chips[key]
	buttons.body = body
	body.OnFocus(func(focused bool) {
		if focused {
			env.focusedChip = key
		} else if env.focusedChip == key {
			env.focusedChip = filtercore.ConditionKey{}
		}
	})
	ui.OnCleanup(func() {
		if buttons.body != body {
			return
		}
		buttons.body = ui.Element{}
		if env.chips[key] == buttons && env.focusedChip == key {
			env.focusedChip = filtercore.ConditionKey{}
		}
	})
	// Record visibility with the chip so keyboard confirmation does not
	// depend on the first paint of a newly mounted popup.
	target.shown = target.anchor.InView(ui.InViewOptions{})
	env.escape.Bind(body)
	body.HasPopup(ui.PopupMenu).Expanded(expanded)
	open := func() {
		if env.edit.Peek() == target {
			env.closeMenu(false, true)
			return
		}
		env.openClickMenu(target, false)
	}
	blocked := mount.GuardTargetRelease(body, func() func() bool { return env.captureConditions() })
	body.OnClick(func() {
		if !blocked() {
			open()
		}
	})
	body.OnKey(func(k ui.KeyEvent) bool {
		if repeatActivation(k) {
			return true
		}
		if k.Mods != 0 || k.Key != ui.KeyDown || !ui.Untrack(body.Focused) {
			return false
		}
		if !k.Repeat {
			open()
		}
		return true
	})
}

func mountChipMenu(env *filterEnv) {
	ui.DynamicOn(env.edit.Get, func(target menuTarget) {
		if !target.chip() {
			return
		}
		ui.Watch(target.shown.Get, func(inView, _ bool) {
			if !inView && env.edit.Peek() == target {
				env.closeMenu(true, false)
			}
		})
		mountClickMenu(env, target, func() bool { return target.anchor.Valid() && target.shown.Peek() && env.gate.Peek().CanAct() })
	})
}
