// Copyright (C) 2026 Yota Hamada
// SPDX-License-Identifier: GPL-3.0-or-later

import fs from 'node:fs/promises';
import path from 'node:path';
import { expect, test } from '@playwright/test';
import {
  loadStack,
  loginViaAPI,
  loginViaUI,
  startDAG,
  uniqueName,
  waitForDAGAvailable,
  waitForRunStatus,
  writeLocalDAG,
} from './helpers/e2e';

const sessionId = '11111111-1111-4111-8111-111111111111';

// Native CLI fixtures exercise persistence and the browser without paid agent logins.
for (const provider of ['codex', 'claude', 'gemini']) {
  test(`session continuation in Details and logs: ${provider}`, async ({
    page,
    request,
  }) => {
    const stack = await loadStack();
    const token = await loginViaAPI(
      request,
      stack.auth.adminUsername,
      stack.auth.adminPassword
    );
    test.skip(process.platform === 'win32', 'Shell-based native CLI fixture');
    const name = uniqueName(`resume-${provider}`);
    const binDir = await fs.mkdtemp(path.join(stack.stateDir, 'agent-cli-'));
    const body =
      provider === 'codex'
        ? `#!/bin/sh\nprintf '%s\\n' 'session id: ${sessionId}' >&2\nprintf '%s\\n' ready\n`
        : `#!/bin/sh\nprintf '%s\\n' '{"type":"result","session_id":"${sessionId}","result":"ready"}'\n`;
    await fs.writeFile(path.join(binDir, provider), body, { mode: 0o755 });
    const fileName = await writeLocalDAG(
      name,
      `name: ${name}\nenv:\n  PATH: ${JSON.stringify(`${binDir}:${process.env.PATH ?? '/usr/bin:/bin'}`)}\nsteps:\n  - name: code\n    action: harness.run\n    with:\n      provider: ${provider}\n      prompt: Test session metadata\n`
    );
    await waitForDAGAvailable(request, token, fileName);
    const runId = await startDAG(request, token, fileName);
    await waitForRunStatus(request, token, name, runId, ['succeeded']);
    await loginViaUI(page, stack.auth.adminUsername, stack.auth.adminPassword);
    await page.goto(
      `/dags/${fileName}?run=${runId}&step=code&remoteNode=local`
    );
    const panel = page.getByTestId('ww-step-output');
    await expect(panel).toBeVisible();
    const supported = provider === 'codex' || provider === 'claude';
    const checkLink = async () => {
      const link = panel.getByRole('link', {
        name: 'Continue in terminal',
        exact: true,
      });
      if (supported) {
        await expect(link).toHaveAttribute(
          'href',
          `dagu-agent://resume/${provider}/${sessionId}`
        );
      } else {
        await expect(link).toHaveCount(0);
        await expect(
          panel.getByRole('button', { name: /resume command/ })
        ).toHaveCount(0);
      }
    };
    await panel.getByRole('tab', { name: 'Details', exact: true }).click();
    await checkLink();
    await panel.getByRole('tab', { name: 'Log', exact: true }).click();
    await expect(
      panel.getByRole('button', { name: 'stdout', exact: true })
    ).toBeVisible();
    await checkLink();
    await expect(page.locator('html')).toHaveAttribute('lang', 'en');
    await fs.rm(binDir, { recursive: true, force: true });
  });
}
