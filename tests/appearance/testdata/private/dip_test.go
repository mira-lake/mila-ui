package appearance

import "testing"

func TestFormatDIP(t *testing.T) {
	for size, want := range map[float32]string{14: "14 DIP", 13.9995: "14 DIP", 14.25: "14.25 DIP"} {
		if got := formatDIP(size); got != want {
			t.Errorf("formatDIP(%g) = %q, want %q", size, got, want)
		}
	}
}
