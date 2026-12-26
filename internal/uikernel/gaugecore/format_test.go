package gaugecore_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/gaugecore"
)

func TestUnchangedReadoutAllocations(t *testing.T) {
	var text string
	count := testing.AllocsPerRun(100, func() {
		text = gaugecore.FormatReading(10.01, .1001, "°C", 0, text)
	})
	if count != 0 || text != "10°C" {
		t.Fatalf("text %q, %g allocations", text, count)
	}
}
