// Package progressringexamples contains canonical, compilable Mila UI progress ring usage examples.
package progressringexamples

import (
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// ProgressRing01 demonstrates a segmented progress ring with an active step and centered counter.
//
//mila:example ProgressRing-01
func ProgressRing01() {
	progressring.Ring(5, 3, progressring.Options{
		InProgress: func() int { return 1 },
		Size:       progressring.Large,
		Center:     prop.Str("3"),
	})
}
