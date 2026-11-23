package ui

// ClipboardProbe counts both text write paths and lets external widget tests
// deliver the headless platform's actual receipts in a chosen order.
type ClipboardProbe struct {
	host
	Writes  int
	Replies []func()
}

// ProbeClipboard wraps the Tester host while keeping its real writes and errors.
func ProbeClipboard(t *Tester) *ClipboardProbe {
	p := &ClipboardProbe{host: t.rt.host}
	t.rt.host = p
	return p
}

func (p *ClipboardProbe) writeClipboard(text string) {
	p.Writes++
	p.host.writeClipboard(text)
}

func (p *ClipboardProbe) writeClipboardThen(text string, done func(error)) {
	p.Writes++
	p.host.writeClipboardThen(text, func(err error) {
		p.Replies = append(p.Replies, func() { done(err) })
	})
}
