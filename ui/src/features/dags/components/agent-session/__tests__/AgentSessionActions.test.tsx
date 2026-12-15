// @vitest-environment-options {"url":"http://localhost:8091"}
import { render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { AgentSessionActions } from '../AgentSessionActions';
import { cliSession, resumeSession } from '@/lib/cli-session';

const id = '11111111-1111-4111-8111-111111111111';
const state = vi.hoisted(() => ({ remoteNode: 'local' }));
vi.mock('@/contexts/RemoteNodeContext', () => ({
  useRemoteNode: () => state.remoteNode,
}));
afterEach(() => {
  state.remoteNode = 'local';
});

describe('Agent session actions', () => {
  it.each(['codex', 'claude'])(
    'offers the correct terminal link and resume command for %s',
    (sessionProvider) => {
      render(
        <AgentSessionActions sessionId={id} sessionProvider={sessionProvider} />
      );
      expect(
        screen.getByRole('link', { name: 'Continue in terminal' })
      ).toHaveAttribute('href', `dagu-agent://resume/${sessionProvider}/${id}`);
      const name = sessionProvider === 'codex' ? 'Codex' : 'Claude Code';
      expect(
        screen.getByRole('button', { name: `Copy ${name} resume command` })
      ).toBeInTheDocument();
      expect(resumeSession({ sessionId: id, sessionProvider })?.command).toBe(
        sessionProvider === 'codex'
          ? `codex resume ${id}`
          : `claude --resume ${id}`
      );
    }
  );

  it.each(['opencode', 'gemini', 'copilot', 'custom', undefined])(
    'hides all resume actions for unsupported provider %s, even with a valid UUID',
    (sessionProvider) => {
      const { container } = render(
        <AgentSessionActions sessionId={id} sessionProvider={sessionProvider} />
      );
      expect(container).toBeEmptyDOMElement();
    }
  );

  it.each([undefined, '', '--help', `${id}; touch /tmp/unwanted`])(
    'hides invalid or missing sessions: %s',
    (sessionId) => {
      const { container } = render(
        <AgentSessionActions sessionId={sessionId} sessionProvider="codex" />
      );
      expect(container).toBeEmptyDOMElement();
    }
  );

  it('offers a copy command instead of a local link for a remote worker', () => {
    state.remoteNode = 'remote';
    render(<AgentSessionActions sessionId={id} sessionProvider="claude" />);
    expect(screen.queryByRole('link')).not.toBeInTheDocument();
    expect(
      screen.getByRole('button', { name: 'Copy Claude Code resume command' })
    ).toBeInTheDocument();
  });

  it('uses the actual fallback provider instead of the primary provider', () => {
    const session = cliSession({
      sessionId: id,
      sessionProvider: 'claude',
      step: {
        executorConfig: { type: 'harness', config: { provider: 'codex' } },
      },
    } as never);
    expect(resumeSession(session)?.command).toBe(`claude --resume ${id}`);
  });
});

describe('Older CLI records', () => {
  it('keeps the original Codex-only record usable', () => {
    const ref = cliSession({
      sessionId: id,
      step: {
        executorConfig: { type: 'harness', config: { provider: 'codex' } },
      },
    } as never);
    expect(resumeSession(ref)?.command).toBe(`codex resume ${id}`);
  });
  it('does not guess a provider for older records with fallbacks', () => {
    const ref = cliSession({
      sessionId: id,
      step: {
        executorConfig: {
          type: 'harness',
          config: { provider: 'codex', fallback: [{ provider: 'claude' }] },
        },
      },
    } as never);
    expect(resumeSession(ref)).toBeNull();
  });
});
