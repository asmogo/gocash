package cmd

import (
	"encoding/hex"
	"fmt"

	cdkffi "github.com/cashubtc/cdk-go/bindings/cdkffi"
	"github.com/spf13/cobra"
)

var nostrCmd = &cobra.Command{
	Use:   "nostr",
	Short: "Nostr/npub.cash utilities",
}

// --- nostr derive-key ---

var nostrDeriveKeyCmd = &cobra.Command{
	Use:   "derive-key",
	Short: "Derive a Nostr secret key from the wallet mnemonic",
	RunE: func(cmd *cobra.Command, args []string) error {
		m, err := requireMnemonic()
		if err != nil {
			return err
		}

		entropy, err := cdkffi.MnemonicToEntropy(m)
		if err != nil {
			return fmt.Errorf("mnemonic to entropy: %w", err)
		}

		sk, err := cdkffi.NpubcashDeriveSecretKeyFromSeed(entropy)
		if err != nil {
			return fmt.Errorf("derive secret key: %w", err)
		}

		fmt.Printf("secret key: %s\n", sk)
		return nil
	},
}

// --- nostr pubkey ---

var nostrPubkeySecretKey string

var nostrPubkeyCmd = &cobra.Command{
	Use:   "pubkey",
	Short: "Get the public key for a Nostr secret key",
	RunE: func(cmd *cobra.Command, args []string) error {
		var sk string
		if nostrPubkeySecretKey != "" {
			sk = nostrPubkeySecretKey
		} else {
			m, err := requireMnemonic()
			if err != nil {
				return err
			}
			entropy, err := cdkffi.MnemonicToEntropy(m)
			if err != nil {
				return err
			}
			sk, err = cdkffi.NpubcashDeriveSecretKeyFromSeed(entropy)
			if err != nil {
				return err
			}
		}

		pk, err := cdkffi.NpubcashGetPubkey(sk)
		if err != nil {
			return err
		}

		fmt.Printf("pubkey: %s\n", pk)
		return nil
	},
}

// --- nostr entropy ---

var nostrEntropyCmd = &cobra.Command{
	Use:   "entropy",
	Short: "Convert mnemonic to entropy (hex)",
	RunE: func(cmd *cobra.Command, args []string) error {
		m, err := requireMnemonic()
		if err != nil {
			return err
		}

		entropy, err := cdkffi.MnemonicToEntropy(m)
		if err != nil {
			return err
		}

		fmt.Println(hex.EncodeToString(entropy))
		return nil
	},
}

func init() {
	nostrPubkeyCmd.Flags().StringVar(&nostrPubkeySecretKey, "secret-key", "", "hex-encoded secret key (derives from mnemonic if not provided)")

	nostrCmd.AddCommand(nostrDeriveKeyCmd)
	nostrCmd.AddCommand(nostrPubkeyCmd)
	nostrCmd.AddCommand(nostrEntropyCmd)
	rootCmd.AddCommand(nostrCmd)
}
