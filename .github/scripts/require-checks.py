"""Fails unless every item of the installer checklist for KIND is true in the FILE the install check wrote.

Usage: require-checks.py KIND CHECKS.json     (KIND: windows, deb, arch, macos)
The checklist is Fieldkit's one file (fieldkit/method/installer_checklist.yaml), checked out to .fieldkit/."""

import json
import sys
from pathlib import Path

import yaml

kind, path = sys.argv[1], Path(sys.argv[2])
wanted = [item["id"] for item in yaml.safe_load(Path(".fieldkit/fieldkit/method/installer_checklist.yaml").read_text(encoding="utf-8"))["kinds"][kind]]
found = json.loads(path.read_text(encoding="utf-8")) if path.is_file() else {}
missing = [i for i in wanted if found.get(i) is not True]
for i in wanted:
    print(("PASS " if i not in missing else "FAIL ") + i)
if missing:
    sys.exit(f"installer proof refused: not proven on disk: {', '.join(missing)}")
