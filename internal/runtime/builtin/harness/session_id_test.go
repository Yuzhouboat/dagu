// Copyright (C) 2026 Yota Hamada
// SPDX-License-Identifier: GPL-3.0-or-later

package harness

import (
	"context"
	"io"
	"runtime"
	"strings"
	"testing"

	"github.com/dagucloud/dagu/v2/internal/agentcli"
	"github.com/dagucloud/dagu/v2/internal/ir"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sessionTestCLI(t *testing.T, name, binary string) *agentcli.CLI {
	t.Helper()
	registered, ok := agentcli.Lookup(name)
	require.True(t, ok)
	cli := *registered
	cli.Harness.Binary = binary
	return &cli
}

func TestClaudeSessionResult(t *testing.T) {
	for _, unwrap := range []bool{true, false} {
		t.Run(map[bool]string{true: "text", false: "json"}[unwrap], func(t *testing.T) {
			spool, err := newStdoutSpool()
			require.NoError(t, err)
			text := `{"type":"result","session_id":"` + testSessionID + `","result":"Reply text"}` + "\n"
			_, err = spool.WriteString(text)
			require.NoError(t, err)
			_, err = spool.Seek(0, 0)
			require.NoError(t, err)
			e := &harnessExecutor{}
			result, err := e.captureClaudeSession(spool, unwrap)
			require.NoError(t, err)
			defer func() { _ = cleanupStdoutSpool(result) }()
			id, provider := e.GetSessionInfo()
			assert.Equal(t, testSessionID, id)
			assert.Equal(t, "claude", provider)
			if unwrap {
				text = "Reply text\n"
			}
			data, err := io.ReadAll(result)
			require.NoError(t, err)
			assert.Equal(t, text, string(data))
		})
	}
}

func TestClaudeNativeInvocation(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	bin := writeHarnessTestBinary(t, "claude", "#!/bin/sh\necho \"$*\" >&2\necho '{\"session_id\":\""+testSessionID+"\",\"result\":\"Done\"}'\n")
	flags := map[string]any{}
	cfg := providerConfig{name: "claude", cli: sessionTestCLI(t, "claude", bin), flags: flags}
	var output, logs strings.Builder
	e := &harnessExecutor{configs: []providerConfig{cfg}, prompt: "test", stdout: &output, stderr: &logs}
	require.NoError(t, e.Run(context.Background()))
	assert.Equal(t, "Done\n", output.String())
	assert.Contains(t, logs.String(), "--output-format json")
	assert.Empty(t, flags, "invocation metadata must not mutate the workflow configuration")
	id, provider := e.GetSessionInfo()
	assert.Equal(t, testSessionID, id)
	assert.Equal(t, "claude", provider)
}

func TestSessionFallbackProvider(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	primary := writeHarnessTestBinary(t, "codex", "#!/bin/sh\necho 'session id: "+testSessionID+"' >&2\nexit 1\n")
	fallbackID := "22222222-2222-4222-8222-222222222222"
	fallback := writeHarnessTestBinary(t, "claude", "#!/bin/sh\necho '{\"session_id\":\""+fallbackID+"\",\"result\":\"Done\"}'\n")
	e := &harnessExecutor{configs: []providerConfig{
		{name: "codex", definition: &ir.HarnessDefinition{Binary: primary, PromptMode: ir.HarnessPromptModeArg}},
		{name: "claude", cli: sessionTestCLI(t, "claude", fallback)},
	}, stdout: &strings.Builder{}, stderr: &strings.Builder{}}
	require.NoError(t, e.Run(context.Background()))
	id, provider := e.GetSessionInfo()
	assert.Equal(t, fallbackID, id)
	assert.Equal(t, "claude", provider)
}

func TestEphemeralSessions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	for _, provider := range []string{"codex", "claude"} {
		t.Run(provider, func(t *testing.T) {
			bin := writeHarnessTestBinary(t, provider, "#!/bin/sh\necho 'session id: "+testSessionID+"' >&2\necho Done\n")
			flag := "ephemeral"
			if provider == "claude" {
				flag = "no_session_persistence"
			}
			e := &harnessExecutor{configs: []providerConfig{{name: provider, cli: sessionTestCLI(t, provider, bin), flags: map[string]any{flag: true}}}, stdout: &strings.Builder{}, stderr: &strings.Builder{}}
			require.NoError(t, e.Run(context.Background()))
			id, actual := e.GetSessionInfo()
			assert.Empty(t, id)
			assert.Empty(t, actual)
		})
	}
}

const testSessionID = "11111111-1111-4111-8111-111111111111"

func TestCodexJSONSession(t *testing.T) {
	spool, err := newStdoutSpool()
	require.NoError(t, err)
	defer func() { _ = cleanupStdoutSpool(spool) }()
	text := `{"type":"thread.started","thread_id":"` + testSessionID + `"}` + "\n"
	_, err = spool.WriteString(text)
	require.NoError(t, err)
	e := &harnessExecutor{}
	e.captureCodexJSON(spool)
	id, provider := e.GetSessionInfo()
	assert.Equal(t, testSessionID, id)
	assert.Equal(t, "codex", provider)
	data, err := io.ReadAll(spool)
	require.NoError(t, err)
	assert.Equal(t, text, string(data))
}

func TestClaudeFailedSession(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	bin := writeHarnessTestBinary(t, "claude", "#!/bin/sh\necho '{\"session_id\":\""+testSessionID+"\",\"result\":\"Account limit reached\",\"is_error\":true}'\nexit 1\n")
	e := &harnessExecutor{configs: []providerConfig{{name: "claude", cli: sessionTestCLI(t, "claude", bin)}}, stdout: &strings.Builder{}, stderr: &strings.Builder{}}
	err := e.Run(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Account limit reached")
	assert.NotContains(t, err.Error(), "session_id", "text-mode failures keep their readable message")
	id, provider := e.GetSessionInfo()
	assert.Equal(t, testSessionID, id)
	assert.Equal(t, "claude", provider)
}

func TestSessionHeader(t *testing.T) {
	var output strings.Builder
	var ids []string
	w := &sessionIDWriter{out: &output, report: func(id string) { ids = append(ids, id) }}
	chunks := []string{"OpenAI Codex\nses", "sion id: " + testSessionID[:15], testSessionID[15:] + "\r\n", "session id: 11111111-1111-1111-1111-111111111111\n"}
	for _, chunk := range chunks {
		n, err := w.Write([]byte(chunk))
		require.NoError(t, err)
		require.Equal(t, len(chunk), n)
	}
	assert.Equal(t, strings.Join(chunks, ""), output.String())
	assert.Equal(t, []string{testSessionID}, ids)
}

func TestSessionHeaderLimits(t *testing.T) {
	for _, prefix := range []string{strings.Repeat("log line\n", 64), strings.Repeat("x", 16*1024) + "\n"} {
		var output strings.Builder
		w := &sessionIDWriter{out: &output, report: func(string) { t.Error("read outside the CLI header") }}
		text := prefix + "session id: " + testSessionID + "\n"
		_, err := w.Write([]byte(text))
		require.NoError(t, err)
		assert.Equal(t, text, output.String())
		assert.LessOrEqual(t, cap(w.line), 32*1024)
	}
}

func TestSessionHeaderRejectsMalformedID(t *testing.T) {
	w := &sessionIDWriter{out: &strings.Builder{}, report: func(string) { t.Error("accepted invalid session ID") }}
	_, err := w.Write([]byte("session id: --help\nsession id: " + testSessionID + "; command\n"))
	require.NoError(t, err)
}

func TestHarnessSessionLifecycle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	bin := writeHarnessTestBinary(t, "codex", "#!/bin/sh\necho 'session id: "+testSessionID+"' >&2\necho done\nexit 1\n")
	cfg := providerConfig{name: "codex", definition: &ir.HarnessDefinition{Binary: bin, PromptMode: ir.HarnessPromptModeArg}}
	e := &harnessExecutor{stdout: &strings.Builder{}, stderr: &strings.Builder{}, prompt: "test", configs: []providerConfig{cfg}}
	var reported string
	e.SetProgressCallback(func() { reported = e.GetSessionID() })
	require.Error(t, e.Run(context.Background()))
	assert.Equal(t, testSessionID, e.GetSessionID(), "retain a session even when the CLI exits with failure")
	assert.Equal(t, testSessionID, reported)
	cfg.name = "other"
	e.configs = []providerConfig{cfg}
	require.Error(t, e.Run(context.Background()))
	assert.Empty(t, e.GetSessionID(), "a new provider attempt must not inherit a stale session ID")
}
