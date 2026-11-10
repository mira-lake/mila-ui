package mila

import "testing"

func TestG13FixedConfigAndIntervals(t *testing.T) {
	if len(nativeConfigGroups) != 4 {
		t.Fatal("fixed groups lost")
	}
	seen := map[string]bool{}
	for _, g := range nativeConfigGroups {
		for _, f := range g.Fields {
			if seen[f.ID] {
				t.Fatal("duplicate")
			}
			seen[f.ID] = true
		}
	}
	for _, v := range []string{"1", "0.125"} {
		if nativeCapacityError(v) != "" {
			t.Fatal(v)
		}
	}
	for _, v := range []string{"", "-1", "1/2", "NaN", "0"} {
		if nativeCapacityError(v) == "" {
			t.Fatal(v)
		}
	}
	got := appendCurrent([]string{"official"}, "outside")
	if len(got) != 2 || got[1] != "outside" {
		t.Fatal("lost outside model")
	}
}
