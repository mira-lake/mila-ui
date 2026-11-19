// Package floatingpanel provides anchored, position-aware floating panels and
// lightweight text-editing surfaces for MyGo.
//
// A floating panel sits between in-place text editing and a centered modal
// dialog: it opens smoothly beside its triggering control or list row with an
// optional subtle backdrop blur, modal focus scope, Escape/outside dismissal,
// and focus return to the anchor. Applications retain one State per panel and
// own persistence, validation, and asynchronous helper actions.
package floatingpanel
