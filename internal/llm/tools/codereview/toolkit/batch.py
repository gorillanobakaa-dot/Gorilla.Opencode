"""One call for many files, and one hidden console for everything this run starts (2026-12-07: a review of a large
repository started one process per file and opened about 410 terminal windows).

Jobs stay one per file, so logs, findings and coverage are as before; only the running is grouped. Whenever a grouped
run cannot be read file by file (a crash, a timeout, a line nobody owns), its files are run one at a time, so one
broken file never hides the others."""
import json
import os
import re
import shutil
import subprocess
import sys

# Tools that take several files and whose findings stay the same: each names the file it is about.
LINE_TOOLS = {"flake8", "shellcheck", "pylint"}
JSON_TOOLS = {"brace-parity", "template-lookup", "unified-build", "kernel-locks"}
BLOCK_TOOLS = {"bandit", "bandit-deep"}
# These two compare files with each other; a run of one file can never report them.
EXTRA_ARGS = {"pylint": ["--disable=duplicate-code,cyclic-import"]}

LIMIT = 30000        # CreateProcess takes 32,767 characters
SHIM_LIMIT = 8000    # a .cmd or .bat goes through cmd.exe, which takes 8,191

_HOLDER = None


def ensure_console() -> None:
    """Windows: a process with no console gives every console child a window of its own. Make one hidden console,
    once; children inherit it. A process that has a console keeps it."""
    global _HOLDER
    if sys.platform != "win32" or _HOLDER is not None:
        return
    import ctypes
    kernel = ctypes.windll.kernel32
    if kernel.GetConsoleCP() != 0:
        return
    # It only holds the console; its input is our pipe, so it ends when we do.
    _HOLDER = subprocess.Popen(["cmd.exe", "/d", "/q", "/k"], stdin=subprocess.PIPE, stdout=subprocess.DEVNULL,
                               stderr=subprocess.DEVNULL, creationflags=subprocess.CREATE_NO_WINDOW)
    for _ in range(500):
        if kernel.AttachConsole(_HOLDER.pid):
            return
        if _HOLDER.poll() is not None:
            return
        kernel.Sleep(10)


def can_group(job) -> bool:
    return job.tool_id in LINE_TOOLS | JSON_TOOLS | BLOCK_TOOLS and len(job.argv) > 1


def _length(arg: str) -> int:
    return len(subprocess.list2cmdline([arg])) + 1


def plan(jobs, limit: int = 0):
    """Lists of jobs, each list one command. A job that cannot be grouped is a list of one."""
    groups, open_groups = [], {}
    for job in jobs:
        if not can_group(job):
            groups.append([job])
            continue
        prefix = tuple(job.argv[:-1])
        size = _length(job.argv[-1])
        room = limit
        if not room:
            exe = (shutil.which(job.argv[0]) or "").lower()
            room = SHIM_LIMIT if exe.endswith((".cmd", ".bat")) else LIMIT
        key = (job.tool_id, job.cwd, prefix)
        entry = open_groups.get(key)
        if entry is None or entry[1] + size > room:
            entry = [[], sum(_length(a) for a in prefix) + 200]
            open_groups[key] = entry
            groups.append(entry[0])
        entry[0].append(job)
        entry[1] += size
    return groups


def _key(path: str, cwd: str) -> str:
    return os.path.normcase(os.path.abspath(os.path.join(cwd or ".", path)))


def _split_lines(text, index, cwd):
    bodies = {}
    for line in text.splitlines():
        if not line.strip() or line.startswith(("*************", "-----")) or line.startswith("Your code has been"):
            continue
        found = re.match(r"^(.+?):(\d+):", line)
        owner = index.get(_key(found.group(1), cwd)) if found else None
        if owner is None:
            return None
        bodies.setdefault(owner, []).append(line)
    return {n: "\n".join(lines) + "\n" for n, lines in bodies.items()}, set()


def _split_json(text, index, cwd):
    start = text.find("{")
    try:
        data = json.loads(text[start:]) if start >= 0 else None
        rows = data["findings"]
        found = {}
        for row in rows:
            found.setdefault(index[_key(row["file"], cwd)], []).append(row)
    except (ValueError, TypeError, KeyError):
        return None
    alone = {n: json.dumps({"schema": data.get("schema"), "findings": found.get(n, [])}, indent=2) + "\n"
             for n in index.values()}
    return alone, set()


def _split_blocks(text, index, cwd):
    """bandit's text report: one block per issue, with its `Location:` line; skipped files are listed by name."""
    bodies, again = {}, set()
    for block in re.split(r"(?m)^(?=>> Issue:)", text)[1:]:
        found = re.search(r"(?m)^\s*Location:\s*(.+?):(\d+)(?::\d+)?\s*$", block)
        owner = index.get(_key(found.group(1), cwd)) if found else None
        if owner is None:
            return None
        block = re.split(r"(?m)^(?:Code scanned:|Files skipped)", block)[0]
        bodies[owner] = bodies.get(owner, "") + block
    skipped = re.search(r"(?ms)^Files skipped \((\d+)\):\s*\n(.*)", text)
    if skipped:
        for line in skipped.group(2).splitlines()[:int(skipped.group(1))]:
            owner = index.get(_key(line.strip().rsplit(" (", 1)[0], cwd))
            if owner is None:
                return None
            again.add(owner)
    return bodies, again


def split(tool_id, returncode, text, paths, cwd):
    """(output of each file, files to run alone) from one grouped run; None: run every file alone."""
    if returncode in (124, 127) or returncode < 0 or "Traceback (most recent call last)" in text:
        return None
    index = {_key(p, cwd): n for n, p in enumerate(paths)}
    reader = _split_json if tool_id in JSON_TOOLS else _split_blocks if tool_id in BLOCK_TOOLS else _split_lines
    out = reader(text, index, cwd)
    if out is None:
        return None
    bodies, again = out
    if returncode != 0 and not bodies and not again:
        return None  # it failed and said nothing about any file
    return bodies, again
