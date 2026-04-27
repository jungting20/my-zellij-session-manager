package main

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
)

func newModel(sessions []session) model {
	ti := textinput.New()
	ti.CharLimit = 128

	si := textinput.New()
	si.Placeholder = "세션 검색..."
	si.CharLimit = 128
	si.Focus()

	return model{
		sessions: sessions,
		mode:     modeSearch,
		input:    ti,
		search:   si,
	}
}

func (m model) filteredSessions() []session {
	q := strings.TrimSpace(m.search.Value())
	if q == "" {
		return m.sessions
	}
	q = strings.ToLower(q)
	var result []session
	for _, s := range m.sessions {
		if strings.Contains(strings.ToLower(s.name), q) {
			result = append(result, s)
		}
	}
	return result
}

func (m model) selectedSession() (session, bool) {
	filtered := m.filteredSessions()
	if len(filtered) == 0 || m.cursor < 0 || m.cursor >= len(filtered) {
		return session{}, false
	}
	return filtered[m.cursor], true
}
