#!/usr/bin/env python3
"""Register the optional Linux handler for Dagu's agent session links."""
from pathlib import Path
import os
import shutil
import subprocess
import sys


def desktop_quote(value):
    return '"' + str(value).replace('\\', '\\\\').replace('"', '\\"').replace('`', '\\`').replace('$', '\\$').replace('%', '%%') + '"'


def main():
    if not sys.platform.startswith("linux"):
        raise SystemExit("This installer supports Linux. Use Copy resume command on other systems.")
    for command in ("xdg-mime", "update-desktop-database"):
        if not shutil.which(command):
            raise SystemExit(f"Install xdg-utils and desktop-file-utils before registering the handler ({command} is missing).")
    handler = Path(__file__).resolve().with_name("handler.py")
    data_home = Path(os.environ.get("XDG_DATA_HOME") or Path.home() / ".local/share")
    applications = data_home / "applications"
    applications.mkdir(parents=True, exist_ok=True)
    Path(os.environ.get("XDG_CONFIG_HOME") or Path.home() / ".config").mkdir(parents=True, exist_ok=True)
    desktop = applications / "dagu-agent-session.desktop"
    desktop.write_text(
        "[Desktop Entry]\nType=Application\nName=Dagu Agent Sessions\n"
        f"Exec={desktop_quote(sys.executable)} {desktop_quote(handler)} %u\n"
        "Terminal=false\nNoDisplay=true\nMimeType=x-scheme-handler/dagu-agent;\n"
    )
    subprocess.run(["update-desktop-database", str(applications)], check=True)
    subprocess.run(["xdg-mime", "default", desktop.name, "x-scheme-handler/dagu-agent"], check=True)
    print(f"Registered {desktop}")


if __name__ == "__main__":
    main()
