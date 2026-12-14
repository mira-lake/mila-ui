package dropzone_test

import (
	"bytes"
	"image"
	"image/png"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
)

func TestLocaleNormalizationHandlesWhitespaceAndEmpty(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.txt")
	defaultCands := dropzone.PreparePaths([]string{missing}, "")
	spaceCands := dropzone.PreparePaths([]string{missing}, "   ")
	enTrimCands := dropzone.PreparePaths([]string{missing}, " en ")
	enCands := dropzone.PreparePaths([]string{missing}, "en")
	if len(defaultCands) != 1 || len(spaceCands) != 1 || defaultCands[0].ReadError == "" || defaultCands[0].ReadError != spaceCands[0].ReadError {
		t.Fatalf("PreparePaths whitespace locale mismatch: default=%+v space=%+v", defaultCands, spaceCands)
	}
	if len(enTrimCands) != 1 || len(enCands) != 1 || enTrimCands[0].ReadError != enCands[0].ReadError {
		t.Fatalf("PreparePaths trimmed English locale mismatch: trimmed=%+v exact=%+v", enTrimCands, enCands)
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	defaultPNG, ok1 := dropzone.PreparePNGBytes("", buf.Bytes(), "")
	spacePNG, ok2 := dropzone.PreparePNGBytes("", buf.Bytes(), " \t ")
	enTrimPNG, ok3 := dropzone.PreparePNGBytes("", buf.Bytes(), " en ")
	enPNG, ok4 := dropzone.PreparePNGBytes("", buf.Bytes(), "en")
	for _, cand := range []dropzone.Candidate{defaultPNG, spacePNG, enTrimPNG, enPNG} {
		if cand.Thumbnail != nil {
			t.Cleanup(cand.Thumbnail.ReleasePixels)
		}
	}
	if !ok1 || !ok2 || !ok3 || !ok4 {
		t.Fatalf("PreparePNGBytes failed: %t %t %t %t", ok1, ok2, ok3, ok4)
	}
	if defaultPNG.Name == "" || defaultPNG.Name != spacePNG.Name {
		t.Fatalf("PreparePNGBytes whitespace locale mismatch: default=%q space=%q", defaultPNG.Name, spacePNG.Name)
	}
	if enTrimPNG.Name != enPNG.Name {
		t.Fatalf("PreparePNGBytes trimmed English locale mismatch: trimmed=%q exact=%q", enTrimPNG.Name, enPNG.Name)
	}

	s := dropzone.NewState()
	defer s.Close()
	s.Configure(dropzone.Rules{Locale: "  en  ", MaxSize: 4})
	_ = s.AddCandidates([]dropzone.Candidate{{Name: "big.txt", Size: 16}})
	items := s.Summaries()
	if len(items) != 1 || items[0].Error == "" {
		t.Fatalf("expected oversized item error, got %+v", items)
	}

	sExact := dropzone.NewState()
	defer sExact.Close()
	sExact.Configure(dropzone.Rules{Locale: "en", MaxSize: 4})
	_ = sExact.AddCandidates([]dropzone.Candidate{{Name: "big.txt", Size: 16}})
	if items[0].Error != sExact.Summaries()[0].Error {
		t.Fatalf("State.Configure locale not normalized: got %q, want %q", items[0].Error, sExact.Summaries()[0].Error)
	}

	sSync := dropzone.NewState()
	defer sSync.Close()
	var ctx *ui.Context
	tt := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Watch(ctx.Locale, func(_, _ string) {
			sSync.Sync(ctx, dropzone.Options{MaxSize: func() int64 { return 4 }})
		})
	}, testkit.WithSize(200, 100))
	tt.SetLocale("   ")
	tt.Frame()
	_ = sSync.AddCandidates([]dropzone.Candidate{{Name: "big.txt", Size: 16}})
	sDef := dropzone.NewState()
	defer sDef.Close()
	sDef.Configure(dropzone.Rules{MaxSize: 4})
	_ = sDef.AddCandidates([]dropzone.Candidate{{Name: "big.txt", Size: 16}})
	if sSync.Summaries()[0].Error != sDef.Summaries()[0].Error {
		t.Fatalf("State.Sync whitespace locale mismatch: got %q, want %q", sSync.Summaries()[0].Error, sDef.Summaries()[0].Error)
	}
}
