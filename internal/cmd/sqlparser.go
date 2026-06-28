package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/241x/hilt/internal/service"
	"github.com/spf13/cobra"
)

var sqlCmd = &cobra.Command{
	Use:   "sql",
	Short: "Parse CREATE TABLE SQL and generate code",
}

var sqlparserParseCmd = &cobra.Command{
	Use:   "parse",
	Short: "Parse CREATE TABLE into structured data",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, err := readInput(cmd)
		if err != nil {
			return err
		}
		if input == "" {
			return fmt.Errorf("no input")
		}
		tables := service.SQLParserParse(input)
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(tables)
		return nil
	},
}

var sqlparserYii2Cmd = &cobra.Command{
	Use:   "yii2",
	Short: "Generate Yii2 migration code",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, err := readInput(cmd)
		if err != nil {
			return err
		}
		if input == "" {
			return fmt.Errorf("no input")
		}
		tables := service.SQLParserParse(input)
		if len(tables) == 0 {
			return fmt.Errorf("// 建表SQL解析失败")
		}
		fmt.Println("// ok!!!, 完成")
		fmt.Print(service.SQLParserYii2(tables))
		return nil
	},
}

var sqlparserGormCmd = &cobra.Command{
	Use:   "gorm",
	Short: "Generate GORM model code",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, err := readInput(cmd)
		if err != nil {
			return err
		}
		if input == "" {
			return fmt.Errorf("no input")
		}
		tables := service.SQLParserParse(input)
		if len(tables) == 0 {
			return fmt.Errorf("// 建表SQL解析失败")
		}
		fmt.Println("// ok!!!, 完成")
		fmt.Print(service.SQLParserGorm(tables))
		return nil
	},
}

func init() {
	addInputFlag(sqlCmd)
	sqlCmd.AddCommand(sqlparserParseCmd)
	sqlCmd.AddCommand(sqlparserYii2Cmd)
	sqlCmd.AddCommand(sqlparserGormCmd)
	rootCmd.AddCommand(sqlCmd)
}
