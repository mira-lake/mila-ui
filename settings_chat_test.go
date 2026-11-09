package mila

import "testing"

func TestSettingsChatStatisticsOriginalLocations(t *testing.T) {
	s := ChatSettingsState{}
	for i, l := range []string{"working", "round", "session"} {
		s.Statistics[i] = NewStatisticsPreferences("display-owner", l, 3, nil)
	}
	r := s.Statistics[0].Snapshot()
	if s.Statistics[1].Receive(r, Confirmed, "wrong location") {
		t.Fatal("cross-location receipt accepted")
	}
}
