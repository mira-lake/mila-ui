package pathpicker

import "github.com/mira-lake/mila-ui/ui/spinner"

// loadingIndicator mounts the shared spinner, freezing its orbit under reduced
// motion or when the picker is unavailable.
func (h *binding) loadingIndicator() {
	spinner.Spinner(spinner.Options{Size: spinner.Small}).
		Disabled(func() bool { return h.reduced.Get() || h.view.Get().disabled }).
		DimDisabled(false).
		AccessHidden(true)
}
