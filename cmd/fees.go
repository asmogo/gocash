package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	feesProofCount uint32
	feesKeysetId   string
)

var feesCmd = &cobra.Command{
	Use:   "calculate-fee",
	Short: "Calculate fee for a given number of proofs",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		fee, err := wallet.CalculateFee(feesProofCount, feesKeysetId)
		if err != nil {
			return err
		}

		fmt.Printf("fee: %d\n", fee.Value)
		return nil
	},
}

func init() {
	feesCmd.Flags().Uint32Var(&feesProofCount, "proof-count", 0, "number of proofs")
	feesCmd.Flags().StringVar(&feesKeysetId, "keyset-id", "", "keyset ID")
	_ = feesCmd.MarkFlagRequired("proof-count")
	_ = feesCmd.MarkFlagRequired("keyset-id")
	rootCmd.AddCommand(feesCmd)
}
