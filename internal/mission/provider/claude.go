// Package provider runs no-tools model probes for the synthetic mission lab.
package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
	"unicode/utf8"
)

// Receipt contains only the identity and text confirmed by a completed CLI session.
type Receipt struct{ Model, Session, Text string }

type transcript struct{ data bytes.Buffer }

func (t *transcript) Write(p []byte) (int, error) {
	if len(p) > (1<<20)-t.data.Len() {
		return 0, errors.New("oversized model transcript")
	}
	n, _ := t.data.Write(p)
	return n, nil
}

// Invoke submits a synthetic lab prompt with no model tools or MCP servers.
// The CLI reports the selected model but does not attest reasoning effort.
func Invoke(ctx context.Context, model, prompt string) (Receipt, error) {
	if model != "claude-sonnet-5-5" && model != "claude-opus-5-5" {
		return Receipt{}, errors.New("unsupported lab model")
	}
	if len(prompt) > 64<<10 || strings.TrimSpace(prompt) == "" || !utf8.ValidString(prompt) {
		return Receipt{}, errors.New("invalid lab prompt")
	}
	dir, err := os.MkdirTemp("", "oro-model-*")
	if err != nil {
		return Receipt{}, fmt.Errorf("prepare model workspace: %w", err)
	}
	defer os.RemoveAll(dir)
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	var output transcript
	cmd := exec.CommandContext(ctx, "claude", "--print", "--safe-mode", "--restricted",
		"--strict-mcp-config", "--no-session-persistence", "--disable-slash-commands", "--tools", "")
	cmd.Args = append(cmd.Args, "--model", model, "--verbose", "--output-format", "stream-json")
	cmd.Dir = dir
	cmd.Env = []string{"USER=" + os.Getenv("USER"), "HOME=" + os.Getenv("HOME"), "PATH=" + os.Getenv("PATH"), "TMPDIR=" + dir}
	cmd.Stdin = strings.NewReader(prompt)
	cmd.Stdout = &output
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Run(); err != nil {
		return Receipt{}, fmt.Errorf("invoke model: %w", errors.Join(err, ctx.Err()))
	}
	return parse(model, output.data.Bytes())
}

type event struct {
	Type, Subtype, Model string
	Session              string `json:"session_id"`
	Tools                []json.RawMessage
	Servers              []json.RawMessage `json:"mcp_servers"`
	Message              struct {
		Model   string
		Content []struct{ Type, Text string }
	}
	Result     string
	Failed     *bool `json:"is_error"`
	ModelUsage map[string]json.RawMessage
}

func parse(model string, data []byte) (Receipt, error) {
	if !utf8.Valid(data) {
		return Receipt{}, errors.New("invalid transcript encoding")
	}
	first, rest, _ := bytes.Cut(data, []byte("\n"))
	var init event
	if json.Unmarshal(first, &init) != nil || init.Session == "" || !init.initialized(model) {
		return Receipt{}, errors.New("unconfirmed model or enabled tools")
	}
	receipt := Receipt{Model: init.Model, Session: init.Session}
	var text strings.Builder
	for line := range bytes.Lines(rest) {
		var e event
		if err := json.Unmarshal(line, &e); err != nil {
			return Receipt{}, errors.New("invalid model event")
		}
		if receipt.Text != "" || e.Session != receipt.Session {
			return Receipt{}, errors.New("invalid model session sequence")
		}
		switch {
		case e.progress():
			continue
		case e.Type == "assistant":
			if err := e.collect(model, &text); err != nil {
				return Receipt{}, err
			}
		case e.Type == "result":
			if !e.confirmed(model, text.String()) {
				return Receipt{}, errors.New("unconfirmed model result")
			}
			receipt.Text = e.Result
		default:
			return Receipt{}, errors.New("unexpected model event")
		}
	}
	if receipt.Text == "" {
		return Receipt{}, errors.New("incomplete model response")
	}
	return receipt, nil
}

func (e *event) progress() bool {
	return e.Type == "rate_limit_event" || (e.Type == "system" && e.Subtype == "thinking_tokens")
}

func (e *event) initialized(model string) bool {
	return e.Type == "system" && e.Subtype == "init" && e.Model == model &&
		e.Tools != nil && len(e.Tools) == 0 && e.Servers != nil && len(e.Servers) == 0
}

func (e *event) collect(model string, text *strings.Builder) error {
	if e.Message.Model != model || len(e.Message.Content) == 0 {
		return errors.New("assistant identity or content missing")
	}
	for _, block := range e.Message.Content {
		switch block.Type {
		case "text":
			text.WriteString(block.Text)
		case "thinking", "redacted_thinking":
			continue
		default:
			return errors.New("unsupported assistant content")
		}
	}
	return nil
}

func (e *event) confirmed(model, text string) bool {
	usage, exists := e.ModelUsage[model]
	return e.Subtype == "success" && e.Failed != nil && !*e.Failed && exists && len(e.ModelUsage) == 1 && len(usage) > 0 && usage[0] == '{' && strings.TrimSpace(text) != "" && text == e.Result
}
