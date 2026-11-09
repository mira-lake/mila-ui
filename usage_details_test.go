package mila

import "testing"

func TestUsageDetailPageTarget(t *testing.T) {
	var s UsageDetailsState
	ref := UsageRef{Window: "w", Source: "a", Version: "1"}
	q := UsageDetailQuery{Day: "2024-02-29", Model: "same", Session: "a", Page: 1, PageSize: 20}
	old := s.Begin(ref, q)
	next := q
	next.Page = 2
	r := s.Begin(ref, next)
	if s.Apply(old, UsageDetailSnapshot{}, "") {
		t.Fatal("old page accepted")
	}
	data := UsageDetailSnapshot{Rows: []UsageDetailRow{{ID: "a", Tokens: "99999999999999999999999"}}, Total: -1, HasMore: true, Sampled: "original"}
	if !s.Apply(r, data, "") {
		t.Fatal("page rejected")
	}
	data.Rows[0].Tokens = "changed"
	r = s.Begin(ref, next)
	s.Apply(r, UsageDetailSnapshot{}, "failed")
	if s.Snapshot.Rows[0].Tokens != "99999999999999999999999" || s.Snapshot.Sampled != "original" {
		t.Fatal("failed refresh lost snapshot")
	}
	r = s.Begin(ref, next)
	s.Close()
	if s.Apply(r, data, "") {
		t.Fatal("disposed accepted")
	}
}
