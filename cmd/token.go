package cmd

import (
	"fmt"

	cdkffi "github.com/cashubtc/cdk-go/bindings/cdkffi"
	"github.com/spf13/cobra"
)

var tokenCmd = &cobra.Command{
	Use:   "token",
	Short: "Token inspection and verification",
}

// --- token decode ---

var tokenDecodeCmd = &cobra.Command{
	Use:   "decode <encoded-token>",
	Short: "Decode and inspect a Cashu token",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		token, err := cdkffi.TokenDecode(args[0])
		if err != nil {
			return fmt.Errorf("decode token: %w", err)
		}

		value, err := token.Value()
		if err != nil {
			return err
		}

		mintUrl, err := token.MintUrl()
		if err != nil {
			fmt.Println("Mint URL: <unknown>")
		} else {
			fmt.Printf("Mint URL:  %s\n", mintUrl.Url)
		}

		if u := token.Unit(); u != nil {
			fmt.Printf("Unit:      %s\n", currencyUnitName(*u))
		}
		fmt.Printf("Value:     %d\n", value.Value)

		if memo := token.Memo(); memo != nil {
			fmt.Printf("Memo:      %s\n", *memo)
		}

		proofs, err := token.ProofsSimple()
		if err == nil {
			fmt.Printf("Proofs:    %d\n", len(proofs))
		}

		if keys := token.P2pkPubkeys(); len(keys) > 0 {
			fmt.Println("P2PK pubkeys:")
			for _, k := range keys {
				fmt.Printf("  %s\n", k)
			}
		}

		if keys := token.P2pkRefundPubkeys(); len(keys) > 0 {
			fmt.Println("P2PK refund pubkeys:")
			for _, k := range keys {
				fmt.Printf("  %s\n", k)
			}
		}

		if hashes := token.HtlcHashes(); len(hashes) > 0 {
			fmt.Println("HTLC hashes:")
			for _, h := range hashes {
				fmt.Printf("  %s\n", h)
			}
		}

		if locktimes := token.Locktimes(); len(locktimes) > 0 {
			fmt.Println("Locktimes:")
			for _, lt := range locktimes {
				fmt.Printf("  %d\n", lt)
			}
		}

		return nil
	},
}

// --- token verify-dleq ---

var tokenVerifyDleqCmd = &cobra.Command{
	Use:   "verify-dleq <encoded-token>",
	Short: "Verify DLEQ proofs on a token",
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

		err = wallet.VerifyTokenDleq(token)
		if err != nil {
			return fmt.Errorf("DLEQ verification failed: %w", err)
		}

		fmt.Println("DLEQ verification passed")
		return nil
	},
}

func init() {
	tokenCmd.AddCommand(tokenDecodeCmd)
	tokenCmd.AddCommand(tokenVerifyDleqCmd)
	rootCmd.AddCommand(tokenCmd)
}
