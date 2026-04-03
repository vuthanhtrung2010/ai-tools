package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

type Notebook struct {
	Cells    []Cell   `json:"cells"`
	Metadata Metadata `json:"metadata"`
}

type Metadata struct {
	Kernelspec struct {
		Language string `json:"language"`
	} `json:"kernelspec"`
}

type Cell struct {
	CellType string   `json:"cell_type"`
	Source   []string `json:"source"`
	Outputs  []Output `json:"outputs"`
}

type Output struct {
	OutputType string         `json:"output_type"`
	Text       any            `json:"text"`
	Data       map[string]any `json:"data"`
}

var imageDir = "images"

func main() {
	var rootCmd = &cobra.Command{
		Use:   "ai-tooling",
		Short: "Read .ipynb and print cells",
	}

	var readCmd = &cobra.Command{
		Use:   "read <file.ipynb>",
		Short: "Print notebook cells",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			nb := loadNotebook(args[0])
			lang := detectKernelLang(nb)

			for i, cell := range nb.Cells {
				fmt.Printf("Cell %d:\n", i+1)

				l := detectLang(cell.CellType, lang)

				fmt.Printf("```%s\n", l)
				fmt.Print(strings.Join(cell.Source, ""))
				fmt.Println("\n```")
				fmt.Println()
			}
		},
	}

	var readOutCmd = &cobra.Command{
		Use:   "read-out <file.ipynb>",
		Short: "Print outputs + render images",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			nb := loadNotebook(args[0])
			os.MkdirAll(imageDir, 0755)

			imgCount := 1

			for i, cell := range nb.Cells {
				if cell.CellType != "code" || len(cell.Outputs) == 0 {
					continue
				}

				fmt.Printf("Cell %d Output:\n", i+1)
				fmt.Println("```txt")

				for _, out := range cell.Outputs {
					imgCount = printOutput(out, imgCount)
				}

				fmt.Println("```")
				fmt.Println()
			}
		},
	}

	rootCmd.AddCommand(readCmd, readOutCmd)
	rootCmd.Execute()
}

func loadNotebook(path string) Notebook {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	var nb Notebook
	if err := json.Unmarshal(data, &nb); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	return nb
}

func detectKernelLang(nb Notebook) string {
	lang := nb.Metadata.Kernelspec.Language
	if lang == "" {
		return "txt"
	}
	return lang
}

func detectLang(cellType, kernelLang string) string {
	if cellType == "code" {
		return kernelLang
	}
	if cellType == "markdown" {
		return "md"
	}
	return "txt"
}

func printOutput(out Output, imgCount int) int {
	switch out.OutputType {

	case "stream":
		printText(out.Text)

	case "execute_result", "display_data":
		if txt, ok := out.Data["text/plain"]; ok {
			printText(txt)
		}

		if img, ok := out.Data["image/png"]; ok {
			imgCount = handleImage(img, "png", imgCount)
		}
		if img, ok := out.Data["image/jpeg"]; ok {
			imgCount = handleImage(img, "jpg", imgCount)
		}

	case "error":
		if txt, ok := out.Data["text/plain"]; ok {
			printText(txt)
		}
	}

	return imgCount
}

func printText(v any) {
	switch t := v.(type) {
	case string:
		fmt.Print(t)
	case []any:
		for _, line := range t {
			fmt.Print(line)
		}
	}
}

func handleImage(v any, ext string, count int) int {
	data := decodeBase64(v)
	if data == nil {
		return count
	}

	// save temp file
	tmp := filepath.Join(os.TempDir(), fmt.Sprintf("img_%d.%s", count, ext))
	os.WriteFile(tmp, data, 0644)

	// 1. Kitty protocol
	if canUseKitty() {
		showKittyImage(data)
		return count + 1
	}

	// 2. kitty icat
	if runCmd("kitty", "icat", tmp) == nil {
		return count + 1
	}

	// 3. imgcat (iTerm2)
	if runCmd("imgcat", tmp) == nil {
		return count + 1
	}

	// 4. chafa (universal fallback 🔥)
	if runCmd("chafa", tmp) == nil {
		return count + 1
	}

	// 5. final fallback
	os.MkdirAll(imageDir, 0755)
	final := filepath.Join(imageDir, fmt.Sprintf("img_%d.%s", count, ext))
	os.WriteFile(final, data, 0644)
	fmt.Printf("[Image saved: %s]\n", final)

	return count + 1
}

func decodeBase64(v any) []byte {
	var base64Str string

	switch t := v.(type) {
	case string:
		base64Str = t
	case []any:
		for _, part := range t {
			base64Str += fmt.Sprint(part)
		}
	}

	data, err := base64.StdEncoding.DecodeString(base64Str)
	if err != nil {
		fmt.Println("Error decoding image:", err)
		return nil
	}
	return data
}

func canUseKitty() bool {
	return os.Getenv("TERM") == "xterm-kitty" || os.Getenv("KITTY_WINDOW_ID") != ""
}

func showKittyImage(data []byte) {
	encoded := base64.StdEncoding.EncodeToString(data)
	fmt.Printf("\033_Gf=100,t=d;%s\033\\\n", encoded)
}

func runCmd(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
