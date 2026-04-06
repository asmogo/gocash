package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ── Colors ──────────────────────────────────────────────────────────────────

var (
	colorOrange   = lipgloss.Color("#FF9900")
	colorPurple   = lipgloss.Color("#7B2FBE")
	colorGreen    = lipgloss.Color("#00D68F")
	colorRed      = lipgloss.Color("#FF6B6B")
	colorYellow   = lipgloss.Color("#FFD93D")
	colorWhite    = lipgloss.Color("#FAFAFA")
	colorGray     = lipgloss.Color("#888888")
	colorDarkGray = lipgloss.Color("#444444")
	colorDarker   = lipgloss.Color("#222222")
	colorInputBg  = lipgloss.Color("#2A2A2A")
)

// ── Layout ──────────────────────────────────────────────────────────────────

const navWidth = 20

// ── Styles ──────────────────────────────────────────────────────────────────

var (
	// Title bar
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorOrange)

	titleBarStyle = lipgloss.NewStyle().
			Foreground(colorGray).
			Bold(true)

	// Navigation
	navStyle = lipgloss.NewStyle().
			Width(navWidth).
			BorderRight(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(colorDarkGray).
			Padding(1, 0)

	navItemStyle = lipgloss.NewStyle().
			PaddingLeft(2).
			PaddingRight(2).
			Foreground(colorGray)

	navActiveItemStyle = lipgloss.NewStyle().
				PaddingLeft(1).
				PaddingRight(2).
				Foreground(colorOrange).
				Bold(true)

	navFocusedItemStyle = lipgloss.NewStyle().
				PaddingLeft(1).
				PaddingRight(2).
				Foreground(colorWhite).
				Background(colorDarkGray).
				Bold(true)

	// Content
	contentStyle = lipgloss.NewStyle().
			Padding(1, 3)

	// Status bar
	statusBarStyle = lipgloss.NewStyle().
			Foreground(colorGray).
			BorderTop(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(colorDarkGray).
			Padding(0, 1)

	statusKeyStyle = lipgloss.NewStyle().
			Foreground(colorOrange).
			Bold(true)

	// Headings
	headingStyle = lipgloss.NewStyle().
			Foreground(colorOrange).
			Bold(true).
			MarginBottom(1)

	subheadingStyle = lipgloss.NewStyle().
			Foreground(colorPurple).
			Bold(true)

	// Data display
	labelStyle = lipgloss.NewStyle().
			Foreground(colorGray).
			Width(16)

	valueStyle = lipgloss.NewStyle().
			Foreground(colorWhite)

	bigNumberStyle = lipgloss.NewStyle().
			Foreground(colorOrange).
			Bold(true)

	// Table
	tableHeaderStyle = lipgloss.NewStyle().
				Foreground(colorPurple).
				Bold(true).
				PaddingRight(2)

	tableRowStyle = lipgloss.NewStyle().
			Foreground(colorWhite).
			PaddingRight(2)

	tableRowDimStyle = lipgloss.NewStyle().
				Foreground(colorGray).
				PaddingRight(2)

	tableCursorStyle = lipgloss.NewStyle().
				Foreground(colorOrange).
				Background(colorDarker).
				Bold(true).
				PaddingRight(2)

	// Form
	inputLabelStyle = lipgloss.NewStyle().
			Foreground(colorPurple).
			Bold(true).
			Width(16)

	// Buttons
	buttonStyle = lipgloss.NewStyle().
			Foreground(colorWhite).
			Background(colorPurple).
			Padding(0, 3).
			Bold(true)

	buttonFocusedStyle = lipgloss.NewStyle().
				Foreground(colorWhite).
				Background(colorOrange).
				Padding(0, 3).
				Bold(true)

	// Toggle
	toggleOnStyle = lipgloss.NewStyle().
			Foreground(colorGreen).
			Bold(true)

	toggleOffStyle = lipgloss.NewStyle().
			Foreground(colorDarkGray)

	// Notifications
	successMsgStyle = lipgloss.NewStyle().
			Foreground(colorGreen).
			Bold(true)

	errorMsgStyle = lipgloss.NewStyle().
			Foreground(colorRed).
			Bold(true)

	warnMsgStyle = lipgloss.NewStyle().
			Foreground(colorYellow).
			Bold(true)

	// Token display box
	tokenBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorPurple).
			Padding(1, 2).
			Foreground(colorWhite)

	// Tab bar
	tabStyle = lipgloss.NewStyle().
			Padding(0, 2).
			Foreground(colorGray)

	activeTabStyle = lipgloss.NewStyle().
			Padding(0, 2).
			Foreground(colorOrange).
			Bold(true).
			Underline(true)

	// Direction
	incomingStyle = lipgloss.NewStyle().Foreground(colorGreen)
	outgoingStyle = lipgloss.NewStyle().Foreground(colorRed)

	// Spinner
	spinnerStyle = lipgloss.NewStyle().Foreground(colorOrange)

	// Muted / dim
	mutedStyle = lipgloss.NewStyle().Foreground(colorDarkGray)
	dimStyle   = lipgloss.NewStyle().Foreground(colorGray)

	// Help
	helpKeyStyle  = lipgloss.NewStyle().Foreground(colorOrange)
	helpDescStyle = lipgloss.NewStyle().Foreground(colorGray)
)

// ── Helpers ─────────────────────────────────────────────────────────────────

func hDivider(width int) string {
	return mutedStyle.Render(strings.Repeat("─", width))
}

func renderToggle(on bool) string {
	if on {
		return toggleOnStyle.Render("[x]")
	}
	return toggleOffStyle.Render("[ ]")
}

func pad(s string, width int) string {
	if len(s) >= width {
		return s[:width]
	}
	return s + strings.Repeat(" ", width-len(s))
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max <= 3 {
		return s[:max]
	}
	return s[:max-3] + "..."
}

func fmtAmt(n uint64) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var buf []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			buf = append(buf, ',')
		}
		buf = append(buf, byte(c))
	}
	return string(buf)
}

func clearNotification(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg {
		return ClearNotificationMsg{}
	})
}

// ── Key bindings ────────────────────────────────────────────────────────────

type keyMap struct {
	Up      key.Binding
	Down    key.Binding
	Enter   key.Binding
	Back    key.Binding
	Tab     key.Binding
	Quit    key.Binding
	Help    key.Binding
	Refresh key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Enter, k.Back, k.Help, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Enter},
		{k.Back, k.Tab, k.Refresh},
		{k.Help, k.Quit},
	}
}

var keys = keyMap{
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "down"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "select/submit"),
	),
	Back: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "back to nav"),
	),
	Tab: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "next field"),
	),
	Quit: key.NewBinding(
		key.WithKeys("ctrl+c"),
		key.WithHelp("ctrl+c", "quit"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "help"),
	),
	Refresh: key.NewBinding(
		key.WithKeys("r"),
		key.WithHelp("r", "refresh"),
	),
}
