// Package statuscore resolves status observations, save receipts and bar geometry.
package statuscore

import (
	"strconv"
	"strings"
)

// Tone is the primary observation reported by a session.
type Tone string

const (
	Idle         Tone = "idle"
	Running      Tone = "running"
	Waiting      Tone = "waiting"
	Interrupting Tone = "interrupting"
	Agents       Tone = "agents"
	Unread       Tone = "unread"
	Hibernated   Tone = "hibernated"
	Offline      Tone = "offline"
	Unknown      Tone = "unknown"
	Error        Tone = "error"
)

// HasUnread accepts both the independent flag and the legacy unread tone.
func (t Tone) HasUnread(unread bool) bool { return unread || t == Unread }

// Effective resolves unread idle sessions and maps unrecognized observations
// to Unknown. Interrupting remains distinct for accessible labels.
func (t Tone) Effective(unread bool) Tone {
	if t == Idle && unread {
		return Unread
	}
	switch t {
	case Idle, Running, Waiting, Interrupting, Agents, Unread, Hibernated, Offline, Error:
		return t
	default:
		return Unknown
	}
}

// MinimalBlank reports whether minimal mode omits the primary mark.
// A paused queue can still supply its own indicator.
func (t Tone) MinimalBlank() bool {
	return t == Idle || t == Unread || t == Hibernated || t == Offline
}

// Saturation controls the strength of chromatic indicators.
type Saturation uint8

const (
	standard Saturation = iota
	Soft
	Monochrome
)

// Dot describes the mark's visual phase and the fraction of semantic color
// to mix into a neutral mark. The pause mark is independent of the phase.
type Dot struct {
	Tone                  Tone
	Chromatic, Monochrome bool
	MarkMix, PauseMix     float32
}

// Dot folds an effective tone into its visual phase without changing its label.
func (t Tone) Dot(sat Saturation) Dot {
	if t == Interrupting {
		t = Running
	}
	d := Dot{Tone: t, MarkMix: 1, PauseMix: 1, Monochrome: sat == Monochrome}
	switch t {
	case Running, Agents, Unread, Waiting, Error:
		d.Chromatic = true
	}
	if sat == Soft {
		d.PauseMix = .65
		if d.Chromatic {
			d.MarkMix = .50
			if t == Waiting || t == Error {
				d.MarkMix = .72
			}
		}
	}
	return d
}

// RuntimeText returns the short runtime label, using the profile for shells.
func RuntimeText(kind, profile string) string {
	switch kind {
	case "agent":
		return "Agent"
	case "cli":
		return "CLI"
	case "exec":
		return "Exec"
	case "shell":
		if p := strings.TrimSpace(profile); p != "" {
			return p
		}
		return "Shell"
	default:
		return ""
	}
}

// badgeCount formats a count with a positive cap, defaulting to 99.
func badgeCount(count, limit int) string {
	if limit <= 0 {
		limit = 99
	}
	if count > limit {
		return strconv.Itoa(limit) + "+"
	}
	return strconv.Itoa(count)
}
