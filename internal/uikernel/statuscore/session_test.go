package statuscore

import "testing"

func TestSessionObservationsAndVisualPhases(t *testing.T) {
	for _, tc := range []struct {
		input, observation, phase Tone
		unread, blank, chromatic  bool
		softMix                   float32
	}{
		{Idle, Idle, Idle, false, true, false, 1}, {Idle, Unread, Unread, true, true, true, .5},
		{Unread, Unread, Unread, false, true, true, .5}, {Running, Running, Running, true, false, true, .5},
		{Waiting, Waiting, Waiting, true, false, true, .72}, {Interrupting, Interrupting, Running, false, false, true, .5},
		{Agents, Agents, Agents, false, false, true, .5}, {Error, Error, Error, true, false, true, .72},
		{Hibernated, Hibernated, Hibernated, true, true, false, 1}, {Offline, Offline, Offline, false, true, false, 1},
		{Unknown, Unknown, Unknown, false, false, false, 1}, {"", Unknown, Unknown, true, false, false, 1},
		{"unrecognized", Unknown, Unknown, false, false, false, 1},
	} {
		got := tc.input.Effective(tc.unread)
		if got != tc.observation || tc.input.HasUnread(tc.unread) != (tc.unread || tc.input == Unread) {
			t.Fatalf("observation for %q, unread=%t: %q", tc.input, tc.unread, got)
		}
		if got.MinimalBlank() != tc.blank {
			t.Errorf("minimal blank for %q = %t", got, got.MinimalBlank())
		}
		soft := got.Dot(Soft)
		if soft != (Dot{Tone: tc.phase, Chromatic: tc.chromatic, MarkMix: tc.softMix, PauseMix: .65}) {
			t.Errorf("soft %q = %+v", got, soft)
		}
		for _, sat := range []Saturation{standard, Monochrome, 100} {
			d := got.Dot(sat)
			if d.Tone != tc.phase || d.Chromatic != tc.chromatic || d.Monochrome != (sat == Monochrome) || d.MarkMix != 1 || d.PauseMix != 1 {
				t.Errorf("full %q, saturation %d = %+v", got, sat, d)
			}
		}
	}
}

func TestRuntimeLabelsAndBadgeCounts(t *testing.T) {
	for _, tc := range []struct{ kind, profile, want string }{
		{"agent", "ignored", "Agent"}, {"cli", "", "CLI"}, {"exec", "", "Exec"},
		{"shell", "  zsh\t", "zsh"}, {"shell", "\u2003", "Shell"}, {"", "profile", ""}, {"unknown", "", ""},
	} {
		if got := RuntimeText(tc.kind, tc.profile); got != tc.want {
			t.Errorf("RuntimeText(%q,%q) = %q, want %q", tc.kind, tc.profile, got, tc.want)
		}
	}
	for _, tc := range []struct {
		count, limit int
		want         string
	}{
		{0, 0, "0"}, {1, -1, "1"}, {99, 0, "99"}, {100, 0, "99+"}, {8, 8, "8"}, {9, 8, "8+"},
	} {
		if got := badgeCount(tc.count, tc.limit); got != tc.want {
			t.Errorf("badgeCount(%d,%d) = %q, want %q", tc.count, tc.limit, got, tc.want)
		}
	}
}
