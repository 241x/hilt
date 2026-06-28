package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/241x/hilt/pkg/sqlgen"
	"github.com/241x/hilt/pkg/tableparser"
	"github.com/spf13/cobra"
)

var data2sqlTableName string
var data2sqlWhereCols string

var data2sqlCmd = &cobra.Command{
	Use:   "data2sql",
	Short: "Convert pipe-delimited table data to SQL",
	Long:  "Parse ASCII table text and generate SQL INSERT or UPDATE statements.",
}

var data2sqlTableCmd = &cobra.Command{
	Use:   "table",
	Short: "Parse and output cleaned table data as JSON",
	RunE: func(cmd *cobra.Command, args []string) error {
		input := readStdin()
		if input == "" {
			return fmt.Errorf("no input")
		}
		tbl := tableparser.Parse(tableparser.TrimBeforeMarker(input))
		rows := tbl.AllRows()
		cleaned := sqlgen.ReplaceNULLWithEmpty(rows)
		b, _ := json.Marshal(cleaned)
		fmt.Println(string(b))
		return nil
	},
}

var data2sqlInsertCmd = &cobra.Command{
	Use:   "insert",
	Short: "Generate INSERT statements from table data",
	RunE: func(cmd *cobra.Command, args []string) error {
		input := readStdin()
		if input == "" {
			return fmt.Errorf("no input")
		}
		tbl := tableparser.Parse(tableparser.TrimBeforeMarker(input))
		rows := tbl.AllRows()
		if len(rows) < 2 {
			return fmt.Errorf("need at least header + 1 data row")
		}
		tableName := data2sqlTableName
		if tableName == "" {
			tableName = "table_name"
		}
		results := sqlgen.InsertStatements(tableName, rows)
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
		input := readStdin()
		if input == "" {
			return fmt.Errorf("no input")
		}
		tbl := tableparser.Parse(tableparser.TrimBeforeMarker(input))
		rows := tbl.AllRows()
		if len(rows) < 2 {
			return fmt.Errorf("need at least header + 1 data row")
		}
		tableName := data2sqlTableName
		if tableName == "" {
			tableName = "table_name"
		}
		whereCols := splitCSV(data2sqlWhereCols)
		if len(whereCols) == 0 {
			whereCols = []string{"id"}
		}
		results := sqlgen.UpdateStatements(tableName, whereCols, rows)
		if len(results) == 0 {
			return fmt.Errorf("# 失败")
		}
		fmt.Println("# ok!!! 完成")
		fmt.Println(strings.Join(results, "\n"))
		return nil
	},
}

func init() {
	data2sqlInsertCmd.Flags().StringVarP(&data2sqlTableName, "table", "t", "", "Table name")
	data2sqlUpdateCmd.Flags().StringVarP(&data2sqlTableName, "table", "t", "", "Table name")
	data2sqlUpdateCmd.Flags().StringVarP(&data2sqlWhereCols, "where", "w", "id", "WHERE columns (comma-separated)")

	data2sqlCmd.AddCommand(data2sqlTableCmd)
	data2sqlCmd.AddCommand(data2sqlInsertCmd)
	data2sqlCmd.AddCommand(data2sqlUpdateCmd)
	rootCmd.AddCommand(data2sqlCmd)
}
