package cmd

import (
	"errors"
	"fmt"
	"os"

	cdkffi "github.com/cashubtc/cdk-go/bindings/cdkffi"
	"github.com/spf13/cobra"
)

var (
	dbPath             string
	dbURL              string
	supabaseURL        string
	supabaseAnonKey    string
	supabaseEncryption string
	email              string
	password           string
	mnemonic           string
	mintURL            string
	unit               string
	logLevel           string
)

var rootCmd = &cobra.Command{
	Use:   "gocash",
	Short: "Cashu wallet CLI powered by CDK",
	Long:  "A comprehensive command-line wallet for the Cashu protocol, built on the Cashu Development Kit (CDK) Go bindings.",
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if logLevel != "" {
			cdkffi.InitLogging(logLevel)
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&dbPath, "db", "wallet.db", "SQLite database path (use ':memory:' for in-memory)")
	rootCmd.PersistentFlags().StringVar(&dbURL, "db-url", "", "Postgres connection URL (overrides --db, e.g. postgres://user:pass@host/db)")
	rootCmd.PersistentFlags().StringVar(&supabaseURL, "supabase-url", "", "Supabase project URL (overrides --db-url)")
	rootCmd.PersistentFlags().StringVar(&supabaseAnonKey, "anon-key", "", "Supabase anonymous API key")
	rootCmd.PersistentFlags().StringVar(&supabaseEncryption, "encryption-key", "", "Supabase encryption password (optional, used to decrypt proofs)")
	rootCmd.PersistentFlags().StringVar(&email, "email", "", "Email for Supabase authentication")
	rootCmd.PersistentFlags().StringVar(&password, "password", "", "Password for Supabase authentication")
	rootCmd.PersistentFlags().StringVar(&mnemonic, "mnemonic", "", "wallet mnemonic (or set GOCASH_MNEMONIC)")
	rootCmd.PersistentFlags().StringVar(&mintURL, "mint", "", "mint URL")
	rootCmd.PersistentFlags().StringVar(&unit, "unit", "sat", "currency unit (sat, msat, usd, eur)")
	rootCmd.PersistentFlags().StringVar(&logLevel, "log-level", "", "log level (trace, debug, info, warn, error)")
}

func pickMnemonic() string {
	if mnemonic != "" {
		return mnemonic
	}
	return os.Getenv("GOCASH_MNEMONIC")
}

func requireMnemonic() (string, error) {
	m := pickMnemonic()
	if m == "" {
		return "", errors.New("missing mnemonic: pass --mnemonic or set GOCASH_MNEMONIC")
	}
	return m, nil
}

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

func currencyUnitName(unit cdkffi.CurrencyUnit) string {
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

// openStore returns a WalletStore backed by Supabase (--supabase-url), Postgres (--db-url),
// or SQLite (--db, supports ':memory:' for an in-memory database).
func openStore() (cdkffi.WalletStore, error) {
	if supabaseURL != "" {
		if supabaseAnonKey == "" {
			return nil, errors.New("missing --anon-key for Supabase")
		}
		var db *cdkffi.WalletSupabaseDatabase
		var err error
		if email != "" && password != "" {
			db, err = cdkffi.WalletSupabaseDatabaseWithSupabaseAuth(supabaseURL, supabaseAnonKey)
			if err != nil {
				return nil, fmt.Errorf("init supabase auth: %w", err)
			}
			_, err = db.Signin(email, password)
			if err != nil {
				return nil, fmt.Errorf("supabase signin failed: %w", err)
			}
		} else {
			db, err = cdkffi.NewWalletSupabaseDatabase(supabaseURL, supabaseAnonKey)
			if err != nil {
				return nil, fmt.Errorf("init supabase database: %w", err)
			}
		}

		// Set the encryption password if provided
		if supabaseEncryption != "" {
			db.SetEncryptionPassword(supabaseEncryption)
		} else if password != "" {
			// Fallback to login password
			db.SetEncryptionPassword(password)
		} else {
			// Fallback to mnemonic
			db.SetEncryptionPassword(pickMnemonic())
		}

		return cdkffi.WalletStoreCustom{Db: db}, nil
	}
	if dbURL != "" {
		return cdkffi.WalletStorePostgres{Url: dbURL}, nil
	}
	return cdkffi.WalletStoreSqlite{Path: dbPath}, nil
}

func openRepo() (*cdkffi.WalletRepository, error) {
	m, err := requireMnemonic()
	if err != nil {
		return nil, err
	}
	store, err := openStore()
	if err != nil {
		return nil, err
	}
	return cdkffi.NewWalletRepository(m, store)
}

func getWallet() (*cdkffi.Wallet, error) {
	if mintURL == "" {
		return nil, errors.New("missing --mint")
	}
	repo, err := openRepo()
	if err != nil {
		return nil, err
	}
	u := parseCurrencyUnit(unit)
	mintUrl := cdkffi.MintUrl{Url: mintURL}

	// CreateWallet registers the wallet in the in-memory repository.
	// A fresh WalletRepository instance doesn't auto-load wallets from the DB,
	// so we must call CreateWallet each session to make GetWallet work.
	_ = repo.CreateWallet(mintUrl, &u, nil)

	return repo.GetWallet(mintUrl, u)
}

func quoteStateName(s cdkffi.QuoteState) string {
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

func proofStateName(s cdkffi.ProofState) string {
	switch s {
	case cdkffi.ProofStateUnspent:
		return "unspent"
	case cdkffi.ProofStatePending:
		return "pending"
	case cdkffi.ProofStateSpent:
		return "spent"
	case cdkffi.ProofStateReserved:
		return "reserved"
	case cdkffi.ProofStatePendingSpent:
		return "pending-spent"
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

func txDirectionName(d cdkffi.TransactionDirection) string {
	switch d {
	case cdkffi.TransactionDirectionIncoming:
		return "incoming"
	case cdkffi.TransactionDirectionOutgoing:
		return "outgoing"
	default:
		return "unknown"
	}
}

func parseBitcoinNetwork(network string) cdkffi.BitcoinNetwork {
	switch network {
	case "testnet":
		return cdkffi.BitcoinNetworkTestnet
	case "signet":
		return cdkffi.BitcoinNetworkSignet
	case "regtest":
		return cdkffi.BitcoinNetworkRegtest
	default:
		return cdkffi.BitcoinNetworkBitcoin
	}
}
