package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type meltTab int

const (
	meltTabQuote meltTab = iota
	meltTabPay
	meltTabCount
)

type MeltViewModel struct {
	activeTab meltTab

	// Quote tab
	quoteRequest textinput.Model
	quoteMethod  string // bolt11 or bolt12
	quoteFocus   int    // 0=request, 1=method, 2=submit
	quoteResult  *MeltQuoteResultMsg

	// Pay tab
	payQuoteID textinput.Model
	payFocus   int // 0=id, 1=submit
	payResult  *MeltPayResultMsg

	loading bool
	err     error
}

func NewMeltViewModel() MeltViewModel {
	qr := textinput.New()
	qr.Placeholder = "bolt11 invoice or payment request"
	qr.CharLimit = 2000
	qr.Width = 50

	pq := textinput.New()
	pq.Placeholder = "quote ID"
	pq.CharLimit = 100
	pq.Width = 50

	return MeltViewModel{
		quoteRequest: qr,
		quoteMethod:  "bolt11",
		payQuoteID:   pq,
	}
}

func (m MeltViewModel) Focus() MeltViewModel {
	m.err = nil
	m.quoteRequest.Blur()
	m.payQuoteID.Blur()
	switch m.activeTab {
	case meltTabQuote:
		m.quoteRequest.Focus()
		m.quoteFocus = 0
	case meltTabPay:
		m.payQuoteID.Focus()
		m.payFocus = 0
	}
	return m
}

func (m MeltViewModel) Update(msg tea.Msg, cfg Config) (MeltViewModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Tab switching at top level
		switch msg.String() {
		case "left":
			if m.isTopLevel() {
				m.activeTab = (m.activeTab - 1 + meltTabCount) % meltTabCount
				m = m.Focus()
				return m, nil
			}
		case "right":
			if m.isTopLevel() {
				m.activeTab = (m.activeTab + 1) % meltTabCount
				m = m.Focus()
				return m, nil
			}
		}

		// Navigation / action keys only — everything else falls through to text input
		switch msg.String() {
		case "tab", "shift+tab", "down", "up", "enter", " ":
			return m.handleTabKeys(msg, cfg)
		}

	case MeltQuoteResultMsg:
		m.loading = false
		if msg.Err != nil {
			m.err = msg.Err
		} else {
			m.err = nil
			m.quoteResult = &msg
		}
		return m, nil

	case MeltPayResultMsg:
		m.loading = false
		if msg.Err != nil {
			m.err = msg.Err
		} else {
			m.err = nil
			m.payResult = &msg
		}
		return m, nil
	}

	// Forward all other messages (character keys, backspace, arrows, etc.) to the focused text input
	var cmd tea.Cmd
	switch m.activeTab {
	case meltTabQuote:
		if m.quoteFocus == 0 {
			m.quoteRequest, cmd = m.quoteRequest.Update(msg)
		}
	case meltTabPay:
		if m.payFocus == 0 {
			m.payQuoteID, cmd = m.payQuoteID.Update(msg)
		}
	}
	return m, cmd
}

func (m MeltViewModel) isTopLevel() bool {
	switch m.activeTab {
	case meltTabQuote:
		return m.quoteFocus == 0 && !m.quoteRequest.Focused()
	case meltTabPay:
		return m.payFocus == 0 && !m.payQuoteID.Focused()
	}
	return true
}

func (m MeltViewModel) handleTabKeys(msg tea.KeyMsg, cfg Config) (MeltViewModel, tea.Cmd) {
	switch m.activeTab {
	case meltTabQuote:
		switch msg.String() {
		case "tab", "down":
			m.quoteFocus = (m.quoteFocus + 1) % 3
			m.quoteRequest.Blur()
			if m.quoteFocus == 0 {
				m.quoteRequest.Focus()
			}
			return m, nil
		case "up":
			m.quoteFocus = (m.quoteFocus - 1 + 3) % 3
			m.quoteRequest.Blur()
			if m.quoteFocus == 0 {
				m.quoteRequest.Focus()
			}
			return m, nil
		case "enter":
			if m.quoteFocus == 1 {
				if m.quoteMethod == "bolt11" {
					m.quoteMethod = "bolt12"
				} else {
					m.quoteMethod = "bolt11"
				}
				return m, nil
			}
			if m.quoteFocus == 2 {
				return m.submitQuote(cfg)
			}
		case " ":
			if m.quoteFocus == 1 {
				if m.quoteMethod == "bolt11" {
					m.quoteMethod = "bolt12"
				} else {
					m.quoteMethod = "bolt11"
				}
				return m, nil
			}
		}

	case meltTabPay:
		switch msg.String() {
		case "tab", "down":
			m.payFocus = (m.payFocus + 1) % 2
			m.payQuoteID.Blur()
			if m.payFocus == 0 {
				m.payQuoteID.Focus()
			}
			return m, nil
		case "up":
			m.payFocus = (m.payFocus - 1 + 2) % 2
			m.payQuoteID.Blur()
			if m.payFocus == 0 {
				m.payQuoteID.Focus()
			}
			return m, nil
		case "enter":
			if m.payFocus == 1 {
				return m.submitPay(cfg)
			}
		}
	}
	return m, nil
}

func (m MeltViewModel) submitQuote(cfg Config) (MeltViewModel, tea.Cmd) {
	req := strings.TrimSpace(m.quoteRequest.Value())
	if req == "" {
		m.err = fmt.Errorf("payment request required")
		return m, nil
	}
	m.loading = true
	m.err = nil
	m.quoteResult = nil
	return m, meltQuoteCmd(cfg, req, m.quoteMethod)
}

func (m MeltViewModel) submitPay(cfg Config) (MeltViewModel, tea.Cmd) {
	id := strings.TrimSpace(m.payQuoteID.Value())
	if id == "" {
		m.err = fmt.Errorf("quote ID required")
		return m, nil
	}
	m.loading = true
	m.err = nil
	m.payResult = nil
	return m, meltPayCmd(cfg, id)
}

func (m MeltViewModel) View(width, _ int) string {
	var b strings.Builder

	b.WriteString(headingStyle.Render("Melt"))
	b.WriteString("\n\n")

	// Tab bar
	tabs := []string{"Quote", "Pay"}
	for i, t := range tabs {
		if meltTab(i) == m.activeTab {
			b.WriteString(activeTabStyle.Render(t))
		} else {
			b.WriteString(tabStyle.Render(t))
		}
	}
	b.WriteString("\n\n")

	switch m.activeTab {
	case meltTabQuote:
		m.viewQuote(&b, width)
	case meltTabPay:
		m.viewPay(&b, width)
	}

	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(errorMsgStyle.Render("Error: " + m.err.Error()))
	}

	if m.loading {
		b.WriteString("\n")
		b.WriteString(dimStyle.Render("processing..."))
	}

	b.WriteString("\n\n")
	b.WriteString(dimStyle.Render("left/right: switch tabs  tab: fields  enter: submit  esc: back"))

	return b.String()
}

func (m MeltViewModel) viewQuote(b *strings.Builder, width int) {
	b.WriteString(inputLabelStyle.Render("Request:") + m.quoteRequest.View())
	b.WriteString("\n\n")

	cursor := "  "
	if m.quoteFocus == 1 {
		cursor = subheadingStyle.Render("> ")
	}
	b.WriteString(cursor + inputLabelStyle.Render("Method:") + valueStyle.Render(m.quoteMethod))
	b.WriteString("\n\n")

	if m.quoteFocus == 2 {
		b.WriteString(buttonFocusedStyle.Render(" Get Quote "))
	} else {
		b.WriteString(buttonStyle.Render(" Get Quote "))
	}

	if m.quoteResult != nil {
		b.WriteString("\n\n")
		b.WriteString(hDivider(min(width-4, 50)))
		b.WriteString("\n")
		b.WriteString(subheadingStyle.Render("Melt Quote"))
		b.WriteString("\n\n")
		b.WriteString(labelStyle.Render("Quote ID:") + valueStyle.Render(m.quoteResult.ID))
		b.WriteString("\n")
		b.WriteString(labelStyle.Render("Amount:") + valueStyle.Render(fmt.Sprintf("%d", m.quoteResult.Amount)))
		b.WriteString("\n")
		b.WriteString(labelStyle.Render("Fee reserve:") + valueStyle.Render(fmt.Sprintf("%d", m.quoteResult.FeeReserve)))
		b.WriteString("\n")
		b.WriteString(labelStyle.Render("State:") + valueStyle.Render(m.quoteResult.State))
		b.WriteString("\n")
		b.WriteString(labelStyle.Render("Expiry:") + valueStyle.Render(fmt.Sprintf("%d", m.quoteResult.Expiry)))
	}
}

func (m MeltViewModel) viewPay(b *strings.Builder, width int) {
	b.WriteString(inputLabelStyle.Render("Quote ID:") + m.payQuoteID.View())
	b.WriteString("\n\n")

	if m.payFocus == 1 {
		b.WriteString(buttonFocusedStyle.Render(" Pay "))
	} else {
		b.WriteString(buttonStyle.Render(" Pay "))
	}

	if m.payResult != nil {
		b.WriteString("\n\n")
		b.WriteString(hDivider(min(width-4, 50)))
		b.WriteString("\n")
		b.WriteString(subheadingStyle.Render("Payment Result"))
		b.WriteString("\n\n")
		b.WriteString(labelStyle.Render("Quote ID:") + valueStyle.Render(m.payResult.QuoteID))
		b.WriteString("\n")
		b.WriteString(labelStyle.Render("State:") + valueStyle.Render(m.payResult.State))
		b.WriteString("\n")
		b.WriteString(labelStyle.Render("Amount:") + valueStyle.Render(fmt.Sprintf("%d", m.payResult.Amount)))
		b.WriteString("\n")
		b.WriteString(labelStyle.Render("Fee paid:") + valueStyle.Render(fmt.Sprintf("%d", m.payResult.FeePaid)))
		if m.payResult.Preimage != "" {
			b.WriteString("\n")
			b.WriteString(labelStyle.Render("Preimage:") + valueStyle.Render(truncate(m.payResult.Preimage, width-20)))
		}
	}
}
