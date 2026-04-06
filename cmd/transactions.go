package cmd

import (
	"fmt"
	"time"

	cdkffi "github.com/cashubtc/cdk-go/bindings/cdkffi"
	"github.com/spf13/cobra"
)

var transactionsCmd = &cobra.Command{
	Use:     "transactions",
	Aliases: []string{"tx"},
	Short:   "Transaction history",
}

// --- transactions list ---

var txListDirection string

var txListCmd = &cobra.Command{
	Use:   "list",
	Short: "List transactions",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		var dir *cdkffi.TransactionDirection
		switch txListDirection {
		case "incoming", "in":
			d := cdkffi.TransactionDirectionIncoming
			dir = &d
		case "outgoing", "out":
			d := cdkffi.TransactionDirectionOutgoing
			dir = &d
		}

		txs, err := wallet.ListTransactions(dir)
		if err != nil {
			return err
		}

		if len(txs) == 0 {
			fmt.Println("no transactions")
			return nil
		}

		for _, tx := range txs {
			ts := time.Unix(int64(tx.Timestamp), 0).Format(time.DateTime)
			fmt.Printf("[%s] %s  %s  amount=%d  fee=%d  mint=%s",
				tx.Id.Hex[:8], ts, txDirectionName(tx.Direction),
				tx.Amount.Value, tx.Fee.Value, tx.MintUrl.Url)
			if tx.Memo != nil {
				fmt.Printf("  memo=%q", *tx.Memo)
			}
			fmt.Println()
		}
		return nil
	},
}

// --- transactions get ---

var txGetId string

var txGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get transaction details by ID",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		tx, err := wallet.GetTransaction(cdkffi.TransactionId{Hex: txGetId})
		if err != nil {
			return err
		}
		if tx == nil {
			fmt.Println("transaction not found")
			return nil
		}

		ts := time.Unix(int64(tx.Timestamp), 0).Format(time.DateTime)
		fmt.Printf("ID:        %s\n", tx.Id.Hex)
		fmt.Printf("Direction: %s\n", txDirectionName(tx.Direction))
		fmt.Printf("Amount:    %d\n", tx.Amount.Value)
		fmt.Printf("Fee:       %d\n", tx.Fee.Value)
		fmt.Printf("Unit:      %s\n", currencyUnitName(tx.Unit))
		fmt.Printf("Mint:      %s\n", tx.MintUrl.Url)
		fmt.Printf("Time:      %s\n", ts)
		if tx.Memo != nil {
			fmt.Printf("Memo:      %s\n", *tx.Memo)
		}
		if tx.QuoteId != nil {
			fmt.Printf("Quote ID:  %s\n", *tx.QuoteId)
		}
		if tx.PaymentRequest != nil {
			fmt.Printf("Pay Req:   %s\n", *tx.PaymentRequest)
		}
		if tx.PaymentProof != nil {
			fmt.Printf("Pay Proof: %s\n", *tx.PaymentProof)
		}
		if len(tx.Metadata) > 0 {
			fmt.Println("Metadata:")
			for k, v := range tx.Metadata {
				fmt.Printf("  %s: %s\n", k, v)
			}
		}
		return nil
	},
}

// --- transactions revert ---

var txRevertId string

var txRevertCmd = &cobra.Command{
	Use:   "revert",
	Short: "Revert a transaction",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		err = wallet.RevertTransaction(cdkffi.TransactionId{Hex: txRevertId})
		if err != nil {
			return err
		}

		fmt.Println("transaction reverted")
		return nil
	},
}

// --- transactions proofs ---

var txProofsId string

var txProofsCmd = &cobra.Command{
	Use:   "proofs",
	Short: "Get proofs associated with a transaction",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		proofs, err := wallet.GetProofsForTransaction(cdkffi.TransactionId{Hex: txProofsId})
		if err != nil {
			return err
		}

		if len(proofs) == 0 {
			fmt.Println("no proofs for this transaction")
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

func init() {
	txListCmd.Flags().StringVar(&txListDirection, "direction", "", "filter by direction (incoming/in, outgoing/out)")

	txGetCmd.Flags().StringVar(&txGetId, "id", "", "transaction ID (hex)")
	_ = txGetCmd.MarkFlagRequired("id")

	txRevertCmd.Flags().StringVar(&txRevertId, "id", "", "transaction ID to revert (hex)")
	_ = txRevertCmd.MarkFlagRequired("id")

	txProofsCmd.Flags().StringVar(&txProofsId, "id", "", "transaction ID (hex)")
	_ = txProofsCmd.MarkFlagRequired("id")

	transactionsCmd.AddCommand(txListCmd)
	transactionsCmd.AddCommand(txGetCmd)
	transactionsCmd.AddCommand(txRevertCmd)
	transactionsCmd.AddCommand(txProofsCmd)
	rootCmd.AddCommand(transactionsCmd)
}
