package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/241x/hilt/internal/service"
	"github.com/spf13/cobra"
)

var data2sqlTableName string
var data2sqlWhereCols string

var data2sqlCmd = &cobra.Command{
	Use:   "data2sql",
	Short: "Convert pipe-delimited table data to SQL",
}

var data2sqlTableCmd = &cobra.Command{
	Use:   "table",
	Short: "Parse and output cleaned table data as JSON",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, err := readInput(cmd)
		if err != nil {
			return err
		}
		if input == "" {
			return fmt.Errorf("no input")
		}
		result := service.Data2SQLTable(input)
		b, _ := json.Marshal(result)
		fmt.Println(string(b))
		return nil
	},
}

var data2sqlInsertCmd = &cobra.Command{
	Use:   "insert",
	Short: "Generate INSERT statements from table data",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, err := readInput(cmd)
		if err != nil {
			return err
		}
		if input == "" {
			return fmt.Errorf("no input")
		}
		results := service.Data2SQLInsert(input, data2sqlTableName)
		if len(results) == 0 {
			return fmt.Errorf("# 失败")
		}
		fmt.Println("# ok!!! 完成")
		fmt.Println(strings.Join(results, "\n"))
		return nil
	},
}

var data2sqlUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Generate UPDATE statements from table data",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, err := readInput(cmd)
		if err != nil {
			return err
		}
		if input == "" {
			return fmt.Errorf("no input")
		}
		results := service.Data2SQLUpdate(input, data2sqlTableName, splitCSV(data2sqlWhereCols))
		if len(results) == 0 {
			return fmt.Errorf("# 失败")
		}
		fmt.Println("# ok!!! 完成")
		fmt.Println(strings.Join(results, "\n"))
		return nil
	},
}

func init() {
	addInputFlag(data2sqlCmd)
	data2sqlInsertCmd.Flags().StringVarP(&data2sqlTableName, "table", "t", "", "Table name")
	data2sqlUpdateCmd.Flags().StringVarP(&data2sqlTableName, "table", "t", "", "Table name")
	data2sqlUpdateCmd.Flags().StringVarP(&data2sqlWhereCols, "where", "w", "id", "WHERE columns (comma-separated)")

	data2sqlCmd.AddCommand(data2sqlTableCmd)
	data2sqlCmd.AddCommand(data2sqlInsertCmd)
	data2sqlCmd.AddCommand(data2sqlUpdateCmd)
	rootCmd.AddCommand(data2sqlCmd)
}
