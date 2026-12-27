package speechbubble_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/speechbubble"
)

func TestInlineChipUpdatesWidthWhenFontSizeChanges(t *testing.T) {
	small := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 12}})
	large := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 16}})
	app := ui.NewSignal(small)
	const text = "example-attachment.pdf"
	tt := testkit.New(t, func() {
		theme.AdoptAppearance(app)
		speechbubble.Bubble(speechbubble.Options{
			Text: prop.Str(text), FullWidth: true, PreviewLines: -1,
			InlineTags:       []speechbubble.InlineTag{{End: len(text), Label: text}},
			OnInlineTagClick: func(speechbubble.InlineTag) {},
		})
	}, testkit.WithSize(440, 160))
	width := func() float32 {
		t.Helper()
		tag, ok := tt.AccessByRole(ui.RoleButton, text)
		if !ok {
			t.Fatalf("inline chip %q is missing", text)
		}
		return tag.Bounds.W
	}
	tt.Frame()
	before := width()
	app.Set(large)
	tt.Frame()
	if after := width(); after <= before {
		t.Fatalf("inline chip width after changing font size = %v, want more than %v", after, before)
	}
}

func manyChipBubble(t testing.TB) (*testkit.Harness, *ui.Signal[bool]) {
	var body strings.Builder
	var tags []speechbubble.InlineTag
	for i := range 70 {
		start := body.Len()
		body.WriteString("tag")
		tags = append(tags, speechbubble.InlineTag{Start: start, End: body.Len(), Kind: speechbubble.InlineTagKind(i % 4)})
		body.WriteByte(' ')
	}
	expanded := ui.NewSignal(false)
	h := testkit.New(t, func() {
		speechbubble.Bubble(speechbubble.Options{
			Text: prop.Str(body.String()), InlineTags: tags, FullWidth: true,
			PreviewLines: 1, Expanded: expanded, Metadata: prop.Str("footer"),
		})
	}, testkit.WithSize(640, 600), testkit.WithReduceMotion(false))
	h.Advance(time.Second)
	return h, expanded
}

func TestChipLayoutDuringDisclosure(t *testing.T) {
	h, expanded := manyChipBubble(t)
	expanded.Set(true)
	for range 3 {
		h.Frame()
	}
	y := h.MustFind("footer").Y
	before := h.Stats().Bindings
	h.Frame()
	if h.MustFind("footer").Y <= y {
		t.Fatal("disclosure did not advance")
	}
	delta := h.Stats().Bindings - before
	t.Logf("height-only frame ran %d bindings", delta)
	if delta >= 70 {
		t.Fatalf("height-only frame ran %d bindings for 70 chips", delta)
	}
}

func BenchmarkChipDisclosure(b *testing.B) {
	h, expanded := manyChipBubble(b)
	b.ReportAllocs()
	for b.Loop() {
		expanded.Set(!expanded.Peek())
		for range 16 {
			h.Frame()
		}
	}
}
