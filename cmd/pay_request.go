package cmd

import (
	"fmt"

	cdkffi "github.com/cashubtc/cdk-go/bindings/cdkffi"
	"github.com/spf13/cobra"
)

var payRequestAmount uint64

var payRequestCmd = &cobra.Command{
	Use:   "pay-request <encoded-request>",
	Short: "Pay a NUT-18 payment request",
	Long:  "Decode and pay a NUT-18 payment request via Nostr or HTTP transport.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		pr, err := cdkffi.DecodePaymentRequest(args[0])
		if err != nil {
			return fmt.Errorf("decode payment request: %w", err)
		}

		var amount *cdkffi.Amount
		if payRequestAmount > 0 {
			amount = &cdkffi.Amount{Value: payRequestAmount}
		}

		err = wallet.PayRequest(pr, amount)
		if err != nil {
			return err
		}

		fmt.Println("payment request fulfilled")
		return nil
	},
}

func init() {
	payRequestCmd.Flags().Uint64Var(&payRequestAmount, "amount", 0, "custom amount (required if request has no amount)")
	rootCmd.AddCommand(payRequestCmd)
}
