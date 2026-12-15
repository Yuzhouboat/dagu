#!/usr/bin/env bash
set -euo pipefail
version=${1:-0.0.0-review}
export GOMAXPROCS=${GOMAXPROCS:-2}
bash custom/test-rollback.sh
python3 -m unittest discover -s scripts/agent-session-links
go test -trimpath -p "$GOMAXPROCS" ./internal/runtime/builtin/harness ./internal/runtime/transform ./internal/runtime/builtin/foreach ./internal/runtime ./internal/service/frontend/api/v1
(
  cd ui
  pnpm install --frozen-lockfile
  pnpm typecheck
  pnpm exec vitest run --maxWorkers=2 AgentSessionActions.test AgentSessionTab.test StepLog.test ExecutionLog.test StepDetailsDrawer.test StepFacts.test runViewTabs.test
  pnpm build
)
cp -r ui/dist/. internal/service/frontend/assets/
mkdir -p .local
go build -trimpath -p "$GOMAXPROCS" -buildvcs=false -ldflags "-X main.version=$version" -o .local/dagu ./cmd
export DAGU_E2E_BIN="$PWD/.local/dagu"
bash custom/smoke.sh "$DAGU_E2E_BIN"
cd ui
pnpm exec playwright install --with-deps chromium
pnpm exec playwright test agent-session-actions.spec.ts --project=chromium
