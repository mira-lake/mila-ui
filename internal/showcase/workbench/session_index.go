package workbench

import (
	"bytes"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/mira-lake/mila-ui/ui/messagenav"
)

// The transcript and the directory need a list of positions, not a copy
// of every message. Both are append-only, with different sample prefixes.
func (t *sessionTranscriptState) ordinals(n int) []uint64 {
	if n > len(t.keys) {
		t.keys = slices.Grow(t.keys, n-len(t.keys)+sessionPageSize)
		for len(t.keys) < n {
			t.keys = append(t.keys, uint64(len(t.keys)+1))
		}
	}
	return t.keys[:n:n]
}

// A published index keeps the same prefix when another prompt arrives.
// Submissions only change their reply, which isn't part of the directory.
type sessionOutline struct {
	locale  string
	samples []messagenav.Entry
	saved   savedHistory
	posted  []sessionSubmission
	keys    []uint64
}

func (t *sessionTranscriptState) outlineIndex(locale string) *sessionOutline {
	if t.retired {
		return &sessionOutline{}
	}
	o := &sessionOutline{locale: locale, saved: t.saved, posted: t.extraMsgs}
	if !t.fresh {
		o.samples = sampleEntries(locale)
	}
	o.keys = t.ordinals(len(o.samples) + t.count())
	return o
}

func (o *sessionOutline) lastID() string {
	if n := len(o.keys) - len(o.samples); n > 0 {
		return messageAnchor(n)
	}
	if len(o.keys) == 0 {
		return ""
	}
	return o.samples[len(o.samples)-1].ID
}

// Key resolves a message or chapter ID in this outline.
func (o *sessionOutline) Key(id string) uint64 {
	if suffix, ok := strings.CutPrefix(id, "extra-user-"); ok {
		i, err := strconv.Atoi(suffix)
		if err == nil && i > 0 && i <= len(o.keys)-len(o.samples) {
			return uint64(len(o.samples) + i)
		}
		return 0
	}
	for i, e := range o.samples {
		if e.ID == id {
			return uint64(i + 1)
		}
	}
	return 0
}

// Entry builds one directory label without opening the transcript page.
func (o *sessionOutline) Entry(key uint64) messagenav.Entry {
	i := int(key) - 1
	if i < len(o.samples) {
		return o.samples[i]
	}
	i -= len(o.samples)
	var m sessionExtraMessage
	if i < o.saved.count {
		m = o.saved.header(i)
	} else {
		m = o.posted[i-o.saved.count].sessionExtraMessage
	}
	label := m.text
	if label == "" && len(m.attachments) > 0 {
		label = m.attachments[0].name
	}
	return messagenav.Entry{
		ID: m.anchorID(), Round: m.round, Kind: messagenav.Turn,
		Label: label, Detail: m.text, Meta: m.timestamp(o.locale),
	}
}

func (o *sessionOutline) round(i int) int {
	if i < len(o.samples) {
		return o.samples[i].Round
	}
	i -= len(o.samples)
	if i < o.saved.count {
		return i + 3
	}
	return o.posted[i-o.saved.count].round
}

func (o *sessionOutline) project(q messagenav.IndexQuery) messagenav.EntryIndex {
	n := len(o.keys)
	if n == 0 {
		return messagenav.EntryIndex{}
	}
	// Rounds are consecutive from one. Merged or immediate follow-ups
	// add anchors without starting another turn.
	rounds := o.round(n - 1)
	index := messagenav.EntryIndex{Keys: o.keys, Lookup: o, IndexedTurns: rounds, MaxRound: rounds}
	switch {
	case q.Round > 0:
		// A turn can include several prompts and chapter anchors.
		first := sort.Search(n, func(i int) bool { return o.round(i) >= q.Round })
		end := sort.Search(n, func(i int) bool { return o.round(i) > q.Round })
		index.Keys = o.keys[first:end:end]
	case q.Text != "":
		index.Keys = nil
		for i, entry := range o.samples {
			if q.Matches(entry) {
				index.Keys = append(index.Keys, o.keys[i])
			}
		}
		base := len(o.samples)
		end := base + o.saved.count
		index.Keys = o.saved.matchKeys(index.Keys, o.keys[base:end:end], q)
		for _, key := range o.keys[end:] {
			if q.Matches(o.Entry(key)) {
				index.Keys = append(index.Keys, key)
			}
		}
	}
	return index
}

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
	if number, _, ok := strings.Cut(q.Text, " ·"); ok && strings.HasPrefix(number, "#") {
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
	var prompts [savedPromptCount]bool
	common := 0
	for kind := range prompts {
		prompt := savedPrompt(kind)
		if prompt == reportPrompt && h.report == "" {
			continue
		}
		labels[kind] = " · " + strings.ToLower(prompt.text(h.locale))
		prompts[kind] = strings.Contains(labels[kind], q.Text)
		if prompts[kind] && prompt != detailedPrompt && prompt != reportPrompt {
			common++
		}
	}
	multiline := strings.Contains(q.Text, "\n")
	var clocks [24 * 60]string
	var times [24 * 60]bool
	if multiline || (len(q.Text) <= len("00:00") && strings.Trim(q.Text, "0123456789:") == "") {
		for i := range min(len(keys), len(times)) {
			clocks[i] = historyTimestamp(i)
			times[i] = strings.Contains(clocks[i], q.Text)
		}
	}
	// Positive numbers have already taken the exact round path. A literal
	// zero can occur in a prefix. Reuse a single buffer for searches that
	// span the number, prompt or field boundaries.
	zeros := strings.Trim(q.Text, "0") == ""
	joined := multiline || strings.Contains(q.Text, " ·")
	// The four regular prompts occur about once every four turns. Grow
	// sparse results on demand and resolve a lone report by its position.
	if common > 0 {
		dst = slices.Grow(dst, common*(len(keys)/4+1))
	} else if !prompts[detailedPrompt] && !zeros && !joined && !slices.Contains(times[:], true) {
		if prompts[reportPrompt] {
			dst = append(dst, keys[len(keys)-1])
		}
		return dst
	}
	var buf []byte
	for i, key := range keys {
		kind := h.template(i)
		found := prompts[kind] || times[i%len(times)]
		if !found && (zeros || joined) {
			buf = strconv.AppendInt(append(buf[:0], '#'), int64(i+3), 10)
			if joined {
				buf = append(buf, labels[kind]...)
			}
			if multiline {
				n := len(buf)
				buf = append(append(buf, '\n'), buf[:n]...)
				buf = append(append(buf, '\n'), clocks[i%len(times)]...)
			}
			found = bytes.Contains(buf, []byte(q.Text))
		}
		if found {
			dst = append(dst, key)
		}
	}
	return dst
}
