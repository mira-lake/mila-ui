# Composer ownership

[Composer](../../ui/composer/composer.go) renders a multiline editor with action and delivery controls. The caller retains [state](../../ui/composer/state.go) per editor and supplies the callbacks that submit text, stop a response or change a preference.

## Editor and actions

The editor, send button and toolbar share the same draft. The host receives submission and chooses when to clear or replace that draft. [Actions](../../ui/composer/actions.go) and [completion](../../ui/composer/completion.go) use caller-provided entries and stable identifiers. The [component guide](../components/composer.md) covers keyboard behavior, slots and usage.

Clearing, replacing or checking out a draft applies its text and references, closes completion, exits history browsing and positions the caret. Browsing earlier prompts keeps the unfinished draft and its references until the user returns to it or edits a recalled prompt. [Draft operations](../../ui/composer/draft.go) · [Prompt history](../../ui/composer/history.go)

## Attachments and queued drafts

[Attachment handling](../../ui/composer/attachments.go) connects file preparation to the editor. The host decides how prepared files are stored or sent. [Queued drafts](../../ui/composer/queuedraft.go) carry the message and attachment state that travels with each submitted draft. [Execution controls](../../ui/composer/execution.go) report changes to the caller.

## Composition

The [Gallery](../../internal/gallery/composer.go) mounts the component with its own application state. [Public component tests](../../tests/composer) exercise draft editing, submission, completion, attachments and toolbar actions through the consumer API.
