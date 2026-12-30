package filter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filtercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// A zero key opens the field picker. A chip owns a single value stage.
type menuTarget struct {
	anchor  ui.Element
	trigger ui.Element
	key     filtercore.ConditionKey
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

func (env *filterEnv) menuOpen() bool {
	return env.addOpen.Get() || env.edit.Get().chip()
}

func (env *filterEnv) clearOpen() {
	env.addOpen.Set(false)
	env.edit.Set(menuTarget{})
}

func (env *filterEnv) focusTrigger(target menuTarget) {
	if env.isAddDisabledNow() || !env.gate.Peek().CanAct() {
		return
	}
	if target.chip() && target.trigger.Valid() && env.canEditChip(target.key) {
		target.trigger.Focus()
		return
	}
	if add := env.addSlot.Peek(); add.Valid() {
		add.Focus()
	}
}

func (env *filterEnv) canEditChip(key filtercore.ConditionKey) bool {
	v, ok := conditionByKey(env.condsSnap, key)
	if !ok {
		return false
	}
	fc := fieldCatalog(env.fieldsSnap)
	cc := conditionCatalog(env.condsSnap)
	_, _, editable := key.ValueContext(&fc, filtercore.FindFieldIndex(&fc, v.Field), &cc)
	return editable
}

func (env *filterEnv) bindChip(target menuTarget) {
	body := target.trigger
	env.escape.Bind(body)
	body.HasPopup(ui.PopupMenu).Expanded(func() bool { return env.edit.Get() == target })
	open := func() {
		if env.isAddDisabledNow() || !env.gate.Peek().CanAct() || !env.canChange() {
			return
		}
		if env.edit.Peek() == target {
			env.closeMenu(false, true)
			return
		}
		live := readers.UntrackValue(env.readConditions)
		if !conditionsEqual(live, env.condsSnap) || !fieldsEqual(readers.UntrackValue(env.readFields), env.fieldsSnap) {
			return
		}
		v, ok := conditionByKey(live, target.key)
		if !ok {
			return
		}
		env.openClickMenu(target, v.Field, false)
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
		available := overlay.WatchAnchorWith(target.anchor, overlay.WatchAnchorOptions{
			Disabled: env.effectiveDisabled,
			Discard: func() {
				if env.edit.Peek() == target {
					env.closeMenu(true, false)
				}
			},
		})
		mountClickMenu(env, target, available)
	})
}
