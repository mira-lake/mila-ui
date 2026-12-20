package workbench

import (
	"slices"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/ui/messagenav"
)

func TestSessionIndexMatchesCompleteDirectory(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		h := sessionTranscriptState{
			saved: savedHistory{locale: locale, count: 1504, report: "summary"},
			extraMsgs: []sessionSubmission{
				{sessionExtraMessage: sessionExtraMessage{id: 1505, round: 1507, text: "Another file"}},
				{sessionExtraMessage: sessionExtraMessage{id: 1506, round: 1507, attachments: []sessionExtraAttachment{{name: "image.png"}}}},
			},
		}
		index := h.outlineIndex(locale)
		all := outlineEntries(index)
		for _, q := range []messagenav.IndexQuery{
			{}, {Text: "#"}, {Text: "0"}, {Text: "00"}, {Text: "#0"}, {Text: "1:"}, {Text: "17:29"},
			{Text: ":"}, {Text: "00:00"}, {Text: "3:59"}, {Text: "file"}, {Text: "regression"}, {Text: "文件"}, {Text: "配置"},
			{Text: "1. empty"}, {Text: "·"}, {Text: "#3 ·"}, {Text: "3 ·"}, {Text: "12 · check"},
			{Text: "3 · check"}, {Text: "4 · check"}, {Text: "04 · check"}, {Text: "64 · 检查"},
			{Text: "#0064 ·"}, {Text: "#64 · check"}, {Text: "· 检查"}, {Text: "grows?\n#3"},
			{Text: "grows?\n17:29"}, {Text: strings.ToLower(all[66].Label)},
			{Text: "image.png"}, {Text: "summary"}, {Text: "boundary checks"}, {Text: "预期结果"},
			{Text: "just now"}, {Text: "刚刚"}, {Text: "missing entry"}, {Text: "#+1", Round: 1},
			{Text: "00064", Round: 64}, {Text: "#1506", Round: 1506}, {Text: "1507", Round: 1507},
			{Text: "#1508", Round: 1508}, {Text: strings.ToLower(all[5].Label + "\n" + all[5].Detail + "\n" + all[5].Meta)},
		} {
			var want []uint64
			for i, e := range all {
				if q.Matches(e) {
					want = append(want, uint64(i+1))
				}
			}
			got := index.project(q)
			if got.IndexedTurns != 1507 || got.MaxRound != 1507 {
				t.Fatalf("counted prompts in the same turn separately: indexed=%d last=%d", got.IndexedTurns, got.MaxRound)
			}
			if !slices.Equal(want, got.Keys) {
				t.Fatalf("%s query %q: got %d anchors, want %d", locale, q.Text, len(got.Keys), len(want))
			}
			for _, k := range got.Keys {
				if e := got.Lookup.Entry(k); e != all[k-1] || got.Lookup.Key(e.ID) != k {
					t.Fatalf("anchor %d changed in projection: %v", k, e)
				}
			}
		}
		if len(h.pages) != 0 {
			t.Fatal("directory search materialized transcript pages")
		}
		h.close()
	}
}

func TestSessionIndexSparseMatches(t *testing.T) {
	const turns = 100000
	h := sessionTranscriptState{saved: savedHistory{locale: "en", count: turns - 2}}
	for _, report := range []string{"", "Configuration report"} {
		h.saved.report = report
		index := h.outlineIndex("en")
		check := func(text string, want int) {
			t.Helper()
			match := index.project(messagenav.IndexQuery{Text: text})
			if len(match.Keys) != want || cap(match.Keys) > 2*want+8 {
				t.Errorf("query %q with report=%v returned %d/%d keys for %d matches", text, report != "", len(match.Keys), cap(match.Keys), want)
			}
		}
		if report == "" {
			check("boundary", 0)
		} else {
			check("boundary", 1)
		}
		check("1. empty", turns/64)
		check("000000000", 0)
	}
}
