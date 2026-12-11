// Package markdown provides streaming and static Markdown readers, literal
// visible-text find, heading outline tracking, focus-rail reading indicators,
// media cards and image preview surfaces, and verbatim raw source blocks.
//
// MarkdownReader bounds inline delimiter nesting at 64 concurrent active levels
// before handing display text to the native Markdown parser so pathological
// inputs cannot overflow the inline parser or span renderer stack, while
// retaining the exact caller source for CopySource and raw inspection.
package markdown
