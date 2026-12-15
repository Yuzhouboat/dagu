"""Compare the API with persisted run IDs and session metadata in a small snapshot."""
import json
import sys
from pathlib import Path
from urllib.request import urlopen
from urllib.parse import quote

runs = sessions = 0
for path in Path(sys.argv[1], "data/dag-runs").rglob("status.jsonl"):
    record = json.loads(path.read_text().splitlines()[-1])
    name, run = [quote(record[key], safe="") for key in ("name", "dagRunId")]
    with urlopen(f"http://127.0.0.1:{int(sys.argv[2])}/api/v1/dag-runs/{name}/{run}", timeout=5) as response:
        actual = json.load(response)["dagRunDetails"]
    assert actual["dagRunId"] == record["dagRunId"]
    runs += 1
    for node in record.get("nodes") or []:
        if node.get("sessionId"):
            assert any(n.get("sessionId") == node["sessionId"] and
                       (not node.get("sessionProvider") or n.get("sessionProvider") == node["sessionProvider"])
                       for n in actual["nodes"]), run
            sessions += 1
assert runs and sessions
print(f"Verified {runs} historical attempts and {sessions} session references")
if "--fixture" in sys.argv:
    assert {(n.get("sessionProvider"), n.get("sessionId")) for n in actual["nodes"]} == {
        ("codex", "11111111-1111-4111-8111-111111111111"),
        ("claude", "22222222-2222-4222-8222-222222222222"),
    }
