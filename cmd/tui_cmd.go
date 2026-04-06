package cmd

import (
	"github.com/asmogo/gocash/tui"
	"github.com/spf13/cobra"
)

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Launch interactive terminal UI",
	Long:  "Start a full-screen interactive terminal interface for managing your Cashu wallet.",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := tui.Config{
			DBPath:             dbPath,
			DBUrl:              dbURL,
			SupabaseURL:        supabaseURL,
			SupabaseAnonKey:    supabaseAnonKey,
			SupabaseEncryption: supabaseEncryption,
			Email:              email,
			Password:           password,
			Mnemonic:           pickMnemonic(),
			MintURL:            mintURL,
			Unit:               unit,
		}
		return tui.Run(cfg)
	},
}

func init() {
	rootCmd.AddCommand(tuiCmd)
}
