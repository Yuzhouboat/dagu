# Native session deployment

The private default branch is `custom`. Track stable tags from
https://github.com/dagucloud/dagu. The daily check runs at 13:23 UTC.
It opens an issue on a merge conflict. A clean merge creates an upgrade
branch and attempts a PR, with an issue linking to the comparison if GitHub
denies PR creation. Review upstream workflow changes separately. The files
in .github/upstream-workflows are archived copies. The private workflows do
not deploy. Check the Actions run as well as the PR before merging.

## Verify a candidate

Use a fresh Linux checkout on the custom branch, Go from go.mod, Node 24,
pnpm from ui/package.json and Python 3. Run `bash custom/verify.sh 2.29.2-custom.1`
with the actual candidate version, in a disposable build environment suitable
for installing Playwright dependencies. The local smoke test uses simulated
CLIs and verifies API data across a server restart. Review upstream release
notes, data migrations, CLI version changes and any changes in agentSession.
Use the existing sessionId and sessionProvider fixtures to test old records.

Before production, stop admission of new work and take a consistent copy of
DAGU_HOME. Start only the candidate's `server` on a different loopback port
using that copy and run `python3 custom/check-history.py COPY PORT`.
This check is intended for the initial demo data with one attempt per run,
a known native session and local unauthenticated API. Do not start a second
scheduler. Old logs and CLI session directories may retain absolute paths.
Keep the original demo directory and native CLI state.

## Operate the installed service

The Linux user service is dagu-custom.service. The data root is
~/.local/share/dagu-custom/home and the web UI binds only 127.0.0.1:8091.
Keep it private. Its workflows run as the login user. Use
`systemctl --user status dagu-custom` or `journalctl --user -u dagu-custom`.
Do not run the demo server alongside it.

Once approved, check the release checksum and version. With admission paused
and no active, queued or waiting jobs, run `bash custom/activate.sh VERSION /absolute/path/to/dagu`.
It snapshots the home, switches current and checks HTTP readiness. This is
for the existing local installation. The first transition from the original
demo also needs the absolute demo root as a third argument.
Retain the release and snapshot together. Backups on this disk do not
protect against disk failure.

## Roll back an upgrade

Stop new work and drain active runs. Identify the snapshot from the upgrade.
Check its previous file and verify the prior release checksum. The initial
snapshot has no previous release and belongs to the original demo.
For a later upgrade use these commands from the service account. Restoring
a snapshot rolls back all changes after its timestamp. Keep the displaced
home to reconcile later runs and avoid replaying external work.

```bash
set -eu
cd ~/.local/share/dagu-custom
snapshot=backups/REPLACE_WITH_TIMESTAMP
previous=$(cat "$snapshot/previous")
test -n "$previous" && test -d "$snapshot/home" || exit 1
sha256sum -c "$previous/SHA256SUMS"
stamp=$(date -u +%Y%m%dT%H%M%SZ)
cp -a "$snapshot/home" "restore-$stamp"
ln -s "$previous" "link-$stamp"
systemctl --user stop dagu-custom
mv home "displaced-$stamp"
mv "restore-$stamp" home
mv -Tf "link-$stamp" current
systemctl --user start dagu-custom
curl -fsS --retry 8 --retry-connrefused http://127.0.0.1:8091/api/v1/dags >/dev/null
```

For the first transition only, the original demo home and binary are intact.
Stop and disable dagu-custom before starting the old demo script. Inspect
any changes since cutover before returning to that older state.
