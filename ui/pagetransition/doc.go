// Package pagetransition provides direction-aware transitions between
// caller-owned pages inside a bounded region.
//
// A region shows one page at a time. Replacing the page fades it out and in,
// slides it with the direction of navigation, or rises it into place. The
// package owns only the presentation: the current page, its identity, the
// navigation direction, history and page state remain with the host.
//
// Use ui.Router when the host needs a history, retained page state and back
// or forward navigation. A pagetransition region is for panes and sections
// that the host already switches itself.
package pagetransition
