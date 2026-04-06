package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Authentication management",
}

// --- auth set-cat ---

var authCatToken string

var authSetCatCmd = &cobra.Command{
	Use:   "set-cat",
	Short: "Set Clear Auth Token (CAT) for authentication",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		err = wallet.SetCat(authCatToken)
		if err != nil {
			return err
		}

		fmt.Println("CAT set successfully")
		return nil
	},
}

// --- auth set-refresh-token ---

var authRefreshToken string

var authSetRefreshTokenCmd = &cobra.Command{
	Use:   "set-refresh-token",
	Short: "Set refresh token for authentication",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		err = wallet.SetRefreshToken(authRefreshToken)
		if err != nil {
			return err
		}

		fmt.Println("refresh token set successfully")
		return nil
	},
}

// --- auth refresh ---

var authRefreshCmd = &cobra.Command{
	Use:   "refresh",
	Short: "Refresh the access token using stored refresh token",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		err = wallet.RefreshAccessToken()
		if err != nil {
			return err
		}

		fmt.Println("access token refreshed")
		return nil
	},
}

// --- auth blind-auth-proofs ---

var authBlindProofsCmd = &cobra.Command{
	Use:   "blind-auth-proofs",
	Short: "List unspent blind auth proofs",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		proofs, err := wallet.GetUnspentAuthProofs()
		if err != nil {
			return err
		}

		if len(proofs) == 0 {
			fmt.Println("no unspent auth proofs")
			return nil
		}

		for i, p := range proofs {
			fmt.Printf("[%d] Keyset: %s  Y: %s\n", i+1, p.KeysetId, p.Y)
		}
		return nil
	},
}

func init() {
	authSetCatCmd.Flags().StringVar(&authCatToken, "token", "", "Clear Auth Token value")
	_ = authSetCatCmd.MarkFlagRequired("token")

	authSetRefreshTokenCmd.Flags().StringVar(&authRefreshToken, "token", "", "refresh token value")
	_ = authSetRefreshTokenCmd.MarkFlagRequired("token")

	authCmd.AddCommand(authSetCatCmd)
	authCmd.AddCommand(authSetRefreshTokenCmd)
	authCmd.AddCommand(authRefreshCmd)
	authCmd.AddCommand(authBlindProofsCmd)
	rootCmd.AddCommand(authCmd)
}
