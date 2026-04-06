package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	qrcode "github.com/skip2/go-qrcode"
)

type mintTab int

const (
	mintTabQuote mintTab = iota
	mintTabCheck
	mintTabTokens
	mintTabCount
)

type MintViewModel struct {
	activeTab mintTab

	// Quote tab
	quoteAmount textinput.Model
	quoteDesc   textinput.Model
	quoteMethod string // bolt11 or bolt12
	quoteFocus  int    // 0=amount, 1=desc, 2=method, 3=submit, 4=mint-button (after paid)
	quoteResult *MintQuoteResultMsg
	quoteQR     string // rendered QR code string
	polling     bool   // auto-polling for payment
	pollCount   int    // number of polls so far
	quotePaid   bool   // true when quote state changed to paid

	// Minting from quote tab (after payment detected)
	minted       bool
	tokensResult *MintTokensResultMsg

	// Check tab
	checkQuoteID textinput.Model
	checkFocus   int // 0=id, 1=submit
	checkResult  *MintCheckResultMsg

	// Tokens tab
	tokensQuoteID textinput.Model
	tokensFocus   int // 0=id, 1=submit
	tokensResult2 *MintTokensResultMsg

	loading bool
	err     error
}

func NewMintViewModel() MintViewModel {
	qa := textinput.New()
	qa.Placeholder = "amount"
	qa.CharLimit = 20
	qa.Width = 20

	qd := textinput.New()
	qd.Placeholder = "description (optional)"
	qd.CharLimit = 200
	qd.Width = 40

	cq := textinput.New()
	cq.Placeholder = "quote ID"
	cq.CharLimit = 100
	cq.Width = 50

	tq := textinput.New()
	tq.Placeholder = "quote ID"
	tq.CharLimit = 100
	tq.Width = 50

	return MintViewModel{
		quoteAmount:   qa,
		quoteDesc:     qd,
		quoteMethod:   "bolt11",
		checkQuoteID:  cq,
		tokensQuoteID: tq,
	}
}

func (m MintViewModel) Focus() MintViewModel {
	m.err = nil
	m.blurAll()
	switch m.activeTab {
	case mintTabQuote:
		m.quoteAmount.Focus()
		m.quoteFocus = 0
	case mintTabCheck:
		m.checkQuoteID.Focus()
		m.checkFocus = 0
	case mintTabTokens:
		m.tokensQuoteID.Focus()
		m.tokensFocus = 0
	}
	return m
}

func (m *MintViewModel) blurAll() {
	m.quoteAmount.Blur()
	m.quoteDesc.Blur()
	m.checkQuoteID.Blur()
	m.tokensQuoteID.Blur()
}

func (m MintViewModel) Update(msg tea.Msg, cfg Config) (MintViewModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Tab switching at top level
		switch msg.String() {
		case "left":
			if m.isTopLevel() {
				m.activeTab = (m.activeTab - 1 + mintTabCount) % mintTabCount
				m = m.Focus()
				return m, nil
			}
		case "right":
			if m.isTopLevel() {
				m.activeTab = (m.activeTab + 1) % mintTabCount
				m = m.Focus()
				return m, nil
			}
		}

		// Reset to new quote form
		if msg.String() == "n" && m.activeTab == mintTabQuote && m.quoteResult != nil {
			m.quoteResult = nil
			m.quoteQR = ""
			m.quotePaid = false
			m.minted = false
			m.tokensResult = nil
			m.polling = false
			m.quoteFocus = 0
			m.err = nil
			m.blurAll()
			m.quoteAmount.Focus()
			return m, nil
		}

		// Navigation / action keys only — everything else falls through to text input
		switch msg.String() {
		case "tab", "shift+tab", "down", "up", "enter", " ":
			return m.handleTabKeys(msg, cfg)
		}

	case MintQuoteResultMsg:
		m.loading = false
		if msg.Err != nil {
			m.err = msg.Err
		} else {
			m.err = nil
			m.quoteResult = &msg
			m.quotePaid = false
			m.minted = false
			m.tokensResult = nil
			m.quoteQR = renderQR(msg.Request)
			// Start polling if unpaid
			if msg.State == "unpaid" || msg.State == "pending" {
				m.polling = true
				m.pollCount = 0
				return m, mintPollTickCmd(msg.ID)
			}
			if msg.State == "paid" || msg.State == "issued" {
				m.quotePaid = true
				m.quoteFocus = 4
			}
		}
		return m, nil

	case MintPollTickMsg:
		// Only poll if we're still on quote tab, have a result, and it's unpaid
		if m.activeTab != mintTabQuote || m.quoteResult == nil || m.quotePaid || !m.polling {
			m.polling = false
			return m, nil
		}
		if msg.QuoteID != m.quoteResult.ID {
			return m, nil // stale poll
		}
		m.pollCount++
		// Stop after 200 polls (~10 minutes)
		if m.pollCount > 200 {
			m.polling = false
			return m, nil
		}
		// Fire a check and schedule the next poll
		return m, tea.Batch(
			mintCheckCmd(cfg, msg.QuoteID),
			mintPollTickCmd(msg.QuoteID),
		)

	case MintCheckResultMsg:
		m.loading = false
		if msg.Err != nil {
			// On the quote tab, swallow check errors silently during polling
			if m.activeTab == mintTabQuote && m.polling {
				return m, nil
			}
			m.err = msg.Err
		} else {
			m.err = nil
			// Route to the right tab
			if m.activeTab == mintTabQuote && m.quoteResult != nil && msg.ID == m.quoteResult.ID {
				// Update quote state in-place
				m.quoteResult.State = msg.State
				if msg.State == "paid" || msg.State == "issued" {
					m.quotePaid = true
					m.polling = false
					m.quoteFocus = 4 // focus on mint button
					m.blurAll()
				}
			} else {
				m.checkResult = &msg
			}
		}
		return m, nil

	case MintTokensResultMsg:
		m.loading = false
		if msg.Err != nil {
			m.err = msg.Err
		} else {
			m.err = nil
			// Route based on which tab triggered it
			if m.activeTab == mintTabQuote {
				m.tokensResult = &msg
				m.minted = true
			} else {
				m.tokensResult2 = &msg
			}
		}
		return m, nil
	}

	// Forward all other messages (character keys, backspace, arrows, etc.) to the focused text input
	var cmd tea.Cmd
	switch m.activeTab {
	case mintTabQuote:
		if m.quoteFocus == 0 {
			m.quoteAmount, cmd = m.quoteAmount.Update(msg)
		} else if m.quoteFocus == 1 {
			m.quoteDesc, cmd = m.quoteDesc.Update(msg)
		}
	case mintTabCheck:
		if m.checkFocus == 0 {
			m.checkQuoteID, cmd = m.checkQuoteID.Update(msg)
		}
	case mintTabTokens:
		if m.tokensFocus == 0 {
			m.tokensQuoteID, cmd = m.tokensQuoteID.Update(msg)
		}
	}
	return m, cmd
}

func (m MintViewModel) isTopLevel() bool {
	switch m.activeTab {
	case mintTabQuote:
		return m.quoteFocus == 0 && !m.quoteAmount.Focused()
	case mintTabCheck:
		return m.checkFocus == 0 && !m.checkQuoteID.Focused()
	case mintTabTokens:
		return m.tokensFocus == 0 && !m.tokensQuoteID.Focused()
	}
	return true
}

func (m MintViewModel) handleTabKeys(msg tea.KeyMsg, cfg Config) (MintViewModel, tea.Cmd) {
	switch m.activeTab {
	case mintTabQuote:
		maxFocus := 3
		if m.quotePaid && !m.minted {
			maxFocus = 4 // include mint button
		}
		switch msg.String() {
		case "tab", "down":
			m.quoteFocus = (m.quoteFocus + 1) % (maxFocus + 1)
			m.blurAll()
			if m.quoteFocus == 0 {
				m.quoteAmount.Focus()
			} else if m.quoteFocus == 1 {
				m.quoteDesc.Focus()
			}
			return m, nil
		case "shift+tab", "up":
			m.quoteFocus = (m.quoteFocus - 1 + maxFocus + 1) % (maxFocus + 1)
			m.blurAll()
			if m.quoteFocus == 0 {
				m.quoteAmount.Focus()
			} else if m.quoteFocus == 1 {
				m.quoteDesc.Focus()
			}
			return m, nil
		case "enter":
			switch m.quoteFocus {
			case 2:
				if m.quoteMethod == "bolt11" {
					m.quoteMethod = "bolt12"
				} else {
					m.quoteMethod = "bolt11"
				}
				return m, nil
			case 3:
				return m.submitQuote(cfg)
			case 4:
				// Mint tokens from the paid quote
				if m.quoteResult != nil && m.quotePaid && !m.minted {
					m.loading = true
					m.err = nil
					return m, mintTokensCmd(cfg, m.quoteResult.ID)
				}
			}
		case " ":
			if m.quoteFocus == 2 {
				if m.quoteMethod == "bolt11" {
					m.quoteMethod = "bolt12"
				} else {
					m.quoteMethod = "bolt11"
				}
				return m, nil
			}
		}

	case mintTabCheck:
		switch msg.String() {
		case "tab", "down":
			m.checkFocus = (m.checkFocus + 1) % 2
			m.blurAll()
			if m.checkFocus == 0 {
				m.checkQuoteID.Focus()
			}
			return m, nil
		case "shift+tab", "up":
			m.checkFocus = (m.checkFocus - 1 + 2) % 2
			m.blurAll()
			if m.checkFocus == 0 {
				m.checkQuoteID.Focus()
			}
			return m, nil
		case "enter":
			if m.checkFocus == 1 {
				return m.submitCheck(cfg)
			}
		}

	case mintTabTokens:
		switch msg.String() {
		case "tab", "down":
			m.tokensFocus = (m.tokensFocus + 1) % 2
			m.blurAll()
			if m.tokensFocus == 0 {
				m.tokensQuoteID.Focus()
			}
			return m, nil
		case "shift+tab", "up":
			m.tokensFocus = (m.tokensFocus - 1 + 2) % 2
			m.blurAll()
			if m.tokensFocus == 0 {
				m.tokensQuoteID.Focus()
			}
			return m, nil
		case "enter":
			if m.tokensFocus == 1 {
				return m.submitTokens(cfg)
			}
		}
	}
	return m, nil
}

func (m MintViewModel) submitQuote(cfg Config) (MintViewModel, tea.Cmd) {
	amtStr := strings.TrimSpace(m.quoteAmount.Value())
	amount, err := strconv.ParseUint(amtStr, 10, 64)
	if err != nil || amount == 0 {
		m.err = fmt.Errorf("invalid amount: %q", amtStr)
		return m, nil
	}
	m.loading = true
	m.err = nil
	m.quoteResult = nil
	m.quoteQR = ""
	m.quotePaid = false
	m.minted = false
	m.tokensResult = nil
	m.polling = false
	desc := strings.TrimSpace(m.quoteDesc.Value())
	return m, mintQuoteCmd(cfg, amount, desc, m.quoteMethod)
}

func (m MintViewModel) submitCheck(cfg Config) (MintViewModel, tea.Cmd) {
	id := strings.TrimSpace(m.checkQuoteID.Value())
	if id == "" {
		m.err = fmt.Errorf("quote ID required")
		return m, nil
	}
	m.loading = true
	m.err = nil
	m.checkResult = nil
	return m, mintCheckCmd(cfg, id)
}

func (m MintViewModel) submitTokens(cfg Config) (MintViewModel, tea.Cmd) {
	id := strings.TrimSpace(m.tokensQuoteID.Value())
	if id == "" {
		m.err = fmt.Errorf("quote ID required")
		return m, nil
	}
	m.loading = true
	m.err = nil
	m.tokensResult2 = nil
	return m, mintTokensCmd(cfg, id)
}

// ── View ────────────────────────────────────────────────────────────────────

func (m MintViewModel) View(width, _ int) string {
	var b strings.Builder

	b.WriteString(headingStyle.Render("Mint"))
	b.WriteString("\n\n")

	// Tab bar
	tabs := []string{"Quote", "Check", "Tokens"}
	for i, t := range tabs {
		if mintTab(i) == m.activeTab {
			b.WriteString(activeTabStyle.Render(t))
		} else {
			b.WriteString(tabStyle.Render(t))
		}
	}
	b.WriteString("\n\n")

	switch m.activeTab {
	case mintTabQuote:
		m.viewQuote(&b, width)
	case mintTabCheck:
		m.viewCheck(&b, width)
	case mintTabTokens:
		m.viewTokens(&b)
	}

	// Error
	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(errorMsgStyle.Render("Error: " + m.err.Error()))
		b.WriteString("\n")
	}

	if m.loading {
		b.WriteString("\n")
		b.WriteString(dimStyle.Render("processing..."))
	}

	b.WriteString("\n\n")
	b.WriteString(dimStyle.Render("left/right: switch tabs  tab: fields  enter: submit  esc: back"))

	return b.String()
}

func (m MintViewModel) viewQuote(b *strings.Builder, width int) {
	// If we have a quote result, show the payment flow
	if m.quoteResult != nil {
		m.viewQuoteResult(b, width)
		return
	}

	// Otherwise show the form
	b.WriteString(inputLabelStyle.Render("Amount:") + m.quoteAmount.View())
	b.WriteString("\n\n")
	b.WriteString(inputLabelStyle.Render("Description:") + m.quoteDesc.View())
	b.WriteString("\n\n")

	cursor := "  "
	if m.quoteFocus == 2 {
		cursor = subheadingStyle.Render("> ")
	}
	b.WriteString(cursor + inputLabelStyle.Render("Method:") + valueStyle.Render(m.quoteMethod))
	b.WriteString("\n\n")

	if m.quoteFocus == 3 {
		b.WriteString(buttonFocusedStyle.Render(" Request Quote "))
	} else {
		b.WriteString(buttonStyle.Render(" Request Quote "))
	}
}

func (m MintViewModel) viewQuoteResult(b *strings.Builder, width int) {
	q := m.quoteResult

	// State indicator
	var stateDisplay string
	switch q.State {
	case "unpaid":
		stateDisplay = warnMsgStyle.Render("UNPAID")
	case "pending":
		stateDisplay = warnMsgStyle.Render("PENDING")
	case "paid":
		stateDisplay = successMsgStyle.Render("PAID")
	case "issued":
		stateDisplay = successMsgStyle.Render("ISSUED")
	default:
		stateDisplay = dimStyle.Render(q.State)
	}

	b.WriteString(subheadingStyle.Render("Mint Quote"))
	b.WriteString("  ")
	b.WriteString(stateDisplay)
	if m.polling {
		b.WriteString(dimStyle.Render("  (checking...)"))
	}
	b.WriteString("\n\n")

	b.WriteString(labelStyle.Render("Quote ID:") + valueStyle.Render(q.ID))
	b.WriteString("\n")
	b.WriteString(labelStyle.Render("Amount:") + bigNumberStyle.Render(fmt.Sprintf("%d", q.Amount)))
	b.WriteString("\n")
	b.WriteString(labelStyle.Render("Expiry:") + dimStyle.Render(fmt.Sprintf("%d", q.Expiry)))
	b.WriteString("\n\n")

	// QR code for the payment request
	if m.quoteQR != "" && !m.quotePaid {
		b.WriteString(subheadingStyle.Render("Scan to pay"))
		b.WriteString("\n\n")
		b.WriteString(m.quoteQR)
		b.WriteString("\n")
	}

	// Payment request text
	b.WriteString(labelStyle.Render("Request:"))
	b.WriteString("\n")
	request := q.Request
	boxWidth := min(width-6, 60)
	if boxWidth < 20 {
		boxWidth = 20
	}
	var lines []string
	for len(request) > boxWidth {
		lines = append(lines, request[:boxWidth])
		request = request[boxWidth:]
	}
	if len(request) > 0 {
		lines = append(lines, request)
	}
	b.WriteString(tokenBoxStyle.Width(boxWidth + 6).Render(strings.Join(lines, "\n")))
	b.WriteString("\n")

	// After payment: show mint button
	if m.quotePaid && !m.minted {
		b.WriteString("\n")
		b.WriteString(successMsgStyle.Render("Payment detected!"))
		b.WriteString("\n\n")
		if m.quoteFocus == 4 {
			b.WriteString(buttonFocusedStyle.Render(" Mint Tokens "))
		} else {
			b.WriteString(buttonStyle.Render(" Mint Tokens "))
		}
	}

	// After minting
	if m.minted && m.tokensResult != nil {
		b.WriteString("\n\n")
		b.WriteString(successMsgStyle.Render(
			fmt.Sprintf("Minted %d proofs, total: %d", m.tokensResult.ProofCount, m.tokensResult.Total)))
	}

	b.WriteString("\n\n")
	b.WriteString(dimStyle.Render("n: new quote"))
}

func (m MintViewModel) viewCheck(b *strings.Builder, width int) {
	b.WriteString(inputLabelStyle.Render("Quote ID:") + m.checkQuoteID.View())
	b.WriteString("\n\n")

	if m.checkFocus == 1 {
		b.WriteString(buttonFocusedStyle.Render(" Check Status "))
	} else {
		b.WriteString(buttonStyle.Render(" Check Status "))
	}

	if m.checkResult != nil {
		b.WriteString("\n\n")
		b.WriteString(hDivider(min(width-4, 50)))
		b.WriteString("\n")

		var stateDisplay string
		switch m.checkResult.State {
		case "unpaid":
			stateDisplay = warnMsgStyle.Render(m.checkResult.State)
		case "paid", "issued":
			stateDisplay = successMsgStyle.Render(m.checkResult.State)
		default:
			stateDisplay = valueStyle.Render(m.checkResult.State)
		}

		b.WriteString(labelStyle.Render("Quote ID:") + valueStyle.Render(m.checkResult.ID))
		b.WriteString("\n")
		b.WriteString(labelStyle.Render("State:") + stateDisplay)
		b.WriteString("\n")
		b.WriteString(labelStyle.Render("Amount:") + valueStyle.Render(fmt.Sprintf("%d", m.checkResult.Amount)))
		b.WriteString("\n")
		b.WriteString(labelStyle.Render("Request:") + valueStyle.Render(truncate(m.checkResult.Request, width-20)))
	}
}

func (m MintViewModel) viewTokens(b *strings.Builder) {
	b.WriteString(inputLabelStyle.Render("Quote ID:") + m.tokensQuoteID.View())
	b.WriteString("\n\n")

	if m.tokensFocus == 1 {
		b.WriteString(buttonFocusedStyle.Render(" Mint Tokens "))
	} else {
		b.WriteString(buttonStyle.Render(" Mint Tokens "))
	}

	if m.tokensResult2 != nil {
		b.WriteString("\n\n")
		b.WriteString(successMsgStyle.Render(
			fmt.Sprintf("Minted %d proofs, total: %d", m.tokensResult2.ProofCount, m.tokensResult2.Total)))
	}
}

// ── QR rendering ────────────────────────────────────────────────────────────

func renderQR(content string) string {
	if content == "" {
		return ""
	}
	qr, err := qrcode.New(content, qrcode.Low)
	if err != nil {
		return dimStyle.Render("(QR generation failed)")
	}
	qr.DisableBorder = true
	return qr.ToSmallString(false)
}
