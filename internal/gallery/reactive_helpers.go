package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// memoVersion drives a cached projection on the single shared ui.Memo[uint64]
// without instantiating per-type generic Memo wrappers.
func memoVersion(update func() bool) *ui.Memo[uint64] {
	var ver uint64
	return ui.NewMemo(func() uint64 {
		if update() {
			ver++
		}
		return ver
	})
}

type appearanceSettingsMemo struct {
	m   *ui.Memo[uint64]
	cur appearance.SettingsValue
	has bool
}

func (c *appearanceSettingsMemo) Get() appearance.SettingsValue  { c.m.Get(); return c.cur }
func (c *appearanceSettingsMemo) Peek() appearance.SettingsValue { c.m.Peek(); return c.cur }

func memoAppearanceSettings(fn func() appearance.SettingsValue) ui.Reader[appearance.SettingsValue] {
	c := &appearanceSettingsMemo{}
	c.m = memoVersion(func() bool {
		next := fn()
		if !c.has || next != c.cur {
			c.cur, c.has = next, true
			return true
		}
		return false
	})
	return c
}

type appearanceOptionsMemo struct {
	m   *ui.Memo[uint64]
	cur theme.AppearanceOptions
	has bool
}

func (c *appearanceOptionsMemo) Get() theme.AppearanceOptions  { c.m.Get(); return c.cur }
func (c *appearanceOptionsMemo) Peek() theme.AppearanceOptions { c.m.Peek(); return c.cur }

func memoAppearanceOptions(fn func() theme.AppearanceOptions) ui.Reader[theme.AppearanceOptions] {
	c := &appearanceOptionsMemo{}
	c.m = memoVersion(func() bool {
		next := fn()
		if !c.has || next != c.cur {
			c.cur, c.has = next, true
			return true
		}
		return false
	})
	return c
}
