package threadpanel_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func TestWideSplitThresholdPositive(t *testing.T) {
	if threadpanel.WideSplitThreshold <= 0 {
		t.Fatalf("WideSplitThreshold = %v, want > 0", threadpanel.WideSplitThreshold)
	}
}
