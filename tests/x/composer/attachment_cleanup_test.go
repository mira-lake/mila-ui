package composer_test

import (
	"image/color"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

// locateAnchorRefs records rune offsets for successive tokens in a test draft.
func locateAnchorRefs(t *testing.T, text string, refs ...composer.Reference) []composer.Reference {
	t.Helper()
	pos := 0
	for i, ref := range refs {
		n := strings.Index(text[pos:], ref.Token)
		if n < 0 {
			t.Fatalf("missing %q after byte %d in %q", ref.Token, pos, text)
		}
		pos += n
		refs[i].RuneStart = utf8.RuneCountInString(text[:pos])
		pos += len(ref.Token)
		refs[i].RuneEnd = utf8.RuneCountInString(text[:pos])
	}
	return refs
}

func TestAttachmentCleanupBesideMention(t *testing.T) {
	for _, action := range []string{"clear", "remove", "restore"} {
		for _, gap := range []struct{ name, text string }{{"joined", ""}, {"spaced", " "}} {
			t.Run(action+"/"+gap.name, func(t *testing.T) {
				f, tt := setupAttachments(t, 760, 360, nil)
				s := f.state
				if err := tt.Click("Message composer"); err != nil {
					t.Fatal(err)
				}
				snippet := s.AddPastedSnippet("[首]\n完整🙂")
				other := s.AddPastedSnippet("保留\n粘贴")
				first := composer.Reference{ID: snippet.ID, Trigger: composer.TriggerAttachment, Category: "paste", Token: "[首]"}
				duplicate := first
				duplicate.Token = "，附件"
				mention := composer.Reference{ID: "doc", Trigger: composer.TriggerMention, Token: "@note"}
				entity := composer.Reference{ID: snippet.ID, Trigger: composer.TriggerEntity, Token: "#组", Variant: "short", Meta: map[string]string{"scope": "group"}}
				retained := composer.Reference{ID: other.ID, Trigger: composer.TriggerAttachment, Category: "paste", Token: "[留]"}

				draft := "题🙂 [首] @note，附件" + gap.text + "正文。 #组 [留]！"
				s.ReplaceDraftWithReferences(draft, locateAnchorRefs(t, draft, first, mention, duplicate, entity, retained))
				s.Text = "新增 " + s.Text // The host edits the binding before the next frame.
				prefix := "新增 题🙂 "
				suffix := "@note" + gap.text + "正文。 #组 "
				var wantRefs []composer.Reference
				if gap.text != "" {
					wantRefs = append(wantRefs, mention)
				}
				wantRefs = append(wantRefs, entity)
				switch action {
				case "clear":
					s.ClearAttachments(f.files)
				case "remove":
					if !s.RemovePastedSnippet(snippet.ID) {
						t.Fatal("snippet missing")
					}
				case "restore":
					if !s.RestorePastedSnippet(snippet.ID) {
						t.Fatal("snippet missing")
					}
					prefix += snippet.Text
					suffix = " " + suffix
				}

				var wantCards []composer.PastedSnippet
				var wantBadge string
				if action != "clear" {
					suffix += "[留]"
					wantRefs = append(wantRefs, retained)
					wantCards = []composer.PastedSnippet{other}
					wantBadge = "留"
				}
				suffix += "！"
				tt.Frame()
				want := prefix + suffix
				if s.Text != want {
					t.Fatalf("text = %q, want %q", s.Text, want)
				}
				if got, want := s.References(), locateAnchorRefs(t, want, wantRefs...); !reflect.DeepEqual(got, want) {
					t.Fatalf("references = %+v, want %+v", got, want)
				}
				if got := s.PastedSnippets(); !reflect.DeepEqual(got, wantCards) {
					t.Fatalf("cards = %+v, want %+v", got, wantCards)
				}
				if s.AnchorBadge(snippet.ID) != "" || s.AnchorBadge(other.ID) != wantBadge {
					t.Fatalf("badges = %q, %q", s.AnchorBadge(snippet.ID), s.AnchorBadge(other.ID))
				}
				tt.Type("新")
				if want := prefix + "新" + suffix; s.Text != want {
					t.Fatalf("typed at %q, want %q", s.Text, want)
				}
			})
		}
	}
}

func TestAttachmentCleanupExposedSpaces(t *testing.T) {
	s := composer.NewState()
	t.Cleanup(s.Close)
	snip := s.AddPastedSnippet("one\ntwo")
	// Both matches have a space on the left. Trimming both exposed spaces
	// also takes the leading byte of another reference.
	draft := "开 [一] [二]  [留]\t[一]。"
	first := composer.Reference{ID: snip.ID, Trigger: composer.TriggerAttachment, Token: "[一] "}
	second := composer.Reference{ID: snip.ID, Trigger: composer.TriggerAttachment, Token: "[二]"}
	other := composer.Reference{ID: "file", Trigger: composer.TriggerAttachment, Token: " [留]"}
	s.ReplaceDraftWithReferences(draft, locateAnchorRefs(t, draft, first, second, other))
	if got := len(s.References()); got != 3 {
		t.Fatalf("initial reference count = %d", got)
	}
	if !s.RemovePastedSnippet(snip.ID) || s.Text != "开 [留]\t[一]。" || len(s.References()) != 0 {
		t.Fatalf("text = %q, references = %+v", s.Text, s.References())
	}
}

func TestSnippetCleanupBeforeAnchorInsertion(t *testing.T) {
	for _, action := range []string{"remove", "restore"} {
		t.Run(action, func(t *testing.T) {
			s := composer.NewState()
			t.Cleanup(s.Close)
			tt := testkit.NewDeferred(t, func() {
				composer.Composer(s, composer.Options{
					Attachments: composer.AttachmentOptions{Enabled: prop.True, InlineAnchors: prop.True},
				})
			}, 760, 360)
			tt.SetLocale("en")
			tt.Frame()
			sn := s.AddPastedSnippet("one\ntwo")
			other := s.AddPastedSnippet("three\nfour")
			s.QueueAttachmentAnchor(sn.ID, "paste", sn.Preview)
			s.QueueAttachmentAnchor(other.ID, "paste", other.Preview)
			wantProse := ""
			if action == "remove" {
				s.RemovePastedSnippet(sn.ID)
			} else {
				s.RestorePastedSnippet(sn.ID)
				wantProse = sn.Text
			}
			tt.Frame()
			refs := s.References()
			if len(refs) != 1 || refs[0].ID != other.ID || s.AnchorBadge(sn.ID) != "" {
				t.Fatalf("deferred references = %+v, removed badge = %q", refs, s.AnchorBadge(sn.ID))
			}
			if refs[0].Token != "[Paste 1]" || strings.Replace(s.Text, refs[0].Token, "", 1) != wantProse {
				t.Fatalf("text after %s = %q", action, s.Text)
			}
		})
	}
}

func TestClearAttachmentsClearsOwnedAndSuppliedFiles(t *testing.T) {
	s := composer.NewState()
	files := dropzone.NewState()
	t.Cleanup(s.Close)
	t.Cleanup(files.Close)
	tt := testkit.NewDeferred(t, func() {
		composer.Composer(s, composer.Options{
			Attachments: composer.AttachmentOptions{Enabled: prop.True, InlineAnchors: prop.True},
		})
	}, 760, 360)
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Message composer"); err != nil {
		t.Fatal(err)
	}
	png := makeTestPNG(t, 8, 8, color.RGBA{G: 180, A: 255})
	if _, ok := files.AddPNGBytes("chart.png", png); !ok {
		t.Fatal("adding supplied file failed")
	}
	paste := func() composer.Reference {
		t.Helper()
		tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, png))))
		tt.Key(ui.Ctrl, ui.KeyV)
		s.FlushAttachments()
		tt.Frame()
		refs := s.References()
		if len(refs) != 1 || refs[0].Token != "[Image 1]" {
			t.Fatalf("pasted image references = %+v", refs)
		}
		if _, ok := s.AttachmentData(refs[0].ID); !ok {
			t.Fatal("missing internally owned image data")
		}
		return refs[0]
	}
	old := paste()
	s.ClearAttachments(files)
	tt.Frame()
	if _, ok := s.AttachmentData(old.ID); ok || files.Len() != 0 || s.Text != "" || s.AnchorBadge(old.ID) != "" {
		t.Fatalf("clear left owned data = %v, supplied files = %d, text = %q, badge = %q", ok, files.Len(), s.Text, s.AnchorBadge(old.ID))
	}
	paste()
}

func TestAtomicDeleteKeepsOtherOccurrenceOfSnippet(t *testing.T) {
	f, tt := setupAttachments(t, 760, 360, nil)
	if err := tt.Click("Message composer"); err != nil {
		t.Fatal(err)
	}
	s := f.state
	sn := s.AddPastedSnippet("multi\nline")
	ref := composer.Reference{ID: sn.ID, Trigger: composer.TriggerAttachment, Category: "paste", Token: "[粘贴]"}
	draft := "[粘贴] 正文 [粘贴]"
	s.ReplaceDraftWithReferences(draft, locateAnchorRefs(t, draft, ref, ref))
	tt.Frame()
	tt.Key(0, ui.KeyBackspace)
	if s.Text != draft {
		t.Fatalf("first Backspace changed %q", s.Text)
	}
	tt.Key(0, ui.KeyBackspace)
	if got := s.References(); len(got) != 1 || got[0].RuneStart != 0 || s.Text != "[粘贴] 正文 " || len(s.PastedSnippets()) != 1 {
		t.Fatalf("second Backspace left text %q, references %+v, cards %+v", s.Text, got, s.PastedSnippets())
	}
}

func TestAttachmentCleanupAfterFilesDisappear(t *testing.T) {
	f, tt := setupAttachments(t, 760, 360, nil)
	png := makeTestPNG(t, 8, 8, color.RGBA{R: 200, A: 255})
	one, ok := f.files.AddPNGBytes("one.png", png)
	if !ok {
		t.Fatal("adding one.png failed")
	}
	two, ok := f.files.AddPNGBytes("two.png", png)
	if !ok {
		t.Fatal("adding two.png failed")
	}
	s := f.state
	paste := s.AddPastedSnippet("keep\nthis")
	first := composer.Reference{ID: one.ID, Trigger: composer.TriggerAttachment, Token: "[一]"}
	second := composer.Reference{ID: two.ID, Trigger: composer.TriggerAttachment, Token: "，二"}
	mention := composer.Reference{ID: "doc", Trigger: composer.TriggerMention, Token: "@doc"}
	retained := composer.Reference{ID: paste.ID, Trigger: composer.TriggerAttachment, Category: "paste", Token: "[留]"}
	draft := "看 [一] @doc，二正文。\n[留]"
	s.ReplaceDraftWithReferences(draft, locateAnchorRefs(t, draft, first, mention, second, retained))
	tt.Frame()
	f.files.Clear()
	tt.Frame()

	want := "看 @doc正文。\n[留]"
	if s.Text != want || !reflect.DeepEqual(s.References(), locateAnchorRefs(t, want, retained)) {
		t.Fatalf("after files disappeared: text %q, references %+v", s.Text, s.References())
	}
	if s.AnchorBadge(one.ID) != "" || s.AnchorBadge(two.ID) != "" || s.AnchorBadge(paste.ID) != "留" || len(s.PastedSnippets()) != 1 {
		t.Fatalf("remaining badges %q, %q, %q and cards %+v", s.AnchorBadge(one.ID), s.AnchorBadge(two.ID), s.AnchorBadge(paste.ID), s.PastedSnippets())
	}
}
