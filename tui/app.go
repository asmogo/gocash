package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ── Sections ────────────────────────────────────────────────────────────────

type section int

const (
	sectionDashboard section = iota
	sectionSend
	sectionReceive
	sectionMint
	sectionMelt
	sectionTransactions
	sectionWallets
	sectionCount
)

var sectionNames = [sectionCount]string{
	"Balance",
	"Send",
	"Receive",
	"Mint",
	"Melt",
	"History",
	"Wallets",
}

var sectionIcons = [sectionCount]string{
	"$",
	">",
	"<",
	"+",
	"-",
	"#",
	"@",
}

// ── App model ───────────────────────────────────────────────────────────────

type App struct {
	config Config

	width, height int
	ready         bool

	// Navigation
	activeSection section
	navFocused    bool

	// Sub-views
	dashboard DashboardModel
	send      SendModel
	receive   ReceiveModel
	mintView  MintViewModel
	meltView  MeltViewModel
	txView    TxViewModel
	wallets   WalletsViewModel

	// Shared
	spinner          spinner.Model
	help             help.Model
	showHelp         bool
	notification     string
	notificationType string // "success", "error", "warn"
}

func NewApp(cfg Config) App {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = spinnerStyle

	return App{
		config:     cfg,
		navFocused: true,
		dashboard:  NewDashboardModel(),
		send:       NewSendModel(),
		receive:    NewReceiveModel(),
		mintView:   NewMintViewModel(),
		meltView:   NewMeltViewModel(),
		txView:     NewTxViewModel(),
		wallets:    NewWalletsViewModel(),
		spinner:    s,
		help:       help.New(),
	}
}

func (m App) Init() tea.Cmd {
	cmds := []tea.Cmd{m.spinner.Tick}
	if m.config.Mnemonic != "" {
		cmds = append(cmds, loadBalancesCmd(m.config))
		if m.config.MintURL != "" {
			cmds = append(cmds, loadWalletBalanceCmd(m.config))
		}
	}
	return tea.Batch(cmds...)
}

func (m App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		m.help.Width = msg.Width
		return m, nil

	case tea.KeyMsg:
		// Always: quit
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		// Close help overlay
		if m.showHelp {
			m.showHelp = false
			return m, nil
		}

		// Navigation mode
		if m.navFocused {
			switch msg.String() {
			case "q":
				return m, tea.Quit
			case "?":
				m.showHelp = true
				return m, nil
			case "j", "down":
				m.activeSection = (m.activeSection + 1) % sectionCount
				return m, nil
			case "k", "up":
				m.activeSection = (m.activeSection - 1 + sectionCount) % sectionCount
				return m, nil
			case "enter", "l", "right":
				m.navFocused = false
				return m, m.enterSection()
			case "1", "2", "3", "4", "5", "6", "7":
				idx := int(msg.Runes[0] - '1')
				if section(idx) < sectionCount {
					m.activeSection = section(idx)
				}
				return m, nil
			}
			return m, nil
		}

		// Content mode: esc returns to nav
		if msg.String() == "esc" {
			// Let tx detail view handle its own esc first
			if m.activeSection == sectionTransactions && m.txView.showDetail {
				// pass through
			} else {
				m.navFocused = true
				return m, nil
			}
		}

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)

	case ClearNotificationMsg:
		m.notification = ""
		m.notificationType = ""
		return m, nil

	case SwitchWalletMsg:
		m.config.MintURL = msg.MintURL
		m.config.Unit = msg.Unit
		m.notification = fmt.Sprintf("Active: %s [%s]", truncate(msg.MintURL, 40), msg.Unit)
		m.notificationType = "success"
		return m, tea.Batch(
			clearNotification(3*time.Second),
			loadWalletBalanceCmd(m.config),
		)

	// ── Result messages routed to sub-views ──

	case BalancesLoadedMsg:
		m.dashboard, _ = m.dashboard.Update(msg)
		return m, nil

	case WalletBalanceMsg:
		m.dashboard, _ = m.dashboard.Update(msg)
		return m, nil

	case SendTokenResultMsg:
		m.send, _ = m.send.Update(msg, m.config)
		return m, nil

	case TokenDecodedMsg:
		m.receive, _ = m.receive.Update(msg, m.config)
		return m, nil

	case ReceiveResultMsg:
		m.receive, _ = m.receive.Update(msg, m.config)
		if msg.Err == nil {
			// Refresh balance after receive
			cmds = append(cmds, loadBalancesCmd(m.config))
			if m.config.MintURL != "" {
				cmds = append(cmds, loadWalletBalanceCmd(m.config))
			}
		}

	case MintPollTickMsg:
		var cmd tea.Cmd
		m.mintView, cmd = m.mintView.Update(msg, m.config)
		return m, cmd

	case MintQuoteResultMsg, MintCheckResultMsg, MintTokensResultMsg:
		var cmd tea.Cmd
		m.mintView, cmd = m.mintView.Update(msg, m.config)
		cmds = append(cmds, cmd)
		if r, ok := msg.(MintTokensResultMsg); ok {
			if r.Err == nil {
				cmds = append(cmds, loadBalancesCmd(m.config))
				if m.config.MintURL != "" {
					cmds = append(cmds, loadWalletBalanceCmd(m.config))
				}
			}
		}
		return m, tea.Batch(cmds...)

	case MeltQuoteResultMsg, MeltPayResultMsg:
		m.meltView, _ = m.meltView.Update(msg, m.config)
		if _, ok := msg.(MeltPayResultMsg); ok {
			r := msg.(MeltPayResultMsg)
			if r.Err == nil {
				cmds = append(cmds, loadBalancesCmd(m.config))
			}
		}
		return m, tea.Batch(cmds...)

	case TxListMsg, TxDetailMsg:
		m.txView, _ = m.txView.Update(msg, m.config)
		return m, nil

	case WalletListMsg:
		m.wallets, _ = m.wallets.Update(msg, m.config)
		return m, nil

	case InitWalletResultMsg:
		m.wallets, _ = m.wallets.Update(msg, m.config)
		if msg.Err == nil {
			m.notification = "Wallet initialized!"
			m.notificationType = "success"
			cmds = append(cmds, clearNotification(3*time.Second))
			// Auto-switch to the new wallet
			cmds = append(cmds, func() tea.Msg {
				return SwitchWalletMsg{MintURL: msg.MintURL, Unit: msg.Unit}
			})
		}
		return m, tea.Batch(cmds...)

	case RemoveWalletResultMsg:
		m.wallets, _ = m.wallets.Update(msg, m.config)
		return m, nil

	case KeysetsResultMsg:
		m.wallets, _ = m.wallets.Update(msg, m.config)
		return m, nil
	}

	// Delegate to active view in content mode
	if !m.navFocused {
		var cmd tea.Cmd
		switch m.activeSection {
		case sectionDashboard:
			m.dashboard, cmd = m.dashboard.Update(msg)
			// Handle refresh request from dashboard
			if km, ok := msg.(tea.KeyMsg); ok && km.String() == "r" {
				cmd = tea.Batch(loadBalancesCmd(m.config), loadWalletBalanceCmd(m.config))
			}
		case sectionSend:
			m.send, cmd = m.send.Update(msg, m.config)
		case sectionReceive:
			m.receive, cmd = m.receive.Update(msg, m.config)
		case sectionMint:
			m.mintView, cmd = m.mintView.Update(msg, m.config)
		case sectionMelt:
			m.meltView, cmd = m.meltView.Update(msg, m.config)
		case sectionTransactions:
			m.txView, cmd = m.txView.Update(msg, m.config)
		case sectionWallets:
			m.wallets, cmd = m.wallets.Update(msg, m.config)
		}
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

// enterSection is called when the user selects a section from nav
func (m *App) enterSection() tea.Cmd {
	switch m.activeSection {
	case sectionDashboard:
		m.dashboard.loading = true
		cmds := []tea.Cmd{loadBalancesCmd(m.config)}
		if m.config.MintURL != "" {
			cmds = append(cmds, loadWalletBalanceCmd(m.config))
		}
		return tea.Batch(cmds...)
	case sectionSend:
		m.send = m.send.Focus()
	case sectionReceive:
		m.receive = m.receive.Focus()
	case sectionMint:
		m.mintView = m.mintView.Focus()
	case sectionMelt:
		m.meltView = m.meltView.Focus()
	case sectionTransactions:
		m.txView.loading = true
		return loadTransactionsCmd(m.config, m.txView.dirFilter)
	case sectionWallets:
		m.wallets = m.wallets.Focus()
		m.wallets.loading = true
		return loadWalletsCmd(m.config)
	}
	return nil
}

// ── View ────────────────────────────────────────────────────────────────────

func (m App) View() string {
	if !m.ready {
		return "\n  Loading...\n"
	}

	if m.width < 50 || m.height < 15 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
			dimStyle.Render("Terminal too small.\nResize to at least 50x15."))
	}

	// Help overlay
	if m.showHelp {
		return m.viewHelp()
	}

	// Layout: title bar + (nav | content) + status bar
	titleBar := m.viewTitleBar()
	nav := m.viewNav()
	content := m.viewContent()
	statusBar := m.viewStatusBar()

	bodyHeight := m.height - 3 // title (1) + status (2)

	// Apply height constraints
	navRendered := navStyle.Height(bodyHeight).Render(nav)
	contentWidth := m.width - navWidth - 3 // border + padding
	if contentWidth < 10 {
		contentWidth = 10
	}
	contentRendered := contentStyle.
		Width(contentWidth).
		Height(bodyHeight).
		Render(content)

	body := lipgloss.JoinHorizontal(lipgloss.Top, navRendered, contentRendered)

	return lipgloss.JoinVertical(lipgloss.Left, titleBar, body, statusBar)
}

func (m App) viewTitleBar() string {
	title := titleStyle.Render(" GOCASH ") +
		dimStyle.Render("Cashu Wallet")

	right := ""
	if m.notification != "" {
		switch m.notificationType {
		case "success":
			right = successMsgStyle.Render(m.notification)
		case "error":
			right = errorMsgStyle.Render(m.notification)
		case "warn":
			right = warnMsgStyle.Render(m.notification)
		default:
			right = dimStyle.Render(m.notification)
		}
	}

	gap := m.width - lipgloss.Width(title) - lipgloss.Width(right) - 2
	if gap < 0 {
		gap = 0
	}

	return titleBarStyle.Width(m.width).Render(
		title + strings.Repeat(" ", gap) + right)
}

func (m App) viewNav() string {
	var b strings.Builder

	for i := 0; i < int(sectionCount); i++ {
		icon := sectionIcons[i]
		name := sectionNames[i]
		num := fmt.Sprintf("%d", i+1)

		if section(i) == m.activeSection {
			if m.navFocused {
				b.WriteString(navFocusedItemStyle.Render(
					fmt.Sprintf(" %s %s %s", icon, name, dimStyle.Render(num))))
			} else {
				b.WriteString(navActiveItemStyle.Render(
					fmt.Sprintf(" %s %s %s", icon, name, dimStyle.Render(num))))
			}
		} else {
			b.WriteString(navItemStyle.Render(
				fmt.Sprintf("  %s %s", icon, name)))
		}
		b.WriteString("\n")
	}

	return b.String()
}

func (m App) viewContent() string {
	w := m.width - navWidth - 8
	h := m.height - 6
	if w < 10 {
		w = 10
	}
	if h < 5 {
		h = 5
	}

	if m.config.Mnemonic == "" {
		return m.viewNoMnemonic()
	}

	switch m.activeSection {
	case sectionDashboard:
		return m.dashboard.View(w, h)
	case sectionSend:
		return m.send.View(w, h)
	case sectionReceive:
		return m.receive.View(w, h)
	case sectionMint:
		return m.mintView.View(w, h)
	case sectionMelt:
		return m.meltView.View(w, h)
	case sectionTransactions:
		return m.txView.View(w, h)
	case sectionWallets:
		return m.wallets.View(w, h)
	default:
		return dimStyle.Render("Select a section from the sidebar")
	}
}

func (m App) viewNoMnemonic() string {
	var b strings.Builder
	b.WriteString(headingStyle.Render("Welcome to GOCASH"))
	b.WriteString("\n\n")
	b.WriteString(errorMsgStyle.Render("No mnemonic configured."))
	b.WriteString("\n\n")
	b.WriteString(valueStyle.Render("Set your mnemonic to get started:"))
	b.WriteString("\n\n")
	b.WriteString(dimStyle.Render("  export GOCASH_MNEMONIC=\"your twelve word mnemonic phrase here\""))
	b.WriteString("\n\n")
	b.WriteString(dimStyle.Render("Or pass --mnemonic when launching:"))
	b.WriteString("\n\n")
	b.WriteString(dimStyle.Render("  gocash tui --mnemonic \"your twelve word phrase\""))
	b.WriteString("\n\n")
	b.WriteString(dimStyle.Render("Generate a new mnemonic:"))
	b.WriteString("\n\n")
	b.WriteString(dimStyle.Render("  gocash generate-mnemonic"))
	return b.String()
}

func (m App) viewStatusBar() string {
	var parts []string

	// DB
	var dbInfo string
	if m.config.SupabaseURL != "" {
		dbInfo = m.config.SupabaseURL
	} else if m.config.DBUrl != "" {
		dbInfo = m.config.DBUrl
	} else {
		dbInfo = m.config.DBPath
	}
	parts = append(parts, statusKeyStyle.Render("DB:")+" "+dbInfo)

	// Active mint
	if m.config.MintURL != "" {
		parts = append(parts, statusKeyStyle.Render("Mint:")+" "+truncate(m.config.MintURL, 35))
	} else {
		parts = append(parts, dimStyle.Render("no mint"))
	}

	// Unit
	parts = append(parts, statusKeyStyle.Render("Unit:")+" "+m.config.Unit)

	// Help hint
	parts = append(parts, dimStyle.Render("?: help"))

	return statusBarStyle.Width(m.width).Render(strings.Join(parts, "  |  "))
}

func (m App) viewHelp() string {
	var b strings.Builder

	b.WriteString("\n")
	b.WriteString(headingStyle.Render("  Keyboard Shortcuts"))
	b.WriteString("\n\n")

	helpItems := []struct{ key, desc string }{
		{"j/k, arrows", "Navigate"},
		{"1-7", "Jump to section"},
		{"enter, l", "Enter section"},
		{"esc", "Back to sidebar"},
		{"tab", "Next field"},
		{"shift+tab", "Previous field"},
		{"enter", "Submit / toggle"},
		{"space", "Toggle checkbox"},
		{"r", "Refresh data"},
		{"f", "Filter (transactions)"},
		{"d", "Delete (wallets)"},
		{"q, ctrl+c", "Quit"},
		{"?", "Toggle this help"},
	}

	for _, item := range helpItems {
		b.WriteString("  ")
		b.WriteString(helpKeyStyle.Render(pad(item.key, 16)))
		b.WriteString(helpDescStyle.Render(item.desc))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(dimStyle.Render("  Press any key to close"))

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, b.String())
}

// ── Run ─────────────────────────────────────────────────────────────────────

func Run(cfg Config) error {
	p := tea.NewProgram(
		NewApp(cfg),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)
	_, err := p.Run()
	return err
}
