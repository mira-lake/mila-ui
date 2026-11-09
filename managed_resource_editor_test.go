package mila

import "testing"

func TestManagedDetachedPayloadAndSecretIntent(t *testing.T) {
	draft := ManagedResourceDraft{Files: []ManagedFile{{Path: "SKILL.md", Body: "original"}}, MCP: ManagedMCPDraft{Arguments: []string{"--a"}, Env: []ManagedEnv{{ID: "secret", Edit: SecretEdit{NewValue: "synthetic-new-only"}}}}}
	sent := draft.Clone()
	draft.Files[0].Body = "new"
	draft.MCP.Arguments[0] = "--b"
	draft.MCP.Env[0].Edit.Clear = true
	if sent.Files[0].Body != "original" || sent.MCP.Arguments[0] != "--a" || sent.MCP.Env[0].Edit.Intent() != ReplaceSecret {
		t.Fatal("mutable sent payload")
	}
	if (SecretEdit{}).Intent() != KeepSecret || draft.MCP.Env[0].Edit.Intent() != RemoveSecret {
		t.Fatal("secret meaning")
	}
}
func TestManagedSecretAcknowledgementKeepsNewerDraft(t *testing.T) {
	s := ManagedResourceEditorState{Operation: ManagedOperation{Ref: ManagedRef{"mcp", "source", "window"}}, Draft: ManagedResourceDraft{MCP: ManagedMCPDraft{Env: []ManagedEnv{{ID: "secret", Edit: SecretEdit{NewValue: "synthetic-one"}}}}}}
	r, _ := s.Operation.Begin("save")
	s.Draft.MCP.Env[0].Edit.NewValue = "synthetic-two"
	s.Operation.Edited()
	if !s.Receive(r, Confirmed, 1, "") || s.Draft.MCP.Env[0].Edit.NewValue != "synthetic-two" {
		t.Fatal("older ack erased newer secret edit")
	}
	r, _ = s.Operation.Begin("save")
	if !s.Receive(r, Confirmed, 2, "") || s.Draft.MCP.Env[0].Edit.Intent() != KeepSecret || s.secretEpoch != 1 {
		t.Fatal("matching secret write did not reset editor")
	}
}
