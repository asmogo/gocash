package cmd

import (
	"fmt"

	cdkffi "github.com/cashubtc/cdk-go/bindings/cdkffi"
	"github.com/spf13/cobra"
)

var (
	initTargetProofCount uint32
	initProxyURL         string
)

var walletInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new wallet for a mint",
	Long:  "Create a new wallet entry in the local database for a given mint URL and currency unit.",
	RunE: func(cmd *cobra.Command, args []string) error {
		if mintURL == "" {
			return fmt.Errorf("missing --mint")
		}

		m, err := requireMnemonic()
		if err != nil {
			return err
		}

		store, err := openStore()
		if err != nil {
			return err
		}

		var repo *cdkffi.WalletRepository
		if initProxyURL != "" {
			repo, err = cdkffi.WalletRepositoryNewWithProxy(m, store, initProxyURL)
		} else {
			repo, err = cdkffi.NewWalletRepository(m, store)
		}
		if err != nil {
			return err
		}

		u := parseCurrencyUnit(unit)
		tpc := initTargetProofCount
		err = repo.CreateWallet(cdkffi.MintUrl{Url: mintURL}, &u, &tpc)
		if err != nil {
			return err
		}

		fmt.Printf("wallet initialized for mint: %s [%s]\n", mintURL, unit)
		return nil
	},
}

func init() {
	walletInitCmd.Flags().Uint32Var(&initTargetProofCount, "target-proof-count", 32, "target number of proofs to maintain")
	walletInitCmd.Flags().StringVar(&initProxyURL, "proxy", "", "proxy URL for connections")
	rootCmd.AddCommand(walletInitCmd)
}
