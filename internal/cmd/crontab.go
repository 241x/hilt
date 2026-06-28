package cmd

import (
	"fmt"
	"time"

	"github.com/241x/hilt/internal/service"
	"github.com/241x/hilt/pkg/crontab"
	"github.com/spf13/cobra"
)

var crontabStartTime string
var crontabEndTime string
var crontabUnit string

var crontabCmd = &cobra.Command{
	Use:   "crontab",
	Short: "Analyze crontab configuration",
}

var crontabAnalyzeCmd = &cobra.Command{
	Use:   "analyze",
	Short: "Analyze execution schedule",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, err := readInput(cmd)
		if err != nil {
			return err
		}
		if input == "" {
			return fmt.Errorf("no input")
		}

		startTime, err := time.ParseInLocation("2006-01-02 15:04:05", crontabStartTime, time.Local)
		if err != nil {
			return fmt.Errorf("invalid start time: %w", err)
		}
		endTime, err := time.ParseInLocation("2006-01-02 15:04:05", crontabEndTime, time.Local)
		if err != nil {
			return fmt.Errorf("invalid end time: %w", err)
		}

		var unit crontab.TimeUnit
		switch crontabUnit {
		case "day":
			unit = crontab.UnitDay
		case "hour":
			unit = crontab.UnitHour
		default:
			unit = crontab.UnitMinute
		}

		result, err := service.CrontabAnalyze(input, startTime, endTime, unit)
		if err != nil {
			return err
		}

		fmt.Print(renderCrontabTable(result))
		return nil
	},
}

func init() {
	now := time.Now()
	crontabAnalyzeCmd.Flags().StringVar(&crontabStartTime, "start", now.Format("2006-01-02")+" 00:00:00", "Start time")
	crontabAnalyzeCmd.Flags().StringVar(&crontabEndTime, "end", now.Format("2006-01-02")+" 23:59:59", "End time")
	crontabAnalyzeCmd.Flags().StringVar(&crontabUnit, "unit", "hour", "Time unit: minute, hour, day")

	crontabCmd.AddCommand(crontabAnalyzeCmd)
	rootCmd.AddCommand(crontabCmd)
}

func renderCrontabTable(r *crontab.Result) string {
	var s string
	s += "命令\t表达式"
	for _, h := range r.Head {
		if len(h) > 10 {
			h = h[len(h)-5:]
		}
		s += "\t" + h
	}
	s += "\n"

	for _, row := range r.Rows {
		s += row.Cmd + "\t" + row.Exp
		for _, v := range row.Stat {
			s += fmt.Sprintf("\t%d", v)
		}
		s += "\n"
	}
	return s
}
