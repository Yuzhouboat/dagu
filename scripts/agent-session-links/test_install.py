# Copyright (C) 2026 Yota Hamada
# SPDX-License-Identifier: GPL-3.0-or-later

import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest


class DesktopRegistrationTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        if not sys.platform.startswith("linux"):
            raise unittest.SkipTest("Linux desktop integration")
        for tool in ("xdg-mime", "update-desktop-database"):
            if not shutil.which(tool):
                raise unittest.SkipTest(f"{tool} is not installed")
        cls.python = "/usr/bin/python3"
        probe = subprocess.run([cls.python, "-c", "from gi.repository import Gio"], capture_output=True)
        if probe.returncode:
            raise unittest.SkipTest("GIO Python bindings are not installed")

    def check_registration(self, custom_data_home=False):
        with tempfile.TemporaryDirectory() as temp:
            home = Path(temp)
            (home / ".config").mkdir()
            data = home / ("custom-data" if custom_data_home else ".local/share")
            env = {**os.environ, "HOME": str(home), "XDG_DATA_HOME": str(data),
                   "XDG_CONFIG_HOME": str(home / ".config"),
                   "XDG_CURRENT_DESKTOP": "Generic", "DESKTOP_SESSION": ""}
            install = Path(__file__).with_name("install.py")
            subprocess.run([self.python, str(install)], env=env, capture_output=True, check=True)
            probe = """
import json
from gi.repository import Gio
kind='x-scheme-handler/dagu-agent'
app=Gio.AppInfo.get_default_for_uri_scheme('dagu-agent')
print(json.dumps({'default': app.get_id() if app else None,
 'uris': app.supports_uris() if app else False,
 'registered': [a.get_id() for a in Gio.AppInfo.get_all_for_type(kind)]}))
"""
            result = subprocess.run([self.python, "-c", probe], env=env, capture_output=True, text=True, check=True)
            state = json.loads(result.stdout)
            self.assertEqual(state["default"], "dagu-agent-session.desktop")
            self.assertTrue(state["uris"])
            self.assertIn("dagu-agent-session.desktop", state["registered"],
                          "The system application chooser must discover the URI handler")
            self.assertTrue((data / "applications/dagu-agent-session.desktop").exists())

    def test_system_chooser_discovers_installed_handler(self):
        self.check_registration()

    def test_respects_xdg_data_home(self):
        self.check_registration(custom_data_home=True)


if __name__ == "__main__":
    unittest.main()
