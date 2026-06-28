package cmd

import (
	"fmt"

	"github.com/241x/hilt/internal/service"
	"github.com/spf13/cobra"
)

var tsCmd = &cobra.Command{
	Use:   "ts",
	Short: "Timestamp conversion tools",
}

var tsNowCmd = &cobra.Command{
	Use:   "now",
	Short: "Get current timestamp",
	Run: func(cmd *cobra.Command, args []string) {
		r := service.TimestampNow()
		fmt.Printf("Unix:      %d\nFormatted: %s\n", r.Unix, r.Formatted)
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
		fmt.Println(service.TimestampToFormatted(ts))
		return nil
	},
}

var tsToTimestampCmd = &cobra.Command{
	Use:   "to-ts [formatted time]",
	Short: "Convert formatted time to unix timestamp",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ts, err := service.TimestampToTimestamp(args[0])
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
