package main

import "testing"

// ─── model 초기 상태 ─────────────────────────────────────────────────────────

func TestInitialModel_Mode(t *testing.T) {
	sessions := []session{
		{name: "sess1", createdAt: "1h", exited: false, current: false},
	}
	m := newModel(sessions)
	if m.mode != modeSearch {
		t.Errorf("initial mode should be modeSearch, got %v", m.mode)
	}
}

func TestInitialModel_EmptySessions(t *testing.T) {
	m := newModel([]session{})
	if m.mode != modeSearch {
		t.Error("mode should be modeSearch even with no sessions")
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
