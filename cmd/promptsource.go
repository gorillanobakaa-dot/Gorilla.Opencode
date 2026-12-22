package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// resolvePrompt returns the text of the prompt for a non-interactive run.
//
// P148: the prompt used to arrive through the command line only, and Windows
// caps a command line at 32,767 characters, so a long brief could not be given.
// `-p -` reads the prompt from standard input; `--prompt-file FILE` reads it
// from a file. Both a flag value and a file are plain UTF-8 text; a leading
// byte order mark is dropped.
func resolvePrompt(prompt, promptFile string, stdin io.Reader) (string, error) {
	if promptFile != "" {
		if prompt != "" {
			return "", fmt.Errorf("give the prompt once: use -p or --prompt-file, not both")
		}
		b, err := os.ReadFile(promptFile)
		if err != nil {
			return "", fmt.Errorf("cannot read the prompt file %s: %w", promptFile, err)
		}
		return cleanPrompt(string(b), "the prompt file "+promptFile)
	}
	if prompt == "-" {
		b, err := io.ReadAll(stdin)
		if err != nil {
			return "", fmt.Errorf("cannot read the prompt from standard input: %w", err)
		}
		return cleanPrompt(string(b), "standard input")
	}
	return prompt, nil
}

func cleanPrompt(s, from string) (string, error) {
	s = strings.TrimPrefix(s, "\ufeff")
	if strings.TrimSpace(s) == "" {
		return "", fmt.Errorf("the prompt from %s is empty", from)
	}
	return s, nil
}
