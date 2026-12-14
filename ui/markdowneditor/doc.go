// Package markdowneditor provides a hybrid rich-text and raw-source Markdown
// editor built over MyGo ui/richtext and Mila ui/codeeditor.
//
// Retain one *State per editor. Supply live text or boolean values through
// prop.Text and prop.Bool fields on Options, disable the editor by chaining
// native Element.Disabled on the returned element or an ancestor, and update
// source-mode syntax styling live through State.SetCodeStyle and
// State.SetColorMode. Reduced motion follows the ambient motion policy.
// Use State.SetMarkdown to load a different document. Before any edit,
// State.Markdown returns the original input bytes verbatim without rewriting
// tables, YAML frontmatter, or fenced code blocks.
// Rich-mode edits preserve leading YAML frontmatter and per-block fenced code
// language info strings. Paragraph IDs are assigned by the document.
// Call State.Close when retiring a host state to dismiss transient toolbar,
// link, and slash-command overlays.
// Unmounting MarkdownEditor also closes open overlays automatically.
package markdowneditor
