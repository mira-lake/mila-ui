package quotapool

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
)

func TestQuotaCollectionKeys(t *testing.T) {
	id := strings.Repeat("pool\n\x00", 128)
	rail := snapshot([]Pool{{}, {ID: id}, {ID: id}, {ID: "short"}})
	card, _ := metercore.ResolveOccurrenceKeys(nil, nil, []string{"", id, id, "short"})
	valid := regexp.MustCompile(`^quota-(rail|card)-h-[0-9a-f]{16}$`)
	seen := make(map[string]bool)
	for i, key := range rail.keys {
		source := rail.sources[key]
		if source != rail.rows[i].Key || key != railRowKey(source).String() {
			t.Fatalf("lost source for row %d", i)
		}
		r, c := railRowKey(source), cardRowKey(card[i])
		if metercore.RailSource(r) != source || metercore.OccurrenceKey(c) != card[i] {
			t.Fatalf("lost row identity at %d", i)
		}
		for _, k := range []fmt.Stringer{r, c} {
			got := fmt.Sprint(k)
			if !valid.MatchString(got) || seen[got] {
				t.Errorf("invalid or repeated %T key %q", k, got)
			}
			seen[got] = true
		}
	}
	if seen[fmt.Sprint(railRowKey{})] {
		t.Fatal("absent source matched a mounted pool")
	}
}
