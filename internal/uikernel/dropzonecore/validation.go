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
	// reserved clipboard image source slot.
	_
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
	maxSize           int64
	rules             []string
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
		maxSize:   policy.MaxSize,
		rules:     acceptRules(policy.Accept),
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
	mimeType := normalizeMIME(name, in.MIMEType)
	if !matchesRules(a.rules, name, mimeType) {
		a.rejectedCount++
		if a.rejectedCount == 1 {
			a.firstRejectedName = name
		}
		return AdmittedCandidate{Name: name, MIMEType: mimeType}, AdmitRejectedType
	}
	size := in.Size
	if in.DataLen > 0 {
		if in.Path != "" {
			in.Path = ""
			in.Source = SourceMemory
		}
		size = in.DataLen
	}
	size = max(0, size)
	key := PathIdentity{Path: in.Path, Size: size, ModNano: in.ModNano}
	if _, duplicate := a.diskFiles[key]; duplicate {
		return AdmittedCandidate{Name: name, MIMEType: mimeType, Size: size}, AdmitDuplicate
	}
	// Only admitted paths count as duplicates. Repeated overflow remains overflow.
	if a.admitted == a.room {
		a.overflow = true
		return AdmittedCandidate{Name: name, MIMEType: mimeType, Size: size}, AdmitOverflow
	}
	if in.Path != "" {
		if a.diskFiles == nil {
			a.diskFiles = make(map[PathIdentity]struct{})
		}
		a.diskFiles[key] = struct{}{}
	}
	a.admitted++
	return AdmittedCandidate{
		Name:       name,
		MIMEType:   mimeType,
		Size:       size,
		Source:     resolveSource(in.Source, in.Path),
		Category:   ClassifyFile(name, mimeType),
		TooLarge:   a.maxSize > 0 && size > a.maxSize,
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

// Normalize the media type without changing case-sensitive parameter values.
func normalizeMIME(name, raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return InferMIMEType(name)
	}
	media, params, ok := strings.Cut(value, ";")
	media = strings.ToLower(strings.TrimSpace(media))
	if !ok {
		return media
	}
	return media + ";" + params
}

func acceptRules(accept string) []string {
	var rules []string
	var seen map[string]bool
	for part := range strings.SplitSeq(strings.ToLower(accept), ",") {
		token := strings.TrimSpace(part)
		if token == "*" || token == "*/*" {
			return nil
		}
		if token == "" {
			continue
		}
		if len(rules) == 8 && seen == nil {
			seen = make(map[string]bool)
			for _, rule := range rules {
				seen[rule] = true
			}
		}
		if seen != nil {
			if seen[token] {
				continue
			}
			seen[token] = true
		} else if kernelbase.StringsContains(rules, token) {
			continue
		}
		rules = append(rules, token)
	}
	return rules
}

// ParseAccept parses a comma-separated accept rule for native dialogs.
func ParseAccept(accept string) FilterSpec {
	var spec FilterSpec
	for _, token := range acceptRules(accept) {
		if ext, ok := strings.CutPrefix(token, "."); ok {
			if ext != "" {
				spec.Extensions = append(spec.Extensions, ext)
			}
		} else if strings.Contains(token, "/") {
			spec.MIMETypes = append(spec.MIMETypes, token)
		}
	}
	return spec
}

// MatchesAccept reports whether a file satisfies the accept rule.
func MatchesAccept(accept, name, mimeType string) bool {
	return matchesRules(acceptRules(accept), name, mimeType)
}

func matchesRules(rules []string, name, mimeType string) bool {
	if len(rules) == 0 {
		return true
	}
	lowerName := strings.ToLower(strings.TrimSpace(name))
	media, _, _ := strings.Cut(mimeType, ";")
	resolvedMIME := strings.ToLower(strings.TrimSpace(media))
	if strings.TrimSpace(mimeType) == "" {
		resolvedMIME = InferMIMEType(lowerName)
	}
	for _, rule := range rules {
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
	return false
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
	mime, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(mimeType)), ";")
	switch strings.TrimSpace(mime) {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp":
		return true
	default:
		return false
	}
}

func fileExtension(name string) string {
	return strings.ToLower(strings.TrimPrefix(filepath.Ext(strings.TrimSpace(name)), "."))
}
