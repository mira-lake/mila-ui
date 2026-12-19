// Package threadpanel provides experimental reusable desktop session inspector
// panels and session canvas chrome composed from Mila UI controls: session
// Overview, Git status and commit history (GitPanel), revision-bound Changes
// review (ChangesPanel), multi-version deliverable browser (ArtifactsPanel),
// responsive workspace file browsing and inline editing (FilesPanel),
// three-layer session lineage and subscription trees (CollaborationPanel),
// mechanism-agnostic primary session layout (SessionCanvas), streaming Markdown replies (SessionReply), launch-to-active
// choreography container (LaunchCanvas), floating dual-mode companion stack
// (CompanionPane), compact session cache policy toggle (CachePolicyControl),
// and lightweight companion cards (EnvironmentCard and CompanionCollabCard).
//
// Experimental: packages under x/ are not covered by the stable ui/* v1
// compatibility commitment and may change as domain patterns evolve.
//
// Every panel is caller-owned and performs no Git, filesystem, or network I/O;
// hosts supply snapshots and handle all intents via explicit callbacks.
package threadpanel
