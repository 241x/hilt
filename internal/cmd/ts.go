package cmd

import (
	"fmt"

	"github.com/241x/hilt/internal/tool/timestamp"
	"github.com/spf13/cobra"
)

var tsCmd = &cobra.Command{
	Use:   "ts",
	Short: "Timestamp conversion tools",
	Long:  "Convert between unix timestamps and formatted time strings.",
}

var tsNowCmd = &cobra.Command{
	Use:   "now",
	Short: "Get current timestamp",
	Run: func(cmd *cobra.Command, args []string) {
		unix, formatted := timestamp.Now()
		fmt.Printf("Unix:      %d\nFormatted: %s\n", unix, formatted)
	},
}

var tsToFormatCmd = &cobra.Command{
	Use:   "to-format [timestamp]",
	Short: "Convert unix timestamp to formatted time",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var ts int64
		if _, err := fmt.Sscanf(args[0], "%d", &ts); err != nil {
			return fmt.Errorf("invalid timestamp: %s", args[0])
		}
		fmt.Println(timestamp.ToFormatted(ts))
		return nil
	},
}

var tsToTimestampCmd = &cobra.Command{
	Use:   "to-ts [formatted time]",
	Short: "Convert formatted time to unix timestamp",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ts, err := timestamp.ToTimestamp(args[0])
		if err != nil {
			return err
		}
		fmt.Println(ts)
		return nil
	},
}

func init() {
	tsCmd.AddCommand(tsNowCmd)
	tsCmd.AddCommand(tsToFormatCmd)
	tsCmd.AddCommand(tsToTimestampCmd)
	rootCmd.AddCommand(tsCmd)
}
