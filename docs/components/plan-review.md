# Plan review (`x/planreview`)

Use `planreview.Card` in a conversation and `planreview.Panel` in a bounded reading pane. Share a retained `planreview.State` for one immutable plan version. Select text to comment or edit the enclosing Markdown block. Tab to a block and use Enter to edit or Ctrl+K to comment. Escape cancels a draft.

Publish a new plan pointer with `planreview.Submitting` synchronously from OnDecide. The detached decision carries the full edited Markdown, replacements, quoted feedback and overall message. The host performs the chosen action and publishes a result or returns to Ready with an error.
