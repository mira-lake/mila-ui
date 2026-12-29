package appearance

import (
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	uimount "github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type messages string

func (m messages) text(key string) string {
	return i18n.TextFor(string(m), key, nil)
}

type zeroAppearanceReader struct{}

// Get returns the zero AppearanceOptions value.
func (zeroAppearanceReader) Get() theme.AppearanceOptions { return theme.AppearanceOptions{} }

// Peek returns the zero AppearanceOptions value.
func (zeroAppearanceReader) Peek() theme.AppearanceOptions { return theme.AppearanceOptions{} }

type zeroSettingsReader struct{}

// Get returns the zero SettingsValue.
func (zeroSettingsReader) Get() SettingsValue { return SettingsValue{} }

// Peek returns the zero SettingsValue.
func (zeroSettingsReader) Peek() SettingsValue { return SettingsValue{} }

type controls struct {
	cWeak       weak.Pointer[ui.Context]
	alive       *bool
	nilValue    bool
	host        ui.Element
	probe       ui.Element
	effDisabled ui.Reader[bool]
}

func newControls(host ui.Element, nilValue bool) *controls {
	u := &controls{
		cWeak:    weak.Make(ui.Current()),
		alive:    uimount.Alive(),
		nilValue: nilValue,
		host:     host,
	}
	if !nilValue && host.Valid() {
		u.probe = paintutil.DisabledProbe(host)
		u.effDisabled = paintutil.EffectiveDisabled(host)
	}
	ui.OnCleanup(func() {
		u.host = ui.Element{}
		u.probe = ui.Element{}
	})
	return u
}

func (u *controls) context() *ui.Context {
	if u == nil {
		return nil
	}
	return u.cWeak.Value()
}

func (u *controls) locale() messages {
	return messages(i18n.ResolveLocaleIn(u.context()))
}

func (u *controls) label(key string) prop.Text {
	return func() string { return u.locale().text(key) }
}

func (u *controls) title(key string, text prop.Text) prop.Text {
	if text == nil {
		return u.label(key)
	}
	return func() string {
		if v := text(); v != "" {
			return v
		}
		return u.locale().text(key)
	}
}

func (u *controls) mountedSync() bool {
	if u == nil || !*u.alive || u.nilValue || !u.host.Valid() {
		return false
	}
	ui.Flush()
	return *u.alive && u.host.Valid()
}

func (u *controls) disabledSync() bool {
	if !u.mountedSync() {
		return true
	}
	if !u.probe.Valid() {
		return u.effDisabled != nil && u.effDisabled.Peek()
	}
	if !paintutil.DisabledNow(u.host, u.probe) {
		return false
	}
	_, _, ok := u.host.WindowToLocal(0, 0)
	return ok || (u.effDisabled != nil && u.effDisabled.Peek())
}

func (u *controls) enabled() bool {
	return !u.disabledSync()
}

func (u *controls) enabledPeek() bool {
	if u == nil || !*u.alive || u.nilValue || !u.host.Valid() {
		return false
	}
	return u.effDisabled == nil || !u.effDisabled.Peek()
}

func (u *controls) action(btn ui.Element, fn func()) func() {
	blocked := uimount.GuardSelfRelease(btn)
	return func() {
		if blocked() || !u.enabled() {
			return
		}
		fn()
	}
}
