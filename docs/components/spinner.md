# Arc glow spinner

`Spinner-01` under **Feedback & Status → Spinner** presents a small indeterminate
loading circle: a crisp arc, a close halo and a wider faint tail. It uses the
host's loading fact; drawing does not start work, finish tasks or report a
percentage. `TodoList-01` and the running phase of `StatusIndicator-01` consume it.

```go
package example

import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/spinner"
)

func Loading(c *ui.Context) {
    spinner.Spinner(c, spinner.Options{
        Size: spinner.Small,
        Color: c.Theme().Text,
        Label: "Saving changes",
    })
}
```

`XSmall`, `Small`, `Medium`, `Large` and `XLarge` are 12, 16, 20, 24 and 32 DIP.
Zero and unsupported size values use Medium. The returned element does not
shrink. Keep the preset geometry for the intended stroke/glow proportions.
XSmall uses a slightly stronger core for clarity at 12 DIP.

Color defaults to the theme's muted text. Pass the surrounding text color
explicitly, as above, to match a task or action label. `HideTrack` omits the
faint full-circle track. `Label` defaults to localized Loading; the progress role
has an indeterminate range (0, 1, -1). When adjacent text already exposes the
same status, call `.AccessHidden(true)` on the returned element. There is no
keyboard focus stop or interaction.

Regular motion is one orbit per 1.2 seconds, paced by the window's
`motion.Policy` (`motion.CadenceAmbient`: display refresh rate on GPU or
`Policy.MaxFPS`, defaulting to 30 FPS on software renderers). System or instance
`ReduceMotion` uses a six-second orbit with updates at most every 100 ms (and
still respects lower effective `Policy.MaxFPS` caps). Hidden/offscreen
indicators stop scheduling frames. Inactive windows and spinners under disabled
ancestors show a still arc, including when the disabled state takes effect at
paint time. Reactivation resumes from the shared frame clock. No timer,
goroutine, retained bitmap or background view rebuild is created by the component.

The Gallery shows all sizes, a text-row composition, track removal and reduced
motion. The current example code follows its settings. The AI Todo popup uses
the 16-DIP variant and keeps loading semantics on the original task row.
The task status indicator uses the same 16-DIP primitive in its existing accent
color and retains a static loader when its own reduced-motion contract applies.
Existing native spinners in unrelated component families are unchanged.

[Implementation](../../ui/spinner)
