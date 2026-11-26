# Composer ownership

[Composer](../../ui/composer/composer.go) renders a multiline editor with action and delivery controls. The caller retains [state](../../ui/composer/state.go) per editor and supplies the callbacks that submit text, stop a response or change a preference.

## Editor and actions

The editor, send button and toolbar share the same draft. The host receives submission and chooses when to clear or replace that draft. [Actions](../../ui/composer/actions.go) and [completion](../../ui/composer/completion.go) use caller-provided entries and stable identifiers. The [component guide](../components/composer.md) covers keyboard behavior, slots and usage.

Clearing, replacing, checking out, or switching a draft slot applies its isolated text, references, pasted snippets, and attachments, closes completion, and positions the caret. Switching slots preserves every other slot independently until cleared or replaced. [Draft operations](../../ui/composer/draft.go) · [Multi-slot draft box](../../ui/composer/draftbox.go) · [FileTree drop](../../ui/composer/filedrop.go)

## Attachments and queued drafts

[Attachment handling](../../ui/composer/attachments.go) connects file preparation to the editor. The host decides how prepared files are stored or sent. [Queued drafts](../../ui/composer/queuedraft.go) carry the message and attachment state that travels with each submitted draft. [Execution controls](../../ui/composer/execution.go) report changes to the caller.

## Composition

The [Gallery](../../internal/gallery/composer.go) mounts the component with its own application state. [Public component tests](../../tests/composer) exercise draft editing, submission, completion, attachments and toolbar actions through the consumer API.
