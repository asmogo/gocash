package cmd

import (
	"fmt"

	cdkffi "github.com/cashubtc/cdk-go/bindings/cdkffi"
	"github.com/spf13/cobra"
)

var walletCmd = &cobra.Command{
	Use:   "wallet",
	Short: "Wallet repository management",
}

// --- wallet list ---

var walletListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all wallets in the repository",
	RunE: func(cmd *cobra.Command, args []string) error {
		repo, err := openRepo()
		if err != nil {
			return err
		}

		wallets := repo.GetWallets()
		if len(wallets) == 0 {
			fmt.Println("no wallets")
			return nil
		}

		for i, w := range wallets {
			fmt.Printf("[%d] %s [%s]\n", i+1, w.MintUrl().Url, currencyUnitName(w.Unit()))
		}
		return nil
	},
}

// --- wallet remove ---

var walletRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a wallet from the repository",
	RunE: func(cmd *cobra.Command, args []string) error {
		if mintURL == "" {
			return fmt.Errorf("missing --mint")
		}

		repo, err := openRepo()
		if err != nil {
			return err
		}

		u := parseCurrencyUnit(unit)
		err = repo.RemoveWallet(cdkffi.MintUrl{Url: mintURL}, u)
		if err != nil {
			return err
		}

		fmt.Printf("wallet removed: %s [%s]\n", mintURL, unit)
		return nil
	},
}

// --- wallet has-mint ---

var walletHasMintCmd = &cobra.Command{
	Use:   "has-mint",
	Short: "Check if a mint exists in the repository",
	RunE: func(cmd *cobra.Command, args []string) error {
		if mintURL == "" {
			return fmt.Errorf("missing --mint")
		}

		repo, err := openRepo()
		if err != nil {
			return err
		}

		exists := repo.HasMint(cdkffi.MintUrl{Url: mintURL})
		if exists {
			fmt.Println("mint exists in wallet repository")
		} else {
			fmt.Println("mint NOT found in wallet repository")
		}
		return nil
	},
}

func init() {
	walletCmd.AddCommand(walletListCmd)
	walletCmd.AddCommand(walletRemoveCmd)
	walletCmd.AddCommand(walletHasMintCmd)
	rootCmd.AddCommand(walletCmd)
}
