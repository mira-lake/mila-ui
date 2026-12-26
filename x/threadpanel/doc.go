// Package threadpanel provides experimental reusable desktop session inspector
// panels composed from Mila UI controls: session Overview, Git status and
// commit history (GitPanel), multi-version deliverable browser
// (ArtifactsPanel and standalone ArtifactView), three-layer session lineage
// and subscription trees (CollaborationPanel), and shared inspector panel
// chrome (PanelHeader and PanelFeedbackBar).
//
// Experimental: packages under x/ are not covered by the stable ui/* v1
// compatibility commitment and may change as domain patterns evolve.
//
// Every panel is caller-owned and performs no Git, filesystem, or network I/O;
// hosts supply snapshots and handle all intents via explicit callbacks.
package threadpanel
