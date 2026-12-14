package cmd

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/opencode-ai/opencode/internal/analytics"
	"github.com/opencode-ai/opencode/internal/dataroot"
)

// G14.55: mine failed GitHub runs into clusters; only NEW ones are reported.
var analyticsCmd = &cobra.Command{
	Use:   "analytics",
	Short: "Mine failed GitHub runs of your repos; show only NEW failure clusters",
	Long: `Reads failed workflow runs of the repos in the rules file, sorts them with
plain rules (no model), groups them, and prints only clusters not seen before.
Paced API calls with an ETag cache. Rules: --rules FILE (default: built in).`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		rf, _ := cmd.Flags().GetString("rules")
		cfg, err := analytics.LoadConfig(rf)
		if err != nil {
			return err
		}
		sp := filepath.Join(dataroot.State(), "analytics.json")
		st := analytics.LoadState(sp)
		tok := os.Getenv("GH_TOKEN")
		if tok == "" {
			if b, err := exec.Command("gh", "auth", "token").Output(); err == nil {
				tok = strings.TrimSpace(string(b))
			}
		}
		c := &analytics.Client{HTTP: &http.Client{Timeout: 30 * time.Second}, Base: "https://api.github.com", Token: tok, Pace: 500 * time.Millisecond, State: &st}
		var all []analytics.Failure
		for _, r := range cfg.Repos {
			fs, err := c.FailedRuns(r)
			if err != nil {
				fmt.Fprintln(os.Stderr, "skip", r+":", err)
				continue
			}
			all = append(all, fs...)
		}
		fresh := st.NewClusters(analytics.Group(cfg.Rules, all))
		if len(fresh) == 0 {
			fmt.Println("no new failure clusters")
		}
		for _, k := range fresh {
			fmt.Printf("NEW %-10s x%-3d %s  [%s] e.g. %s\n", k.Class, k.Count, k.Repo, k.Workflow, k.Example)
		}
		return st.Save(sp)
	},
}

func init() {
	analyticsCmd.Flags().String("rules", "", "rules file (repos and class rules)")
	rootCmd.AddCommand(analyticsCmd)
}
