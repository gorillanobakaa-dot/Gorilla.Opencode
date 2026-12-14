package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/opencode-ai/opencode/internal/ggufcheck"
)

var ggufBandwidth float64

// G14.23: look inside a GGUF file before loading it.
var ggufCmd = &cobra.Command{
	Use:   "gguf FILE",
	Short: "Say whether a GGUF model is dense or MoE and how fast it can be, before loading it",
	Long: `Reads only the header of a .gguf file. Says whether the model is dense (every
word reads the whole model, slow on a CPU) or MoE (only a few experts are read,
much faster), how much memory each word reads, and the speed limit that gives.
Add --bandwidth GB/s (your memory speed) for a speed in words per second.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		info, err := ggufcheck.Read(args[0])
		if err != nil {
			return err
		}
		fmt.Print(info.Report(ggufBandwidth))
		return nil
	},
}

func init() {
	ggufCmd.Flags().Float64Var(&ggufBandwidth, "bandwidth", 0, "memory speed in GB/s, to show a speed limit")
	rootCmd.AddCommand(ggufCmd)
}
