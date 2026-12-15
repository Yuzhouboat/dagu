// Copyright (C) 2026 Yota Hamada
// SPDX-License-Identifier: GPL-3.0-or-later

import type { components } from '@/api/v1/schema';

export interface CLISessionRef {
  sessionId?: string;
  sessionProvider?: string;
}

export function cliSession(node: components['schemas']['Node']): CLISessionRef {
  const config = node.step?.executorConfig?.config as
    | { provider?: string; fallback?: unknown[] }
    | undefined;
  return {
    sessionId: node.sessionId,
    // The first local version stored only Codex IDs. A fallback makes the
    // provider of an older record ambiguous, so never guess in that case.
    sessionProvider:
      node.sessionProvider ||
      (config?.provider === 'codex' && !config.fallback?.length
        ? 'codex'
        : undefined),
  };
}

export function resumeSession({ sessionId, sessionProvider }: CLISessionRef) {
  if (
    !sessionId ||
    !/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(
      sessionId
    ) ||
    (sessionProvider !== 'codex' && sessionProvider !== 'claude')
  )
    return null;
  const id = sessionId.toLowerCase();
  return {
    label: sessionProvider === 'codex' ? 'Codex' : 'Claude Code',
    command:
      sessionProvider === 'codex'
        ? `codex resume ${id}`
        : `claude --resume ${id}`,
    href: `dagu-agent://resume/${sessionProvider}/${id}`,
  };
}

/** Managed sessions and the two CLIs with a supported terminal continuation. */
export function hasAgentSession(node: components['schemas']['Node']): boolean {
  return !!node.agentSession || resumeSession(cliSession(node)) !== null;
}
