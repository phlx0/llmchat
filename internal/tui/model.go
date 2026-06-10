package tui

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	gansi "github.com/charmbracelet/glamour/ansi"
	gstyles "github.com/charmbracelet/glamour/styles"
	"github.com/charmbracelet/lipgloss"
	"github.com/phlx0/llmchat/internal/config"
	"github.com/phlx0/llmchat/internal/db"
	"github.com/phlx0/llmchat/internal/ollama"
)

const (
	headerH = 1
	footerH = 1
	inputH  = 3
	borderH = 2
)

type appView int

const (
	chatView appView = iota
	listView
	modelView
)

type chatMsg struct {
	role     string
	content  string
	thinking string
}

type streamMsg struct {
	convID int64
	chunk  ollama.Chunk
}

func toOllamaMsgs(msgs []chatMsg) []ollama.Message {
	result := make([]ollama.Message, len(msgs))
	for i, m := range msgs {
		result[i] = ollama.Message{Role: m.role, Content: m.content}
	}
	return result
}

type convItem struct{ conv db.Conversation }

func (i convItem) Title() string       { return i.conv.Title }
func (i convItem) Description() string { return "Updated " + relativeTime(i.conv.UpdatedAt) }
func (i convItem) FilterValue() string { return i.conv.Title }

func relativeTime(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return t.Format("Jan 2")
	}
}

type modelItem struct{ name string }

func (i modelItem) Title() string       { return i.name }
func (i modelItem) Description() string { return "" }
func (i modelItem) FilterValue() string { return i.name }

type (
	convsLoadedMsg struct {
		items []db.Conversation
		err   error
	}
	convSelectedMsg struct {
		conv db.Conversation
		msgs []chatMsg
	}
	convCreatedMsg  struct{ id int64 }
	modelsLoadedMsg struct {
		models []string
		err    error
	}
)

type model struct {
	db     *sql.DB
	view   appView
	width  int
	height int
	errMsg string

	convID    int64
	convTitle string
	messages  []chatMsg
	isFirst   bool

	vp           viewport.Model
	ta           textarea.Model
	sp           spinner.Model
	ls           list.Model
	ml           list.Model
	renderer     *glamour.TermRenderer
	currentModel string

	loading         bool
	streamBuf       string
	thinkingBuf     string
	streamCh        chan ollama.Chunk
	cancelStream    func()
	thinkingEnabled bool
	showThinking    bool
}

func New(database *sql.DB, cfg config.Config) (tea.Model, error) {
	ta := textarea.New()
	ta.Placeholder = "Message (Enter to send, Alt+Enter for newline)..."
	ta.Focus()
	ta.ShowLineNumbers = false
	ta.SetHeight(inputH)
	ta.CharLimit = 0

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#89B4FA"))

	convID, err := db.CreateConversation(database, "New conversation")
	if err != nil {
		return nil, err
	}

	renderer, err := newRenderer(80)
	if err != nil {
		return nil, err
	}

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.
		Foreground(lipgloss.Color("#CBA6F7")).
		BorderLeftForeground(lipgloss.Color("#CBA6F7"))
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.
		Foreground(lipgloss.Color("#89B4FA")).
		BorderLeftForeground(lipgloss.Color("#CBA6F7"))

	ls := list.New([]list.Item{}, delegate, 0, 0)
	ls.Title = "Conversations"
	ls.Styles.Title = lipgloss.NewStyle().Foreground(lipgloss.Color("#CDD6F4")).Bold(true)
	ls.SetShowStatusBar(false)
	ls.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{
			key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new")),
			key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete")),
		}
	}

	ml := list.New([]list.Item{}, delegate, 0, 0)
	ml.Title = "Select Model"
	ml.Styles.Title = lipgloss.NewStyle().Foreground(lipgloss.Color("#CDD6F4")).Bold(true)
	ml.SetShowStatusBar(false)

	return &model{
		db:           database,
		view:         chatView,
		convID:       convID,
		convTitle:    "New conversation",
		isFirst:      true,
		currentModel: cfg.Model,
		vp:           viewport.New(0, 0),
		ta:           ta,
		sp:           sp,
		ls:           ls,
		ml:           ml,
		renderer:     renderer,
	}, nil
}

func (m *model) Init() tea.Cmd {
	return tea.Batch(textarea.Blink, m.sp.Tick)
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resize()
		return m, nil

	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			m.stopStream()
			return m, tea.Quit
		}
		switch m.view {
		case chatView:
			if cmd, handled := m.chatKey(msg); handled {
				return m, cmd
			}
		case listView:
			if cmd, handled := m.listKey(msg); handled {
				return m, cmd
			}
		case modelView:
			if cmd, handled := m.modelKey(msg); handled {
				return m, cmd
			}
		}

	case spinner.TickMsg:
		if m.loading {
			var cmd tea.Cmd
			m.sp, cmd = m.sp.Update(msg)
			cmds = append(cmds, cmd)
		}

	case streamMsg:
		return m.onChunk(msg)

	case convsLoadedMsg:
		if msg.err != nil {
			m.errMsg = msg.err.Error()
		} else {
			items := make([]list.Item, len(msg.items))
			for i, c := range msg.items {
				items[i] = convItem{conv: c}
			}
			m.ls.SetItems(items)
		}

	case convSelectedMsg:
		m.stopStream()
		m.convID = msg.conv.ID
		m.convTitle = msg.conv.Title
		m.messages = msg.msgs
		m.isFirst = len(msg.msgs) == 0
		m.loading = false
		m.streamBuf = ""
		m.thinkingBuf = ""
		m.errMsg = ""
		m.view = chatView
		m.ta.Focus()
		m.refreshViewport()
		return m, textarea.Blink

	case convCreatedMsg:
		m.stopStream()
		m.convID = msg.id
		m.convTitle = "New conversation"
		m.messages = nil
		m.isFirst = true
		m.loading = false
		m.streamBuf = ""
		m.thinkingBuf = ""
		m.errMsg = ""
		m.view = chatView
		m.ta.Focus()
		m.refreshViewport()
		return m, textarea.Blink

	case modelsLoadedMsg:
		if msg.err != nil {
			m.errMsg = msg.err.Error()
		} else {
			items := make([]list.Item, len(msg.models))
			for i, name := range msg.models {
				items[i] = modelItem{name: name}
			}
			m.ml.SetItems(items)
			m.ml.SetSize(m.width, m.height)
			m.view = modelView
		}
	}

	switch m.view {
	case chatView:
		var c1, c2 tea.Cmd
		m.ta, c1 = m.ta.Update(msg)
		m.vp, c2 = m.vp.Update(msg)
		cmds = append(cmds, c1, c2)
	case listView:
		var c tea.Cmd
		m.ls, c = m.ls.Update(msg)
		cmds = append(cmds, c)
	case modelView:
		var c tea.Cmd
		m.ml, c = m.ml.Update(msg)
		cmds = append(cmds, c)
	}

	return m, tea.Batch(cmds...)
}

func (m *model) stopStream() {
	if m.cancelStream != nil {
		m.cancelStream()
		m.cancelStream = nil
	}
	m.loading = false
}

func (m *model) chatKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	switch msg.Type {
	case tea.KeyTab:
		m.view = listView
		m.ls.SetSize(m.width, m.height)
		return loadConvsCmd(m.db), true
	case tea.KeyCtrlP:
		return fetchModelsCmd(), true
	case tea.KeyCtrlT:
		if !m.loading {
			m.thinkingEnabled = !m.thinkingEnabled
			m.refreshViewport()
		}
		return nil, true
	case tea.KeyCtrlY:
		if m.thinkingEnabled {
			m.showThinking = !m.showThinking
			m.refreshViewport()
		}
		return nil, true
	case tea.KeyEnter:
		if !msg.Alt && !m.loading && strings.TrimSpace(m.ta.Value()) != "" {
			return m.sendMsg(), true
		}
	}
	return nil, false
}

func (m *model) modelKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	filtering := m.ml.FilterState() == list.Filtering
	switch msg.Type {
	case tea.KeyEscape, tea.KeyTab:
		m.view = chatView
		m.ta.Focus()
		return textarea.Blink, true
	case tea.KeyEnter:
		if !filtering {
			if sel := m.ml.SelectedItem(); sel != nil {
				m.currentModel = sel.(modelItem).name
				go config.Save(config.Config{Model: m.currentModel})
				m.view = chatView
				m.ta.Focus()
				return textarea.Blink, true
			}
		}
	}
	return nil, false
}

func (m *model) listKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	filtering := m.ls.FilterState() == list.Filtering
	switch msg.Type {
	case tea.KeyEscape:
		if !filtering {
			m.view = chatView
			m.ta.Focus()
			return textarea.Blink, true
		}
	case tea.KeyTab:
		m.view = chatView
		m.ta.Focus()
		return textarea.Blink, true
	case tea.KeyEnter:
		if !filtering {
			if sel := m.ls.SelectedItem(); sel != nil {
				return loadConvCmd(m.db, sel.(convItem).conv), true
			}
		}
	case tea.KeyRunes:
		if !filtering {
			switch string(msg.Runes) {
			case "n":
				return createConvCmd(m.db), true
			case "d":
				if sel := m.ls.SelectedItem(); sel != nil {
					return deleteConvCmd(m.db, sel.(convItem).conv.ID), true
				}
			}
		}
	}
	return nil, false
}

func (m *model) sendMsg() tea.Cmd {
	m.stopStream()

	content := strings.TrimSpace(m.ta.Value())
	m.ta.Reset()
	m.errMsg = ""

	if m.isFirst {
		title := content
		if len([]rune(title)) > 50 {
			title = string([]rune(title)[:50]) + "..."
		}
		m.convTitle = title
		m.isFirst = false
		if err := db.UpdateTitle(m.db, m.convID, title); err != nil {
			m.errMsg = err.Error()
		}
	}

	if err := db.SaveMessage(m.db, m.convID, "user", content, ""); err != nil {
		m.errMsg = err.Error()
	}

	m.messages = append(m.messages, chatMsg{role: "user", content: content})
	m.loading = true
	m.streamBuf = ""
	m.thinkingBuf = ""

	ctx, cancel := context.WithCancel(context.Background())
	m.cancelStream = cancel
	m.streamCh = make(chan ollama.Chunk, 10)

	ollama.StartStream(ctx, toOllamaMsgs(m.messages), m.currentModel, m.thinkingEnabled, m.streamCh)
	m.refreshViewport()

	return tea.Batch(waitForChunk(m.convID, m.streamCh), m.sp.Tick)
}

func waitForChunk(convID int64, ch <-chan ollama.Chunk) tea.Cmd {
	return func() tea.Msg {
		chunk, ok := <-ch
		if !ok {
			return streamMsg{convID: convID, chunk: ollama.Chunk{Done: true}}
		}
		return streamMsg{convID: convID, chunk: chunk}
	}
}

func (m *model) onChunk(msg streamMsg) (tea.Model, tea.Cmd) {
	if msg.convID != m.convID {
		return m, nil
	}

	if msg.chunk.Err != nil {
		m.loading = false
		m.errMsg = msg.chunk.Err.Error()
		m.refreshViewport()
		return m, nil
	}

	if msg.chunk.Done {
		m.loading = false
		content := m.streamBuf
		thinking := m.thinkingBuf
		m.streamBuf = ""
		m.thinkingBuf = ""
		m.cancelStream = nil
		m.messages = append(m.messages, chatMsg{
			role:     "assistant",
			content:  content,
			thinking: thinking,
		})
		if err := db.SaveMessage(m.db, m.convID, "assistant", content, thinking); err != nil {
			m.errMsg = err.Error()
		}
		m.refreshViewport()
		return m, nil
	}

	m.thinkingBuf += msg.chunk.Thinking
	m.streamBuf += msg.chunk.Content
	m.refreshViewport()

	return m, waitForChunk(m.convID, m.streamCh)
}

func (m *model) resize() {
	vpH := m.height - headerH - footerH - inputH - borderH
	if vpH < 1 {
		vpH = 1
	}
	m.vp.Width = m.width
	m.vp.Height = vpH

	taW := m.width - borderH
	if taW < 1 {
		taW = 1
	}
	m.ta.SetWidth(taW)
	m.ls.SetSize(m.width, m.height)

	ww := m.width - 4
	if ww < 20 {
		ww = 20
	}
	if r, err := newRenderer(ww); err == nil {
		m.renderer = r
	}
	m.refreshViewport()
}

func (m *model) refreshViewport() {
	m.vp.SetContent(m.renderMsgs())
	m.vp.GotoBottom()
}

func loadConvsCmd(database *sql.DB) tea.Cmd {
	return func() tea.Msg {
		convs, err := db.ListConversations(database)
		return convsLoadedMsg{items: convs, err: err}
	}
}

func loadConvCmd(database *sql.DB, conv db.Conversation) tea.Cmd {
	return func() tea.Msg {
		dbMsgs, err := db.GetMessages(database, conv.ID)
		if err != nil {
			return convsLoadedMsg{err: err}
		}
		msgs := make([]chatMsg, len(dbMsgs))
		for i, msg := range dbMsgs {
			msgs[i] = chatMsg{role: msg.Role, content: msg.Content, thinking: msg.Thinking}
		}
		return convSelectedMsg{conv: conv, msgs: msgs}
	}
}

func createConvCmd(database *sql.DB) tea.Cmd {
	return func() tea.Msg {
		id, err := db.CreateConversation(database, "New conversation")
		if err != nil {
			return convsLoadedMsg{err: err}
		}
		return convCreatedMsg{id: id}
	}
}

func fetchModelsCmd() tea.Cmd {
	return func() tea.Msg {
		models, err := ollama.FetchModels()
		return modelsLoadedMsg{models: models, err: err}
	}
}

func deleteConvCmd(database *sql.DB, id int64) tea.Cmd {
	return func() tea.Msg {
		if err := db.DeleteConversation(database, id); err != nil {
			return convsLoadedMsg{err: err}
		}
		convs, err := db.ListConversations(database)
		return convsLoadedMsg{items: convs, err: err}
	}
}

func newRenderer(wordWrap int) (*glamour.TermRenderer, error) {
	s := gstyles.DarkStyleConfig
	s.H2 = gansi.StyleBlock{StylePrimitive: gansi.StylePrimitive{Color: sp("75"), Bold: bp(true)}}
	s.H3 = gansi.StyleBlock{StylePrimitive: gansi.StylePrimitive{Color: sp("39"), Bold: bp(true)}}
	s.H4 = gansi.StyleBlock{StylePrimitive: gansi.StylePrimitive{Color: sp("246"), Italic: bp(true)}}
	s.H5 = gansi.StyleBlock{StylePrimitive: gansi.StylePrimitive{Color: sp("244"), Italic: bp(true)}}
	s.H6 = gansi.StyleBlock{StylePrimitive: gansi.StylePrimitive{Color: sp("240")}}
	return glamour.NewTermRenderer(glamour.WithStyles(s), glamour.WithWordWrap(wordWrap))
}

func sp(s string) *string { return &s }
func bp(b bool) *bool     { return &b }
