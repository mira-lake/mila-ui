package composer_test

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestComposerMergedDraftDockOrderAndGeometry(t *testing.T) {
	const draft = "/review @notes.md #model $check"
	f, tt := setupAttachments(t, 1160, 520, func(f *attachmentFixture) {
		f.dock.ShowReferences = prop.True
		f.state.ReplaceDraft(draft)
	})
	before, ok := tt.Find("Send")
	if !ok {
		t.Fatal("missing Send control")
	}

	// Add in reverse category order so the test exercises ordering in the UI.
	f.state.ReplaceDraftWithReferences(draft, []composer.Reference{
		{ID: "review", Trigger: composer.TriggerCommand, Token: "/review", RuneStart: 0, RuneEnd: 7},
		{ID: "notes", Trigger: composer.TriggerMention, Token: "@notes.md", RuneStart: 8, RuneEnd: 17},
		{ID: "model", Trigger: composer.TriggerEntity, Token: "#model", RuneStart: 18, RuneEnd: 24},
		{ID: "check", Trigger: composer.TriggerSkill, Token: "$check", RuneStart: 25, RuneEnd: 31},
	})
	f.state.AddDraftAttachment(composer.QueuedAttachment{Kind: "ref", Name: "#session"})
	f.state.AddPastedSnippet("line 1\nline 2")
	f.state.AddDraftAttachment(composer.QueuedAttachment{Kind: "file", Name: "draft.txt"})
	f.state.AddDraftAttachment(composer.QueuedAttachment{Kind: "image", Name: "layout.png"})
	f.files.AddCandidates([]dropzone.Candidate{{Name: "report.txt", Size: 16}})
	f.files.AddPNGBytes("chart.png", makeTestPNG(t, 24, 16, color.RGBA{G: 220, A: 255}))
	tt.Frame()

	send, ok := tt.Find("Send")
	if !ok || send != before {
		t.Fatalf("draft chips changed toolbar geometry from %+v to %+v", before, send)
	}
	labels := []string{
		"Remove chart.png", "Remove layout.png", "Remove report.txt", "Remove draft.txt",
		"Remove pasted text (2 lines)", "Remove review", "Remove notes.md", "Remove model", "Remove check",
		"Remove #session", "Select attachments and references for next send",
	}
	var lastRight float32
	for _, label := range labels {
		rect, ok := tt.Find(label)
		if !ok || rect.W <= 0 || rect.X < lastRight || rect.X+rect.W > send.X ||
			rect.Y < send.Y || rect.Y+rect.H > send.Y+send.H {
			t.Fatalf("%q is not in dock order on the send row: chip=%+v preceding right=%v send=%+v", label, rect, lastRight, send)
		}
		lastRight = rect.X + rect.W
	}

	click(t, tt, "Remove notes.md")
	want := "/review #model $check"
	refs := f.state.References()
	if f.state.Text != want || len(refs) != 3 || refs[1].Token != "#model" || refs[1].RuneStart != 8 {
		t.Fatalf("remove mention left text=%q refs=%+v", f.state.Text, refs)
	}
	if !tt.Focused("Message composer") {
		t.Fatal("removing a reference should return focus to the editor")
	}

	tt.Resize(360, 520)
	tt.Frame()
	narrowSend, ok := tt.Find("Send")
	if !ok || narrowSend.X+narrowSend.W > 360 {
		t.Fatalf("narrow send control is outside the card: %+v", narrowSend)
	}
	tt.Scroll(ui.Point{X: 72, Y: narrowSend.Y + narrowSend.H/2}, 1200, 0)
	click(t, tt, "Remove check")
	if f.state.Text != "/review #model" {
		t.Fatalf("reference at the end of the scrolled dock was not removed: %q", f.state.Text)
	}
	sendAfterScroll, _ := tt.Find("Send")
	if sendAfterScroll != narrowSend {
		t.Fatalf("scrolling the draft dock moved Send from %+v to %+v", narrowSend, sendAfterScroll)
	}
}

func TestComposerLightweightImageUsesReadyDropzonePreview(t *testing.T) {
	f, tt := setupAttachments(t, 760, 480, nil)
	f.files.AddPNGBytes("source.png", makeTestPNG(t, 72, 48, color.RGBA{B: 200, A: 255}))
	item := f.files.Summaries()[0]
	f.state.AddDraftAttachment(composer.QueuedAttachment{ID: item.ID, Kind: "image", Name: "reference.png"})
	tt.Frame()

	click(t, tt, "Inspect image reference.png")
	opened := f.viewer.Current()
	w, h := ui.ImageSize(opened.Image)
	if !f.viewer.IsOpen() || opened.Origin.Item != item.ID || w != 72 || h != 48 {
		t.Fatalf("expected source resolution image, got %vx%v and %+v", w, h, opened)
	}

	f.state.RemoveDraftAttachment(item.ID)
	tt.Frame()
	if f.viewer.IsOpen() || f.files.Len() != 1 {
		t.Fatal("removing the lightweight image should close its preview and keep the source in dropzone")
	}
}

func TestComposerRemoveLinkedLightweightReference(t *testing.T) {
	f, tt := setupAttachments(t, 760, 480, nil)
	f.state.ReplaceDraftWithReferences("#model @notes.md", []composer.Reference{
		{ID: "model", Trigger: composer.TriggerEntity, Token: "#model", RuneStart: 0, RuneEnd: 6},
		{ID: "notes", Trigger: composer.TriggerMention, Token: "@notes.md", RuneStart: 7, RuneEnd: 16},
	})
	f.state.AddDraftAttachment(composer.QueuedAttachment{ID: "model", Kind: "ref", Name: "#model"})
	f.state.AddDraftAttachment(composer.QueuedAttachment{ID: "other", Kind: "ref", Name: "@notes.md"})
	tt.Frame()

	click(t, tt, "Remove @notes.md")
	if f.state.Text != "#model @notes.md" {
		t.Fatalf("metadata-only removal changed the editor to %q", f.state.Text)
	}
	click(t, tt, "Remove #model")
	refs := f.state.References()
	if f.state.Text != "@notes.md" || len(refs) != 1 || refs[0].RuneStart != 0 || len(f.state.DraftAttachments()) != 0 {
		t.Fatalf("linked removal left text=%q refs=%+v attachments=%+v", f.state.Text, refs, f.state.DraftAttachments())
	}
}

func TestCollapsedDockCountsBackingOnceAndScopeCountsIncludedCards(t *testing.T) {
	var s composer.State
	t.Cleanup(s.Close)
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	files.Replace([]dropzone.Item{{ID: "f", Name: "doc.txt"}})
	sn := s.AddPastedSnippet("paste")
	s.ReplaceDraftWithReferences("@note", []composer.Reference{{ID: "note", Trigger: composer.TriggerMention, Token: "@note", RuneEnd: 5}})
	s.InsertAttachmentAnchor("f", "file", "file", "[File]", "File", -1, -1)
	s.InsertAttachmentAnchor(sn.ID, "paste", "paste", "[Paste]", "Paste", -1, -1)
	for _, id := range []string{"yes", "no", "also-no"} {
		s.AddDraftAttachment(composer.QueuedAttachment{ID: id, Name: id})
	}
	for _, id := range []string{"no", "also-no", "missing"} {
		s.ToggleDraftAttachmentIncluded(id)
	}
	o := composer.Options{
		Dock:        composer.DockOptions{DefaultCollapsed: true, ShowReferences: prop.True},
		Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: files, InlineAnchors: prop.True},
	}
	var svc *ui.Context
	tt := testkit.NewToolbar(t, 860, 480, false, func() {
		c := ui.Current()
		svc = c
		composer.Composer(&s, o)
	})
	func() {
		probe := blockComposerPreparation(t)
		defer func() {
			close(probe.release)
			files.FlushAsync()
		}()
		path := filepath.Join(t.TempDir(), "pending.png")
		if err := os.WriteFile(path, []byte("mila-comp-prep-payload"), 0o600); err != nil {
			t.Fatal(err)
		}
		if !files.EnqueuePaths(svc, []string{path}, dropzone.BatchOptions{}) {
			t.Fatal("could not queue image")
		}
		<-probe.started
		s.Refresh()
		tt.Frame()
		if _, ok := tt.Find("Expand dock (7)"); !ok {
			t.Fatalf("folded count with preparing attachment: %q", tt.Texts())
		}
	}()
	items := files.Summaries()
	if len(items) != 2 || !files.Remove(items[1].ID) {
		t.Fatalf("prepared files = %+v", items)
	}
	tt.Frame()
	click(t, tt, "Expand dock (6)")
	if !tt.HasText("1/3") {
		t.Fatalf("included count did not reflect live cards: %q", tt.Texts())
	}
	click(t, tt, "Collapse dock")
	files.Remove("f")
	tt.Frame()
	if _, ok := tt.Find("Expand dock (5)"); !ok {
		t.Fatalf("collapsed dock did not update after external removal: %q", tt.Texts())
	}
}

func dockBuilds(tt *testkit.Harness) int {
	runs := 0
	for _, r := range tt.Remakes() {
		if strings.Contains(r.At, "x/composer/dock.go:") {
			runs += r.Runs
		}
	}
	return runs
}

func TestComposerDockLocaleUpdatesChipLabels(t *testing.T) {
	f, tt := setupAttachments(t, 1160, 520, func(f *attachmentFixture) {
		f.dock.ShowReferences = prop.True
	})
	f.state.ReplaceDraftWithReferences("@notes.md", []composer.Reference{
		{ID: "notes", Trigger: composer.TriggerMention, Token: "@notes.md", RuneEnd: 9},
	})
	f.state.AddPastedSnippet("one\ntwo")
	f.files.AddPNGBytes("chart.png", makeTestPNG(t, 24, 16, color.RGBA{G: 220, A: 255}))
	f.state.AddDraftAttachment(composer.QueuedAttachment{ID: f.files.Summaries()[0].ID, Kind: "image", Name: "draft.png"})
	tt.Frame()
	if err := tt.Focus("Remove notes.md"); err != nil {
		t.Fatal(err)
	}
	before := dockBuilds(tt)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if after := dockBuilds(tt); before == 0 || after != before {
		t.Errorf("attachment dock builds on locale switch: %d -> %d", before, after)
	}
	if !tt.Focused("移除 notes.md") {
		t.Error("reference action lost focus")
	}
	for _, label := range []string{"收起附件栏", "查看图片 chart.png", "查看图片 draft.png", "移除 chart.png", "移除 draft.png", "预览粘贴文本（2 行）", "移除粘贴文本（2 行）"} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("missing localized action %q", label)
		}
	}
	click(t, tt, "收起附件栏")
	tt.SetLocale("en")
	tt.Frame()
	if _, ok := tt.Find("Expand dock (4)"); !ok {
		t.Fatalf("collapsed attachment label did not update: %v", tt.Texts())
	}
}

func TestDockActivationOwnership(t *testing.T) {
	for _, mode := range []string{"card", "paste", "reference", "replace", "pin"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			ro := ui.NewSignal(false)
			f.opts.ReadOnly = ro.Get
			f.opts.Dock.ShowReferences = prop.True
			f.opts.Attachments.Enabled = prop.True
			f.opts.Toolbar.OnPinnedChange = func([]string) { t.Error("unexpected pin notification") }
			ref := func(token string) {
				f.state.ReplaceDraftWithReferences(token, []composer.Reference{{ID: token, Token: token, Trigger: composer.TriggerMention, RuneEnd: len(token)}})
			}
			var label string
			switch mode {
			case "card":
				f.state.AddDraftAttachment(composer.QueuedAttachment{Kind: "file", Name: "card.txt"})
				label = "Remove card.txt"
			case "paste":
				f.state.AddPastedSnippet("one\ntwo")
				label = "Remove pasted text (2 lines)"
			case "pin":
				f.actions[0].Pinnable = true
				label = "Pin References to toolbar"
			default:
				ref("@alpha.go")
				label = "Remove alpha.go"
			}
			f.remount()
			if mode == "pin" {
				click(t, f.Harness, "More actions")
			}
			f.MustFocus(label)
			f.batch(func() {
				if mode == "replace" {
					ref("@beta.go")
				} else {
					ro.Set(true)
				}
			}, func() { f.Key(0, ui.KeyEnter) })
			if mode == "pin" {
				if len(f.state.PinnedActions) != 0 {
					t.Fatalf("pinned %v", f.state.PinnedActions)
				}
			} else if len(f.state.DraftAttachments())+len(f.state.PastedSnippets())+len(f.state.References()) != 1 {
				t.Fatalf("unexpected removal: %q", f.state.Text)
			}
		})
	}
}

func TestDockUploadProgressDuringPress(t *testing.T) {
	for _, action := range []string{"Remove", "Retry"} {
		t.Run(action, func(t *testing.T) {
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			f := newCompletionInputTest(t)
			var attempts []dropzone.UploadAttempt
			f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, Files: files, Dropzone: dropzone.Options{OnUpload: func(_ dropzone.Item, a dropzone.UploadAttempt) func() { attempts = append(attempts, a); return nil }}}
			f.remount()
			files.AddCandidates([]dropzone.Candidate{{Name: "target.txt", Size: 1}, {Name: "other.txt", Size: 1}})
			if len(attempts) != 2 {
				t.Fatal("upload")
			}
			progress := attempts[0]
			if action == "Retry" {
				attempts[0].Fail("failed", true)
				progress = attempts[1]
			}
			f.Frame()
			r := f.MustFind(action + " target.txt")
			p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			f.Press(p, 0)
			if !progress.SetProgress(42) {
				t.Fatal("progress")
			}
			f.Release(p)
			f.Frame()
			if action == "Remove" && files.HasItem(attempts[0].ItemID()) || action == "Retry" && len(attempts) != 3 {
				t.Fatalf("click lost: %v", files.Summaries())
			}
		})
	}
}

func TestDockImagePage(t *testing.T) {
	for _, n := range []int{4, 5} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			f, h := setupAttachments(t, 310, 460, nil)
			png := makeTestPNG(t, 8, 8, color.RGBA{R: 180, A: 255})
			for i := 1; i <= n; i++ {
				f.files.AddPNGBytes(fmt.Sprintf("%d.png", i), png)
			}
			h.SettleFrames(4)
			first, _ := h.Find("Remove 1.png")
			second, _ := h.Find("Remove 2.png")
			cue := fmt.Sprintf("Show %d more attachments", n-2)
			checkPage := func(left, right int) {
				t.Helper()
				body, ok := h.AccessByRole(ui.RoleButton, fmt.Sprintf("Inspect image %d.png", left))
				remove, found := h.AccessByRole(ui.RoleButton, fmt.Sprintf("Remove %d.png", right))
				if !ok || !found || body.Offscreen || remove.Bounds.W != second.W {
					t.Fatalf("images %d and %d not fully visible: body=%v remove=%v; controls=%v", left, right, body.Bounds, remove.Bounds, h.Texts())
				}
			}
			checkPage(1, 2)
			click(t, h, cue)
			checkPage(3, 4)
			if n == 5 {
				click(t, h, cue)
				checkPage(4, 5)
			}
			click(t, h, cue)
			if back, _ := h.Find("Remove 1.png"); back != first {
				t.Fatalf("did not return to first page: %v vs %v", back, first)
			}
		})
	}
}

func TestDockFilePages(t *testing.T) {
	for name, dir := range map[string]ui.Direction{"LTR": ui.LeftToRight, "RTL": ui.RightToLeft} {
		t.Run(name, func(t *testing.T) {
			f, h := setupAttachments(t, 350, 460, nil)
			h.SetDirection(dir)
			var names []string
			for i := range 4 {
				file := fmt.Sprintf("long-attachment-%d-report.json", i)
				names = append(names, file)
				f.files.AddCandidates([]dropzone.Candidate{{Name: file, Size: 1024}})
			}
			h.SettleFrames(4)
			first := h.MustFind("Remove " + names[0])
			for i, file := range names {
				label := h.MustAccessByRole(ui.RoleText, file)
				remove := h.MustAccessByRole(ui.RoleButton, "Remove "+file)
				if label.Bounds.W != label.UnclippedBounds.W || remove.Bounds.W != remove.UnclippedBounds.W || label.Offscreen || remove.Offscreen {
					t.Fatalf("page %d clipped %s: label=%v/%v remove=%v/%v", i, file, label.Bounds, label.UnclippedBounds, remove.Bounds, remove.UnclippedBounds)
				}
				click(t, h, "Show 3 more attachments")
			}
			if got := h.MustFind("Remove " + names[0]); got != first {
				t.Fatalf("extra stop after final file: %v vs %v", got, first)
			}
		})
	}
}

func TestComposerDockWholePages(t *testing.T) {
	f, h := setupAttachments(t, 350, 460, nil)
	for i := range 4 {
		f.files.AddCandidates([]dropzone.Candidate{{Name: fmt.Sprintf("long-attachment-%d-report.json", i), Size: 1024}})
	}
	h.SettleFrames(4)
	for i := range 4 {
		for j := range 4 {
			label := h.MustAccessByRole(ui.RoleText, fmt.Sprintf("long-attachment-%d-report.json", j))
			if !label.Offscreen && label.Bounds.W != label.UnclippedBounds.W {
				t.Fatalf("page %d partial label %d: %v vs %v", i, j, label.Bounds, label.UnclippedBounds)
			}
		}
		click(t, h, "Show 3 more attachments")
	}
}

func TestComposerDockNarrowImages(t *testing.T) {
	f, h := setupAttachments(t, 220, 460, nil)
	png := makeTestPNG(t, 8, 8, color.RGBA{R: 180, A: 255})
	for _, file := range []string{"first-photo.png", "second-photo.png"} {
		f.files.AddPNGBytes(file, png)
	}
	h.SettleFrames(5)
	for _, file := range []string{"first-photo.png", "second-photo.png", "first-photo.png"} {
		for _, name := range []string{"Inspect image " + file, "Remove " + file} {
			b := h.MustAccessByRole(ui.RoleButton, name)
			if b.Offscreen || b.Bounds.W != b.UnclippedBounds.W || b.Bounds.W <= 0 {
				t.Fatalf("page %s, clipped %s %v/%v, %v", file, name, b.Bounds, b.UnclippedBounds, h.Texts())
			}
		}
		click(t, h, "Show 1 more attachments")
	}
	h.Scroll(h.MustFind("Remove second-photo.png").Center(), -30, 0)
	h.Frame()
	if h.MustAccessByRole(ui.RoleButton, "Remove second-photo.png").Offscreen && h.MustAccessByRole(ui.RoleButton, "Remove first-photo.png").Offscreen {
		t.Error("partial wheel step left no complete image")
	}
}

func TestDockSmallReverseScroll(t *testing.T) {
	for _, dx := range []float32{-3, -4} {
		f, h := setupAttachments(t, 220, 460, nil)
		png := makeTestPNG(t, 8, 8, color.RGBA{R: 180, A: 255})
		f.files.AddPNGBytes("first.png", png)
		f.files.AddPNGBytes("second.png", png)
		h.SettleFrames(5)
		click(t, h, "Show 1 more attachments")
		h.Scroll(h.MustFind("Remove second.png").Center(), dx, 0)
		h.Frame()
		if h.MustAccessByRole(ui.RoleButton, "Remove first.png").Offscreen && h.MustAccessByRole(ui.RoleButton, "Remove second.png").Offscreen {
			t.Errorf("scroll %g hid both images", dx)
		}
	}
	f, h := setupAttachments(t, 360, 460, nil)
	for i := range 5 {
		f.files.AddCandidates([]dropzone.Candidate{{Name: fmt.Sprintf("item-%d-report-file.txt", i), Size: 1024}})
	}
	h.SettleFrames(5)
	for range 2 {
		click(t, h, "Show 4 more attachments")
	}
	const label = "item-2-report-file.txt"
	before := h.MustAccessByRole(ui.RoleText, label)
	h.Scroll(before.Bounds.Center(), -5, 0)
	h.Frame()
	if after := h.MustAccessByRole(ui.RoleText, label); before.Offscreen || after.Offscreen || after.Bounds.X-before.Bounds.X != 5 {
		t.Fatalf("small scroll skipped current item %v to %v", before.Bounds, after.Bounds)
	}
}
