package cmd

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/opencode-ai/opencode/internal/agentscan"
	"github.com/opencode-ai/opencode/internal/dataroot"
)

var agentsRefresh bool

// G14.68: which coding agents are on this computer, recorded once.
var agentsCmd = &cobra.Command{
	Use:   "agents",
	Short: "List the coding agents installed on this computer (scanned once, saved)",
	Long: `Shows which coding agents are present (Claude Code, Codex, agy, Antigravity,
Kiro, IBM Bob, Copilot, Qwen, Gorilla OpenCode and others from a data file).
The first run scans and saves the answer; use --refresh to scan again.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		file := filepath.Join(dataroot.State(), "agent-profile.json")
		pr, err := agentscan.Load(file, agentsRefresh, agentscan.SystemProbe(), time.Now())
		if err != nil {
			return err
		}
		if len(pr.Present) == 0 {
			fmt.Println("no coding agent found")
		}
		for _, f := range pr.Present {
			where := f.Path
			if where == "" {
				where = f.Dir
			}
			fmt.Printf("%-18s %s\n", f.Name, where)
		}
		fmt.Println("saved:", file)
		return nil
	},
}

func init() {
	agentsCmd.Flags().BoolVar(&agentsRefresh, "refresh", false, "scan again")
	rootCmd.AddCommand(agentsCmd)
}
