// Package markdowneditor provides a hybrid rich-text and raw-source Markdown
// editor built over MyGo ui/richtext and Mila ui/codeeditor.
//
// Callers retain a *State across frames and pass keyed Options to
// MarkdownEditor. Before any edit, Markdown returns the original input bytes
// verbatim without rewriting tables, YAML frontmatter, or fenced code blocks.
// Rich-mode edits preserve leading YAML frontmatter and per-block fenced code
// language info strings using stable paragraph IDs. Call State.Close when
// retiring a host state to dismiss transient toolbar, link, and slash-command
// overlays; unmounting MarkdownEditor also closes open overlays automatically.
package markdowneditor
