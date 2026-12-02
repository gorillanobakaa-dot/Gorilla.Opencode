# In plain language

## What changed

1. The program no longer asks for approval by default. It refuses the dangerous things instead.
2. All your data now lives in one folder, `~/.gorilla-opencode`. It is copied, not moved.
3. Less text goes to the model each turn: most tools are loaded only when needed and the built-in instructions are shorter.
4. New sessions start at low effort, and background helper jobs use a cheaper model.
5. Scanned PDF files can now be read. The text is recognized on your computer.
6. New `gorilla-opencode convert` command: turns documents into Markdown text. It needs the `ga` helper tool to be installed.
7. Local models: the program asks for a larger memory window (64k) and notices which window is really loaded.
8. The screen is easier to follow: space between blocks and a colored label on each one. Pasting and typing while the AI works behave better.
9. You can choose how long the built-in instructions are (full, compact, minimal) in `/context`.
10. A command that failed is now shown as failed in exported conversations.

## Should you download it?

Yes. If you rely on being asked before every action, change the permission mode after installing.
