# Continue coding-agent sessions in a terminal

Dagu records `sessionId` and `sessionProvider` for **Codex** and **Claude Code**
harness steps. Session actions appear in step Details and Output, log viewers,
foreach body-step views, and the run's Agent sessions view. Other providers and
records without a valid session ID have no continuation actions.

The action uses the provider that actually created the session, including a
fallback. Codex resumes with `codex resume <id>`; Claude Code resumes with
`claude --resume <id>`. The browser also offers **Copy resume command**, so the
command can be run on the machine that executed the step.

## Optional Linux desktop integration

Install Python 3.8 or later, `xdg-utils`, `desktop-file-utils`, and Ptyxis,
GNOME Terminal, or xterm. From the Dagu
checkout, run:

```sh
python3 scripts/agent-session-links/install.py
```

Open Dagu through localhost with the local node selected. Click **Continue in
terminal** and allow the browser to open the registered application if asked.
The link has this format:

```text
dagu-agent://resume/codex/11111111-1111-4111-8111-111111111111
dagu-agent://resume/claude/11111111-1111-4111-8111-111111111111
```

The handler looks up the session in the current user's Codex or Claude Code
session files, verifies its ID, reads the original working directory, and
opens the corresponding CLI. It respects `CODEX_HOME` and `CLAUDE_CONFIG_DIR`.
It never accepts a shell command, executable path, or working directory from
the link. It exits after launching the terminal, without waiting for the
interactive conversation to finish.

The launcher must run on the machine with the original CLI session files.
Opening the same ID on another computer does not transfer the conversation.
For remote servers, remote workers, containers, or another desktop OS, use
**Copy resume command** on the machine that owns the session.

The installer writes `~/.local/share/applications/dagu-agent-session.desktop`
(`$XDG_DATA_HOME/applications` when configured), refreshes the desktop MIME
cache, and registers only `x-scheme-handler/dagu-agent`. This cache refresh is
required for the system application chooser to discover the handler. Keep this checkout in place,
or run the installer again after moving it. To remove the integration, remove
that desktop file and its entry in the user's `mimeapps.list`.

## Capture and compatibility

The optional fields are stored in Dagu's existing run records and returned by
the run API, including foreach body records. No database migration is needed.
Old records still load. Codex records from the initial implementation can use
their step provider when `sessionProvider` is missing. Historical runs are not
scanned or backfilled. Older binaries ignore the fields but may drop them when
rewriting a run record.

For Codex, Dagu observes the CLI header or the initial `thread.started` JSON
event. For Claude Code's default text mode, Dagu requests the JSON result to
capture `session_id`, then publishes only its result text so step outputs keep
their existing meaning. Explicit JSON/stream-JSON outputs remain unchanged.
Ephemeral Codex runs and Claude runs with `no_session_persistence: true` do not
offer continuation. A retry or fallback clears previous session metadata.

## Checks

```sh
python3 -m unittest discover -s scripts/agent-session-links -p 'test_*.py'
python3 scripts/agent-session-links/handler.py --dry-run \
  dagu-agent://resume/codex/11111111-1111-4111-8111-111111111111
```

The tests use temporary session files and launch no terminal or agent.
The desktop registration tests use an isolated HOME and XDG directories. They
also verify discovery by the system chooser when GIO Python bindings and the
desktop utilities are available; otherwise those integration checks are skipped.
