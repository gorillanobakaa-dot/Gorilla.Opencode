#!/usr/bin/env python3
"""Every workflow reads the installer checklist from ONE fixed Fieldkit commit.

Lesson 0.1.189: installers-proof.yml read the checklist from a Fieldkit branch and release-candidate.yml from an
older commit, so both proofs went green while the release door (current Fieldkit) refused the release for an item
neither proof had checked (no_shadow_copy). A branch moves; two pins drift. This fails the pull request instead.

Usage: checklist_pins_agree.py [REPO]       exit 0 one 40-hex pin everywhere, 3 otherwise
       checklist_pins_agree.py --self-test  exit 0 when the check catches a branch pin and two different pins
"""
import re
import sys
import tempfile
from pathlib import Path

REPO = "gorillanobakaa-dot/Gorilla.Fieldkit"
REF = re.compile(r"^\s*(?:ref|FIELDKIT_CHECKLIST_REF)\s*:\s*['\"]?([^\s'\"#]+)", re.M)


def pins(repo: Path) -> dict:
    """-> {workflow file: [ref, ...]} for each workflow that checks out Gorilla.Fieldkit."""
    out = {}
    for wf in sorted((repo / ".github" / "workflows").glob("*.y*ml")):
        text = wf.read_text(encoding="utf-8")
        if f"repository: {REPO}" not in text:          # an actions/checkout of Fieldkit (the checklist)
            continue
        refs = [r for r in REF.findall(text) if not r.startswith("${{")]
        out[wf.name] = refs
    return out


def problems(repo: Path) -> list:
    found = pins(repo)
    bad = [f"{name}: Gorilla.Fieldkit checked out with no fixed ref" for name, refs in found.items() if not refs]
    bad += [f"{name}: '{r}' is not a 40-hex commit (a branch moves)" for name, refs in found.items() for r in refs
            if not re.fullmatch(r"[0-9a-f]{40}", r)]
    distinct = {r for refs in found.values() for r in refs}
    if len(distinct) > 1:
        bad.append("the workflows pin different Fieldkit commits: " + ", ".join(sorted(distinct)))
    return bad


def self_test() -> int:
    sha_a, sha_b = "a" * 40, "b" * 40
    cases = [("ref: feat/branch", True), (f"ref: {sha_a}", False), (f"ref: {sha_b}", True)]
    with tempfile.TemporaryDirectory() as t:
        wf = Path(t) / ".github" / "workflows"
        wf.mkdir(parents=True)
        (wf / "one.yml").write_text(f"repository: {REPO}\nref: {sha_a}\n", encoding="utf-8")
        for line, should_fail in cases:
            (wf / "two.yml").write_text(f"repository: {REPO}\n{line}\n", encoding="utf-8")
            if bool(problems(Path(t))) != should_fail:
                print(f"FAIL: '{line}' beside a pin of {sha_a[:7]} was {'passed' if should_fail else 'refused'}")
                return 1
    print("PASS: checklist_pins_agree catches a branch pin and two different pins")
    return 0


if __name__ == "__main__":
    if sys.argv[1:] == ["--self-test"]:
        sys.exit(self_test())
    found = problems(Path(sys.argv[1] if len(sys.argv) > 1 else "."))
    print("\n".join(found) or "PASS: every workflow reads the installer checklist from one Fieldkit commit")
    sys.exit(3 if found else 0)
