package speechbubble_test

import (
	"fmt"
	"hash/fnv"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSpeechBubbleInlineTagAdversarialKeysDoNotCollide(t *testing.T) {
	dirtyID := "bad\x00tag\n{1}"
	h := fnv.New64a()
	_, _ = h.Write([]byte(dirtyID))
	hashLookalike := fmt.Sprintf("h-%016x", h.Sum64())
	longID := strings.Repeat("inline-tag-", 6)

	text := "Run /cmd with $skill on @file1 and @file2 plus @anon and @anon again."
	tagFor := func(tok string, offset int, id string, kind speechbubble.InlineTagKind) speechbubble.InlineTag {
		idx := strings.Index(text[offset:], tok)
		if idx < 0 {
			t.Fatalf("token %q not found from %d", tok, offset)
		}
		start := offset + idx
		return speechbubble.InlineTag{
			ID:    id,
			Start: start,
			End:   start + len(tok),
			Kind:  kind,
		}
	}
	firstAnon := strings.Index(text, "@anon")
	tags := []speechbubble.InlineTag{
		tagFor("/cmd", 0, "editor", speechbubble.TagCommand),
		tagFor("$skill", 0, dirtyID, speechbubble.TagSkill),
		tagFor("@file1", 0, hashLookalike, speechbubble.TagReference),
		tagFor("@file2", 0, longID, speechbubble.TagReference),
		tagFor("@anon", 0, "", speechbubble.TagReference),
		tagFor("@anon", firstAnon+1, "", speechbubble.TagReference),
	}

	var clicked []string
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text:       prop.Str(text),
				InlineTags: tags,
				OnInlineTagClick: func(tag speechbubble.InlineTag) {
					clicked = append(clicked, tag.ID)
				},
			})
		})
	}, testkit.WithSize(640, 200), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	for _, want := range []struct {
		label string
		id    string
	}{
		{"/cmd", "editor"},
		{"$skill", dirtyID},
		{"@file1", hashLookalike},
		{"@file2", longID},
	} {
		btn, ok := tt.AccessByRole(ui.RoleButton, want.label)
		if !ok {
			t.Fatalf("missing inline tag button %q", want.label)
		}
		tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	}
	if len(clicked) != 4 || clicked[0] != "editor" || clicked[1] != dirtyID || clicked[2] != hashLookalike || clicked[3] != longID {
		t.Fatalf("clicked IDs = %#v, want exact distinct IDs", clicked)
	}
}
