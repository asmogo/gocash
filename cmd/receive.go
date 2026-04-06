package cmd

import (
	"fmt"

	cdkffi "github.com/cashubtc/cdk-go/bindings/cdkffi"
	"github.com/spf13/cobra"
)

var receiveCmd = &cobra.Command{
	Use:   "receive <token>",
	Short: "Receive a Cashu token",
	Long:  "Decode and claim a Cashu token, adding the proofs to the local wallet.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		token, err := cdkffi.TokenDecode(args[0])
		if err != nil {
			return fmt.Errorf("decode token: %w", err)
		}

		opts := cdkffi.ReceiveOptions{
			AmountSplitTarget: cdkffi.SplitTargetNone{},
		}

		amount, err := wallet.Receive(token, opts)
		if err != nil {
			return err
		}

		fmt.Printf("received amount: %d\n", amount.Value)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(receiveCmd)
}
