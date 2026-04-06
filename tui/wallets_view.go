package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type walletsTab int

const (
	walletsTabList walletsTab = iota
	walletsTabInit
	walletsTabKeysets
	walletsTabCount
)

type WalletsViewModel struct {
	activeTab walletsTab

	// List tab
	wallets []WalletEntry
	cursor  int

	// Init tab
	initMint  textinput.Model
	initUnit  textinput.Model
	initFocus int // 0=mint, 1=unit, 2=submit
	initDone  bool

	// Keysets tab
	keysets []KeysetEntry

	loading bool
	err     error
}

func NewWalletsViewModel() WalletsViewModel {
	im := textinput.New()
	im.Placeholder = "https://mint.example.com"
	im.CharLimit = 200
	im.Width = 50

	iu := textinput.New()
	iu.Placeholder = "sat"
	iu.CharLimit = 10
	iu.Width = 10
	iu.SetValue("sat")

	return WalletsViewModel{
		initMint: im,
		initUnit: iu,
	}
}

func (m WalletsViewModel) Focus() WalletsViewModel {
	m.err = nil
	m.initMint.Blur()
	m.initUnit.Blur()
	switch m.activeTab {
	case walletsTabInit:
		m.initFocus = 0
		m.initMint.Focus()
		m.initDone = false
	}
	return m
}

func (m WalletsViewModel) Update(msg tea.Msg, cfg Config) (WalletsViewModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "left":
			if m.isTopLevel() {
				m.activeTab = (m.activeTab - 1 + walletsTabCount) % walletsTabCount
				m = m.Focus()
				if m.activeTab == walletsTabList {
					m.loading = true
					return m, loadWalletsCmd(cfg)
				}
				if m.activeTab == walletsTabKeysets {
					m.loading = true
					return m, loadKeysetsCmd(cfg)
				}
				return m, nil
			}
		case "right":
			if m.isTopLevel() {
				m.activeTab = (m.activeTab + 1) % walletsTabCount
				m = m.Focus()
				if m.activeTab == walletsTabList {
					m.loading = true
					return m, loadWalletsCmd(cfg)
				}
				if m.activeTab == walletsTabKeysets {
					m.loading = true
					return m, loadKeysetsCmd(cfg)
				}
				return m, nil
			}
		}
		return m.handleTabKeys(msg, cfg)

	case WalletListMsg:
		m.loading = false
		if msg.Err != nil {
			m.err = msg.Err
			m.wallets = nil
		} else {
			m.err = nil
			m.wallets = msg.Wallets
		}
		return m, nil

	case InitWalletResultMsg:
		m.loading = false
		if msg.Err != nil {
			m.err = msg.Err
		} else {
			m.err = nil
			m.initDone = true
		}
		return m, nil

	case RemoveWalletResultMsg:
		m.loading = false
		if msg.Err != nil {
			m.err = msg.Err
		} else {
			m.err = nil
			// Refresh list
			m.loading = true
			return m, loadWalletsCmd(cfg)
		}
		return m, nil

	case KeysetsResultMsg:
		m.loading = false
		if msg.Err != nil {
			m.err = msg.Err
			m.keysets = nil
		} else {
			m.err = nil
			m.keysets = msg.Keysets
		}
		return m, nil
	}

	// Update text inputs
	var cmd tea.Cmd
	if m.activeTab == walletsTabInit {
		if m.initFocus == 0 {
			m.initMint, cmd = m.initMint.Update(msg)
		} else if m.initFocus == 1 {
			m.initUnit, cmd = m.initUnit.Update(msg)
		}
	}
	return m, cmd
}

func (m WalletsViewModel) isTopLevel() bool {
	switch m.activeTab {
	case walletsTabList:
		return true
	case walletsTabInit:
		return m.initFocus == 0 && !m.initMint.Focused()
	case walletsTabKeysets:
		return true
	}
	return true
}

func (m WalletsViewModel) handleTabKeys(msg tea.KeyMsg, cfg Config) (WalletsViewModel, tea.Cmd) {
	switch m.activeTab {
	case walletsTabList:
		switch msg.String() {
		case "j", "down":
			if m.cursor < len(m.wallets)-1 {
				m.cursor++
			}
			return m, nil
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil
		case "enter":
			// Switch to this wallet
			if len(m.wallets) > 0 && m.cursor < len(m.wallets) {
				w := m.wallets[m.cursor]
				return m, func() tea.Msg {
					return SwitchWalletMsg{MintURL: w.MintURL, Unit: w.Unit}
				}
			}
		case "d":
			// Delete wallet
			if len(m.wallets) > 0 && m.cursor < len(m.wallets) {
				w := m.wallets[m.cursor]
				m.loading = true
				return m, removeWalletCmd(cfg, w.MintURL, w.Unit)
			}
		case "r":
			m.loading = true
			return m, loadWalletsCmd(cfg)
		}

	case walletsTabInit:
		switch msg.String() {
		case "tab", "down":
			m.initFocus = (m.initFocus + 1) % 3
			m.initMint.Blur()
			m.initUnit.Blur()
			if m.initFocus == 0 {
				m.initMint.Focus()
			} else if m.initFocus == 1 {
				m.initUnit.Focus()
			}
			return m, nil
		case "up", "shift+tab":
			m.initFocus = (m.initFocus - 1 + 3) % 3
			m.initMint.Blur()
			m.initUnit.Blur()
			if m.initFocus == 0 {
				m.initMint.Focus()
			} else if m.initFocus == 1 {
				m.initUnit.Focus()
			}
			return m, nil
		case "enter":
			if m.initFocus == 2 {
				return m.submitInit(cfg)
			}
		}

	case walletsTabKeysets:
		switch msg.String() {
		case "r":
			m.loading = true
			return m, loadKeysetsCmd(cfg)
		}
	}
	return m, nil
}

func (m WalletsViewModel) submitInit(cfg Config) (WalletsViewModel, tea.Cmd) {
	mintURL := strings.TrimSpace(m.initMint.Value())
	unitStr := strings.TrimSpace(m.initUnit.Value())
	if mintURL == "" {
		m.err = fmt.Errorf("mint URL required")
		return m, nil
	}
	if unitStr == "" {
		unitStr = "sat"
	}
	m.loading = true
	m.err = nil
	m.initDone = false
	return m, initWalletCmd(cfg, mintURL, unitStr)
}

func (m WalletsViewModel) View(width, height int) string {
	var b strings.Builder

	b.WriteString(headingStyle.Render("Wallets"))
	b.WriteString("\n\n")

	// Tab bar
	tabs := []string{"List", "Init", "Keysets"}
	for i, t := range tabs {
		if walletsTab(i) == m.activeTab {
			b.WriteString(activeTabStyle.Render(t))
		} else {
			b.WriteString(tabStyle.Render(t))
		}
	}
	b.WriteString("\n\n")

	switch m.activeTab {
	case walletsTabList:
		m.viewList(&b, width, height)
	case walletsTabInit:
		m.viewInit(&b)
	case walletsTabKeysets:
		m.viewKeysets(&b, width)
	}

	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(errorMsgStyle.Render("Error: " + m.err.Error()))
	}

	if m.loading {
		b.WriteString("\n")
		b.WriteString(dimStyle.Render("loading..."))
	}

	return b.String()
}

func (m WalletsViewModel) viewList(b *strings.Builder, width, _ int) {
	if len(m.wallets) == 0 {
		b.WriteString(dimStyle.Render("No wallets configured."))
		b.WriteString("\n\n")
		b.WriteString(dimStyle.Render("Switch to Init tab to create one."))
		b.WriteString("\n\n")
		b.WriteString(dimStyle.Render("left/right: tabs  r: refresh  esc: back"))
		return
	}

	mintW := min(width-20, 50)
	header := tableHeaderStyle.Render(pad(" ", 4)) +
		tableHeaderStyle.Render(pad("Mint", mintW)) +
		tableHeaderStyle.Render(pad("Unit", 8))
	b.WriteString(header)
	b.WriteString("\n")

	for i, w := range m.wallets {
		cursor := "  "
		style := tableRowStyle
		if i == m.cursor {
			cursor = subheadingStyle.Render("> ")
			style = tableCursorStyle
		} else if i%2 == 1 {
			style = tableRowDimStyle
		}
		row := cursor +
			style.Render(pad(truncate(w.MintURL, mintW), mintW)) + "  " +
			style.Render(pad(w.Unit, 8))
		b.WriteString(row)
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(dimStyle.Render("enter: switch active  d: delete  r: refresh  left/right: tabs  esc: back"))
}

func (m WalletsViewModel) viewInit(b *strings.Builder) {
	b.WriteString(inputLabelStyle.Render("Mint URL:") + m.initMint.View())
	b.WriteString("\n\n")
	b.WriteString(inputLabelStyle.Render("Unit:") + m.initUnit.View())
	b.WriteString("\n\n")

	if m.initFocus == 2 {
		b.WriteString(buttonFocusedStyle.Render(" Initialize "))
	} else {
		b.WriteString(buttonStyle.Render(" Initialize "))
	}

	if m.initDone {
		b.WriteString("\n\n")
		b.WriteString(successMsgStyle.Render("Wallet initialized!"))
	}

	b.WriteString("\n\n")
	b.WriteString(dimStyle.Render("tab: next field  enter: submit  left/right: tabs  esc: back"))
}

func (m WalletsViewModel) viewKeysets(b *strings.Builder, width int) {
	if len(m.keysets) == 0 {
		b.WriteString(dimStyle.Render("No keysets. Press r to refresh from mint."))
		b.WriteString("\n\n")
		b.WriteString(dimStyle.Render("r: refresh  left/right: tabs  esc: back"))
		return
	}

	idW := min(20, width-30)
	header := tableHeaderStyle.Render(pad("ID", idW)) +
		tableHeaderStyle.Render(pad("Unit", 8)) +
		tableHeaderStyle.Render(pad("Fee PPK", 10)) +
		tableHeaderStyle.Render(pad("Active", 8))
	b.WriteString(header)
	b.WriteString("\n")

	for i, ks := range m.keysets {
		style := tableRowStyle
		if i%2 == 1 {
			style = tableRowDimStyle
		}
		active := ""
		if ks.Active {
			active = successMsgStyle.Render("yes")
		} else {
			active = dimStyle.Render("no")
		}
		row := style.Render(pad(truncate(ks.ID, idW), idW)) +
			style.Render(pad(ks.Unit, 8)) +
			style.Render(pad(fmt.Sprintf("%d", ks.FeePpk), 10)) +
			active
		b.WriteString(row)
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(dimStyle.Render("r: refresh  left/right: tabs  esc: back"))
}
