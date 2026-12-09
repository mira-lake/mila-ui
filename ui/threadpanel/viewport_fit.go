package threadpanel

import "github.com/egoist/mygo/ui"

// resolveViewportFitHeight returns the committed height of handle when positive,
// falling back to the current context window height before layout commits.
func resolveViewportFitHeight(c *ui.Context, handle ui.Handle) float32 {
	availH := handle.Bounds(c).H
	if availH <= 0 {
		_, availH = c.Size()
	}
	return availH
}

// viewportFitSection describes one auto-managed section participating in a
// synchronized three-tier viewport budget pass.
type viewportFitSection struct {
	open    *bool
	total   int
	limit   *int
	minKeep int
	cost    func(quota int) float32
}

type viewportFitConfig struct {
	remaining      float32
	minQuota       int
	maxQuota       int
	foldOnOverflow bool
}

// fitViewportSections applies a three-tier vertical budget policy to sections:
// Tier 0 expands every section completely when full heights fit within remaining;
// Tier 1 picks the largest synchronized equal quota in [minQuota, maxQuota];
// Tier 2 either folds all sections in sync (when foldOnOverflow is true) or
// keeps each section's minKeep floor.
func fitViewportSections(sections []viewportFitSection, cfg viewportFitConfig) {
	if len(sections) == 0 {
		return
	}

	var fullTotal float32
	for _, sec := range sections {
		fullTotal += sec.cost(0)
	}
	if cfg.remaining >= fullTotal {
		for _, sec := range sections {
			if sec.open != nil {
				*sec.open = true
			}
			*sec.limit = 0
		}
		return
	}

	for k := cfg.maxQuota; k >= cfg.minQuota; k-- {
		var sum float32
		for _, sec := range sections {
			sum += sec.cost(k)
		}
		if sum <= cfg.remaining {
			for _, sec := range sections {
				if sec.open != nil {
					*sec.open = true
				}
				if k < sec.total {
					*sec.limit = k
				} else {
					*sec.limit = 0
				}
			}
			return
		}
	}

	if cfg.foldOnOverflow {
		for _, sec := range sections {
			if sec.open != nil {
				*sec.open = false
			}
			*sec.limit = 0
		}
		return
	}

	for _, sec := range sections {
		if sec.open != nil {
			*sec.open = true
		}
		if sec.minKeep > 0 && sec.total > sec.minKeep {
			*sec.limit = sec.minKeep
		} else {
			*sec.limit = 0
		}
	}
}
