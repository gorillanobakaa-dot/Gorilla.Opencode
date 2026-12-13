# Spending limits in /work (dual-track documentation)

Added 2026-12-13 (plan G2.4). The same facts twice: plain language, then technical.

# Track one: plain language

`/work economy` only stops the AI from starting helpers. It does not make the AI cheaper in any other way, and now it says so.

Three limits do save money. Each is off until you switch it on:

- `/work tokens 200000`: one request from you may use at most this much. Think of a fuel cap per trip. When it is reached the work stops, nothing is lost, and "continue" goes on.
- `/work budget 5`: this conversation stops when it has cost 5 dollars. It only counts calls whose price is known.
- `/work reader cheap`: helpers that only read use the cheapest priced model of the same company.

`/work` also warns you when the AI is set to think hard, which costs the most. `0` or `off` removes a limit.

Limits of this: a limit is checked between steps, so the last step can go a little over. Models with no published price are never picked as the cheap reader.

# Track two: technical

Stored in `work_limits.json` in the config folder (`internal/config/worklimits.go`). `workLimitStop` (`internal/llm/agent/worklimits_gate.go`) runs for coder turns before the first request and after each tool step: `Session.Cost` against the budget, and the growth of cumulative prompt plus completion tokens against the ceiling. A stop finishes the assistant message with the reason, so no tool call is left without its result. The cheap reader is chosen by `config.CheapestReader` from the fetched price table (same provider, price above zero and below the coder's) and applies only to `agent` tool explore helpers.
