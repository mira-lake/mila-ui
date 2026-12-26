package composercore

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

func BenchmarkDraftScaling(b *testing.B) {
	for _, n := range []int{4, 4096, 8192, 16384} {
		for _, unit := range []string{"a", "界-"} {
			b.Run(fmt.Sprintf("match/%s/%d", unit, n), func(b *testing.B) {
				field := strings.Repeat(unit, 2*n) + "b"
				query := strings.Repeat(unit, n) + "b"
				at := func(int) Candidate { return Candidate{Label: field} }
				for b.Loop() {
					RankCandidates(1, at, query, MatchOptions{})
				}
			})
		}
	}
	for _, n := range []int{1000, 2000, 4000} {
		b.Run(fmt.Sprintf("decode/%d", n), func(b *testing.B) {
			text := strings.Repeat("@x ", n)
			refs := make([]TrackedRef, n)
			for i := range refs {
				refs[i] = TrackedRef{Trigger: TriggerMention, Token: "@x", ByteStart: i * 3, ByteEnd: i*3 + 2}
			}
			p := ProjectInlinePills(text, ComputeHighlights(text, refs, nil))
			edited := strings.Repeat("Y", utf8.RuneCountInString(p.Display))
			for b.Loop() {
				p.DecodeDisplayEdit(edited, -1, -1)
			}
		})
	}
	for _, n := range []int{1000, 2000, 4000, 10000} {
		b.Run(fmt.Sprintf("split/%d", n), func(b *testing.B) {
			block := TurnBlock{ID: "merged", Kind: TurnBlockMessage, Messages: make([]QueuedMessage, n)}
			for b.Loop() {
				q := OrchestrationQueue{Blocks: []TurnBlock{block}}
				q.Split(block.ID)
			}
		})
	}
	for _, n := range []int{2000, 4000, 8000} {
		b.Run(fmt.Sprintf("trigger/%d", n), func(b *testing.B) {
			text := strings.Repeat("#x ", n) + " "
			for b.Loop() {
				defaultParser.ParseTriggerWithRefs(text, len(text), nil)
			}
		})
		for _, block := range []string{"[[]]", "【【】】", "[[@x]]"} {
			b.Run(fmt.Sprintf("highlight/%s/%d", block, n), func(b *testing.B) {
				text := strings.Repeat(block, n)
				var refs []TrackedRef
				if block == "[[@x]]" {
					for i := 0; i < n; i += 2 {
						refs = append(refs, TrackedRef{Trigger: TriggerMention, Token: "@x", ByteStart: i*6 + 2, ByteEnd: i*6 + 4})
					}
				}
				for b.Loop() {
					ComputeHighlightsWithOptions(text, refs, nil, true)
				}
			})
		}
	}
	for _, n := range []int{250, 500, 1000} {
		b.Run(fmt.Sprintf("reconcile/%d", n), func(b *testing.B) {
			text := strings.Repeat("#x ", n)
			refs := make([]TrackedRef, n)
			for i := range refs {
				refs[i] = TrackedRef{Trigger: TriggerEntity, Token: "#x", ByteStart: i * 3, ByteEnd: i*3 + 2}
			}
			for b.Loop() {
				ReconcileRefs(text, refs)
			}
		})
	}
}
