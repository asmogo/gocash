package cmd

import (
	"fmt"

	cdkffi "github.com/cashubtc/cdk-go/bindings/cdkffi"
	"github.com/spf13/cobra"
)

var decodeCmd = &cobra.Command{
	Use:   "decode",
	Short: "Decode various Cashu and Lightning types",
}

// --- decode invoice ---

var decodeInvoiceCmd = &cobra.Command{
	Use:   "invoice <invoice-string>",
	Short: "Decode a Lightning invoice (BOLT11 or BOLT12)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		inv, err := cdkffi.DecodeInvoice(args[0])
		if err != nil {
			return fmt.Errorf("decode invoice: %w", err)
		}

		typeName := "unknown"
		switch inv.PaymentType {
		case cdkffi.PaymentTypeBolt11:
			typeName = "bolt11"
		case cdkffi.PaymentTypeBolt12:
			typeName = "bolt12"
		}
		fmt.Printf("Type: %s\n", typeName)

		if inv.AmountMsat != nil {
			fmt.Printf("Amount (msat): %d\n", *inv.AmountMsat)
		}
		if inv.Expiry != nil {
			fmt.Printf("Expiry: %d\n", *inv.Expiry)
		}
		if inv.Description != nil {
			fmt.Printf("Description: %s\n", *inv.Description)
		}
		return nil
	},
}

// --- decode payment-request ---

var decodePaymentRequestCmd = &cobra.Command{
	Use:   "payment-request <encoded>",
	Short: "Decode a NUT-18 payment request",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		_, err := cdkffi.DecodePaymentRequest(args[0])
		if err != nil {
			return fmt.Errorf("decode payment request: %w", err)
		}

		fmt.Println("payment request decoded successfully")
		return nil
	},
}

func init() {
	decodeCmd.AddCommand(decodeInvoiceCmd)
	decodeCmd.AddCommand(decodePaymentRequestCmd)
	rootCmd.AddCommand(decodeCmd)
}
