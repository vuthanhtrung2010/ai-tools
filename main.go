package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

type Notebook struct {
	Cells []Cell `json:"cells"`
}

type Cell struct {
	CellType string   `json:"cell_type"`
	Source   []string `json:"source"`
}

func main() {
	var rootCmd = &cobra.Command{
		Use:   "ai-tooling",
		Short: "Read .ipynb and print cells",
	}

	var readCmd = &cobra.Command{
		Use:   "read <file.ipynb>",
		Short: "Parse notebook",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			filePath := args[0]

			data, err := os.ReadFile(filePath)
			if err != nil {
				fmt.Println("Error:", err)
				return
			}

			var nb Notebook
			if err := json.Unmarshal(data, &nb); err != nil {
				fmt.Println("Error:", err)
				return
			}

			for i, cell := range nb.Cells {
				fmt.Printf("Cell %d:\n", i+1)

				lang := "txt"
				if cell.CellType == "code" {
					lang = "py"
				} else if cell.CellType == "markdown" {
					lang = "md"
				}

				fmt.Printf("```%s\n", lang)
				fmt.Print(strings.Join(cell.Source, ""))
				fmt.Println("\n```")
				fmt.Println()
			}
		},
	}

	rootCmd.AddCommand(readCmd)
	rootCmd.Execute()
}
