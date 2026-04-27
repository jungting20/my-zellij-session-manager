package main

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// ─── parseSessions ───────────────────────────────────────────────────────────

func TestParseSessions_Normal(t *testing.T) {
	raw := "[32;1msuni[m [Created [35;1m16days 7h 6m 20s[m ago] \n" +
		"[32;1mstudy[m [Created [35;1m15days 53m 49s[m ago] \n"

	sessions := parseSessions(raw)
	if len(sessions) != 2 {
		t.Fatalf("expected 2 sessions, got %d", len(sessions))
	}

	if sessions[0].name != "suni" {
		t.Errorf("expected name 'suni', got '%s'", sessions[0].name)
	}
	if sessions[0].createdAt != "16days 7h 6m 20s" {
		t.Errorf("unexpected createdAt: %s", sessions[0].createdAt)
	}
	if sessions[0].exited {
		t.Error("expected exited=false for suni")
	}
	if sessions[0].current {
		t.Error("expected current=false for suni")
	}
}

func TestParseSessions_Current(t *testing.T) {
	raw := "[32;1mdevelop-session-manager[m [Created [35;1m4h 42m 20s[m ago] (current)\n"

	sessions := parseSessions(raw)
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}

	s := sessions[0]
	if s.name != "develop-session-manager" {
		t.Errorf("expected 'develop-session-manager', got '%s'", s.name)
	}
	if !s.current {
		t.Error("expected current=true")
	}
	if s.exited {
		t.Error("expected exited=false")
	}
}

func TestParseSessions_Exited(t *testing.T) {
	raw := "[32;1mold-session[m [Created [35;1m2days 3h[m ago] (EXITED - attach to resurrect)\n"

	sessions := parseSessions(raw)
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}

	s := sessions[0]
	if s.name != "old-session" {
		t.Errorf("expected 'old-session', got '%s'", s.name)
	}
	if !s.exited {
		t.Error("expected exited=true")
	}
	if s.current {
		t.Error("expected current=false")
	}
}

func TestParseSessions_Empty(t *testing.T) {
	sessions := parseSessions("")
	if len(sessions) != 0 {
		t.Errorf("expected 0 sessions for empty input, got %d", len(sessions))
	}
}

func TestParseSessions_NoANSI(t *testing.T) {
	// plain text (no ANSI codes) should also parse correctly
	raw := "my-session [Created 5m 10s ago] \n"
	sessions := parseSessions(raw)
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}
	if sessions[0].name != "my-session" {
		t.Errorf("expected 'my-session', got '%s'", sessions[0].name)
	}
	if sessions[0].createdAt != "5m 10s" {
		t.Errorf("unexpected createdAt: '%s'", sessions[0].createdAt)
	}
}

func TestParseSessions_MultipleFlags(t *testing.T) {
	raw := "[32;1msuni[m [Created [35;1m16days[m ago] \n" +
		"[32;1mold[m [Created [35;1m30days[m ago] (EXITED - attach to resurrect)\n" +
		"[32;1mcurrent[m [Created [35;1m1h[m ago] (current)\n"

	sessions := parseSessions(raw)
	if len(sessions) != 3 {
		t.Fatalf("expected 3 sessions, got %d", len(sessions))
	}

	if sessions[1].exited != true {
		t.Error("sessions[1] should be exited")
	}
	if sessions[2].current != true {
		t.Error("sessions[2] should be current")
	}
}

// ─── stripANSI ───────────────────────────────────────────────────────────────

func TestStripANSI(t *testing.T) {
	input := "[32;1mhello[m world"
	got := stripANSI(input)
	want := "hello world"
	if got != want {
		t.Errorf("stripANSI: want %q, got %q", want, got)
	}
}

func TestStripANSI_NoCode(t *testing.T) {
	input := "plain text"
	if stripANSI(input) != input {
		t.Error("plain text should be unchanged")
	}
}

// ─── model 초기 상태 ─────────────────────────────────────────────────────────

func TestInitialModel_Mode(t *testing.T) {
	sessions := []session{
		{name: "sess1", createdAt: "1h", exited: false, current: false},
	}
	m := newModel(sessions)
	if m.mode != modeList {
		t.Errorf("initial mode should be modeList, got %v", m.mode)
	}
}

func TestInitialModel_EmptySessions(t *testing.T) {
	m := newModel([]session{})
	if m.mode != modeList {
		t.Error("mode should be modeList even with no sessions")
	}
}

// ─── model.Update - 키 입력 ──────────────────────────────────────────────────

func TestUpdate_CtrlCQuitsApp(t *testing.T) {
	m := newModel([]session{{name: "s1", createdAt: "1h"}})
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
	// 커서가 0번 세션을 가리키는 상태에서 r 키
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
	// rename 모드 진입 후 Esc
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

// ─── selectedSession helper ───────────────────────────────────────────────────

func TestSelectedSession_ValidIndex(t *testing.T) {
	sessions := []session{
		{name: "a", createdAt: "1h"},
		{name: "b", createdAt: "2h"},
	}
	m := newModel(sessions)
	m.cursor = 1
	s, ok := m.selectedSession()
	if !ok {
		t.Fatal("expected ok=true")
	}
	if s.name != "b" {
		t.Errorf("expected 'b', got '%s'", s.name)
	}
}

func TestSelectedSession_EmptyList(t *testing.T) {
	m := newModel([]session{})
	_, ok := m.selectedSession()
	if ok {
		t.Error("expected ok=false for empty list")
	}
}
