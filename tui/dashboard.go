package tui

import (
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type DashboardModel struct {
	balances []BalanceEntry
	detail   *WalletBalanceMsg
	loading  bool
	err      error
}

func NewDashboardModel() DashboardModel {
	return DashboardModel{loading: true}
}

func (m DashboardModel) Update(msg tea.Msg) (DashboardModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "r" {
			m.loading = true
			return m, nil // parent handles the refresh command
		}
	case BalancesLoadedMsg:
		m.loading = false
		if msg.Err != nil {
			m.err = msg.Err
			m.balances = nil
		} else {
			m.err = nil
			m.balances = msg.Entries
		}
	case WalletBalanceMsg:
		if msg.Err == nil {
			m.detail = &msg
		}
	}
	return m, nil
}

func (m DashboardModel) View(width, _ int) string {
	var b strings.Builder

	b.WriteString(headingStyle.Render("Balance Overview"))
	b.WriteString("\n")

	if m.loading {
		b.WriteString(dimStyle.Render("loading..."))
		return b.String()
	}

	if m.err != nil {
		b.WriteString(errorMsgStyle.Render("Error: " + m.err.Error()))
		return b.String()
	}

	if len(m.balances) == 0 {
		b.WriteString(dimStyle.Render("No wallets configured."))
		b.WriteString("\n\n")
		b.WriteString(dimStyle.Render("Go to Wallets to initialize one."))
		return b.String()
	}

	// Total across all wallets
	var total uint64
	for _, e := range m.balances {
		total += e.Amount
	}
	b.WriteString(bigNumberStyle.Render(fmtAmt(total)))
	b.WriteString(dimStyle.Render(" total across all wallets"))
	b.WriteString("\n\n")

	// Detail for active wallet
	if m.detail != nil {
		b.WriteString(subheadingStyle.Render("Active Wallet"))
		b.WriteString("\n")
		b.WriteString(labelStyle.Render("Mint:") + valueStyle.Render(truncate(m.detail.MintURL, width-20)))
		b.WriteString("\n")
		b.WriteString(labelStyle.Render("Unit:") + valueStyle.Render(m.detail.Unit))
		b.WriteString("\n")
		b.WriteString(labelStyle.Render("Total:") + valueStyle.Render(fmtAmt(m.detail.Total)))
		b.WriteString("\n")
		b.WriteString(labelStyle.Render("Pending:") + warnMsgStyle.Render(fmtAmt(m.detail.Pending)))
		b.WriteString("\n")
		b.WriteString(labelStyle.Render("Reserved:") + dimStyle.Render(fmtAmt(m.detail.Reserved)))
		b.WriteString("\n\n")
	}

	// Balance table
	b.WriteString(hDivider(min(width-2, 70)))
	b.WriteString("\n")
	b.WriteString(subheadingStyle.Render("All Balances"))
	b.WriteString("\n\n")

	// Table header
	mintW := min(width-30, 50)
	header := tableHeaderStyle.Render(pad("Mint", mintW)) +
		tableHeaderStyle.Render(pad("Unit", 8)) +
		tableHeaderStyle.Render(pad("Amount", 14))
	b.WriteString(header)
	b.WriteString("\n")

	// Sort by mint URL
	sorted := make([]BalanceEntry, len(m.balances))
	copy(sorted, m.balances)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].MintURL == sorted[j].MintURL {
			return sorted[i].Unit < sorted[j].Unit
		}
		return sorted[i].MintURL < sorted[j].MintURL
	})

	for i, e := range sorted {
		style := tableRowStyle
		if i%2 == 1 {
			style = tableRowDimStyle
		}
		row := style.Render(pad(truncate(e.MintURL, mintW), mintW)) +
			style.Render(pad(e.Unit, 8)) +
			style.Render(pad(fmtAmt(e.Amount), 14))
		b.WriteString(row)
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(dimStyle.Render("r: refresh  esc: back"))

	return b.String()
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
