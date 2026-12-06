// Package threadpanel provides reusable desktop session inspector panels
// composed from Mila UI controls: session Overview, Git status and commit
// history (GitPanel), revision-bound Changes review (ChangesPanel),
// multi-version deliverable browser (ArtifactsPanel), responsive workspace
// file browsing and inline editing (FilesPanel), and three-layer session
// lineage and subscription trees (CollaborationPanel).
//
// Every panel is caller-owned and performs no Git, filesystem, or network I/O;
// hosts supply snapshots and handle all intents via explicit callbacks.
package threadpanel
