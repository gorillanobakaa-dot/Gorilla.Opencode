package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opencode-ai/opencode/internal/dispatch"
)

var (
	dispTitle, dispCwd, dispModel string
	dispOrder, dispOut            []string
	dispRun                       bool
)

// G14.49: the Zero seat (Antigravity or any agent) hands a brief to a worker.
var dispatchCmd = &cobra.Command{
	Use:   "dispatch BRIEF.md",
	Short: "Hand a written brief to a worker on the first provider that still has credit",
	Long: `Picks the first provider in the order (default: claude, codex, kiro,
gorilla-opencode) that is not in --out (out of credit), and prints the one
'fieldkit task start' command that starts it. Add --run to start it now.
When credits move to another provider, run it again with that one in --out.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		p, err := dispatch.Choose(dispatch.Request{Brief: args[0], Title: dispTitle, Cwd: dispCwd,
			Order: dispOrder, Exhausted: dispOut, Model: dispModel})
		if err != nil {
			return err
		}
		for _, s := range p.Skipped {
			fmt.Println("skipped", s)
		}
		fmt.Println("worker:", p.Agent)
		fmt.Println(strings.Join(p.Argv, " "))
		if !dispRun {
			return nil
		}
		c := exec.Command(p.Argv[0], p.Argv[1:]...)
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		return c.Run()
	},
}

func init() {
	f := dispatchCmd.Flags()
	f.StringVar(&dispTitle, "title", "", "plain title of the job (required)")
	f.StringVar(&dispCwd, "cwd", "", "folder or worktree for the worker")
	f.StringVar(&dispModel, "model", "", "model, passed through")
	f.StringSliceVar(&dispOrder, "order", nil, "providers to try, first wins")
	f.StringSliceVar(&dispOut, "out", nil, "providers with no credit left")
	f.BoolVar(&dispRun, "run", false, "start the worker now")
	rootCmd.AddCommand(dispatchCmd)
}
