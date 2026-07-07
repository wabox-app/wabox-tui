package wabox

import (
	"encoding/json"
	"os"
	"testing"
)

// Fixtures mirror the wabox-bot 0.6.0 JSON contract with anonymized data (see
// testdata/). These tests fail loudly if the CLI's JSON shape drifts from our
// structs.

func TestDecodeStateFixture(t *testing.T) {
	raw, err := os.ReadFile("testdata/state.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var s State
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatalf("decode state: %v", err)
	}
	if s.Version == 0 {
		t.Error("state version not decoded")
	}
	if s.Daemon.WaboxBotVersion == "" {
		t.Error("daemon.wabox_bot_version empty")
	}
	if len(s.Conversations) == 0 {
		t.Fatal("no conversations decoded")
	}
	c := s.Conversations[0]
	if c.Slug == "" || c.ConvKey == "" {
		t.Errorf("conversation missing slug/conv_key: %+v", c)
	}
	if c.DisplayName() == "" {
		t.Error("DisplayName should never be empty")
	}
	if c.Pending == nil {
		t.Fatal("fixture's first conversation should carry a pending_permission")
	}
	if len(c.Pending.Denials) == 0 || c.Pending.Denials[0].ToolName == "" {
		t.Errorf("pending_permission denials not decoded: %+v", c.Pending)
	}
}

func TestDecodeTranscriptFixture(t *testing.T) {
	raw, err := os.ReadFile("testdata/transcript.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var tr Transcript
	if err := json.Unmarshal(raw, &tr); err != nil {
		t.Fatalf("decode transcript: %v", err)
	}
	if tr.Slug == "" {
		t.Error("transcript slug empty")
	}
	if len(tr.Turns) == 0 {
		t.Fatal("no turns decoded")
	}
	for i, turn := range tr.Turns {
		if turn.Direction != "in" && turn.Direction != "out" {
			t.Errorf("turn %d: unexpected direction %q", i, turn.Direction)
		}
	}
}
