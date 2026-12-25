package gallery

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
)

type toolPlanStep struct{ Text, Status string }
type toolPlanSteps []toolPlanStep

func (p toolPlanSteps) completed() int {
	n := 0
	for _, step := range p {
		if step.Status == "completed" {
			n++
		}
	}
	return n
}

// A final snapshot has no completion order. Only an otherwise identical
// preceding list with one outstanding step can tell us which one finished last.
func (p toolPlanSteps) lastFinished(previous toolPlanSteps) string {
	if len(previous) != len(p) {
		return ""
	}
	var last string
	for i, old := range previous {
		if p[i].Text != old.Text {
			return ""
		}
		switch old.Status {
		case "completed":
		case "pending", "in_progress", "inProgress":
			if last != "" || strings.TrimSpace(old.Text) == "" {
				return ""
			}
			last = old.Text
		default:
			return ""
		}
	}
	return last
}

func (p toolPlanSteps) summary(locale string, previous toolPlanSteps) string {
	if len(p) == 0 {
		return galleryText(locale, "callTodoEmpty")
	}
	done := p.completed()
	count := fmt.Sprintf("%d/%d", done, len(p))
	var active, next string
	for _, step := range p {
		title := strings.TrimSpace(step.Text)
		switch step.Status {
		case "in_progress", "inProgress":
			if active == "" {
				active = title
			}
		case "pending":
			if next == "" {
				next = title
			}
		}
	}
	caption, title := "", ""
	switch {
	case active != "":
		caption, title = "callTodoCurrent", active
	case next != "":
		caption, title = "callTodoNext", next
	case done == len(p):
		title = p.lastFinished(previous)
		if title == "" {
			return count + " · " + galleryText(locale, "callTodoAllDone")
		}
		caption = "callTodoLast"
	default:
		return count
	}
	return count + " · " + galleryText(locale, caption) + " · " + title
}

func (p toolPlanSteps) render() {
	c := ui.Current()
	for _, step := range p {
		mark, label := icons.Circle(), "callTaskPending"
		switch step.Status {
		case "in_progress", "inProgress":
			mark, label = icons.CircleDot(), "callTodoCurrent"
		case "completed":
			mark, label = icons.CircleCheck(), "callDone"
		case "pending":
		default:
			mark, label = icons.CircleHelp(), "callStateUnknown"
		}
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6), s.Align(s.Start)).Label(func() string { return step.Text + " · " + galleryText(c.Locale(), label) }).Children(func() {
			ui.Icon(mark).Style(s.Width(13), s.Height(13), s.NoShrink(true), s.TextColor(s.Palette.TextMuted)).Style(s.Margin(2, 0, 0, 0)).AccessHidden(true)
			ui.Text(step.Text).Style(s.FontSize(13), s.MinWidth(0))
		})
	}
}

var exerciseTaskKeys = [...]string{"callTaskLocate", "callTaskOrder", "callTaskRace", "callTaskFuzz", "callTaskVerify"}

func exercisePlan(locale string, done int) toolPlanSteps {
	steps := make(toolPlanSteps, len(exerciseTaskKeys))
	for i, key := range exerciseTaskKeys {
		state := "pending"
		if i < done {
			state = "completed"
		} else if i == done {
			state = "in_progress"
		}
		steps[i] = toolPlanStep{Text: galleryText(locale, key), Status: state}
	}
	return steps
}
