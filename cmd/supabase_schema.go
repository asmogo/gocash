package cmd

import (
	"fmt"

	cdkffi "github.com/cashubtc/cdk-go/bindings/cdkffi"
	"github.com/spf13/cobra"
)

var supabaseSchemaCmd = &cobra.Command{
	Use:   "supabase-schema",
	Short: "Print the required Supabase SQL schema",
	Run: func(cmd *cobra.Command, args []string) {
		sql := cdkffi.SupabaseGetSchemaSql()
		fmt.Println(sql)
	},
}

func init() {
	rootCmd.AddCommand(supabaseSchemaCmd)
}
