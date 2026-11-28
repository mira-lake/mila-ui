package overlay

import "testing"

func TestHoldEscapeUntilRelease(t *testing.T) {
	check := func(held *bool, down, want bool) {
		t.Helper()
		armed := held != nil && *held
		sampled := false
		got := HoldEscapeUntilRelease(held, func() bool {
			sampled = true
			return down
		})
		if got != want || sampled != armed {
			t.Fatalf("armed=%t down=%t: suppress=%t sampled=%t, want %t, %t", armed, down, got, sampled, want, armed)
		}
	}
	check(nil, true, false)
	held := true
	check(&held, false, false) // Mounted with Escape up.
	check(&held, true, false)
	held = true // A new opening while Escape is down.
	check(&held, true, true)
	check(&held, true, true)
	check(&held, false, false)
	check(&held, true, false)
	held = true
	if HoldEscapeUntilRelease(&held, nil) || held {
		t.Fatal("missing keyboard sample left Escape held")
	}
}
