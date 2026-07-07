package wabox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"time"
)

// DefaultTimeout bounds every CLI call so a hung binary never freezes the UI.
const DefaultTimeout = 10 * time.Second

// Client drives the wabox-bot and wabox CLIs. All access to wabox data goes
// through here; nothing else in the app touches the filesystem for data.
type Client struct {
	BotBin  string        // path or name of the wabox-bot binary
	CoreBin string        // path or name of the wabox binary
	Timeout time.Duration // per-call timeout; DefaultTimeout when zero
}

// NewClient returns a Client resolving wabox-bot / wabox from PATH.
func NewClient() *Client {
	return &Client{BotBin: "wabox-bot", CoreBin: "wabox", Timeout: DefaultTimeout}
}

// CLIError carries a non-zero exit from a CLI call along with its stderr.
type CLIError struct {
	Args     []string
	ExitCode int
	Stderr   string
	Err      error
}

func (e *CLIError) Error() string {
	if e.Stderr != "" {
		return fmt.Sprintf("wabox-bot %v: %s", e.Args, e.Stderr)
	}
	return fmt.Sprintf("wabox-bot %v: %v", e.Args, e.Err)
}

func (e *CLIError) Unwrap() error { return e.Err }

// run executes bin with args under a fresh timeout context and returns stdout.
// wabox-bot writes a leading "[INFO] backend = …" log line to stderr; stdout is
// reserved for the JSON payload, so we parse stdout alone.
func (c *Client) run(ctx context.Context, bin string, args ...string) ([]byte, error) {
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("%s %v: timed out after %s", bin, args, timeout)
		}
		ce := &CLIError{Args: args, Stderr: trimStderr(stderr.String()), Err: err}
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			ce.ExitCode = ee.ExitCode()
		}
		return nil, ce
	}
	return stdout.Bytes(), nil
}

// State returns the current daemon + conversation snapshot.
func (c *Client) State(ctx context.Context) (*State, error) {
	out, err := c.run(ctx, c.BotBin, "state", "--json")
	if err != nil {
		return nil, err
	}
	var s State
	if err := json.Unmarshal(out, &s); err != nil {
		return nil, fmt.Errorf("decode state: %w", err)
	}
	return &s, nil
}

// Transcript returns up to limit turns (0 = server default) for one slug.
func (c *Client) Transcript(ctx context.Context, slug string, limit int) (*Transcript, error) {
	args := []string{"transcript", slug}
	if limit > 0 {
		args = append(args, "--limit", strconv.Itoa(limit))
	}
	out, err := c.run(ctx, c.BotBin, args...)
	if err != nil {
		return nil, err
	}
	var t Transcript
	if err := json.Unmarshal(out, &t); err != nil {
		return nil, fmt.Errorf("decode transcript: %w", err)
	}
	return &t, nil
}

// Answer resolves a parked permission request. approve maps to yes/no.
func (c *Client) Answer(ctx context.Context, slug string, approve bool) error {
	ans := "no"
	if approve {
		ans = "yes"
	}
	_, err := c.run(ctx, c.BotBin, "answer", slug, ans)
	return err
}

// Cmd runs a conversation slash command (e.g. "/clear", "/cwd ~/x") and returns
// the reply text the CLI prints instead of sending it over WhatsApp.
func (c *Client) Cmd(ctx context.Context, slug, slash string) (string, error) {
	out, err := c.run(ctx, c.BotBin, "cmd", slug, slash)
	if err != nil {
		return "", err
	}
	return string(bytes.TrimRight(out, "\n")), nil
}

func trimStderr(s string) string {
	// Keep the last non-empty line; wabox-bot prefixes an [INFO] log line we
	// don't want to surface as the error.
	lines := bytes.Split([]byte(s), []byte("\n"))
	for i := len(lines) - 1; i >= 0; i-- {
		if l := bytes.TrimSpace(lines[i]); len(l) > 0 {
			return string(l)
		}
	}
	return ""
}
