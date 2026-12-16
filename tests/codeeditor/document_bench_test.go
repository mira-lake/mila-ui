package codeeditor_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
)

type dirtyBenchSpec struct {
	name      string
	frame     bool
	setup     func(*editor.Buffer)
	step      func(*editor.Buffer, int) bool
	wantDirty func(int) bool
	wantLen   func(int) int
}

func dirtyBenchSpecs(baseLen int) []dirtyBenchSpec {
	head := [2]editor.Edit{{Start: 0, End: 1, Text: "A"}, {Start: 0, End: 1, Text: "B"}}
	tail := [2]editor.Edit{{Start: baseLen - 2, End: baseLen - 1, Text: "A"}, {Start: baseLen - 2, End: baseLen - 1, Text: "B"}}
	grow := [2]editor.Edit{{Start: baseLen - 2, End: baseLen, Text: "AAA"}, {Start: baseLen - 2, End: baseLen + 1, Text: "AA"}}
	alwaysDirty := func(int) bool { return true }
	sameLen := func(int) int { return baseLen }
	return []dirtyBenchSpec{
		{
			name:      "same-length-head",
			step:      func(buf *editor.Buffer, i int) bool { buf.EditRemote(head[i&1]); return true },
			wantDirty: alwaysDirty,
			wantLen:   sameLen,
		},
		{
			name:      "same-length-tail",
			frame:     true,
			step:      func(buf *editor.Buffer, i int) bool { buf.EditRemote(tail[i&1]); return true },
			wantDirty: alwaysDirty,
			wantLen:   sameLen,
		},
		{
			name:  "length-change",
			frame: true,
			setup: func(buf *editor.Buffer) {
				buf.EditRemote(editor.Edit{Start: baseLen - 2, End: baseLen - 1, Text: "AA"})
			},
			step:      func(buf *editor.Buffer, i int) bool { buf.EditRemote(grow[i&1]); return true },
			wantDirty: alwaysDirty,
			wantLen:   func(i int) int { return baseLen + 2 - (i & 1) },
		},
		{
			name:  "revert-baseline",
			frame: true,
			step: func(buf *editor.Buffer, i int) bool {
				if i&1 == 0 {
					buf.Edit(tail[0])
					return true
				}
				return buf.Undo()
			},
			wantDirty: func(i int) bool { return i&1 == 0 },
			wantLen:   sameLen,
		},
		{
			name:      "cached-steady",
			setup:     func(buf *editor.Buffer) { buf.EditRemote(tail[0]) },
			wantDirty: alwaysDirty,
			wantLen:   sameLen,
		},
	}
}

func checkDirtyOutcome(b *testing.B, doc *codeeditor.FileDocument, tt *testkit.Harness, wantDirty bool, wantLen int) {
	b.Helper()
	if got := doc.Dirty(); got != wantDirty {
		b.Fatalf("dirty=%t, want %t", got, wantDirty)
	}
	if got := doc.Editor.Buffer.Len(); got != wantLen {
		b.Fatalf("len=%d, want %d", got, wantLen)
	}
	if tt != nil && (tt.HasText("Modified") != wantDirty || tt.HasText("Unmodified") == wantDirty) {
		b.Fatalf("status mismatch: hasModified=%t hasUnmodified=%t, want dirty=%t", tt.HasText("Modified"), tt.HasText("Unmodified"), wantDirty)
	}
}

func verifyDirtySpec(b *testing.B, doc *codeeditor.FileDocument, tt *testkit.Harness, baseLen int, spec dirtyBenchSpec) {
	b.Helper()
	buf := doc.Editor.Buffer
	sync := func(wantDirty bool, wantLen int) {
		b.Helper()
		if tt != nil {
			tt.Frame()
		}
		checkDirtyOutcome(b, doc, tt, wantDirty, wantLen)
	}
	sync(false, baseLen)
	if spec.setup != nil {
		spec.setup(buf)
		sync(true, buf.Len())
	}
	if spec.step == nil {
		return
	}
	// Run two full cycles (4 steps) out of timer to prove version progression,
	// repeatable undo/revert, and return to the pre-loop starting state.
	for k := range 4 {
		prevVer := buf.Version()
		if !spec.step(buf, k) {
			b.Fatalf("step %d failed", k)
		}
		if ver := buf.Version(); ver == prevVer {
			b.Fatalf("step %d did not advance buffer version (%d)", k, ver)
		}
		sync(spec.wantDirty(k), spec.wantLen(k))
	}
}

// BenchmarkFileDocumentDirtyCheck targets FileDocument.Dirty (dirtyNow in
// ui/codeeditor/document.go) on a 10,000-line (~280 KB) baseline.
// Mutating sub-benchmarks time a 1-byte rope edit or undo plus doc.Dirty
// without constructing full text; cached-steady times doc.Dirty alone with no
// edit so version-cache hits stay separate from dirtyNow recomputation.
func BenchmarkFileDocumentDirtyCheck(b *testing.B) {
	source := strings.Repeat("const value = 42; // source\n", 10000)
	for _, spec := range dirtyBenchSpecs(len(source)) {
		b.Run(spec.name, func(b *testing.B) {
			doc := fileTestDocument(source)
			defer doc.Close()
			verifyDirtySpec(b, doc, nil, len(source), spec)

			buf := doc.Editor.Buffer
			b.ReportAllocs()
			var dirty bool
			if spec.step == nil {
				for b.Loop() {
					dirty = doc.Dirty()
				}
			} else {
				for i := 0; b.Loop(); i++ {
					spec.step(buf, i)
					dirty = doc.Dirty()
				}
			}

			last := max(b.N-1, 0)
			if want := spec.wantDirty(last); dirty != want {
				b.Fatalf("final dirty=%t, want %t after %d iterations", dirty, want, b.N)
			}
			checkDirtyOutcome(b, doc, nil, spec.wantDirty(last), spec.wantLen(last))
		})
	}
}

// BenchmarkCodeEditorFileDocumentDirtyFrame times a 1-byte edit or undo plus
// tt.Frame on a mounted CodeEditor wired to FileDocument.Dirty/Revision.
func BenchmarkCodeEditorFileDocumentDirtyFrame(b *testing.B) {
	source := strings.Repeat("const value = 42; // source\n", 10000)
	for _, spec := range dirtyBenchSpecs(len(source)) {
		if !spec.frame {
			continue
		}
		b.Run(spec.name, func(b *testing.B) {
			doc := fileTestDocument(source)
			defer doc.Close()
			tt := testkit.New(b, func() {
				codeeditor.CodeEditor(&doc.Editor, codeeditor.Options{
					Controls: true,
					Copy:     true,
					Height:   260,
					Modified: doc.Dirty,
					Revision: doc.Revision,
				})
			}, testkit.WithSize(620, 400))
			tt.SetLocale("en")
			verifyDirtySpec(b, doc, tt, len(source), spec)

			buf := doc.Editor.Buffer
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				spec.step(buf, i)
				tt.Frame()
			}
			last := max(b.N-1, 0)
			checkDirtyOutcome(b, doc, tt, spec.wantDirty(last), spec.wantLen(last))
		})
	}
}
