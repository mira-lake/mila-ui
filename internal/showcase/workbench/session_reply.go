package workbench

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/working"
)

// Only the current response changes during delivery. Earlier replies and
// outline entries never subscribe to text fragments.
type sessionReply struct {
	source             *ui.Signal[string]
	streaming, stopped *ui.Signal[bool]
	layout             markdown.FlowLayout
}

// A script is local to the showcase. Its immutable source and byte offsets
// make replay independent of the display frame rate and safe for UTF-8.
type replyScript struct {
	reply      *sessionReply
	submission int
	text       string
	ends       []int
	delivered  int
}

const replyInterval = theme.DurationFast / 2

func newSessionReply(source string, state working.ExecutionState) *sessionReply {
	return &sessionReply{
		source:    ui.NewSignal(source),
		streaming: ui.NewSignal(state == working.ExecutionWorking),
		stopped:   ui.NewSignal(state == working.ExecutionStopped),
	}
}

func sampleReplyText(locale string, m sessionExtraMessage, round int) string {
	text := strings.ToLower(m.text)
	var body string
	switch {
	case len(m.attachments) > 0 || strings.Contains(text, "file") || strings.Contains(text, "文件"):
		body = wbText(locale,
			"我会先看 **文件的入口和调用方**，再检查边界条件。这里用一个读取配置的例子说明。\n\n如果文件为空，先返回明确的错误，避免把问题留到下一步。\n\n```go\nif len(data) == 0 {\n    return errors.New(\"empty config\")\n}\n```\n\n还要覆盖两种输入：只有空白的文件，以及语法正确但缺少必填字段的文件。\n\n这段示例没有读取或修改你的文件。",
			"I’d start with **the file entry point and its callers**. Here’s an example using a configuration reader.\n\nReject an empty file before passing it to the parser.\n\n```go\nif len(data) == 0 {\n    return errors.New(\"empty config\")\n}\n```\n\nTwo more cases are worth testing: a whitespace-only file and a valid file missing required fields.\n\nThis example did not read or change your files.")
	case strings.Contains(text, "测试") || strings.Contains(text, "test") || round%3 == 2:
		body = wbText(locale,
			"可以用 **两段输入** 验证停止是否生效。\n\n1. 先发出第一段，在它显示后按停止。\n2. 延迟送达第二段，确认它不会继续写入。\n3. 再发一条消息，检查新回复有没有混入上一轮的内容。\n\n| 操作 | 预期结果 |\n| --- | --- |\n| 停止 | 保留已收到的文字 |\n| 切换会话 | 保留草稿和阅读位置 |\n| 恢复队列 | 依次发送待发消息 |\n\n最后，把停止和最后一段安排在同一时刻，检查下一条消息只发送一次。",
			"Use **two fragments** to check that stopping a reply works.\n\n1. Stop after the first fragment appears.\n2. Deliver the second fragment late and check that the reply stays unchanged.\n3. Send a new message and check for text from the previous reply.\n\n| Action | Expected result |\n| --- | --- |\n| Stop | Keep the visible text |\n| Switch sessions | Keep draft and reading position |\n| Resume queue | Send in order |\n\nFinally, stop as the last fragment arrives. The next message should be sent only once.")
	case round%3 == 0:
		body = wbText(locale,
			"这轮我们看 **阅读位置**。回复增长时，只要你还在底部，新内容就会跟着出现。\n\n向上滚动后，你可以停在任意一段。即使下一段带有代码块，阅读位置也应保持稳定。\n\n```go\nif atEnd {\n    followLatest()\n}\n```\n\n试着回到最下面，再继续输入。接下来的消息会留在同一条对话里。",
			"Let’s look at **reading position**. At the bottom of the conversation the view follows the growing reply.\n\nScroll up to read an earlier paragraph. The view should stay put even when the next fragment contains a code block.\n\n```go\nif atEnd {\n    followLatest()\n}\n```\n\nScroll back to the end and continue typing. Your next message will stay in this conversation.")
	default:
		body = wbText(locale,
			"你好！这是一段 **本地模拟回复**。你可以在我输出时继续输入，试试会话里的几个操作。\n\n- 按回车，把下一条消息放进队列。\n- 向上滚动，停在想读的段落。\n- 切到另一个会话，再回来看看进度。\n\n下面的例子把几段文字接成一句话。\n\n```go\nparts := []string{\"Hello\", \", \", \"world!\"}\ntext := strings.Join(parts, \"\")\n```\n\n你也可以发一句「检查文件」或「写个测试」，试试另外两种回复。",
			"Hello! This is a **local simulated reply**. You can keep typing as the response arrives.\n\n- Press Enter to queue another message.\n- Scroll up to read an earlier paragraph.\n- Switch sessions and come back to check progress.\n\nHere’s a small example that joins fragments into one sentence.\n\n```go\nparts := []string{\"Hello\", \", \", \"world!\"}\ntext := strings.Join(parts, \"\")\n```\n\nTry sending “check a file” or “write a test” for different examples.")
	}
	return body
}

func scriptedReply(locale string, m sessionExtraMessage, round int) *replyScript {
	stride := 5
	if !isEnglish(locale) {
		stride = 2
	}
	return streamText(sampleReplyText(locale, m, round), stride)
}

func streamText(text string, stride int) *replyScript {
	r := &replyScript{reply: newSessionReply("", working.ExecutionWorking), text: text}
	n := 0
	for i := range r.text {
		if n > 0 && n%stride == 0 {
			r.ends = append(r.ends, i)
		}
		n++
	}
	r.ends = append(r.ends, len(r.text))
	return r
}

func (r *replyScript) advance(elapsed time.Duration) bool {
	count := min(len(r.ends), int(elapsed/replyInterval))
	r.delivered = count
	if count > 0 {
		r.reply.source.Set(r.text[:r.ends[count-1]])
	}
	return count == len(r.ends)
}
