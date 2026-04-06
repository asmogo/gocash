package tui

import "time"

// ── Notifications ───────────────────────────────────────────────────────────

type ClearNotificationMsg struct{}

// ── Clipboard ───────────────────────────────────────────────────────────────

type ClipboardMsg struct {
	Label string // what was copied ("token", "quote ID", etc.)
	Err   error
}

// ── Wallet switching ────────────────────────────────────────────────────────

type SwitchWalletMsg struct {
	MintURL string
	Unit    string
}

// ── Balance ─────────────────────────────────────────────────────────────────

type BalanceEntry struct {
	MintURL string
	Unit    string
	Amount  uint64
}

type BalancesLoadedMsg struct {
	Entries []BalanceEntry
	Err     error
}

type WalletBalanceMsg struct {
	MintURL  string
	Unit     string
	Total    uint64
	Pending  uint64
	Reserved uint64
	Err      error
}

// ── Send ────────────────────────────────────────────────────────────────────

type SendTokenResultMsg struct {
	Token string
	Err   error
}

// ── Receive ─────────────────────────────────────────────────────────────────

type TokenDecodedMsg struct {
	MintURL string
	Unit    string
	Value   uint64
	Memo    string
	Proofs  int
	Err     error
}

type ReceiveResultMsg struct {
	Amount uint64
	Err    error
}

// ── Mint ────────────────────────────────────────────────────────────────────

type MintQuoteResultMsg struct {
	ID      string
	Request string
	Amount  uint64
	State   string
	Expiry  uint64
	Err     error
}

type MintCheckResultMsg struct {
	ID      string
	State   string
	Amount  uint64
	Request string
	Err     error
}

type MintTokensResultMsg struct {
	ProofCount int
	Total      uint64
	Err        error
}

type MintPollTickMsg struct {
	QuoteID string
}

// ── Melt ────────────────────────────────────────────────────────────────────

type MeltQuoteResultMsg struct {
	ID         string
	Amount     uint64
	FeeReserve uint64
	State      string
	Expiry     uint64
	Request    string
	Err        error
}

type MeltPayResultMsg struct {
	QuoteID  string
	State    string
	Amount   uint64
	FeePaid  uint64
	Preimage string
	Err      error
}

// ── Transactions ────────────────────────────────────────────────────────────

type TxEntry struct {
	ID        string
	Direction string
	Amount    uint64
	Fee       uint64
	MintURL   string
	Unit      string
	Timestamp time.Time
	Memo      string
}

type TxListMsg struct {
	Transactions []TxEntry
	Err          error
}

type TxDetailMsg struct {
	Entry    TxEntry
	QuoteID  string
	PayReq   string
	PayProof string
	Metadata map[string]string
	Err      error
}

// ── Wallets ─────────────────────────────────────────────────────────────────

type WalletEntry struct {
	MintURL string
	Unit    string
}

type WalletListMsg struct {
	Wallets []WalletEntry
	Err     error
}

type InitWalletResultMsg struct {
	MintURL string
	Unit    string
	Err     error
}

type RemoveWalletResultMsg struct {
	Err error
}

// ── Keysets ──────────────────────────────────────────────────────────────────

type KeysetEntry struct {
	ID     string
	Unit   string
	Active bool
	FeePpk uint64
}

type KeysetsResultMsg struct {
	Keysets []KeysetEntry
	Err     error
}

// ── Mint Info ───────────────────────────────────────────────────────────────

type MintInfoMsg struct {
	Name        string
	Version     string
	Description string
	Pubkey      string
	Err         error
}

// ── Swap / Restore ──────────────────────────────────────────────────────────

type SwapResultMsg struct {
	ProofCount int
	Total      uint64
	Err        error
}

type RestoreResultMsg struct {
	Unspent uint64
	Spent   uint64
	Pending uint64
	Err     error
}
