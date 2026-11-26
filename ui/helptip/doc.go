// Package helptip provides compact contextual help bubbles anchored to a subtle
// circular help ("?") or information ("i") trigger button.
//
// A HelpTip renders lightweight inline Markdown (paragraphs, bullet points,
// **strong**, *emphasis*, `inline code`, and horizontal rules), grouped
// keyboard shortcut cheat sheets, custom section slots, and optional footer
// links or actions separated by crisp hairline dividers.
//
// By default HelpTip opens on explicit click via an anchored popover so desktop
// pointer, keyboard, and touch interactions behave consistently without
// accidental hover occlusion. Set Trigger to [TriggerHover] for read-only
// hover-and-focus disclosures (including triggers mounted inside an already
// open popover).
package helptip
