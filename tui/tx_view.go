package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type TxViewModel struct {
	transactions []TxEntry
	cursor       int
	detail       *TxDetailMsg
	showDetail   bool
	dirFilter    string // "", "incoming", "outgoing"
	loading      bool
	err          error
}

func NewTxViewModel() TxViewModel {
	return TxViewModel{}
}

func (m TxViewModel) Update(msg tea.Msg, cfg Config) (TxViewModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.showDetail {
			if msg.String() == "esc" || msg.String() == "backspace" || msg.String() == "q" {
				m.showDetail = false
				m.detail = nil
				return m, nil
			}
			return m, nil
		}
		switch msg.String() {
		case "j", "down":
			if m.cursor < len(m.transactions)-1 {
				m.cursor++
			}
			return m, nil
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil
		case "enter":
			if len(m.transactions) > 0 && m.cursor < len(m.transactions) {
				tx := m.transactions[m.cursor]
				m.loading = true
				return m, loadTxDetailCmd(cfg, tx.ID)
			}
		case "f":
			// Cycle filter: all -> incoming -> outgoing -> all
			switch m.dirFilter {
			case "":
				m.dirFilter = "incoming"
			case "incoming":
				m.dirFilter = "outgoing"
			default:
				m.dirFilter = ""
			}
			m.loading = true
			m.cursor = 0
			return m, loadTransactionsCmd(cfg, m.dirFilter)
		case "r":
			m.loading = true
			return m, loadTransactionsCmd(cfg, m.dirFilter)
		}

	case TxListMsg:
		m.loading = false
		if msg.Err != nil {
			m.err = msg.Err
			m.transactions = nil
		} else {
			m.err = nil
			m.transactions = msg.Transactions
			if m.cursor >= len(m.transactions) {
				m.cursor = max(0, len(m.transactions)-1)
			}
		}
		return m, nil

	case TxDetailMsg:
		m.loading = false
		if msg.Err != nil {
			m.err = msg.Err
		} else {
			m.err = nil
			m.detail = &msg
			m.showDetail = true
		}
		return m, nil
	}

	return m, nil
}

func (m TxViewModel) View(width, height int) string {
	var b strings.Builder

	b.WriteString(headingStyle.Render("Transactions"))
	b.WriteString("\n")

	if m.showDetail && m.detail != nil {
		return m.viewDetail(&b, width)
	}

	// Filter indicator
	filterLabel := "all"
	if m.dirFilter != "" {
		filterLabel = m.dirFilter
	}
	b.WriteString(dimStyle.Render("Filter: ") + subheadingStyle.Render(filterLabel))
	b.WriteString("\n\n")

	if m.loading {
		b.WriteString(dimStyle.Render("loading..."))
		return b.String()
	}

	if m.err != nil {
		b.WriteString(errorMsgStyle.Render("Error: " + m.err.Error()))
		return b.String()
	}

	if len(m.transactions) == 0 {
		b.WriteString(dimStyle.Render("No transactions."))
		b.WriteString("\n\n")
		b.WriteString(dimStyle.Render("f: filter  r: refresh  esc: back"))
		return b.String()
	}

	// Table header
	idW := 10
	timeW := 20
	dirW := 10
	amountW := 12
	header := tableHeaderStyle.Render(pad("ID", idW)) +
		tableHeaderStyle.Render(pad("Time", timeW)) +
		tableHeaderStyle.Render(pad("Dir", dirW)) +
		tableHeaderStyle.Render(pad("Amount", amountW))
	b.WriteString(header)
	b.WriteString("\n")

	// Show rows within visible area
	maxRows := max(height-10, 5)
	start := 0
	if m.cursor >= maxRows {
		start = m.cursor - maxRows + 1
	}
	end := min(start+maxRows, len(m.transactions))

	for i := start; i < end; i++ {
		tx := m.transactions[i]
		idStr := tx.ID
		if len(idStr) > 8 {
			idStr = idStr[:8]
		}
		ts := tx.Timestamp.Format(time.DateTime)

		var dirStyled string
		if tx.Direction == "incoming" {
			dirStyled = incomingStyle.Render(pad("+"+tx.Direction[:2], dirW))
		} else {
			dirStyled = outgoingStyle.Render(pad("-"+tx.Direction[:3], dirW))
		}

		style := tableRowStyle
		if i == m.cursor {
			style = tableCursorStyle
		} else if i%2 == 1 {
			style = tableRowDimStyle
		}

		row := style.Render(pad(idStr, idW)) +
			style.Render(pad(ts, timeW)) +
			dirStyled +
			style.Render(pad(fmt.Sprintf("%d", tx.Amount), amountW))
		b.WriteString(row)
		if tx.Memo != "" {
			b.WriteString(dimStyle.Render(" " + truncate(tx.Memo, 20)))
		}
		b.WriteString("\n")
	}

	if len(m.transactions) > maxRows {
		b.WriteString(dimStyle.Render(fmt.Sprintf("\n  showing %d-%d of %d", start+1, end, len(m.transactions))))
	}

	b.WriteString("\n\n")
	b.WriteString(dimStyle.Render("j/k: navigate  enter: details  f: filter  r: refresh  esc: back"))

	return b.String()
}

func (m TxViewModel) viewDetail(b *strings.Builder, width int) string {
	tx := m.detail.Entry

	b.WriteString("\n")
	b.WriteString(subheadingStyle.Render("Transaction Detail"))
	b.WriteString("\n\n")

	b.WriteString(labelStyle.Render("ID:") + valueStyle.Render(tx.ID))
	b.WriteString("\n")

	if tx.Direction == "incoming" {
		b.WriteString(labelStyle.Render("Direction:") + incomingStyle.Render(tx.Direction))
	} else {
		b.WriteString(labelStyle.Render("Direction:") + outgoingStyle.Render(tx.Direction))
	}
	b.WriteString("\n")

	b.WriteString(labelStyle.Render("Amount:") + bigNumberStyle.Render(fmt.Sprintf("%d", tx.Amount)))
	b.WriteString("\n")
	b.WriteString(labelStyle.Render("Fee:") + valueStyle.Render(fmt.Sprintf("%d", tx.Fee)))
	b.WriteString("\n")
	b.WriteString(labelStyle.Render("Unit:") + valueStyle.Render(tx.Unit))
	b.WriteString("\n")
	b.WriteString(labelStyle.Render("Mint:") + valueStyle.Render(truncate(tx.MintURL, width-20)))
	b.WriteString("\n")
	b.WriteString(labelStyle.Render("Time:") + valueStyle.Render(tx.Timestamp.Format(time.DateTime)))
	b.WriteString("\n")

	if tx.Memo != "" {
		b.WriteString(labelStyle.Render("Memo:") + valueStyle.Render(tx.Memo))
		b.WriteString("\n")
	}
	if m.detail.QuoteID != "" {
		b.WriteString(labelStyle.Render("Quote ID:") + valueStyle.Render(m.detail.QuoteID))
		b.WriteString("\n")
	}
	if m.detail.PayReq != "" {
		b.WriteString(labelStyle.Render("Pay Request:") + valueStyle.Render(truncate(m.detail.PayReq, width-20)))
		b.WriteString("\n")
	}
	if m.detail.PayProof != "" {
		b.WriteString(labelStyle.Render("Pay Proof:") + valueStyle.Render(truncate(m.detail.PayProof, width-20)))
		b.WriteString("\n")
	}
	if len(m.detail.Metadata) > 0 {
		b.WriteString("\n")
		b.WriteString(subheadingStyle.Render("Metadata"))
		b.WriteString("\n")
		for k, v := range m.detail.Metadata {
			b.WriteString(labelStyle.Render("  "+k+":") + valueStyle.Render(v))
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	b.WriteString(dimStyle.Render("esc/q: back to list"))

	return b.String()
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
