package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

var (
	styleUserHeader = lipgloss.NewStyle().Foreground(lipgloss.Color("#A6E3A1")).Bold(true)
	styleAIHeader   = lipgloss.NewStyle().Foreground(lipgloss.Color("#89B4FA")).Bold(true)
	styleTitleBar   = lipgloss.NewStyle().
			Background(lipgloss.Color("#1E1E2E")).
			Foreground(lipgloss.Color("#CDD6F4")).
			Bold(true)
	styleStatusBar = lipgloss.NewStyle().
			Background(lipgloss.Color("#181825")).
			Foreground(lipgloss.Color("#6C7086"))
	styleInputBorder = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("#45475A"))
	styleError = lipgloss.NewStyle().Foreground(lipgloss.Color("#F38BA8"))

	styleThinkingHeader = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#F9E2AF")).
				Italic(true)
	styleThinkingBlock = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#A89060")).
				Border(lipgloss.NormalBorder(), false, false, false, true).
				BorderForeground(lipgloss.Color("#6C5F30")).
				PaddingLeft(1).
				MarginLeft(1).
				MarginBottom(1)
	styleThinkOn  = lipgloss.NewStyle().Foreground(lipgloss.Color("#F9E2AF")).Bold(true)
	styleThinkOff = lipgloss.NewStyle().Foreground(lipgloss.Color("#45475A"))
)

func (m *model) View() string {
	switch m.view {
	case listView:
		return m.ls.View()
	case modelView:
		return m.ml.View()
	default:
		return m.chatViewStr()
	}
}

func (m *model) chatViewStr() string {
	title := styleTitleBar.Width(m.width).Render(
		fmt.Sprintf(" %s  ·  %s", m.convTitle, m.currentModel),
	)

	inputW := m.width - borderH
	if inputW < 1 {
		inputW = 1
	}
	input := styleInputBorder.Width(inputW).Render(m.ta.View())

	var thinkIndicator string
	if m.thinkingEnabled {
		thinkIndicator = styleThinkOn.Render("think:on")
		if m.showThinking {
			thinkIndicator += "  ·  " + styleThinkOn.Render("show:on")
		} else {
			thinkIndicator += "  ·  " + styleThinkOff.Render("show:off")
		}
	} else {
		thinkIndicator = styleThinkOff.Render("think:off")
	}

	var statusStr string
	if m.loading {
		statusStr = fmt.Sprintf(" %s Generating...  ·  %s", m.sp.View(), thinkIndicator)
	} else if m.thinkingEnabled {
		statusStr = fmt.Sprintf(" Tab: convos  ·  Ctrl+P: model  ·  Ctrl+T: %s  ·  Ctrl+Y: show  ·  Enter: send  ·  Ctrl+C: quit", thinkIndicator)
	} else {
		statusStr = fmt.Sprintf(" Tab: convos  ·  Ctrl+P: model  ·  Ctrl+T: %s  ·  Enter: send  ·  Ctrl+C: quit", thinkIndicator)
	}
	status := styleStatusBar.Width(m.width).Render(statusStr)

	return lipgloss.JoinVertical(lipgloss.Left, title, m.vp.View(), input, status)
}

func (m *model) renderMsgs() string {
	var sb strings.Builder
	ww := m.vp.Width - 2
	if ww < 1 {
		ww = 80
	}
	for _, msg := range m.messages {
		if msg.role == "user" {
			sb.WriteString(styleUserHeader.Render("You") + "\n")
			sb.WriteString(wrapText(msg.content, ww) + "\n")
		} else {
			sb.WriteString(styleAIHeader.Render("AI") + "\n")
			if msg.thinking != "" {
				sb.WriteString(m.renderThinking(msg.thinking))
			}
			sb.WriteString(m.renderMD(msg.content) + "\n")
		}
	}
	if m.loading {
		sb.WriteString(styleAIHeader.Render("AI") + "\n")
		if m.thinkingBuf != "" {
			if m.showThinking {
				sb.WriteString(m.renderThinking(m.thinkingBuf))
			} else {
				sb.WriteString(styleThinkingHeader.Render("thinking... ") + m.sp.View() + "\n\n")
			}
		} else if m.streamBuf == "" {
			sb.WriteString(m.sp.View() + " Waiting...\n")
		}
		if m.streamBuf != "" {
			sb.WriteString(m.renderMD(m.streamBuf))
		}
	}
	if m.errMsg != "" {
		sb.WriteString(styleError.Render("Error: "+m.errMsg) + "\n")
	}
	return sb.String()
}

func (m *model) renderThinking(content string) string {
	if !m.showThinking {
		return styleThinkingHeader.Render("thinking (hidden · Ctrl+Y to show)") + "\n\n"
	}
	header := styleThinkingHeader.Render("thinking")
	body := styleThinkingBlock.Render(strings.TrimSpace(content))
	return header + "\n" + body + "\n"
}

func (m *model) renderMD(content string) string {
	if m.renderer == nil {
		return content + "\n"
	}
	out, err := m.renderer.Render(content)
	if err != nil {
		return content + "\n"
	}
	return out
}

func wrapText(s string, width int) string {
	if width < 1 {
		return s
	}
	var out strings.Builder
	for _, line := range strings.Split(s, "\n") {
		words := strings.Fields(line)
		if len(words) == 0 {
			out.WriteByte('\n')
			continue
		}
		col := 0
		for i, word := range words {
			ww := runewidth.StringWidth(word)
			if i > 0 {
				if col+1+ww > width {
					out.WriteByte('\n')
					col = 0
				} else {
					out.WriteByte(' ')
					col++
				}
			}
			out.WriteString(word)
			col += ww
		}
		out.WriteByte('\n')
	}
	return out.String()
}
