package composercore

import (
	"strings"
	"testing"
)

func rankCandidates(items []Candidate, query string, opts MatchOptions) []Match {
	return RankCandidates(len(items), func(i int) Candidate { return items[i] }, query, opts)
}

func TestRankCandidatesFieldScores(t *testing.T) {
	items := []Candidate{
		{Description: "ΒETA"},
		{Keywords: []string{"", "ΒETA"}},
		{Subtitle: "ΒETA"},
		{ShortToken: "ΒETA"},
		{Label: "ΒETA", Keywords: []string{"ΒETA"}},
		{Label: "βeta版"},
		{Label: "灯/Βeta"},
		{Label: "goΒeta"},
		{Label: "preβeta"},
		{Label: "β-e-t-a"},
		{Label: "Béta"},
	}
	want := []struct{ index, score int }{
		{4, 1120}, {3, 1090}, {2, 1060}, {1, 1040}, {0, 1015},
		{5, 919}, {6, 766}, {7, 766}, {8, 564}, {9, 410},
	}
	got := rankCandidates(items, "βEtA", MatchOptions{})
	if len(got) != len(want) {
		t.Fatalf("matches = %+v, want %d", got, len(want))
	}
	for i, w := range want {
		if got[i].SourceIndex != w.index || got[i].Score != w.score {
			t.Errorf("match %d = %+v, want source index %d with score %d", i, got[i], w.index, w.score)
		}
	}
}

func TestRankCandidatesLimitWithTiedTokens(t *testing.T) {
	items := []Candidate{
		{Label: "βeta", Keywords: []string{"表"}},
		{Label: "βeta", Keywords: []string{"表"}, RecentRank: 8},
		{Label: "βeta", Keywords: []string{"表"}, RecentRank: 8},
		{Label: "βeta", Keywords: []string{"表"}, Pinned: true},
		{Label: "βeta", Pinned: true},
	}
	got := rankCandidates(items, "  ΒETA\u2003表 ", MatchOptions{Limit: 2})
	if len(got) != 2 || got[0].SourceIndex != 3 || got[1].SourceIndex != 1 ||
		got[0].Score != 2160 || got[1].Score != 2160 {
		t.Fatalf("matches = %+v, want source indices 3 and 1 with score 2160", got)
	}
}

func TestCloneMetaOwnership(t *testing.T) {
	if CloneMeta(nil) != nil || CloneMeta(map[string]string{}) != nil {
		t.Fatal("empty metadata must clone to nil")
	}
	meta := map[string]string{"path": "original"}
	clone := CloneMeta(meta)
	clone["path"] = "changed"
	if meta["path"] != "original" {
		t.Fatal("cloned metadata shares input storage")
	}
}

func TestSegmentMatchAcrossDottedI(t *testing.T) {
	items := []Candidate{{Label: "İzmir/İnput"}}
	matches := rankCandidates(items, "input", MatchOptions{})
	if len(matches) != 1 || matches[0].Score != 758 {
		t.Fatalf("segment matches = %+v", matches)
	}
}

func TestLongMatchPrefersWordStartAfterSubstring(t *testing.T) {
	for _, unit := range []string{"a", "界"} {
		token := strings.Repeat(unit, 64)
		got := rankCandidates([]Candidate{{Label: "x" + token + "/" + token}, {Label: "x" + token}}, token, MatchOptions{})
		if len(got) != 2 || got[0].Score != 670 || got[1].Score != 568 {
			t.Errorf("%q matches = %+v", unit, got)
		}
	}
}
