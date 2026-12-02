package composer_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/dropzone"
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
	var s composer.State
	defer s.Close()
	const count = 128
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
			o := composer.Options{ReduceMotion: true}
			const count = 240
			if mode == "collapsed-files" {
				files := dropzone.NewState()
				defer files.Close()
				items := make([]dropzone.Item, count)
				for i := range items {
					items[i] = dropzone.Item{ID: fmt.Sprint(i), Name: fmt.Sprintf("item-%d.txt", i)}
				}
				files.Replace(items)
				o.Attachments = composer.AttachmentOptions{Enabled: true, Files: files}
				o.Dock.DefaultCollapsed = true
			} else {
				o.Orchestration.HideBatchCards = true
				for i := range count {
					s.EnqueueBlock(fmt.Sprint(i), nil, nil)
				}
			}
			tt := newComposerTester(680, 500, false, func(c *ui.Context) { composer.Composer(c, &s, o) })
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
	o := composer.Options{MaxLines: 3, ReduceMotion: true, MaxWidth: 560}
	tt := newComposerTester(680, 500, false, func(c *ui.Context) { composer.Composer(c, &s, o) })
	b.ReportAllocs()
	for b.Loop() {
		o.MaxWidth = 1110 - o.MaxWidth
		tt.Frame()
	}
}

func BenchmarkStaticDirectoryRefresh(b *testing.B) {
	for _, count := range []int{64, 2048} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			var s composer.State
			defer s.Close()
			o := composer.Options{ReduceMotion: true}
			items := make([]composer.CompletionItem, count)
			for i := range items {
				label := fmt.Sprintf("FiLe-%04d.Go", (i*727)%count)
				items[i] = composer.CompletionItem{ID: fmt.Sprint(i), Trigger: composer.TriggerMention, Label: label, ShortToken: "src/" + label, Category: "file"}
			}
			o.Completion.Items = items
			tt := newComposerTester(680, 500, false, func(c *ui.Context) { composer.Composer(c, &s, o) })
			if err := tt.Click("Message composer"); err != nil {
				b.Fatal(err)
			}
			tt.Type("@src/")
			if _, ok := tt.Access("FiLe-0000.Go"); !ok {
				b.Fatal("directory did not open")
			}
			b.ReportAllocs()
			for b.Loop() {
				items[0].RecentRank++
				tt.Frame()
			}
		})
	}
}

func BenchmarkSurvivingAttachmentAnchors(b *testing.B) {
	const count = 2048
	var s composer.State
	defer s.Close()
	refs := make([]composer.Reference, count)
	for i := range refs {
		refs[i] = composer.Reference{ID: fmt.Sprint(i), Trigger: composer.TriggerAttachment, Token: "[x]", RuneStart: i * 4, RuneEnd: i*4 + 3}
	}
	base := strings.Repeat("[x] ", count)
	s.ReplaceDraftWithReferences(base, refs)
	tt := newComposerTester(680, 500, false, func(c *ui.Context) { composer.Composer(c, &s, composer.Options{ReduceMotion: true}) })
	forms := [2]string{base + "a", base + "b"}
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		s.Text = forms[i]
		tt.Frame()
		i = 1 - i
	}
	if len(s.References()) != count {
		b.Fatal("an edit beyond the anchors removed references")
	}
}
