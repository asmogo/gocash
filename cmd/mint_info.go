package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var mintInfoCmd = &cobra.Command{
	Use:   "mint-info",
	Short: "Fetch and display mint information",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		info, err := wallet.FetchMintInfo()
		if err != nil {
			return err
		}
		if info == nil {
			fmt.Println("no mint info available")
			return nil
		}

		if info.Name != nil {
			fmt.Printf("Name:        %s\n", *info.Name)
		}
		if info.Pubkey != nil {
			fmt.Printf("Pubkey:      %s\n", *info.Pubkey)
		}
		if info.Version != nil {
			fmt.Printf("Version:     %s %s\n", info.Version.Name, info.Version.Version)
		}
		if info.Description != nil {
			fmt.Printf("Description: %s\n", *info.Description)
		}
		if info.DescriptionLong != nil {
			fmt.Printf("Long desc:   %s\n", *info.DescriptionLong)
		}
		if info.Motd != nil {
			fmt.Printf("MOTD:        %s\n", *info.Motd)
		}
		if info.IconUrl != nil {
			fmt.Printf("Icon URL:    %s\n", *info.IconUrl)
		}
		if info.TosUrl != nil {
			fmt.Printf("ToS URL:     %s\n", *info.TosUrl)
		}
		if info.Urls != nil {
			fmt.Println("URLs:")
			for _, u := range *info.Urls {
				fmt.Printf("  %s\n", u)
			}
		}
		if info.Contact != nil {
			fmt.Println("Contact:")
			for _, c := range *info.Contact {
				fmt.Printf("  %s: %s\n", c.Method, c.Info)
			}
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(mintInfoCmd)
}
