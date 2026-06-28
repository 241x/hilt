package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var jsonCmd = &cobra.Command{
	Use:   "json",
	Short: "JSON formatting and validation",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, err := readInput(cmd)
		if err != nil {
			return err
		}
		if input == "" {
			return nil
		}
		result, err := appWorkspace.JSONPrettyPrint(ctx(), input)
		if err != nil {
			return err
		}
		fmt.Println(result)
		return nil
	},
}

var jsonPrettyCmd = &cobra.Command{
	Use:   "pretty",
	Short: "Pretty-print JSON from stdin",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, err := readInput(cmd)
		if err != nil {
			return err
		}
		if input == "" {
			return fmt.Errorf("no input")
		}
		result, err := appWorkspace.JSONPrettyPrint(ctx(), input)
		if err != nil {
			return err
		}
		fmt.Println(result)
		return nil
	},
}

var jsonMinifyCmd = &cobra.Command{
	Use:   "minify",
	Short: "Minify JSON from stdin",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, err := readInput(cmd)
		if err != nil {
			return err
		}
		if input == "" {
			return fmt.Errorf("no input")
		}
		result, err := appWorkspace.JSONMinify(ctx(), input)
		if err != nil {
			return err
		}
		fmt.Println(result)
		return nil
	},
}

var jsonValidateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate JSON from stdin",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, err := readInput(cmd)
		if err != nil {
			return err
		}
		if input == "" {
			return fmt.Errorf("no input")
		}
		if appWorkspace.JSONValidate(ctx(), input) {
			fmt.Println("valid")
		} else {
			fmt.Println("invalid")
			os.Exit(1)
		}
		return nil
	},
}

var jsonEscapeCmd = &cobra.Command{
	Use:   "escape",
	Short: "Escape JSON special characters in stdin",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, err := readInput(cmd)
		if err != nil {
			return err
		}
		if input == "" {
			return fmt.Errorf("no input")
		}
		fmt.Print(appWorkspace.JSONEscape(ctx(), input))
		return nil
	},
}

var jsonUnescapeCmd = &cobra.Command{
	Use:   "unescape",
	Short: "Unescape JSON escape sequences in stdin",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, err := readInput(cmd)
		if err != nil {
			return err
		}
		if input == "" {
			return fmt.Errorf("no input")
		}
		result, err := appWorkspace.JSONUnescape(ctx(), input)
		if err != nil {
			return err
		}
		fmt.Print(result)
		return nil
	},
}

func init() {
	addInputFlag(jsonCmd)
	jsonCmd.AddCommand(jsonPrettyCmd)
	jsonCmd.AddCommand(jsonMinifyCmd)
	jsonCmd.AddCommand(jsonValidateCmd)
	jsonCmd.AddCommand(jsonEscapeCmd)
	jsonCmd.AddCommand(jsonUnescapeCmd)
	rootCmd.AddCommand(jsonCmd)
}
