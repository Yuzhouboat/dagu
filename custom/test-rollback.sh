#!/usr/bin/env bash
# Rehearse a failed upgrade with a fake user manager, HTTP client and release.
set -euo pipefail
activate=$(realpath "$(dirname "$0")/activate.sh")
test_home=$(mktemp -d)
export HOME=$test_home
trap 'rm -rf -- "$test_home"' EXIT
root=$HOME/.local/share/dagu-custom
mkdir -p "$HOME/bin" "$root/home/data/"{proc,queue} "$root/releases/1.0.0-custom.1"
cd "$root"
ln -s releases/1.0.0-custom.1 current
echo original >home/history
cat > "$HOME/bin/systemctl" <<'SH'
#!/bin/sh
if [ "$2" = start ]; then
  readlink current >> starts
  if [ "$(readlink current)" = releases/1.0.1-custom.1 ]; then
    echo overwritten >home/history
    touch reject
  fi
fi
SH
cat > "$HOME/bin/curl" <<'SH'
#!/bin/sh
if [ -e reject ]; then exit 22; fi
echo '{"dags":[{"latestDAGRun":{"status":4}}]}'
SH
cat > "$HOME/bin/dagu" <<'SH'
#!/bin/sh
echo 1.0.1-custom.1
SH
chmod +x "$HOME"/bin/*
export PATH="$HOME/bin:/usr/bin:/bin"
if bash "$activate" 1.0.1-custom.1 "$HOME/bin/dagu"; then exit 1; fi
test "$(readlink current)" = releases/1.0.0-custom.1
test "$(cat home/history)" = original
test "$(cat failed-*/history)" = overwritten
test "$(cat backups/*/home/history)" = original
test "$(cat starts)" = "$(printf 'releases/1.0.1-custom.1\nreleases/1.0.0-custom.1')"
echo "Rollback restored previous binary link and data and retained the failed state"
