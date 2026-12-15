// Copyright (C) 2026 Yota Hamada
// SPDX-License-Identifier: GPL-3.0-or-later

package harness

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	"github.com/google/uuid"
)

func (e *harnessExecutor) GetSessionID() string {
	id, _ := e.GetSessionInfo()
	return id
}

func (e *harnessExecutor) GetSessionInfo() (string, string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.sessionID, e.sessionProvider
}

func (e *harnessExecutor) reportSession(id, provider string) {
	parsed, err := uuid.Parse(id)
	if err != nil || len(id) != 36 {
		return
	}
	e.mu.Lock()
	e.sessionID = parsed.String()
	e.sessionProvider = provider
	callback := e.progressCallback
	e.mu.Unlock()
	if callback != nil {
		callback()
	}
}

// sessionStderr observes only the bounded CLI header, leaving log bytes intact.
// It is called with e.mu held, but the callback runs after process startup.
func (e *harnessExecutor) sessionStderr(cfg providerConfig) io.Writer {
	if cfg.name != "codex" || fmt.Sprint(cfg.flags["ephemeral"]) == "true" {
		return e.stderrWriter()
	}
	return &sessionIDWriter{out: e.stderrWriter(), report: func(id string) {
		e.reportSession(id, "codex")
	}}
}

func sessionPersistenceDisabled(cfg providerConfig) bool {
	return fmt.Sprint(cfg.flags["no_session_persistence"]) == "true" || fmt.Sprint(cfg.flags["no-session-persistence"]) == "true"
}

// Claude text mode omits the session ID. Request its JSON envelope and publish
// only the result text; explicitly requested JSON/stream-JSON stays unchanged.
type claudeSessionResult struct {
	SessionID string  `json:"session_id"`
	Result    *string `json:"result"`
}

func (e *harnessExecutor) captureClaudeSession(stdout *os.File, unwrap bool) (*os.File, error) {
	if _, err := stdout.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	if !unwrap {
		defer func() { _, _ = stdout.Seek(0, io.SeekStart) }()
	}
	var response claudeSessionResult
	reader := bufio.NewReader(io.LimitReader(stdout, 16*1024*1024))
	err := json.NewDecoder(reader).Decode(&response)
	if err != nil {
		if !unwrap {
			return stdout, nil
		}
		_ = cleanupStdoutSpool(stdout)
		return nil, fmt.Errorf("harness: invalid Claude JSON response: %w", err)
	}
	e.reportSession(response.SessionID, "claude")
	if !unwrap {
		return stdout, nil
	}
	if response.Result == nil {
		_ = cleanupStdoutSpool(stdout)
		return nil, fmt.Errorf("harness: Claude JSON response has no result text")
	}
	result, err := newStdoutSpool()
	if err == nil {
		_, err = fmt.Fprintln(result, *response.Result)
	}
	_ = cleanupStdoutSpool(stdout)
	if err != nil {
		if result != nil {
			_ = cleanupStdoutSpool(result)
		}
		return nil, err
	}
	if _, err := result.Seek(0, io.SeekStart); err != nil {
		_ = cleanupStdoutSpool(result)
		return nil, err
	}
	return result, nil
}

func (e *harnessExecutor) captureCodexJSON(stdout *os.File) {
	if _, err := stdout.Seek(0, io.SeekStart); err != nil {
		return
	}
	defer func() { _, _ = stdout.Seek(0, io.SeekStart) }()
	var event struct {
		Type     string `json:"type"`
		ThreadID string `json:"thread_id"`
	}
	if json.NewDecoder(io.LimitReader(stdout, 1024*1024)).Decode(&event) == nil && event.Type == "thread.started" {
		e.reportSession(event.ThreadID, "codex")
	}
}

func (e *harnessExecutor) recordFailedSession(cfg providerConfig, stdout *os.File) {
	if cfg.name == "claude" && !sessionPersistenceDisabled(cfg) {
		if _, err := stdout.Seek(0, io.SeekStart); err == nil {
			var response claudeSessionResult
			if json.NewDecoder(io.LimitReader(stdout, 16*1024*1024)).Decode(&response) == nil {
				e.reportSession(response.SessionID, "claude")
				if cfg.unwrapSessionResult && response.Result != nil {
					if _, err := stdout.Seek(0, io.SeekStart); err == nil && stdout.Truncate(0) == nil {
						_, _ = fmt.Fprintln(stdout, *response.Result)
					}
				}
			}
			_, _ = stdout.Seek(0, io.SeekStart)
		}
	}
	if cfg.name == "codex" && fmt.Sprint(cfg.flags["json"]) == "true" && fmt.Sprint(cfg.flags["ephemeral"]) != "true" {
		e.captureCodexJSON(stdout)
	}
}

type sessionIDWriter struct {
	mu     sync.Mutex
	out    io.Writer
	report func(string)
	line   []byte
	bytes  int
	lines  int
	done   bool
}

func (w *sessionIDWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	n, err := w.out.Write(p)
	id := ""
	for _, b := range p[:n] {
		if w.done {
			break
		}
		w.bytes++
		if w.bytes > 16*1024 || w.lines >= 64 {
			w.done = true
			w.line = nil
			break
		}
		if b != '\n' {
			w.line = append(w.line, b)
			continue
		}
		line := strings.TrimSpace(string(w.line))
		w.line = w.line[:0]
		w.lines++
		if value, ok := strings.CutPrefix(line, "session id:"); ok {
			value = strings.TrimSpace(value)
			if parsed, parseErr := uuid.Parse(value); parseErr == nil && len(value) == 36 {
				id = parsed.String()
				w.done = true
				w.line = nil
			}
		}
	}
	w.mu.Unlock()
	if id != "" {
		w.report(id)
	}
	return n, err
}
