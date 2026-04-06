package cmd

import (
	"fmt"

	cdkffi "github.com/cashubtc/cdk-go/bindings/cdkffi"
	"github.com/spf13/cobra"
)

var (
	swapIncludeFees bool
)

var swapCmd = &cobra.Command{
	Use:   "swap",
	Short: "Swap proofs for different denominations",
	Long:  "Swap existing unspent proofs with the mint to get different denominations.",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		proofs, err := wallet.GetProofsByStates([]cdkffi.ProofState{cdkffi.ProofStateUnspent})
		if err != nil {
			return err
		}

		if len(proofs) == 0 {
			fmt.Println("no unspent proofs to swap")
			return nil
		}

		result, err := wallet.Swap(nil, cdkffi.SplitTargetNone{}, proofs, nil, swapIncludeFees)
		if err != nil {
			return err
		}

		if result == nil {
			fmt.Println("swap returned no proofs (no change needed)")
			return nil
		}

		total, _ := cdkffi.ProofsTotalAmount(*result)
		fmt.Printf("swapped into %d proofs, total: %d\n", len(*result), total.Value)
		return nil
	},
}

func init() {
	swapCmd.Flags().BoolVar(&swapIncludeFees, "include-fees", false, "include fees in the swap amount")
	rootCmd.AddCommand(swapCmd)
}
