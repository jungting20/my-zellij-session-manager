package main

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// ─── model.Update - 키 입력 ──────────────────────────────────────────────────

func TestUpdate_CtrlCQuitsApp(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}})
	m.mode = modeList
	msg := tea.KeyMsg{Type: tea.KeyCtrlC}
	_, cmd := m.Update(msg)
	if cmd == nil {
		t.Fatal("expected a quit command, got nil")
	}
	result := cmd()
	if _, ok := result.(tea.QuitMsg); !ok {
		t.Errorf("expected tea.QuitMsg, got %T", result)
	}
}

func TestUpdate_RKeyEntersRenameMode(t *testing.T) {
	sessions := []session{{name: "sess1", createdAt: "1h"}}
	m := newModel(sessions)
	m.mode = modeList
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}}
	newM, _ := m.Update(msg)
	nm := newM.(model)
	if nm.mode != modeRename {
		t.Errorf("expected modeRename after 'r', got %v", nm.mode)
	}
	if nm.input.Value() != "sess1" {
		t.Errorf("input should be prefilled with session name, got '%s'", nm.input.Value())
	}
}

func TestUpdate_NKeyEntersNewMode(t *testing.T) {
	m := newModel([]session{{name: "sess1", createdAt: "1h"}})
	m.mode = modeList
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}}
	newM, _ := m.Update(msg)
	nm := newM.(model)
	if nm.mode != modeNew {
		t.Errorf("expected modeNew after 'n', got %v", nm.mode)
	}
	if nm.input.Value() != "" {
		t.Errorf("input should be empty for new session, got '%s'", nm.input.Value())
	}
}

func TestUpdate_DKeyEntersConfirmKill(t *testing.T) {
	sessions := []session{{name: "sess1", createdAt: "1h"}}
	m := newModel(sessions)
	m.mode = modeList
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}}
	newM, _ := m.Update(msg)
	nm := newM.(model)
	if nm.mode != modeConfirmKill {
		t.Errorf("expected modeConfirmKill after 'd', got %v", nm.mode)
	}
}

func TestUpdate_XKeyEntersConfirmDelete(t *testing.T) {
	sessions := []session{{name: "sess1", createdAt: "1h"}}
	m := newModel(sessions)
	m.mode = modeList
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}}
	newM, _ := m.Update(msg)
	nm := newM.(model)
	if nm.mode != modeConfirmDelete {
		t.Errorf("expected modeConfirmDelete after 'x', got %v", nm.mode)
	}
}

func TestUpdate_EscCancelsSubMode(t *testing.T) {
	sessions := []session{{name: "sess1", createdAt: "1h"}}
	m := newModel(sessions)
	m.mode = modeRename
	msg := tea.KeyMsg{Type: tea.KeyEsc}
	newM, _ := m.Update(msg)
	nm := newM.(model)
	if nm.mode != modeList {
		t.Errorf("Esc should return to modeList, got %v", nm.mode)
	}
}

func TestUpdate_ConfirmKill_NoRetainsMode(t *testing.T) {
	sessions := []session{{name: "sess1", createdAt: "1h"}}
	m := newModel(sessions)
	m.mode = modeConfirmKill
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}}
	newM, _ := m.Update(msg)
	nm := newM.(model)
	if nm.mode != modeList {
		t.Errorf("'n' on confirm should return to modeList, got %v", nm.mode)
	}
}

func TestUpdate_ConfirmDelete_NoRetainsMode(t *testing.T) {
	sessions := []session{{name: "sess1", createdAt: "1h"}}
	m := newModel(sessions)
	m.mode = modeConfirmDelete
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}}
	newM, _ := m.Update(msg)
	nm := newM.(model)
	if nm.mode != modeList {
		t.Errorf("'n' on confirm should return to modeList, got %v", nm.mode)
	}
}

// ─── modeSearch ──────────────────────────────────────────────────────────────

func TestUpdate_SlashKeyEntersSearchMode(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}})
	m.mode = modeList
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}}
	newM, _ := m.Update(msg)
	nm := newM.(model)
	if nm.mode != modeSearch {
		t.Errorf("expected modeSearch after '/', got %v", nm.mode)
	}
}

func TestUpdate_SearchMode_ActionKeyIsIgnored(t *testing.T) {
	sessions := []session{{name: "sess1", createdAt: "1h"}}
	m := newModel(sessions)
	m.mode = modeSearch

	for _, r := range []rune{'r', 'n', 'd', 'x'} {
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
		newM, _ := m.Update(msg)
		nm := newM.(model)
		if nm.mode != modeSearch {
			t.Errorf("action key '%c' should be ignored in modeSearch, got mode %v", r, nm.mode)
		}
	}
}

func TestUpdate_SearchMode_EscReturnsToList(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}})
	m.mode = modeSearch
	msg := tea.KeyMsg{Type: tea.KeyEsc}
	newM, _ := m.Update(msg)
	nm := newM.(model)
	if nm.mode != modeList {
		t.Errorf("Esc in modeSearch should return to modeList, got %v", nm.mode)
	}
}

func TestUpdate_SearchMode_EscClearsSearchValue(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}})
	m.mode = modeSearch
	m.search.SetValue("abc")
	msg := tea.KeyMsg{Type: tea.KeyEsc}
	newM, _ := m.Update(msg)
	nm := newM.(model)
	if nm.search.Value() != "" {
		t.Errorf("Esc in modeSearch should clear search value, got '%s'", nm.search.Value())
	}
}

func TestUpdate_SearchMode_EnterReturnsToList(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}})
	m.mode = modeSearch
	m.search.SetValue("s1")
	msg := tea.KeyMsg{Type: tea.KeyEnter}
	newM, _ := m.Update(msg)
	nm := newM.(model)
	if nm.mode != modeList {
		t.Errorf("Enter in modeSearch should return to modeList, got %v", nm.mode)
	}
}

func TestUpdate_SearchMode_EnterKeepsSearchValue(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}})
	m.mode = modeSearch
	m.search.SetValue("s1")
	msg := tea.KeyMsg{Type: tea.KeyEnter}
	newM, _ := m.Update(msg)
	nm := newM.(model)
	if nm.search.Value() != "s1" {
		t.Errorf("Enter in modeSearch should keep search value, got '%s'", nm.search.Value())
	}
}

// ─── sessionsRefreshedMsg ─────────────────────────────────────────────────────

func TestUpdate_SessionsRefreshed(t *testing.T) {
	m := newModel([]session{{name: "old", createdAt: "1h"}})
	newSessions := []session{
		{name: "new1", createdAt: "2h"},
		{name: "new2", createdAt: "3h"},
	}
	msg := sessionsRefreshedMsg{sessions: newSessions}
	newM, _ := m.Update(msg)
	nm := newM.(model)
	if len(nm.sessions) != 2 {
		t.Errorf("expected 2 sessions after refresh, got %d", len(nm.sessions))
	}
	if nm.sessions[0].name != "new1" {
		t.Errorf("expected 'new1', got '%s'", nm.sessions[0].name)
	}
}

// ─── errMsg ──────────────────────────────────────────────────────────────────

func TestUpdate_ErrMsgSetsStatusBar(t *testing.T) {
	m := newModel([]session{{name: "sess1", createdAt: "1h"}})
	msg := errMsg{err: "zellij: command not found"}
	newM, _ := m.Update(msg)
	nm := newM.(model)
	if nm.statusMsg != "zellij: command not found" {
		t.Errorf("expected statusMsg to contain error, got '%s'", nm.statusMsg)
	}
}
