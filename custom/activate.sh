#!/usr/bin/env bash
# Activate an explicitly selected local build after testing. Run as the CLI user.
set -euo pipefail
umask 077
root=$HOME/.local/share/dagu-custom
unit=dagu-custom.service
version=${1:?usage: activate.sh VERSION BINARY [initial demo directory]}
binary=$(realpath "${2:?missing binary}")
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+-custom\.[0-9]+$ && $("$binary" version) == "$version" ]]
mkdir -p "$root"/{backups,releases} "$HOME/.config/systemd/user"
exec 9>"$root/deploy.lock"
flock -n 9
cd "$root"
stamp=$(date -u +%Y%m%dT%H%M%SZ)
release=releases/$version
if [[ -e $release/dagu ]]; then
  cmp "$binary" "$release/dagu"
else
  install -Dm755 "$binary" "$release/dagu"
fi
sha256sum "$release/dagu" > "$release/SHA256SUMS"
old=$(readlink current || true)
if [[ -z $old ]]; then
  demo=${3:?provide absolute demo directory}
  [[ $demo == /* && -d $demo/home && ! -e home ]]
  prior=agent-dag-demo.service
  state=$demo/home
else
  prior=$unit
  state=$root/home
fi
# Skip cutover when an execution still owns a process file or queue entry.
[[ -z $(find "$state/data/proc" "$state/data/queue" -type f -print -quit) ]]
curl -fsS --max-time 5 http://127.0.0.1:8091/api/v1/dags | python3 -c '
import json,sys
data=json.load(sys.stdin)
assert not data.get("errors")
assert not any((d.get("latestDAGRun") or {}).get("status") in (1,5,7) for d in data["dags"])'
switch_link() {
  ln -s "$1" "next-$stamp"
  mv -Tf "next-$stamp" current
}
recover() {
  set +e
  systemctl --user stop "$unit"
  if [[ -n $old ]]; then
    switch_link "$old"
    if [[ -d backups/$stamp/home ]]; then
      mv home "failed-$stamp"
      cp -a "backups/$stamp/home" home || exit 1
    fi
    systemctl --user start "$unit"
  else
    systemctl --user disable "$unit"
    systemd-run --user --collect --unit=agent-dag-demo --working-directory="$demo/../.." --setenv=PATH="$PATH" --setenv=DAGU_HOME="$demo/home" "$demo/bin/dagu-terminal" start-all
  fi
  exit 1
}
systemctl --user stop "$prior"
trap recover ERR
mkdir "backups/$stamp"
cp -a "$state" "backups/$stamp/snapshot"
mv "backups/$stamp/snapshot" "backups/$stamp/home"
printf '%s\n' "$old" > "backups/$stamp/previous"
if [[ -z $old ]]; then
  cp -a "$demo"/{home,fixtures,coding-workspace} .
  cat > "$HOME/.config/systemd/user/$unit" <<UNIT
[Unit]
Description=Dagu custom scheduler and local web UI

[Service]
WorkingDirectory=%h/.local/share/dagu-custom
Environment="PATH=%h/.local/bin:$(dirname "$(command -v node)"):/usr/local/bin:/usr/bin:/bin"
Environment=DAGU_HOME=%h/.local/share/dagu-custom/home
Environment=DAGU_CHECK_UPDATES=false
ExecStart=%h/.local/share/dagu-custom/current/dagu start-all
Restart=on-failure
RestartSec=5
TimeoutStopSec=90
UMask=0077

[Install]
WantedBy=default.target
UNIT
  systemctl --user daemon-reload
  systemctl --user enable "$unit"
fi
switch_link "$release"
systemctl --user start "$unit"
curl -fsS --retry 10 --retry-connrefused --retry-delay 1 --max-time 4 http://127.0.0.1:8091/ >/dev/null
curl -fsS --max-time 5 http://127.0.0.1:8091/api/v1/dags | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["dags"] and not d.get("errors")'
systemctl --user is-active "$unit"
trap - ERR
echo "Active $version, backup $root/backups/$stamp"
