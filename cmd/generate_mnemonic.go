package cmd

import (
	"fmt"

	cdkffi "github.com/cashubtc/cdk-go/bindings/cdkffi"
	"github.com/spf13/cobra"
)

var generateMnemonicCmd = &cobra.Command{
	Use:   "generate-mnemonic",
	Short: "Generate a new BIP-39 mnemonic",
	RunE: func(cmd *cobra.Command, args []string) error {
		m, err := cdkffi.GenerateMnemonic()
		if err != nil {
			return err
		}
		fmt.Println(m)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(generateMnemonicCmd)
}
