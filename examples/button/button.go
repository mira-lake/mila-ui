// Package buttonexamples contains canonical, compilable Mila UI button usage examples.
package buttonexamples

import "github.com/mira-lake/mila-ui/ui/button"

// Button01 demonstrates standard button variants, sizes, and disabled state.
//
//mila:example Button-01
func Button01(save, cancel, deferAction, remove, run func()) {
	// Variants
	for _, action := range []struct {
		key     string
		label   string
		variant button.Variant
		run     func()
	}{
		{"variant-primary", "Save", button.Primary, save},
		{"variant-neutral", "Cancel", button.Neutral, cancel},
		{"variant-quiet", "Later", button.Quiet, deferAction},
		{"variant-danger", "Remove", button.Danger, remove},
	} {
		button.Button(action.label, button.Options{
			Style: button.Style{Variant: action.variant},
		}).Key(action.key).OnClick(action.run)
	}

	// Sizes
	for _, item := range []struct {
		key   string
		label string
		size  button.Size
	}{
		{"size-small", "Compact", button.Small},
		{"size-medium", "Standard", button.Medium},
		{"size-large", "Comfortable", button.Large},
	} {
		button.Button(item.label, button.Options{
			Style: button.Style{Size: item.size},
		}).Key(item.key).OnClick(run)
	}

	// Disabled
	button.Button("Save unavailable", button.Options{}).Disabled(true)
}
