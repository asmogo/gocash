package tui

import (
	"fmt"
	"time"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"

	cdkffi "github.com/cashubtc/cdk-go/bindings/cdkffi"
)

func copyToClipboard(content, label string) tea.Cmd {
	return func() tea.Msg {
		err := clipboard.WriteAll(content)
		return ClipboardMsg{Label: label, Err: err}
	}
}

// ── Config ──────────────────────────────────────────────────────────────────

type Config struct {
	DBPath             string
	DBUrl              string
	SupabaseURL        string
	SupabaseAnonKey    string
	SupabaseEncryption string
	Email              string
	Password           string
	Mnemonic           string
	MintURL            string
	Unit               string
}

// ── CDK helpers (mirrored from cmd package for TUI use) ─────────────────────

func parseCurrencyUnit(u string) cdkffi.CurrencyUnit {
	switch u {
	case "sat":
		return cdkffi.CurrencyUnitSat{}
	case "msat":
		return cdkffi.CurrencyUnitMsat{}
	case "usd":
		return cdkffi.CurrencyUnitUsd{}
	case "eur":
		return cdkffi.CurrencyUnitEur{}
	case "auth":
		return cdkffi.CurrencyUnitAuth{}
	default:
		return cdkffi.CurrencyUnitCustom{Unit: u}
	}
}

func unitName(unit cdkffi.CurrencyUnit) string {
	switch unit.(type) {
	case cdkffi.CurrencyUnitSat:
		return "sat"
	case cdkffi.CurrencyUnitMsat:
		return "msat"
	case cdkffi.CurrencyUnitUsd:
		return "usd"
	case cdkffi.CurrencyUnitEur:
		return "eur"
	case cdkffi.CurrencyUnitAuth:
		return "auth"
	case cdkffi.CurrencyUnitCustom:
		return unit.(cdkffi.CurrencyUnitCustom).Unit
	default:
		return "unknown"
	}
}

func quoteName(s cdkffi.QuoteState) string {
	switch s {
	case cdkffi.QuoteStateUnpaid:
		return "unpaid"
	case cdkffi.QuoteStatePaid:
		return "paid"
	case cdkffi.QuoteStatePending:
		return "pending"
	case cdkffi.QuoteStateIssued:
		return "issued"
	default:
		return "unknown"
	}
}

func directionName(d cdkffi.TransactionDirection) string {
	switch d {
	case cdkffi.TransactionDirectionIncoming:
		return "incoming"
	case cdkffi.TransactionDirectionOutgoing:
		return "outgoing"
	default:
		return "unknown"
	}
}

func parsePaymentMethod(method string) cdkffi.PaymentMethod {
	switch method {
	case "bolt11":
		return cdkffi.PaymentMethodBolt11{}
	case "bolt12":
		return cdkffi.PaymentMethodBolt12{}
	default:
		return cdkffi.PaymentMethodCustom{Method: method}
	}
}

func openStore(cfg Config) (cdkffi.WalletStore, error) {
	if cfg.SupabaseURL != "" {
		if cfg.SupabaseAnonKey == "" {
			return nil, fmt.Errorf("missing --anon-key for Supabase")
		}
		var db *cdkffi.WalletSupabaseDatabase
		var err error
		if cfg.Email != "" && cfg.Password != "" {
			db, err = cdkffi.WalletSupabaseDatabaseWithSupabaseAuth(cfg.SupabaseURL, cfg.SupabaseAnonKey)
			if err != nil {
				return nil, fmt.Errorf("init supabase auth: %w", err)
			}
			_, err = db.Signin(cfg.Email, cfg.Password)
			if err != nil {
				return nil, fmt.Errorf("supabase signin failed: %w", err)
			}
		} else {
			db, err = cdkffi.NewWalletSupabaseDatabase(cfg.SupabaseURL, cfg.SupabaseAnonKey)
			if err != nil {
				return nil, fmt.Errorf("init supabase database: %w", err)
			}
		}

		if cfg.SupabaseEncryption != "" {
			db.SetEncryptionPassword(cfg.SupabaseEncryption)
		} else if cfg.Password != "" {
			db.SetEncryptionPassword(cfg.Password)
		} else {
			db.SetEncryptionPassword(cfg.Mnemonic)
		}

		return cdkffi.WalletStoreCustom{Db: db}, nil
	}
	if cfg.DBUrl != "" {
		return cdkffi.WalletStorePostgres{Url: cfg.DBUrl}, nil
	}
	return cdkffi.WalletStoreSqlite{Path: cfg.DBPath}, nil
}

func openRepo(cfg Config) (*cdkffi.WalletRepository, error) {
	if cfg.Mnemonic == "" {
		return nil, fmt.Errorf("no mnemonic configured")
	}
	store, err := openStore(cfg)
	if err != nil {
		return nil, err
	}
	return cdkffi.NewWalletRepository(cfg.Mnemonic, store)
}

func openWallet(cfg Config) (*cdkffi.Wallet, error) {
	if cfg.MintURL == "" {
		return nil, fmt.Errorf("no mint URL configured — add one in Wallets")
	}
	repo, err := openRepo(cfg)
	if err != nil {
		return nil, err
	}
	u := parseCurrencyUnit(cfg.Unit)
	mintUrl := cdkffi.MintUrl{Url: cfg.MintURL}
	_ = repo.CreateWallet(mintUrl, &u, nil)
	return repo.GetWallet(mintUrl, u)
}

// ── Balance commands ────────────────────────────────────────────────────────

func loadBalancesCmd(cfg Config) tea.Cmd {
	return func() tea.Msg {
		repo, err := openRepo(cfg)
		if err != nil {
			return BalancesLoadedMsg{Err: err}
		}
		bals, err := repo.GetBalances()
		if err != nil {
			return BalancesLoadedMsg{Err: err}
		}
		entries := make([]BalanceEntry, 0, len(bals))
		for k, v := range bals {
			entries = append(entries, BalanceEntry{
				MintURL: k.MintUrl.Url,
				Unit:    unitName(k.Unit),
				Amount:  v.Value,
			})
		}
		return BalancesLoadedMsg{Entries: entries}
	}
}

func loadWalletBalanceCmd(cfg Config) tea.Cmd {
	return func() tea.Msg {
		wallet, err := openWallet(cfg)
		if err != nil {
			return WalletBalanceMsg{Err: err}
		}
		total, err := wallet.TotalBalance()
		if err != nil {
			return WalletBalanceMsg{Err: err}
		}
		pending, err := wallet.TotalPendingBalance()
		if err != nil {
			return WalletBalanceMsg{Err: err}
		}
		reserved, err := wallet.TotalReservedBalance()
		if err != nil {
			return WalletBalanceMsg{Err: err}
		}
		return WalletBalanceMsg{
			MintURL:  cfg.MintURL,
			Unit:     cfg.Unit,
			Total:    total.Value,
			Pending:  pending.Value,
			Reserved: reserved.Value,
		}
	}
}

// ── Send commands ───────────────────────────────────────────────────────────

func sendTokenCmd(cfg Config, amount uint64, memo string, includeFee, offline bool) tea.Cmd {
	return func() tea.Msg {
		wallet, err := openWallet(cfg)
		if err != nil {
			return SendTokenResultMsg{Err: err}
		}
		var sendKind cdkffi.SendKind
		if offline {
			sendKind = cdkffi.SendKindOfflineExact{}
		} else {
			sendKind = cdkffi.SendKindOnlineExact{}
		}
		opts := cdkffi.SendOptions{
			AmountSplitTarget: cdkffi.SplitTargetNone{},
			SendKind:          sendKind,
			IncludeFee:        includeFee,
		}
		if memo != "" {
			opts.Memo = &cdkffi.SendMemo{Memo: memo, IncludeMemo: true}
		}
		prepared, err := wallet.PrepareSend(cdkffi.Amount{Value: amount}, opts)
		if err != nil {
			return SendTokenResultMsg{Err: err}
		}
		var memoPtr *string
		if memo != "" {
			memoPtr = &memo
		}
		token, err := prepared.Confirm(memoPtr)
		if err != nil {
			return SendTokenResultMsg{Err: err}
		}
		return SendTokenResultMsg{Token: token.Encode()}
	}
}

// ── Receive commands ────────────────────────────────────────────────────────

func decodeTokenCmd(encoded string) tea.Cmd {
	return func() tea.Msg {
		token, err := cdkffi.TokenDecode(encoded)
		if err != nil {
			return TokenDecodedMsg{Err: err}
		}
		value, err := token.Value()
		if err != nil {
			return TokenDecodedMsg{Err: err}
		}
		var mintURL, unitStr, memo string
		if mu, err := token.MintUrl(); err == nil {
			mintURL = mu.Url
		}
		if u := token.Unit(); u != nil {
			unitStr = unitName(*u)
		}
		if m := token.Memo(); m != nil {
			memo = *m
		}
		var proofCount int
		if proofs, err := token.ProofsSimple(); err == nil {
			proofCount = len(proofs)
		}
		return TokenDecodedMsg{
			MintURL: mintURL,
			Unit:    unitStr,
			Value:   value.Value,
			Memo:    memo,
			Proofs:  proofCount,
		}
	}
}

func receiveTokenCmd(cfg Config, encoded string) tea.Cmd {
	return func() tea.Msg {
		wallet, err := openWallet(cfg)
		if err != nil {
			return ReceiveResultMsg{Err: err}
		}
		token, err := cdkffi.TokenDecode(encoded)
		if err != nil {
			return ReceiveResultMsg{Err: err}
		}
		opts := cdkffi.ReceiveOptions{AmountSplitTarget: cdkffi.SplitTargetNone{}}
		amount, err := wallet.Receive(token, opts)
		if err != nil {
			return ReceiveResultMsg{Err: err}
		}
		return ReceiveResultMsg{Amount: amount.Value}
	}
}

// ── Mint commands ───────────────────────────────────────────────────────────

func mintQuoteCmd(cfg Config, amount uint64, description, method string) tea.Cmd {
	return func() tea.Msg {
		wallet, err := openWallet(cfg)
		if err != nil {
			return MintQuoteResultMsg{Err: err}
		}
		pm := parsePaymentMethod(method)
		amt := cdkffi.Amount{Value: amount}
		var desc *string
		if description != "" {
			desc = &description
		}
		quote, err := wallet.MintQuote(pm, &amt, desc, nil)
		if err != nil {
			return MintQuoteResultMsg{Err: err}
		}
		return MintQuoteResultMsg{
			ID:      quote.Id,
			Request: quote.Request,
			Amount:  quote.Amount.Value,
			State:   quoteName(quote.State),
			Expiry:  quote.Expiry,
		}
	}
}

func mintCheckCmd(cfg Config, quoteID string) tea.Cmd {
	return func() tea.Msg {
		wallet, err := openWallet(cfg)
		if err != nil {
			return MintCheckResultMsg{Err: err}
		}
		quote, err := wallet.CheckMintQuote(quoteID)
		if err != nil {
			return MintCheckResultMsg{Err: err}
		}
		return MintCheckResultMsg{
			ID:      quote.Id,
			State:   quoteName(quote.State),
			Amount:  quote.Amount.Value,
			Request: quote.Request,
		}
	}
}

func mintTokensCmd(cfg Config, quoteID string) tea.Cmd {
	return func() tea.Msg {
		wallet, err := openWallet(cfg)
		if err != nil {
			return MintTokensResultMsg{Err: err}
		}
		proofs, err := wallet.Mint(quoteID, cdkffi.SplitTargetNone{}, nil)
		if err != nil {
			return MintTokensResultMsg{Err: err}
		}
		total, err := cdkffi.ProofsTotalAmount(proofs)
		if err != nil {
			return MintTokensResultMsg{ProofCount: len(proofs), Err: err}
		}
		return MintTokensResultMsg{ProofCount: len(proofs), Total: total.Value}
	}
}

func mintPollTickCmd(quoteID string) tea.Cmd {
	return tea.Tick(3*time.Second, func(time.Time) tea.Msg {
		return MintPollTickMsg{QuoteID: quoteID}
	})
}

// ── Melt commands ───────────────────────────────────────────────────────────

func meltQuoteCmd(cfg Config, request, method string) tea.Cmd {
	return func() tea.Msg {
		wallet, err := openWallet(cfg)
		if err != nil {
			return MeltQuoteResultMsg{Err: err}
		}
		pm := parsePaymentMethod(method)
		quote, err := wallet.MeltQuote(pm, request, nil, nil)
		if err != nil {
			return MeltQuoteResultMsg{Err: err}
		}
		return MeltQuoteResultMsg{
			ID:         quote.Id,
			Amount:     quote.Amount.Value,
			FeeReserve: quote.FeeReserve.Value,
			State:      quoteName(quote.State),
			Expiry:     quote.Expiry,
			Request:    quote.Request,
		}
	}
}

func meltPayCmd(cfg Config, quoteID string) tea.Cmd {
	return func() tea.Msg {
		wallet, err := openWallet(cfg)
		if err != nil {
			return MeltPayResultMsg{Err: err}
		}
		prepared, err := wallet.PrepareMelt(quoteID)
		if err != nil {
			return MeltPayResultMsg{Err: err}
		}
		result, err := prepared.Confirm()
		if err != nil {
			return MeltPayResultMsg{Err: err}
		}
		var preimage string
		if result.Preimage != nil {
			preimage = *result.Preimage
		}
		return MeltPayResultMsg{
			QuoteID:  result.QuoteId,
			State:    quoteName(result.State),
			Amount:   result.Amount.Value,
			FeePaid:  result.FeePaid.Value,
			Preimage: preimage,
		}
	}
}

// ── Transaction commands ────────────────────────────────────────────────────

func loadTransactionsCmd(cfg Config, dirFilter string) tea.Cmd {
	return func() tea.Msg {
		wallet, err := openWallet(cfg)
		if err != nil {
			return TxListMsg{Err: err}
		}
		var dir *cdkffi.TransactionDirection
		switch dirFilter {
		case "incoming", "in":
			d := cdkffi.TransactionDirectionIncoming
			dir = &d
		case "outgoing", "out":
			d := cdkffi.TransactionDirectionOutgoing
			dir = &d
		}
		txs, err := wallet.ListTransactions(dir)
		if err != nil {
			return TxListMsg{Err: err}
		}
		entries := make([]TxEntry, 0, len(txs))
		for _, tx := range txs {
			var memo string
			if tx.Memo != nil {
				memo = *tx.Memo
			}
			entries = append(entries, TxEntry{
				ID:        tx.Id.Hex,
				Direction: directionName(tx.Direction),
				Amount:    tx.Amount.Value,
				Fee:       tx.Fee.Value,
				MintURL:   tx.MintUrl.Url,
				Unit:      unitName(tx.Unit),
				Timestamp: time.Unix(int64(tx.Timestamp), 0),
				Memo:      memo,
			})
		}
		return TxListMsg{Transactions: entries}
	}
}

func loadTxDetailCmd(cfg Config, txID string) tea.Cmd {
	return func() tea.Msg {
		wallet, err := openWallet(cfg)
		if err != nil {
			return TxDetailMsg{Err: err}
		}
		tx, err := wallet.GetTransaction(cdkffi.TransactionId{Hex: txID})
		if err != nil {
			return TxDetailMsg{Err: err}
		}
		if tx == nil {
			return TxDetailMsg{Err: fmt.Errorf("transaction not found")}
		}
		var memo, quoteID, payReq, payProof string
		if tx.Memo != nil {
			memo = *tx.Memo
		}
		if tx.QuoteId != nil {
			quoteID = *tx.QuoteId
		}
		if tx.PaymentRequest != nil {
			payReq = *tx.PaymentRequest
		}
		if tx.PaymentProof != nil {
			payProof = *tx.PaymentProof
		}
		return TxDetailMsg{
			Entry: TxEntry{
				ID:        tx.Id.Hex,
				Direction: directionName(tx.Direction),
				Amount:    tx.Amount.Value,
				Fee:       tx.Fee.Value,
				MintURL:   tx.MintUrl.Url,
				Unit:      unitName(tx.Unit),
				Timestamp: time.Unix(int64(tx.Timestamp), 0),
				Memo:      memo,
			},
			QuoteID:  quoteID,
			PayReq:   payReq,
			PayProof: payProof,
			Metadata: tx.Metadata,
		}
	}
}

// ── Wallet management commands ──────────────────────────────────────────────

func loadWalletsCmd(cfg Config) tea.Cmd {
	return func() tea.Msg {
		repo, err := openRepo(cfg)
		if err != nil {
			return WalletListMsg{Err: err}
		}
		wallets := repo.GetWallets()
		entries := make([]WalletEntry, 0, len(wallets))
		for _, w := range wallets {
			entries = append(entries, WalletEntry{
				MintURL: w.MintUrl().Url,
				Unit:    unitName(w.Unit()),
			})
		}
		return WalletListMsg{Wallets: entries}
	}
}

func initWalletCmd(cfg Config, mintURL, unitStr string) tea.Cmd {
	return func() tea.Msg {
		if cfg.Mnemonic == "" {
			return InitWalletResultMsg{Err: fmt.Errorf("no mnemonic")}
		}
		store, err := openStore(cfg)
		if err != nil {
			return InitWalletResultMsg{Err: err}
		}
		repo, err := cdkffi.NewWalletRepository(cfg.Mnemonic, store)
		if err != nil {
			return InitWalletResultMsg{Err: err}
		}
		u := parseCurrencyUnit(unitStr)
		var tpc uint32 = 32
		err = repo.CreateWallet(cdkffi.MintUrl{Url: mintURL}, &u, &tpc)
		if err != nil {
			return InitWalletResultMsg{Err: err}
		}
		return InitWalletResultMsg{MintURL: mintURL, Unit: unitStr}
	}
}

func removeWalletCmd(cfg Config, mintURL, unitStr string) tea.Cmd {
	return func() tea.Msg {
		repo, err := openRepo(cfg)
		if err != nil {
			return RemoveWalletResultMsg{Err: err}
		}
		u := parseCurrencyUnit(unitStr)
		err = repo.RemoveWallet(cdkffi.MintUrl{Url: mintURL}, u)
		return RemoveWalletResultMsg{Err: err}
	}
}

// ── Keyset commands ─────────────────────────────────────────────────────────

func loadKeysetsCmd(cfg Config) tea.Cmd {
	return func() tea.Msg {
		wallet, err := openWallet(cfg)
		if err != nil {
			return KeysetsResultMsg{Err: err}
		}
		keysets, err := wallet.RefreshKeysets()
		if err != nil {
			return KeysetsResultMsg{Err: err}
		}
		entries := make([]KeysetEntry, 0, len(keysets))
		for _, ks := range keysets {
			entries = append(entries, KeysetEntry{
				ID:     ks.Id,
				Unit:   unitName(ks.Unit),
				Active: ks.Active,
				FeePpk: ks.InputFeePpk,
			})
		}
		return KeysetsResultMsg{Keysets: entries}
	}
}

// ── Mint info ───────────────────────────────────────────────────────────────

func loadMintInfoCmd(cfg Config) tea.Cmd {
	return func() tea.Msg {
		wallet, err := openWallet(cfg)
		if err != nil {
			return MintInfoMsg{Err: err}
		}
		info, err := wallet.FetchMintInfo()
		if err != nil {
			return MintInfoMsg{Err: err}
		}
		if info == nil {
			return MintInfoMsg{Err: fmt.Errorf("no mint info")}
		}
		var name, version, description, pubkey string
		if info.Name != nil {
			name = *info.Name
		}
		if info.Version != nil {
			version = info.Version.Name + " " + info.Version.Version
		}
		if info.Description != nil {
			description = *info.Description
		}
		if info.Pubkey != nil {
			pubkey = *info.Pubkey
		}
		return MintInfoMsg{
			Name:        name,
			Version:     version,
			Description: description,
			Pubkey:      pubkey,
		}
	}
}

// ── Swap ────────────────────────────────────────────────────────────────────

func swapCmd(cfg Config, includeFees bool) tea.Cmd {
	return func() tea.Msg {
		wallet, err := openWallet(cfg)
		if err != nil {
			return SwapResultMsg{Err: err}
		}
		proofs, err := wallet.GetProofsByStates([]cdkffi.ProofState{cdkffi.ProofStateUnspent})
		if err != nil {
			return SwapResultMsg{Err: err}
		}
		if len(proofs) == 0 {
			return SwapResultMsg{Err: fmt.Errorf("no unspent proofs")}
		}
		result, err := wallet.Swap(nil, cdkffi.SplitTargetNone{}, proofs, nil, includeFees)
		if err != nil {
			return SwapResultMsg{Err: err}
		}
		if result == nil {
			return SwapResultMsg{}
		}
		total, _ := cdkffi.ProofsTotalAmount(*result)
		return SwapResultMsg{ProofCount: len(*result), Total: total.Value}
	}
}

// ── Restore ─────────────────────────────────────────────────────────────────

func restoreCmd(cfg Config) tea.Cmd {
	return func() tea.Msg {
		wallet, err := openWallet(cfg)
		if err != nil {
			return RestoreResultMsg{Err: err}
		}
		restored, err := wallet.Restore()
		if err != nil {
			return RestoreResultMsg{Err: err}
		}
		return RestoreResultMsg{
			Unspent: restored.Unspent.Value,
			Spent:   restored.Spent.Value,
			Pending: restored.Pending.Value,
		}
	}
}
