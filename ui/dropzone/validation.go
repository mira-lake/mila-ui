package dropzone

import (
	"fmt"
	"path/filepath"
	"strings"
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

// FilterSpec holds normalized file extensions and media type patterns parsed from an Accept rule.
type FilterSpec struct {
	// Extensions lists lowercase extensions without leading dots (for example, "pdf", "png").
	Extensions []string
	// MIMETypes lists lowercase media types or wildcard patterns (for example, "image/*", "application/pdf").
	MIMETypes []string
}

// FormatFileSize formats a byte count into a human-readable B, KB, or MB string.
func FormatFileSize(bytes int64) string {
	const kib, mib = 1 << 10, 1 << 20
	switch {
	case bytes < kib:
		return fmt.Sprintf("%d B", max(bytes, 0))
	case bytes < mib:
		return fmt.Sprintf("%d KB", (bytes+kib/2)/kib)
	case bytes < 10*mib:
		tenths := (bytes*10 + mib/2) / mib
		if fraction := tenths % 10; fraction != 0 {
			return fmt.Sprintf("%d.%d MB", tenths/10, fraction)
		}
		return fmt.Sprintf("%d MB", tenths/10)
	default:
		// Round the remainder so even the largest int64 file size stays exact.
		whole, remainder := bytes/mib, bytes%mib
		return fmt.Sprintf("%d MB", whole+(remainder+mib/2)/mib)
	}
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
			if ext != "" && !containsString(spec.Extensions, ext) {
				spec.Extensions = append(spec.Extensions, ext)
			}
			continue
		}
		if strings.Contains(token, "/") {
			if !containsString(spec.MIMETypes, token) {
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

func decodableBitmapExtension(name, mimeType string) bool {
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
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(strings.TrimSpace(name)), "."))
	return ext
}

func containsString(list []string, target string) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}
