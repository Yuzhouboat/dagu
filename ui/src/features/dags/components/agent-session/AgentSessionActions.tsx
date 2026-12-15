// Copyright (C) 2026 Yota Hamada
// SPDX-License-Identifier: GPL-3.0-or-later

import { Terminal } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { CopyButton } from '@/components/ui/copy-button';
import { useRemoteNode } from '@/contexts/RemoteNodeContext';
import { useI18n } from '@/i18n/I18nProvider';
import { resumeSession, type CLISessionRef } from '@/lib/cli-session';

/** One session's actions, shared by details, output, and every log viewer. */
export function AgentSessionActions(props: CLISessionRef) {
  const remoteNode = useRemoteNode();
  const { ts } = useI18n();
  const session = resumeSession(props);
  if (!session) return null;
  const local =
    remoteNode === 'local' &&
    ['localhost', '127.0.0.1', '[::1]'].includes(window.location.hostname);
  return (
    <div
      className="inline-flex flex-wrap items-center gap-1"
      role="group"
      aria-label={ts('{agent} session actions', { agent: session.label })}
    >
      {local && (
        <Button asChild size="xs" variant="outline">
          <a
            href={session.href}
            title={ts(
              'Continue {agent} on this computer. Requires the Dagu agent link handler.',
              { agent: session.label }
            )}
          >
            <Terminal aria-hidden="true" />
            {ts('Continue in terminal')}
          </a>
        </Button>
      )}
      <CopyButton
        text={session.command}
        label={ts('Copy {agent} resume command', { agent: session.label })}
        description={
          local
            ? ts('Run this command in a terminal on this computer')
            : ts('Run this command on the machine that ran this step')
        }
      />
    </div>
  );
}
