package terrain_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/ui/terrain"
)

func BenchmarkActivityTerrainReplaceWeek(b *testing.B) {
	days := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	for _, profile := range []string{"zero", "mixed"} {
		hours := make([]terrain.TerrainHour, 168)
		for i := range hours {
			hours[i] = terrain.TerrainHour{ID: fmt.Sprint(i), Day: i / 24, Hour: i % 24}
			if profile == "mixed" {
				hours[i].Value = float64((i*47 + 9) % 41)
			}
		}
		for _, update := range []string{"reordered", "changed"} {
			b.Run(profile+"/"+update, func(b *testing.B) {
				other := slices.Clone(hours)
				if update == "changed" {
					other[0].Label = "First hour"
				}
				slices.Reverse(other)
				input := [2][]terrain.TerrainHour{hours, other}
				var s terrain.ActivityTerrainState
				if err := s.Replace(days, hours); err != nil {
					b.Fatal(err)
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := range b.N {
					if err := s.Replace(days, input[(i+1)%2]); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
