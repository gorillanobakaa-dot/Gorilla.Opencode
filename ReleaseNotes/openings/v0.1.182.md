## What this is

Gorilla OpenCode 0.1.182 shows how fast the AI is working, live, on a bright bar of its own above the footer.
It reads, in plain words: `Writing speed: 92 tokens/s | Reading speed: 1,200 tokens/s | First word after 8.4 s | AI memory used: 18.5K of 1M (2%)`. When nothing runs it reads `Writing speed: 0 tokens/s`.
It works with every provider: Antigravity, Gemini, ChatGPT, Anthropic, OpenRouter and the rest.

Gorilla OpenCode for Mac works on macOS 10.13 High Sierra up to macOS 26 Tahoe on Intel Macs, and up to macOS 27 on Apple-chip Macs (M1 and later, through Rosetta 2). Tested on 10.13.6.

## Should you download it

Yes. Download it. Update from 0.1.180; uninstall nothing first, the installer replaces it.

## Why this matters

In 0.1.180 the speed meter stayed empty with most providers, so you could not tell a slow model from a stuck one.
Now the figure moves while the AI writes, updates once a second without flashing, stays on screen during a tool call, and turns exact when the reply ends. 0.1.181 was built but never published: its line was faint, said TPS and disagreed with the red status bar.

## Screenshots

These pictures show 0.1.180, taken the day before this release. A picture of the new speed bar follows when 0.1.182 is installed.

[![The agent running two commands live, with its step list and the token line at the bottom](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.182/docs/screenshots/gallery/v0180-agent-tool-calls-live.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.182/docs/screenshots/gallery/v0180-agent-tool-calls-live.png)

[![The finished answer with the commands it ran and the first-word time](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.182/docs/screenshots/gallery/v0180-agent-answer-with-tools.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.182/docs/screenshots/gallery/v0180-agent-answer-with-tools.png)

[![The /usage panel: weekly and five-hour limits, in bananas](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.182/docs/screenshots/gallery/v0180-usage-quota-bars.png)](https://raw.githubusercontent.com/gorillanobakaa-dot/Gorilla.Opencode/v0.1.182/docs/screenshots/gallery/v0180-usage-quota-bars.png)
