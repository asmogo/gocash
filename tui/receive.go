package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type ReceiveModel struct {
	tokenInput textinput.Model
	focusIndex int // 0=input, 1=receive button
	preview    *TokenDecodedMsg
	loading    bool
	received   *uint64
	lastLen    int // track input length for auto-decode
	err        error
}

func NewReceiveModel() ReceiveModel {
	ti := textinput.New()
	ti.Placeholder = "paste cashu token here (enter to decode)"
	ti.CharLimit = 5000
	ti.Width = 50

	return ReceiveModel{tokenInput: ti}
}

func (m ReceiveModel) Focus() ReceiveModel {
	m.focusIndex = 0
	m.tokenInput.Focus()
	m.tokenInput.SetValue("")
	m.preview = nil
	m.received = nil
	m.lastLen = 0
	m.err = nil
	return m
}

func (m ReceiveModel) Update(msg tea.Msg, cfg Config) (ReceiveModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "down":
			if m.focusIndex == 0 && m.preview != nil {
				m.focusIndex = 1
				m.tokenInput.Blur()
			} else {
				m.focusIndex = 0
				m.tokenInput.Focus()
			}
			return m, nil
		case "shift+tab", "up":
			m.focusIndex = 0
			m.tokenInput.Focus()
			return m, nil
		case "enter":
			if m.focusIndex == 0 {
				val := strings.TrimSpace(m.tokenInput.Value())
				if val != "" {
					m.loading = true
					return m, decodeTokenCmd(val)
				}
			} else if m.focusIndex == 1 && m.preview != nil && m.preview.Err == nil {
				val := strings.TrimSpace(m.tokenInput.Value())
				m.loading = true
				return m, receiveTokenCmd(cfg, val)
			}

		// 'n' to reset after receiving
		case "n":
			if m.received != nil {
				return m.Focus(), nil
			}
		}

	case TokenDecodedMsg:
		m.loading = false
		if msg.Err != nil {
			m.err = msg.Err
			m.preview = nil
		} else {
			m.err = nil
			m.preview = &msg
			m.focusIndex = 1
			m.tokenInput.Blur()
		}
		return m, nil

	case ReceiveResultMsg:
		m.loading = false
		if msg.Err != nil {
			m.err = msg.Err
		} else {
			m.err = nil
			m.received = &msg.Amount
		}
		return m, nil
	}

	// Update text input
	var cmd tea.Cmd
	if m.focusIndex == 0 {
		prevLen := len(m.tokenInput.Value())
		m.tokenInput, cmd = m.tokenInput.Update(msg)
		newLen := len(m.tokenInput.Value())

		// Auto-decode when a large paste is detected (>20 chars added at once)
		if newLen > 20 && (newLen-prevLen) > 20 && m.preview == nil {
			val := strings.TrimSpace(m.tokenInput.Value())
			if val != "" {
				m.loading = true
				return m, tea.Batch(cmd, decodeTokenCmd(val))
			}
		}
	}
	return m, cmd
}

func (m ReceiveModel) View(width, _ int) string {
	var b strings.Builder

	b.WriteString(headingStyle.Render("Receive Ecash"))
	b.WriteString("\n\n")

	// Token input
	b.WriteString(inputLabelStyle.Render("Token:"))
	b.WriteString(m.tokenInput.View())
	b.WriteString("\n\n")

	if m.loading {
		b.WriteString(dimStyle.Render("processing..."))
		b.WriteString("\n")
	}

	// Preview
	if m.preview != nil && m.preview.Err == nil {
		b.WriteString(hDivider(min(width-4, 50)))
		b.WriteString("\n")
		b.WriteString(subheadingStyle.Render("Token Preview"))
		b.WriteString("\n\n")
		b.WriteString(labelStyle.Render("Value:") + bigNumberStyle.Render(fmtAmt(m.preview.Value)))
		b.WriteString("\n")
		if m.preview.Unit != "" {
			b.WriteString(labelStyle.Render("Unit:") + valueStyle.Render(m.preview.Unit))
			b.WriteString("\n")
		}
		if m.preview.MintURL != "" {
			b.WriteString(labelStyle.Render("Mint:") + valueStyle.Render(truncate(m.preview.MintURL, width-20)))
			b.WriteString("\n")
		}
		if m.preview.Memo != "" {
			b.WriteString(labelStyle.Render("Memo:") + valueStyle.Render(m.preview.Memo))
			b.WriteString("\n")
		}
		b.WriteString(labelStyle.Render("Proofs:") + valueStyle.Render(fmt.Sprintf("%d", m.preview.Proofs)))
		b.WriteString("\n\n")

		// Receive button
		if m.received == nil {
			if m.focusIndex == 1 {
				b.WriteString(buttonFocusedStyle.Render(" Receive "))
			} else {
				b.WriteString(buttonStyle.Render(" Receive "))
			}
			b.WriteString("\n")
		}
	}

	// Error
	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(errorMsgStyle.Render("Error: " + m.err.Error()))
		b.WriteString("\n")
	}

	// Success
	if m.received != nil {
		b.WriteString("\n")
		b.WriteString(successMsgStyle.Render(fmt.Sprintf("Received %s %s!",
			fmtAmt(*m.received), m.preview.Unit)))
		b.WriteString("\n\n")
		b.WriteString(dimStyle.Render("n: receive another  esc: back"))
	} else {
		b.WriteString("\n")
		b.WriteString(dimStyle.Render("paste token + enter to decode  tab: receive  esc: back"))
	}

	return b.String()
}
