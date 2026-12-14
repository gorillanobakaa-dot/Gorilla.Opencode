// Command knownanswer prints the problem-only prompt of the known-answer
// benchmark (Firefox patch 047, G14.25) and judges a model's diff against it.
//
//	knownanswer prompt            the text to give the model
//	knownanswer judge DIFF|-      which entry points the diff touched
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/opencode-ai/opencode/internal/knownanswer"
)

func main() {
	if len(os.Args) >= 2 && os.Args[1] == "prompt" {
		fmt.Println(knownanswer.Prompt)
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "judge" {
		var data []byte
		var err error
		if os.Args[2] == "-" {
			data, err = io.ReadAll(os.Stdin)
		} else {
			data, err = os.ReadFile(os.Args[2])
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "cannot read the diff:", err)
			os.Exit(2)
		}
		fmt.Print(knownanswer.Judge(string(data)).String())
		return
	}
	fmt.Fprintln(os.Stderr, "usage: knownanswer prompt | knownanswer judge DIFF|-")
	os.Exit(2)
}
