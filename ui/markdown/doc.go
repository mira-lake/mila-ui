// Package markdown provides streaming and static Markdown readers, literal
// visible-text find, heading outline tracking, focus-rail reading indicators,
// and verbatim raw source blocks.
//
// Reader protects the native Markdown parser and span renderer against
// stack-overflowing inline nesting with a linear delimiter ceiling (32768
// occurrences of *, _, ~, and ![, including characters inside inline code
// spans). Documents within that total pass straight through with progressive
// streaming reveal intact; above it, updates appear at once and any
// paragraph, heading, or table cell exceeding the ceiling renders verbatim
// as plain text while retaining the exact caller source for CopySource and
// raw inspection.
package markdown
