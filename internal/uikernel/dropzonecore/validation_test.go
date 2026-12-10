package dropzonecore_test

import (
	"math"
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
)

func TestFormatFileSize(t *testing.T) {
	cases := []struct {
		bytes int64
		want  string
	}{
		{-42, "0 B"},
		{0, "0 B"},
		{512, "512 B"},
		{1023, "1023 B"},
		{1024, "1 KB"},
		{1536, "2 KB"},
		{1024*1024 - 1, "1024 KB"},
		{1024 * 1024, "1 MB"},
		{1024*1024 + 512*1024, "1.5 MB"},
		{2*1024*1024 + 40*1024, "2 MB"},
		{10 * 1024 * 1024, "10 MB"},
		{10*1024*1024 + 600*1024, "11 MB"},
		{math.MaxInt64, "8796093022208 MB"},
	}
	for _, tc := range cases {
		if got := dropzonecore.FormatFileSize(tc.bytes); got != tc.want {
			t.Errorf("FormatFileSize(%d) = %q, want %q", tc.bytes, got, tc.want)
		}
	}
}

func TestParseAcceptAndMatchesAccept(t *testing.T) {
	spec := dropzonecore.ParseAccept(" .PDF , .png , .pdf , image/* , IMAGE/* , application/pdf , . , invalid , ")
	if !slices.Equal(spec.Extensions, []string{"pdf", "png"}) {
		t.Fatalf("Extensions = %q, want [pdf png]", spec.Extensions)
	}
	if !slices.Equal(spec.MIMETypes, []string{"image/*", "application/pdf"}) {
		t.Fatalf("MIMETypes = %q, want [image/* application/pdf]", spec.MIMETypes)
	}
	if wild := dropzonecore.ParseAccept(".pdf, */*"); len(wild.Extensions) != 0 || len(wild.MIMETypes) != 0 {
		t.Fatalf("wildcard ParseAccept = %+v, want empty", wild)
	}
	if wild := dropzonecore.ParseAccept("*"); len(wild.Extensions) != 0 || len(wild.MIMETypes) != 0 {
		t.Fatalf("star ParseAccept = %+v, want empty", wild)
	}

	matchCases := []struct {
		accept, name, mime string
		want               bool
	}{
		{"", "anything.bin", "", true},
		{"   , , ", "anything.bin", "", true},
		{"*", "anything.bin", "", true},
		{".pdf, */*", "anything.bin", "", true},
		{".pdf, .png", "REPORT.PDF", "", true},
		{".pdf, .png", "notes.txt", "", false},
		{"image/*", "photo.webp", "", true},
		{"image/*", "blob", "IMAGE/PNG; charset=binary", true},
		{"image/*", "notes.txt", "text/plain", false},
		{"application/pdf", "doc.pdf", "", true},
		{"application/pdf", "doc.bin", "application/pdf; version=1.7", true},
		{"application/pdf", "doc.bin", "", false},
	}
	for _, tc := range matchCases {
		if got := dropzonecore.MatchesAccept(tc.accept, tc.name, tc.mime); got != tc.want {
			t.Errorf("MatchesAccept(%q, %q, %q) = %v, want %v", tc.accept, tc.name, tc.mime, got, tc.want)
		}
	}
}

func TestInferMIMETypeClassifyAndBitmapChecks(t *testing.T) {
	mimeCases := map[string]string{
		"a.png": "image/png", "a.JPG": "image/jpeg", "a.gif": "image/gif", "a.webp": "image/webp",
		"a.svg": "image/svg+xml", "a.avif": "image/avif", "a.heic": "image/heic", "a.bmp": "image/bmp",
		"a.ico": "image/x-icon", "a.pdf": "application/pdf", "a.txt": "text/plain", "a.log": "text/plain",
		"a.md": "text/markdown", "a.csv": "text/csv", "a.json": "application/json", "a.doc": "application/msword",
		"a.docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document", "a.rtf": "application/rtf",
		"a.mov": "video/quicktime", "a.mp4": "video/mp4", "a.webm": "video/webm", "a.avi": "video/x-msvideo",
		"a.mkv": "video/x-matroska", "a.mp3": "audio/mpeg", "a.wav": "audio/wav", "a.zip": "application/zip",
		"a.gz": "application/gzip", "a.tar": "application/x-tar", "a.rar": "application/vnd.rar",
		"a.7z": "application/x-7z-compressed", "a.go": "text/x-go", "a.tsx": "text/typescript",
		"a.jsx": "text/javascript", "a.py": "text/x-python", "a.rs": "text/x-rust", "a.yml": "text/yaml",
		"a.toml": "text/x-toml", "a.sh": "text/x-shellscript", "a.sql": "text/x-sql", "a.patch": "text/x-diff",
		"a.c": "text/x-c", "a.cpp": "text/x-c++", "a.java": "text/x-java", "a.rb": "text/x-ruby",
		"a.php": "text/x-php", "a.swift": "text/x-swift", "a.kt": "text/x-kotlin", "a.unknown": "",
	}
	for name, want := range mimeCases {
		if got := dropzonecore.InferMIMEType(name); got != want {
			t.Errorf("InferMIMEType(%q) = %q, want %q", name, got, want)
		}
	}

	classifyCases := []struct {
		name, mime string
		want       dropzonecore.FileCategory
	}{
		{"pic.png", "", dropzonecore.CategoryImage},
		{"clip.mp4", "", dropzonecore.CategoryVideo},
		{"bundle.tar", "", dropzonecore.CategoryArchive},
		{"spec.md", "", dropzonecore.CategoryDocument},
		{"main.go", "", dropzonecore.CategoryCode},
		{"blob", "image/jpeg; q=90", dropzonecore.CategoryImage},
		{"blob", "video/mp4", dropzonecore.CategoryVideo},
		{"blob", "application/javascript", dropzonecore.CategoryCode},
		{"blob", "text/x-custom", dropzonecore.CategoryCode},
		{"blob", "text/plain; charset=utf-8", dropzonecore.CategoryDocument},
		{"blob", "application/pdf", dropzonecore.CategoryDocument},
		{"blob", "application/octet-stream", dropzonecore.CategoryGeneric},
	}
	for _, tc := range classifyCases {
		if got := dropzonecore.ClassifyFile(tc.name, tc.mime); got != tc.want {
			t.Errorf("ClassifyFile(%q, %q) = %v, want %v", tc.name, tc.mime, got, tc.want)
		}
	}

	if !dropzonecore.DecodableBitmapExtension("a.PNG", "") ||
		!dropzonecore.DecodableBitmapExtension("blob", "image/webp") ||
		dropzonecore.DecodableBitmapExtension("a.svg", "image/svg+xml") {
		t.Fatal("unexpected DecodableBitmapExtension result")
	}

	if !dropzonecore.ValidBitmapDimensions(1, 1) ||
		!dropzonecore.ValidBitmapDimensions(4096, 4096) ||
		dropzonecore.ValidBitmapDimensions(0, 10) ||
		dropzonecore.ValidBitmapDimensions(10, -1) ||
		dropzonecore.ValidBitmapDimensions(4097, 1) {
		t.Fatal("unexpected ValidBitmapDimensions result")
	}
	if dropzonecore.ClampPercent(float32(math.NaN())) != 0 ||
		dropzonecore.ClampPercent(-5) != 0 ||
		dropzonecore.ClampPercent(42.5) != 42.5 ||
		dropzonecore.ClampPercent(120) != 100 {
		t.Fatal("unexpected ClampPercent result")
	}
}

func TestBatchAdmitterRulesDuplicatesAndOverflow(t *testing.T) {
	if got := dropzonecore.EffectiveMaxFiles(true, 10); got != 1 {
		t.Fatalf("SingleFile max = %d, want 1", got)
	}
	if got := dropzonecore.EffectiveMaxFiles(false, 0); got != dropzonecore.DefaultMaxFiles {
		t.Fatalf("default max = %d, want %d", got, dropzonecore.DefaultMaxFiles)
	}
	if got := dropzonecore.NormalizeCandidateName("  ", "/tmp/report.pdf"); got != "report.pdf" {
		t.Fatalf("NormalizeCandidateName fallback = %q", got)
	}
	if got := dropzonecore.NormalizeCandidateName("", ""); got != "attachment" {
		t.Fatalf("NormalizeCandidateName blank = %q", got)
	}
	if dropzonecore.ResolveSource(dropzonecore.SourceInitial, "/a") != dropzonecore.SourcePath ||
		dropzonecore.ResolveSource(dropzonecore.SourceInitial, "") != dropzonecore.SourceMemory ||
		dropzonecore.ResolveSource(dropzonecore.SourceClipboardImage, "") != dropzonecore.SourceClipboardImage {
		t.Fatal("unexpected ResolveSource result")
	}

	// Nil receiver guards.
	var nilAdmitter *dropzonecore.BatchAdmitter
	if nilAdmitter.Room() != 0 || nilAdmitter.MaxFiles() != dropzonecore.DefaultMaxFiles ||
		nilAdmitter.RejectedCount() != 0 || nilAdmitter.FirstRejectedName() != "" || nilAdmitter.Overflow() {
		t.Fatal("nil BatchAdmitter accessors returned non-default values")
	}
	if _, dec := nilAdmitter.Evaluate(dropzonecore.CandidateInput{Name: "a.txt"}); dec != dropzonecore.AdmitOverflow {
		t.Fatalf("nil Evaluate decision = %v, want AdmitOverflow", dec)
	}

	existing := []dropzonecore.PathIdentity{{Path: "/a/dup.txt", Size: 100, ModNano: 10}}
	admitter := dropzonecore.NewBatchAdmitter(
		dropzonecore.ValidationPolicy{Accept: ".txt,.png", MaxFiles: 3, MaxSize: 200},
		len(existing),
		func(i int) (dropzonecore.PathIdentity, bool) { return existing[i], true },
	)
	if admitter.Room() != 2 || admitter.MaxFiles() != 3 {
		t.Fatalf("room=%d max=%d, want 2, 3", admitter.Room(), admitter.MaxFiles())
	}

	// 1. Type rejection.
	if _, dec := admitter.Evaluate(dropzonecore.CandidateInput{Name: "bad.exe"}); dec != dropzonecore.AdmitRejectedType {
		t.Fatalf("bad.exe decision = %v, want AdmitRejectedType", dec)
	}
	if admitter.RejectedCount() != 1 || admitter.FirstRejectedName() != "bad.exe" {
		t.Fatalf("rejected=%d first=%q", admitter.RejectedCount(), admitter.FirstRejectedName())
	}

	// 2. Duplicate of existing disk revision.
	if _, dec := admitter.Evaluate(dropzonecore.CandidateInput{Path: "/a/dup.txt", Size: 100, ModNano: 10}); dec != dropzonecore.AdmitDuplicate {
		t.Fatalf("existing dup decision = %v, want AdmitDuplicate", dec)
	}

	// 3. Same path with different revision is admitted, and oversize is flagged.
	adm, dec := admitter.Evaluate(dropzonecore.CandidateInput{Path: "/a/dup.txt", Size: 250, ModNano: 20})
	if dec != dropzonecore.AdmitOK || !adm.TooLarge || adm.Name != "dup.txt" || adm.Source != dropzonecore.SourcePath {
		t.Fatalf("revised disk file = %+v, dec=%v", adm, dec)
	}

	// 4. In-batch duplicate of item #3 is skipped.
	if _, dec := admitter.Evaluate(dropzonecore.CandidateInput{Path: "/a/dup.txt", Size: 250, ModNano: 20}); dec != dropzonecore.AdmitDuplicate {
		t.Fatalf("in-batch dup decision = %v, want AdmitDuplicate", dec)
	}

	// 5. In-memory file infers size from DataLen and fills remaining room.
	adm, dec = admitter.Evaluate(dropzonecore.CandidateInput{Name: "shot.png", DataLen: 64, ReadError: "denied"})
	if dec != dropzonecore.AdmitOK || adm.Size != 64 || adm.TooLarge || !adm.Unreadable || adm.Source != dropzonecore.SourceMemory {
		t.Fatalf("in-memory item = %+v, dec=%v", adm, dec)
	}

	// 6. Capacity overflow.
	if _, dec := admitter.Evaluate(dropzonecore.CandidateInput{Name: "extra.txt", Size: -5}); dec != dropzonecore.AdmitOverflow || !admitter.Overflow() {
		t.Fatalf("overflow decision = %v, overflow=%v", dec, admitter.Overflow())
	}
}
