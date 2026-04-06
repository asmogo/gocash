package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type SendModel struct {
	amount     textinput.Model
	memo       textinput.Model
	includeFee bool
	offline    bool
	focusIndex int // 0=amount, 1=memo, 2=includeFee, 3=offline, 4=submit
	loading    bool
	result     string
	resultQR   string
	copied     bool
	err        error
}

func NewSendModel() SendModel {
	amount := textinput.New()
	amount.Placeholder = "amount in sats"
	amount.CharLimit = 20
	amount.Width = 30

	memo := textinput.New()
	memo.Placeholder = "optional memo"
	memo.CharLimit = 200
	memo.Width = 40

	return SendModel{
		amount: amount,
		memo:   memo,
	}
}

func (m SendModel) Focus() SendModel {
	m.focusIndex = 0
	m.amount.Focus()
	m.memo.Blur()
	m.result = ""
	m.resultQR = ""
	m.copied = false
	m.err = nil
	return m
}

func (m SendModel) Update(msg tea.Msg, cfg Config) (SendModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// 'c' to copy token when result is showing
		if msg.String() == "c" && m.result != "" {
			m.copied = true
			return m, copyToClipboard(m.result, "token")
		}

		// 'n' to reset for a new send
		if msg.String() == "n" && m.result != "" {
			m.result = ""
			m.resultQR = ""
			m.copied = false
			m.err = nil
			m.focusIndex = 0
			m.amount.Focus()
			m.amount.SetValue("")
			m.memo.SetValue("")
			return m, nil
		}

		switch msg.String() {
		case "tab", "down":
			m.focusIndex = (m.focusIndex + 1) % 5
			return m.updateFocus(), nil
		case "shift+tab", "up":
			m.focusIndex = (m.focusIndex - 1 + 5) % 5
			return m.updateFocus(), nil
		case "enter":
			switch m.focusIndex {
			case 2:
				m.includeFee = !m.includeFee
				return m, nil
			case 3:
				m.offline = !m.offline
				return m, nil
			case 4:
				return m.submit(cfg)
			}
		case " ":
			if m.focusIndex == 2 {
				m.includeFee = !m.includeFee
				return m, nil
			}
			if m.focusIndex == 3 {
				m.offline = !m.offline
				return m, nil
			}
		}

	case SendTokenResultMsg:
		m.loading = false
		if msg.Err != nil {
			m.err = msg.Err
		} else {
			m.result = msg.Token
			m.resultQR = renderQR(msg.Token)
			m.err = nil
			// Auto-copy to clipboard
			m.copied = true
			return m, copyToClipboard(msg.Token, "token")
		}
		return m, nil
	}

	// Update text inputs
	var cmd tea.Cmd
	if m.focusIndex == 0 {
		m.amount, cmd = m.amount.Update(msg)
	} else if m.focusIndex == 1 {
		m.memo, cmd = m.memo.Update(msg)
	}
	return m, cmd
}

func (m SendModel) updateFocus() SendModel {
	if m.focusIndex == 0 {
		m.amount.Focus()
	} else {
		m.amount.Blur()
	}
	if m.focusIndex == 1 {
		m.memo.Focus()
	} else {
		m.memo.Blur()
	}
	return m
}

func (m SendModel) submit(cfg Config) (SendModel, tea.Cmd) {
	val := strings.TrimSpace(m.amount.Value())
	amount, err := strconv.ParseUint(val, 10, 64)
	if err != nil || amount == 0 {
		m.err = fmt.Errorf("invalid amount: %q", val)
		return m, nil
	}
	m.loading = true
	m.err = nil
	m.result = ""
	m.resultQR = ""
	m.copied = false
	memo := strings.TrimSpace(m.memo.Value())
	return m, sendTokenCmd(cfg, amount, memo, m.includeFee, m.offline)
}

func (m SendModel) View(width, _ int) string {
	var b strings.Builder

	b.WriteString(headingStyle.Render("Send Ecash"))
	b.WriteString("\n\n")

	// If result is showing, display it prominently
	if m.result != "" {
		m.viewResult(&b, width)
		return b.String()
	}

	// Form
	b.WriteString(inputLabelStyle.Render("Amount:") + m.amount.View())
	b.WriteString("\n\n")

	b.WriteString(inputLabelStyle.Render("Memo:") + m.memo.View())
	b.WriteString("\n\n")

	// Include fee toggle
	cursor := "  "
	if m.focusIndex == 2 {
		cursor = subheadingStyle.Render("> ")
	}
	b.WriteString(cursor + inputLabelStyle.Render("Include fee:") + renderToggle(m.includeFee))
	b.WriteString("\n")

	// Offline toggle
	cursor = "  "
	if m.focusIndex == 3 {
		cursor = subheadingStyle.Render("> ")
	}
	b.WriteString(cursor + inputLabelStyle.Render("Offline:") + renderToggle(m.offline))
	b.WriteString("\n\n")

	// Submit button
	if m.focusIndex == 4 {
		b.WriteString(buttonFocusedStyle.Render(" Send Token "))
	} else {
		b.WriteString(buttonStyle.Render(" Send Token "))
	}
	b.WriteString("\n\n")

	// Loading
	if m.loading {
		b.WriteString(dimStyle.Render("sending..."))
		b.WriteString("\n")
	}

	// Error
	if m.err != nil {
		b.WriteString(errorMsgStyle.Render("Error: " + m.err.Error()))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(dimStyle.Render("tab: next field  enter: toggle/submit  esc: back"))

	return b.String()
}

func (m SendModel) viewResult(b *strings.Builder, width int) {
	b.WriteString(successMsgStyle.Render("Token created!"))
	if m.copied {
		b.WriteString("  " + dimStyle.Render("(copied to clipboard)"))
	}
	b.WriteString("\n\n")

	// QR code
	if m.resultQR != "" {
		b.WriteString(subheadingStyle.Render("Scan to receive"))
		b.WriteString("\n\n")
		b.WriteString(m.resultQR)
		b.WriteString("\n")
	}

	// Wrapped token text
	token := m.result
	boxWidth := min(width-10, 70)
	if boxWidth < 20 {
		boxWidth = 20
	}
	var lines []string
	for len(token) > boxWidth {
		lines = append(lines, token[:boxWidth])
		token = token[boxWidth:]
	}
	if len(token) > 0 {
		lines = append(lines, token)
	}
	b.WriteString(tokenBoxStyle.Width(boxWidth + 6).Render(strings.Join(lines, "\n")))

	// Error
	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(errorMsgStyle.Render("Error: " + m.err.Error()))
	}

	b.WriteString("\n\n")
	b.WriteString(dimStyle.Render("c: copy  n: new send  esc: back"))
}
