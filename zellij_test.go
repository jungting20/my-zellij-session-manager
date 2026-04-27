package main

import "testing"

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
