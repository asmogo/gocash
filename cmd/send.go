package cmd

import (
	"fmt"

	cdkffi "github.com/cashubtc/cdk-go/bindings/cdkffi"
	"github.com/spf13/cobra"
)

var sendCmd = &cobra.Command{
	Use:   "send",
	Short: "Send ecash tokens",
	Long:  "Prepare and finalize a send operation to produce a Cashu token that can be shared.",
}

// --- send token ---

var (
	sendAmount     uint64
	sendMemo       string
	sendIncludeFee bool
	sendOffline    bool
)

var sendTokenCmd = &cobra.Command{
	Use:   "token",
	Short: "Create a Cashu token to send",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		var sendKind cdkffi.SendKind
		if sendOffline {
			sendKind = cdkffi.SendKindOfflineExact{}
		} else {
			sendKind = cdkffi.SendKindOnlineExact{}
		}

		opts := cdkffi.SendOptions{
			AmountSplitTarget: cdkffi.SplitTargetNone{},
			SendKind:          sendKind,
			IncludeFee:        sendIncludeFee,
		}

		if sendMemo != "" {
			opts.Memo = &cdkffi.SendMemo{
				Memo:        sendMemo,
				IncludeMemo: true,
			}
		}

		prepared, err := wallet.PrepareSend(cdkffi.Amount{Value: sendAmount}, opts)
		if err != nil {
			return err
		}

		var memo *string
		if sendMemo != "" {
			memo = &sendMemo
		}

		token, err := prepared.Confirm(memo)
		if err != nil {
			return err
		}

		encoded := token.Encode()
		fmt.Println(encoded)
		return nil
	},
}

// --- send check-status ---

var sendCheckOpId string

var sendCheckStatusCmd = &cobra.Command{
	Use:   "check-status",
	Short: "Check if a pending send has been claimed",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		claimed, err := wallet.CheckSendStatus(sendCheckOpId)
		if err != nil {
			return err
		}

		if claimed {
			fmt.Println("send has been claimed")
		} else {
			fmt.Println("send has NOT been claimed")
		}
		return nil
	},
}

// --- send pending ---

var sendPendingCmd = &cobra.Command{
	Use:   "pending",
	Short: "List all pending send operations",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		ops, err := wallet.GetPendingSends()
		if err != nil {
			return err
		}

		if len(ops) == 0 {
			fmt.Println("no pending sends")
			return nil
		}

		for _, op := range ops {
			fmt.Println(op)
		}
		return nil
	},
}

// --- send revoke ---

var sendRevokeOpId string

var sendRevokeCmd = &cobra.Command{
	Use:   "revoke",
	Short: "Revoke a pending send operation and reclaim the proofs",
	RunE: func(cmd *cobra.Command, args []string) error {
		wallet, err := getWallet()
		if err != nil {
			return err
		}

		amount, err := wallet.RevokeSend(sendRevokeOpId)
		if err != nil {
			return err
		}

		fmt.Printf("revoked send, reclaimed amount: %d\n", amount.Value)
		return nil
	},
}

func init() {
	sendTokenCmd.Flags().Uint64Var(&sendAmount, "amount", 0, "amount to send")
	sendTokenCmd.Flags().StringVar(&sendMemo, "memo", "", "memo to include in the token")
	sendTokenCmd.Flags().BoolVar(&sendIncludeFee, "include-fee", false, "include fee in the amount")
	sendTokenCmd.Flags().BoolVar(&sendOffline, "offline", false, "use offline send (no swap)")
	_ = sendTokenCmd.MarkFlagRequired("amount")

	sendCheckStatusCmd.Flags().StringVar(&sendCheckOpId, "operation-id", "", "operation ID to check")
	_ = sendCheckStatusCmd.MarkFlagRequired("operation-id")

	sendRevokeCmd.Flags().StringVar(&sendRevokeOpId, "operation-id", "", "operation ID to revoke")
	_ = sendRevokeCmd.MarkFlagRequired("operation-id")

	sendCmd.AddCommand(sendTokenCmd)
	sendCmd.AddCommand(sendCheckStatusCmd)
	sendCmd.AddCommand(sendPendingCmd)
	sendCmd.AddCommand(sendRevokeCmd)
	rootCmd.AddCommand(sendCmd)
}
