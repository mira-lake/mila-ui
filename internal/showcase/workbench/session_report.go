package workbench

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func reportSessionTitle(locale string) string {
	return wbText(locale, "万轮会话 · 配置检查报告", "Configuration report · 10,000 turns")
}

func (t *sessionTranscriptState) seedReport(locale string) {
	t.report = configurationReport(locale)
	last := &t.extraMsgs[len(t.extraMsgs)-1]
	last.text = fmt.Sprintf("#%d · %s", last.round, wbText(locale,
		"汇总各个配置文件的边界检查，列出样例、预期结果和复测方法。",
		"Show the boundary checks for each configuration file, with examples, expected results and steps to reproduce."))
	last.attachments = nil
	last.reply = newSessionReply(t.report, false)
}

// Replaying the saved report uses the same clock, queue and stop action as
// any other reply. Only this example recognizes a request for the report.
func (t *sessionTranscriptState) replyFor(locale string, m sessionExtraMessage, round int) *replyScript {
	if t.report != "" && len(m.attachments) == 0 {
		request := strings.TrimSpace(m.text)
		if request == "报告" || strings.EqualFold(request, "report") {
			const fragments = 120
			return streamText(t.report, (utf8.RuneCountInString(t.report)+fragments-1)/fragments)
		}
	}
	return scriptedReply(locale, m, round)
}

func configurationReport(locale string) string {
	fields := []struct {
		key, name string
		min, max  int
	}{
		{"maxConnections", wbText(locale, "连接池大小", "Connection pool size"), 1, 128},
		{"retries", wbText(locale, "重试次数", "Retry count"), 0, 5},
		{"port", wbText(locale, "监听端口", "Listening port"), 1, 65535},
		{"timeoutMs", wbText(locale, "请求超时", "Request timeout"), 100, 30000},
		{"pageSize", wbText(locale, "每页条数", "Page size"), 1, 200},
	}
	var b strings.Builder
	const size = 128 << 10
	b.Grow(size + 1024)
	b.WriteString(wbText(locale,
		"## 配置边界检查\n\n每份样例只改一个字段，依次测试下限、上限和越界值。所有文件和结果均为模拟数据。\n\n",
		"## Configuration boundaries\n\nEach sample changes one field. Check both limits and the values just outside them. All files and results are simulated.\n\n"))
	count := 0
	for b.Len() < size {
		f := fields[count%len(fields)]
		count++
		fmt.Fprintf(&b, "### %03d · %s\n\n", count, f.name)
		fmt.Fprintf(&b, wbText(locale,
			"- 文件 `profile-%03d.json`\n- `%s` 的有效范围为 %d 到 %d，含两端。\n\n",
			"- File `profile-%03d.json`\n- `%s` accepts values from %d through %d.\n\n"), count, f.key, f.min, f.max)
		if count%3 == 0 {
			fmt.Fprintf(&b, "```go\nif value < %d || value > %d {\n    return fmt.Errorf(\"invalid %s\")\n}\n```\n\n", f.min, f.max, f.key)
		} else {
			fmt.Fprintf(&b, "```json\n{ \"%s\": %d }\n```\n\n", f.key, f.max+1)
		}
		b.WriteString(wbText(locale, "| 输入 | 预期 | 结果 |\n", "| Input | Expected | Result |\n"))
		b.WriteString("| ---: | --- | --- |\n")
		for _, v := range []int{f.min - 1, f.min, f.max, f.max + 1} {
			action := wbText(locale, "接受", "Accept")
			if v < f.min || v > f.max {
				action = wbText(locale, "拒绝", "Reject")
			}
			fmt.Fprintf(&b, "| %d | %s | %s |\n", v, action, wbText(locale, "符合预期", "Pass"))
		}
		b.WriteString("\n")
		if count%5 == 0 {
			b.WriteString(wbText(locale,
				"复测时先恢复默认配置，再逐行替换输入值。遇到越界值时，错误信息应指出对应的字段。\n\n",
				"Restore the defaults before testing each input. For values outside the range, check that the error identifies the field.\n\n"))
		}
	}
	fmt.Fprintf(&b, wbText(locale,
		"## 检查汇总\n\n**%d 份配置，%d 组边界用例**，模拟结果均符合预期。\n\n发送「报告」可再次逐段生成这份报告。",
		"## Report summary\n\n**%d files, %d boundary cases.** All simulated results matched the expected values.\n\nSend “report” to stream this report again."), count, count*4)
	return b.String()
}
