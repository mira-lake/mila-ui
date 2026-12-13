package dropzonecore

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	// DefaultMaxFiles is the multi-file capacity used when MaxFiles is zero or negative.
	DefaultMaxFiles = 5
	// MaxThumbnailDecodeBytes bounds the encoded size of images eligible for preview decoding.
	MaxThumbnailDecodeBytes = 16 * 1024 * 1024
	// MaxThumbnailDimension bounds the width or height of decoded preview images.
	MaxThumbnailDimension = 4096
	// MaxThumbnailPixels bounds total pixels of decoded preview images.
	MaxThumbnailPixels = 16_777_216 // 4096 * 4096
)

// FileCategory classifies a file for leading row iconography and preview decoding.
type FileCategory uint8

const (
	// CategoryGeneric represents an unclassified file type.
	CategoryGeneric FileCategory = iota
	// CategoryImage represents raster or vector image files.
	CategoryImage
	// CategoryVideo represents video or motion media files.
	CategoryVideo
	// CategoryArchive represents compressed archive bundles.
	CategoryArchive
	// CategoryDocument represents text, Markdown, PDF, or office documents.
	CategoryDocument
	// CategoryCode represents source code, scripts, configuration, or patch files.
	CategoryCode
)

// Status describes the upload lifecycle of a selected file row.
type Status uint8

const (
	// StatusNone indicates a local selection with no upload lifecycle attached.
	StatusNone Status = iota
	// StatusUploading indicates an active host-driven upload in progress.
	StatusUploading
	// StatusUploaded indicates the host confirmed upload completion.
	StatusUploaded
	// StatusFailed indicates validation refusal (such as size limit) or upload failure.
	StatusFailed
)

// SourceKind identifies how an item entered the current selection.
type SourceKind uint8

const (
	// SourceInitial marks items supplied by the host as initial state.
	SourceInitial SourceKind = iota
	// SourcePath marks items added from a local or virtual dropped file path.
	SourcePath
	// SourceClipboardImage marks screenshots pasted from clipboard image bytes.
	SourceClipboardImage
	// SourceMemory marks in-memory candidates supplied directly by the caller.
	SourceMemory
)

// FilterSpec holds normalized file extensions and media type patterns parsed from an Accept rule.
type FilterSpec struct {
	// Extensions lists lowercase extensions without leading dots (for example, "pdf", "png").
	Extensions []string
	// MIMETypes lists lowercase media types or wildcard patterns (for example, "image/*", "application/pdf").
	MIMETypes []string
}

// PathIdentity uniquely identifies one file revision on disk for duplicate detection.
type PathIdentity struct {
	Path    string
	Size    int64
	ModNano int64
}

// ValidationPolicy configures accept, capacity, and individual size constraints.
type ValidationPolicy struct {
	Accept     string
	SingleFile bool
	MaxFiles   int
	MaxSize    int64
}

// EffectiveMaxFiles resolves the maximum number of items permitted by p.
func (p ValidationPolicy) EffectiveMaxFiles() int {
	return EffectiveMaxFiles(p.SingleFile, p.MaxFiles)
}

// EffectiveMaxFiles resolves the active selection capacity for singleFile and maxFiles.
func EffectiveMaxFiles(singleFile bool, maxFiles int) int {
	if singleFile {
		return 1
	}
	if maxFiles <= 0 {
		return DefaultMaxFiles
	}
	return maxFiles
}

// AdmissionDecision reports whether a candidate passed batch validation rules.
type AdmissionDecision uint8

const (
	// AdmitOK indicates the candidate satisfied type, duplicate, and capacity rules.
	AdmitOK AdmissionDecision = iota
	// AdmitRejectedType indicates the candidate failed the Accept filter.
	AdmitRejectedType
	// AdmitDuplicate indicates an identical disk revision already exists in the selection or batch.
	AdmitDuplicate
	// AdmitOverflow indicates no room remained in the selection for this candidate.
	AdmitOverflow
)

// CandidateInput carries pure metadata for one candidate evaluated by BatchAdmitter.
type CandidateInput struct {
	Name      string
	Path      string
	MIMEType  string
	Size      int64
	DataLen   int64
	ModNano   int64
	Source    SourceKind
	ReadError string
}

// AdmittedCandidate holds normalized metadata and validation status for an admitted candidate.
type AdmittedCandidate struct {
	Name       string
	MIMEType   string
	Size       int64
	Source     SourceKind
	Category   FileCategory
	TooLarge   bool
	Unreadable bool
}

// BatchAdmitter validates a batch of incoming candidates against Accept, duplicate
// disk-file identity, capacity, and MaxSize rules.
type BatchAdmitter struct {
	policy            ValidationPolicy
	maxFiles          int
	room              int
	admitted          int
	diskFiles         map[PathIdentity]struct{}
	rejectedCount     int
	firstRejectedName string
	overflow          bool
}

// NewBatchAdmitter creates a BatchAdmitter initialized against policy and existing
// live disk items. Existing items are ignored in SingleFile mode because single-file
// admission replaces the entire selection.
func NewBatchAdmitter(policy ValidationPolicy, existingCount int, existingPathAt func(int) (PathIdentity, bool)) *BatchAdmitter {
	maxFiles := policy.EffectiveMaxFiles()
	room := maxFiles
	var diskFiles map[PathIdentity]struct{}
	if !policy.SingleFile {
		room = max(0, maxFiles-existingCount)
		if existingPathAt != nil {
			for i := range existingCount {
				if id, ok := existingPathAt(i); ok && id.Path != "" {
					if diskFiles == nil {
						diskFiles = make(map[PathIdentity]struct{})
					}
					diskFiles[id] = struct{}{}
				}
			}
		}
	}
	return &BatchAdmitter{
		policy:    policy,
		maxFiles:  maxFiles,
		room:      room,
		diskFiles: diskFiles,
	}
}

// Room returns the maximum number of candidates this batch may admit.
func (a *BatchAdmitter) Room() int {
	if a == nil {
		return 0
	}
	return a.room
}

// MaxFiles returns the effective capacity limit for this batch.
func (a *BatchAdmitter) MaxFiles() int {
	if a == nil {
		return DefaultMaxFiles
	}
	return a.maxFiles
}

// RejectedCount returns how many candidates failed the Accept filter.
func (a *BatchAdmitter) RejectedCount() int {
	if a == nil {
		return 0
	}
	return a.rejectedCount
}

// FirstRejectedName returns the display name of the first candidate rejected by Accept.
func (a *BatchAdmitter) FirstRejectedName() string {
	if a == nil {
		return ""
	}
	return a.firstRejectedName
}

// Overflow reports whether at least one valid, non-duplicate candidate exceeded capacity.
func (a *BatchAdmitter) Overflow() bool {
	if a == nil {
		return false
	}
	return a.overflow
}

// Evaluate validates one candidate and updates batch rejection, duplicate, and overflow counters.
func (a *BatchAdmitter) Evaluate(in CandidateInput) (AdmittedCandidate, AdmissionDecision) {
	if a == nil {
		return AdmittedCandidate{}, AdmitOverflow
	}
	name := normalizeCandidateName(in.Name, in.Path)
	mimeType := in.MIMEType
	if mimeType == "" {
		mimeType = InferMIMEType(name)
	}
	if !MatchesAccept(a.policy.Accept, name, mimeType) {
		a.rejectedCount++
		if a.rejectedCount == 1 {
			a.firstRejectedName = name
		}
		return AdmittedCandidate{Name: name, MIMEType: mimeType}, AdmitRejectedType
	}
	size := in.Size
	if in.DataLen > 0 && in.Path == "" {
		size = in.DataLen
	}
	size = max(0, size)
	if in.Path != "" {
		key := PathIdentity{Path: in.Path, Size: size, ModNano: in.ModNano}
		if _, duplicate := a.diskFiles[key]; duplicate {
			return AdmittedCandidate{Name: name, MIMEType: mimeType, Size: size}, AdmitDuplicate
		}
		if a.diskFiles == nil {
			a.diskFiles = make(map[PathIdentity]struct{})
		}
		a.diskFiles[key] = struct{}{}
	}
	if a.admitted == a.room {
		a.overflow = true
		return AdmittedCandidate{Name: name, MIMEType: mimeType, Size: size}, AdmitOverflow
	}
	a.admitted++
	return AdmittedCandidate{
		Name:       name,
		MIMEType:   mimeType,
		Size:       size,
		Source:     resolveSource(in.Source, in.Path),
		Category:   ClassifyFile(name, mimeType),
		TooLarge:   a.policy.MaxSize > 0 && size > a.policy.MaxSize,
		Unreadable: in.ReadError != "",
	}, AdmitOK
}

func normalizeCandidateName(name, path string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" && path != "" {
		trimmed = filepath.Base(path)
	}
	if trimmed == "" {
		return "attachment"
	}
	return trimmed
}

func resolveSource(source SourceKind, path string) SourceKind {
	if source != SourceInitial {
		return source
	}
	if path != "" {
		return SourcePath
	}
	return SourceMemory
}

// ClampPercent clamps v into [0, 100], mapping NaN and negative values to 0.
func ClampPercent(v float32) float32 {
	return kernelbase.Clamp32(v, 0, 100)
}

// ValidBitmapDimensions reports whether (w, h) fits within thumbnail decode limits.
func ValidBitmapDimensions(w, h int) bool {
	if w <= 0 || h <= 0 || w > MaxThumbnailDimension || h > MaxThumbnailDimension {
		return false
	}
	return int64(w)*int64(h) <= MaxThumbnailPixels
}

// FormatFileSize formats a byte count into a human-readable B, KB, or MB string.
func FormatFileSize(bytes int64) string {
	const kib, mib = 1 << 10, 1 << 20
	var buf [32]byte
	out := buf[:0]
	switch {
	case bytes < kib:
		out = strconv.AppendInt(out, max(bytes, 0), 10)
		out = append(out, " B"...)
	case bytes < mib:
		out = strconv.AppendInt(out, (bytes+kib/2)/kib, 10)
		out = append(out, " KB"...)
	case bytes < 10*mib:
		tenths := (bytes*10 + mib/2) / mib
		out = strconv.AppendInt(out, tenths/10, 10)
		if fraction := tenths % 10; fraction != 0 {
			out = append(out, '.', byte('0'+fraction))
		}
		out = append(out, " MB"...)
	default:
		// Round the remainder so even the largest int64 file size stays exact.
		whole, remainder := bytes/mib, bytes%mib
		out = strconv.AppendInt(out, whole+(remainder+mib/2)/mib, 10)
		out = append(out, " MB"...)
	}
	return string(out)
}

// ParseAccept parses a comma-separated accept rule such as ".pdf,image/*,video/mp4"
// into normalized extensions and MIME patterns suitable for validation and native dialogs.
func ParseAccept(accept string) FilterSpec {
	var spec FilterSpec
	for part := range strings.SplitSeq(accept, ",") {
		token := strings.ToLower(strings.TrimSpace(part))
		if token == "*" || token == "*/*" {
			return FilterSpec{}
		}
		if token == "" {
			continue
		}
		if strings.HasPrefix(token, ".") {
			ext := strings.TrimPrefix(token, ".")
			if ext != "" && !kernelbase.StringsContains(spec.Extensions, ext) {
				spec.Extensions = append(spec.Extensions, ext)
			}
			continue
		}
		if strings.Contains(token, "/") {
			if !kernelbase.StringsContains(spec.MIMETypes, token) {
				spec.MIMETypes = append(spec.MIMETypes, token)
			}
		}
	}
	return spec
}

// MatchesAccept reports whether a file with name and mimeType satisfies accept.
// An empty accept string (or wildcard "*/*") permits all files.
func MatchesAccept(accept, name, mimeType string) bool {
	trimmed := strings.TrimSpace(accept)
	if trimmed == "" {
		return true
	}
	hasRule := false
	lowerName := strings.ToLower(strings.TrimSpace(name))
	resolvedMIME := strings.ToLower(strings.TrimSpace(mimeType))
	if resolvedMIME == "" {
		resolvedMIME = InferMIMEType(lowerName)
	}
	if semi := strings.IndexByte(resolvedMIME, ';'); semi >= 0 {
		resolvedMIME = strings.TrimSpace(resolvedMIME[:semi])
	}
	for raw := range strings.SplitSeq(trimmed, ",") {
		rule := strings.ToLower(strings.TrimSpace(raw))
		if rule == "" {
			continue
		}
		if rule == "*" || rule == "*/*" {
			return true
		}
		hasRule = true
		if strings.HasPrefix(rule, ".") {
			if strings.HasSuffix(lowerName, rule) {
				return true
			}
			continue
		}
		if prefix, ok := strings.CutSuffix(rule, "/*"); ok {
			if strings.HasPrefix(resolvedMIME, prefix+"/") {
				return true
			}
			continue
		}
		if resolvedMIME != "" && resolvedMIME == rule {
			return true
		}
	}
	return !hasRule
}

// InferMIMEType returns a standard lowercase media type inferred from name's extension,
// or an empty string when the extension is unknown.
func InferMIMEType(name string) string {
	switch fileExtension(name) {
	case "png":
		return "image/png"
	case "jpg", "jpeg":
		return "image/jpeg"
	case "gif":
		return "image/gif"
	case "webp":
		return "image/webp"
	case "svg":
		return "image/svg+xml"
	case "avif":
		return "image/avif"
	case "heic":
		return "image/heic"
	case "bmp":
		return "image/bmp"
	case "ico":
		return "image/x-icon"
	case "pdf":
		return "application/pdf"
	case "txt", "log":
		return "text/plain"
	case "md", "markdown":
		return "text/markdown"
	case "csv":
		return "text/csv"
	case "json":
		return "application/json"
	case "doc":
		return "application/msword"
	case "docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case "rtf":
		return "application/rtf"
	case "mov":
		return "video/quicktime"
	case "mp4", "m4v":
		return "video/mp4"
	case "webm":
		return "video/webm"
	case "avi":
		return "video/x-msvideo"
	case "mkv":
		return "video/x-matroska"
	case "mp3":
		return "audio/mpeg"
	case "wav":
		return "audio/wav"
	case "zip":
		return "application/zip"
	case "gz", "tgz":
		return "application/gzip"
	case "tar":
		return "application/x-tar"
	case "rar":
		return "application/vnd.rar"
	case "7z":
		return "application/x-7z-compressed"
	case "go":
		return "text/x-go"
	case "ts", "tsx":
		return "text/typescript"
	case "js", "jsx":
		return "text/javascript"
	case "py":
		return "text/x-python"
	case "rs":
		return "text/x-rust"
	case "yaml", "yml":
		return "text/yaml"
	case "toml":
		return "text/x-toml"
	case "sh":
		return "text/x-shellscript"
	case "sql":
		return "text/x-sql"
	case "diff", "patch":
		return "text/x-diff"
	case "c", "h":
		return "text/x-c"
	case "cpp":
		return "text/x-c++"
	case "java":
		return "text/x-java"
	case "rb":
		return "text/x-ruby"
	case "php":
		return "text/x-php"
	case "swift":
		return "text/x-swift"
	case "kt":
		return "text/x-kotlin"
	default:
		return ""
	}
}

// ClassifyFile categorizes a file by its extension or media type.
func ClassifyFile(name, mimeType string) FileCategory {
	ext := fileExtension(name)
	switch ext {
	case "png", "jpg", "jpeg", "gif", "webp", "svg", "avif", "heic", "bmp", "ico":
		return CategoryImage
	case "mov", "mp4", "webm", "m4v", "avi", "mkv":
		return CategoryVideo
	case "zip", "gz", "tgz", "tar", "rar", "7z":
		return CategoryArchive
	case "pdf", "md", "markdown", "txt", "doc", "docx", "rtf", "csv", "json":
		return CategoryDocument
	case "go", "ts", "tsx", "js", "jsx", "py", "rs", "yaml", "yml", "toml", "sh", "sql", "diff", "patch", "c", "h", "cpp", "java", "rb", "php", "swift", "kt":
		return CategoryCode
	}
	mimeLower := strings.ToLower(strings.TrimSpace(mimeType))
	if semi := strings.IndexByte(mimeLower, ';'); semi >= 0 {
		mimeLower = strings.TrimSpace(mimeLower[:semi])
	}
	switch {
	case strings.HasPrefix(mimeLower, "image/"):
		return CategoryImage
	case strings.HasPrefix(mimeLower, "video/"):
		return CategoryVideo
	case mimeLower == "text/javascript",
		mimeLower == "application/javascript",
		mimeLower == "text/typescript",
		mimeLower == "application/typescript",
		mimeLower == "text/yaml",
		mimeLower == "application/yaml",
		mimeLower == "application/x-yaml",
		mimeLower == "text/x-toml",
		mimeLower == "application/toml",
		mimeLower == "application/x-sh",
		mimeLower == "application/sql",
		strings.HasPrefix(mimeLower, "text/x-"):
		return CategoryCode
	case strings.HasPrefix(mimeLower, "text/"), mimeLower == "application/pdf":
		return CategoryDocument
	default:
		return CategoryGeneric
	}
}

// DecodableBitmapExtension reports whether name or mimeType denotes a raster
// image format supported for bounded thumbnail decoding.
func DecodableBitmapExtension(name, mimeType string) bool {
	switch fileExtension(name) {
	case "png", "jpg", "jpeg", "gif", "webp", "bmp":
		return true
	}
	switch strings.ToLower(strings.TrimSpace(mimeType)) {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp":
		return true
	default:
		return false
	}
}

func fileExtension(name string) string {
	return strings.ToLower(strings.TrimPrefix(filepath.Ext(strings.TrimSpace(name)), "."))
}
