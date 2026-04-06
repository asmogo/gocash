package cmd

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"
)

var balanceCmd = &cobra.Command{
	Use:   "balance",
	Short: "Show wallet balances",
	Long:  "Display balances across all mints and currency units, including pending and reserved amounts.",
	RunE: func(cmd *cobra.Command, args []string) error {
		if mintURL != "" {
			return showSingleWalletBalance()
		}
		return showAllBalances()
	},
}

func showAllBalances() error {
	repo, err := openRepo()
	if err != nil {
		return err
	}

	balances, err := repo.GetBalances()
	if err != nil {
		return err
	}

	if len(balances) == 0 {
		fmt.Println("no balances")
		return nil
	}

	keys := make([]string, 0, len(balances))
	byKey := make(map[string]uint64, len(balances))
	for k, v := range balances {
		s := fmt.Sprintf("%s [%s]", k.MintUrl.Url, currencyUnitName(k.Unit))
		keys = append(keys, s)
		byKey[s] = v.Value
	}

	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%s: %d\n", k, byKey[k])
	}
	return nil
}

func showSingleWalletBalance() error {
	wallet, err := getWallet()
	if err != nil {
		return err
	}

	total, err := wallet.TotalBalance()
	if err != nil {
		return err
	}

	pending, err := wallet.TotalPendingBalance()
	if err != nil {
		return err
	}

	reserved, err := wallet.TotalReservedBalance()
	if err != nil {
		return err
	}

	fmt.Printf("Mint:     %s\n", mintURL)
	fmt.Printf("Unit:     %s\n", unit)
	fmt.Printf("Total:    %d\n", total.Value)
	fmt.Printf("Pending:  %d\n", pending.Value)
	fmt.Printf("Reserved: %d\n", reserved.Value)
	return nil
}

func init() {
	rootCmd.AddCommand(balanceCmd)
}
