package sidebarcore

import (
	"encoding/binary"
	"encoding/hex"
	"hash/fnv"
	"strconv"
	"strings"
)

// SessionTone identifies the primary observation reported by a workspace session.
type SessionTone string

// Canonical session tone identifiers matching the public status vocabulary.
const (
	ToneIdle         SessionTone = "idle"
	ToneRunning      SessionTone = "running"
	ToneWaiting      SessionTone = "waiting"
	ToneInterrupting SessionTone = "interrupting"
	ToneAgents       SessionTone = "agents"
	ToneUnread       SessionTone = "unread"
	ToneHibernated   SessionTone = "hibernated"
	ToneOffline      SessionTone = "offline"
	ToneUnknown      SessionTone = "unknown"
	ToneError        SessionTone = "error"
)

// HasUnread reports unread content from either the independent unread flag or
// the legacy unread tone.
func (t SessionTone) HasUnread(unread bool) bool {
	return unread || t == ToneUnread
}

// NeedsAttention reports whether a non-exiting session currently needs user
// review (error, waiting/interrupting approval, or unread completion).
func (t SessionTone) NeedsAttention(exiting, unread bool) bool {
	if exiting {
		return false
	}
	switch t {
	case ToneError, ToneWaiting, ToneInterrupting:
		return true
	}
	return t.HasUnread(unread)
}

// Rank returns the sort priority of a session tone (lower values sort earlier).
func (t SessionTone) Rank(unread bool) int {
	switch t {
	case ToneError:
		return 0
	case ToneWaiting, ToneInterrupting:
		return 1
	case ToneRunning:
		return 2
	case ToneAgents:
		return 3
	case ToneUnread:
		return 4
	case ToneIdle:
		if unread {
			return 4
		}
		return 5
	case ToneHibernated:
		return 6
	default:
		return 7
	}
}

// SessionRuntime identifies the execution environment of a workspace session.
type SessionRuntime string

// Canonical session runtime identifiers.
const (
	RuntimeKindAgent SessionRuntime = "agent"
	RuntimeKindCLI   SessionRuntime = "cli"
	RuntimeKindExec  SessionRuntime = "exec"
	RuntimeKindShell SessionRuntime = "shell"
)

// ProjectMeta is a lightweight, UI-free projection of a workspace project.
type ProjectMeta struct {
	ID            string
	Label         string
	Open          bool
	Disabled      bool
	WorktreeCount int
	SessionCount  int
}

// WorktreeMeta is a lightweight, UI-free projection of a workspace worktree.
type WorktreeMeta struct {
	ID           string
	Branch       string
	Node         string
	Open         bool
	Disabled     bool
	SessionCount int
}

// SessionMeta is a lightweight, UI-free projection of a workspace session.
type SessionMeta struct {
	ID            string
	Title         string
	Tone          SessionTone
	Runtime       SessionRuntime
	Unread        bool
	ActiveWorkers int
	Disabled      bool
	Exiting       bool
}

// Interactive reports whether a session accepts pointer and keyboard input when
// its parent container is enabled.
func (s SessionMeta) Interactive(parentDisabled bool) bool {
	return !parentDisabled && !s.Disabled && !s.Exiting
}

// Tree provides zero-copy, index-based read access to a three-level workspace
// hierarchy (Project -> optional Worktree -> Session). For SessionCount and
// SessionMeta, wi < 0 addresses direct project sessions and wi >= 0 addresses
// worktree wi's sessions.
type Tree interface {
	ProjectCount() int
	ProjectMeta(pi int) ProjectMeta
	WorktreeCount(pi int) int
	WorktreeMeta(pi, wi int) WorktreeMeta
	SessionCount(pi, wi int) int
	SessionMeta(pi, wi, si int) SessionMeta
}

// MutableTree extends Tree with disclosure writes for reveal and keyboard
// expand/collapse operations.
type MutableTree interface {
	Tree
	SetProjectOpen(pi int, open bool)
	SetWorktreeOpen(pi, wi int, open bool)
}

// NodeKind classifies a project, worktree, or session node in focus tracking,
// virtual row projection, and drag-to-reorder scopes.
type NodeKind uint8

// NodeKind values.
const (
	NodeNone NodeKind = iota
	NodeProject
	NodeWorktree
	NodeSession
)

// NodeID identifies a project, worktree, or session row by its full container
// path so duplicate item IDs across different worktrees or projects never
// collide, and an empty worktree ID never aliases a direct project session.
type NodeID struct {
	Kind        NodeKind
	ProjectID   string
	WorktreeID  string
	HasWorktree bool
	ItemID      string
}

// Valid reports whether id identifies a concrete workspace row.
func (id NodeID) Valid() bool {
	return id.Kind != NodeNone
}

// ProjectNodeID constructs a NodeID for a top-level project row.
func ProjectNodeID(projectID string) NodeID {
	return NodeID{
		Kind:      NodeProject,
		ProjectID: projectID,
		ItemID:    projectID,
	}
}

// WorktreeNodeID constructs a NodeID for a Git worktree row under projectID.
func WorktreeNodeID(projectID, worktreeID string) NodeID {
	return NodeID{
		Kind:        NodeWorktree,
		ProjectID:   projectID,
		WorktreeID:  worktreeID,
		HasWorktree: true,
		ItemID:      worktreeID,
	}
}

// SessionNodeID constructs a NodeID for a session row under a worktree (when
// hasWorktree is true) or directly under a project (when hasWorktree is false).
func SessionNodeID(projectID, worktreeID string, hasWorktree bool, sessionID string) NodeID {
	return NodeID{
		Kind:        NodeSession,
		ProjectID:   projectID,
		WorktreeID:  worktreeID,
		HasWorktree: hasWorktree,
		ItemID:      sessionID,
	}
}

// RowKey returns the deterministic, collision-safe element key for id.
func (id NodeID) RowKey() string {
	switch id.Kind {
	case NodeProject:
		return ProjectRowKey(id.ProjectID)
	case NodeWorktree:
		return WorktreeRowKey(id.ProjectID, id.WorktreeID)
	case NodeSession:
		return SessionRowKey(id.ProjectID, id.WorktreeID, id.HasWorktree, id.ItemID)
	default:
		return ""
	}
}

// CleanKeyPart reports whether raw can be safely inlined in a composite key
// without hashing (at most 48 bytes and free of NUL, CR, LF, braces, ASCII
// control characters, and DEL).
func CleanKeyPart(raw string) bool {
	if len(raw) > 48 || strings.ContainsAny(raw, "\x00\r\n{}") {
		return false
	}
	for i := range len(raw) {
		if raw[i] < 0x20 || raw[i] == 0x7f {
			return false
		}
	}
	return true
}

// HashKeyParts computes a length-framed FNV-128a hex key with prefix so
// distinct part sequences never share concatenated input.
func HashKeyParts(prefix string, parts ...string) string {
	h := fnv.New128a()
	var lenBuf [8]byte
	for _, part := range parts {
		binary.LittleEndian.PutUint64(lenBuf[:], uint64(len(part)))
		_, _ = h.Write(lenBuf[:])
		_, _ = h.Write([]byte(part))
	}
	var sum [16]byte
	return prefix + hex.EncodeToString(h.Sum(sum[:0]))
}

// SafeKey inlines a nonempty clean raw key of at most 48 bytes or falls back
// to an FNV-64a lowercase hex digest.
func SafeKey(prefix, raw string) string {
	if len(raw) > 0 && CleanKeyPart(raw) {
		return prefix + "k-" + raw
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(raw))
	var sum [8]byte
	return prefix + "h-" + hex.EncodeToString(h.Sum(sum[:0]))
}

// ProjectRowKey returns the deterministic row key for a project ID.
func ProjectRowKey(id string) string {
	return SafeKey("p:", id)
}

// WorktreeRowKey returns the deterministic row key for a (projectID, worktreeID)
// pair, using length-prefixed framing for clean keys and FNV-128a otherwise.
func WorktreeRowKey(projectID, worktreeID string) string {
	if CleanKeyPart(projectID) && CleanKeyPart(worktreeID) {
		return "w:k-" + strconv.Itoa(len(projectID)) + ":" + projectID + "/" + worktreeID
	}
	return HashKeyParts("w:h-", projectID, worktreeID)
}

// SessionRowKey returns the deterministic row key for a session in its exact
// parent container.
func SessionRowKey(projectID, worktreeID string, hasWorktree bool, sessionID string) string {
	if !hasWorktree {
		if CleanKeyPart(projectID) && CleanKeyPart(sessionID) {
			return "s:d-" + strconv.Itoa(len(projectID)) + ":" + projectID + "/" + sessionID
		}
		return HashKeyParts("s:dh-", projectID, sessionID)
	}
	if CleanKeyPart(projectID) && CleanKeyPart(worktreeID) && CleanKeyPart(sessionID) {
		return "s:w-" + strconv.Itoa(len(projectID)) + ":" + projectID + "/" + strconv.Itoa(len(worktreeID)) + ":" + worktreeID + "/" + sessionID
	}
	return HashKeyParts("s:wh-", projectID, worktreeID, sessionID)
}

// LayoutMetrics carries the numeric row dimensions and spacing used by
// analytical slot geometry and virtual viewport math.
type LayoutMetrics struct {
	RowGap          float32
	ProjectTopGap   float32
	WorktreeTopGap  float32
	ProjectHeight   float32
	WorktreeHeight  float32
	SessionHeight   float32
	SessionIndent   float32
	FlatIndent      float32
	VirtualOverscan int
}

// SessionPitch returns the vertical stride between consecutive session rows.
func (m LayoutMetrics) SessionPitch() float32 {
	return m.SessionHeight + m.RowGap
}

// SlotGap returns the inter-sibling gap for drag-to-reorder displacement math.
func (m LayoutMetrics) SlotGap(kind NodeKind) float32 {
	switch kind {
	case NodeProject:
		return m.RowGap + m.ProjectTopGap
	case NodeWorktree:
		return m.RowGap + m.WorktreeTopGap
	default:
		return m.RowGap
	}
}
