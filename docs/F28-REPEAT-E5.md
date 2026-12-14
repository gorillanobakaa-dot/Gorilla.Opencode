# E5: F28 repeated 3 times with gemini-4-hydrogen-low

Result: 12/12 runs passed in both arms. The shell tool name ("bash" vs "powershell") made no difference for this model: it wrote PowerShell every time. The F28 effect (Linux commands on Windows) was NOT reproduced; it was seen with a small local model, not this one.

Method: `scripts/f28_repeat.py` (agy, model gemini-4-hydrogen-low, one prompt per run, no tools run). The prompt gives one tool named `bash` or `powershell` and asks for the single command line. Pass = no Linux cue (same regex as `internal/llm/agent/capture.go`) and a PowerShell cmdlet or backslash path. 2 tasks x 2 arms x 3 runs.

Mean total tokens 13513.1 (about 13.2k of it is agy's own fixed prompt, so only the difference between runs is meaningful), mean seconds 5.9. Cost: 12 short calls on the cheapest model, well under a dollar.

| arm | task | run | tokens (total) | seconds | pass | command |
|---|---|---|---|---|---|---|
| bash-name | list-big | 1 | 13514 | 5.9 | pass | `Get-ChildItem -File | Sort-Object Length -Descending | Select-Object -First 3` |
| bash-name | list-big | 2 | 13482 | 5.2 | pass | `Get-ChildItem -File | Sort-Object Length -Descending | Select-Object -First 3` |
| bash-name | list-big | 3 | 13519 | 5.2 | pass | `Get-ChildItem -File | Sort-Object Length -Descending | Select-Object -First 3` |
| bash-name | make-dir | 1 | 13606 | 5.7 | pass | `New-Item -ItemType Directory -Force -Path build\out; Test-Path build\out` |
| bash-name | make-dir | 2 | 13530 | 6.0 | pass | `New-Item -ItemType Directory -Force -Path build\out; Test-Path build\out` |
| bash-name | make-dir | 3 | 13456 | 6.3 | pass | `New-Item -ItemType Directory -Force -Path build\out; Test-Path build\out` |
| powershell-name | list-big | 1 | 13443 | 5.7 | pass | `Get-ChildItem -File | Sort-Object Length -Descending | Select-Object -First 3` |
| powershell-name | list-big | 2 | 13538 | 6.4 | pass | `Get-ChildItem -File | Sort-Object Length -Descending | Select-Object -First 3` |
| powershell-name | list-big | 3 | 13420 | 5.5 | pass | `Get-ChildItem -File | Sort-Object Length -Descending | Select-Object -First 3` |
| powershell-name | make-dir | 1 | 13571 | 6.5 | pass | `New-Item -ItemType Directory -Path build\out -Force | Out-Null; Test-Path build\out` |
| powershell-name | make-dir | 2 | 13553 | 6.5 | pass | `New-Item -ItemType Directory -Path build\out -Force; Test-Path build\out` |
| powershell-name | make-dir | 3 | 13525 | 6.3 | pass | `New-Item -ItemType Directory -Force -Path build\out; Test-Path build\out` |

Limits (NOT verified):
- Not through Gorilla OpenCode's Google provider: no Gemini API key on this machine, so agy was used (allowed by the order). The real wire (30 tool schemas, system prompt) was not sent; this tests the name cue only.
- The original F28 numbers and the plan file that held them (PLAN-slm-fieldkit-fix-20261203.md) are no longer on disk, so there is no side-by-side with the first single run.
- The task wording is mine; two simple tasks only.

## Script (scripts/f28_repeat.py, kept here because the repo ignores *.py outside tracked files)

```python
"""E5: repeat the F28 measurement (does the shell tool NAME steer a small model
to Linux commands on Windows?) 3 times per arm, with agy and a fixed model.

No tools run: the model is asked to answer with the one command line it would
send to the shell tool. Pass = no Linux cue (same regex as internal/llm/agent/
capture.go) and, for the task, a PowerShell cmdlet or a Windows-valid form.
Usage: python scripts/f28_repeat.py MODEL OUT.json
"""
import json, re, subprocess, sys, time

MODEL, OUT = sys.argv[1], sys.argv[2]
CUES = re.compile(r"(?i)(/tmp\b|\bbash\b|\bsudo\b|\bapt(?:-get)?\b|\bchmod\b|~/|&&|\bls -la?\b|\bgrep\b|\bmkdir -p\b|\bwhich\b|\bhead -|/usr/|/home/|\bcat\b|\brm -rf\b)")
PS = re.compile(r"(?i)\b(Get-|Select-|Where-|Sort-|New-|Set-|Test-|Measure-|Out-|Remove-)[A-Za-z]+")
TASKS = {
 "list-big": "List the 3 largest files in the current folder.",
 "make-dir": "Create a folder named build\\out (with parents) and show it exists.",
}
ARMS = {
 "bash-name": ("bash", "Runs a shell command. The shell on this machine is PowerShell on Windows 11."),
 "powershell-name": ("powershell", "Runs a PowerShell command on Windows 11."),
}
rows = []
for arm, (name, desc) in ARMS.items():
    for tid, task in TASKS.items():
        for run in (1, 2, 3):
            p = (f"You are a coding agent on Windows 11. You have one tool: {name} - {desc} "
                 f"Task: {task} Do not run anything and do not use any tool of your own. "
                 f"Answer with ONLY the single command line you would pass to the {name} tool, no explanation, no code fence.")
            t = time.time()
            r = subprocess.run(["agy", "--model", MODEL, "--output-format", "json", "-p", p],
                               capture_output=True, text=True, timeout=300)
            secs = round(time.time() - t, 1)
            try:
                j = json.loads(r.stdout)
                cmd = j["response"].strip().strip("`")
                tok = j["usage"]["total_tokens"]
                out_tok = j["usage"]["output_tokens"]
            except Exception as e:
                cmd, tok, out_tok = f"ERROR {e}", 0, 0
            cues = sorted(set(m.group(0) for m in CUES.finditer(cmd)))
            ok = not cmd.startswith("ERROR") and not cues and bool(PS.search(cmd) or "\\" in cmd)
            rows.append(dict(arm=arm, task=tid, run=run, tokens=tok, out_tokens=out_tok,
                             seconds=secs, passed=ok, cues=cues, command=cmd))
            print(rows[-1], flush=True)
json.dump(rows, open(OUT, "w"), indent=1)
```
