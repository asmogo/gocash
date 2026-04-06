package cmd

import (
	"fmt"

	cdkffi "github.com/cashubtc/cdk-go/bindings/cdkffi"
	"github.com/spf13/cobra"
)

var proofsCmd = &cobra.Command{
	Use:   "proofs",
	Short: "Proof management",
}

// --- proofs list ---

var proofsListState string

var proofsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List proofs by state",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		states := parseProofStates(proofsListState)
		proofs, err := wallet.GetProofsByStates(states)
		if err != nil {
			return err
		}

		if len(proofs) == 0 {
			fmt.Println("no proofs found")
			return nil
		}

		total, _ := cdkffi.ProofsTotalAmount(proofs)
		fmt.Printf("Found %d proofs (total: %d)\n\n", len(proofs), total.Value)

		for i, p := range proofs {
			fmt.Printf("[%d] Amount: %d  Keyset: %s\n", i+1, p.Amount.Value, p.KeysetId)
		}
		return nil
	},
}

// --- proofs pending ---

var proofsPendingCmd = &cobra.Command{
	Use:   "pending",
	Short: "Check all pending proofs with the mint",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		amount, err := wallet.CheckAllPendingProofs()
		if err != nil {
			return err
		}

		fmt.Printf("pending amount: %d\n", amount.Value)
		return nil
	},
}

func parseProofStates(s string) []cdkffi.ProofState {
	switch s {
	case "unspent":
		return []cdkffi.ProofState{cdkffi.ProofStateUnspent}
	case "pending":
		return []cdkffi.ProofState{cdkffi.ProofStatePending}
	case "spent":
		return []cdkffi.ProofState{cdkffi.ProofStateSpent}
	case "reserved":
		return []cdkffi.ProofState{cdkffi.ProofStateReserved}
	case "all":
		return []cdkffi.ProofState{
			cdkffi.ProofStateUnspent,
			cdkffi.ProofStatePending,
			cdkffi.ProofStateSpent,
			cdkffi.ProofStateReserved,
			cdkffi.ProofStatePendingSpent,
		}
	default:
		return []cdkffi.ProofState{cdkffi.ProofStateUnspent}
	}
}

func init() {
	proofsListCmd.Flags().StringVar(&proofsListState, "state", "unspent", "proof state filter (unspent, pending, spent, reserved, all)")

	proofsCmd.AddCommand(proofsListCmd)
	proofsCmd.AddCommand(proofsPendingCmd)
	rootCmd.AddCommand(proofsCmd)
}
