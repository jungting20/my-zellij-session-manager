package main

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// ─── handleKey - 공통 ────────────────────────────────────────────────────────

func TestHandleKey_CtrlCQuitsAllModes(t *testing.T) {
	modes := []viewMode{modeList, modeSearch, modeRename, modeNew, modeConfirmKill, modeConfirmDelete, modeHelp}
	for _, mode := range modes {
		m := newModel([]session{{name: "s1", createdAt: "1h"}})
		m.mode = mode
		_, cmd := m.handleKey(tea.KeyMsg{Type: tea.KeyCtrlC})
		if cmd == nil {
			t.Fatalf("mode %v: expected quit command, got nil", mode)
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Errorf("mode %v: expected tea.QuitMsg, got %T", mode, cmd())
		}
	}
}

// ─── handleInputMode ─────────────────────────────────────────────────────────

func TestHandleInputMode_EscReturnsToList(t *testing.T) {
	for _, mode := range []viewMode{modeRename, modeNew} {
		m := newModel([]session{{name: "sess1", createdAt: "1h"}})
		m.mode = mode
		newM, _ := m.handleInputMode(tea.KeyMsg{Type: tea.KeyEsc})
		if newM.(model).mode != modeList {
			t.Errorf("mode %v: Esc should return to modeList", mode)
		}
	}
}

func TestHandleInputMode_EscClearsInput(t *testing.T) {
	m := newModel([]session{{name: "sess1", createdAt: "1h"}})
	m.mode = modeRename
	m.input.SetValue("something")
	newM, _ := m.handleInputMode(tea.KeyMsg{Type: tea.KeyEsc})
	if newM.(model).input.Value() != "" {
		t.Errorf("Esc should clear input, got '%s'", newM.(model).input.Value())
	}
}

func TestHandleInputMode_EnterRenameSession(t *testing.T) {
	m := newModel([]session{{name: "sess1", createdAt: "1h"}})
	m.mode = modeRename
	m.input.SetValue("newname")
	_, cmd := m.handleInputMode(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter in modeRename should return renameSession command")
	}
}

func TestHandleInputMode_EnterNewSession(t *testing.T) {
	m := newModel([]session{})
	m.mode = modeNew
	m.input.SetValue("newsession")
	_, cmd := m.handleInputMode(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter in modeNew should return newSession command")
	}
}

func TestHandleInputMode_EnterEmptyValueDoesNothing(t *testing.T) {
	m := newModel([]session{})
	m.mode = modeNew
	m.input.SetValue("   ")
	_, cmd := m.handleInputMode(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		t.Errorf("Enter with empty value should return nil cmd, got %v", cmd)
	}
}

// ─── handleSearchMode ────────────────────────────────────────────────────────

func TestHandleSearchMode_EscReturnsToList(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}})
	m.mode = modeSearch
	newM, _ := m.handleSearchMode(tea.KeyMsg{Type: tea.KeyEsc})
	if newM.(model).mode != modeList {
		t.Errorf("Esc should return to modeList")
	}
}

func TestHandleSearchMode_EscClearsSearch(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}})
	m.mode = modeSearch
	m.search.SetValue("abc")
	newM, _ := m.handleSearchMode(tea.KeyMsg{Type: tea.KeyEsc})
	if newM.(model).search.Value() != "" {
		t.Errorf("Esc should clear search value, got '%s'", newM.(model).search.Value())
	}
}

func TestHandleSearchMode_EnterSwitchesSession(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}})
	m.mode = modeSearch
	m.search.SetValue("s1")
	_, cmd := m.handleSearchMode(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter with match should return switchSession command")
	}
}

func TestHandleSearchMode_EnterNoMatchDoesNothing(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}})
	m.mode = modeSearch
	m.search.SetValue("nomatch")
	_, cmd := m.handleSearchMode(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		t.Errorf("Enter with no match should return nil cmd, got %v", cmd)
	}
}

func TestHandleSearchMode_DownMovesCursor(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}, {name: "s2", createdAt: "2h"}})
	m.mode = modeSearch
	newM, _ := m.handleSearchMode(tea.KeyMsg{Type: tea.KeyDown})
	if newM.(model).cursor != 1 {
		t.Errorf("Down should move cursor to 1, got %d", newM.(model).cursor)
	}
}

func TestHandleSearchMode_UpMovesCursor(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}, {name: "s2", createdAt: "2h"}})
	m.mode = modeSearch
	m.cursor = 1
	newM, _ := m.handleSearchMode(tea.KeyMsg{Type: tea.KeyUp})
	if newM.(model).cursor != 0 {
		t.Errorf("Up should move cursor to 0, got %d", newM.(model).cursor)
	}
}

func TestHandleSearchMode_DownLoopsToFirst(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}, {name: "s2", createdAt: "2h"}})
	m.mode = modeSearch
	m.cursor = 1
	newM, _ := m.handleSearchMode(tea.KeyMsg{Type: tea.KeyDown})
	if newM.(model).cursor != 0 {
		t.Errorf("Down at last item should loop to 0, got %d", newM.(model).cursor)
	}
}

func TestHandleSearchMode_UpLoopsToLast(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}, {name: "s2", createdAt: "2h"}})
	m.mode = modeSearch
	m.cursor = 0
	newM, _ := m.handleSearchMode(tea.KeyMsg{Type: tea.KeyUp})
	if newM.(model).cursor != 1 {
		t.Errorf("Up at first item should loop to last (1), got %d", newM.(model).cursor)
	}
}

func TestHandleSearchMode_ActionKeysIgnored(t *testing.T) {
	for _, r := range []rune{'r', 'n', 'd', 'x'} {
		m := newModel([]session{{name: "sess1", createdAt: "1h"}})
		m.mode = modeSearch
		newM, _ := m.handleSearchMode(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		if newM.(model).mode != modeSearch {
			t.Errorf("action key '%c' should be ignored in modeSearch", r)
		}
	}
}

// ─── handleConfirmMode ───────────────────────────────────────────────────────

func TestHandleConfirmMode_NReturnsToList(t *testing.T) {
	for _, mode := range []viewMode{modeConfirmKill, modeConfirmDelete} {
		m := newModel([]session{{name: "sess1", createdAt: "1h"}})
		m.mode = mode
		newM, _ := m.handleConfirmMode(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
		if newM.(model).mode != modeList {
			t.Errorf("mode %v: 'n' should return to modeList", mode)
		}
	}
}

func TestHandleConfirmMode_EscReturnsToList(t *testing.T) {
	for _, mode := range []viewMode{modeConfirmKill, modeConfirmDelete} {
		m := newModel([]session{{name: "sess1", createdAt: "1h"}})
		m.mode = mode
		newM, _ := m.handleConfirmMode(tea.KeyMsg{Type: tea.KeyEsc})
		if newM.(model).mode != modeList {
			t.Errorf("mode %v: Esc should return to modeList", mode)
		}
	}
}

func TestHandleConfirmMode_YKillsSession(t *testing.T) {
	m := newModel([]session{{name: "sess1", createdAt: "1h"}})
	m.mode = modeConfirmKill
	_, cmd := m.handleConfirmMode(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if cmd == nil {
		t.Fatal("'y' in modeConfirmKill should return killSession command")
	}
}

func TestHandleConfirmMode_YDeletesSession(t *testing.T) {
	m := newModel([]session{{name: "sess1", createdAt: "1h"}})
	m.mode = modeConfirmDelete
	_, cmd := m.handleConfirmMode(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if cmd == nil {
		t.Fatal("'y' in modeConfirmDelete should return deleteSession command")
	}
}

// ─── handleHelpMode ──────────────────────────────────────────────────────────

func TestHandleHelpMode_AnyKeyReturnsToList(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}})
	m.mode = modeHelp
	newM, _ := m.handleHelpMode()
	if newM.(model).mode != modeList {
		t.Errorf("handleHelpMode should return to modeList")
	}
}

// ─── handleListMode ──────────────────────────────────────────────────────────

func TestHandleListMode_UpMovesCursor(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}, {name: "s2", createdAt: "2h"}})
	m.mode = modeList
	m.cursor = 1
	newM, _ := m.handleListMode(tea.KeyMsg{Type: tea.KeyUp})
	if newM.(model).cursor != 0 {
		t.Errorf("Up should move cursor to 0, got %d", newM.(model).cursor)
	}
}

func TestHandleListMode_UpLoopsToLast(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}, {name: "s2", createdAt: "2h"}})
	m.mode = modeList
	m.cursor = 0
	newM, _ := m.handleListMode(tea.KeyMsg{Type: tea.KeyUp})
	if newM.(model).cursor != 1 {
		t.Errorf("Up at first item should loop to last (1), got %d", newM.(model).cursor)
	}
}

func TestHandleListMode_DownMovesCursor(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}, {name: "s2", createdAt: "2h"}})
	m.mode = modeList
	newM, _ := m.handleListMode(tea.KeyMsg{Type: tea.KeyDown})
	if newM.(model).cursor != 1 {
		t.Errorf("Down should move cursor to 1, got %d", newM.(model).cursor)
	}
}

func TestHandleListMode_DownLoopsToFirst(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}, {name: "s2", createdAt: "2h"}})
	m.mode = modeList
	m.cursor = 1
	newM, _ := m.handleListMode(tea.KeyMsg{Type: tea.KeyDown})
	if newM.(model).cursor != 0 {
		t.Errorf("Down at last item should loop to 0, got %d", newM.(model).cursor)
	}
}

func TestHandleListMode_EnterSwitchesSession(t *testing.T) {
	m := newModel([]session{{name: "sess1", createdAt: "1h"}})
	m.mode = modeList
	_, cmd := m.handleListMode(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter should return switchSession command")
	}
}

func TestHandleListMode_REntersRenameMode(t *testing.T) {
	m := newModel([]session{{name: "sess1", createdAt: "1h"}})
	m.mode = modeList
	newM, _ := m.handleListMode(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	nm := newM.(model)
	if nm.mode != modeRename {
		t.Errorf("'r' should enter modeRename, got %v", nm.mode)
	}
	if nm.input.Value() != "sess1" {
		t.Errorf("input should be prefilled with session name, got '%s'", nm.input.Value())
	}
}

func TestHandleListMode_NEntersNewMode(t *testing.T) {
	m := newModel([]session{{name: "sess1", createdAt: "1h"}})
	m.mode = modeList
	newM, _ := m.handleListMode(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	if newM.(model).mode != modeNew {
		t.Errorf("'n' should enter modeNew, got %v", newM.(model).mode)
	}
}

func TestHandleListMode_DEntersConfirmKill(t *testing.T) {
	m := newModel([]session{{name: "sess1", createdAt: "1h"}})
	m.mode = modeList
	newM, _ := m.handleListMode(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	if newM.(model).mode != modeConfirmKill {
		t.Errorf("'d' should enter modeConfirmKill, got %v", newM.(model).mode)
	}
}

func TestHandleListMode_XEntersConfirmDelete(t *testing.T) {
	m := newModel([]session{{name: "sess1", createdAt: "1h"}})
	m.mode = modeList
	newM, _ := m.handleListMode(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	if newM.(model).mode != modeConfirmDelete {
		t.Errorf("'x' should enter modeConfirmDelete, got %v", newM.(model).mode)
	}
}

func TestHandleListMode_SlashEntersSearchMode(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}})
	m.mode = modeList
	newM, _ := m.handleListMode(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	if newM.(model).mode != modeSearch {
		t.Errorf("'/' should enter modeSearch, got %v", newM.(model).mode)
	}
}

func TestHandleListMode_QuestionEntersHelpMode(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}})
	m.mode = modeList
	newM, _ := m.handleListMode(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	if newM.(model).mode != modeHelp {
		t.Errorf("'?' should enter modeHelp, got %v", newM.(model).mode)
	}
}

func TestHandleListMode_EscClearsSearch(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}})
	m.mode = modeList
	m.search.SetValue("abc")
	newM, _ := m.handleListMode(tea.KeyMsg{Type: tea.KeyEsc})
	if newM.(model).search.Value() != "" {
		t.Errorf("Esc should clear search value, got '%s'", newM.(model).search.Value())
	}
}

// ─── Update - 메시지 처리 ────────────────────────────────────────────────────

func TestUpdate_SessionsRefreshed(t *testing.T) {
	m := newModel([]session{{name: "old", createdAt: "1h"}})
	newSessions := []session{
		{name: "new1", createdAt: "2h"},
		{name: "new2", createdAt: "3h"},
	}
	newM, _ := m.Update(sessionsRefreshedMsg{sessions: newSessions})
	nm := newM.(model)
	if len(nm.sessions) != 2 {
		t.Errorf("expected 2 sessions after refresh, got %d", len(nm.sessions))
	}
	if nm.sessions[0].name != "new1" {
		t.Errorf("expected 'new1', got '%s'", nm.sessions[0].name)
	}
}

func TestUpdate_ErrMsgSetsStatusBar(t *testing.T) {
	m := newModel([]session{{name: "sess1", createdAt: "1h"}})
	newM, _ := m.Update(errMsg{err: "zellij: command not found"})
	nm := newM.(model)
	if nm.statusMsg != "zellij: command not found" {
		t.Errorf("expected statusMsg to contain error, got '%s'", nm.statusMsg)
	}
}
