package buttonface

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// BindToggle exposes a host-controlled pressed state without owning clicks
// or tying the state to the visibility of an expanding label.
func BindToggle(el ui.Element, pressed prop.Bool) {
	el.Role(ui.RoleToggleButton).Checked(pressed)
}
