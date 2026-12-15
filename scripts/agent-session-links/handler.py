#!/usr/bin/env python3
"""Open a persisted Codex or Claude Code session from a Dagu desktop link."""
import argparse
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys

LINK = re.compile(r"dagu-agent://resume/(codex|claude)/([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})/?")


def session_command(uri, codex_home=None, claude_home=None):
    match = LINK.fullmatch(uri)
    if not match:
        raise ValueError("Invalid Dagu agent session link")
    provider, session_id = match[1], match[2].lower()
    if provider == "codex":
        root = Path(codex_home or os.environ.get("CODEX_HOME", Path.home() / ".codex"))
        files = list((root / "sessions").glob(f"*/*/*/rollout-*-{session_id}.jsonl"))
    else:
        root = Path(claude_home or os.environ.get("CLAUDE_CONFIG_DIR", Path.home() / ".claude"))
        files = list((root / "projects").glob(f"*/{session_id}.jsonl"))
    if len(files) != 1:
        raise ValueError(f"The {provider} session was not found on this computer")
    cwd = None
    with files[0].open() as record:
        # Metadata is near the beginning. Never load a whole conversation.
        consumed = 0
        for _ in range(128):
            line = record.readline(1024 * 1024 + 1)
            consumed += len(line)
            if not line or consumed > 1024 * 1024:
                break
            try:
                meta = json.loads(line)
            except json.JSONDecodeError:
                continue
            if provider == "codex":
                data = meta.get("payload", {})
                if meta.get("type") == "session_meta" and data.get("id") == session_id:
                    cwd = data.get("cwd")
                    break
            elif meta.get("sessionId") == session_id and meta.get("cwd"):
                cwd = meta["cwd"]
                break
    if not isinstance(cwd, str) or not Path(cwd).is_absolute() or not Path(cwd).is_dir():
        raise ValueError("The session's original working directory is unavailable")
    binary = shutil.which(provider)
    if not binary:
        candidate = Path.home() / ".local/bin" / provider
        if candidate.is_file() and os.access(candidate, os.X_OK):
            binary = str(candidate)
    if not binary:
        raise ValueError(f"The {provider} CLI is not installed")
    arguments = [binary, "resume" if provider == "codex" else "--resume", session_id]
    return arguments, cwd


def terminal_command(arguments, cwd):
    if terminal := shutil.which("ptyxis"):
        return [terminal, "--new-window", f"--working-directory={cwd}", "--", *arguments]
    if terminal := shutil.which("gnome-terminal"):
        return [terminal, f"--working-directory={cwd}", "--", *arguments]
    if terminal := shutil.which("xterm"):
        return [terminal, "-e", *arguments]
    raise ValueError("Install Ptyxis, GNOME Terminal, or xterm, or use Copy resume command")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--dry-run", action="store_true")
    parser.add_argument("uri")
    args = parser.parse_args()
    try:
        arguments, cwd = session_command(args.uri)
        command = terminal_command(arguments, cwd)
        if args.dry_run:
            print(json.dumps({"command": command, "cwd": cwd}))
        else:
            # The desktop launcher must exit; only the terminal stays open.
            subprocess.Popen(command, cwd=cwd, stdin=subprocess.DEVNULL,
                             stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
                             start_new_session=True)
    except (ValueError, OSError) as error:
        print(str(error), file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
