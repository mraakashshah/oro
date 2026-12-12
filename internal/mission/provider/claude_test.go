package provider_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oro/internal/mission/provider"
)

const sonnet = "claude-sonnet-5-5"

const (
	initLine = `{"type":"system","subtype":"init","model":"claude-sonnet-5-5","session_id":"session","tools":[],"mcp_servers":[]}`
	response = `{"type":"assistant","session_id":"session","message":{"model":"claude-sonnet-5-5","content":[{"type":"text","text":"READY"}]}}`
	final    = `{"type":"result","subtype":"success","session_id":"session","is_error":false,"result":"READY","modelUsage":{"claude-sonnet-5-5":{}}}`
	stream   = initLine + "\n" + response + "\n" + `{"type":"rate_limit_event","session_id":"session"}` + "\n" + final + "\n"
)

func fakeClaude(t *testing.T, body string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	script := `#!/bin/sh
set -eu
[ "$*" = "--print --safe-mode --restricted --strict-mcp-config --no-session-persistence --disable-slash-commands --tools  --model claude-sonnet-5-5 --verbose --output-format stream-json" ]
[ -z "$8" ]
[ "$(/bin/cat)" = "hello" ]
[ -z "$(/bin/ls -A)" ]
` + body
	if err := os.WriteFile(filepath.Join(dir, "claude"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
}

func TestInvoke(t *testing.T) {
	fakeClaude(t, "printf '%s' '"+stream+"'")
	got, err := provider.Invoke(t.Context(), sonnet, "hello")
	want := provider.Receipt{Model: sonnet, Session: "session", Text: "READY"}
	if got != want || err != nil {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestRejectTranscript(t *testing.T) {
	for name, bad := range map[string]string{
		"tool":              strings.Replace(stream, `"tools":[]`, `"tools":["Read"]`, 1),
		"missing-tools":     strings.Replace(stream, `"tools":[],`, "", 1),
		"mcp":               strings.Replace(stream, `"mcp_servers":[]`, `"mcp_servers":[{}]`, 1),
		"tool-block":        strings.Replace(stream, `"type":"text"`, `"type":"tool_use"`, 1),
		"foreign-event":     strings.Replace(stream, "rate_limit_event", "tool_result", 1),
		"different-session": strings.Replace(stream, `"session_id":"session"`, `"session_id":"other"`, 1),
		"empty-session":     strings.ReplaceAll(stream, `"session_id":"session"`, `"session_id":""`),
		"init-model":        strings.Replace(stream, sonnet, "other", 1),
		"assistant-model":   strings.Replace(stream, response, strings.Replace(response, sonnet, "other", 1), 1),
		"usage-model":       strings.Replace(stream, final, strings.Replace(final, sonnet, "other", 1), 1),
		"mixed-usage":       strings.Replace(stream, `"modelUsage":{`, `"modelUsage":{"other":{},`, 1),
		"missing-assistant": strings.Replace(stream, response, "", 1),
		"duplicate-init":    initLine + "\n" + stream,
		"mismatch":          strings.Replace(stream, "READY", "FALLBACK", 1),
		"failure":           strings.Replace(stream, "false", "true", 1),
		"missing-status":    strings.Replace(stream, `"is_error":false,`, "", 1),
		"error-subtype":     strings.Replace(stream, "success", "error", 1),
		"extra-result":      stream + final,
		"missing-result":    strings.Replace(stream, final, "", 1),
		"malformed":         stream + "!",
	} {
		t.Run(name, func(t *testing.T) {
			fakeClaude(t, "printf '%s' '"+bad+"'")
			if got, err := provider.Invoke(t.Context(), sonnet, "hello"); err == nil || got != (provider.Receipt{}) {
				t.Fatalf("accepted invalid transcript: %+v %v", got, err)
			}
		})
	}
}

func TestTransport(t *testing.T) {
	for _, body := range []string{"exit 1", "/usr/bin/head -c 2097152 /dev/zero; printf '%s' '" + stream + "'", "printf '%s' '" + stream + "'; exit 1"} {
		fakeClaude(t, body)
		if _, err := provider.Invoke(t.Context(), sonnet, "hello"); err == nil {
			t.Fatal("expected transport failure")
		}
	}
	fakeClaude(t, "printf '%s' '"+stream+"'")
	for _, model := range []string{"sonnet", "", "claude-opus-5-5"} {
		if _, err := provider.Invoke(t.Context(), model, "hello"); err == nil {
			t.Fatal("accepted", model)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := provider.Invoke(ctx, sonnet, "hello"); err == nil {
		t.Fatal("ignored cancellation")
	}
}

func TestLiveClaude(t *testing.T) {
	if os.Getenv("ORO_MISSION_TEST_CLAUDE") != "1" {
		t.Skip("set ORO_MISSION_TEST_CLAUDE=1 for live synthetic probes")
	}
	var previous string
	for _, model := range []string{sonnet, "claude-opus-5-5"} {
		got, err := provider.Invoke(t.Context(), model, "Reply exactly READY and nothing else.")
		if err != nil || got.Model != model || got.Text != "READY" || got.Session == "" || got.Session == previous {
			t.Fatalf("probe %s: %+v %v", model, got, err)
		}
		previous = got.Session
		t.Logf("%s: %s", got.Model, got.Text)
	}
}

func TestThinkingProgress(t *testing.T) {
	progress := `{"type":"system","subtype":"thinking_tokens","session_id":"session","estimated_tokens":1,"estimated_tokens_delta":1}`
	fakeClaude(t, "printf '%s' '"+strings.Replace(stream, response, progress+"\n"+response, 1)+"'")
	got, err := provider.Invoke(t.Context(), sonnet, "hello")
	if err != nil || got.Text != "READY" {
		t.Fatalf("progress affected response: %+v %v", got, err)
	}
}

func TestReviewEnvelope(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := provider.Invoke(ctx, sonnet, strings.Repeat("x", 2*32768+8192+1024)); !errors.Is(err, context.Canceled) {
		t.Fatalf("valid review prompt rejected before transport: %v", err)
	}
}
