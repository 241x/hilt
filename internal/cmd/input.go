package cmd

import (
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func readInput(cmd *cobra.Command) (string, error) {
	file, _ := cmd.Flags().GetString("input")
	if file != "" {
		b, err := os.ReadFile(file)
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(b)), nil
	}
	return readStdin(), nil
}

func readStdin() string {
	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) != 0 {
		return ""
	}
	b, err := io.ReadAll(os.Stdin)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func addInputFlag(cmd *cobra.Command) {
	cmd.Flags().StringP("input", "i", "", "Input file (reads from stdin if not specified)")
}
