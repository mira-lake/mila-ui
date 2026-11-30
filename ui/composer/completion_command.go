package composer

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func normalizeCommandName(s string) string {
	return strings.TrimPrefix(strings.TrimSpace(s), "/")
}

func commandItemName(item *CompletionItem) string {
	if name := normalizeCommandName(item.ShortToken); name != "" {
		return name
	}
	if name := normalizeCommandName(item.Label); name != "" {
		return name
	}
	return normalizeCommandName(item.ID)
}

// matchCommandItem returns the selection or the first matching catalog item.
// A command-scoped query may leave its items' trigger unspecified.
func matchCommandItem(selected *CompletionItem, items []CompletionItem, allowUnscoped bool, matches func(string) bool) *CompletionItem {
	if selected != nil && matches(commandItemName(selected)) {
		return selected
	}
	for i := range items {
		item := &items[i]
		if item.Trigger != TriggerCommand && !(allowUnscoped && item.Trigger == "") {
			continue
		}
		if matches(commandItemName(item)) {
			return item
		}
	}
	return nil
}

func commandHighlightLookup(items []CompletionItem, selected *CompletionItem) func(string) bool {
	if len(items) == 0 && selected == nil {
		return nil
	}
	return func(command string) bool {
		return matchCommandItem(selected, items, false, func(name string) bool {
			// A catalog name can itself be slash-prefixed for highlighting.
			return strings.EqualFold(normalizeCommandName(name), command)
		}) != nil
	}
}

func renderLeadingCommandHint(
	c *ui.Context,
	state *State,
	o Options,
	session completionSession,
	tok theme.Tokens,
	palette composerPalette,
) {
	if session.open || state.Text == "" || !completionConfigured(o.Completion) {
		return
	}
	cmd, ok := composercore.DetectLeadingCommand(state.Text)
	if !ok {
		state.selectedCommand = nil
		return
	}
	if !cmd.HasSpaceAfterCommand {
		return
	}

	matches := func(name string) bool { return strings.EqualFold(name, cmd.Command) }
	matched := matchCommandItem(state.selectedCommand, o.Completion.Items, false, matches)
	if matched == nil && o.Completion.Query != nil {
		items := o.Completion.Query(TriggerCommand, cmd.Command)
		matched = matchCommandItem(nil, items, true, matches)
	}
	if matched == nil || (matched.ArgHint == "" && matched.Description == "") {
		return
	}

	c.Key("command-hint")
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).
		Padding(3, 8).Radius(tok.Radius.Control).Background(neutralFace(tok, tok.Surface.Hover)).
		Children(func() {
			ui.Icon(c, icons.Terminal()).Size(12, 12).TextColor(palette.command.Text).Shrink(0).AccessHidden(true)
			ui.Text(c, cmd.Token).FontSize(tok.Typography.Caption).FontWeight(600).
				TextColor(palette.command.Text).SingleLine().Shrink(0)
			if matched.ArgHint != "" {
				ui.Text(c, matched.ArgHint).FontSize(tok.Typography.Caption).
					TextColor(tok.Text.Primary).SingleLine().Shrink(0)
			}
			if matched.Description != "" {
				ui.Text(c, "· "+matched.Description).FontSize(tok.Typography.Caption).
					TextColor(tok.Text.Muted).SingleLine().Shrink(1)
			}
		})
}
