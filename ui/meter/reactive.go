package meter

import (
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

func floatSource(value any) (func() float64, bool) {
	return readers.MemoFloat64(value)
}
