package cmd

import (
	"fmt"

	cdkffi "github.com/cashubtc/cdk-go/bindings/cdkffi"
	"github.com/spf13/cobra"
)

var mintCmd = &cobra.Command{
	Use:   "mint",
	Short: "Mint operations (receive ecash from a mint)",
	Long:  "Request a mint quote, check its status, and mint tokens once paid.",
}

// --- mint quote ---

var (
	mintQuoteAmount      uint64
	mintQuoteDescription string
	mintQuoteMethod      string
)

var mintQuoteCmd = &cobra.Command{
	Use:   "quote",
	Short: "Request a mint quote (get a payment request to fund the wallet)",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		method := parsePaymentMethod(mintQuoteMethod)
		amount := cdkffi.Amount{Value: mintQuoteAmount}

		var desc *string
		if mintQuoteDescription != "" {
			desc = &mintQuoteDescription
		}

		quote, err := wallet.MintQuote(method, &amount, desc, nil)
		if err != nil {
			return err
		}

		fmt.Printf("Quote ID:  %s\n", quote.Id)
		fmt.Printf("Request:   %s\n", quote.Request)
		fmt.Printf("Amount:    %d\n", quote.Amount.Value)
		fmt.Printf("State:     %s\n", quoteStateName(quote.State))
		fmt.Printf("Expiry:    %d\n", quote.Expiry)
		return nil
	},
}

// --- mint quote check ---

var mintCheckQuoteId string

var mintCheckCmd = &cobra.Command{
	Use:   "check",
	Short: "Check the status of a mint quote",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		quote, err := wallet.CheckMintQuote(mintCheckQuoteId)
		if err != nil {
			return err
		}

		fmt.Printf("Quote ID: %s\n", quote.Id)
		fmt.Printf("State:    %s\n", quoteStateName(quote.State))
		fmt.Printf("Amount:   %d\n", quote.Amount.Value)
		fmt.Printf("Request:  %s\n", quote.Request)
		return nil
	},
}

// --- mint fetch quote ---

var (
	mintFetchQuoteId     string
	mintFetchQuoteMethod string
)

var mintFetchCmd = &cobra.Command{
	Use:   "fetch-quote",
	Short: "Fetch a mint quote from the mint and store it locally",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		var pm *cdkffi.PaymentMethod
		if mintFetchQuoteMethod != "" {
			m := parsePaymentMethod(mintFetchQuoteMethod)
			pm = &m
		}

		quote, err := wallet.FetchMintQuote(mintFetchQuoteId, pm)
		if err != nil {
			return err
		}

		fmt.Printf("Quote ID: %s\n", quote.Id)
		fmt.Printf("State:    %s\n", quoteStateName(quote.State))
		fmt.Printf("Amount:   %d\n", quote.Amount.Value)
		fmt.Printf("Request:  %s\n", quote.Request)
		return nil
	},
}

// --- mint tokens ---

var (
	mintTokensQuoteId string
)

var mintTokensCmd = &cobra.Command{
	Use:   "tokens",
	Short: "Mint tokens from a paid quote",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		proofs, err := wallet.Mint(mintTokensQuoteId, cdkffi.SplitTargetNone{}, nil)
		if err != nil {
			return err
		}

		total, err := cdkffi.ProofsTotalAmount(proofs)
		if err != nil {
			return err
		}

		fmt.Printf("Minted %d proofs, total amount: %d\n", len(proofs), total.Value)
		return nil
	},
}

// --- mint blind auth ---

var mintBlindAuthAmount uint64

var mintBlindAuthCmd = &cobra.Command{
	Use:   "blind-auth",
	Short: "Mint blind auth tokens",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		proofs, err := wallet.MintBlindAuth(cdkffi.Amount{Value: mintBlindAuthAmount})
		if err != nil {
			return err
		}

		fmt.Printf("Minted %d blind auth proofs\n", len(proofs))
		return nil
	},
}

func init() {
	mintQuoteCmd.Flags().Uint64Var(&mintQuoteAmount, "amount", 0, "amount to mint")
	mintQuoteCmd.Flags().StringVar(&mintQuoteDescription, "description", "", "description for the quote")
	mintQuoteCmd.Flags().StringVar(&mintQuoteMethod, "method", "bolt11", "payment method (bolt11, bolt12)")
	_ = mintQuoteCmd.MarkFlagRequired("amount")

	mintCheckCmd.Flags().StringVar(&mintCheckQuoteId, "quote-id", "", "quote ID to check")
	_ = mintCheckCmd.MarkFlagRequired("quote-id")

	mintFetchCmd.Flags().StringVar(&mintFetchQuoteId, "quote-id", "", "quote ID to fetch")
	mintFetchCmd.Flags().StringVar(&mintFetchQuoteMethod, "method", "", "payment method (bolt11, bolt12)")
	_ = mintFetchCmd.MarkFlagRequired("quote-id")

	mintTokensCmd.Flags().StringVar(&mintTokensQuoteId, "quote-id", "", "quote ID to mint from")
	_ = mintTokensCmd.MarkFlagRequired("quote-id")

	mintBlindAuthCmd.Flags().Uint64Var(&mintBlindAuthAmount, "amount", 0, "amount of blind auth tokens")
	_ = mintBlindAuthCmd.MarkFlagRequired("amount")

	mintCmd.AddCommand(mintQuoteCmd)
	mintCmd.AddCommand(mintCheckCmd)
	mintCmd.AddCommand(mintFetchCmd)
	mintCmd.AddCommand(mintTokensCmd)
	mintCmd.AddCommand(mintBlindAuthCmd)
	rootCmd.AddCommand(mintCmd)
}
