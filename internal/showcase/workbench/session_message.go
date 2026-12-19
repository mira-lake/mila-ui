package workbench

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/x/composer"
)

type sessionExtraAttachment struct {
	name     string
	metadata string
	lines    int
}

type sessionExtraMessage struct {
	id          int
	round       int
	reply       *sessionReply
	text        string
	sentAt      string
	attachments []sessionExtraAttachment
	expanded    *ui.Signal[bool]
}

func (m *sessionExtraMessage) timestamp(locale string) string {
	if m.sentAt != "" {
		return m.sentAt
	}
	return wbText(locale, "刚刚", "Just now")
}

func (m *sessionExtraMessage) anchorID() string {
	return "extra-user-" + strconv.Itoa(m.id)
}

func (a sessionExtraAttachment) detail(locale string) string {
	if a.lines == 0 {
		return a.metadata
	}
	if a.lines == 1 {
		return wbText(locale, "1 行", "1 line")
	}
	return fmt.Sprintf(wbText(locale, "%d 行", "%d lines"), a.lines)
}

// Restore the same groups as a direct submission. Lightweight draft cards
// can also have kind "file" or "paste", so distinguish them by payload.
func messageFromQueue(q composer.QueuedMessage) sessionExtraMessage {
	ev := composer.SubmitEvent{Text: q.Text, References: q.References}
	for _, a := range q.Attachments {
		if file, ok := a.FileSummary(); ok {
			ev.Attachments = append(ev.Attachments, file)
		} else if snippet, ok := a.PastedSnippet(); ok {
			ev.PastedSnippets = append(ev.PastedSnippets, snippet)
		} else {
			ev.DraftAttachments = append(ev.DraftAttachments, a)
		}
	}
	return messageFromSubmission(ev)
}

func messageFromSubmission(ev composer.SubmitEvent) sessionExtraMessage {
	msg := sessionExtraMessage{text: strings.TrimSpace(ev.Text)}
	attached := make(map[string]bool)
	add := func(id string, card sessionExtraAttachment) {
		if len(ev.References) > 0 && id != "" {
			attached[id] = true
		}
		card.name = strings.TrimSpace(card.name)
		if card.name == "" {
			card.name = "attachment"
			if card.lines > 0 {
				card.name = "snippet"
			}
		}
		msg.attachments = append(msg.attachments, card)
	}
	for _, file := range ev.Attachments {
		meta := file.MIMEType
		if file.Size > 0 {
			meta = dropzone.FormatFileSize(file.Size)
		}
		add(file.ID, sessionExtraAttachment{name: file.Name, metadata: meta})
	}
	for _, draft := range ev.DraftAttachments {
		add(draft.ID, sessionExtraAttachment{name: draft.Name, metadata: draft.Subtitle})
	}
	for _, snippet := range ev.PastedSnippets {
		add(snippet.ID, sessionExtraAttachment{name: snippet.Preview, lines: max(1, snippet.LineCount)})
	}
	for _, ref := range ev.References {
		// An inline attachment anchor and its card describe the same item.
		if ref.Trigger == composer.TriggerAttachment && attached[ref.ID] {
			continue
		}
		name := strings.TrimSpace(ref.Label)
		if name == "" {
			name = ref.Token
		}
		if name != "" {
			msg.attachments = append(msg.attachments, sessionExtraAttachment{name: name, metadata: ref.Subtitle})
		}
	}
	return msg
}
