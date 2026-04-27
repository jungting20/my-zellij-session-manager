package main

import "testing"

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
