package workbench

import (
	"bytes"
	"slices"
	"strconv"
	"strings"

	"github.com/mira-lake/mila-ui/ui/messagenav"
)

// The saved source consists of repeated prompts, a numbered prefix and
// a minute clock. Match the distinct values once instead of formatting
// and case-folding the entire directory on each keystroke.
func (h savedHistory) matchKeys(dst, keys []uint64, q messagenav.IndexQuery) []uint64 {
	if len(keys) == 0 {
		return dst
	}
	if q.Text == "#" {
		if len(dst) == 0 {
			return keys
		}
		return append(dst, keys...)
	}
	// A copied title starts with its complete numbered prefix. Verify the
	// remainder against just that turn, including any pasted line breaks.
	number, _, split := strings.Cut(q.Text, " ·")
	if split && strings.HasPrefix(number, "#") {
		round, err := strconv.Atoi(number[1:])
		if err == nil && round >= 3 && round-3 < len(keys) {
			m := h.header(round - 3)
			if q.Matches(messagenav.Entry{Label: m.text, Detail: m.text, Meta: m.sentAt}) {
				dst = append(dst, keys[round-3])
			}
		}
		return dst
	}
	var labels [savedPromptCount]string
	multiline := strings.Contains(q.Text, "\n")
	var prompts, partial [savedPromptCount]bool
	common := 0
	for kind := range prompts {
		prompt := savedPrompt(kind)
		if prompt == reportPrompt && h.report == "" {
			continue
		}
		labels[kind] = " · " + strings.ToLower(prompt.text(h.locale))
		prompts[kind] = strings.Contains(labels[kind], q.Text)
		// For a partial number followed by prompt text, only matching
		// templates need to inspect the final digits of the round.
		partial[kind] = split && !multiline && strings.HasPrefix(labels[kind], q.Text[len(number):])
		if prompts[kind] && prompt != detailedPrompt && prompt != reportPrompt {
			common++
		}
	}
	var clock [24 * 60]historyMinute
	minutes := min(len(keys), len(clock))
	timeHits := matchHistoryMinutes(clock[:minutes], q.Text, multiline)

	// A run of zeros can match the number in a title. Positive integers
	// already took the exact round path.
	zeros := strings.Trim(q.Text, "0") == ""
	checkNumber := zeros || multiline || slices.Contains(partial[:], true)

	// Reserve space for common matches. Each regular prompt occurs about
	// once every four turns. Sparse results grow on demand.
	if timeHits*2 >= minutes {
		dst = slices.Grow(dst, len(keys))
	} else if common > 0 {
		dst = slices.Grow(dst, common*(len(keys)/4+1))
	} else if !prompts[detailedPrompt] && !checkNumber && timeHits == 0 {
		if prompts[reportPrompt] {
			dst = append(dst, keys[len(keys)-1])
		}
		return dst
	}
	// Use a single buffer for matches spanning field boundaries.
	var buf []byte
	for i, key := range keys {
		kind := h.template(i)
		found := prompts[kind] || clock[i%len(clock)].matched
		if !found && (zeros || multiline || partial[kind]) {
			buf = strconv.AppendInt(append(buf[:0], '#'), int64(i+3), 10)
			if multiline {
				buf = append(buf, labels[kind]...)
				n := len(buf)
				buf = append(append(buf, '\n'), buf[:n]...)
				buf = append(append(buf, '\n'), clock[i%len(clock)].text...)
			}
			if partial[kind] {
				found = bytes.HasSuffix(buf, []byte(number))
			} else {
				found = bytes.Contains(buf, []byte(q.Text))
			}
		}
		if found {
			dst = append(dst, key)
		}
	}
	return dst
}

type historyMinute struct {
	text    string
	matched bool
}

// The example clock repeats daily. Only a time fragment or a multiline
// search can match a timestamp.
func matchHistoryMinutes(clock []historyMinute, query string, multiline bool) int {
	if !multiline && (len(query) > len("00:00") || strings.Trim(query, "0123456789:") != "") {
		return 0
	}
	hits := 0
	for i := range clock {
		text := historyTimestamp(i)
		clock[i] = historyMinute{text: text, matched: strings.Contains(text, query)}
		if clock[i].matched {
			hits++
		}
	}
	return hits
}
