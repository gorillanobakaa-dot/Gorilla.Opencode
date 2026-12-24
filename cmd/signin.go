package cmd

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/opencode-ai/opencode/internal/agentscan"
	"github.com/opencode-ai/opencode/internal/dataroot"
	"github.com/opencode-ai/opencode/internal/signin"
)

var signinLang string

// G14.67: free-account sign-in screen for any installed coding agent.
var signinCmd = &cobra.Command{
	Use:   "signin",
	Short: "Switch any installed coding agent to a free account (English; other languages by number)",
	Long: `Lists the coding agents on this computer and the two lines that move each
one to a free account. English by default; pick another language with
--lang NUMBER (` + signin.Menu() + `).
In a terminal, type an agent's number to open its sign-in here.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if signinLang == "" {
			signinLang = signin.Default()
		}
		file := filepath.Join(dataroot.State(), "agent-profile.json")
		pr, err := agentscan.Load(file, false, agentscan.SystemProbe(), time.Now())
		if err != nil {
			return err
		}
		fmt.Println(signin.Menu())
		fmt.Print("\n", signin.Render(pr, signinLang))
		fi, _ := os.Stdin.Stat()
		if len(pr.Present) == 0 || fi == nil || fi.Mode()&os.ModeCharDevice == 0 {
			return nil
		}
		all, _ := signin.Languages()
		w, ok := all[signinLang]
		if !ok {
			w = all["1"]
		}
		fmt.Print("\n", w.Pick, ": ")
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		n, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			return nil
		}
		f, ok := signin.Pick(pr, n)
		if !ok {
			return nil
		}
		parts := strings.Fields(f.Login)
		c := exec.Command(parts[0], parts[1:]...)
		c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
		return c.Run()
	},
}

func init() {
	signinCmd.Flags().StringVar(&signinLang, "lang", "", "language number (default: the one chosen in Fieldkit, else 1 = English)")
	rootCmd.AddCommand(signinCmd)
}
