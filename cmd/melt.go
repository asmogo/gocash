package cmd

import (
	"fmt"

	cdkffi "github.com/cashubtc/cdk-go/bindings/cdkffi"
	"github.com/spf13/cobra"
)

var meltCmd = &cobra.Command{
	Use:   "melt",
	Short: "Melt operations (spend ecash via Lightning)",
	Long:  "Get melt quotes, prepare and execute melt operations to pay Lightning invoices.",
}

// --- melt quote ---

var (
	meltQuoteRequest string
	meltQuoteMethod  string
)

var meltQuoteCmd = &cobra.Command{
	Use:   "quote",
	Short: "Get a melt quote for a payment request",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		method := parsePaymentMethod(meltQuoteMethod)
		quote, err := wallet.MeltQuote(method, meltQuoteRequest, nil, nil)
		if err != nil {
			return err
		}

		printMeltQuote(quote)
		return nil
	},
}

// --- melt lightning-address ---

var (
	meltLnAddrAddress string
	meltLnAddrAmount  uint64
)

var meltLnAddrCmd = &cobra.Command{
	Use:   "lightning-address",
	Short: "Get a melt quote for a Lightning address",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		quote, err := wallet.MeltLightningAddressQuote(meltLnAddrAddress, cdkffi.Amount{Value: meltLnAddrAmount})
		if err != nil {
			return err
		}

		printMeltQuote(quote)
		return nil
	},
}

// --- melt bip353 ---

var (
	meltBip353Address string
	meltBip353Amount  uint64
	meltBip353Network string
)

var meltBip353Cmd = &cobra.Command{
	Use:   "bip353",
	Short: "Get a melt quote for a BIP353 address",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		quote, err := wallet.MeltBip353Quote(meltBip353Address, cdkffi.Amount{Value: meltBip353Amount}, parseBitcoinNetwork(meltBip353Network))
		if err != nil {
			return err
		}

		printMeltQuote(quote)
		return nil
	},
}

// --- melt human-readable ---

var (
	meltHRAddress string
	meltHRAmount  uint64
	meltHRNetwork string
)

var meltHumanReadableCmd = &cobra.Command{
	Use:   "human-readable",
	Short: "Get a melt quote for a human-readable address (BIP353 or Lightning address)",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		quote, err := wallet.MeltHumanReadable(meltHRAddress, cdkffi.Amount{Value: meltHRAmount}, parseBitcoinNetwork(meltHRNetwork))
		if err != nil {
			return err
		}

		printMeltQuote(quote)
		return nil
	},
}

// --- melt pay ---

var meltPayQuoteId string

var meltPayCmd = &cobra.Command{
	Use:   "pay",
	Short: "Execute a melt (pay a Lightning invoice from a quote)",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		prepared, err := wallet.PrepareMelt(meltPayQuoteId)
		if err != nil {
			return err
		}

		feeReserve := prepared.FeeReserve()
		totalFee := prepared.TotalFee()
		fmt.Printf("Fee reserve: %d\n", feeReserve.Value)
		fmt.Printf("Total fee:   %d\n", totalFee.Value)

		result, err := prepared.Confirm()
		if err != nil {
			return err
		}

		fmt.Printf("Quote ID:  %s\n", result.QuoteId)
		fmt.Printf("State:     %s\n", quoteStateName(result.State))
		fmt.Printf("Amount:    %d\n", result.Amount.Value)
		fmt.Printf("Fee paid:  %d\n", result.FeePaid.Value)
		if result.Preimage != nil {
			fmt.Printf("Preimage:  %s\n", *result.Preimage)
		}
		return nil
	},
}

func printMeltQuote(q cdkffi.MeltQuote) {
	fmt.Printf("Quote ID:    %s\n", q.Id)
	fmt.Printf("Amount:      %d\n", q.Amount.Value)
	fmt.Printf("Fee reserve: %d\n", q.FeeReserve.Value)
	fmt.Printf("State:       %s\n", quoteStateName(q.State))
	fmt.Printf("Expiry:      %d\n", q.Expiry)
	fmt.Printf("Request:     %s\n", q.Request)
}

func init() {
	meltQuoteCmd.Flags().StringVar(&meltQuoteRequest, "request", "", "payment request (invoice/offer)")
	meltQuoteCmd.Flags().StringVar(&meltQuoteMethod, "method", "bolt11", "payment method (bolt11, bolt12)")
	_ = meltQuoteCmd.MarkFlagRequired("request")

	meltLnAddrCmd.Flags().StringVar(&meltLnAddrAddress, "address", "", "Lightning address (user@domain)")
	meltLnAddrCmd.Flags().Uint64Var(&meltLnAddrAmount, "amount-msat", 0, "amount in millisatoshis")
	_ = meltLnAddrCmd.MarkFlagRequired("address")
	_ = meltLnAddrCmd.MarkFlagRequired("amount-msat")

	meltBip353Cmd.Flags().StringVar(&meltBip353Address, "address", "", "BIP353 address (user@domain)")
	meltBip353Cmd.Flags().Uint64Var(&meltBip353Amount, "amount-msat", 0, "amount in millisatoshis")
	meltBip353Cmd.Flags().StringVar(&meltBip353Network, "network", "bitcoin", "Bitcoin network (bitcoin, testnet, signet, regtest)")
	_ = meltBip353Cmd.MarkFlagRequired("address")
	_ = meltBip353Cmd.MarkFlagRequired("amount-msat")

	meltHumanReadableCmd.Flags().StringVar(&meltHRAddress, "address", "", "human-readable address (user@domain)")
	meltHumanReadableCmd.Flags().Uint64Var(&meltHRAmount, "amount-msat", 0, "amount in millisatoshis")
	meltHumanReadableCmd.Flags().StringVar(&meltHRNetwork, "network", "bitcoin", "Bitcoin network (bitcoin, testnet, signet, regtest)")
	_ = meltHumanReadableCmd.MarkFlagRequired("address")
	_ = meltHumanReadableCmd.MarkFlagRequired("amount-msat")

	meltPayCmd.Flags().StringVar(&meltPayQuoteId, "quote-id", "", "melt quote ID to pay")
	_ = meltPayCmd.MarkFlagRequired("quote-id")

	meltCmd.AddCommand(meltQuoteCmd)
	meltCmd.AddCommand(meltLnAddrCmd)
	meltCmd.AddCommand(meltBip353Cmd)
	meltCmd.AddCommand(meltHumanReadableCmd)
	meltCmd.AddCommand(meltPayCmd)
	rootCmd.AddCommand(meltCmd)
}
