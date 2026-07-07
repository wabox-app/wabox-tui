// Package wabox is the client layer for the wabox-bot and wabox CLIs.
//
// Contract rule (binding, see SPEC.md): every read and write goes through the
// CLIs' stdout/exit codes. This package must never read $STATE_DIR, the core
// data dir, the sourced-bash config, or any internal on-disk layout. fsnotify
// watching (added later) is allowed only on paths state --json reports.
package wabox

// State is the versioned snapshot from `wabox-bot state --json`.
type State struct {
	Version       int            `json:"version"`
	Daemon        Daemon         `json:"daemon"`
	Conversations []Conversation `json:"conversations"`
}

// Daemon is the top-level service block of a State snapshot.
type Daemon struct {
	Running         bool   `json:"running"`
	PID             int    `json:"pid"`
	WaboxBotVersion string `json:"wabox_bot_version"`
	Backend         string `json:"backend"`
	Inbox           string `json:"inbox"`
	Outbox          string `json:"outbox"`
	StateDir        string `json:"state_dir"`
	LogFile         string `json:"log_file"`
}

// Conversation is one chat's entry in a State snapshot.
type Conversation struct {
	Slug             string             `json:"slug"`
	ConvKey          string             `json:"conv_key"`
	Workdir          string             `json:"workdir"`
	WorkdirIsDefault bool               `json:"workdir_is_default"`
	Locked           bool               `json:"locked"`
	LastMessage      *LastMessage       `json:"last_message"`
	SessionID        string             `json:"session_id"`
	Overrides        Overrides          `json:"overrides"`
	Pending          *PendingPermission `json:"pending_permission"`
}

// LastMessage is the preview shown in the sidebar.
type LastMessage struct {
	At        int64  `json:"at"`
	Direction string `json:"direction"` // "in" | "out"
	Preview   string `json:"text_preview"`
}

// Overrides are the per-conversation agent settings.
type Overrides struct {
	Model  *string `json:"model"`
	Mode   *string `json:"mode"`
	System *string `json:"system"`
}

// PendingPermission is a parked permission request awaiting yes/no.
type PendingPermission struct {
	OriginalPrompt string   `json:"original_prompt"`
	Denials        []Denial `json:"denials"`
	AskedAt        int64    `json:"asked_at"`
}

// Denial is one entry of the raw permission_denials array wabox-bot stores.
// Its shape is backend-defined; we keep the fields we render and tolerate the
// rest.
type Denial struct {
	ToolName string `json:"tool_name"`
}

// Transcript is the versioned output of `wabox-bot transcript <slug>`.
type Transcript struct {
	Version int    `json:"version"`
	Slug    string `json:"slug"`
	ConvKey string `json:"conv_key"`
	Total   int    `json:"total"`
	Count   int    `json:"count"`
	Turns   []Turn `json:"turns"`
}

// Turn is one message in a transcript, oldest first.
type Turn struct {
	At        int64   `json:"at"`
	Direction string  `json:"direction"` // "in" | "out"
	ID        *string `json:"id"`
	Name      *string `json:"name"`
	Text      string  `json:"text"`
	Media     *string `json:"media"`
}

// DisplayName returns the friendliest label available for a conversation.
func (c Conversation) DisplayName() string {
	if c.ConvKey != "" {
		return c.ConvKey
	}
	return c.Slug
}
