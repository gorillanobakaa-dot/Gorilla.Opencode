// GORILLA (2026-11-30): `gorilla-opencode convert` writes a file as Markdown
// with `ga md`. No model is called.
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/opencode-ai/opencode/internal/llm/tools"
)

var convertCmd = &cobra.Command{
	Use:   "convert PATH|URL...",
	Short: "Convert documents to Markdown (needs gorilla-audit)",
	Long: `Converts PDF, Word, Excel, PowerPoint, OpenDocument, EPUB, HTML, CSV,
notebooks, zip files and more to Markdown, using gorilla-audit (ga md).

Without --out the Markdown is printed. --out saves one source to a new file;
an existing file is never overwritten. No model is called.

  gorilla-opencode convert report.pdf
  gorilla-opencode convert report.docx --out report.md`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		out, _ := cmd.Flags().GetString("out")
		if out != "" && len(args) != 1 {
			return fmt.Errorf("--out takes exactly one source")
		}
		for _, source := range args {
			text, err := tools.ConvertToMarkdown(cmd.Context(), source)
			if err != nil {
				return err
			}
			if out != "" {
				return tools.WriteNewFile(out, text)
			}
			fmt.Fprint(cmd.OutOrStdout(), text)
		}
		return nil
	},
}

func init() {
	convertCmd.Flags().StringP("out", "o", "", "Save the Markdown to this new file")
	rootCmd.AddCommand(convertCmd)
}
