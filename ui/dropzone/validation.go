package dropzone

import "github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"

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

// FormatFileSize formats a byte count as B, KB, or MB.
// Negative values clamp to "0 B". Values below 10 MB include one decimal place
// when non-zero; values at or above 10 MB round to whole megabytes.
func FormatFileSize(bytes int64) string {
	return dropzonecore.FormatFileSize(bytes)
}

// ParseAccept parses a comma-separated accept rule such as ".pdf,image/*,video/mp4"
// into normalized extensions and MIME patterns for native dialogs.
// Unrecognized tokens are omitted. Use MatchesAccept on the original rule
// for admission, since an empty dialog filter alone does not grant access.
func ParseAccept(accept string) FilterSpec {
	spec := dropzonecore.ParseAccept(accept)
	return FilterSpec{
		Extensions: spec.Extensions,
		MIMETypes:  spec.MIMETypes,
	}
}

// MatchesAccept reports whether a file with name and mimeType satisfies accept.
// An empty accept string (or wildcard "*/*") permits all files.
func MatchesAccept(accept, name, mimeType string) bool {
	return dropzonecore.MatchesAccept(accept, name, mimeType)
}

// InferMIMEType returns a standard lowercase media type inferred from name's extension,
// or an empty string when the extension is unknown.
func InferMIMEType(name string) string {
	return dropzonecore.InferMIMEType(name)
}

// ClassifyFile categorizes a file by its extension or media type.
func ClassifyFile(name, mimeType string) FileCategory {
	return FileCategory(dropzonecore.ClassifyFile(name, mimeType))
}

func decodableBitmapExtension(name, mimeType string) bool {
	return dropzonecore.DecodableBitmapExtension(name, mimeType)
}
