#!/usr/bin/env python3
"""Every .github/... file a workflow runs must be tracked by git.

Lesson 0.1.187-0.1.188: release-inputs.yml called two scripts that `.gitignore` (*.sh) kept out of the commit. The
workflow worked on the machine that wrote it and failed on every tag, and a tag cannot be moved. This check runs on
every pull request, so such a workflow can no longer merge.

Usage: workflow_files_tracked.py [REPO]      exit 0 all tracked, 3 a named file is missing from git
       workflow_files_tracked.py --self-test exit 0 when the check catches an untracked file
"""
import re
import subprocess
import sys
import tempfile
from pathlib import Path

REF = re.compile(r"(?<![\w./-])(\.github/[\w./-]+\.(?:sh|py))\b")


def missing(repo: Path) -> list[str]:
    tracked = set(subprocess.run(["git", "-C", str(repo), "ls-files", "-z"], check=True, capture_output=True,
                                 text=True).stdout.split("\0"))
    out = []
    for wf in sorted((repo / ".github" / "workflows").glob("*.y*ml")):
        for ref in sorted(set(REF.findall(wf.read_text(encoding="utf-8")))):
            if ref not in tracked:
                out.append(f"{wf.name}: {ref} is not tracked by git (check .gitignore)")
    return out


def self_test() -> int:
    with tempfile.TemporaryDirectory() as t:
        r = Path(t)
        subprocess.run(["git", "init", "-q", t], check=True)
        (r / ".github" / "workflows").mkdir(parents=True)
        (r / ".github" / "scripts").mkdir()
        (r / ".github" / "workflows" / "w.yml").write_text("run: bash .github/scripts/a.sh\n", encoding="utf-8")
        (r / ".github" / "scripts" / "a.sh").write_text("true\n", encoding="utf-8")
        if not missing(r):
            print("FAIL: an untracked script was not reported")
            return 1
        subprocess.run(["git", "-C", t, "add", "-A"], check=True)
        if missing(r):
            print("FAIL: a tracked script was reported")
            return 1
    print("PASS: workflow_files_tracked catches an untracked script")
    return 0


if __name__ == "__main__":
    if sys.argv[1:] == ["--self-test"]:
        sys.exit(self_test())
    found = missing(Path(sys.argv[1] if len(sys.argv) > 1 else "."))
    print("\n".join(found) or "PASS: every .github file a workflow runs is tracked")
    sys.exit(3 if found else 0)
