package composer_test

import (
	"fmt"
	"strings"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func BenchmarkPastedSnippetPreview(b *testing.B) {
	var s composer.State
	defer s.Close()
	text := strings.Repeat("甲 乙 ", 65536)
	b.SetBytes(int64(len(text)))
	b.ReportAllocs()
	for b.Loop() {
		sn := s.AddPastedSnippet(text)
		if sn.Preview == "" || !s.RemovePastedSnippet(sn.ID) {
			b.Fatal("missing snippet")
		}
	}
}

func BenchmarkDraftSlotSwitch(b *testing.B) {
	benchmarkDraftSlotSwitchCount(b, 128)
}

func BenchmarkDraftSlotSwitchSizes(b *testing.B) {
	for _, count := range []int{0, 16, 128, 512} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			benchmarkDraftSlotSwitchCount(b, count)
		})
	}
	b.Run("LongUnicodeNoRefs", func(b *testing.B) {
		var s composer.State
		defer s.Close()
		longText := strings.Repeat("长文本段落示例🚀 ", 512)
		for slot := range 2 {
			s.SelectDraftSlot(slot)
			s.ReplaceDraft(longText)
		}
		b.ReportAllocs()
		for b.Loop() {
			if !s.SelectDraftSlot(1 - s.DraftSlotIndex()) {
				b.Fatal("slot switch failed")
			}
		}
	})
	b.Run("ShortDenseRefs", func(b *testing.B) {
		var s composer.State
		defer s.Close()
		const count = 256
		text := strings.Repeat("@a ", count)
		refs := make([]composer.Reference, count)
		for i := range refs {
			refs[i] = composer.Reference{ID: fmt.Sprint(i), Trigger: composer.TriggerMention, Token: "@a", RuneStart: 3 * i, RuneEnd: 3*i + 2}
		}
		for slot := range 2 {
			s.SelectDraftSlot(slot)
			s.ReplaceDraftWithReferences(text, refs)
		}
		b.ReportAllocs()
		for b.Loop() {
			if !s.SelectDraftSlot(1 - s.DraftSlotIndex()) {
				b.Fatal("slot switch failed")
			}
		}
	})
	b.Run("WithFiles", func(b *testing.B) {
		var s composer.State
		files := dropzone.NewState()
		defer func() {
			s.Close()
			files.Close()
		}()
		changes := 0
		tt := testkit.NewToolbar(b, 640, 360, false, func() {
			testkit.WithReducedMotion(func() {
				composer.Composer(&s, composer.Options{
					Attachments: composer.AttachmentOptions{
						Enabled: prop.True,
						Files:   files,
						Dropzone: dropzone.Options{
							OnChange: func([]dropzone.ItemSummary) { changes++ },
						},
					},
				})
			})
		})
		for slot := range 2 {
			s.SelectDraftSlot(slot)
			s.ReplaceDraft(fmt.Sprintf("slot %d with file", slot))
			files.AddCandidates([]dropzone.Candidate{{Name: fmt.Sprintf("f-%d.txt", slot), Size: 128}})
		}
		tt.Frame()
		b.ReportAllocs()
		for b.Loop() {
			if !s.SelectDraftSlot(1 - s.DraftSlotIndex()) {
				b.Fatal("slot switch with files failed")
			}
		}
		if changes == 0 {
			b.Fatal("expected dropzone OnChange notifications")
		}
	})
}

func benchmarkDraftSlotSwitchCount(b *testing.B, count int) {
	var s composer.State
	defer s.Close()
	text := strings.Repeat("@x ", count)
	refs := make([]composer.Reference, count)
	for i := range refs {
		id := fmt.Sprint(i)
		refs[i] = composer.Reference{ID: id, Trigger: composer.TriggerMention, Token: "@x", RuneStart: 3 * i, RuneEnd: 3*i + 2, Meta: map[string]string{"id": id}}
	}
	for slot := range 2 {
		s.SelectDraftSlot(slot)
		s.ReplaceDraftWithReferences(text, refs)
		for _, ref := range refs {
			s.AddDraftAttachment(composer.QueuedAttachment{ID: ref.ID, Name: "sample"})
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		if !s.SelectDraftSlot(1 - s.DraftSlotIndex()) {
			b.Fatal("slot switch failed")
		}
	}
}

func BenchmarkHiddenCollections(b *testing.B) {
	for _, mode := range []string{"collapsed-files", "disabled-queue"} {
		b.Run(mode, func(b *testing.B) {
			var s composer.State
			defer s.Close()
			o := composer.Options{}
			const count = 240
			if mode == "collapsed-files" {
				files := dropzone.NewState()
				defer files.Close()
				items := make([]dropzone.Item, count)
				for i := range items {
					items[i] = dropzone.Item{ID: fmt.Sprint(i), Name: fmt.Sprintf("item-%d.txt", i)}
				}
				files.Replace(items)
				o.Attachments = composer.AttachmentOptions{Enabled: prop.True, Files: files}
				o.Dock.DefaultCollapsed = true
			} else {
				o.Orchestration.HideBatchCards = true
				for i := range count {
					s.EnqueueBlock(fmt.Sprint(i), nil, nil)
				}
			}
			tt := testkit.NewToolbar(b, 680, 500, false, func() { testkit.WithReducedMotion(func() { composer.Composer(&s, o) }) })
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

func BenchmarkInlinePillViewportResize(b *testing.B) {
	const count = 256
	var s composer.State
	defer s.Close()
	refs := make([]composer.Reference, count)
	for i := range refs {
		refs[i] = composer.Reference{ID: fmt.Sprint(i), Trigger: composer.TriggerMention, Token: "@x", RuneStart: i * 3, RuneEnd: i*3 + 2}
	}
	s.ReplaceDraftWithReferences(strings.TrimSuffix(strings.Repeat("@x\n", count), "\n"), refs)
	width := ui.NewSignal(float32(560))
	tt := testkit.NewToolbar(b, 680, 500, false, func() {
		testkit.WithReducedMotion(func() {
			composer.Composer(&s, composer.Options{MaxLines: 3}).Style(st.MaxWidth(width.Get))
		})
	})
	resize := func() {
		width.Set(1110 - width.Peek())
		tt.Frame()
	}
	before, ok := tt.Find("Message composer")
	resize()
	if after, found := tt.Find("Message composer"); !ok || !found || after.W >= before.W {
		b.Fatalf("editor did not shrink: %v to %v", before, after)
	}
	b.ReportAllocs()
	for b.Loop() {
		resize()
	}
}

func BenchmarkStaticDirectoryRefresh(b *testing.B) {
	for _, count := range []int{64, 2048} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			var s composer.State
			defer s.Close()
			o := composer.Options{}
			items := make([]composer.CompletionItem, count)
			for i := range items {
				label := fmt.Sprintf("FiLe-%04d.Go", (i*727)%count)
				items[i] = composer.CompletionItem{ID: fmt.Sprint(i), Trigger: composer.TriggerMention, Label: label, ShortToken: "src/" + label, Category: "file"}
			}
			rev := ui.NewSignal(0)
			o.Completion.Items = func() []composer.CompletionItem {
				rev.Get()
				return items
			}
			tt := testkit.NewToolbar(b, 680, 500, false, func() {
				testkit.WithReducedMotion(func() {
					composer.Composer(&s, o)
				})
			})
			if err := tt.Click("Message composer"); err != nil {
				b.Fatal(err)
			}
			tt.Type("@src/")
			if _, ok := tt.AccessNamed("FiLe-0000.Go"); !ok {
				b.Fatal("directory did not open")
			}
			refresh := func() {
				items[0].RecentRank++
				rev.Set(rev.Peek() + 1)
				tt.Frame()
			}
			items[0].Label = "File-0000.go"
			refresh()
			if _, ok := tt.AccessNamed(items[0].Label); !ok {
				b.Fatal("directory did not refresh")
			}
			b.ReportAllocs()
			for b.Loop() {
				refresh()
			}
		})
	}
}

func attachmentDraft(s *composer.State, count int) string {
	refs := make([]composer.Reference, count)
	for i := range refs {
		refs[i] = composer.Reference{ID: fmt.Sprint(i), Trigger: composer.TriggerAttachment, Token: "[x]", RuneStart: i * 4, RuneEnd: i*4 + 3}
	}
	base := strings.Repeat("[x] ", count)
	s.ReplaceDraftWithReferences(base, refs)
	return base
}

func TestComposerWrapsEditedParagraphAtFinalWidth(t *testing.T) {
	const count = 64
	var s composer.State
	defer s.Close()
	base := attachmentDraft(&s, count)
	tt := testkit.NewToolbar(t, 680, 500, false, func() {
		testkit.WithReducedMotion(func() {
			composer.Composer(&s, composer.Options{})
		})
	})
	tt.Frame()
	initial, ok := tt.Find("Message composer")
	if !ok || initial.W <= 0 || initial.H <= 0 {
		t.Fatalf("missing editor bounds: %v", initial)
	}
	check := func(before ui.Stats, suffix string) {
		t.Helper()
		// With the same toolbar and width, only the edited paragraph needs shaping.
		if n := tt.Stats().Shaped - before.Shaped; n != 1 {
			t.Fatalf("one paragraph edit shaped text %d times", n)
		}
		editor, ok := tt.AccessNamed("Message composer")
		if !ok || editor.Bounds.W != initial.W || !strings.HasSuffix(editor.Value, suffix) || len(s.References()) != count {
			t.Fatalf("expected the edit and anchors at width %v, got bounds %v and %d anchors", initial.W, editor.Bounds, len(s.References()))
		}
	}
	before := tt.Stats()
	s.Text = base + "a"
	s.Refresh()
	tt.Frame()
	check(before, "a")

	click(t, tt, "Message composer")
	tt.Key(ui.Ctrl, ui.KeyEnd)
	before = tt.Stats()
	tt.Type("b")
	tt.Frame()
	check(before, "ab")
}

func BenchmarkSurvivingAttachmentAnchors(b *testing.B) {
	const count = 2048
	var s composer.State
	defer s.Close()
	base := attachmentDraft(&s, count)
	tt := testkit.NewToolbar(b, 680, 500, false, func() { testkit.WithReducedMotion(func() { composer.Composer(&s, composer.Options{}) }) })
	forms := [2]string{base + "a", base + "b"}
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		s.Text = forms[i]
		s.Refresh()
		tt.Frame()
		i = 1 - i
	}
	if editor, ok := tt.AccessNamed("Message composer"); !ok || !strings.HasSuffix(editor.Value, forms[1-i][len(base):]) {
		b.Fatal("edit did not reach the mounted editor")
	}
	if len(s.References()) != count {
		b.Fatal("an edit beyond the anchors removed references")
	}
}

func BenchmarkInlinePillPureScroll(b *testing.B) {
	for _, tc := range []struct {
		name string
		step float32
	}{
		{name: "InBand", step: 12},
		{name: "CrossBand", step: 220},
	} {
		b.Run(tc.name, func(b *testing.B) {
			const count = 256
			var s composer.State
			defer s.Close()
			refs := make([]composer.Reference, count)
			for i := range refs {
				refs[i] = composer.Reference{ID: fmt.Sprint(i), Trigger: composer.TriggerMention, Token: "@x", RuneStart: i * 3, RuneEnd: i*3 + 2}
			}
			s.ReplaceDraftWithReferences(strings.Repeat("@x ", count), refs)
			o := composer.Options{MaxLines: 4, MaxWidth: 420}
			tt := testkit.NewToolbar(b, 680, 500, false, func() { testkit.WithReducedMotion(func() { composer.Composer(&s, o) }) })
			ed, ok := tt.Find("Message composer")
			if !ok {
				b.Fatal("missing editor")
			}
			cx, cy := ed.X+ed.W/2, ed.Y+ed.H/2
			// Start near the middle so both positive and negative steps stay inside scrollable range.
			tt.Scroll(ui.Point{X: cx, Y: cy}, 0, -s.EditorScroll().Y/2)
			tt.Frame()
			b.ReportAllocs()
			dir := float32(1)
			for b.Loop() {
				beforeY := s.EditorScroll().Y
				tt.Scroll(ui.Point{X: cx, Y: cy}, 0, dir*tc.step)
				tt.Frame()
				if s.EditorScroll().Y == beforeY {
					b.Fatalf("scroll did not move EditorScroll().Y (remained %.1f)", beforeY)
				}
				dir = -dir
			}
		})
	}
}
