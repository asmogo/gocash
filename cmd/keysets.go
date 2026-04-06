package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var keysetsCmd = &cobra.Command{
	Use:   "keysets",
	Short: "Keyset management",
}

// --- keysets active ---

var keysetsActiveCmd = &cobra.Command{
	Use:   "active",
	Short: "Show the active keyset for this wallet",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		ks, err := wallet.GetActiveKeyset()
		if err != nil {
			return err
		}

		fmt.Printf("ID:            %s\n", ks.Id)
		fmt.Printf("Unit:          %s\n", currencyUnitName(ks.Unit))
		fmt.Printf("Active:        %t\n", ks.Active)
		fmt.Printf("Input fee ppk: %d\n", ks.InputFeePpk)
		return nil
	},
}

// --- keysets refresh ---

var keysetsRefreshCmd = &cobra.Command{
	Use:   "refresh",
	Short: "Refresh keysets from the mint",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		keysets, err := wallet.RefreshKeysets()
		if err != nil {
			return err
		}

		fmt.Printf("Found %d keysets:\n", len(keysets))
		for _, ks := range keysets {
			active := ""
			if ks.Active {
				active = " (active)"
			}
			fmt.Printf("  %s [%s] fee_ppk=%d%s\n", ks.Id, currencyUnitName(ks.Unit), ks.InputFeePpk, active)
		}
		return nil
	},
}

// --- keysets fees ---

var keysetFeesId string

var keysetFeesCmd = &cobra.Command{
	Use:   "fees",
	Short: "Get fees for a keyset by ID",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		fees, err := wallet.GetKeysetFeesById(keysetFeesId)
		if err != nil {
			return err
		}

		fmt.Printf("fees per thousand: %d\n", fees)
		return nil
	},
}

func init() {
	keysetFeesCmd.Flags().StringVar(&keysetFeesId, "id", "", "keyset ID")
	_ = keysetFeesCmd.MarkFlagRequired("id")

	keysetsCmd.AddCommand(keysetsActiveCmd)
	keysetsCmd.AddCommand(keysetsRefreshCmd)
	keysetsCmd.AddCommand(keysetFeesCmd)
	rootCmd.AddCommand(keysetsCmd)
}
