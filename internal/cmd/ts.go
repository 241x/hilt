package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var tsCmd = &cobra.Command{
	Use:   "ts",
	Short: "Timestamp conversion tools",
	RunE: func(cmd *cobra.Command, args []string) error {
		r, err := appWorkspace.TimestampNow(ctx())
		if err != nil {
			return err
		}
		fmt.Printf("Unix:      %d\nFormatted: %s\n", r.Unix, r.Formatted)
		return nil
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
		result, err := appWorkspace.TimestampToFormatted(ctx(), ts)
		if err != nil {
			return err
		}
		fmt.Println(result)
		return nil
	},
}

var tsToTimestampCmd = &cobra.Command{
	Use:   "to-ts [formatted time]",
	Short: "Convert formatted time to unix timestamp",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ts, err := appWorkspace.TimestampToTimestamp(ctx(), args[0])
		if err != nil {
			return err
		}
		fmt.Println(ts)
		return nil
	},
}

func init() {
	tsCmd.AddCommand(tsToFormatCmd)
	tsCmd.AddCommand(tsToTimestampCmd)
	rootCmd.AddCommand(tsCmd)
}
