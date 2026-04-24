package main

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	headerStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	peerStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	cmdStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("120"))
	helpStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	errorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	inputStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	promptStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("120")).Bold(true)
	chatYouStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("120"))
	chatPeerStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("39"))
	chatTimeStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	dividerStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("238"))

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(0, 1)
)

type tickMsg time.Time

type model struct {
	node       *Node
	input      string
	output     string
	quitting   bool
	chatOffset int
	width      int
	height     int
}

func newModel(node *Node) model {
	return model{node: node}
}

func (m model) Init() tea.Cmd {
	return tick()
}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(msg)
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tickMsg:
		return m, tick()
	}
	return m, nil
}

func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "esc":
		if m.input == "" {
			m.quitting = true
			return m, tea.Quit
		}
		m.input = ""
		m.output = ""
		return m, nil

	case "enter":
		return m.executeInput()

	case "backspace":
		if len(m.input) > 0 {
			m.input = m.input[:len(m.input)-1]
		}
		return m, nil

	case "pgup":
		m.chatOffset += 4
		return m, nil

	case "pgdown":
		m.chatOffset -= 4
		if m.chatOffset < 0 {
			m.chatOffset = 0
		}
		return m, nil

	default:
		if len(msg.String()) == 1 {
			m.input += msg.String()
		}
		return m, nil
	}
}

func (m model) executeInput() (tea.Model, tea.Cmd) {
	text := strings.TrimSpace(m.input)
	m.input = ""

	if text == "" {
		return m, nil
	}

	if strings.HasPrefix(text, "/") {
		return m.executeCommand(text)
	}

	// Send as chat
	m.node.BroadcastChat(text)
	return m, nil
}

func (m model) executeCommand(cmd string) (tea.Model, tea.Cmd) {
	parts := strings.Fields(cmd)
	switch parts[0] {
	case "/q", "/quit":
		m.quitting = true
		return m, tea.Quit

	case "/h", "/help":
		m.output = strings.Join([]string{
			helpStyle.Render("commands:"),
			cmdStyle.Render("  /connect <addr>") + "  connect to peer",
			cmdStyle.Render("  /peers, /p") + "  list peers",
			cmdStyle.Render("  /quit, /q") + "  exit",
			cmdStyle.Render("  /help, /h") + "  show help",
			"",
			helpStyle.Render("type anything to chat"),
		}, "\n")

	case "/connect":
		if len(parts) < 2 {
			m.output = errorStyle.Render("usage: /connect <host:port>")
		} else if err := m.node.Connect(parts[1]); err != nil {
			m.output = errorStyle.Render(err.Error())
		} else {
			m.output = fmt.Sprintf("connecting to %s...", parts[1])
		}

	case "/p", "/peers":
		peers := m.node.Peers()
		if len(peers) == 0 {
			m.output = "no peers connected"
		} else {
			lines := []string{fmt.Sprintf("%d peers:", len(peers))}
			for _, p := range peers {
				lines = append(lines, fmt.Sprintf("  [%04x] %s  alive %s",
					p.ID, p.Addr.String(), time.Since(p.FirstSeen).Round(time.Second)))
			}
			m.output = strings.Join(lines, "\n")
		}

	default:
		m.output = errorStyle.Render(fmt.Sprintf("unknown command: %s", parts[0]))
	}

	return m, nil
}

func (m model) View() string {
	if m.quitting {
		return "goodbye.\n"
	}

	// Header
	header := headerStyle.Render(fmt.Sprintf("Node %04x  :%d  ", m.node.ID(), m.node.Port()))
	peers := m.node.Peers()
	header += fmt.Sprintf("Peers: %d", len(peers))

	// Peer list
	var peerLines []string
	show := peers
	if len(show) > 10 {
		show = show[len(show)-10:]
	}
	for _, p := range show {
		alive := time.Since(p.FirstSeen).Round(time.Second)
		idStr := fmt.Sprintf("%04x", p.ID)
		if p.ID == 0 {
			idStr = "????"
		}
		peerLines = append(peerLines, peerStyle.Render(fmt.Sprintf("[%s] %s  alive %s", idStr, p.Addr.String(), alive)))
	}
	if len(peers) > 10 {
		peerLines = append(peerLines, fmt.Sprintf("... and %d more", len(peers)-10))
	}
	if len(peers) == 0 {
		peerLines = append(peerLines, peerStyle.Render("(waiting for peers...)"))
	}

	// Chat messages
	chatMsgs := m.node.ChatMessages()
	var chatLines []string
	start := m.chatOffset
	if start > len(chatMsgs) {
		start = len(chatMsgs)
	}
	showMsgs := chatMsgs[start:]
	// Show last N messages that fit
	chatHeight := 8
	if len(showMsgs) > chatHeight {
		showMsgs = showMsgs[len(showMsgs)-chatHeight:]
	}
	for _, msg := range showMsgs {
		t := msg.Time.Format("15:04")
		idStr := fmt.Sprintf("%04x", msg.From)
		if msg.From == m.node.ID() {
			chatLines = append(chatLines, chatTimeStyle.Render(t)+" "+chatYouStyle.Render("["+idStr+"]")+" "+msg.Content)
		} else {
			chatLines = append(chatLines, chatTimeStyle.Render(t)+" "+chatPeerStyle.Render("["+idStr+"]")+" "+msg.Content)
		}
	}

	// Command output
	var outputLines []string
	if m.output != "" {
		outputLines = strings.Split(m.output, "\n")
	}

	// Combine top section: header + peers + output
	top := header
	if len(peerLines) > 0 {
		top += "\n" + strings.Join(peerLines, "\n")
	}
	if len(outputLines) > 0 {
		top += "\n" + strings.Join(outputLines, "\n")
	}

	// Divider
	div := dividerStyle.Render(strings.Repeat("─", 40))

	// Chat section
	chat := strings.Join(chatLines, "\n")

	// Input line
	inputLine := promptStyle.Render("> ") + inputStyle.Render(m.input)

	content := top + "\n\n" + div + "\n" + chat + "\n\n" + div + "\n" + inputLine

	return boxStyle.Render(content)
}
