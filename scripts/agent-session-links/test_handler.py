import importlib.util
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location("handler", Path(__file__).with_name("handler.py"))
handler = importlib.util.module_from_spec(spec)
spec.loader.exec_module(handler)
SESSION = "11111111-1111-4111-8111-111111111111"


class AgentLinkTests(unittest.TestCase):
    def test_rejects_unsupported_providers_and_injection(self):
        for suffix in [f"gemini/{SESSION}", f"codex/{SESSION};whoami", "codex/--help",
                       f"claude/{SESSION}?cwd=/tmp", f"claude/{SESSION}/../../other"]:
            with self.subTest(suffix=suffix), self.assertRaises(ValueError):
                handler.session_command("dagu-agent://resume/" + suffix)

    def test_codex_uses_verified_metadata(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            records = root / "sessions/2026/12/13"
            records.mkdir(parents=True)
            (records / f"rollout-demo-{SESSION}.jsonl").write_text(json.dumps({
                "type": "session_meta", "payload": {"id": SESSION, "cwd": temp}
            }) + "\n")
            with patch.object(handler.shutil, "which", return_value="/usr/bin/codex"):
                command, cwd = handler.session_command(f"dagu-agent://resume/codex/{SESSION}", codex_home=root)
            self.assertEqual(command, ["/usr/bin/codex", "resume", SESSION])
            self.assertEqual(cwd, temp)

    def test_claude_skips_non_message_records_and_verifies_session(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            records = root / "projects/test"
            records.mkdir(parents=True)
            record = records / f"{SESSION}.jsonl"
            record.write_text('{}\n' + json.dumps({"sessionId": SESSION, "cwd": temp}) + '\n')
            with patch.object(handler.shutil, "which", return_value="/usr/bin/claude"):
                command, cwd = handler.session_command(f"dagu-agent://resume/claude/{SESSION}", claude_home=root)
            self.assertEqual(command, ["/usr/bin/claude", "--resume", SESSION])
            self.assertEqual(cwd, temp)
            record.write_text(json.dumps({"sessionId": "another-session", "cwd": temp}) + '\n')
            with self.assertRaises(ValueError):
                handler.session_command(f"dagu-agent://resume/claude/{SESSION}", claude_home=root)

    def test_launcher_exits_without_waiting_for_the_terminal(self):
        with patch.object(handler.sys, "argv", ["handler", "dagu-agent://resume/codex/" + SESSION]), \
             patch.object(handler, "session_command", return_value=(["codex", "resume", SESSION], "/tmp")), \
             patch.object(handler, "terminal_command", return_value=["terminal", "codex", "resume", SESSION]), \
             patch.object(handler.subprocess, "Popen") as launch:
            self.assertEqual(handler.main(), 0)
            launch.assert_called_once()
            self.assertTrue(launch.call_args.kwargs["start_new_session"])


if __name__ == "__main__":
    unittest.main()
