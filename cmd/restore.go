package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var restoreCmd = &cobra.Command{
	Use:   "restore",
	Short: "Restore wallet from seed",
	Long:  "Scan the mint for proofs derived from the wallet's mnemonic seed and restore them.",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		restored, err := wallet.Restore()
		if err != nil {
			return err
		}

		fmt.Printf("Restored proofs:\n")
		fmt.Printf("  Unspent: %d\n", restored.Unspent.Value)
		fmt.Printf("  Spent:   %d\n", restored.Spent.Value)
		fmt.Printf("  Pending: %d\n", restored.Pending.Value)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(restoreCmd)
}
