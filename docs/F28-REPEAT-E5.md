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
