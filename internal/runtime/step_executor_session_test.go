// Copyright (C) 2026 Yota Hamada
// SPDX-License-Identifier: GPL-3.0-or-later

package runtime

import (
	"context"
	"errors"
	"testing"

	"github.com/dagucloud/dagu/v2/internal/executor/registry"
	"github.com/dagucloud/dagu/v2/internal/ir"
	runtimeexec "github.com/dagucloud/dagu/v2/internal/runtime/executor"
	"github.com/stretchr/testify/require"
)

type sessionExecutor struct {
	emptySideChannelExecutor
	id         string
	onProgress func()
	err        error
}

func (e *sessionExecutor) SetProgressCallback(callback func()) { e.onProgress = callback }
func (e *sessionExecutor) GetSessionInfo() (string, string)    { return e.id, "codex" }
func (e *sessionExecutor) Run(context.Context) error {
	e.id = "11111111-1111-4111-8111-111111111111"
	e.onProgress()
	return e.err
}

func TestStepSessionID(t *testing.T) {
	for _, failed := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "failure"}[failed], func(t *testing.T) {
			kind := "test-session-" + t.Name()
			runtimeexec.RegisterExecutor(kind, func(context.Context, ir.Step) (runtimeexec.Executor, error) {
				e := &sessionExecutor{}
				if failed {
					e.err = errors.New("CLI failed after creating a session")
				}
				return e, nil
			}, nil, registry.ExecutorCapabilities{})
			t.Cleanup(func() { runtimeexec.UnregisterExecutor(kind) })
			node := NewNode(ir.Step{Name: "code", ExecutorConfig: ir.ExecutorConfig{Type: kind}}, NodeState{SessionID: "old-session"})
			err := NewStepExecutor().Execute(newTestStepExecutorContext(), node)
			if failed {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, "11111111-1111-4111-8111-111111111111", node.State().SessionID)
			require.Equal(t, "codex", node.State().SessionProvider)
		})
	}
}
