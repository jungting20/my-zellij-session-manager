package main

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func (m model) Init() tea.Cmd {
	return fetchSessions
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case sessionsRefreshedMsg:
		m.sessions = msg.sessions
		filtered := m.filteredSessions()
		if m.cursor >= len(filtered) && len(filtered) > 0 {
			m.cursor = len(filtered) - 1
		}
		m.statusMsg = ""
		return m, nil

	case errMsg:
		m.statusMsg = msg.err
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	// textinput 위임 (KeyMsg가 아닌 경우만 - blink 등 내부 메시지)
	if m.mode == modeRename || m.mode == modeNew {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	if m.mode == modeList || m.mode == modeSearch {
		var cmd tea.Cmd
		m.search, cmd = m.search.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.Type == tea.KeyCtrlC {
		return m, tea.Quit
	}

	switch m.mode {
	case modeRename, modeNew:
		return m.handleInputMode(msg)
	case modeSearch:
		return m.handleSearchMode(msg)
	case modeConfirmKill, modeConfirmDelete:
		return m.handleConfirmMode(msg)
	case modeHelp:
		return m.handleHelpMode()
	default:
		return m.handleListMode(msg)
	}
}

func (m model) handleInputMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		m.mode = modeList
		m.input.SetValue("")
		m.input.Blur()
		m.search.Focus()
		return m, nil
	case tea.KeyEnter:
		val := strings.TrimSpace(m.input.Value())
		prevMode := m.mode
		m.input.SetValue("")
		m.input.Blur()
		m.mode = modeList
		m.search.Focus()
		if val == "" {
			return m, nil
		}
		if prevMode == modeNew {
			return m, newSession(val)
		}
		return m, renameSession(val)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m model) handleSearchMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		m.mode = modeList
		m.search.SetValue("")
		m.cursor = 0
		return m, nil
	case tea.KeyEnter:
		if s, ok := m.selectedSession(); ok {
			return m, switchSession(s.name)
		}
		return m, nil
	case tea.KeyUp:
		filtered := m.filteredSessions()
		if len(filtered) > 0 {
			m.cursor = (m.cursor - 1 + len(filtered)) % len(filtered)
		}
		return m, nil
	case tea.KeyDown:
		filtered := m.filteredSessions()
		if len(filtered) > 0 {
			m.cursor = (m.cursor + 1) % len(filtered)
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.search, cmd = m.search.Update(msg)
	m.cursor = 0
	return m, cmd
}

func (m model) handleConfirmMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case msg.Type == tea.KeyEsc || (msg.Type == tea.KeyRunes && string(msg.Runes) == "n"):
		m.mode = modeList
		m.search.Focus()
		return m, nil
	case msg.Type == tea.KeyRunes && string(msg.Runes) == "y":
		s, ok := m.selectedSession()
		if !ok {
			m.mode = modeList
			m.search.Focus()
			return m, nil
		}
		prevMode := m.mode
		m.mode = modeList
		m.search.Focus()
		if prevMode == modeConfirmKill {
			return m, killSession(s.name)
		}
		return m, deleteSession(s.name)
	}
	return m, nil
}

func (m model) handleHelpMode() (tea.Model, tea.Cmd) {
	m.mode = modeList
	m.search.Focus()
	return m, nil
}

func (m model) handleListMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	filtered := m.filteredSessions()

	switch {
	case msg.Type == tea.KeyUp || (msg.Type == tea.KeyRunes && string(msg.Runes) == "k"):
		if len(filtered) > 0 {
			m.cursor = (m.cursor - 1 + len(filtered)) % len(filtered)
		}

	case msg.Type == tea.KeyDown || (msg.Type == tea.KeyRunes && string(msg.Runes) == "j"):
		if len(filtered) > 0 {
			m.cursor = (m.cursor + 1) % len(filtered)
		}

	case msg.Type == tea.KeyEnter:
		if s, ok := m.selectedSession(); ok {
			return m, switchSession(s.name)
		}

	case msg.Type == tea.KeyEsc:
		m.search.SetValue("")
		m.cursor = 0

	case msg.Type == tea.KeyRunes && string(msg.Runes) == "r":
		if s, ok := m.selectedSession(); ok {
			m.mode = modeRename
			m.search.Blur()
			m.input.SetValue(s.name)
			m.input.Focus()
			m.input.CursorEnd()
		}

	case msg.Type == tea.KeyRunes && string(msg.Runes) == "n":
		m.mode = modeNew
		m.search.Blur()
		m.input.SetValue("")
		m.input.Focus()

	case msg.Type == tea.KeyRunes && string(msg.Runes) == "d":
		if _, ok := m.selectedSession(); ok {
			m.mode = modeConfirmKill
		}

	case msg.Type == tea.KeyRunes && string(msg.Runes) == "x":
		if _, ok := m.selectedSession(); ok {
			m.mode = modeConfirmDelete
		}

	case msg.Type == tea.KeyRunes && string(msg.Runes) == "R":
		return m, fetchSessions

	case msg.Type == tea.KeyRunes && string(msg.Runes) == "?":
		m.mode = modeHelp

	case msg.Type == tea.KeyRunes && string(msg.Runes) == "/":
		m.mode = modeSearch
		m.search.Focus()
	}

	return m, nil
}
