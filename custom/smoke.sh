#!/usr/bin/env bash
# Exercise native CLI capture without network access, credentials or a scheduler.
set -euo pipefail
bin=$(realpath "$1")
checker=$(realpath "$(dirname "$0")/check-history.py")
tmp=$(mktemp -d)
export DAGU_HOME="$tmp/home" DAGU_CHECK_UPDATES=false
cleanup() {
  if [[ -n ${pid:-} ]]; then kill "$pid" 2>/dev/null || true; wait "$pid" || true; fi
  if [[ -d $tmp && $tmp == /*/tmp.* ]]; then rm -rf -- "$tmp"; fi
}
trap cleanup EXIT
cd "$tmp"
mkdir -p home/dags bin
port=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')
cat >home/config.yaml <<YAML
host: 127.0.0.1
port: $port
auth:
  mode: none
coordinator:
  enabled: false
YAML
cat >bin/codex <<'CLI'
#!/bin/sh
printf 'session id: 11111111-1111-4111-8111-111111111111\n' >&2
echo ready
CLI
cat >bin/claude <<'CLI'
#!/bin/sh
echo '{"type":"result","session_id":"22222222-2222-4222-8222-222222222222","result":"ready"}'
CLI
chmod +x bin/*
export PATH="$tmp/bin:/usr/bin:/bin"
cat >home/dags/check.yaml <<YAML
name: check
env:
  PATH: "$PATH"
steps:
  - name: native-codex
    action: harness.run
    with:
      provider: codex
      prompt: test
  - name: native-claude
    action: harness.run
    with:
      provider: claude
      prompt: test
YAML
"$bin" start "$DAGU_HOME/dags/check.yaml"
for attempt in 1 2; do
  "$bin" server >server.log 2>&1 &
  pid=$!
  curl -fsS --retry 8 --retry-connrefused --retry-delay 1 --max-time 5 "http://127.0.0.1:$port/" -o /dev/null 2>curl.log || { cat server.log curl.log; exit 1; }
  kill -0 "$pid"
  python3 "$checker" "$DAGU_HOME" "$port" --fixture
  kill "$pid"
  wait "$pid"
  pid=
done
