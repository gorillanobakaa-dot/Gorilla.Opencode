# The arsenal tool

## Plain explanation
**Problem.** `/arsenal` shows you which helper programs this computer has. The model never saw that list, so it could say
"I cannot read images" while the program that reads images was installed.

**Analogy.** A workshop where only the owner has the list of tools on the wall; now the helper can read the wall too. The
technical name is *tool discovery*.

**What it protects against.** Wrong "I cannot do that" answers, and the model guessing install commands.

**Limits.** It installs nothing. It only says what is here, what is missing, and which command would add it. The list is
the one built into the program; a program not in that list is not seen.

## For developers
Tool `arsenal` (`list`, `need`, `offer`) in `internal/llm/tools/arsenal.go`, reading `internal/arsenal`'s manifest, the
same one the dialog reads. It is deferred (one catalogue line until searched), switchable in `/context`
(`tool.arsenal`), and named by one line in the system prompt.
