package workbench

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type sessionVoice struct {
	phase         recorder.Phase
	slot          int
	checkout      string
	started, done time.Time
	elapsed       time.Duration
}

func (s *sessionViewState) voiceOptions(current func() bool) composer.VoiceOptions {
	return composer.VoiceOptions{
		Enabled: true,
		Phase:   func() recorder.Phase { return s.voice.Get().phase },
		Elapsed: func() time.Duration { return s.voice.Get().elapsed },
		OnStart: func() {
			if current() && s.voice.Peek().phase == recorder.Idle {
				s.voice.Set(&sessionVoice{
					phase:    recorder.Recording,
					started:  ui.Current().Now(),
					slot:     s.composer.DraftSlotIndex(),
					checkout: s.composer.CheckedOutBlockID(),
				})
			}
		},
		OnConfirm: func() {
			v := *s.voice.Peek()
			if !current() || v.phase != recorder.Recording {
				return
			}
			now := ui.Current().Now()
			next := v
			next.phase = recorder.Processing
			next.elapsed = max(0, now.Sub(v.started))
			next.done = now.Add(2 * theme.DurationSlow)
			s.voice.Set(new(next))
		},
		OnCancel: func() {
			if current() && s.voice.Peek().phase != recorder.Idle {
				s.voice.Set(&sessionVoice{})
			}
		},
	}
}

// Dictation belongs to one draft. Suspend delivery during preedit and
// discard pending results if the editor switches slots or checks out a block.
func (s *sessionViewState) bindDictation(editor *ui.TextAreaElement, locale string) {
	m := s.mounted
	c := ui.Current()
	hidden := c.WindowHidden()
	watchSessionTime(func() time.Time {
		v := *s.voice.Get()
		if hidden.Get() {
			return time.Time{}
		}
		switch v.phase {
		case recorder.Recording:
			return v.started.Add(v.elapsed + time.Second)
		case recorder.Processing:
			if !editor.Composing() {
				return v.done
			}
		}
		return time.Time{}
	}, func(at time.Time) {
		if at.IsZero() || s.mounted != m {
			return
		}
		v := *s.voice.Peek()
		if !s.ownsVoice(v) {
			c.Post(func() {
				if s.mounted == m && *s.voice.Peek() == v && !s.ownsVoice(v) {
					s.voice.Set(&sessionVoice{})
				}
			})
			return
		}
		cancel := c.After(max(0, at.Sub(c.Now())), func() {
			if s.mounted != m || !editor.Valid() || hidden.Peek() || *s.voice.Peek() != v {
				return
			}
			if !s.ownsVoice(v) {
				s.voice.Set(&sessionVoice{})
				return
			}
			if v.phase == recorder.Recording {
				v.elapsed = max(0, c.Now().Sub(v.started)).Truncate(time.Second)
				s.voice.Set(new(v))
			} else if !editor.Composing() {
				s.voice.Set(&sessionVoice{})
				s.insertTranscript(locale)
			}
		})
		m.cancelVoice = cancel
		ui.OnCleanup(func() {
			cancel()
			m.cancelVoice = nil
		})
	})
}

func (s *sessionViewState) ownsVoice(v sessionVoice) bool {
	return v.slot == s.composer.DraftSlotIndex() && v.checkout == s.composer.CheckedOutBlockID()
}

func (s *sessionViewState) insertTranscript(locale string) {
	text := wbText(locale, "请检查侧边栏和右侧面板的对齐细节。", "Check alignment across the sidebar and inspector panels.")
	if strings.TrimSpace(s.composer.Text) == "" {
		s.composer.ReplaceDraft(text)
	} else {
		s.composer.ReplaceDraftWithReferences(s.composer.Text+" "+text, s.composer.References())
	}
}
